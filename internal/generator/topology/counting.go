package topology

import (
	"fmt"
	"math/rand"
	"strconv"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
)

// topoVerdict is one candidate in a counting question. yes records whether the
// candidate has the property the question asks about, and note says why in one
// short clause. Every pool holds eight yes cases and eight no cases, so drawing
// eight candidates gives a count anywhere from zero to eight and the answer
// stays a small integer while the stem changes with every draw.
type topoVerdict struct {
	label string
	yes   bool
	note  string
}

const topoDraw = 8

// countTopoVerdicts draws eight distinct candidates from pool and asks how many
// have the property. The answer is the count, so the question is production
// rather than recognition; the explanation still names every verdict.
func countTopoVerdicts(lead string, pool []topoVerdict) generator.Problem {
	var yes, no []topoVerdict
	for _, v := range pool {
		if v.yes {
			yes = append(yes, v)
		} else {
			no = append(no, v)
		}
	}
	if len(yes) > topoDraw {
		yes = yes[:topoDraw]
	}
	if len(no) > topoDraw {
		no = no[:topoDraw]
	}
	// Choose the answer first, then fill the list to match it. Sampling eight
	// candidates and counting would reach 0 and 8 only when every draw lands on
	// the same side, which is too rare to keep all nine answers alive.
	var chosen []topoVerdict
	var question string
	count := 0
	for attempt := 0; attempt < 40; attempt++ {
		count = rand.Intn(topoDraw + 1)
		if count > len(yes) {
			count = len(yes)
		}
		if topoDraw-count > len(no) {
			count = topoDraw - len(no)
		}
		rand.Shuffle(len(yes), func(i, j int) { yes[i], yes[j] = yes[j], yes[i] })
		rand.Shuffle(len(no), func(i, j int) { no[i], no[j] = no[j], no[i] })
		chosen = append([]topoVerdict{}, yes[:count]...)
		chosen = append(chosen, no[:topoDraw-count]...)
		rand.Shuffle(len(chosen), func(i, j int) { chosen[i], chosen[j] = chosen[j], chosen[i] })

		parts := make([]string, 0, topoDraw)
		for i, v := range chosen {
			parts = append(parts, fmt.Sprintf("(%s) %s", string(rune('a'+i)), v.label))
		}
		question = fmt.Sprintf("%s %s (digite um número)", lead, strings.Join(parts, " "))
		// A label such as S^2 or Z/2 can contain the count itself. Redraw the
		// count until the stem does not hand the answer away.
		if !strings.Contains(question, strconv.Itoa(count)) {
			break
		}
	}

	notes := make([]string, 0, topoDraw)
	for _, v := range chosen {
		verdict := "não"
		if v.yes {
			verdict = "sim"
		}
		notes = append(notes, fmt.Sprintf("%s: %s, %s", v.label, verdict, v.note))
	}
	return generator.Problem{
		Question:    question,
		Answer:      strconv.Itoa(count),
		Explanation: strings.Join(notes, "; ") + ".",
		Facts:       map[string]string{"count": strconv.Itoa(count)},
	}
}

func openClosedProblem() generator.Problem {
	a := rand.Intn(20) - 10
	b := a + 1 + rand.Intn(8)
	c := b + 1 + rand.Intn(5)
	d := c + 1 + rand.Intn(5)
	kind := "open"
	if rand.Intn(2) == 0 {
		kind = "closed"
	}
	pick := func(open, closed bool) bool {
		if kind == "open" {
			return open
		}
		return closed
	}
	pool := []topoVerdict{
		{fmt.Sprintf("(%d, %d)", a, b), pick(true, false), "um intervalo aberto é aberto e não fechado"},
		{fmt.Sprintf("(-inf, %d)", b), pick(true, false), "um raio aberto é aberto e não é fechado"},
		{fmt.Sprintf("R \\ {%d}", a), pick(true, false), "remover um ponto deixa um conjunto aberto que não é fechado"},
		{fmt.Sprintf("(%d, %d) união (%d, %d)", a, b, c, d), pick(true, false), "uma união de intervalos abertos é aberta e não é fechada"},
		{fmt.Sprintf("(%d, inf)", b), pick(true, false), "um raio aberto é aberto e não é fechado"},
		{fmt.Sprintf("(-inf, %d) união (%d, inf)", a, b), pick(true, false), "uma união de raios abertos é aberta e não é fechada"},
		{fmt.Sprintf("[%d, %d]", a, b), pick(false, true), "um intervalo fechado é fechado e não é aberto"},
		{fmt.Sprintf("[%d, inf)", a), pick(false, true), "um raio fechado é fechado e não é aberto"},
		{fmt.Sprintf("{%d, %d}", a, b), pick(false, true), "um conjunto finito é fechado e não é aberto"},
		{fmt.Sprintf("[%d, %d] união [%d, %d]", a, b, c, d), pick(false, true), "uma união finita de intervalos fechados é fechada e não é aberta"},
		{"N", pick(false, true), "os números naturais formam um conjunto fechado que não é aberto"},
		{fmt.Sprintf("{%d, %d, %d}", a, b, c), pick(false, true), "um conjunto finito é fechado e não é aberto"},
		{"R", pick(true, true), "R é ao mesmo tempo aberto e fechado"},
		{"o conjunto vazio", pick(true, true), "o conjunto vazio é ao mesmo tempo aberto e fechado"},
		{fmt.Sprintf("(%d, %d]", a, b), pick(false, false), "um intervalo semiaberto não é aberto nem fechado"},
		{fmt.Sprintf("[%d, %d)", a, b), pick(false, false), "um intervalo semiaberto não é aberto nem fechado"},
		{"Q", pick(false, false), "os racionais têm interior vazio e fecho R"},
		{"R menos Q", pick(false, false), "os irracionais têm interior vazio e fecho R"},
	}
	return countTopoVerdicts(fmt.Sprintf("Quantos desses subconjuntos de R são %s?", kind), pool)
}

func compactProblem() generator.Problem {
	a := rand.Intn(12) - 6
	b := a + 1 + rand.Intn(6)
	c := b + 1 + rand.Intn(4)
	d := c + 1 + rand.Intn(4)
	pool := []topoVerdict{
		{fmt.Sprintf("[%d, %d]", a, b), true, "um intervalo fechado e limitado é compacto"},
		{fmt.Sprintf("{%d, %d}", a, b), true, "um conjunto finito é compacto"},
		{fmt.Sprintf("[%d, %d] união [%d, %d]", a, b, c, d), true, "uma união finita de conjuntos compactos é compacta"},
		{"o conjunto vazio", true, "o conjunto vazio é compacto"},
		{fmt.Sprintf("{%d}", a), true, "um conjunto com um único ponto é compacto"},
		{fmt.Sprintf("[%d, %d] união {%d}", a, b, c), true, "uma união finita de conjuntos compactos é compacta"},
		{"{0} união {1/n : n >= 1}", true, "o conjunto é fechado e limitado"},
		{fmt.Sprintf("[%d, %d] intersecção Z", a, b), true, "um conjunto finito é compacto"},
		{fmt.Sprintf("(%d, %d)", a, b), false, "o intervalo aberto é limitado mas não é fechado"},
		{fmt.Sprintf("[%d, inf)", a), false, "o raio é fechado mas não é limitado"},
		{fmt.Sprintf("(%d, %d]", a, b), false, "o intervalo semiaberto não é fechado"},
		{"Z", false, "os inteiros são fechados mas não são limitados"},
		{"R", false, "R é fechado mas não é limitado"},
		{"Q", false, "os racionais não são fechados em R"},
		{"R menos Q", false, "os irracionais não são fechados em R"},
		{fmt.Sprintf("(%d, inf) intersecta Q", a), false, "o conjunto não é fechado em R"},
	}
	return countTopoVerdicts("Quantos desses subconjuntos de R são compactos?", pool)
}

