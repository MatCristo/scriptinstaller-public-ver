package resources

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/go-ole/go-ole"
	"github.com/go-ole/go-ole/oleutil"
)

func getDesktopPath() (string, error) {
	userProfile := os.Getenv("USERPROFILE")
	if userProfile == "" {
		return "", fmt.Errorf("não foi possível obter o perfil do usuário")
	}

	desktopPath := filepath.Join(userProfile, "Desktop")

	// Verifica se existe uma localização de área de trabalho internacionalizada
	// (por exemplo, "Área de Trabalho" em português)
	if _, err := os.Stat(desktopPath); os.IsNotExist(err) {
		// Tenta verificar variantes comuns
		possibleNames := []string{"Área de Trabalho", "Escritorio", "Bureau", "Desktop"}
		for _, name := range possibleNames {
			path := filepath.Join(userProfile, name)
			if _, err := os.Stat(path); err == nil {
				return path, nil
			}
		}
		return "", fmt.Errorf("não foi possível localizar a pasta da área de trabalho")
	}

	return desktopPath, nil
}

func CreateBatShortcut(batPath, shortcutName, iconPath string, iconIndex int, description string) error {
	// Verifica se o arquivo .bat existe
	ole.CoInitialize(0)
	if _, err := os.Stat(batPath); os.IsNotExist(err) {
		return fmt.Errorf("o arquivo .bat não existe: %s", batPath)
	}

	// Obtém o caminho da área de trabalho
	desktopPath, err := getDesktopPath()
	if err != nil {
		return err
	}

	// Cria o caminho completo para o atalho
	shortcutPath := filepath.Join(desktopPath, shortcutName+".lnk")

	// Cria o atalho usando a API OLE do Windows
	err = createWindowsShortcut(shortcutPath, batPath, "", iconPath, iconIndex, description)
	if err != nil {
		return fmt.Errorf("erro ao criar atalho para o arquivo .bat: %v", err)
	}
	defer ole.CoUninitialize()
	return nil
}

// CreateFolderShortcut cria um atalho para a pasta Telelaudo imagens na área de trabalho

func CreateFolderShortcut(folderPath, shortcutName, iconPath string, iconIndex int, description string) error {
	// Verifica se a pasta existe
	if _, err := os.Stat(folderPath); os.IsNotExist(err) {
		return fmt.Errorf("a pasta não existe: %s", folderPath)
	}

	// Obtém o caminho da área de trabalho
	desktopPath, err := getDesktopPath()
	if err != nil {
		return err
	}

	// Cria o caminho completo para o atalho
	shortcutPath := filepath.Join(desktopPath, shortcutName+".lnk")

	ole.CoInitialize(0)
	// Cria o atalho usando a API OLE do Windows
	err = createWindowsShortcut(shortcutPath, folderPath, "", iconPath, iconIndex, description)
	if err != nil {
		return fmt.Errorf("erro ao criar atalho para a pasta: %v", err)
	}
	defer ole.CoUninitialize()
	return nil
}

func createWindowsShortcut(shortcutPath, targetPath, workingDir, iconPath string, iconIndex int, description string) error {
	ole.CoInitializeEx(0, ole.COINIT_APARTMENTTHREADED|ole.COINIT_SPEED_OVER_MEMORY)

	oleShellObject, err := oleutil.CreateObject("WScript.Shell")
	if err != nil {
		return err
	}
	defer oleShellObject.Release()

	wshell, err := oleShellObject.QueryInterface(ole.IID_IDispatch)
	if err != nil {
		return err
	}
	defer wshell.Release()

	shortcut, err := oleutil.CallMethod(wshell, "CreateShortcut", shortcutPath)
	if err != nil {
		return err
	}
	defer shortcut.Clear()

	shortcutDispatch := shortcut.ToIDispatch()
	defer shortcutDispatch.Release()

	// Define o alvo do atalho
	oleutil.PutProperty(shortcutDispatch, "TargetPath", targetPath)

	// Define o diretório de trabalho (se especificado)
	if workingDir != "" {
		oleutil.PutProperty(shortcutDispatch, "WorkingDirectory", workingDir)
	} else {
		// Se não for especificado, usar o diretório do arquivo de destino
		oleutil.PutProperty(shortcutDispatch, "WorkingDirectory", filepath.Dir(targetPath))
	}

	// Define o ícone (se especificado)
	if iconPath != "" {
		iconLocation := fmt.Sprintf("%s,%d", iconPath, iconIndex)
		oleutil.PutProperty(shortcutDispatch, "IconLocation", iconLocation)
	}

	// Define a descrição (se especificada)
	if description != "" {
		oleutil.PutProperty(shortcutDispatch, "Description", description)
	}

	// Salva o atalho
	_, err = oleutil.CallMethod(shortcutDispatch, "Save")
	return err
}
