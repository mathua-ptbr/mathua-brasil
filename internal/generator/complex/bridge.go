package complex

import (
	"fmt"
	"math"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

// The 2026 content expansion adds nine analysis concepts to the complex
// numbers domain. Each generator is section aware: KP 1, 2 and 3 ask
// different questions even when they use the same underlying idea.

var complexBridgeKinds = map[string]string{
	"complex.integral.cauchy_formula": "cauchy_formula",
	"complex.adv.liouville":           "liouville",
	"complex.adv.maximum_modulus":     "maximum_modulus",
	"complex.integral.real_integrals": "real_integrals",
	"complex.adv.argument_principle":  "argument_principle",
	"complex.adv.winding":             "winding",
	"complex.adv.riemann_mapping":     "riemann_mapping",
	"complex.adv.identity_theorem":    "identity_theorem",
	"complex.adv.morera":              "morera",
}

type complexBridgeGen struct{ kind string }

func (g *complexBridgeGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := ctx.KPOrdinal
	if o < 1 || o > 3 {
		o = 1 + rand.Intn(3)
	}
	switch g.kind {
	case "cauchy_formula":
		return cauchyFormulaProblem(o)
	case "liouville":
		return liouvilleProblem(o)
	case "maximum_modulus":
		return maximumModulusProblem(o)
	case "real_integrals":
		return realIntegralsProblem(o)
	case "argument_principle":
		return argumentPrincipleProblem(o)
	case "winding":
		return windingProblem(o)
	case "riemann_mapping":
		return riemannMappingProblem(o)
	case "identity_theorem":
		return identityTheoremProblem(o)
	case "morera":
		return moreraProblem(o)
	}
	return complexBridgeProblem(o, "Calcule 2 + 2. (digite um número)", "4", "Dois mais dois é quatro.")
}

func complexBridgeProblem(o int, question, answer, explanation string) generator.Problem {
	return generator.Problem{
		Question:    question,
		Answer:      answer,
		Explanation: explanation,
		Facts:       map[string]string{"answer": answer},
		KPOrdinal:   o,
	}
}

func complexBridgeDecimal(v float64) string {
	s := strconv.FormatFloat(v, 'f', 4, 64)
	for len(s) > 0 && s[len(s)-1] == '0' {
		s = s[:len(s)-1]
	}
	if len(s) > 0 && s[len(s)-1] == '.' {
		s = s[:len(s)-1]
	}
	if s == "-0" {
		return "0"
	}
	return s
}

func complexBridgePow(a, n int) int {
	r := 1
	for i := 0; i < n; i++ {
		r *= a
	}
	return r
}

func complexBridgeCount(o int, lead string, pool []complexVerdict) generator.Problem {
	p := countComplexVerdicts(lead, pool)
	p.KPOrdinal = o
	return p
}

func complexPool(yes, no []string) []complexVerdict {
	pool := make([]complexVerdict, 0, len(yes)+len(no))
	for _, s := range yes {
		pool = append(pool, complexVerdict{s, true, "exemplo padrão"})
	}
	for _, s := range no {
		pool = append(pool, complexVerdict{s, false, "contraexemplo padrão"})
	}
	return pool
}

var liouvilleFunctionsPool = complexPool(
	[]string{"f(z) = 3", "f(z) = 0", "f(z) = -2 + i", "f(z) = 7", "f(z) = pi", "f(z) = -i", "f(z) = 4 - 2i", "f(z) = 1/2"},
	[]string{"f(z) = z", "f(z) = z^2", "f(z) = e^z", "f(z) = sen z", "f(z) = cos z", "f(z) = z^3 + z", "f(z) = e^z + 1", "f(z) = senh z"},
)

var riemannDomainsPool = complexPool(
	[]string{"o disco unitário aberto", "o semiplano superior", "o quadrado aberto (0,1) x (0,1)", "a faixa 0 < Im z < 1", "o plano cortado ao longo do eixo real negativo", "o interior de um triângulo", "o semiplano Re z > 0", "a bola aberta de raio 2"},
	[]string{"o disco unitário perfurado", "a coroa circular 1 < |z| < 2", "o plano menos dois pontos", "o disco unitário menos 0", "o plano menos três pontos", "a coroa circular 2 < |z| < 5", "o plano perfurado", "o plano menos os inteiros"},
)

var riemannStatementsPool = complexPool(
	[]string{"Todo domínio próprio simplesmente conexo é conformemente equivalente ao disco unitário", "A aplicação é única a menos de um automorfismo do disco", "Os automorfismos do disco são transformações de Möbius", "O semiplano superior é conformemente equivalente ao disco", "O teorema exige que o domínio seja simplesmente conexo", "Uma aplicação conforme preserva ângulos", "O disco unitário é simplesmente conexo", "Um domínio simplesmente conexo não tem buracos"},
	[]string{"Todo domínio é conformemente equivalente ao disco", "A aplicação é única sem normalização", "Uma coroa circular é conformemente equivalente ao disco", "O teorema se aplica a todo o plano", "Aplicações conformes não precisam ser injetoras", "Um disco perfurado é simplesmente conexo", "O teorema fornece uma fórmula explícita para todo domínio", "A equivalência conforme preserva área"},
)

var identityFunctionsPool = complexPool(
	[]string{"zeros em 1/n para todo n", "zeros em 1/n^2 para todo n", "zeros em todo ponto racional", "zero em um subconjunto aberto", "zeros com um ponto de acumulação no domínio", "zero em um segmento de reta dentro do domínio", "zero em todo ponto de uma sequência convergente", "zero em um pequeno disco dentro do domínio"},
	[]string{"exatamente um zero em 0", "zeros em 1 e 2", "zeros nos inteiros", "zero em um único ponto na fronteira", "zeros apenas em 2 e 3", "zero em 0 de ordem 2", "zeros em 1/n para n = 1 a 5 apenas", "zero apenas no círculo de fronteira"},
)

var moreraFunctionsPool = complexPool(
	[]string{"z^2", "e^z", "sen z", "z^3 + z", "1/(z-5) em |z| < 2", "cos z", "z/(z-5) em |z| < 2", "e^z + z^2"},
	[]string{"|z|^2", "conjugado de z", "Re z", "Im z", "1/z em |z| < 1", "|z|", "conjugado de z ao quadrado", "Re(z^2)"},
)

var moreraStatementsPool = complexPool(
	[]string{"O teorema de Morera é a recíproca do teorema de Cauchy", "Continuidade e integrais nulas sobre triângulos implicam analiticidade", "Funções analíticas têm integrais nulas sobre triângulos", "Morera pode provar que o limite uniforme de funções analíticas é analítico", "A condição sobre triângulos implica uma primitiva em um domínio convexo", "O teorema de Morera assume continuidade", "Uma função contínua com integrais nulas sobre triângulos é analítica", "Morera é usado para provar teoremas de convergência"},
	[]string{"Morera exige diferenciabilidade", "Morera se aplica apenas a polinômios", "O triângulo pode ser substituído por qualquer conjunto", "Morera é a recíproca do teorema de Liouville", "A função deve ser limitada", "Morera exige que o domínio seja simplesmente conexo", "Integrais nulas sobre triângulos, por si só, implicam limitação", "Morera caracteriza apenas funções inteiras"},
)

var identityStatementsPool = complexPool(
	[]string{"Uma função analítica não nula tem zeros isolados", "A concordância em um conjunto com ponto de acumulação implica igualdade", "Os coeficientes de Taylor determinam uma função analítica", "A continuação analítica ao longo de caminhos homotópicos é única", "O conjunto de zeros de uma função analítica não nula tem interior vazio", "Uma função analítica que se anula em um conjunto aberto é identicamente nula", "O teorema da identidade se aplica em domínios conexos", "Uma série de potências é determinada por seus valores em qualquer conjunto com ponto de acumulação"},
	[]string{"Uma função analítica não nula pode se anular em um conjunto aberto", "Duas funções analíticas que coincidem em um ponto são iguais", "O teorema da identidade vale apenas para polinômios", "Os zeros de uma função analítica não nula podem se acumular dentro do domínio", "Uma função analítica é determinada apenas por seus valores de fronteira", "A concordância em um arco de fronteira sempre força a concordância no interior", "O teorema da identidade se aplica a domínios desconexos sem condições extras", "Uma função analítica não nula pode ter incontáveis zeros em um conjunto compacto"},
)

func cauchyFormulaProblem(o int) generator.Problem {
	switch o {
	case 1:
		n := 2 + rand.Intn(5)
		a := 1 + rand.Intn(4)
		v := complexBridgePow(a, n)
		return complexBridgeProblem(o, fmt.Sprintf("Seja f(z) = z^%d. Quanto é f(%d)? (digite um número)", n, a), strconv.Itoa(v), fmt.Sprintf("%d^%d = %d.", a, n, v))
	case 2:
		n := 1 + rand.Intn(5)
		a := 1 + rand.Intn(3)
		r := a + 1 + rand.Intn(3)
		v := complexBridgePow(a, n)
		return complexBridgeProblem(o, fmt.Sprintf("Calcule (1/(2 pi i)) vezes a integral de z^%d/(z-%d) ao longo de |z| = %d. (digite um número)", n, a, r), strconv.Itoa(v), fmt.Sprintf("A fórmula de Cauchy dá f(%d) = %d^%d = %d.", a, a, n, v))
	default:
		n := 2 + rand.Intn(5)
		a := 1 + rand.Intn(4)
		v := n * complexBridgePow(a, n-1)
		return complexBridgeProblem(o, fmt.Sprintf("Seja f(z) = z^%d. Quanto é f'(%d)? (digite um número)", n, a), strconv.Itoa(v), fmt.Sprintf("f'(z) = %d z^%d, então f'(%d) = %d.", n, n-1, a, v))
	}
}

func liouvilleProblem(o int) generator.Problem {
	switch o {
	case 1:
		n := 1 + rand.Intn(8)
		c := 2 + rand.Intn(8)
		return complexBridgeProblem(o, fmt.Sprintf("Uma função inteira satisfaz |f(z)| <= %d|z|^%d para |z| grande. Qual é o maior grau possível de f? (digite um número)", c, n), strconv.Itoa(n), fmt.Sprintf("Crescimento polinomial de ordem %d força um polinômio de grau no máximo %d.", n, n))
	case 2:
		return complexBridgeCount(o, "Quantas dessas funções são funções inteiras limitadas?", liouvilleFunctionsPool)
	default:
		a := rand.Intn(7) - 3
		b := rand.Intn(9) - 4
		c := rand.Intn(7) - 3
		return complexBridgeProblem(o, fmt.Sprintf("Uma função inteira limitada satisfaz f(%d) = %d. Quanto é f(%d)? (digite um número)", a, b, c), strconv.Itoa(b), "Uma função inteira limitada é constante, então todo valor é igual ao valor dado.")
	}
}

func maximumModulusProblem(o int) generator.Problem {
	switch o {
	case 1:
		n := 1 + rand.Intn(5)
		r := 2 + rand.Intn(4)
		v := complexBridgePow(r, n)
		return complexBridgeProblem(o, fmt.Sprintf("Qual é o máximo de |z^%d| no círculo |z| = %d? (digite um número)", n, r), strconv.Itoa(v), fmt.Sprintf("Em |z| = %d, |z^%d| = %d^%d = %d.", r, n, r, n, v))
	case 2:
		a := 1 + rand.Intn(4)
		b := rand.Intn(6)
		n := 1 + rand.Intn(4)
		r := 2 + rand.Intn(3)
		v := a*complexBridgePow(r, n) + b
		return complexBridgeProblem(o, fmt.Sprintf("Qual é o máximo de |%d z^%d + %d| no disco |z| <= %d? (digite um número)", a, n, b, r), strconv.Itoa(v), fmt.Sprintf("A desigualdade triangular é exata na fronteira: %d vezes %d^%d mais %d é igual a %d.", a, r, n, b, v))
	default:
		r := 1 + rand.Intn(10)
		v := math.Exp(float64(r))
		return complexBridgeProblem(o, fmt.Sprintf("Qual é o máximo de |e^z| no disco |z| <= %d? (digite um decimal)", r), complexBridgeDecimal(v), fmt.Sprintf("O máximo ocorre em z = %d, e e^%d é aproximadamente %s.", r, r, complexBridgeDecimal(v)))
	}
}

func realIntegralsProblem(o int) generator.Problem {
	switch o {
	case 1:
		type triple struct{ a, b, h int }
		ts := []triple{{5, 3, 4}, {5, 4, 3}, {13, 5, 12}, {13, 12, 5}, {10, 6, 8}, {17, 8, 15}}
		t := ts[rand.Intn(len(ts))]
		v := 2 / float64(t.h)
		return complexBridgeProblem(o, fmt.Sprintf("A integral de 0 a 2 pi de d theta/(%d + %d cos theta) é igual a k pi. Quanto é k? (digite um decimal)", t.a, t.b), complexBridgeDecimal(v), fmt.Sprintf("A fórmula padrão dá 2 pi dividido pela raiz quadrada de %d^2 - %d^2 = %d, então k = 2/%d = %s.", t.a, t.b, t.h, t.h, complexBridgeDecimal(v)))
	case 2:
		a := 1 + rand.Intn(10)
		v := 1 / float64(a)
		return complexBridgeProblem(o, fmt.Sprintf("A integral de menos infinito a infinito de dx/(x^2 + %d^2) é igual a k pi. Quanto é k? (digite um decimal)", a), complexBridgeDecimal(v), fmt.Sprintf("A integral é pi/%d, então k = 1/%d = %s.", a, a, complexBridgeDecimal(v)))
	default:
		a := 1 + rand.Intn(5)
		v := 1 / (2 * float64(a*a*a))
		return complexBridgeProblem(o, fmt.Sprintf("A integral de menos infinito a infinito de dx/(x^2 + %d^2)^2 é igual a k pi. Quanto é k? (digite um decimal)", a), complexBridgeDecimal(v), fmt.Sprintf("A fórmula padrão é pi/(2*%d^3), então k = %s.", a, complexBridgeDecimal(v)))
	}
}

func argumentPrincipleProblem(o int) generator.Problem {
	switch o {
	case 1:
		n := 1 + rand.Intn(10)
		return complexBridgeProblem(o, fmt.Sprintf("Quantos zeros tem z^%d dentro do disco unitário, contados com multiplicidade? (digite um número)", n), strconv.Itoa(n), fmt.Sprintf("O único zero é 0, com multiplicidade %d.", n))
	case 2:
		n := 1 + rand.Intn(5)
		m := 1 + rand.Intn(5)
		v := n - m
		return complexBridgeProblem(o, fmt.Sprintf("Para f(z) = z^%d/(z-1)^%d dentro de |z| < 2, qual é o número de zeros menos o número de polos? (digite um número)", n, m), strconv.Itoa(v), fmt.Sprintf("Há %d zeros em 0 e %d polos em 1, então a diferença é %d.", n, m, v))
	default:
		n := 1 + rand.Intn(8)
		r := 1 + rand.Intn(5)
		return complexBridgeProblem(o, fmt.Sprintf("Quantos zeros tem z^%d e^z dentro de |z| < %d? (digite um número)", n, r), strconv.Itoa(n), fmt.Sprintf("A exponencial não tem zeros, então a contagem é a multiplicidade %d em 0.", n))
	}
}

func windingProblem(o int) generator.Problem {
	switch o {
	case 1:
		n := 1 + rand.Intn(9)
		return complexBridgeProblem(o, fmt.Sprintf("Qual é o número de enrolamento de z^%d em torno de 0 no círculo unitário? (digite um número)", n), strconv.Itoa(n), fmt.Sprintf("A imagem dá %d voltas em torno da origem.", n))
	case 2:
		a := rand.Intn(9) - 4
		v := 0
		if a > -2 && a < 2 {
			v = 1
		}
		return complexBridgeProblem(o, fmt.Sprintf("Qual é o número de enrolamento do círculo |z| = 2 em torno do ponto %d? (digite um número)", a), strconv.Itoa(v), "O ponto está dentro do círculo exatamente quando sua distância de 0 é menor que 2.")
	default:
		n := 1 + rand.Intn(3)
		r := 2 + rand.Intn(2)
		lim := complexBridgePow(r, n)
		a := 1 + rand.Intn(lim+2)
		v := 0
		if a < lim {
			v = n
		}
		return complexBridgeProblem(o, fmt.Sprintf("Qual é o número de enrolamento de z^%d em |z| = %d em torno do ponto %d? (digite um número)", n, r, a), strconv.Itoa(v), fmt.Sprintf("O círculo imagem tem raio %d^%d = %d; o enrolamento é %d quando o ponto está dentro dele.", r, n, lim, n))
	}
}

func riemannMappingProblem(o int) generator.Problem {
	switch o {
	case 1:
		return complexBridgeCount(o, "Quantos desses domínios são simplesmente conexos?", riemannDomainsPool)
	case 2:
		return complexBridgeCount(o, "Quantas dessas afirmações sobre o teorema da aplicação conforme de Riemann são verdadeiras?", riemannStatementsPool)
	default:
		theta := 15 * (1 + rand.Intn(6))
		return complexBridgeProblem(o, fmt.Sprintf("Uma aplicação conforme leva duas curvas que se encontram a %d graus a duas curvas imagens. Em que ângulo as curvas imagens se encontram? (digite um número de graus)", theta), strconv.Itoa(theta), "Aplicações conformes preservam ângulos, incluindo a orientação.")
	}
}

func identityTheoremProblem(o int) generator.Problem {
	switch o {
	case 1:
		n := 1 + rand.Intn(8)
		a := rand.Intn(7) - 3
		return complexBridgeProblem(o, fmt.Sprintf("Qual é a ordem do zero de (z-%d)^%d em z = %d? (digite um número)", a, n, a), strconv.Itoa(n), fmt.Sprintf("O fator aparece %d vezes, então o zero tem ordem %d.", n, n))
	case 2:
		return complexBridgeCount(o, "Quantos desses padrões de zeros forçam uma função analítica no disco unitário a ser identicamente nula?", identityFunctionsPool)
	default:
		return complexBridgeCount(o, "Quantas dessas afirmações sobre o teorema da identidade são verdadeiras?", identityStatementsPool)
	}
}

func moreraProblem(o int) generator.Problem {
	switch o {
	case 1:
		return complexBridgeCount(o, "Quantas dessas funções satisfazem a hipótese do teorema de Morera no domínio indicado?", moreraFunctionsPool)
	case 2:
		return complexBridgeCount(o, "Quantas dessas afirmações sobre o teorema de Morera são verdadeiras?", moreraStatementsPool)
	default:
		return complexBridgeCount(o, "Quantas dessas funções são analíticas no domínio indicado?", moreraFunctionsPool)
	}
}
