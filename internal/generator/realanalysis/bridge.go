package realanalysis

import (
	"fmt"
	"math/rand"
	"strconv"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
)

// The 2026 content expansion adds ten topics that the course never reached:
// order-theoretic tools, measure-zero sets, total boundedness, the classical
// convergence tests for function series and the approximation theorems. Each
// branch asks for a number that can be checked without a proof, and each of the
// three knowledge points has its own question shape.
var raBridgeKinds = map[string]string{
	"ra.order.zorn":               "zorn",
	"ra.order.schroder_bernstein": "schroder_bernstein",
	"ra.measure.null":             "measure_null",
	"ra.measure.cantor_set":       "cantor_set",
	"ra.metric.total_bounded":     "total_bounded",
	"ra.seq.weierstrass_m":        "weierstrass_m",
	"ra.deriv.bounded_variation":  "bounded_variation",
	"ra.deriv.riemann_stieltjes":  "riemann_stieltjes",
	"ra.deriv.arzela_ascoli":      "arzela_ascoli",
	"ra.deriv.weierstrass_approx": "weierstrass_approx",
}

type raBridgeGen struct {
	kind string
}

func raBridgeOrdinal(ctx generator.GeneratorContext) int {
	if ctx.KPOrdinal >= 1 && ctx.KPOrdinal <= 3 {
		return ctx.KPOrdinal
	}
	return 1 + rand.Intn(3)
}

func raBridgeProblem(o int, question, answer, explanation string) generator.Problem {
	return generator.Problem{
		Question:    question,
		Answer:      answer,
		Explanation: explanation,
		Facts:       map[string]string{"answer": answer},
		KPOrdinal:   o,
	}
}

func raBridgeDecimal(v float64, places int) string {
	s := strconv.FormatFloat(v, 'f', places, 64)
	s = strings.TrimRight(s, "0")
	s = strings.TrimRight(s, ".")
	if s == "-0" {
		return "0"
	}
	return s
}

func raBridgeFactorial(n int) int {
	r := 1
	for i := 2; i <= n; i++ {
		r *= i
	}
	return r
}

func raBridgeDistinctPrimes(n int) int {
	count := 0
	for p := 2; p*p <= n; p++ {
		if n%p == 0 {
			count++
			for n%p == 0 {
				n /= p
			}
		}
	}
	if n > 1 {
		count++
	}
	return count
}

// raBridgeItem is one statement in a count question. Exactly half of every
// pool is true, and raBridgeCount draws the answer before it chooses items, so
// every count in 0..draw is reachable with equal probability.
type raBridgeItem struct {
	label string
	yes   bool
	note  string
}

func raBridgeCount(o int, lead string, pool []raBridgeItem, draw int) generator.Problem {
	var yes, no []raBridgeItem
	for _, it := range pool {
		if it.yes {
			yes = append(yes, it)
		} else {
			no = append(no, it)
		}
	}
	count := rand.Intn(draw + 1)
	if count > len(yes) {
		count = len(yes)
	}
	if draw-count > len(no) {
		count = draw - len(no)
	}
	rand.Shuffle(len(yes), func(i, j int) { yes[i], yes[j] = yes[j], yes[i] })
	rand.Shuffle(len(no), func(i, j int) { no[i], no[j] = no[j], no[i] })
	chosen := make([]raBridgeItem, 0, draw)
	chosen = append(chosen, yes[:count]...)
	chosen = append(chosen, no[:draw-count]...)
	rand.Shuffle(len(chosen), func(i, j int) { chosen[i], chosen[j] = chosen[j], chosen[i] })

	parts := make([]string, len(chosen))
	notes := make([]string, len(chosen))
	for i, it := range chosen {
		parts[i] = fmt.Sprintf("(%c) %s", 'a'+i, it.label)
		verdict := "não"
		if it.yes {
			verdict = "sim"
		}
		notes[i] = fmt.Sprintf("%s: %s, %s", it.label, verdict, it.note)
	}
	q := fmt.Sprintf("%s\n%s\n(insira um número)", lead, strings.Join(parts, "\n"))
	e := fmt.Sprintf("Exatamente %d das %d afirmações são verdadeiras. %s", count, draw, strings.Join(notes, " "))
	return raBridgeProblem(o, q, strconv.Itoa(count), e)
}

