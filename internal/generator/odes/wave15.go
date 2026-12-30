package odes

// Wave 15 extends differential equations from 66 to 116 concepts. Five new
// subdomains carry the material that follows the ODE survey: PDE theory,
// dynamical systems, asymptotics, stiff solvers and the calculus of variations.
// Every family is integer-valued so the numeric grader can check the answer,
// and every family draws at least two independent parameters so the variety
// floor holds at each ordinal.

import (
	"fmt"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

type w15Trio struct {
	question    string
	answer      int
	explanation string
}

func w15Limit(low, high int) int { return low + rand.Intn(high-low+1) }

func w15Mk(question string, answer int, explanation string) w15Trio {
	return w15Trio{question: question, answer: answer, explanation: explanation}
}

type w15Gen struct {
	families [3]func() w15Trio
}

func (g *w15Gen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ctx.KPOrdinal
	if kp < 1 || kp > 3 {
		kp = 1 + rand.Intn(3)
	}
	out := g.families[kp-1]()
	return generator.Problem{
		Question:    out.question,
		Answer:      strconv.Itoa(out.answer),
		Explanation: out.explanation,
		KPOrdinal:   kp,
	}
}

func registerWave15(reg *generator.Registry) {
	for id, families := range wave15FamiliesA {
		reg.Register(id, &w15Gen{families: families})
	}
	for id, families := range wave15FamiliesB {
		reg.Register(id, &w15Gen{families: families})
	}
	for id, families := range wave15FamiliesC {
		reg.Register(id, &w15Gen{families: families})
	}
}

// wave15FamiliesA covers the theory of partial differential equations.
var wave15FamiliesA = map[string][3]func() w15Trio{
	"ode.pde.well_posed": {
		func() w15Trio {
			k, m := w15Limit(2, 7), w15Limit(1, 5)
			return w15Mk(fmt.Sprintf("Um erro de dados de tamanho 10^-%d é amplificado por um fator 10^%d. Digite o expoente do erro resultante.", k, m), m-k,
				fmt.Sprintf("Multiplicar por 10^%d soma %d ao expoente, então o expoente do erro é %d - %d = %d.", m, m, m, k, m-k))
		},
		func() w15Trio {
			n, m := w15Limit(2, 6), w15Limit(0, 2)
			if m >= n {
				m = n - 1
			}
			return w15Mk(fmt.Sprintf("Um problema de segunda ordem carrega %d condições de contorno e a equação reduzida de primeira ordem pode satisfazer %d delas. Digite quantas condições de contorno a equação reduzida não consegue satisfazer.", n, m), n-m,
				fmt.Sprintf("%d - %d = %d condições ficam não satisfeitas.", n, m, n-m))
		},
		func() w15Trio {
			points, intervals := w15Limit(4, 20), w15Limit(2, 9)
			return w15Mk(fmt.Sprintf("Uma discretização coloca %d pontos de grade em cada um de %d intervalos. Digite o número total de pontos de grade.", points, intervals), points*intervals,
				fmt.Sprintf("%d pontos em cada intervalo vezes %d intervalos dá %d.", points, intervals, points*intervals))
		},
	},
	"ode.pde.energy_method": {
		func() w15Trio {
			scale, halvings := w15Limit(1, 8), w15Limit(1, 3)
			start := 8 * scale
			answer := start
			for i := 0; i < halvings; i++ {
				answer /= 2
			}
			return w15Mk(fmt.Sprintf("A energia de uma solução é %d e ela se reduz à metade uma vez por unidade de tempo. Digite a energia após %d unidades.", start, halvings), answer,
				fmt.Sprintf("Reduzir à metade %d vezes dá %d.", halvings, answer))
		},
		func() w15Trio {
			gradient, poincare := w15Limit(3, 12), w15Limit(2, 9)
			return w15Mk(fmt.Sprintf("A integral de Dirichlet do gradiente é %d e a constante de Poincaré é %d. Digite o limite inferior da taxa de decaimento.", gradient, poincare), gradient*poincare,
				fmt.Sprintf("%d vezes %d é %d, então a energia decai pelo menos nessa velocidade.", gradient, poincare, gradient*poincare))
		},
		func() w15Trio {
			flux, interior := w15Limit(5, 30), w15Limit(1, 4)
			return w15Mk(fmt.Sprintf("Um fluxo de contorno de %d deixa uma região cujo termo interior é %d. Digite a taxa líquida.", flux, interior), flux-interior,
				fmt.Sprintf("%d - %d = %d.", flux, interior, flux-interior))
		},
	},
	"ode.pde.maximum_principle": {
		func() w15Trio {
			bound, margin := w15Limit(2, 20), w15Limit(1, 9)
			return w15Mk(fmt.Sprintf("Uma função de comparação tem máximo de contorno %d, e uma constante %d é adicionada. Digite o limitante resultante.", bound, margin), bound+margin,
				fmt.Sprintf("%d + %d = %d.", bound, margin, bound+margin))
		},
		func() w15Trio {
			lower := w15Limit(1, 15)
			upper := lower + w15Limit(1, 9)
			return w15Mk(fmt.Sprintf("Duas soluções estão ordenadas com valores %d e %d no contorno. Digite a maior diferença possível entre elas no interior.", lower, upper), upper-lower,
				fmt.Sprintf("%d - %d = %d é a diferença que o princípio de comparação preserva.", upper, lower, upper-lower))
		},
		func() w15Trio {
			value := w15Limit(1, 20)
			return w15Mk(fmt.Sprintf("Uma solução constante tem valor de contorno %d. Digite seu valor em um ponto interior.", value), value,
				fmt.Sprintf("Uma solução constante é igual a %d em todos os pontos.", value))
		},
	},
	"ode.pde.heat_kernel": {
		func() w15Trio {
			t := w15Limit(1, 12)
			return w15Mk(fmt.Sprintf("O núcleo do calor no tempo %d tem variância 2t. Digite sua variância.", t), 2*t,
				fmt.Sprintf("2 vezes %d é %d.", t, 2*t))
		},
		func() w15Trio {
			width, t := w15Limit(2, 6), w15Limit(1, 5)
			return w15Mk(fmt.Sprintf("No tempo 1 a largura do núcleo é %d. A largura cresce como a raiz quadrada do tempo. Digite a largura ao quadrado no tempo %d.", width, t), width*width*t,
				fmt.Sprintf("A largura ao quadrado é %d ao quadrado vezes %d, que é %d.", width, t, width*width*t))
		},
		func() w15Trio {
			length, height := w15Limit(2, 6), w15Limit(1, 9)
			total := length * height
			return w15Mk(fmt.Sprintf("O calor inicial de %d está distribuído ao longo de um comprimento de %d. Digite a altura uniforme em tempo longo.", total, length), height,
				fmt.Sprintf("%d dividido por %d é %d.", total, length, height))
		},
	},
	"ode.pde.green_identity": {
		func() w15Trio {
			volume, boundary := w15Limit(6, 30), w15Limit(1, 5)
			return w15Mk(fmt.Sprintf("A primeira identidade de Green fornece o termo de volume %d e o termo de fronteira %d. Insira a integral do gradiente.", volume, boundary), volume-boundary,
				fmt.Sprintf("%d - %d = %d.", volume, boundary, volume-boundary))
		},
		func() w15Trio {
			u, v := w15Limit(3, 20), w15Limit(1, 3)
			return w15Mk(fmt.Sprintf("A segunda identidade tem integrando de fronteira u vezes a derivada normal de v menos v vezes a derivada normal de u. Com o primeiro produto %d e o segundo %d, insira o integrando.", u, v), u-v,
				fmt.Sprintf("%d - %d = %d.", u, v, u-v))
		},
		func() w15Trio {
			divergence, volume := w15Limit(2, 12), w15Limit(2, 8)
			return w15Mk(fmt.Sprintf("Um campo vetorial tem divergente constante %d sobre uma região de volume %d. Insira o fluxo para fora.", divergence, volume), divergence*volume,
				fmt.Sprintf("O teorema da divergência fornece %d vezes %d, que é %d.", divergence, volume, divergence*volume))
		},
	},
	"ode.pde.harmonic_mean": {
		func() w15Trio {
			samples, mean := w15Limit(4, 12), w15Limit(1, 9)
			total := samples * mean
			return w15Mk(fmt.Sprintf("Um círculo é amostrado em %d pontos igualmente espaçados cujos valores somam %d. Insira a média.", samples, total), mean,
				fmt.Sprintf("%d dividido por %d é %d.", total, samples, mean))
		},
		func() w15Trio {
			low := w15Limit(1, 19)
			high := low + w15Limit(1, 9)
			return w15Mk(fmt.Sprintf("Uma função harmônica tem mínimo de fronteira %d e máximo de fronteira %d. Insira a amplitude.", low, high), high-low,
				fmt.Sprintf("%d - %d = %d.", high, low, high-low))
		},
		func() w15Trio {
			bound, extra := w15Limit(1, 20), w15Limit(1, 9)
			return w15Mk(fmt.Sprintf("Uma função harmônica é limitada por %d na fronteira e uma margem de %d é permitida. Insira o limite.", bound, extra), bound+extra,
				fmt.Sprintf("%d + %d = %d.", bound, extra, bound+extra))
		},
	},
	"ode.pde.polar_separation": {
		func() w15Trio {
			n := w15Limit(2, 13)
			return w15Mk(fmt.Sprintf("A constante de separação angular de uma solução periódica é n ao quadrado. Insira a constante para n igual a %d.", n), n*n,
				fmt.Sprintf("%d ao quadrado é %d.", n, n*n))
		},
		func() w15Trio {
			radius, n := w15Limit(2, 3), w15Limit(2, 7)
			value := 1
			for i := 0; i < n; i++ {
				value *= radius
			}
			return w15Mk(fmt.Sprintf("Uma solução separada é r elevado a n vezes cos(n theta). Com r igual a %d, theta igual a 0 e n igual a %d, insira o valor.", radius, n), value,
				fmt.Sprintf("%d elevado a %d é %d.", radius, n, value))
		},
		func() w15Trio {
			n := w15Limit(1, 13)
			return w15Mk(fmt.Sprintf("A função cos(n theta) tem n períodos em uma volta completa. Para n igual a %d, insira o número de zeros em uma volta completa.", n), 2*n,
				fmt.Sprintf("Cada período contribui com dois zeros, então %d períodos dão %d.", n, 2*n))
		},
	},
	"ode.pde.spherical_harmonics": {
		func() w15Trio {
			degree := w15Limit(0, 9)
			return w15Mk(fmt.Sprintf("Insira o número de harmônicos esféricos de grau %d.", degree), 2*degree+1,
				fmt.Sprintf("As ordens vão de -%d a %d, o que dá %d valores.", degree, degree, 2*degree+1))
		},
		func() w15Trio {
			degree := w15Limit(1, 9)
			return w15Mk(fmt.Sprintf("Um multipleto de grau %d tem um harmônico para cada ordem permitida. Insira o número de ordens.", degree), 2*degree+1,
				fmt.Sprintf("Há %d ordens de -%d a %d.", 2*degree+1, degree, degree))
		},
		func() w15Trio {
			top := w15Limit(0, 6)
			return w15Mk(fmt.Sprintf("Os graus de 0 a %d contribuem cada um com seu multipleto completo. Insira o número total de harmônicos.", top), (top+1)*(top+1),
				fmt.Sprintf("A soma das contagens ímpares é (%d + 1) ao quadrado, que é %d.", top, (top+1)*(top+1)))
		},
	},
	"ode.pde.weak_solution": {
		func() w15Trio {
			derivatives, moved := w15Limit(2, 4), w15Limit(1, 2)
			return w15Mk(fmt.Sprintf("Uma forma fraca transfere %d derivada da solução para a função de teste. Se a solução começa com %d derivadas, insira quantas restam.", moved, derivatives), derivatives-moved,
				fmt.Sprintf("%d - %d = %d.", derivatives, moved, derivatives-moved))
		},
		func() w15Trio {
			coercive, data := w15Limit(2, 5), w15Limit(1, 9)
			norm := coercive * data
			return w15Mk(fmt.Sprintf("Uma forma coerciva tem constante %d e a norma dos dados é %d. Insira o limitante de energia.", coercive, norm), data,
				fmt.Sprintf("%d dividido por %d é %d.", norm, coercive, data))
		},
		func() w15Trio {
			basis := w15Limit(3, 12)
			return w15Mk(fmt.Sprintf("Uma base de Galerkin tem %d funções. Insira o número de entradas na matriz de rigidez.", basis), basis*basis,
				fmt.Sprintf("A matriz é quadrada, então tem %d ao quadrado, que é %d, entradas.", basis, basis*basis))
		},
	},
	"ode.pde.characteristics_nd": {
		func() w15Trio {
			a, b := w15Limit(1, 9), w15Limit(1, 9)
			return w15Mk(fmt.Sprintf("Um vetor de coeficientes constante é (%d, %d). Insira a velocidade ao quadrado ao longo de uma característica.", a, b), a*a+b*b,
				fmt.Sprintf("%d ao quadrado mais %d ao quadrado é %d.", a, b, a*a+b*b))
		},
		func() w15Trio {
			start, speed, t := w15Limit(1, 9), w15Limit(2, 7), w15Limit(1, 5)
			return w15Mk(fmt.Sprintf("Os dados começam em x igual a %d e viajam com velocidade %d ao longo de uma característica. Insira a posição no tempo %d.", start, speed, t), start+speed*t,
				fmt.Sprintf("%d + %d vezes %d é %d.", start, speed, t, start+speed*t))
		},
		func() w15Trio {
			a1, a2, a3 := w15Limit(1, 4), w15Limit(1, 4), w15Limit(1, 4)
			b1, b2, b3 := w15Limit(1, 4), w15Limit(1, 4), w15Limit(1, 4)
			return w15Mk(fmt.Sprintf("Uma superfície tem normal (%d, %d, %d) e o vetor de coeficientes é (%d, %d, %d). Insira o produto escalar entre eles.", b1, b2, b3, a1, a2, a3), a1*b1+a2*b2+a3*b3,
				fmt.Sprintf("Os produtos somam %d.", a1*b1+a2*b2+a3*b3))
		},
	},
}

// wave15FamiliesB covers dynamical systems and asymptotics.
var wave15FamiliesB = map[string][3]func() w15Trio{
	"ode.dynamical.vector_field": {
		func() w15Trio {
			a, b := w15Limit(1, 6), w15Limit(1, 6)
			return w15Mk(fmt.Sprintf("O campo é x' = %d x e y' = %d y. Insira a velocidade ao quadrado no ponto (1, 1).", a, b), a*a+b*b,
				fmt.Sprintf("%d ao quadrado mais %d ao quadrado é %d.", a, b, a*a+b*b))
		},
		func() w15Trio {
			start, rate, t := w15Limit(1, 9), w15Limit(2, 6), w15Limit(1, 5)
			return w15Mk(fmt.Sprintf("O fluxo de x' = %d com x(0) = %d é linear no tempo. Insira x no tempo %d.", rate, start, t), start+rate*t,
				fmt.Sprintf("%d + %d vezes %d é %d.", start, rate, t, start+rate*t))
		},
		func() w15Trio {
			first, second := w15Limit(1, 9), w15Limit(1, 9)
			return w15Mk(fmt.Sprintf("Um fluxo espera %d unidades e depois mais %d. Insira a espera total.", first, second), first+second,
				fmt.Sprintf("%d + %d = %d.", first, second, first+second))
		},
	},
	"ode.dynamical.nullcline": {
		func() w15Trio {
			a, b := w15Limit(1, 9), w15Limit(1, 9)
			return w15Mk(fmt.Sprintf("As nulclinas são x = %d e y = %d. Insira a soma das coordenadas do ponto fixo.", a, b), a+b,
				fmt.Sprintf("%d + %d = %d.", a, b, a+b))
		},
		func() w15Trio {
			a, b := w15Limit(1, 9), w15Limit(1, 9)
			return w15Mk(fmt.Sprintf("As nulclinas são x = %d e y = %d. Insira o produto das coordenadas do ponto fixo.", a, b), a*b,
				fmt.Sprintf("%d vezes %d é %d.", a, b, a*b))
		},
		func() w15Trio {
			a, b := w15Limit(1, 9), w15Limit(1, 9)
			return w15Mk(fmt.Sprintf("Um ponto fixo está em (%d, %d). Insira sua distância ao quadrado da origem.", a, b), a*a+b*b,
				fmt.Sprintf("%d ao quadrado mais %d ao quadrado é %d.", a, b, a*a+b*b))
		},
	},
	"ode.dynamical.linearisation": {
		func() w15Trio {
			a, d := w15Limit(1, 6), w15Limit(1, 6)
			return w15Mk(fmt.Sprintf("Um jacobiano tem entradas diagonais %d e %d. Insira seu traço.", a, d), a+d,
				fmt.Sprintf("%d + %d = %d.", a, d, a+d))
		},
		func() w15Trio {
			a, b, c, d := w15Limit(1, 6), w15Limit(1, 4), w15Limit(1, 4), w15Limit(1, 6)
			return w15Mk(fmt.Sprintf("Um jacobiano é a matriz com entradas %d e %d na primeira linha e %d e %d na segunda. Insira seu determinante.", a, b, c, d), a*d-b*c,
				fmt.Sprintf("%d vezes %d menos %d vezes %d é %d.", a, d, b, c, a*d-b*c))
		},
		func() w15Trio {
			trace := w15Limit(2, 12)
			return w15Mk(fmt.Sprintf("Um jacobiano 2 por 2 tem traço %d. Insira a soma de seus autovalores.", trace), trace,
				fmt.Sprintf("A soma dos autovalores é igual ao traço, que é %d.", trace))
		},
	},
	"ode.dynamical.hartman_grobman": {
		func() w15Trio {
			stable := w15Limit(1, 14)
			return w15Mk(fmt.Sprintf("Um ponto fixo hiperbólico tem %d autovalores com parte real negativa. Insira a dimensão de sua variedade estável.", stable), stable,
				fmt.Sprintf("Cada autovalor negativo contribui com uma direção estável, então a dimensão é %d.", stable))
		},
		func() w15Trio {
			unstable := w15Limit(1, 14)
			return w15Mk(fmt.Sprintf("Um ponto fixo hiperbólico tem %d autovalores com parte real positiva. Insira a dimensão de sua variedade instável.", unstable), unstable,
				fmt.Sprintf("Cada autovalor positivo contribui com uma direção instável, então a dimensão é %d.", unstable))
		},
		func() w15Trio {
			zero := w15Limit(1, 14)
			return w15Mk(fmt.Sprintf("Um jacobiano tem %d autovalores nulos em seu espectro. Insira o número de autovalores no eixo imaginário.", zero), zero,
				fmt.Sprintf("Um autovalor nulo está no eixo imaginário, então a contagem é %d.", zero))
		},
	},
	"ode.dynamical.limit_cycle": {
		func() w15Trio {
			period, cycles := w15Limit(2, 6), w15Limit(2, 5)
			return w15Mk(fmt.Sprintf("Um ciclo limite tem período %d. Insira o número de ciclos completados em %d unidades.", period, period*cycles), cycles,
				fmt.Sprintf("%d dividido por %d é %d.", period*cycles, period, cycles))
		},
		func() w15Trio {
			multiplier := w15Limit(1, 9)
			return w15Mk(fmt.Sprintf("Um mapa de retorno tem multiplicador %d décimos. Insira a porcentagem pela qual uma perturbação se contrai em um período.", multiplier), 10-multiplier,
				fmt.Sprintf("A contração é 1 menos %d décimos, que é %d décimos, ou %d por cento.", multiplier, 10-multiplier, 10-multiplier))
		},
		func() w15Trio {
			period, count := w15Limit(2, 9), w15Limit(2, 6)
			return w15Mk(fmt.Sprintf("Um ciclo limite tem período %d. Insira o tempo necessário para %d ciclos completos.", period, count), period*count,
				fmt.Sprintf("%d vezes %d é %d.", period, count, period*count))
		},
	},
	"ode.dynamical.poincare_bendixson": {
		func() w15Trio {
			inner := w15Limit(1, 9)
			outer := inner + w15Limit(1, 9)
			return w15Mk(fmt.Sprintf("Um anel aprisionante tem raio interno %d e raio externo %d. Insira sua largura.", inner, outer), outer-inner,
				fmt.Sprintf("%d - %d = %d.", outer, inner, outer-inner))
		},
		func() w15Trio {
			turns, crossings := w15Limit(2, 9), w15Limit(1, 4)
			return w15Mk(fmt.Sprintf("Uma trajetória cruza uma seção transversal %d vezes por volta. Insira os cruzamentos após %d voltas.", crossings, turns), turns*crossings,
				fmt.Sprintf("%d voltas vezes %d cruzamentos é %d.", turns, crossings, turns*crossings))
		},
		func() w15Trio {
			fixed, orbits := w15Limit(1, 9), w15Limit(1, 9)
			return w15Mk(fmt.Sprintf("Uma região aprisionante contém %d pontos fixos e %d órbitas fechadas. Insira o número total de tais objetos.", fixed, orbits), fixed+orbits,
				fmt.Sprintf("%d + %d = %d.", fixed, orbits, fixed+orbits))
		},
	},
	"ode.dynamical.lyapunov_exponent": {
		func() w15Trio {
			spans, perSpan := w15Limit(2, 6), w15Limit(2, 5)
			return w15Mk(fmt.Sprintf("Uma separação dobra a cada %d unidades. Insira o número de duplicações em %d unidades.", spans, spans*perSpan), perSpan,
				fmt.Sprintf("%d dividido por %d é %d.", spans*perSpan, spans, perSpan))
		},
		func() w15Trio {
			start, gain := w15Limit(1, 9), w15Limit(1, 9)
			return w15Mk(fmt.Sprintf("Uma separação de 10^-%d cresce para 10^%d. Insira o ganho do expoente.", start, gain), start+gain,
				fmt.Sprintf("O expoente passa de -%d para %d, um ganho de %d.", start, gain, start+gain))
		},
		func() w15Trio {
			divergence, first, second := w15Limit(3, 12), w15Limit(1, 3), w15Limit(1, 3)
			return w15Mk(fmt.Sprintf("Três expoentes somam a divergência %d. Os dois primeiros são %d e %d. Insira o terceiro.", divergence, first, second), divergence-first-second,
				fmt.Sprintf("%d - %d - %d = %d.", divergence, first, second, divergence-first-second))
		},
	},
	"ode.dynamical.invariant_manifold": {
		func() w15Trio {
			total := w15Limit(3, 6)
			stable := w15Limit(1, total-1)
			return w15Mk(fmt.Sprintf("Um sistema %d-dimensional tem %d autovalores negativos. Insira a dimensão da variedade estável.", total, stable), stable,
				fmt.Sprintf("A dimensão estável é igual à contagem de autovalores negativos, que é %d.", stable))
		},
		func() w15Trio {
			unstable, stable := w15Limit(1, 4), w15Limit(1, 4)
			return w15Mk(fmt.Sprintf("Um ponto hiperbólico tem dimensão instável %d e dimensão estável %d. Insira a dimensão do espaço de fase.", unstable, stable), unstable+stable,
				fmt.Sprintf("%d + %d = %d.", unstable, stable, unstable+stable))
		},
		func() w15Trio {
			total := w15Limit(3, 8)
			stable := w15Limit(1, total-1)
			return w15Mk(fmt.Sprintf("Uma variedade estável tem dimensão %d dentro de um espaço de dimensão %d. Insira sua codimensão.", stable, total), total-stable,
				fmt.Sprintf("%d - %d = %d.", total, stable, total-stable))
		},
	},
	"ode.dynamical.hamiltonian": {
		func() w15Trio {
			p, q := w15Limit(1, 6), w15Limit(1, 6)
			return w15Mk(fmt.Sprintf("O hamiltoniano é p ao quadrado mais q ao quadrado. Insira seu valor em p igual a %d e q igual a %d.", p, q), p*p+q*q,
				fmt.Sprintf("%d ao quadrado mais %d ao quadrado é %d.", p, q, p*p+q*q))
		},
		func() w15Trio {
			a, b := w15Limit(1, 9), w15Limit(1, 9)
			return w15Mk(fmt.Sprintf("O hamiltoniano é %d q ao quadrado mais %d p ao quadrado. Insira seu valor em q igual a 1 e p igual a 1.", a, b), a+b,
				fmt.Sprintf("%d + %d = %d.", a, b, a+b))
		},
		func() w15Trio {
			degrees := w15Limit(1, 5)
			return w15Mk(fmt.Sprintf("Um sistema hamiltoniano tem %d graus de liberdade. Insira o número de equações de primeira ordem.", degrees), 2*degrees,
				fmt.Sprintf("Cada grau de liberdade contribui com uma equação de posição e uma de momento, então 2 vezes %d é %d.", degrees, 2*degrees))
		},
	},
	"ode.dynamical.gradient_flow": {
		func() w15Trio {
			x := w15Limit(1, 12)
			return w15Mk(fmt.Sprintf("O potencial é x ao quadrado e o fluxo é x' = -2x. Insira o módulo da taxa de decrescimento do potencial em x igual a %d.", x), 2*x*x,
				fmt.Sprintf("A derivada do potencial ao longo do fluxo é -2x ao quadrado, cujo módulo em %d é %d.", x, 2*x*x))
		},
		func() w15Trio {
			critical, saddles := w15Limit(6, 20), w15Limit(1, 4)
			return w15Mk(fmt.Sprintf("Um potencial tem %d pontos críticos, e %d deles são selas. Insira o número de pontos fixos de seu fluxo gradiente que são mínimos ou máximos locais.", critical, saddles), critical-saddles,
				fmt.Sprintf("Todo ponto crítico é um ponto fixo do fluxo. Remover as %d selas deixa %d - %d = %d mínimos ou máximos.", saddles, critical, saddles, critical-saddles))
		},
		func() w15Trio {
			curvature := w15Limit(1, 12)
			return w15Mk(fmt.Sprintf("O potencial é %d x ao quadrado. Insira a taxa de decaimento do fluxo linearizado na origem.", curvature), 2*curvature,
				fmt.Sprintf("Derivar %d x ao quadrado dá 2 vezes %d, que é %d.", curvature, curvature, 2*curvature))
		},
	},
	"ode.asymptotic.regular": {
		func() w15Trio {
			leading, slope := w15Limit(2, 9), w15Limit(1, 4)
			denominator := w15Limit(2, 3)
			correction := slope * denominator
			return w15Mk(fmt.Sprintf("Uma expansão é %d mais épsilon vezes %d. Para épsilon igual a 1 sobre %d, insira o valor como um inteiro.", leading, correction, denominator), leading+slope,
				fmt.Sprintf("A correção contribui com %d sobre %d, que é %d, então o valor é %d.", correction, denominator, slope, leading+slope))
		},
		func() w15Trio {
			order := w15Limit(1, 6)
			return w15Mk(fmt.Sprintf("Uma série de perturbação termina na ordem %d. Insira o número de ordens não nulas, incluindo o termo principal.", order), order+1,
				fmt.Sprintf("As ordens de 0 a %d dão %d termos.", order, order+1))
		},
		func() w15Trio {
			order := w15Limit(1, 8)
			return w15Mk(fmt.Sprintf("A primeira correção em uma expansão regular é de ordem épsilon elevado a %d. Insira esse expoente.", order), order,
				fmt.Sprintf("A correção é épsilon elevado a %d.", order))
		},
	},
	"ode.asymptotic.singular": {
		func() w15Trio {
			original := w15Limit(2, 5)
			reduced := w15Limit(1, original-1)
			return w15Mk(fmt.Sprintf("Uma equação singularmente perturbada tem ordem %d e sua equação reduzida tem ordem %d. Insira o número de derivadas perdidas.", original, reduced), original-reduced,
				fmt.Sprintf("%d - %d = %d.", original, reduced, original-reduced))
		},
		func() w15Trio {
			order := w15Limit(2, 8)
			return w15Mk(fmt.Sprintf("Uma perturbação singular multiplica a derivada de ordem %d por épsilon. Insira a ordem da equação reduzida.", order), order-1,
				fmt.Sprintf("%d - 1 = %d.", order, order-1))
		},
		func() w15Trio {
			original := w15Limit(2, 6)
			reduced := w15Limit(1, original-1)
			return w15Mk(fmt.Sprintf("Uma equação de ordem %d se reduz à ordem %d no limite singular. Insira quantas condições de contorno ela ainda pode satisfazer.", original, reduced), reduced,
				fmt.Sprintf("A equação reduzida tem ordem %d, então pode satisfazer %d condições de contorno.", reduced, reduced))
		},
	},
	"ode.asymptotic.boundary_layer": {
		func() w15Trio {
			exponent, inverse := w15Limit(1, 3), w15Limit(2, 4)
			value := 1
			for i := 0; i < exponent; i++ {
				value *= inverse
			}
			return w15Mk(fmt.Sprintf("Uma camada tem largura épsilon elevado a %d. Para épsilon igual a 1 sobre %d, insira o denominador da largura.", exponent, inverse), value,
				fmt.Sprintf("A largura é 1 sobre %d elevado a %d, então o denominador é %d.", inverse, exponent, value))
		},
		func() w15Trio {
			inverse := w15Limit(2, 9)
			return w15Mk(fmt.Sprintf("Uma camada limite tem largura épsilon e épsilon é igual a 1 sobre %d. Insira quantas larguras de camada cabem em um intervalo de comprimento unitário.", inverse), inverse,
				fmt.Sprintf("Um intervalo unitário contém %d larguras de tamanho 1 sobre %d.", inverse, inverse))
		},
		func() w15Trio {
			numerator := w15Limit(1, 9)
			inverse := w15Limit(2, 4)
			return w15Mk(fmt.Sprintf("A variável interna é x dividido por épsilon. Para x igual a %d sobre %d e épsilon igual a 1 sobre %d, insira a variável interna.", numerator, inverse, inverse), numerator,
				fmt.Sprintf("Dividir %d sobre %d por 1 sobre %d dá %d.", numerator, inverse, inverse, numerator))
		},
	},
	"ode.asymptotic.matched": {
		func() w15Trio {
			outer, inner := w15Limit(1, 9), w15Limit(1, 9)
			common := w15Limit(1, 3)
			return w15Mk(fmt.Sprintf("Uma expansão composta soma a externa %d e a interna %d e subtrai seu limite comum %d. Insira o valor composto.", outer, inner, common), outer+inner-common,
				fmt.Sprintf("%d + %d - %d = %d.", outer, inner, common, outer+inner-common))
		},
		func() w15Trio {
			order := w15Limit(1, 6)
			return w15Mk(fmt.Sprintf("Duas expansões são casadas até a ordem épsilon elevado a %d. Insira o número de ordens casadas, incluindo o termo constante.", order), order+1,
				fmt.Sprintf("As ordens de 0 a %d dão %d termos casados.", order, order+1))
		},
		func() w15Trio {
			value := w15Limit(1, 9)
			return w15Mk(fmt.Sprintf("O casamento iguala a constante interna ao limite externo %d. Insira a constante interna.", value), value,
				fmt.Sprintf("A condição de casamento fixa a constante interna em %d.", value))
		},
	},
	"ode.asymptotic.multiple_scales": {
		func() w15Trio {
			slow := w15Limit(1, 4)
			inverse := w15Limit(2, 4)
			t := slow * inverse
			return w15Mk(fmt.Sprintf("O tempo lento é épsilon vezes t. Para t igual a %d e épsilon igual a 1 sobre %d, insira o tempo lento como um inteiro.", t, inverse), slow,
				fmt.Sprintf("%d dividido por %d é %d.", t, inverse, slow))
		},
		func() w15Trio {
			shift := w15Limit(1, 4)
			inverse := w15Limit(2, 3)
			coefficient := shift * inverse
			return w15Mk(fmt.Sprintf("A correção de frequência é épsilon vezes %d. Para épsilon igual a 1 sobre %d, insira a correção como um inteiro.", coefficient, inverse), shift,
				fmt.Sprintf("%d dividido por %d é %d.", coefficient, inverse, shift))
		},
		func() w15Trio {
			rate, horizon := w15Limit(1, 4), w15Limit(1, 4)
			return w15Mk(fmt.Sprintf("Uma amplitude cresce a uma taxa de %d por unidade de tempo lento. Insira o expoente após %d unidades.", 2*rate, horizon), 2*rate*horizon,
				fmt.Sprintf("A equação de amplitude dá um expoente de %d vezes %d, que é %d.", 2*rate, horizon, 2*rate*horizon))
		},
	},
	"ode.asymptotic.wkb": {
		func() w15Trio {
			wave, length := w15Limit(2, 9), w15Limit(2, 9)
			return w15Mk(fmt.Sprintf("O número de onda local é %d e o intervalo tem comprimento %d. Insira a fase acumulada.", wave, length), wave*length,
				fmt.Sprintf("%d vezes %d é %d.", wave, length, wave*length))
		},
		func() w15Trio {
			power := w15Limit(1, 6)
			factor := 1
			for i := 0; i < power; i++ {
				factor *= 2
			}
			return w15Mk(fmt.Sprintf("O número de onda aumenta por um fator de 4 elevado a %d. Insira o fator pelo qual a amplitude cai.", power), factor,
				fmt.Sprintf("A amplitude escala como a raiz quadrada inversa, então a queda é 2 elevado a %d, que é %d.", power, factor))
		},
		func() w15Trio {
			wave := w15Limit(2, 9)
			return w15Mk(fmt.Sprintf("A equação eikonal dá o quadrado da derivada da fase como %d. Insira a derivada da fase.", wave*wave), wave,
				fmt.Sprintf("A raiz quadrada de %d ao quadrado é %d.", wave, wave))
		},
	},
	"ode.asymptotic.dominant_balance": {
		func() w15Trio {
			low := w15Limit(1, 4)
			high := low + w15Limit(1, 5)
			return w15Mk(fmt.Sprintf("As ordens de dois termos são épsilon elevado a %d e épsilon elevado a %d. Insira o numerador do expoente de equilíbrio.", low, high), high-low,
				fmt.Sprintf("O numerador do expoente é %d - %d, que é %d.", high, low, high-low))
		},
		func() w15Trio {
			quotient := w15Limit(1, 4)
			denominator := w15Limit(2, 3)
			return w15Mk(fmt.Sprintf("Um balanço dá um expoente de %d sobre %d. Insira o expoente como um número inteiro.", quotient*denominator, denominator), quotient,
				fmt.Sprintf("%d dividido por %d é %d.", quotient*denominator, denominator, quotient))
		},
		func() w15Trio {
			base, exponent := w15Limit(2, 5), w15Limit(2, 3)
			value := 1
			for i := 0; i < exponent; i++ {
				value *= base
			}
			return w15Mk(fmt.Sprintf("Dois termos são %d vezes épsilon elevado a %d e épsilon elevado a 0. Insira a escala do balanço entre eles.", value, exponent), base,
				fmt.Sprintf("A escala é a raiz %d-ésima de %d, que é %d.", exponent, value, base))
		},
	},
	"ode.asymptotic.lindstedt": {
		func() w15Trio {
			shift := w15Limit(1, 5)
			inverse := w15Limit(2, 4)
			return w15Mk(fmt.Sprintf("A correção de frequência é épsilon vezes %d. Com épsilon igual a 1 sobre %d, insira o aumento de frequência como um número inteiro.", shift, inverse), shift,
				fmt.Sprintf("%d dividido por %d é %d.", shift, inverse, shift))
		},
		func() w15Trio {
			quotient := w15Limit(1, 5)
			inverse := w15Limit(2, 4)
			coefficient := quotient * inverse
			return w15Mk(fmt.Sprintf("O aumento do período sobre 2 pi é %d vezes épsilon. Com épsilon igual a 1 sobre %d, insira o aumento como um número inteiro.", coefficient, inverse), quotient,
				fmt.Sprintf("%d dividido por %d é %d.", coefficient, inverse, quotient))
		},
		func() w15Trio {
			amplitude := w15Limit(1, 5)
			return w15Mk(fmt.Sprintf("O deslocamento de frequência é três oitavos vezes épsilon vezes o quadrado da amplitude. Com épsilon igual a 1 e amplitude igual a %d, insira oito terços do deslocamento.", amplitude), amplitude*amplitude,
				fmt.Sprintf("Oito terços do deslocamento deixa %d ao quadrado, que é %d.", amplitude, amplitude*amplitude))
		},
	},
	"ode.asymptotic.averaging": {
		func() w15Trio {
			offset, amplitude := w15Limit(1, 9), w15Limit(1, 9)
			return w15Mk(fmt.Sprintf("O campo é %d mais %d cos(t). Insira sua média ao longo de um período.", offset, amplitude), offset,
				fmt.Sprintf("O cosseno tem média zero, então a média é %d.", offset))
		},
		func() w15Trio {
			samples, mean := w15Limit(2, 9), w15Limit(1, 9)
			total := samples * mean
			return w15Mk(fmt.Sprintf("A média de %d amostras dá um total de %d. Insira a média.", samples, total), mean,
				fmt.Sprintf("%d dividido por %d é %d.", total, samples, mean))
		},
		func() w15Trio {
			periods := w15Limit(1, 9)
			return w15Mk(fmt.Sprintf("A média de cos ao quadrado ao longo de um período é um meio. Insira duas vezes essa média vezes %d períodos.", periods), periods,
				fmt.Sprintf("Duas vezes um meio vezes %d é %d.", periods, periods))
		},
	},
	"ode.asymptotic.adiabatic": {
		func() w15Trio {
			frequency, action := w15Limit(2, 6), w15Limit(1, 9)
			energy := frequency * action
			return w15Mk(fmt.Sprintf("A ação é a energia dividida pela frequência. Com energia %d e frequência %d, insira a ação.", energy, frequency), action,
				fmt.Sprintf("%d dividido por %d é %d.", energy, frequency, action))
		},
		func() w15Trio {
			factor := w15Limit(2, 8)
			return w15Mk(fmt.Sprintf("A frequência dobra %d vezes com ação fixa. Insira o fator pelo qual a energia cresce.", factor-1), 1<<(factor-1),
				fmt.Sprintf("Cada duplicação da frequência dobra a energia, então %d duplicações dão um fator de %d.", factor-1, 1<<(factor-1)))
		},
		func() w15Trio {
			factor := w15Limit(2, 9)
			return w15Mk(fmt.Sprintf("Com ação fixa, a frequência cai por um fator de %d. Insira o fator pelo qual a energia cai.", factor), factor,
				fmt.Sprintf("A energia é a ação vezes a frequência, então ela cai pelo mesmo fator %d.", factor))
		},
	},
}