func connectedProblem() generator.Problem {
	a := rand.Intn(12) - 6
	b := a + 1 + rand.Intn(6)
	c := b + 1 + rand.Intn(4)
	d := c + 1 + rand.Intn(4)
	pool := []topoVerdict{
		{fmt.Sprintf("(%d, %d)", a, b), true, "um intervalo é conexo"},
		{fmt.Sprintf("{%d}", a), true, "um conjunto de um ponto é conexo"},
		{fmt.Sprintf("[%d, %d]", a, b), true, "um intervalo é conexo"},
		{"R", true, "R é conexo"},
		{fmt.Sprintf("[%d, %d] união [%d, %d]", a, b, b, c), true, "os intervalos se sobrepõem, então a união é conexa"},
		{fmt.Sprintf("(%d, inf)", a), true, "uma semirreta é um intervalo e é conexa"},
		{fmt.Sprintf("(-inf, %d)", b), true, "uma semirreta é um intervalo e é conexa"},
		{fmt.Sprintf("[%d, inf)", a), true, "uma semirreta é um intervalo e é conexa"},
		{fmt.Sprintf("(%d, %d) união (%d, %d)", a, b, c, d), false, "os dois intervalos são separados"},
		{fmt.Sprintf("{%d, %d}", a, b), false, "um conjunto de dois pontos é desconexo"},
		{"Q", false, "os racionais são totalmente desconexos"},
		{"Z", false, "os inteiros são totalmente desconexos"},
		{"R menos Q", false, "os irracionais são totalmente desconexos"},
		{"o conjunto de Cantor", false, "o conjunto de Cantor é totalmente desconexo"},
		{fmt.Sprintf("{%d, %d, %d}", a, b, c), false, "um conjunto de três pontos é desconexo"},
		{fmt.Sprintf("[%d, %d] união [%d, %d]", a, b, d, d+1), false, "os dois intervalos fechados são separados"},
	}
	return countTopoVerdicts("Quantos desses subconjuntos de R são conexos?", pool)
}

func continuousProblem() generator.Problem {
	a := rand.Intn(12) - 6
	k := 1 + rand.Intn(5)
	m := 1 + rand.Intn(5)
	pool := []topoVerdict{
		{fmt.Sprintf("x^2 + %dx + %d", k, m), true, "um polinômio é contínuo"},
		{fmt.Sprintf("|x - %d|", a), true, "o valor absoluto de uma função contínua é contínuo"},
		{fmt.Sprintf("1/(x^2 + %d)", k), true, "o denominador nunca se anula"},
		{"sin x", true, "a função seno é contínua"},
		{"e^x", true, "a exponencial é contínua"},
		{"cos x", true, "a função cosseno é contínua"},
		{"x^3", true, "um polinômio é contínuo"},
		{fmt.Sprintf("x + 1/(x^2 + %d)", k), true, "uma soma de funções contínuas é contínua"},
		{"floor(x)", false, "a função piso salta em todo inteiro"},
		{fmt.Sprintf("1/(x - %d)", a), false, "a função tem um polo em x = a"},
		{"1/x", false, "a função tem um polo em x = 0"},
		{fmt.Sprintf("sqrt(x - %d)", a), false, "a função não está definida para x < a"},
		{"tan x", false, "a tangente tem polos em múltiplos ímpares de pi/2"},
		{fmt.Sprintf("1/(x - %d)^2", a), false, "a função tem um polo em x = a"},
		{"a função degrau", false, "a função degrau salta na origem"},
		{fmt.Sprintf("ln|x - %d|", a), false, "o logaritmo tem um polo em x = a"},
	}
	return countTopoVerdicts("Quantas dessas funções são contínuas em R?", pool)
}

func limitPointProblem() generator.Problem {
	pool := []topoVerdict{
		{"{1/n : n >= 1}", true, "a sequência 1/n converge para 0"},
		{"(-1, 1)", true, "toda vizinhança de 0 intersecta o intervalo"},
		{"(0, 1)", true, "toda vizinhança de 0 intersecta o intervalo"},
		{"Q", true, "os racionais são densos, então se acumulam em 0"},
		{"R menos Q", true, "os irracionais são densos, então se acumulam em 0"},
		{"o conjunto de Cantor", true, "0 é um ponto não isolado do conjunto de Cantor"},
		{"{1/n : n >= 1} união {0}", true, "0 é o limite da sequência 1/n"},
		{"R", true, "todo ponto de R é ponto de acumulação de R"},
		{"Z", false, "cada inteiro tem uma bola de raio 1/2 que não intersecta o restante de Z"},
		{"N", false, "cada número natural é isolado em N"},
		{"{1}", false, "o conjunto unitário {1} não tem outros pontos próximos de 0"},
		{"{1/2, 1/3}", false, "o conjunto é finito e se mantém afastado de 0"},
		{"(1, 2)", false, "o intervalo é limitado e afastado de 0"},
		{"{2^n : n >= 1}", false, "o conjunto é ilimitado e se mantém afastado de 0"},
		{"[1, 2]", false, "o intervalo é limitado e afastado de 0"},
		{"{0}", false, "uma vizinhança de 0 intersecta o conjunto apenas em 0"},
	}
	return countTopoVerdicts("Em R com a topologia usual, para quantos desses conjuntos 0 é ponto de acumulação?", pool)
}

func completeMetricProblem() generator.Problem {
	pool := []topoVerdict{
		{"R", true, "toda sequência de Cauchy de reais converge"},
		{"C", true, "o plano complexo é completo"},
		{"R^2", true, "o espaço euclidiano é completo"},
		{"[0, 1]", true, "um subconjunto fechado de um espaço completo é completo"},
		{"Z", true, "Z é fechado em R e, portanto, completo"},
		{"o conjunto de Cantor", true, "o conjunto de Cantor é compacto e, portanto, completo"},
		{"um subconjunto finito de R", true, "um conjunto finito não tem sequência de Cauchy sem cauda constante"},
		{"[0, 1] união [2, 3]", true, "uma união finita de subconjuntos fechados de R é fechada"},
		{"Q", false, "uma sequência de Cauchy de racionais pode convergir para sqrt(2), que não é racional"},
		{"(0, 1)", false, "1/n é de Cauchy em (0, 1), mas seu limite 0 está faltando"},
		{"R menos Q", false, "uma sequência de irracionais pode convergir para um racional"},
		{"R menos {0}", false, "1/n é de Cauchy em R menos {0}, mas seu limite 0 está faltando"},
		{"[0, 1)", false, "a sequência 1 - 1/n é de Cauchy com limite 1 fora do conjunto"},
		{"Q intersecta [0, 1]", false, "os racionais em [0, 1] não têm limites como sqrt(2)/2"},
		{"(0, inf)", false, "a sequência 1/n é de Cauchy com limite 0 fora do conjunto"},
		{"{1/n : n >= 1}", false, "a sequência 1/n é de Cauchy no conjunto, mas seu limite 0 está faltando"},
	}
	return countTopoVerdicts("Quantos desses espaços métricos são completos com a métrica usual?", pool)
}