func (g *raBridgeGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := raBridgeOrdinal(ctx)
	switch g.kind {
	case "zorn":
		return zornProblem(o)
	case "schroder_bernstein":
		return schroderBernsteinProblem(o)
	case "measure_null":
		return measureNullProblem(o)
	case "cantor_set":
		return cantorSetProblem(o)
	case "total_bounded":
		return totalBoundedProblem(o)
	case "weierstrass_m":
		return weierstrassMProblem(o)
	case "bounded_variation":
		return boundedVariationProblem(o)
	case "riemann_stieltjes":
		return riemannStieltjesProblem(o)
	case "arzela_ascoli":
		return arzelaAscoliProblem(o)
	case "weierstrass_approx":
		return weierstrassApproxProblem(o)
	default:
		return raBridgeProblem(o, "Quanto é 2 + 2? (insira um número)", "4", "A soma é 4.")
	}
}

func zornProblem(o int) generator.Problem {
	switch o {
	case 1:
		n := 12 + rand.Intn(109)
		k := raBridgeDistinctPrimes(n)
		return raBridgeProblem(o, fmt.Sprintf("Considere os divisores próprios de %d ordenados por divisibilidade. Quantos elementos maximais tem este poset? (insira um número)", n), strconv.Itoa(k), fmt.Sprintf("Um divisor próprio é maximal quando é %d dividido por um de seus fatores primos distintos, então há %d elementos maximais.", n, k))
	case 2:
		n := 3 + rand.Intn(5)
		ans := raBridgeFactorial(n)
		return raBridgeProblem(o, fmt.Sprintf("Quantas cadeias maximais vão do conjunto vazio a um conjunto completo de %d elementos em seu conjunto das partes, adicionando um elemento a cada passo? (insira um número)", n), strconv.Itoa(ans), fmt.Sprintf("Uma cadeia maximal é uma ordenação dos %d elementos, então há %d! = %d cadeias.", n, n, ans))
	default:
		n := 3 + rand.Intn(10)
		ans := n + 1
		return raBridgeProblem(o, fmt.Sprintf("Uma cadeia maximal no conjunto das partes de um conjunto de %d elementos vai do conjunto vazio ao conjunto completo, adicionando um elemento a cada passo. Quantos conjuntos a cadeia contém? (insira um número)", n), strconv.Itoa(ans), fmt.Sprintf("A cadeia contém o conjunto vazio, o conjunto completo e um conjunto em cada um dos %d tamanhos intermediários, então %d conjuntos no total.", n-1, ans))
	}
}

func schroderBernsteinProblem(o int) generator.Problem {
	switch o {
	case 1:
		n := 2 + rand.Intn(9)
		ans := 1 << n
		return raBridgeProblem(o, fmt.Sprintf("Quantos subconjuntos tem um conjunto com %d elementos? (insira um número)", n), strconv.Itoa(ans), fmt.Sprintf("Cada um dos %d elementos está dentro ou fora, então há 2^%d = %d subconjuntos.", n, n, ans))
	case 2:
		n := 4 + rand.Intn(6)
		k := 1 + rand.Intn(n)
		ans := 1
		for i := 0; i < k; i++ {
			ans *= n - i
		}
		return raBridgeProblem(o, fmt.Sprintf("Quantas injeções existem de um conjunto de %d elementos em um conjunto de %d elementos? (insira um número)", k, n), strconv.Itoa(ans), fmt.Sprintf("Escolha imagens distintas em ordem: %d escolhas, depois %d, e assim por diante por %d passos, dando %d injeções.", n, n-1, k, ans))
	default:
		n := 2 + rand.Intn(7)
		ans := raBridgeFactorial(n)
		return raBridgeProblem(o, fmt.Sprintf("Quantas bijeções existem entre dois conjuntos que têm cada um %d elementos? (insira um número)", n), strconv.Itoa(ans), fmt.Sprintf("Uma bijeção é uma permutação dos %d elementos, então há %d! = %d bijeções.", n, n, ans))
	}
}

