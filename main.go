// ARA 235 Mutirões Organizados — CLI: demo, planejar, grafico, serve.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
)

const versao = "1.0.0"

const ajuda = `ARA 235 Mutirões Organizados — tarefas coletivas com papéis e materiais (local)

Uso:
  ara235 demo                       simulação determinística offline
  ara235 planejar <arquivo.json>    quadro, papéis e materiais do seu JSON
  ara235 grafico [caminho.svg]      checklist de materiais da demo
  ara235 serve [--porta 2350]       página local em 127.0.0.1
  ara235 --version
`

func main() {
	if err := executar(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}
}

func executar(argv []string) error {
	cmd := ""
	if len(argv) > 0 {
		cmd = argv[0]
	}
	resto := []string{}
	if len(argv) > 1 {
		resto = argv[1:]
	}
	switch cmd {
	case "", "-h", "--help", "ajuda":
		fmt.Print(ajuda)
	case "--version":
		fmt.Println("ara235", versao)
	case "demo":
		fmt.Println(formatarTexto(demo()))
	case "planejar":
		if len(resto) == 0 {
			return fmt.Errorf("informe o arquivo JSON")
		}
		conteudo, err := os.ReadFile(resto[0])
		if err != nil {
			return err
		}
		var entrada Entrada
		if err := json.Unmarshal(conteudo, &entrada); err != nil {
			return fmt.Errorf("JSON inválido: %w", err)
		}
		resultado, err := planejar(entrada)
		if err != nil {
			return err
		}
		fmt.Println(formatarTexto(resultado))
	case "grafico":
		destino := "assets/grafico.svg"
		if len(resto) > 0 {
			destino = resto[0]
		}
		if err := os.WriteFile(destino, []byte(graficoSVG()), 0o644); err != nil {
			return err
		}
		fmt.Println("gráfico escrito em", destino)
	case "serve":
		porta := 2350
		for i, a := range resto {
			if a == "--porta" && i+1 < len(resto) {
				p, err := strconv.Atoi(resto[i+1])
				if err != nil {
					return fmt.Errorf("--porta precisa de um número")
				}
				porta = p
			}
		}
		return servir(porta)
	default:
		return fmt.Errorf("comando desconhecido: %s\n\n%s", cmd, ajuda)
	}
	return nil
}
