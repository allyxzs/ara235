package main

// Demo determinística offline: mutirão fictício de pintura da quadra.
func dadosDemo() Entrada {
	return Entrada{
		Mutirao:          "Pintura da quadra (demo fictícia)",
		TokenCoordenador: "tok-demo-235-nao-compartilhar",
		Tarefas: []TarefaEntrada{
			{Titulo: "Lixar e preparar as paredes", Papel: "Preparação",
				Responsavel: "Ana", Status: "concluida",
				VoluntariosNecessarios: 3, Voluntarios: []string{"Ana", "Beto", "Cida"}},
			{Titulo: "Pintar o fundo azul", Papel: "Pintura",
				Responsavel: "Davi", Status: "em_andamento",
				VoluntariosNecessarios: 4, Voluntarios: []string{"Davi", "Elisa", "Fabio"}},
			{Titulo: "Marcar as linhas da quadra", Papel: "Marcação",
				Responsavel: "Gabi", Status: "pendente",
				VoluntariosNecessarios: 2, Voluntarios: []string{"Gabi", "Heitor"}},
			{Titulo: "Montar o lanche coletivo", Papel: "Cozinha",
				Responsavel: "Cida", Status: "pendente",
				VoluntariosNecessarios: 2, Voluntarios: []string{"Cida", "Ana"}},
			{Titulo: "Fotografar antes e depois", Papel: "Registro",
				Responsavel: "", Status: "pendente",
				VoluntariosNecessarios: 1, Voluntarios: []string{}},
			{Titulo: "Recolher e lavar o material", Papel: "Limpeza",
				Responsavel: "Beto", Status: "pendente",
				VoluntariosNecessarios: 3, Voluntarios: []string{"Beto", "Fabio"}},
		},
		Materiais: []MaterialEntrada{
			{Item: "Tinta azul (latas)", Necessario: 6, Conseguido: 6, Responsavel: "Davi"},
			{Item: "Rolinhos e pincéis", Necessario: 12, Conseguido: 9, Responsavel: "Elisa"},
			{Item: "Fita crepe (rolos)", Necessario: 8, Conseguido: 8, Responsavel: "Gabi"},
			{Item: "Lonas de proteção", Necessario: 4, Conseguido: 2, Responsavel: "Ana"},
			{Item: "Lanches e suco (kits)", Necessario: 20, Conseguido: 20, Responsavel: "Cida"},
		},
	}
}

func demo() Resultado {
	r, err := planejar(dadosDemo())
	if err != nil {
		panic(err)
	}
	r.Rotulo = "simulação local determinística (dados fictícios, offline)"
	return r
}
