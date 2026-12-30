package gametheory

var incompleteInfoConcepts = []concept{
	{
		id:    "games.inc.bayesian_games",
		label: "Jogos bayesianos e tipos privados",
		families: [3]family{
			{
				kind:   "inc_bayes_prior_payoff",
				params: []param{r("p10", 1, 9), r("x", 1, 50), r("y", 1, 50)},
				derive: func(p map[string]int) {
					p["p"] = 10 * p["p10"]
					p["a"] = 10 * p["x"]
					p["b"] = 10 * p["y"]
					del(p, "p10", "x", "y")
				},
				compute: func(p map[string]int) int {
					return (p["p"]*p["a"] + (100-p["p"])*p["b"]) / 100
				},
				question:    "O tipo privado de um oponente é alto com probabilidade {p} por cento e baixo caso contrário. Uma ação escolhida paga {a} contra o tipo alto e {b} contra o tipo baixo. Encontre o pagamento esperado da ação.",
				explanation: "A priori pondera os dois pagamentos, resultando em ({p}·{a}+(100-{p})·{b})/100 = {answer}.",
			},
			{
				kind:   "inc_bayes_strategy_profiles",
				params: []param{r("t1", 1, 4), r("t2", 1, 4), r("a1", 2, 5), r("a2", 2, 5)},
				compute: func(p map[string]int) int {
					return ipow(p["a1"], p["t1"]) * ipow(p["a2"], p["t2"])
				},
				question:    "Em um jogo bayesiano, o jogador 1 tem {t1} tipos possíveis e {a1} ações, enquanto o jogador 2 tem {t2} tipos possíveis e {a2} ações. Uma estratégia pura especifica uma ação para cada tipo. Encontre o número de perfis de estratégias puras.",
				explanation: "O jogador 1 tem {a1} elevado a t1 estratégias contingentes ao tipo e o jogador 2 tem {a2} elevado a t2. Multiplicando, obtém-se {answer} perfis de estratégias puras.",
			},
			{
				kind:   "inc_bayes_type_average",
				params: []param{r("n", 2, 9), r("a", 1, 80), r("d", 1, 30)},
				derive: func(p map[string]int) {
					p["b"] = 2 * p["d"]
					del(p, "d")
				},
				compute: func(p map[string]int) int {
					return p["a"] + (p["b"]/2)*(p["n"]-1)
				},
				question:    "Um jogador tem {n} tipos igualmente prováveis. Uma ação paga {a} no primeiro tipo e o pagamento aumenta em {b} para cada tipo sucessivo. Encontre o pagamento esperado ex ante da ação.",
				explanation: "Fazendo a média da progressão aritmética de {n} pagamentos por tipo, obtém-se o primeiro termo {a} mais metade da razão {b} vezes {n}-1, que é {answer}.",
			},
		},
	},
	{
		id:    "games.inc.bayes_nash",
		label: "Equilíbrio de Nash bayesiano",
		families: [3]family{
			{
				kind:   "inc_bnash_threshold",
				params: []param{r("base1", 100, 300), r("base2", 100, 300), r("k", 1, 9)},
				derive: func(p map[string]int) {
					A_X := p["base1"] + 10*(10-p["k"])
					A_Y := p["base2"] - 10*p["k"]
					B_X := p["base1"]
					B_Y := p["base2"]
					p["AX"], p["AY"], p["BX"], p["BY"] = A_X, A_Y, B_X, B_Y
					del(p, "base1", "base2", "k")
				},
				compute: func(p map[string]int) int {
					return 100 * (p["BY"] - p["AY"]) / ((p["AX"] - p["BX"]) + (p["BY"] - p["AY"]))
				},
				question:    "A ação A paga {AX} contra um oponente do tipo alto e {AY} contra um oponente do tipo baixo, enquanto a ação B paga {BX} contra o tipo alto e {BY} contra o tipo baixo. Se o oponente é do tipo alto com probabilidade p por cento, encontre o menor inteiro p para o qual a ação A é pelo menos tão boa quanto a ação B.",
				explanation: "Igualando os pagamentos esperados, obtém-se p = 100·({BY}-{AY})/(({AX}-{BX})+({BY}-{AY})) = {answer} por cento, o limiar de indiferença para uma melhor resposta bayesiana.",
			},
			{
				kind:   "inc_bnash_indiff_payoff",
				params: []param{r("x", 10, 50), r("y", 10, 50), r("k", 1, 9)},
				derive: func(p map[string]int) {
					k, x, y := p["k"], p["x"], p["y"]
					p["AX"] = 10*x + 10*(10-k)
					p["AY"] = 10*y - 10*k
					p["BX"] = 10 * x
					p["BY"] = 10 * y
					del(p, "x", "y", "k")
				},
				compute: func(p map[string]int) int {
					d := (p["AX"] - p["BX"]) + (p["BY"] - p["AY"])
					return ((p["BY"]-p["AY"])*p["AX"] + (p["AX"]-p["BX"])*p["AY"]) / d
				},
				question:    "A ação A paga {AX} contra um oponente do tipo alto e {AY} contra um oponente do tipo baixo, enquanto a ação B paga {BX} contra o tipo alto e {BY} contra o tipo baixo. Na crença que torna as duas ações igualmente atrativas, encontre o pagamento esperado comum a ambas.",
				explanation: "A crença de indiferença faz com que ambas as ações produzam o mesmo pagamento esperado. Resolvendo a condição linear de indiferença e substituindo de volta, obtém-se {answer}.",
			},
			{
				kind:   "inc_bnash_exante",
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
				question:    "Em um equilíbrio de Nash bayesiano, o jogador 1 recebe {u1} quando o estado é alto e {u2} quando o estado é baixo. O estado alto ocorre com probabilidade {p} por cento. Encontre o pagamento esperado ex ante do jogador 1.",
				explanation: "O pagamento ex ante faz a média dos dois pagamentos de equilíbrio com os pesos da priori, resultando em {answer}.",
			},
		},
	},
	{
		id:    "games.inc.signaling_games",
		label: "Jogos de sinalização e educação de Spence",
		families: [3]family{
			{
				kind:   "inc_sig_mimic_gain",
				params: []param{r("w", 1, 100), r("c", 1, 20), r("e", 1, 10)},
				compute: func(p map[string]int) int {
					return p["w"] - p["c"]*p["e"]
				},
				question:    "Em um jogo de sinalização de Spence, o tipo baixo ganha um prêmio salarial {w} ao imitar o tipo alto. A imitação exige {e} unidades de educação a um custo de {c} por unidade para o tipo baixo. Encontre o ganho líquido do tipo baixo ao imitar.",
				explanation: "A imitação custa {c}·{e} e aumenta o salário em {w}, então o ganho líquido é {w}-{c}·{e} = {answer}. A separação exige que esse ganho seja não positivo.",
			},
			{
				kind:   "inc_sig_separating_payoff",
				params: []param{r("w", 200, 800), r("c", 1, 15), r("e", 1, 10)},
				compute: func(p map[string]int) int {
					return p["w"] - p["c"]*p["e"]
				},
				question:    "Um trabalhador do tipo alto se separa obtendo {e} unidades de educação que custam {c} por unidade, e então recebe o salário {w}. Encontre o pagamento de separação do tipo alto.",
				explanation: "O pagamento de separação é o salário menos o custo de educação, {w}-{c}·{e} = {answer}.",
			},
			{
				kind:   "inc_sig_min_education",
				params: []param{r("c", 2, 40), r("e", 1, 30)},
				derive: func(p map[string]int) {
					p["w"] = p["c"] * p["e"]
					del(p, "e")
				},
				compute: func(p map[string]int) int {
					return p["w"] / p["c"]
				},
				question:    "O custo de educação do tipo baixo é {c} por unidade e o prêmio salarial da separação é {w}. Encontre o nível mínimo inteiro de educação no qual o custo total de educação do tipo baixo é pelo menos o prêmio salarial.",
				explanation: "O tipo baixo é dissuadido de imitar quando {c} vezes o nível de educação é pelo menos {w}. O nível mínimo inteiro é {w}/{c} = {answer}.",
			},
		},
	},
	{
		id:    "games.inc.perfect_bayesian",
		label: "Equilíbrio bayesiano perfeito e atualização de crenças",
		families: [3]family{
			{
				kind:   "inc_pbe_posterior",
				params: []param{r("idx", 0, 11), r("m", 1, 30)},
				derive: func(p map[string]int) {
					pairs := [][2]int{{1, 3}, {1, 4}, {2, 3}, {3, 2}, {1, 1}, {3, 1}, {4, 1}, {7, 3}, {3, 7}, {9, 1}, {17, 3}, {13, 7}}
					pair := pairs[p["idx"]%len(pairs)]
					p["h"] = pair[0] * p["m"]
					p["l"] = pair[1] * p["m"]
					del(p, "idx", "m")
				},
				compute: func(p map[string]int) int {
					return 100 * p["h"] / (p["h"] + p["l"])
				},
				question:    "Em um jogo de sinalização, {h} emissores do tipo alto e {l} emissores do tipo baixo escolhem o mesmo sinal observado. Pela regra de Bayes, encontre a probabilidade a posteriori, em por cento, de que um emissor que escolheu o sinal seja do tipo alto.",
				explanation: "O tipo alto representa {h} dos {h}+{l} emissores do sinal, então a porcentagem a posteriori é 100·{h}/({h}+{l}) = {answer} por cento.",
			},
			{
				kind:   "inc_pbe_belief_payoff",
				params: []param{r("p10", 1, 9), r("x", 1, 50), r("y", 1, 50)},
				derive: func(p map[string]int) {
					p["p"] = 10 * p["p10"]
					p["a"] = 10 * p["x"]
					p["b"] = 10 * p["y"]
					del(p, "p10", "x", "y")
				},
				compute: func(p map[string]int) int {
					return (p["p"]*p["a"] + (100-p["p"])*p["b"]) / 100
				},
				question:    "Após observar um sinal, um receptor acredita com probabilidade {p} por cento que o emissor é do tipo alto. A ação escolhida pelo receptor paga {a} contra o tipo alto e {b} contra o tipo baixo. Encontre o pagamento esperado da ação sob essa crença.",
				explanation: "O pagamento esperado consistente com Bayes usa os pesos a posteriori, resultando em ({p}·{a}+(100-{p})·{b})/100 = {answer}.",
			},
			{
				kind:   "inc_pbe_threshold_belief",
				params: []param{r("base1", 100, 300), r("base2", 100, 300), r("k", 1, 9)},
				derive: func(p map[string]int) {
					p["A1"] = p["base1"] + 10*(10-p["k"])
					p["A2"] = p["base2"] - 10*p["k"]
					p["B1"] = p["base1"]
					p["B2"] = p["base2"]
					del(p, "base1", "base2", "k")
				},
				compute: func(p map[string]int) int {
					return 100 * (p["B2"] - p["A2"]) / ((p["A1"] - p["B1"]) + (p["B2"] - p["A2"]))
				},
				question:    "A ação A paga {A1} se o emissor é do tipo alto e {A2} se é do tipo baixo, enquanto a ação B paga {B1} se é do tipo alto e {B2} se é do tipo baixo. Encontre a menor probabilidade a posteriori inteira, em por cento, sobre o tipo alto para a qual a ação A é sequencialmente racional em relação à ação B.",
				explanation: "Igualando o pagamento esperado de A ao de B, obtém-se o limiar 100·({B2}-{A2})/(({A1}-{B1})+({B2}-{A2})) = {answer} por cento.",
			},
		},
	},
	{
		id:    "games.inc.separating_pooling",
		label: "Equilíbrios de sinalização separadores, agregadores e híbridos",
		families: [3]family{
			{
				kind:   "inc_sp_separating_net",
				params: []param{r("wH", 200, 600), r("wL", 50, 300), r("cH", 1, 15), r("e", 1, 10)},
				compute: func(p map[string]int) int {
					return p["wH"] - p["cH"]*p["e"] - p["wL"]
				},
				question:    "Em um jogo de sinalização, o tipo alto ganha o salário {wH} ao adquirir {e} unidades de educação a um custo de {cH} por unidade, enquanto o tipo baixo se agrega ao salário {wL}. Encontre a vantagem líquida do tipo alto ao se separar em vez de se agregar.",
				explanation: "Separar paga {wH}-{cH}·{e}, e agrupar paga {wL}. A vantagem líquida é {answer}.",
			},
			{
				kind:   "inc_sp_pooling_wage",
				params: []param{r("p10", 1, 9), r("x", 1, 60), r("y", 1, 60)},
				derive: func(p map[string]int) {
					p["p"] = 10 * p["p10"]
					p["wH"] = 10 * p["x"]
					p["wL"] = 10 * p["y"]
					del(p, "p10", "x", "y")
				},
				compute: func(p map[string]int) int {
					return (p["p"]*p["wH"] + (100-p["p"])*p["wL"]) / 100
				},
				question:    "Um trabalhador é do tipo alto com probabilidade a priori de {p} por cento. Sob agrupamento, os empregadores pagam a produtividade do tipo alto {wH} e a produtividade do tipo baixo {wL} em média. Encontre o salário de agrupamento.",
				explanation: "O salário de agrupamento é a média ponderada pelas probabilidades a priori das duas produtividades, ({p}·{wH}+(100-{p})·{wL})/100 = {answer}.",
			},
			{
				kind:   "inc_sp_max_separating_edu",
				params: []param{r("wL", 100, 500), r("cL", 1, 20), r("e", 1, 25)},
				derive: func(p map[string]int) {
					p["wH"] = p["wL"] + 2*p["cL"]*p["e"]
					del(p, "e")
				},
				compute: func(p map[string]int) int {
					return (p["wH"] - p["wL"]) / (2 * p["cL"])
				},
				question:    "Os tipos alto e baixo são igualmente prováveis, os tipos altos produzem {wH} e os tipos baixos produzem {wL}. O custo de educação do tipo baixo é {cL} por unidade. Encontre o nível mínimo inteiro de educação que impede o tipo baixo de imitar o salário de separação.",
				explanation: "O salário de agrupamento é ({wH}+{wL})/2, então para impedir a imitação é preciso que {cL}·e seja pelo menos {wH}-({wH}+{wL})/2. Resolvendo, obtém-se e = ({wH}-{wL})/(2·{cL}) = {answer}.",
			},
		},
	},
	{
		id:    "games.inc.cheap_talk",
		label: "Conversa fiada e partições de Crawford-Sobel",
		families: [3]family{
			{
				kind:   "inc_ct_partitions",
				params: []param{r("k", 2, 10), r("d", 0, 20)},
				derive: func(p map[string]int) {
					p["m"] = p["k"] + p["d"]
					del(p, "d")
				},
				compute: func(p map[string]int) int {
					return choose(p["m"]-1, p["k"]-1)
				},
				question:    "Um emissor de conversa fiada particiona {m} estados ordenados em {k} intervalos contíguos não vazios. Encontre o número de partições distintas que podem servir como regra de mensagem.",
				explanation: "Uma partição em {k} intervalos não vazios é determinada pela escolha de {k}-1 dos {m}-1 espaços entre estados, então a contagem é {answer}.",
			},
			{
				kind:   "inc_ct_babbling_payoff",
				params: []param{r("p10", 1, 9), r("x", 1, 50), r("y", 1, 50)},
				derive: func(p map[string]int) {
					p["p"] = 10 * p["p10"]
					p["a"] = 10 * p["x"]
					p["b"] = 10 * p["y"]
					del(p, "p10", "x", "y")
				},
				compute: func(p map[string]int) int {
					return (p["p"]*p["a"] + (100-p["p"])*p["b"]) / 100
				},
				question:    "Sob a tautologia do balbucio, o receptor ignora a mensagem do emissor e fixa uma ação. Essa ação paga {a} no estado 1 e {b} no estado 2, e o estado 1 ocorre com probabilidade de {p} por cento. Encontre o pagamento esperado do receptor.",
				explanation: "Sem transmissão de informação, o pagamento do receptor é a média a priori ({p}·{a}+(100-{p})·{b})/100 = {answer}.",
			},
			{
				kind:   "inc_ct_value_info",
				params: []param{r("x", 1, 100), r("y", 1, 100), r("b", 1, 100)},
				derive: func(p map[string]int) {
					p["u1"] = 2 * (p["b"] + p["x"])
					p["u2"] = 2 * p["y"]
					del(p, "x", "y")
				},
				compute: func(p map[string]int) int {
					return (p["u1"]+p["u2"])/2 - p["b"]
				},
				question:    "Um jogo de conversa fiada com dois estados tem estados igualmente prováveis. A informação completa permite ao receptor ganhar {u1} no estado 1 e {u2} no estado 2, enquanto um equilíbrio de balbucio rende {b} em qualquer estado. Encontre o valor da informação completa em relação ao balbucio.",
				explanation: "A informação completa vale a média dos dois pagamentos de estado, ({u1}+{u2})/2. Subtraindo o pagamento de balbucio {b}, obtém-se {answer}.",
			},
		},
	},
	{
		id:    "games.inc.screening_selection",
		label: "Menus de triagem e seleção adversa",
		families: [3]family{
			{
				kind:   "inc_screen_expected_value",
				params: []param{r("p10", 1, 9), r("x", 1, 60), r("y", 1, 60)},
				derive: func(p map[string]int) {
					p["p"] = 10 * p["p10"]
					p["vH"] = 10 * p["x"]
					p["vL"] = 10 * p["y"]
					del(p, "p10", "x", "y")
				},
				compute: func(p map[string]int) int {
					return (p["p"]*p["vH"] + (100-p["p"])*p["vL"]) / 100
				},
				question:    "Em um mercado com seleção adversa, uma fração de {p} por cento das unidades é de alta qualidade, valendo {vH} cada, e o restante é de baixa qualidade, valendo {vL} cada. Encontre o valor esperado de uma unidade escolhida aleatoriamente.",
				explanation: "Os compradores avaliam a unidade aleatória pela média ponderada pelas probabilidades a priori ({p}·{vH}+(100-{p})·{vL})/100 = {answer}.",
			},
			{
				kind:   "inc_screen_surplus",
				params: []param{r("p", 1, 150), r("d", 1, 80)},
				derive: func(p map[string]int) {
					p["v"] = p["p"] + p["d"]
					del(p, "d")
				},
				compute: func(p map[string]int) int {
					return p["v"] - p["p"]
				},
				question:    "Um menu de triagem oferece um pacote que um comprador avalia em {v} por um preço {p}. Encontre o excedente do comprador ao aceitar esse pacote.",
				explanation: "O excedente é o valor menos o preço, {v}-{p} = {answer}.",
			},
			{
				kind:   "inc_screen_min_high_fraction",
				params: []param{r("vL", 10, 90), r("d", 1, 10), r("k", 1, 9)},
				derive: func(p map[string]int) {
					p["vH"] = p["vL"] + 10*p["d"]
					p["T"] = p["vL"] + p["d"]*p["k"]
					del(p, "d", "k")
				},
				compute: func(p map[string]int) int {
					return 100 * (p["T"] - p["vL"]) / (p["vH"] - p["vL"])
				},
				question:    "Unidades de alta qualidade valem {vH} e unidades de baixa qualidade valem {vL}. Um comprador exige valor esperado de pelo menos {T}. Encontre a porcentagem inteira mínima de unidades de alta qualidade necessária.",
				explanation: "O valor esperado é p·{vH}+(1-p)·{vL}, com p uma fração. Resolvendo para a porcentagem limite, obtém-se 100·({T}-{vL})/({vH}-{vL}) = {answer} por cento.",
			},
		},
	},
	{
		id:    "games.inc.moral_hazard",
		label: "Risco moral e contratos de ação oculta",
		families: [3]family{
			{
				kind:   "inc_mh_min_bonus",
				params: []param{r("pL", 10, 30), r("d10", 1, 6), r("cL", 1, 50), r("b0", 1, 40)},
				derive: func(p map[string]int) {
					delta := 10 * p["d10"]
					p["pH"] = p["pL"] + delta
					p["cH"] = p["cL"] + p["d10"]*p["b0"]
					del(p, "d10", "b0")
				},
				compute: func(p map[string]int) int {
					return 100 * (p["cH"] - p["cL"]) / (p["pH"] - p["pL"])
				},
				question:    "Um agente tem sucesso com probabilidade de {pL} por cento sob esforço baixo e {pH} por cento sob esforço alto. Os custos de esforço são {cL} para esforço baixo e {cH} para esforço alto. Um bônus é pago apenas em caso de sucesso. Encontre o bônus inteiro mínimo que torna o esforço alto compatível com os incentivos.",
				explanation: "A compatibilidade de incentivos exige que ({pH}-{pL})·bônus/100 seja pelo menos {cH}-{cL}. Resolvendo, obtém-se bônus = {answer}.",
			},
			{
				kind:   "inc_mh_principal_profit",
				params: []param{r("p10", 1, 9), r("b", 1, 200), r("x", 1, 100)},
				derive: func(p map[string]int) {
					p["p"] = 10 * p["p10"]
					p["V"] = p["b"] + 10*p["x"]
					del(p, "p10", "x")
				},
				compute: func(p map[string]int) int {
					return p["p"] * (p["V"] - p["b"]) / 100
				},
				question:    "Um projeto paga {V} em caso de sucesso e tem sucesso com probabilidade de {p} por cento. O principal paga ao agente um bônus {b} apenas em caso de sucesso e não paga nada em caso de fracasso. Encontre o lucro esperado do principal.",
				explanation: "Em caso de sucesso, o principal fica com {V}-{b}, e o sucesso ocorre com probabilidade de {p} por cento. O lucro esperado é {answer}.",
			},
			{
				kind:   "inc_mh_agent_rent",
				params: []param{r("p10", 1, 8), r("b0", 2, 40), r("off", 1, 100)},
				derive: func(p map[string]int) {
					basePay := p["p10"] * p["b0"]
					rent := (p["off"] % (basePay - 1)) + 1
					p["p"] = 10 * p["p10"]
					p["B"] = 10 * p["b0"]
					p["cH"] = basePay - rent
					del(p, "p10", "b0", "off")
				},
				compute: func(p map[string]int) int {
					return p["p"]*p["B"]/100 - p["cH"]
				},
				question:    "Sob um contrato de bônus, o agente tem sucesso com probabilidade de {p} por cento e recebe o bônus {B} apenas em caso de sucesso. O esforço alto custa ao agente {cH}. Encontre a utilidade esperada do agente ao aceitar o contrato e exercer esforço alto.",
				explanation: "O bônus esperado é {p} por cento de {B}, o que equivale a {p}·{B}/100. Subtraindo o custo de esforço {cH}, obtém-se a utilidade esperada {answer}.",
			},
		},
	},
	{
		id:    "games.inc.global_games",
		label: "Jogos globais e seleção de equilíbrio",
		families: [3]family{
			{
				kind:   "inc_gg_attack_threshold",
				params: []param{r("c", 1, 300), r("o", 1, 200)},
				compute: func(p map[string]int) int {
					return p["c"] + p["o"] + 1
				},
				question:    "Em um jogo de coordenação com estado theta, atacar paga theta menos {c}, enquanto ficar de fora paga {o}. Encontre o menor estado inteiro theta no qual atacar é estritamente melhor do que ficar de fora.",
				explanation: "Atacar é estritamente melhor quando theta-{c} excede {o}, então theta deve exceder {c}+{o}. O menor estado inteiro que satisfaz isso é {answer}.",
			},
			{
				kind:   "inc_gg_posterior_mean",
				params: []param{r("a", 1, 300), r("d", 1, 200)},
				derive: func(p map[string]int) {
					p["b"] = p["a"] + 2*p["d"]
					del(p, "d")
				},
				compute: func(p map[string]int) int {
					return (p["a"] + p["b"]) / 2
				},
				question:    "Em um jogo global, a crença a posteriori de um jogador sobre o estado fundamental é uniforme no intervalo de {a} a {b}. Encontre a média a posteriori.",
				explanation: "A média de uma distribuição uniforme em um intervalo é seu ponto médio, ({a}+{b})/2 = {answer}.",
			},
			{
				kind:   "inc_gg_signal_mean",
				params: []param{r("p10", 1, 9), r("x", 1, 50), r("y", 1, 50)},
				derive: func(p map[string]int) {
					p["p"] = 10 * p["p10"]
					p["s"] = 10 * p["x"]
					p["mu"] = 10 * p["y"]
					del(p, "p10", "x", "y")
				},
				compute: func(p map[string]int) int {
					return (p["p"]*p["s"] + (100-p["p"])*p["mu"]) / 100
				},
				question:    "A crença a posteriori de um jogador sobre o fundamental é uma média ponderada de um sinal privado {s} e uma média a priori {mu}, com peso de {p} por cento no sinal. Encontre a média a posteriori.",
				explanation: "A média a posteriori é {p} por cento de {s} mais o peso restante sobre {mu}, o que é igual a {answer}.",
			},
		},
	},
	{
		id:    "games.inc.reputation_incomplete",
		label: "Construção de reputação sob informação incompleta",
		families: [3]family{
			{
				kind:   "inc_rep_survival_count",
				params: []param{r("c10", 1, 9), r("q10", 1, 9), r("n", 2, 3)},
				derive: func(p map[string]int) {
					p["C"] = 1000 * p["c10"]
					p["q"] = 10 * p["q10"]
					del(p, "c10", "q10")
				},
				compute: func(p map[string]int) int {
					if p["n"] == 2 {
						return p["C"] * p["q"] * p["q"] / 10000
					}
					return p["C"] * p["q"] * p["q"] * p["q"] / 1000000
				},
				question:    "Uma empresa tem reputação de durona em {C} cadeias independentes. Cada período preserva essa reputação com probabilidade de {q} por cento, de forma independente entre os períodos. Encontre o número esperado de cadeias que ainda têm a reputação após {n} períodos.",
				explanation: "Cada cadeia sobrevive {n} períodos com probabilidade ({q}/100) elevada a n. Multiplicando por {C} cadeias, obtém-se {answer} sobreviventes esperados.",
			},
			{
				kind:   "inc_rep_mimic_gain",
				params: []param{r("k", 1, 30), r("e", 1, 100), r("g", 1, 80)},
				derive: func(p map[string]int) {
					p["d"] = p["e"] + p["g"]
					del(p, "g")
				},
				compute: func(p map[string]int) int {
					return p["k"] * (p["d"] - p["e"])
				},
				question:    "Um incumbente do tipo normal imita um tipo durão por {k} períodos iniciais. Cada período de imitação rende pagamento de dissuasão {d} em vez do pagamento de entrada {e}. Encontre o ganho total da imitação ao longo desses períodos.",
				explanation: "Cada um dos {k} períodos ganha {d}-{e}, então o ganho total é {k}·({d}-{e}) = {answer}.",
			},
			{
				kind:   "inc_rep_value",
				params: []param{r("q10", 1, 9), r("x", 1, 100), r("C", 1, 1000)},
				derive: func(p map[string]int) {
					p["q"] = 10 * p["q10"]
					p["B"] = 10 * p["x"]
					del(p, "q10", "x")
				},
				compute: func(p map[string]int) int {
					return p["q"]*p["B"]/100 - p["C"]
				},
				question:    "Construir uma reputação custa {C} a um incumbente e produz um benefício de dissuasão {B} com probabilidade de {q} por cento. Encontre o valor líquido esperado de investir em reputação.",
				explanation: "O benefício esperado é {q} por cento de {B}. Subtraindo o custo {C}, obtém-se o valor líquido {answer}.",
			},
		},
	},
}
