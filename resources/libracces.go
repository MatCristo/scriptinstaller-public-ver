package resources

import (
	"fmt"
	"os/exec"
)

//essas funções são voltadas para liberar o acesso total para a pasta do radiant.

func LiberarPermissaoRadservice(pasta1 string) {
	pasta := pasta1 + `\nomedapasta`

	// Torna-se o proprietário da pasta
	takeown := exec.Command("takeown", "/F", pasta, "/R", "/D", "Y")
	output, err := takeown.CombinedOutput()
	if err != nil {
		fmt.Printf("Erro ao tomar posse da pasta: %s\n", err)
		fmt.Printf("Saída do comando: %s\n", output)
		return
	}

	// Concede permissão total ao usuário atual
	icacls := exec.Command("icacls", pasta, "/grant", "*S-1-1-0:F", "/T")
	output, err = icacls.CombinedOutput()
	if err != nil {
		fmt.Printf("Erro ao conceder permissões: %s\n", err)
		fmt.Printf("Saída do comando: %s\n", output)
		return
	}

	fmt.Println("Propriedade e permissões alteradas com sucesso.")
}
