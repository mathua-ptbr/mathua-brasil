package abstract

import (
	"fmt"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

// abstractBridgeKinds maps the concepts added by the 2026 content expansion to
// the question family their generator serves.
var abstractBridgeKinds = map[string]string{
	"abstract.rings.pid":                    "pid",
	"abstract.group.cayley":                 "cayley",
	"abstract.group.direct_product":         "direct_product",
	"abstract.rings.irreducibility":         "irreducibility",
	"abstract.group.abelian_classification": "abelian_classification",
	"abstract.field.cyclotomic":             "cyclotomic",
	"abstract.field.algebraic_closure":      "algebraic_closure",
	"abstract.structures.fg_module":         "fg_module",
	"abstract.field.radicals":               "radicals",
	"abstract.field.separable":              "separable",
}

type abstractBridgeGen struct{ kind string }

func abstractBridgeOrdinal(ctx generator.GeneratorContext) int {
	if ctx.KPOrdinal >= 1 && ctx.KPOrdinal <= 3 {
		return ctx.KPOrdinal
	}
	return 1 + rand.Intn(3)
}

func abstractBridgeProblem(ordinal int, question, answer, explanation string) generator.Problem {
	return generator.Problem{
		Question:    question,
		Answer:      answer,
		Explanation: explanation,
		KPOrdinal:   ordinal,
		Facts:       map[string]string{"answer": answer},
	}
}

func abstractLCM(a, b int) int { return a / abstractGCD(a, b) * b }

func abstractPhi(n int) int {
	out := n
	m := n
	for p := 2; p*p <= m; p++ {
		if m%p == 0 {
			for m%p == 0 {
				m /= p
			}
			out -= out / p
		}
	}
	if m > 1 {
		out -= out / m
	}
	return out
}

func abstractPartitions(n int) int {
	dp := make([]int, n+1)
	dp[0] = 1
	for k := 1; k <= n; k++ {
		for s := k; s <= n; s++ {
			dp[s] += dp[s-k]
		}
	}
	return dp[n]
}

func abstractMobius(n int) int {
	if n == 1 {
		return 1
	}
	out := 1
	for p := 2; p*p <= n; p++ {
		if n%p == 0 {
			n /= p
			if n%p == 0 {
				return 0
			}
			out = -out
		}
	}
	if n > 1 {
		out = -out
	}
	return out
}

func abstractDivisors(n int) []int {
	var out []int
	for d := 1; d <= n; d++ {
		if n%d == 0 {
			out = append(out, d)
		}
	}
	return out
}

func abstractIrreducibleCount(p, n int) int {
	sum := 0
	for _, d := range abstractDivisors(n) {
		sum += abstractMobius(d) * abstractPow(p, n/d)
	}
	return sum / n
}

func (g *abstractBridgeGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := abstractBridgeOrdinal(ctx)
	switch g.kind {
	case "pid":
		switch o {
		case 1:
			a := 4 + rand.Intn(37)
			b := 4 + rand.Intn(37)
			d := abstractGCD(a, b)
			return abstractBridgeProblem(o, fmt.Sprintf("Nos inteiros, o ideal gerado por %d e %d é igual ao ideal principal gerado por d. Qual é d? (digite um número positivo)", a, b), strconv.Itoa(d), fmt.Sprintf("O gerador é o máximo divisor comum: mdc(%d, %d) = %d.", a, b, d))
		case 2:
			n := 6 + rand.Intn(55)
			count := len(abstractDivisors(n))
			return abstractBridgeProblem(o, fmt.Sprintf("Quantos ideais tem o anel Z_%d? (digite um número)", n), strconv.Itoa(count), fmt.Sprintf("Os ideais de Z_%d correspondem aos divisores de %d, e %d tem %d divisores.", n, n, n, count))
		default:
			a := 4 + rand.Intn(17)
			b := 4 + rand.Intn(17)
			l := abstractLCM(a, b)
			return abstractBridgeProblem(o, fmt.Sprintf("Nos inteiros, a interseção dos ideais (%d) e (%d) é o ideal principal gerado por m. Qual é m? (digite um número positivo)", a, b), strconv.Itoa(l), fmt.Sprintf("A interseção é gerada pelo mínimo múltiplo comum: mmc(%d, %d) = %d.", a, b, l))
		}
	case "cayley":
		switch o {
		case 1:
			n := 3 + rand.Intn(5)
			return abstractBridgeProblem(o, fmt.Sprintf("O teorema de Cayley mergulha um grupo de ordem %d no grupo simétrico S_%d. Qual é a ordem de S_%d? (digite um número)", n, n, n), strconv.Itoa(abstractFactorial(n)), fmt.Sprintf("O grupo simétrico em %d símbolos tem %d! = %d elementos.", n, n, abstractFactorial(n)))
		case 2:
			m := 3 + rand.Intn(11)
			return abstractBridgeProblem(o, fmt.Sprintf("Um grupo de ordem %d é mergulhado por sua ação regular em um grupo simétrico S_m. Qual é m? (digite um número)", m), strconv.Itoa(m), fmt.Sprintf("A ação regular usa os %d elementos do grupo como símbolos, então ela cai em S_%d.", m, m))
		default:
			m := 3 + rand.Intn(5)
			index := abstractFactorial(m) / m
			return abstractBridgeProblem(o, fmt.Sprintf("Sob o mergulho de Cayley, um grupo de ordem %d é um subgrupo de S_%d. Qual é o índice da imagem em S_%d? (digite um número)", m, m, m), strconv.Itoa(index), fmt.Sprintf("A imagem tem %d elementos e S_%d tem %d, então o índice é %d/%d = %d.", m, m, abstractFactorial(m), abstractFactorial(m), m, index))
		}
	case "direct_product":
		switch o {
		case 1:
			m := 2 + rand.Intn(8)
			n := 2 + rand.Intn(8)
			return abstractBridgeProblem(o, fmt.Sprintf("Qual é a ordem do produto direto Z_%d x Z_%d? (digite um número)", m, n), strconv.Itoa(m*n), fmt.Sprintf("A ordem de um produto direto é o produto das ordens dos fatores: %d x %d = %d.", m, n, m*n))
		case 2:
			a := 2 + rand.Intn(7)
			b := 2 + rand.Intn(7)
			l := abstractLCM(a, b)
			return abstractBridgeProblem(o, fmt.Sprintf("Em Z_%d x Z_%d, qual é a ordem do elemento (1, 1)? (digite um número)", a, b), strconv.Itoa(l), fmt.Sprintf("A ordem é o mínimo múltiplo comum das ordens das coordenadas: mmc(%d, %d) = %d.", a, b, l))
		default:
			m := 2 + rand.Intn(8)
			n := 2 + rand.Intn(8)
			ans := 0
			if abstractGCD(m, n) == 1 {
				ans = 1
			}
			return abstractBridgeProblem(o, fmt.Sprintf("O produto direto Z_%d x Z_%d é cíclico? Digite 1 para sim ou 0 para não.", m, n), strconv.Itoa(ans), fmt.Sprintf("Um produto de grupos cíclicos é cíclico exatamente quando as ordens são coprimas. mdc(%d, %d) = %d, então a resposta é %d.", m, n, abstractGCD(m, n), ans))
		}
	case "irreducibility":
		switch o {
		case 1:
			p := []int{2, 3, 5, 7, 11}[rand.Intn(5)]
			count := p * (p - 1) / 2
			return abstractBridgeProblem(o, fmt.Sprintf("Quantos polinômios quadráticos mônicos irredutíveis existem sobre F_%d? (digite um número)", p), strconv.Itoa(count), fmt.Sprintf("Existem p(p-1)/2 quadráticos mônicos irredutíveis, então %d x %d / 2 = %d.", p, p-1, count))
		case 2:
			p := []int{2, 3, 5}[rand.Intn(3)]
			n := 2 + rand.Intn(4)
			count := abstractIrreducibleCount(p, n)
			return abstractBridgeProblem(o, fmt.Sprintf("Quantos polinômios mônicos irredutíveis de grau %d existem sobre F_%d? (digite um número)", n, p), strconv.Itoa(count), fmt.Sprintf("A fórmula dos divisores dá %d irredutíveis mônicos de grau %d sobre F_%d.", count, n, p))
		default:
			p := []int{2, 3, 5, 7, 11, 13, 17, 19}[rand.Intn(8)]
			ans := 0
			for x := 0; x < p; x++ {
				if (x*x+1)%p == 0 {
					ans = 1
				}
			}
			word := "reducible"
			if ans == 0 {
				word = "irreducible"
			}
			return abstractBridgeProblem(o, fmt.Sprintf("x^2 + 1 é irredutível sobre F_%d? Digite 1 para sim ou 0 para não.", p), strconv.Itoa(1-ans), fmt.Sprintf("Um quadrático é irredutível exatamente quando não tem raiz. Sobre F_%d, x^2 + 1 é %s, então a resposta é %d.", p, word, 1-ans))
		}
	case "abelian_classification":
		switch o {
		case 1:
			n := 1 + rand.Intn(10)
			count := abstractPartitions(n)
			return abstractBridgeProblem(o, fmt.Sprintf("Quantos grupos abelianos de ordem 2^%d existem, a menos de isomorfismo? (digite um número)", n), strconv.Itoa(count), fmt.Sprintf("O número é igual ao número de partições de %d, que é %d.", n, count))
		case 2:
			a := 1 + rand.Intn(4)
			b := 1 + rand.Intn(4)
			count := abstractPartitions(a) * abstractPartitions(b)
			ps := []int{2, 3, 5, 7}
			p := ps[rand.Intn(len(ps))]
			q := ps[rand.Intn(len(ps))]
			for q == p {
				q = ps[rand.Intn(len(ps))]
			}
			return abstractBridgeProblem(o, fmt.Sprintf("Quantos grupos abelianos de ordem %d^%d * %d^%d existem, a menos de isomorfismo? (digite um número)", p, a, q, b), strconv.Itoa(count), fmt.Sprintf("Multiplique as contagens de partições para os dois expoentes primos: %d x %d = %d.", abstractPartitions(a), abstractPartitions(b), count))
		default:
			m := 2 + rand.Intn(11)
			n := 2 + rand.Intn(11)
			l := abstractLCM(m, n)
			return abstractBridgeProblem(o, fmt.Sprintf("Qual é o expoente do grupo abeliano Z_%d x Z_%d? (digite um número)", m, n), strconv.Itoa(l), fmt.Sprintf("O expoente é o mínimo múltiplo comum das ordens dos fatores: mmc(%d, %d) = %d.", m, n, l))
		}
	case "cyclotomic":
		switch o {
		case 1:
			n := 3 + rand.Intn(38)
			phi := abstractPhi(n)
			return abstractBridgeProblem(o, fmt.Sprintf("Qual é o grau do polinômio ciclotômico Phi_%d? (digite um número)", n), strconv.Itoa(phi), fmt.Sprintf("O grau é o phi de Euler de %d, que é %d.", n, phi))
		case 2:
			n := 3 + rand.Intn(38)
			phi := abstractPhi(n)
			return abstractBridgeProblem(o, fmt.Sprintf("Quantas raízes %d-ésimas primitivas da unidade existem? (digite um número)", n), strconv.Itoa(phi), fmt.Sprintf("As raízes primitivas são contadas pelo phi de Euler, e phi(%d) = %d.", n, phi))
		default:
			n := 4 + rand.Intn(27)
			return abstractBridgeProblem(o, fmt.Sprintf("Qual é a soma de phi(d) sobre todos os divisores positivos d de %d? (digite um número)", n), strconv.Itoa(n), fmt.Sprintf("A identidade da soma de phi(d) sobre os divisores de %d é igual a %d.", n, n))
		}
	case "algebraic_closure":
		switch o {
		case 1:
			q := []int{2, 3, 4, 5}[rand.Intn(4)]
			n := 1 + rand.Intn(4)
			size := abstractPow(q, n)
			return abstractBridgeProblem(o, fmt.Sprintf("Qual é o tamanho do corpo finito F_(%d^%d)? (digite um número)", q, n), strconv.Itoa(size), fmt.Sprintf("O corpo F_(%d^%d) tem %d^%d = %d elementos.", q, n, q, n, size))
		case 2:
			q := []int{2, 3, 4, 5}[rand.Intn(4)]
			m := 1 + rand.Intn(6)
			return abstractBridgeProblem(o, fmt.Sprintf("Qual é o menor grau d tal que F_(%d^d) contém F_(%d^%d)? (digite um número)", q, q, m), strconv.Itoa(m), fmt.Sprintf("O subcorpo F_(%d^%d) está contido em F_(%d^d) exatamente quando %d divide d, então o menor d é %d.", q, m, q, m, m))
		default:
			q := []int{2, 3}[rand.Intn(2)]
			m := 1 + rand.Intn(3)
			roots := abstractPow(q, m)
			return abstractBridgeProblem(o, fmt.Sprintf("Quantas raízes tem x^(%d^%d) - x no fecho algébrico de F_%d? (digite um número)", q, m, q), strconv.Itoa(roots), fmt.Sprintf("O polinômio é separável e tem grau %d^%d = %d, então ele tem essa quantidade de raízes distintas.", q, m, roots))
		}
	case "fg_module":
		switch o {
		case 1:
			n := 1 + rand.Intn(9)
			return abstractBridgeProblem(o, fmt.Sprintf("Qual é o posto de Z^%d como módulo sobre Z? (digite um número)", n), strconv.Itoa(n), fmt.Sprintf("O módulo livre Z^%d tem posto %d.", n, n))
		case 2:
			a := 2 + rand.Intn(8)
			b := 2 + rand.Intn(8)
			return abstractBridgeProblem(o, fmt.Sprintf("Qual é a ordem do submódulo de torção de Z_%d x Z_%d? (digite um número)", a, b), strconv.Itoa(a*b), fmt.Sprintf("Todo elemento é de torção e o grupo tem ordem %d x %d = %d.", a, b, a*b))
		default:
			a := 2 + rand.Intn(11)
			b := 2 + rand.Intn(11)
			l := abstractLCM(a, b)
			return abstractBridgeProblem(o, fmt.Sprintf("Qual é o maior fator invariante de Z_%d x Z_%d? (digite um número)", a, b), strconv.Itoa(l), fmt.Sprintf("O maior fator invariante é o mínimo múltiplo comum: mmc(%d, %d) = %d.", a, b, l))
		}
	case "radicals":
		switch o {
		case 1:
			n := 2 + rand.Intn(6)
			ans := 0
			if n <= 4 {
				ans = 1
			}
			return abstractBridgeProblem(o, fmt.Sprintf("O polinômio geral de grau %d é solúvel por radicais? Digite 1 para sim ou 0 para não.", n), strconv.Itoa(ans), fmt.Sprintf("O polinômio geral de grau %d tem grupo de Galois S_%d, que é solúvel apenas para grau no máximo quatro. A resposta é %d.", n, n, ans))
		case 2:
			n := 2 + rand.Intn(6)
			ans := 0
			if n <= 4 {
				ans = 1
			}
			return abstractBridgeProblem(o, fmt.Sprintf("O grupo simétrico S_%d é solúvel? Digite 1 para sim ou 0 para não.", n), strconv.Itoa(ans), fmt.Sprintf("S_%d é solúvel exatamente quando %d é no máximo quatro, então a resposta é %d.", n, n, ans))
		default:
			n := 3 + rand.Intn(6)
			return abstractBridgeProblem(o, fmt.Sprintf("Um polinômio genérico de grau %d tem quantas raízes em seu corpo de decomposição? (digite um número)", n), strconv.Itoa(n), fmt.Sprintf("Um polinômio de grau %d tem %d raízes contadas com multiplicidade em seu corpo de decomposição.", n, n))
		}
	case "separable":
		switch o {
		case 1:
			n := 3 + rand.Intn(8)
			return abstractBridgeProblem(o, fmt.Sprintf("Qual é o grau da derivada formal de x^%d + 5? (digite um número)", n), strconv.Itoa(n-1), fmt.Sprintf("A derivada é %d x^%d, cujo grau é %d.", n, n-1, n-1))
		case 2:
			n := 3 + rand.Intn(10)
			return abstractBridgeProblem(o, fmt.Sprintf("Quantas raízes distintas tem x^%d - 1 sobre os números complexos? (digite um número)", n), strconv.Itoa(n), fmt.Sprintf("O polinômio é separável sobre os números complexos, então ele tem %d raízes distintas.", n))
		default:
			p := []int{2, 3, 5, 7, 11, 13, 17, 19}[rand.Intn(8)]
			return abstractBridgeProblem(o, fmt.Sprintf("Em característica %d, qual é o grau da extensão puramente inseparável gerada por uma raiz %d-ésima de um elemento fora do corpo base? (digite um número)", p, p), strconv.Itoa(p), fmt.Sprintf("O polinômio minimal é x^%d - a, cujo grau é %d.", p, p))
		}
	}
	return generator.Problem{Question: "Quanto é 1 + 1?", Answer: "2", Explanation: "Um mais um é dois.", KPOrdinal: o}
}
