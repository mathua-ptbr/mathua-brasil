package gametheory

var extensiveFormConcepts = []concept{
	{
		id:    "games.ef.game_trees",
		label: "Jogos na forma extensiva e conjuntos de informação",
		families: [3]family{
			{
				kind:   "ef_tree_terminals",
				params: []param{r("b", 2, 8), r("d", 2, 12)},
				compute: func(p map[string]int) int {
					return ipow(p["b"], p["d"])
				},
				question:    "Uma árvore de jogo na forma extensiva completa ramifica-se em {b} sucessores em cada nó de decisão e tem profundidade {d}, com a raiz na profundidade 0 e histórias terminais na profundidade {d}. Encontre o número de histórias terminais.",
				explanation: "Cada uma das {d} jogadas multiplica o número de histórias por {b}, então a árvore tem {b} elevado a d = {answer} histórias terminais.",
			},
			{
				kind:   "ef_tree_strategies",
				params: []param{r("a", 2, 9), r("h", 2, 12)},
				compute: func(p map[string]int) int {
					return ipow(p["a"], p["h"])
				},
				question:    "Um jogador com memória perfeita age em {h} conjuntos de informação, e em cada conjunto de informação o jogador tem {a} ações disponíveis. Encontre o número de estratégias puras desse jogador.",
				explanation: "Uma estratégia pura especifica uma ação em cada conjunto de informação de forma independente, então há {a} elevado a h = {answer} estratégias puras.",
			},
			{
				kind:   "ef_tree_edges",
				params: []param{r("b", 2, 7), r("d", 2, 12)},
				compute: func(p map[string]int) int {
					return p["b"] * (ipow(p["b"], p["d"]) - 1) / (p["b"] - 1)
				},
				question:    "Uma árvore de jogo {b}-ária completa tem profundidade {d}, com a raiz na profundidade 0 e folhas na profundidade {d}. Encontre o número total de arestas na árvore.",
				explanation: "A árvore contém 1+{b}+...+{b} elevado a d nós, então seu número de arestas é a soma das arestas que saem das profundidades 0 até {d}-1. Isso resulta em {answer}.",
			},
		},
	},
	{
		id:    "games.ef.backward_induction",
		label: "Indução retroativa em jogos de informação perfeita",
		families: [3]family{
			{
				kind:   "ef_bi_last_mover",
				params: []param{r("u", 1, 200), r("v", 1, 200)},
				compute: func(p map[string]int) int {
					return maxInt(p["u"], p["v"])
				},
				question:    "No nó de decisão final de um jogo de informação perfeita, o jogador pode encerrar o jogo com pagamento {u} ou com pagamento {v}. Encontre o pagamento selecionado pela indução retroativa.",
				explanation: "O último jogador compara {u} e {v} e escolhe o maior pagamento, então a indução retroativa seleciona {answer}.",
			},
			{
				kind:   "ef_bi_rollback",
				params: []param{r("u1", 1, 200), r("u2", 1, 200), r("u3", 1, 200)},
				compute: func(p map[string]int) int {
					return maxInt(p["u1"], minInt(p["u2"], p["u3"]))
				},
				question:    "O jogador 1 move primeiro e pode encerrar com pagamento {u1} ou passar para o jogador 2. Se o jogador 2 mover, o jogador 2 escolhe entre os pagamentos terminais {u2} e {u3} para o jogador 1, minimizando o pagamento do jogador 1. Encontre o pagamento do jogador 1 sob indução retroativa.",
				explanation: "No nó do jogador 2, o valor de continuação é min({u2},{u3}). O jogador 1 então escolhe o melhor entre esse valor de continuação e {u1}, resultando em {answer}.",
			},
			{
				kind:   "ef_bi_takeaway",
				params: []param{r("k", 2, 80), r("rem", 1, 2)},
				derive: func(p map[string]int) {
					p["n"] = 3*p["k"] + p["rem"]
					del(p, "k", "rem")
				},
				compute: func(p map[string]int) int {
					return p["n"] % 3
				},
				question:    "Os jogadores alternam removendo 1 ou 2 fichas de uma pilha, e o jogador que pega a última ficha vence. Há {n} fichas no início. Encontre o número de fichas que o primeiro jogador deve remover na primeira jogada para forçar uma vitória.",
				explanation: "A indução retroativa mostra que múltiplos de 3 são posições perdedoras. Como {n} deixa resto {answer} módulo 3, remover {answer} ficha ou fichas deixa um múltiplo de 3 para o oponente.",
			},
		},
	},
	{
		id:    "games.ef.subgame_perfect",
		label: "Equilíbrio de Nash perfeito em subjogos",
		families: [3]family{
			{
				kind:   "ef_spne_proper_subgames",
				params: []param{r("b", 2, 7), r("d", 2, 12)},
				compute: func(p map[string]int) int {
					return (ipow(p["b"], p["d"])-1)/(p["b"]-1) - 1
				},
				question:    "Uma árvore de jogo {b}-ária completa de profundidade {d} tem informação perfeita, com um nó de decisão em cada nó não terminal. Encontre o número de subjogos próprios.",
				explanation: "A árvore tem (b elevado a d-1)/(b-1) nós de decisão, e todo nó de decisão exceto a raiz é raiz de um subjogo próprio. Assim, a contagem é {answer}.",
			},
			{
				kind:   "ef_spne_tree_value",
				params: []param{r("a", 1, 200), r("b", 1, 200), r("c", 1, 200), r("d", 1, 200)},
				compute: func(p map[string]int) int {
					return maxInt(minInt(p["a"], p["b"]), minInt(p["c"], p["d"]))
				},
				question:    "O jogador 1 na raiz escolhe entre o ramo A e o ramo B. No ramo A, o jogador 2 escolhe entre os pagamentos {a} e {b} para o jogador 1; no ramo B, o jogador 2 escolhe entre os pagamentos {c} e {d}. Encontre o pagamento do jogador 1 no equilíbrio perfeito em subjogos.",
				explanation: "Resolver cada subjogo por indução retroativa dá min({a},{b}) no ramo A e min({c},{d}) no ramo B. O jogador 1 seleciona o maior valor de ramo, que é {answer}.",
			},
			{
				kind:   "ef_spne_entry",
				params: []param{r("f", 1, 100), r("a", 1, 100), r("o", 10, 100), r("delta", 1, 80), r("d", 1, 50)},
				derive: func(p map[string]int) {
					p["e"] = p["o"] + p["delta"]
					del(p, "delta")
				},
				compute: func(p map[string]int) int {
					if p["f"] >= p["a"] {
						return p["o"]
					}
					return p["e"]
				},
				question:    "Um incumbente ganha {f} ao lutar contra a entrada e {a} ao acomodá-la. Um potencial entrante ganha {o} ao ficar de fora, {e} ao entrar se acomodado e perde {d} ao entrar se houver luta. Encontre o pagamento do entrante no equilíbrio perfeito em subjogos.",
				explanation: "Se {f} é pelo menos {a}, o incumbente luta de forma crível, então o entrante fica de fora e ganha {o}. Caso contrário, o incumbente acomoda e o entrante entra para ganhar {e}. O pagamento perfeito em subjogos é {answer}.",
			},
		},
	},
	{
		id:    "games.ef.credible_threats",
		label: "Compromisso, ameaças críveis e liderança de Stackelberg",
		families: [3]family{
			{
				kind:   "ef_cred_stackelberg",
				params: []param{r("c", 1, 100), r("k", 2, 40)},
				derive: func(p map[string]int) {
					p["A"] = p["c"] + 4*p["k"]
					del(p, "k")
				},
				compute: func(p map[string]int) int {
					return (p["A"] - p["c"]) / 4
				},
				question:    "Um líder de Stackelberg e um seguidor enfrentam demanda inversa P = {A} - Q e cada um tem custo marginal {c}. O líder se compromete primeiro e o seguidor responde da melhor forma. Encontre a quantidade de equilíbrio do seguidor.",
				explanation: "O seguidor escolhe q2 = ({A}-{c}-q1)/2. O líder escolhe q1 = ({A}-{c})/2, então o seguidor oferta ({A}-{c})/4 = {answer}.",
			},
			{
				kind:   "ef_cred_threat_gain",
				params: []param{r("f", 1, 100), r("a", 1, 100)},
				compute: func(p map[string]int) int {
					return p["f"] - p["a"]
				},
				question:    "O pagamento de um incumbente ao lutar contra a entrada é {f} e seu pagamento ao acomodar a entrada é {a}. Encontre a vantagem de pagamento do incumbente ao lutar em vez de acomodar; um valor não negativo torna a ameaça de luta crível.",
				explanation: "A vantagem é {f}-{a} = {answer}. A ameaça é crível precisamente quando essa diferença é não negativa.",
			},
			{
				kind:   "ef_cred_deterrence",
				params: []param{r("M", 100, 1000), r("D", 10, 500), r("C", 10, 400)},
				compute: func(p map[string]int) int {
					return p["M"] - p["D"] - p["C"]
				},
				question:    "Um incumbente ganha lucro de monopólio {M} se impedir a entrada e lucro de duopólio {D} se a entrada ocorrer. A dissuasão exige um custo de compromisso {C}. Encontre o ganho líquido de impedir a entrada.",
				explanation: "A dissuasão substitui {D} por {M}, mas custa {C}, então o ganho líquido é {M}-{D}-{C} = {answer}. A dissuasão vale a pena apenas quando esse valor é não negativo.",
			},
		},
	},
	{
		id:    "games.ef.finitely_repeated",
		label: "Jogos repetidos finitamente e desintegração",
		families: [3]family{
			{
				kind:   "ef_finrep_total",
				params: []param{r("T", 2, 50), r("u", 1, 50)},
				compute: func(p map[string]int) int {
					return p["T"] * p["u"]
				},
				question:    "Um jogo de etapa é repetido por {T} períodos e o pagamento da etapa é {u} em todos os períodos. Encontre o pagamento total sem desconto ao longo de todos os períodos.",
				explanation: "O pagamento total é o pagamento por período vezes o número de períodos, então {T}·{u} = {answer}.",
			},
			{
				kind:   "ef_finrep_unravel",
				params: []param{r("T", 2, 50), r("d", 1, 50), r("c", 1, 50)},
				compute: func(p map[string]int) int {
					return p["T"] * p["d"]
				},
				question:    "Um jogo repetido finitamente dura {T} períodos. A cooperação mútua pagaria {c} por período, mas o equilíbrio de Nash do jogo de etapa paga {d} por período. Encontre o pagamento total no único equilíbrio perfeito em subjogos.",
				explanation: "A indução retroativa desintegra a cooperação a partir do período final, então o resultado de Nash da etapa {d} é jogado em todos os períodos. Ao longo de {T} períodos, o pagamento total é {T}·{d} = {answer}.",
			},
			{
				kind:   "ef_finrep_last_gain",
				params: []param{r("c", 1, 100), r("g", 1, 80)},
				derive: func(p map[string]int) {
					p["t"] = p["c"] + p["g"]
					del(p, "g")
				},
				compute: func(p map[string]int) int {
					return p["t"] - p["c"]
				},
				question:    "No período final de um jogo repetido finitamente, cooperar paga {c} e desviar paga {t}. Encontre o ganho de um período ao desviar.",
				explanation: "O período final não tem valor de continuação, então o ganho do desvio é {t}-{c} = {answer}.",
			},
		},
	},
	{
		id:    "games.ef.infinitely_repeated",
		label: "Jogos repetidos infinitamente e pagamentos descontados",
		families: [3]family{
			{
				kind:   "ef_infrep_pv_const",
				params: []param{r("a", 1, 8), r("delta", 1, 8), r("k", 2, 30)},
				derive: func(p map[string]int) {
					p["b"] = p["a"] + p["delta"]
					p["u"] = p["k"] * p["delta"]
					del(p, "delta", "k")
				},
				compute: func(p map[string]int) int {
					return p["u"] * p["b"] / (p["b"] - p["a"])
				},
				question:    "Um jogo repetido infinitamente tem fator de desconto {a}/{b} e paga um pagamento de etapa constante {u} a cada período a partir de agora. Encontre o valor presente do fluxo infinito de pagamentos.",
				explanation: "A série geométrica soma u/(1-delta) = {u}/(1-{a}/{b}) = {u}·{b}/({b}-{a}) = {answer}.",
			},
			{
				kind:   "ef_infrep_continuation",
				params: []param{r("a", 1, 8), r("delta", 1, 8), r("k", 2, 30)},
				derive: func(p map[string]int) {
					p["b"] = p["a"] + p["delta"]
					p["u"] = p["k"] * p["delta"]
					del(p, "delta", "k")
				},
				compute: func(p map[string]int) int {
					return p["a"] * p["u"] / (p["b"] - p["a"])
				},
				question:    "Um jogo repetido infinitamente tem fator de desconto {a}/{b} e um pagamento de etapa constante {u}. O fluxo começa um período a partir de agora, em vez de hoje. Encontre seu valor presente.",
				explanation: "Atrasar o fluxo em um período multiplica o valor usual por delta, resultando em delta·u/(1-delta) = ({a}/{b})·{u}/(1-{a}/{b}) = {answer}.",
			},
			{
				kind:   "ef_infrep_alternating",
				params: []param{r("a3", 1, 30), r("b3", 1, 30)},
				derive: func(p map[string]int) {
					p["a"] = 3 * p["a3"]
					p["b"] = 3 * p["b3"]
					del(p, "a3", "b3")
				},
				compute: func(p map[string]int) int {
					return (4*p["a"] + 2*p["b"]) / 3
				},
				question:    "Um jogo repetido infinitamente tem fator de desconto 1/2. Os pagamentos alternam entre {a} em períodos ímpares e {b} em períodos pares, começando com {a} no período 0. Encontre o valor presente do fluxo de pagamentos.",
				explanation: "Agrupar os períodos dá (a + delta·b)/(1-delta ao quadrado) = ({a}+{b}/2)/(3/4) = (4·{a}+2·{b})/3 = {answer}.",
			},
		},
	},
	{
		id:    "games.ef.grim_trigger",
		label: "Estratégias de gatilho e limiares de paciência",
		families: [3]family{
			{
				kind:   "ef_grim_threshold",
				params: []param{r("p", 1, 50), r("unit", 1, 8), r("r", 1, 9)},
				derive: func(p map[string]int) {
					delta := p["unit"]
					rem := p["r"]
					p["c"] = p["p"] + (10-rem)*delta
					p["d"] = p["p"] + 10*delta
					del(p, "unit", "r")
				},
				compute: func(p map[string]int) int {
					return 100 * (p["d"] - p["c"]) / (p["d"] - p["p"])
				},
				question:    "Em um jogo repetido, cooperar paga {c} por período, um desvio de um período paga {d} e a punição perpétua paga {p} por período. Encontre o fator de desconto mínimo, expresso como uma porcentagem inteira, que sustenta a cooperação sob gatilho implacável.",
				explanation: "A cooperação é sustentável quando c/(1-delta) é pelo menos d + delta·p/(1-delta), equivalentemente delta é pelo menos (d-c)/(d-p). Aqui essa porcentagem é 100·({d}-{c})/({d}-{p}) = {answer} por cento.",
			},
			{
				kind:   "ef_grim_deviation_value",
				params: []param{r("d", 1, 100), r("k", 2, 30), r("a", 1, 8), r("delta", 1, 8)},
				derive: func(p map[string]int) {
					p["b"] = p["a"] + p["delta"]
					p["p"] = p["k"] * p["delta"]
					del(p, "k", "delta")
				},
				compute: func(p map[string]int) int {
					return p["d"] + p["a"]*p["p"]/(p["b"]-p["a"])
				},
				question:    "Um jogo repetido tem fator de desconto {a}/{b}. Um jogador desvia hoje para obter pagamento {d} e então recebe pagamento de punição {p} em todos os períodos posteriores. Encontre o valor presente deste plano de desvio.",
				explanation: "O valor é d + delta·p/(1-delta) = {d} + ({a}/{b})·{p}/(1-{a}/{b}), que simplifica para {answer}.",
			},
			{
				kind:   "ef_grim_net_gain",
				params: []param{r("p", 1, 50), r("gap", 2, 40), r("off", 1, 30)},
				derive: func(p map[string]int) {
					gap := p["gap"]
					p["d"] = p["p"] + gap
					p["c"] = p["p"] + (p["off"] % (gap - 1)) + 1
					del(p, "gap", "off")
				},
				compute: func(p map[string]int) int {
					return p["d"] - 5*p["c"] + 4*p["p"]
				},
				question:    "Em um jogo de gatilho implacável com fator de desconto 4/5, cooperar paga {c} por período, desviar hoje paga {d} e a punição paga {p} para sempre depois. Encontre o ganho líquido em valor presente de desviar hoje em relação a cooperar para sempre.",
				explanation: "Cooperar para sempre vale 5·{c} e desviar hoje vale {d}+4·{p}. Subtraindo dá {answer}.",
			},
		},
	},
	{
		id:    "games.ef.folk_theorem",
		label: "Teorema popular para jogos repetidos",
		families: [3]family{
			{
				kind:   "ef_folk_convex_combo",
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
				question:    "Um pagamento factível para um jogo repetido é uma combinação convexa que atribui peso {p} por cento ao pagamento de etapa {a} e o peso restante a {b}. Encontre o pagamento factível.",
				explanation: "A combinação convexa é ({p}·{a}+(100-{p})·{b})/100 = {answer}.",
			},
			{
				kind:   "ef_folk_cycle_average",
				params: []param{r("x", 1, 100), r("y", 1, 100), r("z", 1, 100)},
				derive: func(p map[string]int) {
					p["a"] = 3 * p["x"]
					p["b"] = 3 * p["y"]
					p["c"] = 3 * p["z"]
					del(p, "x", "y", "z")
				},
				compute: func(p map[string]int) int {
					return (p["a"] + p["b"] + p["c"]) / 3
				},
				question:    "Um jogo repetido alterna entre três pagamentos de etapa {a}, {b} e {c}, passando um terço do tempo em cada um. Encontre o pagamento médio de longo prazo.",
				explanation: "A média de longo prazo é a média igual dos três pagamentos, ({a}+{b}+{c})/3 = {answer}.",
			},
			{
				kind:   "ef_folk_minmax",
				params: []param{r("a", 1, 100), r("b", 1, 100), r("c", 1, 100), r("d", 1, 100)},
				compute: func(p map[string]int) int {
					return maxInt(minInt(p["a"], p["b"]), minInt(p["c"], p["d"]))
				},
				question:    "Um jogo repetido tem a matriz de etapa de soma zero com pagamentos da linha {a}, {b} na linha superior e {c}, {d} na linha inferior. Encontre o valor maximin do jogador 1, o limite inferior individualmente racional no teorema popular.",
				explanation: "O jogador 1 garante min({a},{b}) na linha superior e min({c},{d}) na linha inferior. O valor maximin é a maior garantia, {answer}.",
			},
		},
	},
	{
		id:    "games.ef.rubinstein_bargaining",
		label: "Barganha de Rubinstein com ofertas alternadas",
		families: [3]family{
			{
				kind:   "ef_rub_pie_payoff",
				params: []param{r("idx", 0, 8), r("k", 1, 60)},
				derive: func(p map[string]int) {
					pairs := [][2]int{{1, 3}, {2, 3}, {1, 4}, {3, 7}, {1, 9}, {1, 19}, {7, 13}, {9, 11}, {3, 17}}
					pair := pairs[p["idx"]%len(pairs)]
					p["p"] = pair[0]
					p["q"] = pair[1]
					p["P"] = p["k"] * (pair[0] + pair[1])
					del(p, "idx", "k")
				},
				compute: func(p map[string]int) int {
					return p["P"] * p["q"] / (p["p"] + p["q"])
				},
				question:    "Na barganha de Rubinstein com ofertas alternadas, ambos os jogadores têm fator de desconto {p}/{q} e barganham sobre um bolo de tamanho {P}. Encontre o pagamento de equilíbrio do primeiro proponente.",
				explanation: "Com fatores de desconto iguais, o primeiro proponente recebe 1/(1+delta) do bolo, que é {q}/({p}+{q}) de {P} e é igual a {answer}.",
			},
			{
				kind:   "ef_rub_delayed_agreement",
				params: []param{r("k", 1, 4), r("m", 2, 100)},
				derive: func(p map[string]int) {
					p["S"] = p["m"] * ipow(2, p["k"])
					del(p, "m")
				},
				compute: func(p map[string]int) int {
					return p["S"] / ipow(2, p["k"])
				},
				question:    "A barganha sobre o excedente {S} chega a um acordo após {k} períodos, e ambos os jogadores descontam pagamentos futuros por 1/2 por período. Encontre o valor presente do acordo.",
				explanation: "Descontar {S} por (1/2) elevado a k dá {S}/2 elevado a k = {answer}.",
			},
			{
				kind:   "ef_rub_breakdown",
				params: []param{r("q", 1, 30), r("k", 2, 40)},
				derive: func(p map[string]int) {
					p["u"] = p["k"] * p["q"]
					del(p, "k")
				},
				compute: func(p map[string]int) int {
					return 100 * p["u"] / p["q"]
				},
				question:    "A barganha começa com um pagamento {u} recebido hoje. Após cada rodada, o processo termina com probabilidade {q} por cento e, caso contrário, continua para outra rodada com o mesmo pagamento não descontado {u}. Encontre o valor presente esperado do fluxo de pagamentos.",
				explanation: "Após cada rodada paga, o processo sobrevive com probabilidade 1-{q}/100, que age como um fator de desconto. O fluxo geométrico vale u/(q/100) = 100·{u}/{q} = {answer}.",
			},
		},
	},
	{
		id:    "games.ef.behavioral_kuhn",
		label: "Memória perfeita e teorema de equivalência de Kuhn",
		families: [3]family{
			{
				kind:   "ef_kuhn_pure_count",
				params: []param{r("a", 2, 9), r("h", 2, 12)},
				compute: func(p map[string]int) int {
					return ipow(p["a"], p["h"])
				},
				question:    "Um jogador com memória perfeita tem {h} conjuntos de informação e {a} ações disponíveis em cada um. Encontre o número de estratégias puras que o teorema de equivalência de Kuhn relaciona com estratégias comportamentais.",
				explanation: "Uma estratégia pura atribui uma ação a cada um dos {h} conjuntos de informação, dando {a} elevado a h = {answer} estratégias puras.",
			},
			{
				kind:   "ef_kuhn_path_prob",
				params: []param{r("a", 1, 9), r("b", 1, 9), r("c", 1, 9)},
				derive: func(p map[string]int) {
					p["p"] = 10 * p["a"]
					p["q"] = 10 * p["b"]
					p["r"] = 10 * p["c"]
					del(p, "a", "b", "c")
				},
				compute: func(p map[string]int) int {
					return p["p"] * p["q"] * p["r"] / 1000
				},
				question:    "Uma estratégia comportamental escolhe uma ação particular em três conjuntos de informação sucessivos com probabilidades {p}, {q} e {r} por cento. Em 1000 execuções independentes, encontre o número esperado de execuções que seguem exatamente este caminho.",
				explanation: "A probabilidade do caminho é ({p}/100)·({q}/100)·({r}/100). Multiplicando por 1000 dá {answer} execuções esperadas.",
			},
			{
				kind:   "ef_kuhn_behavior_payoff",
				params: []param{r("x", 1, 50), r("y", 1, 50), r("z", 1, 50), r("a10", 1, 9), r("b10", 1, 9)},
				derive: func(p map[string]int) {
					p["p"] = 10 * p["a10"]
					p["q"] = 10 * p["b10"]
					p["u1"] = 100 * p["x"]
					p["u2"] = 100 * p["y"]
					p["u3"] = 100 * p["z"]
					del(p, "x", "y", "z", "a10", "b10")
				},
				compute: func(p map[string]int) int {
					cont := (p["q"]*p["u2"] + (100-p["q"])*p["u3"]) / 100
					return (p["p"]*p["u1"] + (100-p["p"])*cont) / 100
				},
				question:    "Na raiz, um jogador randomiza entre um pagamento imediato {u1} e um nó de continuação, escolhendo a ação imediata com probabilidade {p} por cento. No nó de continuação, o jogador recebe {u2} ou {u3}, escolhendo {u2} com probabilidade {q} por cento. Encontre o pagamento esperado dessa estratégia de comportamento.",
				explanation: "O valor de continuação é ({q}·{u2}+(100-{q})·{u3})/100. Ponderando-o em relação a {u1} pela probabilidade da raiz {p}, obtém-se {answer}.",
			},
		},
	},
}
