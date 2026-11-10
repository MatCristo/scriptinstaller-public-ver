# Script Installer

Instalador para Windows, escrito em **Go**, que automatiza a implantação de um script de integração usado em telerradiologia. Antes dele, a instalação era feita à mão e tinha várias etapas. Agora ela leva poucos cliques: o técnico escolhe algumas pastas, informa o AETitle do radiologista e o instalador faz o resto.

> ⚠️ **Versão pública e censurada.** Esta é uma cópia do projeto original da qual removi as informações sensíveis: credenciais AWS, bucket e região S3, URLs, tokens, link de download e nomes internos de pastas e arquivos. Nos lugares onde havia esses dados agora aparecem `*`, `nomedapasta` ou `INSIRA O LINK DO ARQUIVO PARA DOWNLOAD`. Por isso o código **não roda como está**. Ele serve para mostrar a arquitetura e as técnicas usadas.

---

## 🎯 O problema

Cada estação de trabalho de radiologista precisava receber o mesmo conjunto de passos:

1. Baixar o pacote do script e descompactá-lo no lugar certo
2. Escrever à mão dois arquivos XML de configuração (conexão S3 e integração com o visualizador DICOM RadiAnt)
3. Criar a pasta onde ficam as imagens baixadas pelo script
4. Criar o `.bat` que inicia o serviço em loop
5. Ajustar as permissões NTFS da pasta de instalação
6. Criar atalhos na Área de Trabalho

Fazer isso à mão era lento e dava margem a erros, principalmente nos caminhos dentro dos XML. O instalador junta tudo em um único executável.

## ⚙️ O que o instalador faz

```
┌────────────────────────────┐
│ 1. Diálogos nativos (GUI)  │  pasta de instalação · executável do RadiAnt · AETitle
└─────────────┬──────────────┘
              ▼
┌────────────────────────────┐
│ 2. Download + extração     │  HTTP com barra de progresso → ZIP → pasta escolhida
└─────────────┬──────────────┘
              ▼
┌────────────────────────────┐
│ 3. Pasta de imagens        │  diálogo para escolher o local → cria "Script imagens"
└─────────────┬──────────────┘
              ▼
┌────────────────────────────┐
│ 4. Geração de XMLs         │  config do cliente S3 + config de integração DICOM
└─────────────┬──────────────┘
              ▼
┌────────────────────────────┐
│ 5. Permissões NTFS         │  takeown + icacls (controle total)
└─────────────┬──────────────┘
              ▼
┌────────────────────────────┐
│ 6. .bat + atalhos          │  loop.bat e atalhos .lnk na Área de Trabalho via COM/OLE
└────────────────────────────┘
```

## 🧩 Estrutura

```
scriptinstaller/
├── main.go                     # Orquestra o fluxo de instalação
├── app.manifest.xml            # Manifesto Windows: pede elevação (requireAdministrator)
├── rsrc.syso                   # Recurso compilado com o manifesto, embutido no .exe
└── resources/
    ├── dirselection.go         # Diálogos nativos de pasta/arquivo/texto (zenity)
    ├── webdownloader.go        # Download HTTP com progress bar + extração ZIP
    ├── xmlbuilder.go           # Structs com tags XML → arquivos de configuração
    ├── libracces.go            # Posse e permissões da pasta (takeown / icacls)
    ├── batcreator.go           # Gera o loop.bat que inicia o serviço
    ├── shortcutbuilder.go      # Atalhos .lnk via WScript.Shell (COM/OLE)
    └── miscresourses.go        # Criação de pastas e montagem de caminhos
```

## 🛠️ Tecnologias e técnicas

| Área | Como foi feito |
|---|---|
| **Linguagem** | Go 1.23, compilado em um único `.exe` sem dependências de runtime |
| **Interface** | [`ncruces/zenity`](https://github.com/ncruces/zenity) para diálogos nativos do Windows (seleção de pasta, de arquivo com filtro `*.exe` e entrada de texto) |
| **Rede** | `net/http` com [`schollz/progressbar`](https://github.com/schollz/progressbar) e `io.MultiWriter`, que grava o arquivo e atualiza a barra de progresso ao mesmo tempo |
| **Arquivos** | `archive/zip` para extrair o pacote e recriar a estrutura de diretórios |
| **Configuração** | `encoding/xml` com structs anotadas e `xml.MarshalIndent`, o que gera XML tipado e evita concatenar strings |
| **Integração com o Windows** | [`go-ole`](https://github.com/go-ole/go-ole) para chamar o objeto COM `WScript.Shell` e criar atalhos `.lnk` com ícone e diretório de trabalho |
| **Permissões** | `os/exec` executando `takeown` e `icacls` (SID `S-1-1-0`) para dar acesso total à pasta do serviço |
| **Elevação** | Manifesto com `requireAdministrator` compilado em `rsrc.syso`, para que o Windows peça privilégios de administrador já ao abrir o programa |
| **Localização** | A busca pela Área de Trabalho também tenta nomes localizados como "Área de Trabalho", "Escritorio" e "Bureau" |

## 🚀 Build

Pré-requisitos: Go 1.23+ e Windows.

```bash
go mod tidy
go build -ldflags="-H windowsgui" -o scriptinstaller.exe
```

O `rsrc.syso` na raiz é detectado pelo `go build` e embute o manifesto de elevação no executável.

> Para compilar a versão funcional é preciso preencher os campos censurados em `resources/webdownloader.go` (URL do pacote) e `resources/xmlbuilder.go` (credenciais e endpoints), além dos nomes de pasta marcados como `nomedapasta`.

## 📚 O que aprendi

- Usar as APIs nativas do Windows (COM/OLE, manifestos, ACLs) a partir de Go
- Gerar configuração tipada com `encoding/xml` em vez de montar strings à mão
- Separar o código em pacotes com uma responsabilidade cada
- Pensar na experiência de quem instala, com diálogos nativos e barra de progresso
- Separar dados sensíveis do código para poder publicar o projeto


Desenvolvido por **Matheus Cristo**.
