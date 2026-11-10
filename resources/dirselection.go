package resources

import (
	"fmt"

	"github.com/ncruces/zenity"
)

// pasta1 = pasta aonde ficara instalado o script
// pasta2 = pasta aonde ficará as imagens
// executável é aonde está o .exe do Radiant
// AETITLE = é o AETitle do radiologista

func SelectPaths() (string, string, string, error) {
	// Seleção do diretório da instalação do script
	pasta1, err := zenity.SelectFile(zenity.Directory(), zenity.Title("Selecione a pasta aonde será instalado o script"))
	if err != nil {
		return "", "", "", err
	}

	// Seleção do executável do radiant
	executavel, err := zenity.SelectFile(zenity.FileFilters{{Name: "Executável", Patterns: []string{"*.exe"}}}, zenity.Title("Selecione o executável do Radiant"))
	if err != nil {
		return "", "", "", err
	}

	// Recebe do usuário qual é o AETITLE do radiologista
	AET, err := zenity.Entry("Insira o AETITLE do radiologista")
	if err != nil {
		fmt.Println("Erro:", err)
		return "", "", "", err
	}

	AETitle := AET + `/`

	return pasta1, executavel, AETitle, nil
}

func SelectPaths2() (string, error) {
	// Seleção do diretório das imagens
	pasta2, err := zenity.SelectFile(zenity.Directory(), zenity.Title("Selecione aonde ficará a pasta das imagens"))
	if err != nil {
		return "", err
	}
	return pasta2, nil
}
