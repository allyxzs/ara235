# ARA 235 · Mutirões Organizados

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="logo do ARA 235">

**Tarefas coletivas com papéis e materiais: quem faz o quê, o que
falta comprar e quão pronto o mutirão está — sem sair da sua máquina.**

O ARA 235 recebe um JSON com as tarefas do mutirão (papel, responsável,
status e voluntários) e os materiais (necessário × conseguido). Ele
monta o **quadro em três colunas** (pendentes, em andamento, concluídas),
lista **papéis sem responsável**, quantos **voluntários faltam** em cada
frente, o **checklist de materiais**, a **carga por voluntário** (com
alerta de sobrecarga) e um **índice de prontidão** em %.

![print da interface](assets/print.png)

## Demo (saída real, determinística e offline)

```text
ARA 235 Mutirões Organizados — Pintura da quadra (demo fictícia)
Referência: 2026-12-16 · prontidão: 55%

Pendentes (4):
  [Registro] Fotografar antes e depois — sem responsável · faltam 1 voluntário(s)
  [Marcação] Marcar as linhas da quadra — Gabi
  [Cozinha] Montar o lanche coletivo — Cida
  [Limpeza] Recolher e lavar o material — Beto · faltam 1 voluntário(s)

Em andamento (1):
  [Pintura] Pintar o fundo azul — Davi · faltam 1 voluntário(s)

Concluídas (1):
  [Preparação] Lixar e preparar as paredes — Ana

Materiais (checklist):
  ✓ Fita crepe (rolos): 8/8 · com Gabi
  ✓ Lanches e suco (kits): 20/20 · com Cida
  □ Lonas de proteção: 2/4 · com Ana
  □ Rolinhos e pincéis: 9/12 · com Elisa
  ✓ Tinta azul (latas): 6/6 · com Davi

Carga por voluntário: Ana (3), Beto (3), Cida (3), Davi (2), Fabio (2), Gabi (2), Elisa (1), Heitor (1)
⚠ 1 papel(is) sem responsável: Registro (Fotografar antes e depois).
```

## Como rodar

Requer Go 1.22+ — só a biblioteca padrão, zero dependências:

```bash
./bin/ara235 demo                                # simulação fictícia
./bin/ara235 planejar exemplo/mutirao-exemplo.json
./bin/ara235 grafico assets/grafico.svg
./bin/ara235 serve                               # http://127.0.0.1:2350
make check                                       # vet + testes + gráfico byte a byte
```

O formato de entrada está em `exemplo/mutirao-exemplo.json`: `tarefas`
(com `papel`, `responsavel`, `status`, `voluntarios_necessarios` e
`voluntarios`) e `materiais` (`necessario`, `conseguido`, `responsavel`).

![gráfico de materiais](assets/grafico.svg)

## API local

| Rota | O que faz |
| --- | --- |
| `GET /api/health` | `{"ok": true, "agente": "ara235", "porta": 2350}` |
| `GET /api/demo` | resultado da simulação fictícia em JSON |
| `POST /api/planejar` | corpo = JSON do mutirão; devolve quadro, checklist e prontidão |

## Privacidade

Tudo roda em `127.0.0.1:2350`, sem rede externa, sem CDN e sem
telemetria. Um `token_coordenador` na entrada é **mascarado na saída**
e nunca ecoado por inteiro.

## Testes

```bash
go vet ./... && go test ./... -count=1
```

Cobrem prontidão, quadro por status, papel sem responsável, materiais
faltantes, voluntários faltantes, carga/sobrecarga, normalização de
status, validações, mascaramento, demo/gráfico determinísticos e o
servidor (health/demo/POST/página).

## Licença

MIT © 2026 allyxzs — veja `LICENSE`.