func basisProblem() generator.Problem {
	pool := []topoVerdict{
		{"intervalos abertos (a, b) com a, b reais", true, "todo conjunto aberto é uma união de intervalos abertos"},
		{"intervalos abertos (p, q) com p, q racionais", true, "extremos racionais refinam todo intervalo aberto"},
		{"bolas abertas B(q, r) com q, r racionais", true, "centros e raios racionais refinam toda bola"},
		{"intervalos abertos com extremos racionais diádicos", true, "os racionais diádicos são densos em R"},
		{"intervalos abertos com extremos decimais finitos", true, "os decimais finitos são densos em R"},
		{"bolas abertas B(x, r) com x real e r racional", true, "um raio racional refina toda bola"},
		{"intervalos abertos com extremos algébricos", true, "os números algébricos são enumeráveis e densos"},
		{"raios (-inf, q) e (q, inf) com q racional", true, "suas interseções finitas dão intervalos abertos racionais"},
		{"intervalos fechados [a, b]", false, "uma união de intervalos fechados não precisa ser aberta"},
		{"conjuntos unitários {x}", false, "uniões de conjuntos unitários dão apenas conjuntos discretos"},
		{"intervalos semiabertos [a, b)", false, "o extremo semiaberto não pode ser produzido por uma união"},
		{"intervalos semiabertos (a, b]", false, "o extremo semiaberto não pode ser produzido por uma união"},
		{"subconjuntos finitos de R", false, "uniões finitas permanecem finitas e não podem dar um intervalo aberto"},
		{"os inteiros Z", false, "uniões de inteiros nunca são intervalos abertos"},
		{"os conjuntos unitários {n} para inteiros n", false, "a coleção gera apenas subconjuntos de Z"},
		{"bolas fechadas com centros e raios racionais", false, "uniões de bolas fechadas não precisam ser abertas"},
	}
	return countTopoVerdicts("Quantas dessas coleções formam uma base para a topologia euclidiana em R?", pool)
}

func subspaceProblem() generator.Problem {
	pool := []topoVerdict{
		{"(0, 1)", true, "é o traço do intervalo aberto (0, 1)"},
		{"[0, 1/2)", true, "é (-1, 1/2) intersectado com [0, 1]"},
		{"(1/2, 1]", true, "é (1/2, 2) intersectado com [0, 1]"},
		{"[0, 1]", true, "todo o subespaço é aberto em si mesmo"},
		{"o conjunto vazio", true, "o conjunto vazio é aberto em todo espaço"},
		{"[0, 1/3) união (2/3, 1]", true, "cada parte é o traço de um conjunto aberto do ambiente"},
		{"(1/4, 3/4)", true, "já é aberto em R e está contido em Y"},
		{"[0, 1/4) união (3/4, 1]", true, "cada parte das extremidades é o traço de um conjunto aberto do ambiente"},
		{"{0}", false, "toda vizinhança de 0 em Y também contém pontos de (0, 1)"},
		{"{1}", false, "toda vizinhança de 1 em Y também contém pontos abaixo de 1"},
		{"{1/2}", false, "um conjunto unitário dentro de Y não é aberto no subespaço"},
		{"[0, 1/2]", false, "seu ponto extremo direito não pode ser separado dos pontos acima de 1/2"},
		{"(0, 1/2]", false, "seu ponto extremo direito não pode ser separado dos pontos acima de 1/2"},
		{"[1/3, 2/3]", false, "o intervalo fechado contém seus pontos extremos e não é aberto"},
		{"Q intersecta [0, 1]", false, "os racionais não são abertos no subespaço"},
		{"Z intersectado com [0, 1]", false, "o conjunto finito {0, 1} não é aberto em Y"},
	}
	return countTopoVerdicts("No subespaço Y = [0, 1] de R, quantos desses subconjuntos são abertos em Y?", pool)
}

func denseProblem() generator.Problem {
	pool := []topoVerdict{
		{"Q", true, "os racionais intersectam todo intervalo aberto não vazio"},
		{"R menos Q", true, "os irracionais intersectam todo intervalo aberto não vazio"},
		{"R", true, "R é fechado e contém todos os pontos"},
		{"os racionais diádicos", true, "os racionais diádicos aproximam todo real"},
		{"os decimais finitos", true, "os decimais finitos aproximam todo real"},
		{"Q menos {0}", true, "remover um ponto deixa os racionais densos"},
		{"os números algébricos", true, "os números algébricos são enumeráveis e contêm Q"},
		{"Q + sqrt(2)", true, "uma translação de Q ainda é densa"},
		{"Z", false, "os inteiros são fechados e discretos em R"},
		{"N", false, "os números naturais são fechados e discretos em R"},
		{"{0, 1, 2}", false, "um conjunto finito é fechado e não é denso"},
		{"(0, 1)", false, "o fecho de (0, 1) é [0, 1], não R"},
		{"{1/n : n >= 1}", false, "o conjunto se acumula apenas em 0"},
		{"o conjunto de Cantor", false, "o conjunto de Cantor é fechado e tem interior vazio"},
		{"[0, 1]", false, "o fecho de [0, 1] é [0, 1], não R"},
		{"Q intersecta [0, 1]", false, "o fecho é [0, 1], não R"},
	}
	return countTopoVerdicts("Quantos desses subconjuntos são densos em R com a topologia euclidiana?", pool)
}

func homeomorphismProblem() generator.Problem {
	pool := []topoVerdict{
		{"connectedness", true, "a imagem contínua de um espaço conexo é conexa"},
		{"compactness", true, "a imagem contínua de um espaço compacto é compacta"},
		{"ser de Hausdorff", true, "a separação de Hausdorff é preservada por homeomorfismo"},
		{"conexidade por caminhos", true, "os caminhos se transportam ao longo de um homeomorfismo"},
		{"separability", true, "a imagem de um conjunto enumerável denso permanece enumerável e densa"},
		{"metrizability", true, "transportar a métrica ao longo de um homeomorfismo dá uma métrica"},
		{"segundo-enumerabilidade", true, "a imagem de uma base enumerável é uma base enumerável"},
		{"a característica de Euler", true, "é calculada a partir da mesma estrutura de células"},
		{"boundedness", false, "R e (0, 1) são homeomorfos, mas apenas um é limitado"},
		{"o diâmetro", false, "o diâmetro depende da métrica escolhida"},
		{"completeness", false, "R e (0, 1) são homeomorfos, mas apenas R é completo"},
		{"limitação total", false, "uma métrica limitada pode ser transportada para uma ilimitada"},
		{"ser uma sequência de Cauchy", false, "a propriedade de Cauchy depende da métrica, não da topologia"},
		{"ser aberto em R", false, "um homeomorfismo de R não precisa preservar a imersão ambiente"},
		{"ser fechado em R", false, "um homeomorfismo de R não precisa preservar a imersão ambiente"},
		{"a distância entre dois pontos", false, "distâncias não são dados topológicos"},
	}
	return countTopoVerdicts("Quantas dessas propriedades são preservadas por todo homeomorfismo?", pool)
}

