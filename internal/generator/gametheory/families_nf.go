package gametheory

var normalFormConcepts = []concept{
	{
		id:    "games.nf.strategic_form",
		label: "Jogos na forma normal e matrizes de pagamento",
		families: [3]family{
			{
				kind:   "nf_form_profiles",
				params: []param{r("m", 2, 80), r("n", 2, 80)},
				compute: func(p map[string]int) int {
					return p["m"] * p["n"]
				},
				question:    "Um jogo na forma normal tem {m} estratégias para o jogador 1 e {n} estratégias para o jogador 2. Encontre o número de perfis de estratégias puras.",
				explanation: "Um perfil de estratégias puras combina uma estratégia do jogador 1 com uma do jogador 2, então {m} vezes {n} dá {answer} perfis.",
			},
			{
				kind:   "nf_form_maximin",
				params: []param{r("a", 1, 50), r("b", 1, 50), r("c", 1, 50), r("d", 1, 50)},
				compute: func(p map[string]int) int {
					return maxInt(minInt(p["a"], p["b"]), minInt(p["c"], p["d"]))
				},
				question:    "Um jogo de soma zero na forma normal tem pagamentos da linha {a}, {b} na linha de cima e {c}, {d} na linha de baixo. Encontre o pagamento maximin do jogador da linha.",
				explanation: "A linha de cima garante pelo menos min({a},{b}) e a linha de baixo garante pelo menos min({c},{d}). Tomar o maior dos dois mínimos das linhas dá {answer}.",
			},
			{
				kind:   "nf_form_affine",
				params: []param{r("a", 2, 9), r("u", 1, 50), r("b", 1, 40)},
				compute: func(p map[string]int) int {
					return p["a"]*p["u"] + p["b"]
				},
				question:    "Um pagamento {u} na forma normal é transformado multiplicando-o por {a} e depois somando {b}. Encontre o pagamento transformado.",
				explanation: "Uma transformação afim positiva de pagamentos preserva a ordenação dos resultados, e aqui ela leva {u} a {a} vezes {u} mais {b}, que é {answer}.",
			},
		},
	},
	{
		id:    "games.nf.strict_dominance",
		label: "Dominância estrita e equilíbrios em estratégias dominantes",
		families: [3]family{
			{
				kind:   "nf_strict_dom_threshold",
				params: []param{r("b1", 1, 60), r("b2", 1, 60)},
				compute: func(p map[string]int) int {
					return maxInt(p["b1"], p["b2"]) + 1
				},
				question:    "A estratégia de linha B rende pagamento {b1} contra a coluna da esquerda e {b2} contra a coluna da direita. A estratégia de linha A rende o mesmo pagamento inteiro x contra ambas as colunas. Encontre o menor inteiro x para o qual A domina estritamente B.",
				explanation: "A dominância estrita exige que x supere tanto {b1} quanto {b2}. O menor inteiro estritamente acima de ambos é max({b1},{b2}) mais 1, que é igual a {answer}.",
			},
			{
				kind:   "nf_strict_dom_removed",
				params: []param{r("m", 3, 70), r("n", 3, 70)},
				compute: func(p map[string]int) int {
					return (p["m"] - 1) * (p["n"] - 1)
				},
				question:    "Um jogo de dois jogadores tem {m} linhas e {n} colunas. Eliminar uma estratégia estritamente dominada de cada jogador remove uma linha e uma coluna. Encontre o número de perfis de estratégias puras que permanecem.",
				explanation: "Após remover uma linha e uma coluna, o jogo reduzido tem {m} menos 1 linhas e {n} menos 1 colunas, então a contagem de perfis sobreviventes é ({m}-1)({n}-1) = {answer}.",
			},
			{
				kind:   "nf_strict_dom_payoff",
				params: []param{r("b1", 1, 60), r("b2", 1, 60), r("d1", 1, 30), r("d2", 1, 30)},
				compute: func(p map[string]int) int {
					return p["b1"] + p["b2"] + p["d1"] + p["d2"]
				},
				question:    "A linha B ganha {b1} contra a coluna da esquerda e {b2} contra a coluna da direita. A linha A ganha exatamente {d1} a mais contra a coluna da esquerda e {d2} a mais contra a coluna da direita. Encontre a soma dos dois pagamentos da linha A.",
				explanation: "A linha A ganha {b1}+{d1} contra a coluna da esquerda e {b2}+{d2} contra a coluna da direita. A soma deles é {answer}.",
			},
		},
	},
	{
		id:    "games.nf.weak_dominance",
		label: "Dominância fraca e eliminação iterada",
		families: [3]family{
			{
				kind:   "nf_weak_dom_min",
				params: []param{r("b1", 1, 40), r("d", 1, 40)},
				compute: func(p map[string]int) int {
					return p["b1"] + p["d"]
				},
				question:    "A linha B ganha {b1} contra a coluna da esquerda e {d} a mais que isso contra a coluna da direita. A linha A ganha o mesmo pagamento inteiro x contra ambas as colunas. Encontre o menor inteiro x para o qual A domina fracamente B com pelo menos uma desigualdade estrita.",
				explanation: "O pagamento de B na coluna da direita é {b1}+{d}. Para dominar fracamente, A deve alcançar esse pagamento maior, e em x = {b1}+{d} é estritamente melhor contra a coluna da esquerda, então o mínimo é {answer}.",
			},
			{
				kind:   "nf_weak_dom_survivors",
				params: []param{r("m", 4, 80), r("n", 4, 80)},
				compute: func(p map[string]int) int {
					return (p["m"] - 1) * (p["n"] - 1)
				},
				question:    "Um jogo começa com {m} linhas e {n} colunas. A eliminação iterada exclui uma linha fracamente dominada e uma coluna fracamente dominada. Encontre o número de perfis de estratégias puras que sobrevivem.",
				explanation: "Uma linha e uma coluna desaparecem, deixando {m}-1 linhas e {n}-1 colunas de perfis. O produto delas é {answer}.",
			},
			{
				kind:   "nf_weak_dom_actions",
				params: []param{r("t", 1, 20), r("e", 1, 30)},
				compute: func(p map[string]int) int {
					return p["t"] + p["e"]
				},
				question:    "Contra um conjunto de ações do oponente, a estratégia de linha A domina fracamente B, empatando em {t} ações e superando estritamente B em {e} ações. Encontre o número total de ações do oponente no conjunto.",
				explanation: "A dominância fraca particiona as ações em empates e vitórias estritas, então o total é {t}+{e} = {answer}.",
			},
		},
	},
	{
		id:    "games.nf.best_response",
		label: "Correspondências de melhor resposta",
		families: [3]family{
			{
				kind:   "nf_br_pure",
				params: []param{r("a", 1, 90), r("b", 1, 90), r("c", 1, 90), r("d", 1, 90)},
				compute: func(p map[string]int) int {
					return maxInt(p["a"], p["c"])
				},
				question:    "Um jogo dois por dois tem pagamentos da linha {a}, {b} na linha de cima e {c}, {d} na linha de baixo. O jogador da coluna escolhe a coluna da esquerda. Encontre o pagamento da melhor resposta do jogador da linha.",
				explanation: "Contra a coluna da esquerda o jogador da linha compara {a} com {c}. A melhor resposta rende o maior pagamento {answer}; os pagamentos da coluna da direita {b} e {d} são irrelevantes aqui.",
			},
			{
				kind:   "nf_br_mixed_payoff",
				params: []param{r("p10", 1, 9), r("x1", 1, 60), r("x2", 1, 60)},
				derive: func(p map[string]int) {
					p["p"] = 10 * p["p10"]
					p["a1"] = 10 * p["x1"]
					p["a2"] = 10 * p["x2"]
					del(p, "p10", "x1", "x2")
				},
				compute: func(p map[string]int) int {
					return (p["p"]*p["a1"] + (100-p["p"])*p["a2"]) / 100
				},
				question:    "Contra uma estratégia mista do oponente, a linha A ganha {a1} contra a coluna da esquerda e {a2} contra a coluna da direita. O oponente joga a coluna da esquerda {p} por cento das vezes. Encontre o pagamento esperado da linha A.",
				explanation: "O pagamento esperado é {p} por cento de {a1} mais a parcela restante de {a2}, que é igual a ({p}·{a1}+(100-{p})·{a2})/100 = {answer}.",
			},
			{
				kind:   "nf_br_threshold",
				params: []param{r("base1", 100, 300), r("base2", 100, 300), r("k", 1, 9)},
				derive: func(p map[string]int) {
					A1 := p["base1"] + 10*(10-p["k"])
					A2 := p["base2"] - 10*p["k"]
					B1 := p["base1"]
					B2 := p["base2"]
					p["A1"], p["A2"], p["B1"], p["B2"] = A1, A2, B1, B2
					del(p, "base1", "base2", "k")
				},
				compute: func(p map[string]int) int {
					return 100 * (p["B2"] - p["A2"]) / ((p["A1"] - p["B1"]) + (p["B2"] - p["A2"]))
				},
				question:    "A estratégia de linha A paga {A1} contra a coluna da esquerda e {A2} contra a coluna da direita, enquanto a estratégia de linha B paga {B1} contra a coluna da esquerda e {B2} contra a coluna da direita. Se o oponente joga a coluna da esquerda com probabilidade p por cento, encontre o menor inteiro p para o qual A é pelo menos tão boa quanto B.",
				explanation: "Igualando os pagamentos esperados de A e B, obtém-se p = 100·({B2}-{A2})/(({A1}-{B1})+({B2}-{A2})) = {answer} por cento. Acima desse limiar, A é a melhor resposta.",
			},
		},
	},
	{
		id:    "games.nf.pure_nash",
		label: "Equilíbrio de Nash em estratégias puras",
		families: [3]family{
			{
				kind:   "nf_nash_deviation_count",
				params: []param{r("a", 1, 60), r("b", 1, 60), r("c", 1, 60), r("d", 1, 60), r("e", 1, 60), r("f", 1, 60), r("g", 1, 60), r("h", 1, 60)},
				compute: func(p map[string]int) int {
					count := 0
					if p["c"] > p["a"] {
						count++
					}
					if p["f"] > p["e"] {
						count++
					}
					return count
				},
				question:    "Em um jogo dois por dois, os pares de pagamentos são ({a},{e}) no canto superior esquerdo, ({b},{f}) no canto superior direito, ({c},{g}) no canto inferior esquerdo e ({d},{h}) no canto inferior direito, com o pagamento da linha listado primeiro. Encontre o número de desvios unilaterais lucrativos disponíveis no perfil superior esquerdo.",
				explanation: "No perfil superior esquerdo, o jogador da linha pode trocar de linha para {c} em vez de {a}, e o jogador da coluna pode trocar de coluna para {f} em vez de {e}. Contando as melhorias estritas, obtém-se {answer}.",
			},
			{
				kind:   "nf_nash_pure_count",
				params: []param{r("a", 1, 50), r("b", 1, 50), r("c", 1, 50), r("d", 1, 50), r("e", 1, 50), r("f", 1, 50), r("g", 1, 50), r("h", 1, 50)},
				compute: func(p map[string]int) int {
					count := 0
					if p["a"] >= p["c"] && p["e"] >= p["f"] {
						count++
					}
					if p["b"] >= p["d"] && p["f"] >= p["e"] {
						count++
					}
					if p["c"] >= p["a"] && p["g"] >= p["h"] {
						count++
					}
					if p["d"] >= p["b"] && p["h"] >= p["g"] {
						count++
					}
					return count
				},
				question:    "Um jogo dois por dois tem pares de pagamentos ({a},{e}) no canto superior esquerdo, ({b},{f}) no canto superior direito, ({c},{g}) no canto inferior esquerdo e ({d},{h}) no canto inferior direito, com o pagamento da linha listado primeiro. Encontre o número de equilíbrios de Nash puros.",
				explanation: "Uma célula é um equilíbrio de Nash puro exatamente quando seu pagamento de linha é fracamente máximo naquela coluna e seu pagamento de coluna é fracamente máximo naquela linha. Verificando todas as quatro células, obtém-se {answer} equilíbrios.",
			},
			{
				kind:   "nf_nash_unique_payoff",
				params: []param{r("r2L", 1, 50), r("r2R", 1, 50), r("m1", 1, 30), r("m2", 1, 30), r("c2R1", 1, 50), r("c2R2", 1, 50), r("n1", 1, 30), r("n2", 1, 30)},
				derive: func(p map[string]int) {
					a := p["r2L"] + p["m1"]
					b := p["r2R"] + p["m2"]
					c := p["r2L"]
					d := p["r2R"]
					e := p["c2R1"] + p["n1"]
					f := p["c2R1"]
					g := p["c2R2"] + p["n2"]
					h := p["c2R2"]
					p["a"], p["b"], p["c"], p["d"] = a, b, c, d
					p["e"], p["f"], p["g"], p["h"] = e, f, g, h
					del(p, "r2L", "r2R", "m1", "m2", "c2R1", "c2R2", "n1", "n2")
				},
				compute: func(p map[string]int) int {
					return p["a"]
				},
				question:    "Em um jogo dois por dois, os pares de pagamentos são ({a},{e}) no canto superior esquerdo, ({b},{f}) no canto superior direito, ({c},{g}) no canto inferior esquerdo e ({d},{h}) no canto inferior direito, com o pagamento da linha listado primeiro. A linha 1 domina estritamente a linha 2 e a coluna 1 domina estritamente a coluna 2. Encontre o pagamento do jogador da linha no único equilíbrio de Nash puro.",
				explanation: "A dominância estrita seleciona a linha 1 para o jogador da linha e a coluna 1 para o jogador da coluna. O equilíbrio é a célula superior esquerda, onde o jogador da linha recebe {answer}.",
			},
		},
	},
	{
		id:    "games.nf.mixed_strategies",
		label: "Estratégias mistas e pagamentos esperados",
		families: [3]family{
			{
				kind:   "nf_mixed_expected",
				params: []param{r("p10", 1, 9), r("x1", 1, 50), r("x2", 1, 50)},
				derive: func(p map[string]int) {
					p["p"] = 10 * p["p10"]
					p["a1"] = 10 * p["x1"]
					p["a2"] = 10 * p["x2"]
					del(p, "p10", "x1", "x2")
				},
				compute: func(p map[string]int) int {
					return (p["p"]*p["a1"] + (100-p["p"])*p["a2"]) / 100
				},
				question:    "Um jogador da linha mistura entre duas estratégias puras, escolhendo a primeira com probabilidade {p} por cento. Contra a coluna escolhida pelo oponente, as duas estratégias pagam {a1} e {a2}. Encontre o pagamento esperado da estratégia mista.",
				explanation: "Ponderando os dois pagamentos pela probabilidade de mistura, obtém-se ({p}·{a1}+(100-{p})·{a2})/100 = {answer}.",
			},
			{
				kind:   "nf_mixed_both",
				params: []param{r("pp", 1, 9), r("qq", 1, 9), r("x1", 1, 30), r("x2", 1, 30), r("x3", 1, 30), r("x4", 1, 30)},
				derive: func(p map[string]int) {
					p["p"] = 10 * p["pp"]
					p["q"] = 10 * p["qq"]
					p["a11"] = 100 * p["x1"]
					p["a12"] = 100 * p["x2"]
					p["a21"] = 100 * p["x3"]
					p["a22"] = 100 * p["x4"]
					del(p, "pp", "qq", "x1", "x2", "x3", "x4")
				},
				compute: func(p map[string]int) int {
					return (p["p"]*p["q"]*p["a11"] + p["p"]*(100-p["q"])*p["a12"] + (100-p["p"])*p["q"]*p["a21"] + (100-p["p"])*(100-p["q"])*p["a22"]) / 10000
				},
				question:    "Um jogo dois por dois tem pagamentos de linha {a11} no canto superior esquerdo, {a12} no canto superior direito, {a21} no canto inferior esquerdo e {a22} no canto inferior direito. O jogador da linha escolhe a linha superior com probabilidade {p} por cento e o jogador da coluna escolhe a coluna esquerda com probabilidade {q} por cento. Encontre o pagamento esperado do jogador da linha.",
				explanation: "Multiplicando as quatro probabilidades das células pelos seus pagamentos de linha, obtém-se o valor esperado {answer}.",
			},
			{
				kind:   "nf_mixed_uniform",
				params: []param{r("a", 1, 50), r("n", 2, 30), r("d", 1, 30)},
				derive: func(p map[string]int) {
					p["b"] = 2 * p["d"]
					del(p, "d")
				},
				compute: func(p map[string]int) int {
					return p["a"] + (p["b"]/2)*(p["n"]-1)
				},
				question:    "Contra uma coluna fixa do oponente, um jogador da linha tem {n} estratégias puras. A primeira paga {a} e cada estratégia seguinte paga {b} a mais que a anterior. Encontre o pagamento esperado da estratégia mista uniforme sobre todas as {n} estratégias.",
				explanation: "A estratégia mista uniforme calcula a média de uma progressão aritmética com primeiro termo {a} e razão {b}. A média é {a}+{b}·({n}-1)/2 = {answer}.",
			},
		},
	},
	{
		id:    "games.nf.indifference_support",
		label: "Princípio da indiferença e enumeração de suportes",
		families: [3]family{
			{
				kind:   "nf_indiff_mix_percent",
				params: []param{r("base", 100, 300), r("k", 1, 9)},
				derive: func(p map[string]int) {
					base := p["base"]
					k := p["k"]
					p["A"] = base + 10*(10-k)
					p["B"] = base
					p["C"] = base
					p["D"] = base + 10*k
					del(p, "base", "k")
				},
				compute: func(p map[string]int) int {
					return 100 * (p["D"] - p["C"]) / ((p["A"] - p["C"]) + (p["D"] - p["B"]))
				},
				question:    "Em um jogo dois por dois, os pagamentos do jogador da coluna são {A}, {B} na linha superior e {C}, {D} na linha inferior. Encontre a probabilidade percentual na linha superior que torna o jogador da coluna indiferente entre as duas colunas.",
				explanation: "Igualando p{A}+(1-p){C} a p{B}+(1-p){D} e resolvendo para a porcentagem p, obtém-se 100·({D}-{C})/(({A}-{C})+({D}-{B})) = {answer} por cento.",
			},
			{
				kind:   "nf_indiff_support_pairs",
				params: []param{r("m", 2, 14), r("n", 2, 14)},
				compute: func(p map[string]int) int {
					return (ipow(2, p["m"]) - 1) * (ipow(2, p["n"]) - 1)
				},
				question:    "Um jogo de dois jogadores tem {m} estratégias para o jogador 1 e {n} estratégias para o jogador 2. Encontre o número de pares de suportes não vazios que a enumeração de suportes deve considerar.",
				explanation: "O jogador 1 tem 2 elevado a m-1 suportes não vazios e o jogador 2 tem 2 elevado a n-1 suportes não vazios. Multiplicando, obtém-se {answer} pares de suportes.",
			},
			{
				kind:   "nf_indiff_value",
				params: []param{r("v", 200, 400), r("u", 10, 20), r("w", 10, 20), r("rr", 1, 9), r("ss", 1, 9)},
				derive: func(p map[string]int) {
					v, u, w, rr, ss := p["v"], p["u"], p["w"], p["rr"], p["ss"]
					p["a"] = v + u*rr
					p["b"] = v - u*ss
					p["c"] = v - w*rr
					p["d"] = v + w*ss
					del(p, "v", "u", "w", "rr", "ss")
				},
				compute: func(p map[string]int) int {
					return (p["a"]*p["d"] - p["b"]*p["c"]) / (p["a"] - p["b"] - p["c"] + p["d"])
				},
				question:    "Um jogo de soma zero dois por dois tem pagamentos de linha {a}, {b} na linha superior e {c}, {d} na linha inferior. Encontre o valor do jogo.",
				explanation: "Para um jogo de soma zero dois por dois não degenerado, o valor é (ad-bc)/(a-b-c+d). Substituindo as entradas, obtém-se {answer}.",
			},
		},
	},
	{
		id:    "games.nf.nash_existence",
		label: "Teorema da existência de Nash para jogos finitos",
		families: [3]family{
			{
				kind:   "nf_exist_simplex_dim",
				params: []param{r("n", 2, 8), r("m", 2, 30)},
				compute: func(p map[string]int) int {
					return p["n"] * (p["m"] - 1)
				},
				question:    "Um jogo finito na forma normal tem {n} jogadores e cada jogador tem {m} estratégias puras. Encontre a dimensão do produto dos simplexos de estratégias mistas dos jogadores.",
				explanation: "O simplexo de estratégias mistas de cada jogador sobre {m} estratégias tem dimensão {m}-1. Entre {n} jogadores, o espaço produto tem dimensão {n}·({m}-1) = {answer}.",
			},
			{
				kind:   "nf_exist_degrees",
				params: []param{r("m", 2, 60), r("n", 2, 60)},
				compute: func(p map[string]int) int {
					return (p["m"] - 1) + (p["n"] - 1)
				},
				question:    "Um jogo finito de dois jogadores dá ao jogador 1 {m} estratégias puras e ao jogador 2 {n} estratégias puras. Encontre o número total de parâmetros de probabilidade livres necessários para especificar um par de estratégias completamente mistas.",
				explanation: "O jogador 1 tem {m}-1 probabilidades livres e o jogador 2 tem {n}-1. A soma delas é {answer}.",
			},
			{
				kind:   "nf_exist_profiles3",
				params: []param{r("a", 2, 20), r("b", 2, 20), r("c", 2, 20)},
				compute: func(p map[string]int) int {
					return p["a"] * p["b"] * p["c"]
				},
				question:    "Um jogo finito de três jogadores tem {a} estratégias para o jogador 1, {b} para o jogador 2 e {c} para o jogador 3. Encontre o número de perfis de estratégias puras.",
				explanation: "As escolhas independentes dos três jogadores se multiplicam, dando {a}·{b}·{c} = {answer} perfis puros.",
			},
		},
	},
	{
		id:    "games.nf.correlated_equilibrium",
		label: "Equilíbrio correlacionado e restrições lineares",
		families: [3]family{
			{
				kind:   "nf_ce_missing_prob",
				params: []param{r("a", 5, 30), r("b", 5, 30), r("c", 5, 30)},
				compute: func(p map[string]int) int {
					return 100 - p["a"] - p["b"] - p["c"]
				},
				question:    "Um mediador correlaciona um jogo dois por dois atribuindo probabilidades {a}, {b} e {c} por cento a três resultados. Encontre a probabilidade percentual atribuída ao quarto resultado.",
				explanation: "A distribuição deve somar 100 por cento, então a probabilidade restante é 100-{a}-{b}-{c} = {answer} por cento.",
			},
			{
				kind:   "nf_ce_constraints",
				params: []param{r("n", 2, 6), r("m", 2, 12)},
				compute: func(p map[string]int) int {
					return p["n"] * p["m"] * (p["m"] - 1)
				},
				question:    "Um equilíbrio correlacionado é definido para {n} jogadores, cada um com {m} ações. Encontre o número de restrições de obediência que devem ser satisfeitas.",
				explanation: "Cada jogador tem {m} recomendações possíveis e {m}-1 desvios alternativos para cada recomendação. Entre {n} jogadores, a contagem é {n}·{m}·({m}-1) = {answer}.",
			},
			{
				kind:   "nf_ce_expected_payoff",
				params: []param{r("a", 1, 98), r("b", 1, 98), r("c", 1, 98), r("x1", 1, 30), r("x2", 1, 30), r("x3", 1, 30), r("x4", 1, 30)},
				derive: func(p map[string]int) {
					c1, c2, c3 := sortThree(p["a"], p["b"], p["c"])
					p["p11"] = c1
					p["p12"] = c2 - c1
					p["p21"] = c3 - c2
					p["p22"] = 100 - c3
					p["u11"] = 100 * p["x1"]
					p["u12"] = 100 * p["x2"]
					p["u21"] = 100 * p["x3"]
					p["u22"] = 100 * p["x4"]
					del(p, "a", "b", "c", "x1", "x2", "x3", "x4")
				},
				compute: func(p map[string]int) int {
					return (p["p11"]*p["u11"] + p["p12"]*p["u12"] + p["p21"]*p["u21"] + p["p22"]*p["u22"]) / 100
				},
				question:    "Um mediador recomenda resultados em um jogo dois por dois com probabilidades {p11}, {p12}, {p21} e {p22} por cento. Os pagamentos do jogador da linha nos quatro resultados são {u11}, {u12}, {u21} e {u22}. Encontre o pagamento esperado do jogador da linha.",
				explanation: "Ponderar o pagamento de cada linha pela sua probabilidade de resultado e dividir por 100 dá {answer}.",
			},
		},
	},
	{
		id:    "games.nf.potential_congestion",
		label: "Jogos potenciais e equilíbrios de congestionamento",
		families: [3]family{
			{
				kind:   "nf_pot_cost_change",
				params: []param{r("a", 2, 20), r("k", 2, 30), r("j", 1, 30)},
				compute: func(p map[string]int) int {
					return p["a"] * (p["j"] + 1 - p["k"])
				},
				question:    "Um recurso de congestionamento com latência igual a {a} vezes o seu número de usuários atualmente atende {k} jogadores. Um jogador considera mudar para um segundo recurso com a mesma regra de latência que atualmente atende {j} jogadores. Encontre a variação no custo desse jogador ao mudar.",
				explanation: "Antes de mudar, o custo é {a}·{k}. Após a mudança, o novo recurso tem {j}+1 usuários e custo {a}·({j}+1). A variação é {answer}.",
			},
			{
				kind:   "nf_pot_total_cost",
				params: []param{r("a", 2, 20), r("b", 2, 20), r("k1", 1, 30), r("k2", 1, 30)},
				compute: func(p map[string]int) int {
					return p["a"]*p["k1"]*p["k1"] + p["b"]*p["k2"]*p["k2"]
				},
				question:    "O recurso 1 tem {k1} usuários e latência {a} vezes o seu número de usuários. O recurso 2 tem {k2} usuários e latência {b} vezes o seu número de usuários. Encontre o custo total de latência somado sobre todos os usuários.",
				explanation: "Cada um dos {k1} usuários paga {a}·{k1} e cada um dos {k2} usuários paga {b}·{k2}. O total é {a}·{k1} ao quadrado + {b}·{k2} ao quadrado = {answer}.",
			},
			{
				kind:   "nf_pot_rosenthal",
				params: []param{r("a", 2, 20), r("b", 2, 20), r("k1", 1, 30), r("k2", 1, 30)},
				compute: func(p map[string]int) int {
					return p["a"]*p["k1"]*(p["k1"]+1)/2 + p["b"]*p["k2"]*(p["k2"]+1)/2
				},
				question:    "Em um jogo de congestionamento com dois recursos, o recurso 1 tem inclinação de latência {a} e {k1} usuários, enquanto o recurso 2 tem inclinação {b} e {k2} usuários. Encontre o valor da função potencial exata de Rosenthal.",
				explanation: "O potencial de Rosenthal soma as inclinações de cada recurso sobre as contagens de usuários de 1 até k. Aqui é {a}·{k1}·({k1}+1)/2 + {b}·{k2}·({k2}+1)/2 = {answer}.",
			},
		},
	},
}
