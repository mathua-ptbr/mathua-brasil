package odes

import (
	"fmt"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

// Wave 21 adds four differential-equation concepts: coupled oscillators,
// eigenfunction expansions, resolvent kernels and the Hopf bifurcation.

func registerWave21(reg *generator.Registry) {
	reg.Register("ode.systems.coupled", &w21Gen{kind: "coupled"})
	reg.Register("ode.boundary.eigenfunction", &w21Gen{kind: "eigenfunction"})
	reg.Register("ode.integral.resolvent", &w21Gen{kind: "resolvent"})
	reg.Register("ode.nonlinear.hopf", &w21Gen{kind: "hopf"})
}

type w21Gen struct{ kind string }

func w21N(lo, hi int) int { return lo + rand.Intn(hi-lo+1) }

func w21P(o int, q, a, ex string, facts map[string]string) generator.Problem {
	facts["answer"] = a
	return generator.Problem{Question: q, Answer: a, Explanation: ex, Facts: facts, KPOrdinal: o}
}

func w21I(f map[string]string, k string, v int) { f[k] = strconv.Itoa(v) }

func (g *w21Gen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ctx.KPOrdinal
	if kp < 1 || kp > 3 {
		kp = 1 + rand.Intn(3)
	}
	switch g.kind {
	case "coupled":
		return w21Coupled(kp)
	case "eigenfunction":
		return w21Eigenfunction(kp)
	case "resolvent":
		return w21Resolvent(kp)
	default:
		return w21Hopf(kp)
	}
}

func w21Coupled(kp int) generator.Problem {
	f := map[string]string{}
	switch kp {
	case 1:
		n := w21N(2, 30)
		w21I(f, "n", n)
		return w21P(kp,
			fmt.Sprintf("Um sistema tem %d osciladores acoplados, cada um com uma posição e uma velocidade. Qual é o tamanho do sistema de primeira ordem? (digite um número)", n),
			strconv.Itoa(2*n),
			fmt.Sprintf("Cada um dos %d osciladores contribui com dois estados, então o sistema tem %d equações.", n, 2*n), f)
	case 2:
		n := w21N(2, 20)
		w21I(f, "n", n)
		return w21P(kp,
			fmt.Sprintf("A matriz de rigidez de uma cadeia de %d massas tem quantas entradas? (digite um número)", n),
			strconv.Itoa(n*n),
			fmt.Sprintf("A matriz de rigidez simétrica é %d por %d, então tem %d entradas.", n, n, n*n), f)
	default:
		k := w21N(1, 30)
		w21I(f, "k", k)
		return w21P(kp,
			fmt.Sprintf("Duas massas iguais são unidas por uma mola de rigidez %d. Qual é a frequência ao quadrado do modo relativo? (digite um número)", k),
			strconv.Itoa(2*k),
			fmt.Sprintf("O modo relativo tem frequência ao quadrado 2k, que é %d.", 2*k), f)
	}
}

func w21Eigenfunction(kp int) generator.Problem {
	f := map[string]string{}
	switch kp {
	case 1:
		n := w21N(1, 30)
		w21I(f, "n", n)
		return w21P(kp,
			fmt.Sprintf("Em um intervalo de comprimento L, quantos zeros interiores tem a %d-ésima autofunção seno? (digite um número)", n),
			strconv.Itoa(n-1),
			fmt.Sprintf("O %d-ésimo modo seno completa %d meio períodos, então tem %d zeros interiores.", n, n, n-1), f)
	case 2:
		terms := w21N(2, 40)
		w21I(f, "terms", terms)
		return w21P(kp,
			fmt.Sprintf("Uma expansão em autofunções é truncada após %d termos. Quantos coeficientes devem ser calculados? (digite um número)", terms),
			strconv.Itoa(terms),
			fmt.Sprintf("Um coeficiente pertence a cada termo, então %d são necessários.", terms), f)
	default:
		val := w21N(1, 30)
		w21I(f, "val", val)
		return w21P(kp,
			fmt.Sprintf("Para sin(n pi x/L) em [0,L], a integral do quadrado é igual a %d. A integral é L/2. Qual é L? (digite um número)", val),
			strconv.Itoa(2*val),
			fmt.Sprintf("A integral é L/2 = %d, então L = %d.", val, 2*val), f)
	}
}

func w21Resolvent(kp int) generator.Problem {
	f := map[string]string{}
	switch kp {
	case 1:
		n := w21N(2, 30)
		w21I(f, "n", n)
		return w21P(kp,
			fmt.Sprintf("Um núcleo constante tem lambda = 1/%d. O fator da resolvente é n/(n-1). Qual é n? (digite um número)", n),
			strconv.Itoa(n),
			fmt.Sprintf("O parâmetro n é o denominador de lambda, então n = %d.", n), f)
	case 2:
		terms := w21N(1, 40)
		w21I(f, "terms", terms)
		return w21P(kp,
			fmt.Sprintf("Uma série de Neumann é truncada após %d termos. Quantas aplicações do operador integral o último termo contém? (digite um número)", terms),
			strconv.Itoa(terms),
			fmt.Sprintf("O N-ésimo termo aplica o operador N vezes, então o último termo tem %d aplicações.", terms), f)
	default:
		n := w21N(2, 30)
		w21I(f, "n", n)
		return w21P(kp,
			fmt.Sprintf("O determinante de Fredholm é 1 - 1/%d. Qual é seu numerador sobre o denominador %d? (digite um número)", n, n),
			strconv.Itoa(n-1),
			fmt.Sprintf("1 - 1/%d = %d/%d, então o numerador é %d.", n, n-1, n, n-1), f)
	}
}

func w21Hopf(kp int) generator.Problem {
	f := map[string]string{}
	switch kp {
	case 1:
		k := w21N(1, 30)
		w21I(f, "k", k)
		return w21P(kp,
			fmt.Sprintf("Uma bifurcação de Hopf ocorre quando o parâmetro atinge %d. Em qual valor de parâmetro o estado estacionário perde estabilidade? (digite um número)", k),
			strconv.Itoa(k),
			fmt.Sprintf("O par de autovalores cruza o eixo imaginário no valor de parâmetro %d.", k), f)
	case 2:
		sq := w21N(1, 12)
		freq2 := sq * sq
		w21I(f, "sq", sq)
		return w21P(kp,
			fmt.Sprintf("No cruzamento de Hopf a frequência ao quadrado é %d. Qual é a frequência inteira? (digite um número)", freq2),
			strconv.Itoa(sq),
			fmt.Sprintf("A frequência ao quadrado é %d, então a frequência é %d.", freq2, sq), f)
	default:
		d := w21N(1, 30)
		w21I(f, "d", d)
		return w21P(kp,
			fmt.Sprintf("O parâmetro está %d acima do valor de Hopf. A amplitude ao quadrado é igual a essa distância. Qual é a amplitude ao quadrado? (digite um número)", d),
			strconv.Itoa(d),
			fmt.Sprintf("A amplitude ao quadrado é igual à diferença de parâmetro, que é %d.", d), f)
	}
}
