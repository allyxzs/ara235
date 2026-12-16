// ARA 235 Mutirões Organizados — núcleo.
//
// Organiza uma tarefa coletiva a partir de um JSON local: quadro de
// tarefas por status, papéis com e sem responsável, checklist de
// materiais (necessário × conseguido), carga por voluntário e índice
// de prontidão do mutirão. Nada sai da máquina; segredos da entrada
// são mascarados na saída.
package main

import (
	"fmt"
	"sort"
	"strings"
)

const dataReferencia = "2026-12-16"

var statusValidos = map[string]bool{
	"pendente": true, "em_andamento": true, "concluida": true,
}

type TarefaEntrada struct {
	Titulo                 string   `json:"titulo"`
	Papel                  string   `json:"papel"`
	Responsavel            string   `json:"responsavel"`
	Status                 string   `json:"status"`
	VoluntariosNecessarios int      `json:"voluntarios_necessarios"`
	Voluntarios            []string `json:"voluntarios"`
}

type MaterialEntrada struct {
	Item        string `json:"item"`
	Necessario  int    `json:"necessario"`
	Conseguido  int    `json:"conseguido"`
	Responsavel string `json:"responsavel"`
}

type Entrada struct {
	Mutirao          string            `json:"mutirao"`
	TokenCoordenador string            `json:"token_coordenador"`
	Tarefas          []TarefaEntrada   `json:"tarefas"`
	Materiais        []MaterialEntrada `json:"materiais"`
}

type Tarefa struct {
	Titulo      string   `json:"titulo"`
	Papel       string   `json:"papel"`
	Responsavel string   `json:"responsavel"`
	Status      string   `json:"status"`
	Voluntarios []string `json:"voluntarios"`
	Faltam      int      `json:"faltam_voluntarios"`
	Pronta      bool     `json:"pronta"`
}

type Material struct {
	Item        string `json:"item"`
	Necessario  int    `json:"necessario"`
	Conseguido  int    `json:"conseguido"`
	Faltam      int    `json:"faltam"`
	Responsavel string `json:"responsavel"`
	Completo    bool   `json:"completo"`
}

type Carga struct {
	Voluntario string `json:"voluntario"`
	Tarefas    int    `json:"tarefas"`
}

type Segredo struct {
	Campo          string `json:"campo"`
	ValorMascarado string `json:"valor_mascarado"`
}

type Resultado struct {
	Mutirao              string              `json:"mutirao"`
	DataReferencia       string              `json:"data_referencia"`
	Rotulo               string              `json:"rotulo,omitempty"`
	ProntidaoPct         int                 `json:"prontidao_pct"`
	Quadro               map[string][]Tarefa `json:"quadro"`
	PapeisSemResponsavel []string            `json:"papeis_sem_responsavel"`
	Materiais            []Material          `json:"materiais"`
	MateriaisFaltantes   []Material          `json:"materiais_faltantes"`
	CargaVoluntarios     []Carga             `json:"carga_voluntarios"`
	Alertas              []string            `json:"alertas"`
	SegredosMascarados   []Segredo           `json:"segredos_mascarados"`
}

func mascarar(valor string) string {
	runas := []rune(valor)
	if len(runas) <= 4 {
		return "••••"
	}
	return string(runas[:2]) + "•••" + string(runas[len(runas)-2:])
}

func normalizarStatus(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.ReplaceAll(s, " ", "_")
	s = strings.ReplaceAll(s, "í", "i")
	if s == "" {
		return "pendente"
	}
	return s
}

