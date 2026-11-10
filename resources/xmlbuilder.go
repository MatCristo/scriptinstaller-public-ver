package resources

import (
	"encoding/xml"
	"fmt"
	"os"
	"path/filepath"
)

type Xml_cliente struct {
	XMLName      xml.Name `xml:"conexao"`
	Bucket       string   `xml:"bucket"`
	Regiao       string   `xml:"regiao"`
	AwsAccessKey string   `xml:"awsAccessKey"`
	AwsSecret    string   `xml:"awsSecret"`
	Caminho      string   `xml:"caminho"`
	Temp         string   `xml:"temp"`
	Max          int      `xml:"max"`
	Zip          string   `xml:"zip"`
	Criarpasta   string   `xml:"criarpasta"`
}

type Xml_dicomvix struct {
	XMLName   xml.Name `xml:"conexao"`
	MAX       int      `xml:"MAX"`
	PASTA     string   `xml:"PASTA"`
	APLICACAO string   `xml:"APLICACAO"`
	URL       string   `xml:"URL"`
	CACHE     string   `xml:"CACHE"`
	TOKE      string   `xml:"TOKEN"`
	SOFTWARE  string   `xml:"SOFTWARE"`
	Odb       string   `xml:"odb"`
}

func XmlBuilderClient(AETitle string, scriptImagens string, pastaS3windows string) {

	//Dados sensiveis ocultados
	xml_cliente := Xml_cliente{
		Bucket:       "*",
		Regiao:       "*",
		AwsAccessKey: "*",
		AwsSecret:    "*",
		Caminho:      AETitle,
		Temp:         scriptImagens,
		Max:          4,
		Zip:          "false",
		Criarpasta:   "true",
	}

	xmlData, err := xml.MarshalIndent(xml_cliente, "", "    ")
	if err != nil {
		fmt.Println("Erro ao gerar o XML:", err)
	}

	xmlData = []byte(xml.Header + string(xmlData))

	dirPath := pastaS3windows
	filePath := filepath.Join(dirPath, "**.xml")

	err = os.WriteFile(filePath, xmlData, 0644)
	if err != nil {
		fmt.Println("Erro al salvar o arquivo XML Cliente:", err)
		return
	}

}

func XmlBuilderDicomvix(pastaRadanti string, executavel string, scriptImagens string) {

	xml_dicomvix := Xml_dicomvix{
		MAX:       30,
		PASTA:     pastaRadanti,
		APLICACAO: executavel,
		URL:       "*",
		CACHE:     scriptImagens,
		TOKE:      "*",
		SOFTWARE:  "RadiantViewer.exe",
		Odb:       "false",
	}

	xmlData, err := xml.MarshalIndent(xml_dicomvix, "", "    ")
	if err != nil {
		fmt.Println("Erro ao gerar o XML:", err)
	}

	xmlData = []byte(xml.Header + string(xmlData))

	dirPath2 := pastaRadanti
	filePath2 := filepath.Join(dirPath2, "*.xml")

	err = os.WriteFile(filePath2, xmlData, 0644)
	if err != nil {
		fmt.Println("Erro al salvar o arquivo XML *:", err)
		return
	}

}