func hausdorffProblem() generator.Problem {
	pool := []topoVerdict{
		{"R com a topologia usual", true, "espaços métricos são de Hausdorff"},
		{"[0, 1] com a topologia induzida", true, "um subespaço de um espaço de Hausdorff é de Hausdorff"},
		{"qualquer espaço métrico", true, "bolas abertas separam pontos distintos"},
		{"a topologia discreta em um conjunto de dois pontos", true, "conjuntos unitários são conjuntos abertos disjuntos"},
		{"R^2 com a topologia euclidiana", true, "a métrica euclidiana é de Hausdorff"},
		{"o conjunto de Cantor", true, "é um subespaço de R"},
		{"um produto de dois espaços de Hausdorff", true, "produtos de espaços de Hausdorff são de Hausdorff"},
		{"Z com a topologia discreta", true, "todo espaço discreto é de Hausdorff"},
		{"a topologia cofinita em um conjunto infinito", false, "quaisquer dois conjuntos abertos não vazios se intersectam"},
		{"a topologia indiscreta em um conjunto de dois pontos", false, "os únicos conjuntos abertos são o conjunto vazio e o espaço todo"},
		{"o espaço de Sierpinski", false, "seus dois pontos não podem ser separados"},
		{"a topologia de Zariski em R", false, "conjuntos abertos não vazios têm complementos finitos"},
		{"a topologia cofinita em R", false, "quaisquer dois conjuntos abertos não vazios se intersectam"},
		{"a topologia do ponto particular em R", false, "todo conjunto aberto não vazio contém o ponto particular"},
		{"a topologia do ponto excluído em R", false, "os conjuntos abertos se sobrepõem em todos os outros pontos"},
		{"a topologia cocontável em um conjunto não enumerável", false, "quaisquer dois conjuntos abertos não vazios se intersectam"},
	}
	return countTopoVerdicts("Quantos desses espaços são de Hausdorff?", pool)
}

func urysohnProblem() generator.Problem {
	pool := []topoVerdict{
		{"um espaço normal com conjuntos fechados disjuntos A e B tem um f contínuo com f = 0 em A e f = 1 em B", true, "este é o lema de Urysohn"},
		{"a função separadora pode ser escolhida contínua", true, "a continuidade é o ponto do lema"},
		{"a função separadora assume valores em [0, 1]", true, "o lema produz uma aplicação no intervalo unitário"},
		{"o lema se aplica a espaços métricos", true, "todo espaço métrico é normal"},
		{"o lema se aplica a espaços de Hausdorff compactos", true, "espaços de Hausdorff compactos são normais"},
		{"o lema precisa que A e B sejam fechados e disjuntos", true, "estas são suas hipóteses"},
		{"a extensão de Tietze estende uma função de Urysohn", true, "Tietze generaliza o lema"},
		{"o lema dá f(A) = {0} e f(B) = {1}", true, "os conjuntos são separados exatamente"},
		{"o lema precisa que A e B sejam abertos e disjuntos", false, "as hipóteses usam conjuntos fechados"},
		{"o lema se aplica em todo espaço de Hausdorff", false, "Hausdorff sozinho não dá vizinhanças fechadas disjuntas"},
		{"o lema faz f(A) = {1} e f(B) = {1}", false, "isso não separa os conjuntos"},
		{"o lema produz um homeomorfismo", false, "ele produz uma função contínua, não uma bijeção"},
		{"o lema exige que X seja conexo", false, "a conexidade é irrelevante"},
		{"o lema exige que X seja segundo contável", false, "a normalidade é a hipótese"},
		{"o lema só se aplica a espaços finitos", false, "ele se aplica a todo espaço normal"},
		{"a função separadora pode ser ilimitada", false, "seus valores estão em [0, 1]"},
	}
	return countTopoVerdicts("Quantas dessas afirmações sobre o lema de Urysohn são verdadeiras?", pool)
}

func metrizationProblem() generator.Problem {
	pool := []topoVerdict{
		{"todo espaço de Hausdorff regular segundo contável é metrizável", true, "este é o teorema de metrização de Urysohn"},
		{"R^n é metrizável", true, "a métrica euclidiana induz sua topologia"},
		{"todo espaço métrico é normal", true, "espaços métricos são perfeitamente normais"},
		{"todo espaço metrizável é de Hausdorff", true, "sua métrica separa pontos"},
		{"um subespaço de um espaço metrizável é metrizável", true, "restringir a métrica"},
		{"um produto enumerável de espaços metrizáveis é metrizável", true, "usar uma soma limitada de métricas"},
		{"todo espaço discreto é metrizável", true, "a métrica discreta induz a topologia"},
		{"todo espaço de Hausdorff compacto com base enumerável é metrizável", true, "é regular e segundo enumerável"},
		{"todo espaço de Hausdorff é metrizável", false, "a topologia cofinita em um conjunto infinito é um contraexemplo"},
		{"todo espaço normal é metrizável", false, "a normalidade não fornece uma base enumerável"},
		{"ser segundo enumerável por si só implica metrizável", false, "a regularidade também é necessária"},
		{"todo espaço metrizável é compacto", false, "R é metrizável e não é compacto"},
		{"a topologia cofinita em R é metrizável", false, "não é de Hausdorff"},
		{"a reta de Sorgenfrey é metrizável", false, "é separável mas não é segundo enumerável"},
		{"todo espaço separável é metrizável", false, "a separabilidade por si só é fraca demais"},
		{"todo espaço conexo é metrizável", false, "a conexidade nada diz sobre uma métrica"},
	}
	return countTopoVerdicts("Quantas dessas afirmações sobre metrizabilidade são verdadeiras?", pool)
}

func quotientProblem() generator.Problem {
	pool := []topoVerdict{
		{"compactness", true, "a imagem contínua de um espaço compacto é compacta"},
		{"connectedness", true, "a imagem contínua de um espaço conexo é conexa"},
		{"conexidade por caminhos", true, "um caminho se levanta pela aplicação quociente"},
		{"separability", true, "a imagem de um conjunto denso enumerável permanece densa"},
		{"a propriedade de Lindelöf", true, "imagens contínuas de espaços de Lindelöf são de Lindelöf"},
		{"continuidade da aplicação quociente", true, "a topologia quociente é definida para torná-la contínua"},
		{"densidade da imagem de um subconjunto denso", true, "a continuidade preserva imagens densas"},
		{"a topologia quociente ser a mais fina que torna a aplicação contínua", true, "essa é sua propriedade definidora"},
		{"a propriedade de Hausdorff", false, "R com dois pontos identificados não tem vizinhanças disjuntas"},
		{"metrizability", false, "quocientes de espaços métricos não precisam ser metrizáveis"},
		{"primeira enumerabilidade", false, "o quociente de um espaço com primeira enumerabilidade não precisa ter primeira enumerabilidade"},
		{"compacidade local", false, "um quociente de um espaço localmente compacto não precisa ser localmente compacto"},
		{"a aplicação quociente ser aberta", false, "a aplicação quociente nem sempre é aberta"},
		{"a aplicação quociente ser fechada", false, "a aplicação quociente nem sempre é fechada"},
		{"a aplicação quociente ser injetora", false, "é sobrejetora por construção"},
		{"fechamento de subconjuntos", false, "um conjunto fechado pode ter imagem não fechada"},
	}
	return countTopoVerdicts("Quantas dessas propriedades são preservadas por toda aplicação quociente?", pool)
}

