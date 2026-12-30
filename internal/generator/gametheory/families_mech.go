package gametheory

var mechanismsConcepts = []concept{
	{
		id:    "games.mech.social_choice",
		label: "Regras de escolha social e o paradoxo de Condorcet",
		families: [3]family{
			{
				kind:   "mech_sc_pairwise_count",
				params: []param{r("m", 3, 150)},
				compute: func(p map[string]int) int {
					return choose(p["m"], 2)
				},
				question:    "Um problema de escolha social tem {m} alternativas. Encontre o número de disputas majoritárias pareadas não ordenadas que devem ser resolvidas.",
				explanation: "Cada par não ordenado de alternativas gera uma disputa pareada, então a contagem é {m}·({m}-1)/2 = {answer}.",
			},
			{
				kind:   "mech_sc_borda_points",
				params: []param{r("r", 1, 100), r("d", 0, 50)},
				derive: func(p map[string]int) {
					p["m"] = p["r"] + p["d"]
					del(p, "d")
				},
				compute: func(p map[string]int) int {
					return p["m"] - p["r"]
				},
				question:    "Em uma eleição por contagem de Borda com {m} candidatos, o candidato classificado na posição {r}, contando a partir de 1, recebe pontos iguais ao número de candidatos abaixo dele. Encontre sua pontuação de Borda.",
				explanation: "O candidato em primeiro lugar recebe {m}-1 pontos e a pontuação cai uma unidade por posição. Na posição {r}, a pontuação é {m}-{r} = {answer}.",
			},
			{
				kind:   "mech_sc_pairwise_margin",
				params: []param{r("a", 5, 44), r("b", 5, 44)},
				derive: func(p map[string]int) {
					p["c"] = 100 - p["a"] - p["b"]
				},
				compute: func(p map[string]int) int {
					return p["a"] + p["c"] - p["b"]
				},
				question:    "Em uma eleição com três alternativas, {a} por cento dos eleitores ordenam A acima de B acima de C, {b} por cento ordenam B acima de C acima de A e {c} por cento ordenam C acima de A acima de B. Encontre a margem de maioria pareada de A sobre B em pontos percentuais.",
				explanation: "Os eleitores do primeiro e do terceiro tipos preferem A a B, totalizando {a}+{c} por cento, enquanto {b} por cento preferem B a A. A margem é {a}+{c}-{b} = {answer} pontos percentuais.",
			},
		},
	},
	{
		id:    "games.mech.arrow_impossibility",
		label: "Teorema da impossibilidade de Arrow",
		families: [3]family{
			{
				kind:   "mech_arrow_pairwise_checks",
				params: []param{r("m", 3, 500)},
				compute: func(p map[string]int) int {
					return p["m"] * (p["m"] - 1)
				},
				question:    "O axioma da independência de alternativas irrelevantes de Arrow restringe como a ordenação social de cada par de alternativas depende das ordenações individuais. Com {m} alternativas, encontre o número de pares ordenados de alternativas distintas sujeitos a esse axioma.",
				explanation: "Cada uma das {m} alternativas pode ser pareada com qualquer uma das outras {m}-1 em ordem, então a contagem é {m}·({m}-1) = {answer}.",
			},
			{
				kind:   "mech_arrow_rank_position_count",
				params: []param{r("m", 3, 12), r("r", 1, 12)},
				derive: func(p map[string]int) {
					if p["r"] > p["m"] {
						p["r"] = p["m"]
					}
				},
				compute: func(p map[string]int) int {
					return fact(p["m"] - 1)
				},
				question:    "Entre todas as ordenações estritas de {m} alternativas, encontre o número daquelas que colocam uma alternativa designada na posição {r}, contando a partir do topo.",
				explanation: "Fixar a alternativa designada na posição {r} deixa as {m}-1 alternativas restantes para serem ordenadas arbitrariamente, dando ({m}-1)! = {answer} ordenações.",
			},
			{
				kind:   "mech_arrow_dictators",
				params: []param{r("n", 2, 500)},
				compute: func(p map[string]int) int {
					return p["n"]
				},
				question:    "O teorema de Arrow diz que, com pelo menos três alternativas, uma função de bem-estar social que satisfaça unanimidade e independência de alternativas irrelevantes deve ser ditatorial. Com {n} eleitores, encontre o número de funções de bem-estar social ditatoriais obteníveis escolhendo um eleitor como ditador.",
				explanation: "Cada escolha possível de ditador entre os {n} eleitores define uma função de bem-estar social ditatorial, então há {answer} tais funções.",
			},
		},
	},
	{
		id:    "games.mech.gibbard_satterthwaite",
		label: "Estratégia à prova de manipulação e Gibbard-Satterthwaite",
		families: [3]family{
			{
				kind:   "mech_gs_dictators",
				params: []param{r("n", 2, 400)},
				compute: func(p map[string]int) int {
					return p["n"]
				},
				question:    "Gibbard-Satterthwaite diz que uma função de escolha social sobrejetora e à prova de manipulação com pelo menos três resultados deve ser ditatorial. Com {n} eleitores, encontre o número de funções de escolha social ditatoriais disponíveis.",
				explanation: "Existe uma regra ditatorial para cada possível ditador entre os {n} eleitores, dando {answer} regras.",
			},
			{
				kind:   "mech_gs_coalitions",
				params: []param{r("n", 5, 100), r("k", 1, 4)},
				compute: func(p map[string]int) int {
					return choose(p["n"], p["k"])
				},
				question:    "Uma coalizão de {k} eleitores entre {n} eleitores coordena uma declaração falsa lucrativa. Encontre o número de coalizões possíveis desse tamanho.",
				explanation: "Escolher {k} eleitores entre {n} sem considerar a ordem dá o coeficiente binomial {answer}.",
			},
			{
				kind:   "mech_gs_manip_gain",
				params: []param{r("u", 1, 200), r("g", 0, 100)},
				derive: func(p map[string]int) {
					p["v"] = p["u"] + p["g"]
					del(p, "g")
				},
				compute: func(p map[string]int) int {
					return p["v"] - p["u"]
				},
				question:    "Um eleitor obtém utilidade {u} ao declarar a verdade e utilidade {v} ao enviar uma declaração manipuladora. Encontre o ganho de utilidade da manipulação.",
				explanation: "O ganho é a utilidade manipulada menos a utilidade verdadeira, {v}-{u} = {answer}.",
			},
		},
	},
	{
		id:    "games.mech.revelation_principle",
		label: "Mecanismos diretos e o princípio da revelação",
		families: [3]family{
			{
				kind:   "mech_rev_type_profiles",
				params: []param{r("n", 2, 5), r("T", 2, 50)},
				compute: func(p map[string]int) int {
					return ipow(p["T"], p["n"])
				},
				question:    "Em um mecanismo direto, {n} agentes relatam cada um um entre {T} tipos possíveis. Encontre o número de perfis de tipos que o mecanismo deve tratar.",
				explanation: "Cada um dos {n} agentes relata independentemente um entre {T} tipos, dando {T} elevado a n = {answer} perfis de tipos.",
			},
			{
				kind:   "mech_rev_ic_constraints",
				params: []param{r("n", 2, 8), r("T", 2, 30)},
				compute: func(p map[string]int) int {
					return p["n"] * p["T"] * (p["T"] - 1)
				},
				question:    "Em um mecanismo direto com {n} agentes, cada agente tem {T} tipos possíveis e pode relatar falsamente qualquer um dos outros {T}-1 tipos. Encontre o número total de comparações de compatibilidade de incentivos ex post.",
				explanation: "Cada agente tem {T} tipos verdadeiros com {T}-1 relatos falsos alternativos cada, dando {T}·({T}-1) comparações por agente e {n}·{T}·({T}-1) = {answer} no total.",
			},
			{
				kind:   "mech_rev_expected_utility",
				params: []param{r("p10", 1, 9), r("x", 1, 50), r("y", 1, 50)},
				derive: func(p map[string]int) {
					p["p"] = 10 * p["p10"]
					p["u1"] = 10 * p["x"]
					p["u2"] = 10 * p["y"]
					del(p, "p10", "x", "y")
				},
				compute: func(p map[string]int) int {
					return (p["p"]*p["u1"] + (100-p["p"])*p["u2"]) / 100
				},
				question:    "Um mecanismo direto dá a um agente utilidade {u1} no estado 1 e {u2} no estado 2, em que o estado 1 ocorre com probabilidade de {p} por cento. Encontre a utilidade esperada do agente ao declarar a verdade.",
				explanation: "A utilidade esperada é a média ponderada pelas probabilidades ({p}·{u1}+(100-{p})·{u2})/100 = {answer}.",
			},
		},
	},
	{
		id:    "games.mech.vickrey_second_price",
		label: "Leilões de Vickrey de segundo preço e leilão inglês ascendente",
		families: [3]family{
			{
				kind:   "mech_vickrey_payment",
				params: []param{r("n", 2, 50), r("s", 1, 500), r("d", 1, 200)},
				derive: func(p map[string]int) {
					p["h"] = p["s"] + p["d"]
					del(p, "d")
				},
				compute: func(p map[string]int) int {
					return p["s"]
				},
				question:    "Um leilão de segundo preço com lances selados tem {n} licitantes. O maior lance é {h} e o segundo maior lance é {s}. Encontre o preço pago pelo vencedor.",
				explanation: "Em um leilão de segundo preço, o vencedor paga o segundo maior lance, que aqui é {answer}.",
			},
			{
				kind:   "mech_vickrey_surplus",
				params: []param{r("v", 1, 500), r("r", 1, 500)},
				compute: func(p map[string]int) int {
					return maxInt(0, p["v"]-p["r"])
				},
				question:    "Um licitante avalia um item em {v} e o maior lance concorrente dos rivais é {r} em um leilão de segundo preço. Encontre o excedente do licitante ao dar um lance verdadeiro.",
				explanation: "O licitante vence apenas quando seu valor excede {r} e então paga {r}. O excedente verdadeiro é max(0,{v}-{r}) = {answer}.",
			},
			{
				kind:   "mech_vickrey_next_bid",
				params: []param{r("r", 1, 300), r("d", 1, 100), r("gap", 1, 100)},
				derive: func(p map[string]int) {
					p["v"] = p["r"] + p["d"] + p["gap"]
					del(p, "gap")
				},
				compute: func(p map[string]int) int {
					return p["r"] + p["d"]
				},
				question:    "Em um leilão inglês ascendente, o lance atual é {r} e o incremento exigido é {d}. Um licitante avalia o item em {v}. Encontre o próximo lance que permite ao licitante liderar permanecendo dentro do valor.",
				explanation: "O próximo lance permitido é o lance atual mais o incremento, {r}+{d} = {answer}. Como este valor está abaixo do valor {v}, o licitante está disposto a fazê-lo.",
			},
		},
	},
	{
		id:    "games.mech.first_price_dutch",
		label: "Leilões de primeiro preço com lances selados e leilão holandês",
		families: [3]family{
			{
				kind:   "mech_fpd_uniform_bid",
				params: []param{r("n", 2, 10), r("k", 1, 100)},
				derive: func(p map[string]int) {
					p["v"] = p["k"] * p["n"]
					del(p, "k")
				},
				compute: func(p map[string]int) int {
					return (p["n"] - 1) * p["v"] / p["n"]
				},
				question:    "Um leilão de primeiro preço tem {n} licitantes cujos valores são independentes e uniformes no intervalo de 0 a 1000. Um licitante tem valor {v}. Encontre o lance de equilíbrio simétrico.",
				explanation: "Com valores uniformes, o lance de equilíbrio simétrico de primeiro preço é (n-1)/n vezes o valor. Aqui isso é ({n}-1)/{n}·{v} = {answer}.",
			},
			{
				kind:   "mech_fpd_surplus",
				params: []param{r("b", 1, 500), r("d", 1, 500)},
				derive: func(p map[string]int) {
					p["v"] = p["b"] + p["d"]
					del(p, "d")
				},
				compute: func(p map[string]int) int {
					return p["v"] - p["b"]
				},
				question:    "Um licitante com valor {v} vence um leilão de primeiro preço com lance {b}. Encontre o excedente do vencedor.",
				explanation: "Em um leilão de primeiro preço, o vencedor paga seu próprio lance, então o excedente é {v}-{b} = {answer}.",
			},
			{
				kind:   "mech_fpd_dutch_price",
				params: []param{r("d", 1, 50), r("t", 1, 20), r("m", 1, 100)},
				derive: func(p map[string]int) {
					p["P"] = p["d"]*p["t"] + p["m"]
					del(p, "m")
				},
				compute: func(p map[string]int) int {
					return p["P"] - p["d"]*p["t"]
				},
				question:    "Um relógio de leilão holandês começa no preço {P} e cai {d} por segundo. Encontre o preço do relógio após {t} segundos.",
				explanation: "O relógio perde {d} a cada um dos {t} segundos, então o preço é {P}-{d}·{t} = {answer}.",
			},
		},
	},
	{
		id:    "games.mech.revenue_equivalence",
		label: "Teorema da equivalência de receita",
		families: [3]family{
			{
				kind:   "mech_rev_uniform_revenue",
				params: []param{r("n", 2, 12), r("k", 2, 50)},
				derive: func(p map[string]int) {
					p["V"] = p["k"] * (p["n"] + 1)
					del(p, "k")
				},
				compute: func(p map[string]int) int {
					return (p["n"] - 1) * p["V"] / (p["n"] + 1)
				},
				question:    "Um vendedor realiza um leilão simétrico de valores privados independentes com {n} licitantes cujos valores são uniformes no intervalo de 0 a {V}. Encontre a receita esperada do leilão eficiente garantida pela equivalência de receita.",
				explanation: "A receita esperada com {n} licitantes e valores uniformes em [0,{V}] é {V}·({n}-1)/({n}+1), que é igual a {answer}.",
			},
			{
				kind:   "mech_reveq_utility",
				params: []param{r("p10", 1, 9), r("x", 2, 50), r("off", 1, 100)},
				derive: func(p map[string]int) {
					baseVal := p["p10"] * p["x"]
					rent := (p["off"] % (baseVal - 1)) + 1
					p["p"] = 10 * p["p10"]
					p["v"] = 10 * p["x"]
					p["m"] = baseVal - rent
					del(p, "p10", "x", "off")
				},
				compute: func(p map[string]int) int {
					return p["p"]*p["v"]/100 - p["m"]
				},
				question:    "Em um leilão simétrico, um licitante com valor {v} vence com probabilidade de {p} por cento e tem pagamento esperado {m}. Encontre a utilidade esperada do licitante.",
				explanation: "O valor esperado recebido é {p} por cento de {v}, e subtrair o pagamento esperado {m} dá {answer}.",
			},
			{
				kind:   "mech_rev_reserve_payment",
				params: []param{r("s", 1, 500), r("r", 1, 500), r("d", 1, 200)},
				derive: func(p map[string]int) {
					p["h"] = maxInt(p["r"], p["s"]) + p["d"]
					del(p, "d")
				},
				compute: func(p map[string]int) int {
					return maxInt(p["r"], p["s"])
				},
				question:    "Um leilão de segundo preço tem preço de reserva {r}. O maior lance é {h} e o segundo maior lance é {s}. Encontre o preço pago pelo vencedor.",
				explanation: "O vencedor paga o maior entre o preço de reserva e o segundo maior lance, que é max({r},{s}) = {answer}.",
			},
		},
	},
	{
		id:    "games.mech.myerson_optimal",
		label: "Valorações virtuais e leilões ótimos de Myerson",
		families: [3]family{
			{
				kind:   "mech_myerson_virtual",
				params: []param{r("v", 1, 200), r("d", 1, 200)},
				derive: func(p map[string]int) {
					p["V"] = p["v"] + p["d"]
					del(p, "d")
				},
				compute: func(p map[string]int) int {
					return 2*p["v"] - p["V"]
				},
				question:    "Para um licitante cujo valor é uniforme no intervalo de 0 a {V}, a valoração virtual é 2v-{V}. Encontre a valoração virtual no valor v={v}.",
				explanation: "Substituir v={v} em 2v-{V} dá {answer}. Um valor negativo significa que o licitante está abaixo do limiar de reserva.",
			},
			{
				kind:   "mech_myerson_reserve",
				params: []param{r("r", 1, 200), r("n", 2, 50)},
				derive: func(p map[string]int) {
					p["V"] = 2 * p["r"]
					del(p, "r")
				},
				compute: func(p map[string]int) int {
					return p["V"] / 2
				},
				question:    "Um leilão tem {n} licitantes cujos valores são independentes e uniformes no intervalo de 0 a {V}. Encontre o preço de reserva ótimo de Myerson.",
				explanation: "Para valores uniformes em [0,{V}], a valoração virtual 2v-{V} é zero em v={V}/2. Como a distribuição é regular, esta reserva é ótima para qualquer número de licitantes, então é {answer}.",
			},
			{
				kind:   "mech_myerson_virtual_reserve",
				params: []param{r("r", 1, 200), r("d", 1, 100)},
				derive: func(p map[string]int) {
					p["V"] = 2 * p["r"]
					p["v"] = p["r"] + p["d"]
					del(p, "d")
				},
				compute: func(p map[string]int) int {
					return 2*p["v"] - p["V"]
				},
				question:    "Para valores uniformes em [0,{V}], a reserva ótima de Myerson é {r} e a valoração virtual é 2v-{V}. Encontre a valoração virtual no valor v={v}.",
				explanation: "Como {v} excede a reserva {r}, a valoração virtual é positiva. Substituindo, obtém-se 2·{v}-{V} = {answer}.",
			},
		},
	},
	{
		id:    "games.mech.vcg_mechanisms",
		label: "Mecanismos de Vickrey-Clarke-Groves",
		families: [3]family{
			{
				kind:   "mech_vcg_allocation_welfare",
				params: []param{r("a1", 1, 300), r("a2", 1, 300), r("b1", 1, 300), r("b2", 1, 300)},
				compute: func(p map[string]int) int {
					return maxInt(p["a1"]+p["b2"], p["a2"]+p["b1"])
				},
				question:    "Dois licitantes devem receber cada um um de dois itens. O licitante A avalia o item 1 em {a1} e o item 2 em {a2}; o licitante B avalia o item 1 em {b1} e o item 2 em {b2}. Encontre o bem-estar total da alocação que maximiza o bem-estar.",
				explanation: "Dar o item 1 a A e o item 2 a B produz {a1}+{b2}, enquanto trocar produz {a2}+{b1}. O bem-estar eficiente é o maior valor, {answer}.",
			},
			{
				kind:   "mech_vcg_payment",
				params: []param{r("b1", 1, 300), r("b2", 50, 300), r("d1", 1, 100), r("d2", 1, 40)},
				derive: func(p map[string]int) {
					p["a1"] = p["b1"] + p["d1"]
					p["a2"] = p["b2"] - p["d2"]
					del(p, "d1", "d2")
				},
				compute: func(p map[string]int) int {
					return maxInt(p["b1"], p["b2"]) - p["b2"]
				},
				question:    "O licitante A avalia o item 1 em {a1} e o item 2 em {a2}; o licitante B avalia o item 1 em {b1} e o item 2 em {b2}. Na alocação eficiente, A recebe o item 1 e B recebe o item 2. Encontre o pagamento de Vickrey-Clarke-Groves de A.",
				explanation: "Sem A, B ficaria com o melhor entre os itens 1 e 2, valendo max({b1},{b2}). Com A presente, B recebe o item 2, que vale {b2}. O pagamento de A é a externalidade max({b1},{b2})-{b2} = {answer}.",
			},
			{
				kind:   "mech_vcg_pivotal_payment",
				params: []param{r("s", 1, 300), r("gap", 1, 100), r("extra", 1, 100)},
				derive: func(p map[string]int) {
					p["C"] = p["s"] + p["gap"]
					p["v"] = p["gap"] + p["extra"]
					del(p, "gap", "extra")
				},
				compute: func(p map[string]int) int {
					return p["C"] - p["s"]
				},
				question:    "Um projeto público custa {C}. O agente i avalia o projeto em {v}, enquanto todos os outros agentes juntos o avaliam em {s}. A aprovação do projeto depende do relatório do agente i. Encontre o pagamento pivotal de Vickrey-Clarke-Groves do agente i.",
				explanation: "Sem o agente i o projeto fracassa e o excedente líquido dos outros é zero. Com o agente i o projeto passa e o excedente líquido dos outros é {s}-{C}. O pagamento de externalidade é {C}-{s} = {answer}.",
			},
		},
	},
	{
		id:    "games.mech.budget_balance_ms",
		label: "Impossibilidade de comércio bilateral de Myerson-Satterthwaite",
		families: [3]family{
			{
				kind:   "mech_ms_gains_trade",
				params: []param{r("s", 1, 400), r("d", 1, 200)},
				derive: func(p map[string]int) {
					p["b"] = p["s"] + p["d"]
					del(p, "d")
				},
				compute: func(p map[string]int) int {
					return p["b"] - p["s"]
				},
				question:    "Um comprador avalia um objeto em {b} e o custo do vendedor de se desfazer dele é {s}. Encontre os ganhos totais do comércio quando a troca ocorre.",
				explanation: "O excedente total do comércio é o valor do comprador menos o custo do vendedor, {b}-{s} = {answer}.",
			},
			{
				kind:   "mech_ms_split_surplus",
				params: []param{r("s", 1, 300), r("m", 1, 100), r("d", 1, 100)},
				derive: func(p map[string]int) {
					p["p"] = p["s"] + p["m"]
					p["b"] = p["p"] + p["d"]
					del(p, "m", "d")
				},
				compute: func(p map[string]int) int {
					return p["b"] - p["p"]
				},
				question:    "Um comprador avalia um objeto em {b}, o custo do vendedor é {s} e eles concordam em negociar ao preço {p}. Encontre o excedente do comprador com o comércio.",
				explanation: "O excedente do comprador é o valor menos o preço, {b}-{p} = {answer}. O vendedor recebe a parte restante do excedente total.",
			},
			{
				kind:   "mech_ms_expected_gains",
				params: []param{r("k", 1, 500)},
				derive: func(p map[string]int) {
					p["V"] = 6 * p["k"]
					del(p, "k")
				},
				compute: func(p map[string]int) int {
					return p["V"] / 6
				},
				question:    "O valor de um comprador e o custo de um vendedor são variáveis aleatórias uniformes independentes no intervalo de 0 a {V}. Encontre os ganhos esperados do comércio E[max(valor do comprador - custo do vendedor, 0)].",
				explanation: "Integrar a parte positiva da diferença de duas variáveis uniformes independentes em [0,{V}] dá {V}/6 = {answer}.",
			},
		},
	},
}