func measureNullProblem(o int) generator.Problem {
	switch o {
	case 1:
		a := rand.Intn(6)
		b := a + 1 + rand.Intn(10)
		ans := b - a
		return raBridgeProblem(o, fmt.Sprintf("Qual é a medida de Lebesgue do intervalo [%d, %d]? (insira um número)", a, b), strconv.Itoa(ans), fmt.Sprintf("A medida de um intervalo fechado é o seu comprimento, e %d - %d = %d.", b, a, ans))
	case 2:
		pool := []raBridgeItem{
			{"um conjunto finito", true, "conjuntos finitos são enumeráveis e têm medida zero"},
			{"um conjunto enumerável", true, "conjuntos enumeráveis são nulos"},
			{"o conjunto de Cantor", true, "seu comprimento total é zero"},
			{"{1/n : n >= 1} junto com 0", true, "um conjunto enumerável"},
			{"os racionais", true, "Q é enumerável"},
			{"os números algébricos", true, "um conjunto enumerável"},
			{"os inteiros", true, "Z é enumerável"},
			{"um conjunto de dois pontos", true, "um conjunto finito"},
			{"a reta real", false, "tem medida infinita"},
			{"o intervalo [0, 1]", false, "tem medida 1"},
			{"o intervalo (0, 1)", false, "tem medida 1"},
			{"os irracionais em [0, 1]", false, "eles têm medida 1"},
			{"o complementar do conjunto de Cantor em [0, 1]", false, "tem medida 1"},
			{"[0, 1] união [2, 3]", false, "tem medida 2"},
			{"um conjunto de Cantor gordo", false, "sua medida é positiva"},
			{"o intervalo [0, 2]", false, "tem medida 2"},
		}
		return raBridgeCount(o, "Quantos desses conjuntos têm medida de Lebesgue zero?", pool, 8)
	default:
		k := 1 + rand.Intn(5)
		n := 2 + rand.Intn(8)
		return raBridgeProblem(o, fmt.Sprintf("Um conjunto é formado removendo %d pontos distintos do intervalo [0, %d]. Qual é a medida de Lebesgue do conjunto restante? (digite um número)", k, n), strconv.Itoa(n), fmt.Sprintf("Remover uma quantidade finita de pontos não altera a medida, então o conjunto restante ainda tem medida %d.", n))
	}
}

func cantorSetProblem(o int) generator.Problem {
	return raW2HCantorSet(o)
}

func totalBoundedProblem(o int) generator.Problem {
	switch o {
	case 1:
		n := 3 + rand.Intn(18)
		return raBridgeProblem(o, fmt.Sprintf("Quantas bolas de raio 1/3 são necessárias, no mínimo, para cobrir %d pontos que estão dois a dois a mais de 1 de distância? (digite um número)", n), strconv.Itoa(n), fmt.Sprintf("Nenhuma bola de raio 1/3 pode conter dois dos pontos, então é necessária uma bola para cada um dos %d pontos.", n))
	case 2:
		n := 2 + rand.Intn(11)
		return raBridgeProblem(o, fmt.Sprintf("Quantos intervalos de comprimento 1/%d são necessários, no mínimo, para cobrir [0, 1]? (digite um número)", n), strconv.Itoa(n), fmt.Sprintf("O comprimento total é 1 e cada intervalo tem comprimento 1/%d, então são necessários pelo menos %d intervalos e %d são suficientes.", n, n, n))
	default:
		pool := []raBridgeItem{
			{"um conjunto finito de pontos", true, "conjuntos finitos são totalmente limitados"},
			{"o intervalo [0, 1]", true, "subconjuntos compactos de R são totalmente limitados"},
			{"o intervalo (0, 1)", true, "é limitado em R"},
			{"{1/n : n >= 1} junto com 0", true, "um conjunto enumerável compacto"},
			{"o conjunto de Cantor", true, "compacto e, portanto, totalmente limitado"},
			{"os racionais em [0, 1]", true, "um subconjunto limitado de R"},
			{"os números algébricos em [0, 1]", true, "um subconjunto limitado de R"},
			{"uma união finita de intervalos limitados", true, "limitado em R"},
			{"os inteiros", false, "ilimitado em R"},
			{"a reta real", false, "unbounded"},
			{"os números naturais", false, "unbounded"},
			{"o conjunto {n : n >= 1}", false, "unbounded"},
			{"o intervalo [0, infinito)", false, "unbounded"},
			{"a bola unitária de um espaço de Hilbert de dimensão infinita", false, "não totalmente limitado"},
			{"um conjunto infinito com todas as distâncias entre pares iguais a 1", false, "precisa de infinitas bolas de raio 1/3"},
			{"o conjunto de todos os inteiros", false, "unbounded"},
		}
		return raBridgeCount(o, "Quantos desses espaços métricos são totalmente limitados?", pool, 8)
	}
}