func productProblem() generator.Problem {
	pool := []topoVerdict{
		{"a propriedade de Hausdorff", true, "os pontos diferem em alguma coordenada"},
		{"compactness", true, "este é o teorema de Tychonoff"},
		{"connectedness", true, "produtos de espaços conexos são conexos"},
		{"conexidade por caminhos", true, "concatenar caminhos coordenada a coordenada"},
		{"a propriedade T1", true, "os pontos são fechados em cada fator"},
		{"regularity", true, "a regularidade é produtiva"},
		{"regularidade completa", true, "funções contínuas separam pontos de conjuntos fechados"},
		{"segunda enumerabilidade de um produto enumerável", true, "usar o produto enumerável de bases enumeráveis"},
		{"compacidade local de um produto arbitrário", false, "um produto infinito de espaços compactos não precisa ser localmente compacto"},
		{"primeira enumerabilidade de um produto não enumerável", false, "uma quantidade não enumerável de coordenadas dá uma quantidade não enumerável de vizinhanças"},
		{"metrizabilidade de um produto não enumerável", false, "tal produto não tem primeira enumerabilidade"},
		{"normalidade de um produto não enumerável", false, "produtos de espaços normais não precisam ser normais"},
		{"a propriedade de Lindelöf de um produto não enumerável", false, "produtos não enumeráveis de espaços compactos não precisam ser de Lindelöf"},
		{"discretude de um produto infinito de espaços não triviais", false, "conjuntos abertos básicos restringem apenas um número finito de coordenadas"},
		{"compacidade na topologia de caixa", false, "o teorema de Tychonoff usa a topologia produto"},
		{"separabilidade de todo produto de espaços separáveis", false, "um produto não enumerável de espaços separáveis pode não ser separável"},
	}
	return countTopoVerdicts("Quantas dessas propriedades são preservadas por produtos arbitrários?", pool)
}

func pathConnectedProblem() generator.Problem {
	pool := []topoVerdict{
		{"R com a topologia usual", true, "a reta é conexa por caminhos"},
		{"R^n para n >= 2", true, "segmentos unem quaisquer dois pontos"},
		{"o intervalo fechado [0, 1]", true, "é um intervalo"},
		{"a circunferência S^1", true, "um arco une quaisquer dois pontos"},
		{"a esfera S^2", true, "arcos de círculo máximo unem quaisquer dois pontos"},
		{"o toro T^2", true, "é um produto de circunferências"},
		{"uma bola aberta em R^n", true, "ela é convexa"},
		{"R^2 menos a origem", true, "dois pontos podem ser unidos contornando a punctura"},
		{"R menos a origem", false, "os dois raios são componentes por caminhos separadas"},
		{"os racionais Q", false, "um caminho de 0 a 1 teria que atravessar valores irracionais"},
		{"dois intervalos abertos disjuntos", false, "nenhum caminho atravessa a lacuna"},
		{"o conjunto {1/n : n >= 1}", false, "é totalmente desconexo"},
		{"Z com a topologia usual", false, "é discreto"},
		{"o conjunto de Cantor", false, "é totalmente desconexo"},
		{"a curva seno do topólogo", false, "é conexo mas não é conexo por caminhos"},
		{"a união de duas circunferências disjuntas", false, "as componentes estão separadas"},
	}
	return countTopoVerdicts("Quantos desses espaços são conexos por caminhos?", pool)
}

func localCompactProblem() generator.Problem {
	pool := []topoVerdict{
		{"R", true, "intervalos fechados e limitados são vizinhanças compactas"},
		{"R^n", true, "bolas fechadas são compactas pelo teorema de Heine-Borel"},
		{"[0, 1]", true, "é compacto de Hausdorff"},
		{"Z com a topologia discreta", true, "conjuntos unitários são vizinhanças compactas e abertas"},
		{"um espaço discreto finito", true, "todo conjunto unitário é compacto e aberto"},
		{"um intervalo aberto (0, 1)", true, "é um subespaço aberto de R"},
		{"a bola unitária fechada em R^n", true, "é compacto"},
		{"qualquer espaço compacto de Hausdorff", true, "o espaço todo é uma vizinhança compacta de cada ponto"},
		{"Q", false, "toda vizinhança tem fecho não compacto em Q"},
		{"os irracionais", false, "os fechos nos irracionais nunca são compactos"},
		{"Q intersecta [0, 1]", false, "limites irracionais ausentes impedem fechos compactos"},
		{"Q^2", false, "nenhum ponto tem vizinhança compacta"},
		{"(R menos Q) intersectado com [0, 1]", false, "seus fechos não são compactos"},
		{"um espaço de Hilbert de dimensão infinita", false, "a bola unitária fechada não é compacta"},
		{"a reta de Sorgenfrey", false, "seus subconjuntos compactos são enumeráveis"},
		{"os pontos racionais na circunferência unitária", false, "eles são densos, mas não têm vizinhanças compactas"},
	}
	return countTopoVerdicts("Quantos desses espaços são localmente compactos?", pool)
}

func tietzeProblem() generator.Problem {
	pool := []topoVerdict{
		{"uma função contínua a valores reais em um subconjunto fechado de um espaço normal se estende continuamente", true, "este é o teorema de extensão de Tietze"},
		{"R^n é normal", true, "espaços métricos são normais"},
		{"todo espaço métrico é normal", true, "espaços métricos são perfeitamente normais"},
		{"uma função contínua ilimitada em um subconjunto fechado de R^n se estende a R^n", true, "o teorema completo não tem hipótese de limitação"},
		{"o lema de Urysohn é o caso especial para dois conjuntos fechados disjuntos", true, "mapeie os conjuntos para 0 e 1"},
		{"espaços compactos de Hausdorff satisfazem as hipóteses", true, "eles são normais"},
		{"um subconjunto finito de R é fechado", true, "conjuntos finitos em um espaço métrico são fechados"},
		{"uma função contínua limitada em [a, b] sobre um subconjunto fechado de R se estende em [a, b]", true, "a forma com valores intervalares do teorema de Tietze"},
		{"o subconjunto A deve ser aberto", false, "Tietze exige que A seja fechado"},
		{"A deve ser compacto", false, "a hipótese é a de ser fechado"},
		{"o contradomínio deve ser compacto", false, "o contradomínio pode ser todo o R"},
		{"o teorema vale em todo espaço de Hausdorff", false, "a normalidade é necessária"},
		{"a extensão é única", false, "extensões raramente são únicas"},
		{"o espaço X deve ser compacto", false, "a normalidade é suficiente"},
		{"a função f deve ser limitada", false, "funções ilimitadas também se estendem"},
		{"a extensão é sempre linear", false, "Tietze garante continuidade, não linearidade"},
	}
	return countTopoVerdicts("Quantas dessas afirmações sobre o teorema de extensão de Tietze são verdadeiras?", pool)
}

func homotopyProblem() generator.Problem {
	pool := []topoVerdict{
		{"R^2", true, "é contrátil"},
		{"R^3", true, "é contrátil"},
		{"S^2", true, "é simplesmente conexo"},
		{"S^3", true, "é simplesmente conexo"},
		{"o disco unitário fechado D^2", true, "é contrátil"},
		{"o intervalo [0, 1]", true, "é contrátil"},
		{"um único ponto", true, "seu grupo fundamental é trivial"},
		{"qualquer espaço contrátil", true, "espaços contráteis têm grupo fundamental trivial"},
		{"S^1", false, "seu grupo fundamental é Z"},
		{"R^2 menos a origem", false, "ele se retrai por deformação sobre S^1"},
		{"T^2", false, "seu grupo fundamental é Z x Z"},
		{"RP^2", false, "seu grupo fundamental é Z_2"},
		{"R^2 menos dois pontos", false, "seu grupo fundamental é o grupo livre em dois geradores"},
		{"um buquê de duas circunferências", false, "seu grupo fundamental é o grupo livre em dois geradores"},
		{"R^3 menos um círculo", false, "ele se retrai por deformação sobre S^1"},
		{"a faixa de Möbius", false, "ele se retrai por deformação sobre S^1"},
	}
	return countTopoVerdicts("Quantos desses espaços são simplesmente conexos?", pool)
}

