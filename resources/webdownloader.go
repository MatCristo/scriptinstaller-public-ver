package resources

import (
	"archive/zip"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"

	"github.com/schollz/progressbar/v3"
)

// Função responsável por baixar a pasta com os arquivos do Link
func downloadFile(url string, destination string) error {
	resp, err := http.Get(url)
	if err != nil {
		return fmt.Errorf("erro ao baixar o arquivo: %v", err)
	}

	defer resp.Body.Close()

	bar := progressbar.DefaultBytes(
		resp.ContentLength,
	)

	out, err := os.CreateTemp("", "downloaded-*")
	if err != nil {
		return fmt.Errorf("erro ao criar o arquivo temporario: %v", err)

	}

	defer out.Close()

	_, err = io.Copy(io.MultiWriter(bar, out), resp.Body)
	if err != nil {
		return err
	}

	out.Close()

	err = os.Rename(out.Name(), destination)
	if err != nil {
		return err
	}

	return nil
}

// Função responsável por descompactar os arquivos baixados para um lugar temporário e move para a pasta definida.
func unzip(src, dest string) error {
	r, err := zip.OpenReader(src)
	if err != nil {
		return err
	}
	defer r.Close()

	for _, f := range r.File {
		fPath := filepath.Join(dest, f.Name)

		// Cria diretórios, se necessário
		if f.FileInfo().IsDir() {
			os.MkdirAll(fPath, os.ModePerm)
			continue
		}

		// Extrai arquivo
		if err := os.MkdirAll(filepath.Dir(fPath), os.ModePerm); err != nil {
			return err
		}

		outFile, err := os.OpenFile(fPath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, f.Mode())
		if err != nil {
			return err
		}
		defer outFile.Close()

		rc, err := f.Open()
		if err != nil {
			return err
		}
		defer rc.Close()

		_, err = io.Copy(outFile, rc)
		if err != nil {
			return err
		}
	}
	return nil

}

func getDownloadsPath() (string, error) {
	userProfile := os.Getenv("USERPROFILE")
	if userProfile == "" {
		return "", fmt.Errorf("não foi possível obter o perfil do usuário")
	}

	downloadPath := filepath.Join(userProfile, "Downloads")
	return downloadPath, nil
}

func downloadingBar() {
	req, _ := http.NewRequest("GET", "INSIRA O LINK DO ARQUIVO PARA DOWNLOAD", nil)
	resp, _ := http.DefaultClient.Do(req)
	defer resp.Body.Close()

	bar := progressbar.DefaultBytes(
		resp.ContentLength,
		"downloading",
	)
	io.Copy(io.Writer(bar), resp.Body)
}

func WebDownloader(pasta1 string) {
	// URL do arquivo a ser baixado. Precisa estar como =1 no final para que o download seja direto
	url := "INSIRA O LINK DO ARQUIVO PARA DOWNLOAD"

	// Pasta de destino

	pastaDestino := pasta1
	destFolderTemp := "C:\\Temp"
	//destFolderTemp, err := getDownloadsPath()
	//if err != nil {
	//		println("Erro ao encontrar a pasta de downloads")
	//	}
	println(destFolderTemp)

	os.MkdirAll(pastaDestino, os.ModePerm)

	fmt.Println("Baixando o arquivo...")
	if err := downloadFile(url, destFolderTemp); err != nil {
		fmt.Println("Erro ao baixar o arquivo:", err)
		return
	}

	fmt.Println("Extraindo o arquivo...")
	if err := unzip(destFolderTemp, pastaDestino); err != nil {
		fmt.Println("Erro ao extrair:", err)
		return
	}

	fmt.Println("Pasta extraída em:", pastaDestino)

}