func weierstrassMProblem(o int) generator.Problem {
	switch o {
	case 1:
		k := 2 + rand.Intn(8)
		c := rand.Intn(6)
		a := rand.Intn(4)
		b := a + 1 + rand.Intn(5)
		ans := k*b + c
		return raBridgeProblem(o, fmt.Sprintf("Para f(x) = %d x + %d em [%d, %d], qual é o máximo de |f(x)|? (insira um número)", k, c, a, b), strconv.Itoa(ans), fmt.Sprintf("A função é crescente, então o máximo está em x = %d: %d(%d) + %d = %d.", b, k, b, c, ans))
	case 2:
		m := 1 + rand.Intn(9)
		r := []float64{0.5, 0.25, 0.2, 0.1}[rand.Intn(4)]
		sum := float64(m) / (1 - r)
		return raBridgeProblem(o, fmt.Sprintf("Qual é a soma da série geométrica com primeiro termo %d e razão %s? (insira um decimal com 4 casas)", m, raBridgeDecimal(r, 2)), raBridgeDecimal(sum, 4), fmt.Sprintf("A soma é a/(1-r) = %d/(1-%s) = %s.", m, raBridgeDecimal(r, 2), raBridgeDecimal(sum, 4)))
	default:
		pool := []raBridgeItem{
			{"p = 2", true, "a p-série converge para p > 1"},
			{"p = 3", true, "a p-série converge para p > 1"},
			{"p = 4", true, "a p-série converge para p > 1"},
			{"p = 5", true, "a p-série converge para p > 1"},
			{"p = 6", true, "a p-série converge para p > 1"},
			{"p = 7", true, "a p-série converge para p > 1"},
			{"p = 8", true, "a p-série converge para p > 1"},
			{"p = 9", true, "a p-série converge para p > 1"},
			{"p = 1", false, "a série harmônica diverge"},
			{"p = 0", false, "os termos não tendem a zero"},
			{"p = -1", false, "os termos crescem"},
			{"p = -2", false, "os termos crescem"},
			{"p = -3", false, "os termos crescem"},
			{"p = -4", false, "os termos crescem"},
			{"p = -5", false, "os termos crescem"},
			{"p = -6", false, "os termos crescem"},
		}
		return raBridgeCount(o, "Para quantos desses expoentes p a p-série com termos 1/n^p converge?", pool, 8)
	}
}