func manifoldProblem() generator.Problem {
	pool := []topoVerdict{
		{"R^n", true, "é localmente euclidiano de dimensão n"},
		{"S^n", true, "é localmente euclidiano de dimensão n"},
		{"T^2", true, "é uma superfície fechada"},
		{"RP^2", true, "é uma superfície fechada"},
		{"um subconjunto aberto de R^n", true, "herda cartas euclidianas"},
		{"um produto de uma m-variedade e uma n-variedade", true, "sua dimensão é m + n"},
		{"a fronteira de uma (n+1)-variedade compacta", true, "a fronteira é uma n-variedade"},
		{"GL_n(R)", true, "é um subconjunto aberto de R^(n^2)"},
		{"Q", false, "é totalmente desconexo e não é localmente euclidiano"},
		{"os irracionais", false, "são totalmente desconexos"},
		{"o conjunto de Cantor", false, "é totalmente desconexo"},
		{"a união de duas retas que se intersectam", false, "nenhuma vizinhança do ponto de cruzamento é um intervalo"},
		{"a curva em forma de oito", false, "o ponto de cruzamento não tem vizinhança euclidiana"},
		{"o intervalo fechado [0, 1]", false, "seus pontos extremos são pontos de fronteira"},
		{"o disco fechado D^2", false, "seus pontos de fronteira não são interiores"},
		{"a letra Y", false, "o ponto de ramificação não tem vizinhança que seja intervalo"},
	}
	return countTopoVerdicts("Quantos desses espaços são variedades topológicas sem fronteira?", pool)
}

func localPathProblem() generator.Problem {
	pool := []topoVerdict{
		{"R^n", true, "bolas abertas são vizinhanças conexas por caminhos"},
		{"uma bola aberta em R^n", true, "é homeomorfo a R^n"},
		{"uma união disjunta de bolas abertas", true, "cada bola é uma vizinhança conexa por caminhos"},
		{"S^1", true, "pequenos arcos são conexos por caminhos"},
		{"T^2", true, "tem uma base de cartas coordenadas conexas por caminhos"},
		{"um espaço discreto", true, "conjuntos unitários são conexos por caminhos e abertos"},
		{"um subconjunto aberto de R^n", true, "tem uma base de bolas abertas"},
		{"um complexo CW", true, "suas células fornecem bases de vizinhanças conexas por caminhos"},
		{"Q", false, "todo conjunto aberto não vazio é totalmente desconexo"},
		{"os irracionais", false, "todo conjunto aberto não vazio é totalmente desconexo"},
		{"o espaço pente", false, "pontos na espinha não têm vizinhanças pequenas conexas por caminhos"},
		{"a curva seno do topólogo", false, "não é localmente conexo por caminhos na origem"},
		{"o conjunto de Cantor", false, "é totalmente desconexo"},
		{"o conjunto {1/n}", false, "cada ponto é isolado, mas o conjunto não é aberto"},
		{"Q^2", false, "todo conjunto aberto não vazio é totalmente desconexo"},
		{"os pontos racionais na circunferência unitária", false, "arcos pequenos não contêm caminhos racionais"},
	}
	return countTopoVerdicts("Quantos desses espaços são localmente conexos por caminhos?", pool)
}

func onePointProblem() generator.Problem {
	pool := []topoVerdict{
		{"a compactificação de um ponto de R^n é S^n", true, "a projeção estereográfica inversa adiciona o polo norte"},
		{"a compactificação de um ponto de um intervalo aberto é S^1", true, "todo intervalo aberto é homeomorfo a R"},
		{"a compactificação de um ponto de uma bola aberta é S^n", true, "uma bola aberta é homeomorfa a R^n"},
		{"X* é compacto para todo espaço X", true, "a compactificação de um ponto é sempre compacta"},
		{"X* é de Hausdorff exatamente quando X é localmente compacto de Hausdorff", true, "este é o teorema de Alexandroff"},
		{"vizinhanças do infinito são complementos de conjuntos compactos fechados", true, "esta é a topologia que define o infinito"},
		{"se X já é compacto, então o infinito é isolado", true, "o complemento de X é vazio, logo compacto"},
		{"X é denso em X*", true, "o infinito é o único ponto adicionado"},
		{"X* é sempre de Hausdorff", false, "um X não localmente compacto dá um X* não de Hausdorff"},
		{"X* é sempre metrizável", false, "a metrizabilidade exige hipóteses mais fortes"},
		{"X* é sempre conexo", false, "um espaço discreto de dois pontos dá três pontos isolados"},
		{"a compactificação de um ponto de Q é de Hausdorff", false, "Q não é localmente compacto"},
		{"X* adiciona um ponto aberto a todo espaço", false, "o infinito é isolado apenas quando X é compacto"},
		{"a compactificação adiciona dois pontos", false, "a construção acrescenta exatamente um ponto"},
		{"X* é compacto exatamente quando X é compacto", false, "X* é sempre compacto"},
		{"X* é sempre uma variedade", false, "o ponto no infinito não precisa ter uma vizinhança euclidiana"},
	}
	return countTopoVerdicts("Quantas dessas afirmações sobre a compactificação por um ponto são verdadeiras?", pool)
}

func completelyRegularProblem() generator.Problem {
	pool := []topoVerdict{
		{"todo espaço métrico é completamente regular", true, "espaços métricos são normais e a normalidade implica regularidade completa"},
		{"todo espaço normal é completamente regular", true, "o lema de Urysohn fornece a função separadora"},
		{"todo espaço T1 completamente regular é regular", true, "separar um ponto de um conjunto fechado os separa por conjuntos abertos"},
		{"um produto de espaços completamente regulares é completamente regular", true, "a regularidade completa é produtiva"},
		{"um subespaço de um espaço completamente regular é completamente regular", true, "a regularidade completa é hereditária"},
		{"R^n é completamente regular", true, "é um espaço métrico"},
		{"todo espaço de Hausdorff compacto é completamente regular", true, "espaços de Hausdorff compactos são normais"},
		{"um espaço T1 é completamente regular exatamente quando pontos se separam de conjuntos fechados por aplicações em [0, 1]", true, "esta é a forma definidora por funções"},
		{"todo espaço completamente regular é normal", false, "a regularidade completa é mais fraca que a normalidade"},
		{"todo espaço de Hausdorff é completamente regular", false, "existem espaços de Hausdorff que não são T3.5"},
		{"a regularidade completa é preservada por aplicações quociente", false, "quocientes podem colapsar as funções separadoras"},
		{"todo espaço regular é completamente regular", false, "a regularidade sozinha não fornece as funções"},
		{"todo espaço compacto é completamente regular", false, "a compacidade sozinha não dá a separação"},
		{"a regularidade completa implica compacidade", false, "R é completamente regular e não compacto"},
		{"apenas espaços métricos são completamente regulares", false, "espaços de Hausdorff compactos são outra família"},
		{"subconjuntos fechados de um espaço completamente regular falham em ser completamente regulares", false, "a regularidade completa é hereditária"},
	}
	return countTopoVerdicts("Quantas dessas afirmações sobre regularidade completa são verdadeiras?", pool)
}

