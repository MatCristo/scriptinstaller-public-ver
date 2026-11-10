package resources

import (
	"fmt"
	"os"
	"path/filepath"
)

// Esse parte do pacote eu usei para acumular algumas funções simples

// Essa função cria a pasta aonde receberá as imagens.
var folderName = "Script imagens"

func CreateImagesFolder(folderPath string) (string, error) {

	fullPath := filepath.Join(folderPath, folderName)

	err := os.MkdirAll(fullPath, os.ModePerm)
	if err != nil {
		return "", err
	}

	fmt.Println("Pasta de imagens criada em:", fullPath)

	return fullPath, nil

}

// essas 2 funções são para simplismente concatenar string
func ConcatenaStringRadiantWeb(pasta1 string) (string, error) {

	pastaRadantweb := pasta1 + `\nomedapasta\nomedapasta`

	return pastaRadantweb, nil
}

func ConcatenaStringS3windows(pasta1 string) (string, error) {

	pastaS3windows := pasta1 + `\nomedapasta\s3-windows`

	return pastaS3windows, nil
}