func planejar(e Entrada) (Resultado, error) {
	if len(e.Tarefas) == 0 {
		return Resultado{}, fmt.Errorf("informe ao menos uma tarefa em 'tarefas'")
	}
	quadro := map[string][]Tarefa{
		"pendente": {}, "em_andamento": {}, "concluida": {},
	}
	var semResponsavel []string
	carga := map[string]int{}
	tarefasProntas := 0
	for i, t := range e.Tarefas {
		if strings.TrimSpace(t.Titulo) == "" {
			return Resultado{}, fmt.Errorf("tarefa %d sem 'titulo'", i+1)
		}
		status := normalizarStatus(t.Status)
		if !statusValidos[status] {
			return Resultado{}, fmt.Errorf(
				"status inválido %q na tarefa %q (use pendente, em_andamento ou concluida)",
				t.Status, t.Titulo)
		}
		if t.VoluntariosNecessarios < 0 {
			return Resultado{}, fmt.Errorf("voluntarios_necessarios negativo em %q", t.Titulo)
		}
		voluntarios := t.Voluntarios
		if voluntarios == nil {
			voluntarios = []string{}
		}
		faltam := t.VoluntariosNecessarios - len(voluntarios)
		if faltam < 0 {
			faltam = 0
		}
		responsavel := strings.TrimSpace(t.Responsavel)
		pronta := responsavel != "" && faltam == 0
		if pronta || status == "concluida" {
			tarefasProntas++
		}
		if responsavel == "" && status != "concluida" {
			papel := strings.TrimSpace(t.Papel)
			if papel == "" {
				papel = t.Titulo
			}
			semResponsavel = append(semResponsavel, papel+" ("+t.Titulo+")")
		}
		for _, v := range voluntarios {
			carga[strings.TrimSpace(v)]++
		}
		if responsavel != "" {
			carga[responsavel]++
		}
		quadro[status] = append(quadro[status], Tarefa{
			Titulo: strings.TrimSpace(t.Titulo), Papel: strings.TrimSpace(t.Papel),
			Responsavel: responsavel, Status: status,
			Voluntarios: voluntarios, Faltam: faltam, Pronta: pronta,
		})
	}
	for status := range quadro {
		sort.Slice(quadro[status], func(a, b int) bool {
			return quadro[status][a].Titulo < quadro[status][b].Titulo
		})
	}
	sort.Strings(semResponsavel)
	if semResponsavel == nil {
		semResponsavel = []string{}
	}

	var materiais, faltantes []Material
	materiaisCompletos := 0
	for i, m := range e.Materiais {
		if strings.TrimSpace(m.Item) == "" {
			return Resultado{}, fmt.Errorf("material %d sem 'item'", i+1)
		}
		if m.Necessario < 0 || m.Conseguido < 0 {
			return Resultado{}, fmt.Errorf("quantidade negativa em %q", m.Item)
		}
		faltam := m.Necessario - m.Conseguido
		if faltam < 0 {
			faltam = 0
		}
		mat := Material{
			Item: strings.TrimSpace(m.Item), Necessario: m.Necessario,
			Conseguido: m.Conseguido, Faltam: faltam,
			Responsavel: strings.TrimSpace(m.Responsavel),
			Completo:    faltam == 0,
		}
		materiais = append(materiais, mat)
		if mat.Completo {
			materiaisCompletos++
		} else {
			faltantes = append(faltantes, mat)
		}
	}
	sort.Slice(materiais, func(a, b int) bool { return materiais[a].Item < materiais[b].Item })
	sort.Slice(faltantes, func(a, b int) bool { return faltantes[a].Item < faltantes[b].Item })
	if materiais == nil {
		materiais = []Material{}
	}
	if faltantes == nil {
		faltantes = []Material{}
	}

	// Prontidão: metade tarefas prontas/concluídas, metade materiais.
	prontidao := 0.0
	prontidao += 50 * float64(tarefasProntas) / float64(len(e.Tarefas))
	if len(e.Materiais) > 0 {
		prontidao += 50 * float64(materiaisCompletos) / float64(len(e.Materiais))
	} else {
		prontidao += 50
	}

	var cargas []Carga
	for nome, n := range carga {
		if nome != "" {
			cargas = append(cargas, Carga{Voluntario: nome, Tarefas: n})
		}
	}
	sort.Slice(cargas, func(a, b int) bool {
		if cargas[a].Tarefas != cargas[b].Tarefas {
			return cargas[a].Tarefas > cargas[b].Tarefas
		}
		return cargas[a].Voluntario < cargas[b].Voluntario
	})
	if cargas == nil {
		cargas = []Carga{}
	}

	alertas := []string{}
	for _, c := range cargas {
		if c.Tarefas >= 4 {
			alertas = append(alertas, fmt.Sprintf(
				"%s está em %d frentes — risco de sobrecarga, vale redistribuir.",
				c.Voluntario, c.Tarefas))
		}
	}
	if len(semResponsavel) > 0 {
		alertas = append(alertas, fmt.Sprintf(
			"%d papel(is) sem responsável: %s.",
			len(semResponsavel), strings.Join(semResponsavel, "; ")))
	}

	segredos := []Segredo{}
	if strings.TrimSpace(e.TokenCoordenador) != "" {
		segredos = append(segredos, Segredo{
			Campo: "token_coordenador", ValorMascarado: mascarar(e.TokenCoordenador),
		})
	}

	nome := strings.TrimSpace(e.Mutirao)
	if nome == "" {
		nome = "Mutirão"
	}
	return Resultado{
		Mutirao: nome, DataReferencia: dataReferencia,
		ProntidaoPct: int(prontidao + 0.5), Quadro: quadro,
		PapeisSemResponsavel: semResponsavel,
		Materiais:            materiais, MateriaisFaltantes: faltantes,
		CargaVoluntarios: cargas, Alertas: alertas,
		SegredosMascarados: segredos,
	}, nil
}

func formatarTexto(r Resultado) string {
	var b strings.Builder
	fmt.Fprintf(&b, "ARA 235 Mutirões Organizados — %s\n", r.Mutirao)
	fmt.Fprintf(&b, "Referência: %s · prontidão: %d%%\n", r.DataReferencia, r.ProntidaoPct)
	rotulos := []struct{ chave, nome string }{
		{"pendente", "Pendentes"}, {"em_andamento", "Em andamento"}, {"concluida", "Concluídas"},
	}
	for _, rot := range rotulos {
		tarefas := r.Quadro[rot.chave]
		fmt.Fprintf(&b, "\n%s (%d):\n", rot.nome, len(tarefas))
		for _, t := range tarefas {
			resp := t.Responsavel
			if resp == "" {
				resp = "sem responsável"
			}
			extra := ""
			if t.Faltam > 0 {
				extra = fmt.Sprintf(" · faltam %d voluntário(s)", t.Faltam)
			}
			fmt.Fprintf(&b, "  [%s] %s — %s%s\n", t.Papel, t.Titulo, resp, extra)
		}
	}
	b.WriteString("\nMateriais (checklist):\n")
	for _, m := range r.Materiais {
		marca := "✓"
		if !m.Completo {
			marca = "□"
		}
		resp := ""
		if m.Responsavel != "" {
			resp = " · com " + m.Responsavel
		}
		fmt.Fprintf(&b, "  %s %s: %d/%d%s\n", marca, m.Item, m.Conseguido, m.Necessario, resp)
	}
	if len(r.CargaVoluntarios) > 0 {
		partes := make([]string, len(r.CargaVoluntarios))
		for i, c := range r.CargaVoluntarios {
			partes[i] = fmt.Sprintf("%s (%d)", c.Voluntario, c.Tarefas)
		}
		fmt.Fprintf(&b, "\nCarga por voluntário: %s\n", strings.Join(partes, ", "))
	}
	for _, a := range r.Alertas {
		fmt.Fprintf(&b, "⚠ %s\n", a)
	}
	return strings.TrimRight(b.String(), "\n")
}