func orientabilityProblem() generator.Problem {
	pool := []topoVerdict{
		{"R^2", true, "o espaço euclidiano tem uma orientação global"},
		{"S^2", true, "o campo normal exterior orienta a esfera"},
		{"T^2", true, "o toro é uma superfície fechada orientável"},
		{"o cilindro S^1 x [0, 1]", true, "é um produto de espaços orientáveis"},
		{"R^3", true, "o espaço euclidiano tem uma orientação global"},
		{"uma superfície fechada orientável de gênero 2", true, "toda superfície orientável tem uma orientação consistente"},
		{"CP^2", true, "o espaço projetivo complexo é orientável"},
		{"S^1", true, "todo círculo tem uma direção consistente"},
		{"a faixa de Möbius", false, "um laço em torno da faixa inverte a orientação"},
		{"a garrafa de Klein", false, "contém uma faixa de Möbius"},
		{"RP^2", false, "o quociente antipodal inverte a orientação"},
		{"a superfície não orientável N_3", false, "somas conexas de planos projetivos são não orientáveis"},
		{"a faixa de Möbius aberta", false, "remover a fronteira não restaura a orientabilidade"},
		{"RP^2 menos um disco", false, "é uma faixa de Möbius"},
		{"a soma conexa RP^2 # T^2", false, "uma parcela não orientável torna a soma não orientável"},
		{"a superfície não orientável N_4", false, "toda N_k com k pelo menos 1 é não orientável"},
	}
	return countTopoVerdicts("Quantos desses espaços são orientáveis?", pool)
}

func embeddingProblem() generator.Problem {
	pool := []topoVerdict{
		{"todo mergulho é injetivo", true, "um mergulho é um homeomorfismo sobre sua imagem"},
		{"um mergulho é um homeomorfismo sobre sua imagem", true, "esta é a definição"},
		{"Whitney mergulha uma n-variedade fechada em R^{2n}", true, "o teorema do mergulho de Whitney fornece essa cota"},
		{"Nash mergulha uma variedade riemanniana isometricamente em algum R^N", true, "o teorema do mergulho de Nash"},
		{"a inclusão de um subespaço é um mergulho", true, "a topologia induzida torna a inclusão um homeomorfismo sobre sua imagem"},
		{"um nó é um mergulho de S^1 em R^3", true, "um nó é um círculo mergulhado de forma mansa"},
		{"a esfera com chifres de Alexander é um mergulho selvagem de S^2", true, "seu complemento não é simplesmente conexo"},
		{"todo mergulho é contínuo", true, "um mergulho é, por definição, uma aplicação contínua"},
		{"toda aplicação contínua injetiva é um mergulho", false, "a inversa não precisa ser contínua"},
		{"toda imersão é um mergulho", false, "uma imersão pode se auto-intersectar"},
		{"a cota de Whitney é R^n", false, "a cota é R^{2n}"},
		{"a esfera com chifres de Alexander é mansa", false, "é o mergulho selvagem padrão"},
		{"o teorema de Nash trata de mergulhos topológicos", false, "ele trata de mergulhos isométricos de variedades riemannianas"},
		{"um mergulho não precisa ser injetivo", false, "a injetividade faz parte da definição"},
		{"todo mergulho é uma aplicação aberta", false, "a imagem não precisa ser aberta no espaço ambiente"},
		{"a imagem de um mergulho é sempre fechada", false, "um intervalo aberto se mergulha em R com imagem aberta"},
	}
	return countTopoVerdicts("Quantas dessas afirmações sobre mergulhos são verdadeiras?", pool)
}

func knotProblem() generator.Problem {
	pool := []topoVerdict{
		{"o trevo tem número de cruzamentos 3", true, "três cruzamentos é o mínimo"},
		{"o nó trivial é trivial", true, "ele delimita um disco mergulhado"},
		{"o nó em oito tem número de cruzamentos 4", true, "ele é 4_1"},
		{"o polinômio de Jones é um invariante de nós", true, "os movimentos de Reidemeister o preservam"},
		{"o complemento de um nó determina o nó", true, "este é o teorema de Gordon-Luecke"},
		{"o trevo é quiral", true, "ele não é equivalente à sua imagem espelhada"},
		{"um nó toroidal T(p, q) com p, q coprimos > 1 é não trivial", true, "ele não limita um disco no toro sólido"},
		{"movimentos de Reidemeister preservam o tipo de nó", true, "eles são os movimentos locais dos diagramas de nós"},
		{"o trevo é o nó trivial", false, "o trevo é o nó não trivial mais simples"},
		{"o nó em oito é o trevo", false, "eles são 4_1 e 3_1"},
		{"o número de cruzamentos é um invariante completo", false, "nós distintos podem compartilhar um número de cruzamentos"},
		{"todo nó é alternante", false, "existem nós não alternantes"},
		{"o nó trivial tem número de cruzamentos 1", false, "o nó trivial tem número de cruzamentos 0"},
		{"o polinômio de Jones distingue todos os nós", false, "alguns nós distintos o compartilham"},
		{"todo nó tem gênero 1", false, "o nó trivial tem gênero 0 e existem nós de gênero maior"},
		{"todo nó é um nó toroidal", false, "o nó em oito não é um nó toroidal"},
	}
	return countTopoVerdicts("Quantas dessas afirmações sobre nós são verdadeiras?", pool)
}

func cohomologyProblem() generator.Problem {
	pool := []topoVerdict{
		{"H^0 conta as componentes conexas", true, "cada componente contribui com uma cópia de Z"},
		{"a cohomologia é dual à homologia com coeficientes em um corpo", true, "o teorema dos coeficientes universais fornece a dualidade"},
		{"a cohomologia de de Rham usa formas diferenciais", true, "formas fechadas módulo formas exatas"},
		{"o produto cup dá à cohomologia uma estrutura de anel", true, "o produto é graduado comutativo"},
		{"a cohomologia singular é invariante por homotopia", true, "aplicações homotópicas induzem a mesma aplicação"},
		{"a dualidade de Poincaré vale para variedades fechadas orientáveis", true, "H^k é dual a H^{n-k}"},
		{"H^k de um ponto é Z para k = 0 e 0 caso contrário", true, "um ponto tem uma componente e nenhuma célula de dimensão superior"},
		{"a cohomologia integral pode ter torção", true, "RP^2 tem H^2 igual a Z/2"},
		{"H^0 sempre se anula", false, "é Z para cada componente conexa"},
		{"a cohomologia é sempre isomorfa à homologia", false, "a torção pode diferir sem coeficientes de corpo"},
		{"a cohomologia de de Rham se aplica a todo espaço topológico", false, "ela precisa de uma variedade suave"},
		{"o produto cup é comutativo exatamente", false, "ele é graduadamente comutativo"},
		{"a dualidade de Poincaré vale para variedades não orientáveis", false, "a orientabilidade é necessária, ou se usa uma versão torcida"},
		{"H^k de R^n é Z para todo k", false, "R^n é contrátil, então apenas H^0 é Z"},
		{"a cohomologia não consegue detectar torção", false, "a cohomologia integral a detecta"},
		{"a cohomologia singular depende da triangulação escolhida", false, "é um invariante topológico"},
	}
	return countTopoVerdicts("Quantas dessas afirmações sobre cohomologia são verdadeiras?", pool)
}

