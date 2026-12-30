package gametheory

func pivotal3(weights [3]int, player, quota int) int {
	others := [2]int{}
	idx := 0
	for i := 0; i < 3; i++ {
		if i != player {
			others[idx] = weights[i]
			idx++
		}
	}
	count := 0
	for mask := 0; mask < 4; mask++ {
		sum := 0
		if mask&1 != 0 {
			sum += others[0]
		}
		if mask&2 != 0 {
			sum += others[1]
		}
		if sum < quota && sum+weights[player] >= quota {
			count++
		}
	}
	return count
}

var cooperativeConcepts = []concept{
	{
		id:    "games.coop.tu_games",
		label: "Jogos de coalizão com utilidade transferível",
		families: [3]family{
			{
				kind:   "coop_tu_coalition_value",
				params: []param{r("a", 1, 50), r("b", 1, 30), r("k", 2, 50)},
				compute: func(p map[string]int) int {
					return p["a"]*p["k"] + p["b"]*p["k"]*(p["k"]-1)/2
				},
				question:    "Um jogo de utilidade transferível atribui a uma coalizão S o valor v(S) igual a {a} vezes seu tamanho mais {b} vezes o número de pares não ordenados dentro de S. Encontre v(S) para uma coalizão de {k} jogadores.",
				explanation: "A coalizão tem {k} membros e {k}·({k}-1)/2 pares não ordenados. Substituindo, obtém-se {a}·{k}+{b}·{k}·({k}-1)/2 = {answer}.",
			},
			{
				kind:   "coop_tu_cost_saving",
				params: []param{r("F", 10, 500), r("m", 1, 50), r("k", 2, 30)},
				compute: func(p map[string]int) int {
					return p["k"]*p["F"] - p["F"]
				},
				question:    "Um jogo de custo com utilidade transferível atribui a uma coalizão S o custo {F} mais {m} por membro. Encontre a economia de custo ao formar uma coalizão de {k} jogadores em relação a todos os {k} jogadores agindo como singletons.",
				explanation: "Os custos dos singletons somam {k}·({F}+{m}) enquanto a coalizão custa {F}+{m}·{k}. A diferença é {k}·{F}-{F} = {answer}; o custo marginal {m} se cancela.",
			},
			{
				kind:   "coop_tu_distinguished_containing",
				params: []param{r("k", 1, 4), r("d", 0, 10)},
				derive: func(p map[string]int) {
					p["n"] = p["k"] + p["d"]
					del(p, "d")
				},
				compute: func(p map[string]int) int {
					return ipow(2, p["n"]-p["k"])
				},
				question:    "Um jogo de utilidade transferível tem {n} jogadores, dos quais {k} são distinguidos. Encontre o número de coalizões que contêm todos os {k} jogadores distinguidos.",
				explanation: "Cada um dos outros {n}-{k} jogadores pode ser incluído ou excluído independentemente, então a contagem é 2 elevado a ({n}-{k}) = {answer}.",
			},
		},
	},
	{
		id:    "games.coop.core_imputations",
		label: "Imputações e o núcleo de um jogo de coalizão",
		families: [3]family{
			{
				kind:   "coop_core_max_x3",
				params: []param{r("v1", 1, 100), r("v2", 1, 100), r("v3", 1, 100), r("s", 1, 300)},
				derive: func(p map[string]int) {
					p["V"] = p["v1"] + p["v2"] + p["v3"] + p["s"]
					del(p, "s")
				},
				compute: func(p map[string]int) int {
					return p["V"] - p["v1"] - p["v2"]
				},
				question:    "Um jogo cooperativo de três jogadores tem valor da grande coalizão {V} e valores de singletons {v1}, {v2} e {v3}. Encontre o maior pagamento que o jogador 3 pode receber em uma imputação que seja eficiente e individualmente racional para os jogadores 1 e 2.",
				explanation: "A eficiência dá x3 = {V}-x1-x2. Os menores pagamentos permitidos aos jogadores 1 e 2 são {v1} e {v2}, então o maior x3 é {V}-{v1}-{v2} = {answer}, que é pelo menos {v3}.",
			},
			{
				kind:   "coop_core_min_x2",
				params: []param{r("v12", 20, 200), r("x1", 1, 150), r("v2", 10, 50)},
				compute: func(p map[string]int) int {
					return maxInt(p["v12"]-p["x1"], p["v2"])
				},
				question:    "Em um jogo cooperativo de três jogadores, a coalizão dos jogadores 1 e 2 tem valor {v12}, o jogador 1 recebe {x1} e o jogador 2 tem valor de singleton {v2}. Encontre o menor pagamento ao jogador 2 que satisfaz tanto a racionalidade individual quanto a restrição do núcleo para sua coalizão de par.",
				explanation: "A racionalidade individual exige x2 pelo menos {v2}, e a restrição do núcleo x1+x2 pelo menos {v12} exige x2 pelo menos {v12}-{x1}. O limite inferior mais restritivo é {answer}.",
			},
			{
				kind:   "coop_core_min_grand",
				params: []param{r("p2", 1, 200)},
				derive: func(p map[string]int) {
					p["p"] = 2 * p["p2"]
					del(p, "p2")
				},
				compute: func(p map[string]int) int {
					return 3 * p["p"] / 2
				},
				question:    "Um jogo cooperativo simétrico de três jogadores dá a cada coalizão de dois jogadores o valor {p}. Encontre o valor mínimo inteiro da grande coalizão para o qual a divisão igualitária está no núcleo.",
				explanation: "Sob a divisão igualitária, um par recebe dois terços do valor da grande coalizão V, e o núcleo exige que 2V/3 seja pelo menos {p}. Assim, V deve ser pelo menos 3·{p}/2 = {answer}.",
			},
		},
	},
	{
		id:    "games.coop.bondareva_shapley",
		label: "Coleções balanceadas e o teorema de Bondareva-Shapley",
		families: [3]family{
			{
				kind:   "coop_bs_balanced_weight",
				params: []param{r("p2", 1, 150)},
				derive: func(p map[string]int) {
					p["p"] = 2 * p["p2"]
					del(p, "p2")
				},
				compute: func(p map[string]int) int {
					return 3 * p["p"] / 2
				},
				question:    "Considere a coleção balanceada que atribui peso 1/2 a cada uma das três coalizões de dois jogadores de um jogo de três jogadores. Cada par tem valor {p}. Encontre a soma ponderada dos valores das coalizões na desigualdade de Bondareva-Shapley.",
				explanation: "Três pares, cada um com peso 1/2 e valor {p}, então a soma ponderada é 3·{p}/2 = {answer}.",
			},
			{
				kind:   "coop_bs_surplus",
				params: []param{r("p2", 1, 100), r("V", 1, 600)},
				derive: func(p map[string]int) {
					p["p"] = 2 * p["p2"]
					del(p, "p2")
				},
				compute: func(p map[string]int) int {
					return p["V"] - 3*p["p"]/2
				},
				question:    "Um jogo de três jogadores tem valor da grande coalizão {V} e cada par tem valor {p}. Para a coleção balanceada com peso 1/2 em cada par, encontre o valor da grande coalizão menos a soma ponderada dos valores dos pares.",
				explanation: "A soma ponderada dos pares é 3·{p}/2. Subtraindo-a de {V} obtém-se {answer}; um valor não negativo significa que essa desigualdade balanceada é válida.",
			},
			{
				kind:   "coop_bs_gap",
				params: []param{r("p2", 1, 100), r("V", 1, 600)},
				derive: func(p map[string]int) {
					p["p"] = 2 * p["p2"]
					del(p, "p2")
				},
				compute: func(p map[string]int) int {
					return maxInt(0, 3*p["p"]/2-p["V"])
				},
				question:    "Um jogo de três jogadores tem valores de pares {p} e valor da grande coalizão {V}. Encontre o aumento mínimo no valor da grande coalizão necessário para satisfazer a desigualdade de Bondareva-Shapley para a coleção balanceada que coloca peso 1/2 em cada par.",
				explanation: "A desigualdade exige que {V} seja pelo menos 3·{p}/2. A diferença, limitada a zero, é {answer}.",
			},
		},
	},
	{
		id:    "games.coop.shapley_value",
		label: "Valor de Shapley e contribuições marginais",
		families: [3]family{
			{
				kind:   "coop_shapley_3player",
				params: []param{r("x1", 1, 20), r("x2", 1, 20), r("x3", 1, 20), r("x12", 1, 20), r("x13", 1, 20), r("x23", 1, 20), r("xN", 1, 20)},
				derive: func(p map[string]int) {
					for _, key := range []string{"x1", "x2", "x3", "x12", "x13", "x23", "xN"} {
						p["v"+key[1:]] = 6 * p[key]
						delete(p, key)
					}
				},
				compute: func(p map[string]int) int {
					return (2*p["v1"] + (p["v12"] - p["v2"]) + (p["v13"] - p["v3"]) + 2*(p["vN"]-p["v23"])) / 6
				},
				question:    "Um jogo de utilidade transferível de três jogadores tem v(1)={v1}, v(2)={v2}, v(3)={v3}, v(12)={v12}, v(13)={v13}, v(23)={v23} e v(123)={vN}. Encontre o valor de Shapley do jogador 1.",
				explanation: "O valor de Shapley do jogador 1 faz a média das contribuições marginais com pesos determinados pelas posições na ordenação. O cálculo dá {answer}.",
			},
			{
				kind:   "coop_shapley_quadratic",
				params: []param{r("a", 1, 100), r("b", 1, 50), r("n", 2, 20)},
				compute: func(p map[string]int) int {
					return p["a"] + p["b"]*p["n"]
				},
				question:    "Um jogo de utilidade transferível de {n} jogadores dá a cada coalizão S o valor {a} vezes o tamanho de S mais {b} vezes o quadrado do tamanho de S. Encontre o valor de Shapley de qualquer jogador.",
				explanation: "Adicionar um jogador a uma coalizão de tamanho k contribui com {a}+{b}·(2k+1). Em uma ordenação aleatória, k é uniforme de 0 a {n}-1, e a média de 2k+1 dá {n}. Assim, cada jogador recebe {a}+{b}·{n} = {answer}.",
			},
			{
				kind:   "coop_shapley_linearity",
				params: []param{r("a", 1, 200), r("b", 1, 200)},
				compute: func(p map[string]int) int {
					return p["a"] + p["b"]
				},
				question:    "O jogador 1 tem valor de Shapley {a} no jogo v e valor de Shapley {b} no jogo w. Encontre o valor de Shapley do jogador 1 no jogo soma v+w.",
				explanation: "O valor de Shapley é linear na função característica, então os valores se somam: {a}+{b} = {answer}.",
			},
		},
	},
	{
		id:    "games.coop.banzhaf_index",
		label: "Jogos de votação ponderada e índice de poder de Banzhaf",
		families: [3]family{
			{
				kind:   "coop_banzhaf_pivotal_count",
				params: []param{r("w1", 1, 10), r("w2", 1, 10), r("w3", 1, 10), r("q", 2, 25)},
				derive: func(p map[string]int) {
					total := p["w1"] + p["w2"] + p["w3"]
					if p["q"] > total {
						p["q"] = total
					}
				},
				compute: func(p map[string]int) int {
					return pivotal3([3]int{p["w1"], p["w2"], p["w3"]}, 0, p["q"])
				},
				question:    "Um jogo de votação ponderada tem pesos de jogadores {w1}, {w2} e {w3} com quota {q}. Encontre a contagem bruta de pivô de Banzhaf do jogador 1, o número de coalizões dos outros jogadores para as quais o jogador 1 é pivô.",
				explanation: "O jogador 1 é pivô para uma coalizão dos outros quando o peso combinado deles é menor que {q} mas adicionar {w1} atinge ou ultrapassa {q}. Enumerar as quatro coalizões dos jogadores 2 e 3 dá {answer}.",
			},
			{
				kind:   "coop_banzhaf_total_pivotal",
				params: []param{r("w1", 1, 8), r("w2", 1, 8), r("w3", 1, 8), r("q", 2, 20)},
				derive: func(p map[string]int) {
					total := p["w1"] + p["w2"] + p["w3"]
					if p["q"] > total {
						p["q"] = total
					}
				},
				compute: func(p map[string]int) int {
					w := [3]int{p["w1"], p["w2"], p["w3"]}
					return pivotal3(w, 0, p["q"]) + pivotal3(w, 1, p["q"]) + pivotal3(w, 2, p["q"])
				},
				question:    "Um jogo de votação ponderada tem pesos {w1}, {w2} e {w3} com quota {q}. Encontre a contagem bruta total de pivô de Banzhaf somada sobre todos os três jogadores.",
				explanation: "Para cada jogador, conte as coalizões dos outros dois que ficam abaixo de {q} mas atingem {q} quando esse jogador se junta. Somando as três contagens brutas obtém-se {answer}.",
			},
			{
				kind:   "coop_banzhaf_index_percent",
				params: []param{r("w1", 1, 8), r("w2", 1, 8), r("w3", 1, 8), r("q", 2, 20)},
				derive: func(p map[string]int) {
					total := p["w1"] + p["w2"] + p["w3"]
					if p["q"] > total {
						p["q"] = total
					}
				},
				compute: func(p map[string]int) int {
					w := [3]int{p["w1"], p["w2"], p["w3"]}
					raw1 := pivotal3(w, 0, p["q"])
					total := raw1 + pivotal3(w, 1, p["q"]) + pivotal3(w, 2, p["q"])
					if total == 0 {
						return 0
					}
					return (100*raw1 + total/2) / total
				},
				question:    "Um jogo de votação ponderada tem pesos {w1}, {w2} e {w3} com quota {q}. Encontre o índice de poder de Banzhaf normalizado do jogador 1 expresso como porcentagem arredondada para o inteiro mais próximo.",
				explanation: "A contagem pivotal bruta do Jogador 1 é dividida pela soma das três contagens pivotais brutas e multiplicada por 100. O arredondamento para o percentual inteiro mais próximo dá {answer} por cento.",
			},
		},
	},
	{
		id:    "games.coop.nucleolus",
		label: "Vetores de excesso e o nucleolus",
		families: [3]family{
			{
				kind:   "coop_nuc_excess",
				params: []param{r("vS", 1, 200), r("x1", 1, 100), r("x2", 1, 100)},
				compute: func(p map[string]int) int {
					return p["vS"] - p["x1"] - p["x2"]
				},
				question:    "Uma coalizão S tem valor {vS} e uma alocação dá a seus dois membros {x1} e {x2}. Encontre o excesso e(S,x) = v(S) - x(S) da coalizão.",
				explanation: "A coalizão recebe {x1}+{x2}, então seu excesso é {vS}-({x1}+{x2}) = {answer}.",
			},
			{
				kind:   "coop_nuc_least_core_excess",
				params: []param{r("p", 1, 100), r("v3", 1, 100)},
				derive: func(p map[string]int) {
					p["V"] = 3 * p["v3"]
					del(p, "v3")
				},
				compute: func(p map[string]int) int {
					return p["p"] - 2*p["V"]/3
				},
				question:    "Um jogo simétrico de três jogadores tem valor da grande coalizão {V} e todo par tem valor {p}. Sob a alocação de divisão igualitária, encontre o excesso de uma coalizão de dois jogadores.",
				explanation: "Cada jogador recebe {V}/3, então um par recebe 2·{V}/3. Seu excesso é {p}-2·{V}/3 = {answer}.",
			},
			{
				kind:   "coop_nuc_symmetric_share",
				params: []param{r("k", 1, 100), r("n", 2, 12)},
				derive: func(p map[string]int) {
					p["V"] = p["k"] * p["n"]
					del(p, "k")
				},
				compute: func(p map[string]int) int {
					return p["V"] / p["n"]
				},
				question:    "Em um jogo simétrico de {n} jogadores com utilidade transferível e valor da grande coalizão {V}, encontre o pagamento que cada jogador recebe sob o nucleolus.",
				explanation: "A simetria faz o nucleolus ser a divisão igualitária do valor da grande coalizão, então cada um dos {n} jogadores recebe {V}/{n} = {answer}.",
			},
		},
	},
	{
		id:    "games.coop.convex_games",
		label: "Jogos cooperativos convexos supermodulares",
		families: [3]family{
			{
				kind:   "coop_convex_marginal",
				params: []param{r("a", 1, 100), r("b", 1, 50), r("k", 0, 50)},
				compute: func(p map[string]int) int {
					return p["a"] + p["b"]*(2*p["k"]+1)
				},
				question:    "Um jogo cooperativo convexo dá a cada coalizão S o valor {a} vezes seu tamanho mais {b} vezes o quadrado de seu tamanho. Encontre a contribuição marginal de um novo jogador para uma coalizão existente de tamanho {k}.",
				explanation: "A diferença v(S união i)-v(S) com |S|={k} é {a}+{b}·((k+1) ao quadrado-k ao quadrado) = {a}+{b}·(2·{k}+1) = {answer}.",
			},
			{
				kind:   "coop_convex_shapley",
				params: []param{r("a", 1, 100), r("b", 1, 50), r("n", 2, 20)},
				compute: func(p map[string]int) int {
					return p["a"] + p["b"]*p["n"]
				},
				question:    "Um jogo convexo de {n} jogadores atribui à coalizão S o valor {a} vezes seu tamanho mais {b} vezes seu tamanho ao quadrado. Encontre o valor de Shapley de qualquer jogador.",
				explanation: "Fazendo a média das contribuições marginais crescentes {a}+{b}·(2k+1) para k de 0 a {n}-1 obtém-se {a}+{b}·{n} = {answer}.",
			},
			{
				kind:   "coop_convex_core_slack",
				params: []param{r("b", 1, 50), r("k", 1, 30), r("d", 1, 30)},
				derive: func(p map[string]int) {
					p["n"] = p["k"] + p["d"]
					del(p, "d")
				},
				compute: func(p map[string]int) int {
					return p["b"] * p["k"] * (p["n"] - p["k"])
				},
				question:    "Um jogo convexo de {n} jogadores dá à coalizão S o valor a·|S|+{b}·|S| ao quadrado e dá a cada jogador seu pagamento de Shapley. Encontre o excedente de uma coalizão de {k} jogadores sobre o valor v(S) que ela poderia obter sozinha.",
				explanation: "Cada jogador recebe a+{b}·{n}, então a coalizão recebe {k}·(a+{b}·{n}). Subtraindo a·{k}+{b}·{k} ao quadrado resta {b}·{k}·({n}-{k}) = {answer}.",
			},
		},
	},
	{
		id:    "games.coop.stable_matching",
		label: "Emparelhamento bilateral e aceitação diferida de Gale-Shapley",
		families: [3]family{
			{
				kind:   "coop_match_partial_matching",
				params: []param{r("n", 2, 6), r("d", 0, 40)},
				derive: func(p map[string]int) {
					p["m"] = p["n"] + p["d"]
					del(p, "d")
				},
				compute: func(p map[string]int) int {
					return falling(p["m"], p["n"])
				},
				question:    "Um mercado de emparelhamento um a um tem {n} homens e {m} mulheres. Encontre o número de emparelhamentos que associam cada homem a uma mulher distinta.",
				explanation: "O primeiro homem tem {m} escolhas, o próximo tem {m}-1 e assim por diante para {n} homens. Esse produto decrescente é igual a {answer}.",
			},
			{
				kind:   "coop_match_blocking_pairs",
				params: []param{r("n", 2, 150)},
				compute: func(p map[string]int) int {
					return p["n"] * (p["n"] - 1)
				},
				question:    "Um emparelhamento estável associou todos os {n} homens a {n} mulheres. Encontre o número de pares homem-mulher não emparelhados que poderiam potencialmente bloquear o emparelhamento.",
				explanation: "Há {n}·{n} pares homem-mulher no total, dos quais {n} estão emparelhados. Os {n}·{n}-{n} = {answer} pares restantes são os candidatos a bloquear.",
			},
			{
				kind:   "coop_match_max_proposals",
				params: []param{r("n", 2, 150)},
				compute: func(p map[string]int) int {
					return p["n"] * p["n"]
				},
				question:    "A aceitação diferida de Gale-Shapley é executada com {n} homens e {n} mulheres, e nenhum homem propõe à mesma mulher duas vezes. Encontre o limite superior do número total de propostas.",
				explanation: "Cada um dos {n} homens pode propor a no máximo {n} mulheres uma vez cada, então o número total de propostas é no máximo {n}·{n} = {answer}.",
			},
		},
	},
	{
		id:    "games.coop.top_trading_cycles",
		label: "Alocação de casas e ciclos de troca principais",
		families: [3]family{
			{
				kind:   "coop_ttc_remaining_agents",
				params: []param{r("k", 1, 50), r("r", 1, 50)},
				derive: func(p map[string]int) {
					p["n"] = p["k"] + p["r"]
					del(p, "r")
				},
				compute: func(p map[string]int) int {
					return p["n"] - p["k"]
				},
				question:    "Em um mercado de ciclos de troca principais com {n} agentes, o primeiro ciclo identificado pelo algoritmo contém {k} agentes. Encontre o número de agentes que ainda aguardam uma casa após a remoção desse ciclo.",
				explanation: "O ciclo atribui casas a seus {k} membros e os remove, deixando {n}-{k} = {answer} agentes.",
			},
			{
				kind:   "coop_ttc_assignments",
				params: []param{r("n", 2, 5), r("d", 0, 40)},
				derive: func(p map[string]int) {
					p["m"] = p["n"] + p["d"]
					del(p, "d")
				},
				compute: func(p map[string]int) int {
					return falling(p["m"], p["n"])
				},
				question:    "Um problema de alocação de casas tem {m} casas e {n} agentes, e cada agente deve receber uma casa distinta. Encontre o número de atribuições possíveis.",
				explanation: "Os agentes recebem casas distintas, então o número de atribuições é {m}·({m}-1)·... com {n} fatores, que é igual a {answer}.",
			},
			{
				kind:   "coop_ttc_preference_lists",
				params: []param{r("k", 2, 5), r("d", 0, 30)},
				derive: func(p map[string]int) {
					p["m"] = p["k"] + p["d"]
					del(p, "d")
				},
				compute: func(p map[string]int) int {
					return falling(p["m"], p["k"])
				},
				question:    "Um mercado de alocação de casas tem {m} casas, e um participante de ciclos de troca principais envia uma lista ordenada de {k} casas distintas. Encontre o número de listas ordenadas possíveis.",
				explanation: "Escolher uma lista ordenada de {k} casas distintas entre {m} dá {m}·({m}-1)·... com {k} fatores, que é {answer}.",
			},
		},
	},
	{
		id:    "games.coop.coalition_formation",
		label: "Jogos hedônicos e estabilidade da estrutura de coalizões",
		families: [3]family{
			{
				kind:   "coop_coal_per_member",
				params: []param{r("a", 1, 100), r("b", 1, 40), r("k", 2, 60)},
				compute: func(p map[string]int) int {
					return p["a"] + p["b"]*p["k"]
				},
				question:    "Em um jogo hedônico, uma coalizão de tamanho {k} gera valor total {a}·{k}+{b}·{k} ao quadrado e o divide igualmente entre seus membros. Encontre o pagamento de cada membro.",
				explanation: "O valor total é {k}·({a}+{b}·{k}), então dividir igualmente entre {k} membros dá {a}+{b}·{k} = {answer}.",
			},
			{
				kind:   "coop_coal_deviation_gain",
				params: []param{r("B", 100, 1000), r("C", 1, 50), r("k", 2, 60)},
				compute: func(p map[string]int) int {
					return (p["B"] - p["C"]) - (p["B"] - p["C"]*p["k"])
				},
				question:    "Um jogador em uma coalizão de tamanho {k} recebe pagamento {B}-{C}·{k}. Sair forma uma coalizão unitária com pagamento {B}-{C}. Encontre o ganho de pagamento ao sair da coalizão.",
				explanation: "O pagamento unitário menos o pagamento atual é ({B}-{C})-({B}-{C}·{k}) = {C}·({k}-1) = {answer}.",
			},
			{
				kind:   "coop_coal_structure_count",
				params: []param{r("k", 2, 20), r("q", 2, 60)},
				derive: func(p map[string]int) {
					p["n"] = p["k"] * p["q"]
					del(p, "q")
				},
				compute: func(p map[string]int) int {
					return p["n"] / p["k"]
				},
				question:    "Uma estrutura de coalizão particiona {n} jogadores em coalizões disjuntas de tamanho {k}. Encontre o número de coalizões na estrutura.",
				explanation: "Dividir os {n} jogadores em grupos de {k} produz {n}/{k} = {answer} coalizões.",
			},
		},
	},
}