func boundedVariationProblem(o int) generator.Problem {
	switch o {
	case 1:
		k := 2 + rand.Intn(8)
		a := rand.Intn(5)
		b := a + 1 + rand.Intn(6)
		ans := k * (b - a)
		return raBridgeProblem(o, fmt.Sprintf("Qual é a variação total de f(x) = %d x em [%d, %d]? (insira um número)", k, a, b), strconv.Itoa(ans), fmt.Sprintf("Uma função linear cresce de forma constante, então sua variação é f(%d) - f(%d) = %d.", b, a, ans))
	case 2:
		n := 3 + rand.Intn(4)
		jumps := make([]string, n)
		total := 0
		for i := 0; i < n; i++ {
			d := 1 + rand.Intn(9)
			total += d
			jumps[i] = strconv.Itoa(d)
		}
		return raBridgeProblem(o, fmt.Sprintf("Uma função escada salta para cima em %s em pontos sucessivos de um intervalo e é constante entre os saltos. Qual é sua variação total no intervalo? (insira um número)", strings.Join(jumps, ", ")), strconv.Itoa(total), fmt.Sprintf("A variação total de uma função escada é a soma dos tamanhos dos saltos: %s = %d.", strings.Join(jumps, " + "), total))
	default:
		pool := []raBridgeItem{
			{"x em [0, 1]", true, "funções monótonas têm variação limitada"},
			{"x^2 em [0, 1]", true, "monótona crescente"},
			{"e^x em [0, 1]", true, "monótona crescente"},
			{"arctan x em [0, 1]", true, "monótona crescente"},
			{"uma função escada com finitos saltos em [0, 1]", true, "a variação é a soma dos saltos"},
			{"|x| em [-1, 1]", true, "monótona em cada lado do zero"},
			{"sqrt(x) em [0, 1]", true, "monótona crescente"},
			{"sen x em [0, 1]", true, "monótona neste intervalo"},
			{"sen(1/x) em (0, 1]", false, "oscila infinitas vezes perto de zero"},
			{"cos(1/x) em (0, 1]", false, "oscila infinitas vezes perto de zero"},
			{"x sen(1/x) em (0, 1]", false, "sua variação é ilimitada perto de zero"},
			{"x^2 sen(1/x^2) em (0, 1]", false, "sua variação é ilimitada perto de zero"},
			{"1/x em (0, 1]", false, "é ilimitada"},
			{"tg x em (0, 1]", false, "é ilimitada perto de pi/2"},
			{"e^(1/x) em (0, 1]", false, "é ilimitada perto de zero"},
			{"1/(1-x) em (0, 1)", false, "é ilimitada perto de 1"},
		}
		return raBridgeCount(o, "Quantas dessas funções têm variação limitada no intervalo indicado?", pool, 8)
	}
}

func riemannStieltjesProblem(o int) generator.Problem {
	switch o {
	case 1:
		c := 2 + rand.Intn(8)
		ga := 1 + rand.Intn(5)
		gb := ga + 1 + rand.Intn(8)
		ans := c * (gb - ga)
		return raBridgeProblem(o, fmt.Sprintf("Qual é a integral de Riemann-Stieltjes da constante %d em relação a g sobre [%d, %d] se g(%d) = %d e g(%d) = %d? (digite um número)", c, ga, gb, ga, ga, gb, gb), strconv.Itoa(ans), fmt.Sprintf("A integral de uma constante c em relação a g é c(g(b)-g(a)) = %d(%d-%d) = %d.", c, gb, ga, ans))
	case 2:
		a := rand.Intn(6)
		b := a + 1 + rand.Intn(8)
		ans := float64(b*b-a*a) / 2
		return raBridgeProblem(o, fmt.Sprintf("Qual é a integral de Riemann-Stieltjes de x em relação a x sobre [%d, %d]? (digite um decimal com 4 casas)", a, b), raBridgeDecimal(ans, 4), fmt.Sprintf("Essa integral é igual à integral ordinária de x, que é (b^2-a^2)/2 = (%d^2-%d^2)/2 = %s.", b, a, raBridgeDecimal(ans, 4)))
	default:
		a := rand.Intn(4)
		b := a + 1 + rand.Intn(4)
		ans := 2 * float64(b*b*b-a*a*a) / 3
		return raBridgeProblem(o, fmt.Sprintf("Qual é a integral de Riemann-Stieltjes de x em relação a x^2 sobre [%d, %d]? (digite um decimal com 4 casas)", a, b), raBridgeDecimal(ans, 4), fmt.Sprintf("Com g(x)=x^2, a integral de x dg é igual à integral de 2x^2 dx, que é 2(b^3-a^3)/3 = %s.", raBridgeDecimal(ans, 4)))
	}
}

func arzelaAscoliProblem(o int) generator.Problem {
	switch o {
	case 1:
		return raBridgeCount(o, "Quantas dessas famílias de funções em [0, 1] são uniformemente limitadas e equicontínuas?", arzelaPool(), 8)
	case 2:
		l := 1 + rand.Intn(9)
		n := 2 + rand.Intn(8)
		ans := float64(l) / float64(n)
		return raBridgeProblem(o, fmt.Sprintf("Para a sequência f_n(x) = x/n em [0, %d], qual é o máximo de |f_n(x)|? (digite um decimal com 4 casas)", l), raBridgeDecimal(ans, 4), fmt.Sprintf("O máximo ocorre em x = %d, dando %d/%d = %s.", l, l, n, raBridgeDecimal(ans, 4)))
	default:
		return raBridgeCount(o, "Quantas dessas sequências de funções em [0, 1] têm uma subsequência uniformemente convergente?", arzelaPool(), 8)
	}
}

