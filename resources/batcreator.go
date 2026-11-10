package resources

import (
	"fmt"
	"os"
	"path/filepath"
)

func BatCreator(batPath string) {

	batContent := "CD " + batPath + "\n" + "s3.exe -servico get -loop true"

	batfolder := filepath.Join(batPath, "loop.bat")

	err := os.WriteFile(batfolder, []byte(batContent), 0644)
	if err != nil {
		fmt.Println("Erro ao criar o arquivo loop.bat", err)
		return
	}
	fmt.Printf("Arquivo loop.bat criado com sucesso em: %s\n", batfolder)
}