func stoneCechProblem() generator.Problem {
	pool := []topoVerdict{
		{"beta X é compacto Hausdorff quando X é Tychonoff", true, "a compactificação de Stone-Cech existe para espaços de Tychonoff"},
		{"X é denso em beta X", true, "o mergulho tem imagem densa"},
		{"beta X é a maior compactificação de X", true, "toda outra compactificação fatora por ela"},
		{"beta N tem cardinalidade 2^(2^aleph0)", true, "é o espaço de ultrafiltros sobre N"},
		{"beta R não é metrizável", true, "seu resto é grande demais"},
		{"beta X é único a menos de homeomorfismo", true, "a propriedade universal o determina"},
		{"beta X é igual a X quando X é compacto Hausdorff", true, "um espaço compacto Hausdorff já é sua própria compactificação"},
		{"funções contínuas limitadas em X se estendem a beta X", true, "esta é a propriedade universal que o define"},
		{"beta X é sempre metrizável", false, "beta R não é metrizável"},
		{"beta X é a menor compactificação", false, "é a maior"},
		{"beta Q é metrizável", false, "seu resto não é metrizável"},
		{"beta N é enumerável", false, "tem a cardinalidade do conjunto das partes do conjunto das partes de N"},
		{"beta X é sempre conexo", false, "beta de um espaço discreto de dois pontos é desconexo"},
		{"beta X é sempre conexo por caminhos", false, "beta de um espaço discreto é totalmente desconexo"},
		{"beta X é sempre segundo enumerável", false, "beta N não é segundo enumerável"},
		{"beta X é a compactificação de um ponto para todo X", false, "eles coincidem apenas em casos especiais"},
	}
	return countTopoVerdicts("Quantas destas afirmações sobre a compactificação de Stone-Cech são verdadeiras?", pool)
}

func coveringProblem() generator.Problem {
	pool := []topoVerdict{
		{"uma aplicação de recobrimento é um homeomorfismo local", true, "cada ponto tem uma vizinhança uniformemente coberta"},
		{"as fibras de uma aplicação de recobrimento são discretas", true, "a fibra sobre um ponto tem a topologia discreta"},
		{"o recobrimento universal é simplesmente conexo", true, "esta é sua propriedade definidora"},
		{"o número de folhas é igual ao índice do subgrupo imagem", true, "as classes laterais da imagem dão as folhas"},
		{"os recobrimentos de S^1 são classificados pelo grau", true, "cada um é z mapeado em z^d a menos de isomorfismo"},
		{"o recobrimento universal de T^2 é R^2", true, "o recobrimento universal de um toro é o plano"},
		{"um recobrimento de um espaço conexo não precisa ser conexo", true, "um recobrimento de duas folhas pode ser desconexo"},
		{"as transformações de recobrimento formam um grupo", true, "elas se compõem e se invertem"},
		{"toda aplicação localmente homeomorfa é uma aplicação de recobrimento", false, "não precisa ser uniformemente coberto"},
		{"todas as fibras de um recobrimento são finitas", false, "o recobrimento universal de S^1 tem fibras infinitas"},
		{"o recobrimento universal de todo espaço existe", false, "precisa de hipóteses de semilocalmente simplesmente conexo"},
		{"aplicações de recobrimento são sempre injetivas", false, "um recobrimento não trivial identifica pontos distintos"},
		{"o recobrimento universal de S^1 é S^1", false, "é R"},
		{"recobrimentos preservam grupos fundamentais", false, "a aplicação induzida é injetiva, mas geralmente não sobrejetiva"},
		{"todo recobrimento é regular", false, "recobrimentos regulares são uma subclasse própria"},
		{"o recobrimento universal de RP^2 é S^1", false, "é S^2"},
	}
	return countTopoVerdicts("Quantas dessas afirmações sobre espaços de recobrimento são verdadeiras?", pool)
}

func vanKampenProblem() generator.Problem {
	pool := []topoVerdict{
		{"pi_1(S^1) é Z", true, "o círculo tem um gerador de laço"},
		{"pi_1(T^2) é Z x Z", true, "o toro tem dois laços independentes"},
		{"pi_1(S^2) é trivial", true, "todo laço na esfera se contrai"},
		{"van Kampen calcula pi_1 a partir de conjuntos abertos com interseção conexa por caminhos", true, "esta é a hipótese do teorema"},
		{"pi_1 de um buquê de dois círculos é livre em dois geradores", true, "o teorema de Seifert-van Kampen fornece o produto livre"},
		{"a abelianização de pi_1 é H_1", true, "o teorema de Hurewicz em grau um"},
		{"pi_1(RP^2) é Z/2", true, "o laço antipodal tem ordem dois"},
		{"pi_1 de um grafo conexo é livre de posto E - V + 1", true, "o posto do ciclo fornece o posto livre"},
		{"pi_1(T^2) é Z", false, "o toro tem dois geradores"},
		{"pi_1(S^2) é Z", false, "a esfera é simplesmente conexa"},
		{"van Kampen se aplica apenas a conjuntos fechados", false, "aplica-se a coberturas abertas"},
		{"pi_1 da garrafa de Klein é Z x Z", false, "é não abeliano"},
		{"pi_1 de um buquê é o produto direto", false, "é o produto livre em geral"},
		{"H_1 determina pi_1", false, "a abelianização perde informação"},
		{"pi_1(RP^2) é Z", false, "é Z/2"},
		{"pi_1 de todo espaço é abeliano", false, "o wedge de dois círculos é não abeliano"},
	}
	return countTopoVerdicts("Quantas dessas afirmações sobre o grupo fundamental são verdadeiras?", pool)
}

func fiberBundleProblem() generator.Problem {
	pool := []topoVerdict{
		{"um fibrado é localmente um produto", true, "esta é a condição de trivialidade local"},
		{"a fibração de Hopf S^3 para S^2 tem fibra S^1", true, "a fibra é um círculo"},
		{"o fibrado tangente de uma n-variedade tem fibra R^n", true, "cada espaço tangente é n-dimensional"},
		{"um fibrado vetorial tem um espaço vetorial como fibra", true, "as fibras são espaços vetoriais"},
		{"um espaço de recobrimento é um fibrado com fibra discreta", true, "a fibra é o conjunto discreto de folhas"},
		{"a faixa de Möbius é um fibrado de retas sobre S^1", true, "é o fibrado de retas real não trivial"},
		{"a característica de Euler multiplica-se para fibrados de superfícies", true, "chi(E) é igual a chi(B) vezes chi(F)"},
		{"a projeção de um fibrado suave é uma submersão", true, "tem posto máximo"},
		{"todo fibrado é trivial", false, "a faixa de Möbius é não trivial"},
		{"todas as fibras de um fibrado são conexas", false, "um recobrimento pode ter fibras discretas"},
		{"a fibração de Hopf tem fibra S^2", false, "sua fibra é S^1"},
		{"o fibrado tangente tem fibra S^n", false, "sua fibra é R^n"},
		{"fibrados são sempre recobrimentos", false, "a fibra não precisa ser discreta"},
		{"a base de um fibrado deve ser uma variedade", false, "qualquer espaço topológico pode ser uma base"},
		{"todo fibrado sobre uma base contrátil é não trivial", false, "todo fibrado desse tipo é trivial"},
		{"a característica de Euler é aditiva para fibrados", false, "ela é multiplicativa para fibrados de superfície"},
	}
	return countTopoVerdicts("Quantas dessas afirmações sobre fibrados são verdadeiras?", pool)
}