func arzelaPool() []raBridgeItem {
	return []raBridgeItem{
		{"f_n(x) = x/n", true, "limitada por 1 e equicontínua"},
		{"f_n(x) = x^2 + 1/n", true, "limitada e uniformemente equicontínua"},
		{"f_n(x) = sen(x)/n", true, "limitada por 1/n e equicontínua"},
		{"f_n(x) = e^x/n", true, "limitada por e/n e equicontínua"},
		{"f_n(x) = 0", true, "a família constante zero"},
		{"f_n(x) = x + 1/n", true, "limitada e uniformemente equicontínua"},
		{"f_n(x) = cos(x)/n", true, "limitada por 1/n e equicontínua"},
		{"f_n(x) = n/(n+1) x", true, "limitada por 1 e equicontínua"},
		{"f_n(x) = x^n", false, "não é equicontínua perto de 1"},
		{"f_n(x) = sin(nx)", false, "as derivadas crescem com n"},
		{"f_n(x) = cos(nx)", false, "as derivadas crescem com n"},
		{"f_n(x) = n x(1-x)", false, "o máximo cresce com n"},
		{"f_n(x) = arctan(nx)", false, "não é equicontínua perto de zero"},
		{"f_n(x) = e^(nx)", false, "os valores crescem com n"},
		{"f_n(x) = n x", false, "os valores crescem com n"},
		{"f_n(x) = sin(n^2 x)", false, "as derivadas crescem com n"},
	}
}

func weierstrassApproxProblem(o int) generator.Problem {
	switch o {
	case 1:
		n := 2 + rand.Intn(8)
		ans := 1 / (2 * float64(n))
		return raBridgeProblem(o, fmt.Sprintf("Para f(x)=x^2, a cota de Bernstein dá |f(x)-B_n(f)(x)| <= M/(4n) com M o máximo de |f''|. Que cota isso dá em n = %d? (insira um decimal com 4 casas)", n), raBridgeDecimal(ans, 4), fmt.Sprintf("Aqui f''(x)=2, então M=2 e a cota é 2/(4n) = 1/(2n) = %s.", raBridgeDecimal(ans, 4)))
	case 2:
		n := 2 + rand.Intn(8)
		ans := n + 1
		return raBridgeProblem(o, fmt.Sprintf("Quantos polinômios da base de Bernstein B_{i,n} existem no grau n = %d? (insira um número)", n), strconv.Itoa(ans), fmt.Sprintf("O índice i vai de 0 a n inclusive, então há n+1 = %d polinômios da base.", ans))
	default:
		pool := []raBridgeItem{
			{"f(x) = x", true, "contínua em [0, 1]"},
			{"f(x) = sin x", true, "contínua em [0, 1]"},
			{"f(x) = |x|", true, "contínua em [0, 1]"},
			{"f(x) = e^x", true, "contínua em [0, 1]"},
			{"f(x) = cos x", true, "contínua em [0, 1]"},
			{"f(x) = sqrt(x)", true, "contínua em [0, 1]"},
			{"f(x) = x^3", true, "contínua em [0, 1]"},
			{"f(x) = 1/(1+x)", true, "contínua em [0, 1]"},
			{"a função degrau que é 0 em [0, 1/2) e 1 em [1/2, 1]", false, "tem um salto"},
			{"a função sinal em [-1, 1]", false, "tem um salto em zero"},
			{"a função de Dirichlet", false, "é descontínua em todo lugar"},
			{"a função piso em [0, 1]", false, "salta em 1"},
			{"sin(1/x) em x = 0, com valor 0", false, "não é contínua em zero"},
			{"e^(1/x) em x = 0, com valor 0", false, "não é contínua em zero"},
			{"1/(1-x) em [0, 1]", false, "é ilimitada em 1"},
			{"uma função com descontinuidade de salto", false, "limites uniformes de polinômios são contínuos"},
		}
		return raBridgeCount(o, "Quantas dessas funções em [0, 1] são limites uniformes de polinômios?", pool, 8)
	}
}
