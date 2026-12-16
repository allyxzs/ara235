package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestDemoProntidao(t *testing.T) {
	r := demo()
	// Tarefas prontas/concluídas: 3 de 6 (preparação, marcação, cozinha).
	// Materiais completos: 3 de 5. Prontidão = 25 + 30 = 55%.
	if r.ProntidaoPct != 55 {
		t.Fatalf("prontidão esperada 55, veio %d", r.ProntidaoPct)
	}
}

func TestQuadroPorStatus(t *testing.T) {
	r := demo()
	if len(r.Quadro["pendente"]) != 4 || len(r.Quadro["em_andamento"]) != 1 ||
		len(r.Quadro["concluida"]) != 1 {
		t.Fatalf("quadro inesperado: %+v", r.Quadro)
	}
}

func TestPapelSemResponsavel(t *testing.T) {
	r := demo()
	if len(r.PapeisSemResponsavel) != 1 ||
		!strings.Contains(r.PapeisSemResponsavel[0], "Registro") {
		t.Fatalf("papéis sem responsável: %v", r.PapeisSemResponsavel)
	}
}

func TestMateriaisFaltantes(t *testing.T) {
	r := demo()
	if len(r.MateriaisFaltantes) != 2 {
		t.Fatalf("faltantes: %+v", r.MateriaisFaltantes)
	}
	for _, m := range r.MateriaisFaltantes {
		if m.Item == "Rolinhos e pincéis" && m.Faltam != 3 {
			t.Fatalf("rolinhos faltam %d, esperado 3", m.Faltam)
		}
		if m.Item == "Lonas de proteção" && m.Faltam != 2 {
			t.Fatalf("lonas faltam %d, esperado 2", m.Faltam)
		}
	}
}

func TestFaltamVoluntarios(t *testing.T) {
	r := demo()
	for _, tarefa := range r.Quadro["em_andamento"] {
		if tarefa.Titulo == "Pintar o fundo azul" && tarefa.Faltam != 1 {
			t.Fatalf("pintura faltam %d, esperado 1", tarefa.Faltam)
		}
	}
}

func TestCargaVoluntariosOrdenada(t *testing.T) {
	r := demo()
	if len(r.CargaVoluntarios) == 0 || r.CargaVoluntarios[0].Tarefas < 2 {
		t.Fatalf("carga inesperada: %+v", r.CargaVoluntarios)
	}
	for i := 1; i < len(r.CargaVoluntarios); i++ {
		if r.CargaVoluntarios[i-1].Tarefas < r.CargaVoluntarios[i].Tarefas {
			t.Fatalf("carga fora de ordem: %+v", r.CargaVoluntarios)
		}
	}
}

func TestAlertaSobrecarga(t *testing.T) {
	entrada := Entrada{Tarefas: []TarefaEntrada{
		{Titulo: "A", Responsavel: "Ana", Voluntarios: []string{"Ana"}},
		{Titulo: "B", Responsavel: "Ana", Voluntarios: []string{"Ana"}},
	}}
	r, err := planejar(entrada)
	if err != nil {
		t.Fatal(err)
	}
	achou := false
	for _, a := range r.Alertas {
		if strings.Contains(a, "sobrecarga") {
			achou = true
		}
	}
	if !achou {
		t.Fatalf("esperava alerta de sobrecarga: %v", r.Alertas)
	}
}

func TestStatusComAcentoEEspaco(t *testing.T) {
	entrada := Entrada{Tarefas: []TarefaEntrada{
		{Titulo: "A", Responsavel: "Ana", Status: "concluída"},
		{Titulo: "B", Responsavel: "Ana", Status: "em andamento"},
	}}
	r, err := planejar(entrada)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Quadro["concluida"]) != 1 || len(r.Quadro["em_andamento"]) != 1 {
		t.Fatalf("status não normalizado: %+v", r.Quadro)
	}
}

func TestValidacoes(t *testing.T) {
	if _, err := planejar(Entrada{}); err == nil {
		t.Fatal("sem tarefas deveria falhar")
	}
	if _, err := planejar(Entrada{Tarefas: []TarefaEntrada{
		{Titulo: "A", Status: "quase lá"},
	}}); err == nil {
		t.Fatal("status inválido deveria falhar")
	}
	if _, err := planejar(Entrada{
		Tarefas:   []TarefaEntrada{{Titulo: "A"}},
		Materiais: []MaterialEntrada{{Item: "Tinta", Necessario: -1}},
	}); err == nil {
		t.Fatal("quantidade negativa deveria falhar")
	}
}

func TestSegredoMascarado(t *testing.T) {
	r := demo()
	bruto, _ := json.Marshal(r)
	if strings.Contains(string(bruto), "tok-demo-235-nao-compartilhar") {
		t.Fatal("segredo vazou inteiro na saída")
	}
	if len(r.SegredosMascarados) != 1 ||
		r.SegredosMascarados[0].ValorMascarado != "to•••ar" {
		t.Fatalf("mascaramento inesperado: %+v", r.SegredosMascarados)
	}
}

func TestDemoEGraficoDeterministicos(t *testing.T) {
	if formatarTexto(demo()) != formatarTexto(demo()) {
		t.Fatal("demo não determinística")
	}
	if graficoSVG() != graficoSVG() {
		t.Fatal("gráfico não determinístico")
	}
	if !strings.Contains(graficoSVG(), "Materiais do mutirão") {
		t.Fatal("gráfico sem título esperado")
	}
}
