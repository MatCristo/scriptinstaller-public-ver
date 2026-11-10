package main

import (
	"fmt"
	"scriptinstaller/resources"
	"time"
)

func main() {

	pasta1, executavel, AETitle, err := resources.SelectPaths()
	if err != nil {
		fmt.Println("erro ao rodar o programa")
	}

	resources.WebDownloader(pasta1)

	pasta2, err := resources.SelectPaths2()
	if err != nil {
		fmt.Println("erro ao selecionar a pasta das imagens")
	}

	resources.CreateImagesFolder(pasta2)

	scriptImagens, err := resources.CreateImagesFolder(pasta2)
	scriptImagens = scriptImagens + `\`
	pastaRadanti, err := resources.ConcatenaStringRadiantWeb(pasta1)
	pastaS3windows, err := resources.ConcatenaStringS3windows(pasta1)

	resources.XmlBuilderClient(AETitle, scriptImagens, pastaS3windows)
	resources.XmlBuilderDicomvix(pastaRadanti, executavel, scriptImagens)

	resources.LiberarPermissaoRadservice(pasta1)

	caminhoBat := pastaS3windows + `\loop.bat`
	nomeAtalhoBat := "*"
	caminhoPastaIMG := pasta2 + "\\Script imagens"
	nomeAtalhoPasta := "Script imagens"
	icone := pasta1 + "\\nomedapasta\\loop.ico"

	resources.BatCreator(pastaS3windows)

	fmt.Println("Criando atalhos na Área de Trabalho")

	resources.CreateBatShortcut(caminhoBat, nomeAtalhoBat, icone, 0, "")
	resources.CreateFolderShortcut(caminhoPastaIMG, nomeAtalhoPasta, "", 3, "")

	fmt.Println("Atalhos Criados")

	fmt.Println("Instalação concluida.")

	time.Sleep(10 * time.Second)
}

// go build -ldflags="-H windowsgui" -o scriptinstaller.exe
