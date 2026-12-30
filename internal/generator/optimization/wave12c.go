package optimization

import "fmt"

var wave12FamiliesC = map[string][3]func() trio{
	// -----------------------------------------------------------------------
	// Structured optimization
	// -----------------------------------------------------------------------
	"optim.least_squares": {
		func() trio {
			a, k := limit(2, 9), limit(1, 9)
			return mk(fmt.Sprintf("Um problema de mínimos quadrados escalar minimiza (a x - b)² com a = %d e b = %d. Informe sua solução, usando divisão inteira.", a, a*k), k,
				fmt.Sprintf("A equação normal dá a x = b, então x = %d/%d = %d.", a*k, a, k))
		},
		func() trio {
			a, x, b := limit(2, 6), limit(1, 8), limit(1, 30)
			return mk(fmt.Sprintf("Um ajuste usa a = %d, x = %d e b = %d. Informe o resíduo b - a x.", a, x, b), b-a*x,
				fmt.Sprintf("%d - %d·%d = %d.", b, a, x, b-a*x))
		},
		func() trio {
			a, x, b := limit(1, 4), limit(1, 5), limit(1, 9)
			r := b - a*x
			return mk(fmt.Sprintf("Um objetivo de mínimos quadrados é o resíduo ao quadrado. Com a = %d, x = %d e b = %d, informe o resíduo ao quadrado.", a, x, b), r*r,
				fmt.Sprintf("O resíduo é %d, então seu quadrado é %d.", r, r*r))
		},
	},
	"optim.regularized_least_squares": {
		func() trio {
			a, lam, k := limit(2, 6), limit(1, 4), limit(1, 8)
			return mk(fmt.Sprintf("Um problema de ridge minimiza (a x - b)² + λ x² com a = %d, λ = %d e b = %d. Informe sua solução, usando divisão inteira.", a, lam, (a+lam)*k), k,
				fmt.Sprintf("A equação normal dá (a + λ) x = b, então x = %d/%d = %d.", (a+lam)*k, a+lam, k))
		},
		func() trio {
			lam, x := limit(1, 6), limit(1, 9)
			return mk(fmt.Sprintf("Uma penalidade de ridge é λ x² com λ = %d e x = %d. Informe a penalidade.", lam, x), lam*x*x,
				fmt.Sprintf("%d·%d² = %d.", lam, x, lam*x*x))
		},
		func() trio {
			a, x, b, lam := limit(1, 4), limit(1, 6), limit(1, 9), limit(1, 3)
			r := b - a*x
			return mk(fmt.Sprintf("Um objetivo de ridge é (a x - b)² + λ x² com a = %d, x = %d, b = %d e λ = %d. Informe seu valor.", a, x, b, lam), r*r+lam*x*x,
				fmt.Sprintf("O resíduo ao quadrado é %d e a penalidade é %d, então o total é %d.", r*r, lam*x*x, r*r+lam*x*x))
		},
	},
	"optim.lasso": {
		func() trio {
			z, lam := limit(-9, 9), limit(1, 4)
			answer := 0
			if z > lam {
				answer = z - lam
			} else if z < -lam {
				answer = z + lam
			}
			return mk(fmt.Sprintf("Um limiar suave de lasso encolhe z = %d em direção a zero por λ = %d. Informe o valor limiarizado.", z, lam), answer,
				fmt.Sprintf("O resultado é sinal(z)·max(|z| - λ, 0), que aqui é %d.", answer))
		},
		func() trio {
			lam, x := limit(1, 5), limit(1, 9)
			return mk(fmt.Sprintf("Uma penalidade de lasso é λ|x| com λ = %d e x = %d. Informe a penalidade.", lam, x), lam*x,
				fmt.Sprintf("%d·%d = %d.", lam, x, lam*x))
		},
		func() trio {
			z, x, lam := limit(-8, 8), limit(-8, 8), limit(1, 3)
			answer := (x-z)*(x-z) + lam*absInt(x)
			return mk(fmt.Sprintf("Um objetivo de lasso é (x - z)² + λ|x| com z = %d, x = %d e λ = %d. Informe seu valor.", z, x, lam), answer,
				fmt.Sprintf("A diferença ao quadrado é %d e a penalidade é %d, então o total é %d.", (x-z)*(x-z), lam*absInt(x), answer))
		},
	},
	"optim.proximal_operator": {
		func() trio {
			v, lam := limit(1, 9), limit(1, 3)
			return mk(fmt.Sprintf("O operador proximal de f(x) = x²/2 é v/(1 + λ). Com v = %d e λ = %d, informe o resultado, usando divisão inteira.", v, lam), v/(1+lam),
				fmt.Sprintf("%d/%d = %d.", v, 1+lam, v/(1+lam)))
		},
		func() trio {
			v, lam := limit(-9, 9), limit(1, 4)
			answer := 0
			if v > lam {
				answer = v - lam
			} else if v < -lam {
				answer = v + lam
			}
			return mk(fmt.Sprintf("O operador proximal de λ|x| é o limiar suave. Com v = %d e λ = %d, informe o resultado.", v, lam), answer,
				fmt.Sprintf("O limiar suave dá %d.", answer))
		},
		func() trio {
			v, lam := limit(2, 12), limit(1, 4)
			prox := v / (1 + lam)
			return mk(fmt.Sprintf("Um passo proximal move v = %d para %d. Informe a distância percorrida.", v, prox), v-prox,
				fmt.Sprintf("%d - %d = %d.", v, prox, v-prox))
		},
	},
	"optim.proximal_gradient": {
		func() trio {
			x, t, g := limit(1, 9), limit(1, 2), limit(1, 6)
			grad := x - t*g
			return mk(fmt.Sprintf("Um passo de gradiente proximal primeiro toma x - t g com x = %d, t = %d e g = %d. Informe o valor intermediário.", x, t, g), grad,
				fmt.Sprintf("%d - %d·%d = %d.", x, t, g, grad))
		},
		func() trio {
			x, t, g, lam := limit(2, 12), limit(1, 2), limit(1, 5), limit(1, 2)
			grad := x - t*g
			answer := 0
			if grad > lam {
				answer = grad - lam
			} else if grad < -lam {
				answer = grad + lam
			}
			return mk(fmt.Sprintf("Um passo de gradiente proximal toma x - t g e então aplica o limiar suave por λ. Com x = %d, t = %d, g = %d e λ = %d, informe o resultado.", x, t, g, lam), answer,
				fmt.Sprintf("O passo de gradiente dá %d, e o limiar suave dá %d.", grad, answer))
		},
		func() trio {
			x, t, g := limit(2, 10), limit(1, 2), limit(1, 6)
			return mk(fmt.Sprintf("Um passo de gradiente move x = %d para x - t g com t = %d e g = %d. Informe a distância percorrida.", x, t, g), t*g,
				fmt.Sprintf("O deslocamento é %d·%d = %d.", t, g, t*g))
		},
	},
	"optim.soft_threshold": {
		func() trio {
			z, lam := limit(-9, 9), limit(1, 5)
			answer := 0
			if z > lam {
				answer = z - lam
			} else if z < -lam {
				answer = z + lam
			}
			return mk(fmt.Sprintf("Aplique o limiar suave a z = %d com λ = %d. Informe o resultado.", z, lam), answer,
				fmt.Sprintf("O resultado é sinal(z)·max(|z| - λ, 0), que aqui é %d.", answer))
		},
		func() trio {
			z, lam := limit(1, 9), limit(1, 6)
			return mk(fmt.Sprintf("Um limiar suave encolhe z = %d em λ = %d. Informe a quantidade removida.", z, lam), lam,
				fmt.Sprintf("O valor cai em λ = %d enquanto permanece positivo.", lam))
		},
		func() trio {
			z, lam := limit(2, 40), limit(1, 3)
			return mk(fmt.Sprintf("Um limiar suave é aplicado a ambas as componentes de (%d, %d) com λ = %d. Informe a soma dos resultados.", z, z, lam), 2*(z-lam),
				fmt.Sprintf("Cada componente se torna %d, então a soma é %d.", z-lam, 2*(z-lam)))
		},
	},
	"optim.orthogonal_projection": {
		func() trio {
			x, low, high := limit(-6, 6), limit(0, 3), limit(7, 12)
			return mk(fmt.Sprintf("Projete x = %d em [%d, %d]. Informe o valor projetado.", x, low, high), minInt(maxInt(x, low), high),
				fmt.Sprintf("O truncamento ao intervalo dá %d.", minInt(maxInt(x, low), high)))
		},
		func() trio {
			x, high := limit(15, 25), limit(4, 10)
			return mk(fmt.Sprintf("Projete x = %d em (-infinito, %d]. Informe a distância percorrida.", x, high), x-high,
				fmt.Sprintf("%d - %d = %d.", x, high, x-high))
		},
		func() trio {
			a, b, x, y := limit(1, 4), limit(1, 4), limit(1, 6), limit(1, 6)
			limitValue := a*x + b*y - limit(1, 9)
			return mk(fmt.Sprintf("Um semiespaço é a x + b y ≤ %d. Em (%d, %d) com a = %d e b = %d, informe a violação da fronteira a x + b y - %d.", limitValue, x, y, a, b, limitValue), a*x+b*y-limitValue,
				fmt.Sprintf("%d + %d - %d = %d; um valor positivo deve ser projetado para fora.", a*x, b*y, limitValue, a*x+b*y-limitValue))
		},
	},
	"optim.quadratic_program": {
		func() trio {
			a, k := limit(2, 9), limit(1, 9)
			return mk(fmt.Sprintf("Minimize (a/2)x² + b x com a = %d e b = %d. Informe o minimizador irrestrito, usando divisão inteira.", a, a*k), -k,
				fmt.Sprintf("O gradiente a x + b se anula em x = -%d/%d = %d.", a*k, a, -k))
		},
		func() trio {
			a, x, b := limit(2, 9), limit(1, 9), limit(1, 20)
			return mk(fmt.Sprintf("Um problema quadrático tem resíduo de estacionariedade a x + b com a = %d, x = %d e b = %d. Informe-o.", a, x, b), a*x+b,
				fmt.Sprintf("%d·%d + %d = %d.", a, x, b, a*x+b))
		},
		func() trio {
			a, x, b := limit(2, 6), limit(1, 8), limit(1, 12)
			value := (a*x*x)/2 + b*x
			return mk(fmt.Sprintf("Um objetivo quadrático é (a/2)x² + b x com a = %d, x = %d e b = %d. Informe seu valor, usando divisão inteira.", a, x, b), value,
				fmt.Sprintf("(%d·%d²)/2 + %d·%d = %d.", a, x, b, x, value))
		},
	},
	"optim.trust_region_global": {
		func() trio {
			a, k, delta := limit(2, 9), limit(-6, 6), limit(1, 5)
			answer := minInt(maxInt(-k, -delta), delta)
			return mk(fmt.Sprintf("Minimize (%d/2)x² + %d x sobre |x| ≤ %d. Informe x.", a, a*k, delta), answer,
				fmt.Sprintf("O minimizador irrestrito é %d, e a bola mantém %d.", -k, answer))
		},
		func() trio {
			actual, predicted := limit(1, 9), limit(1, 9)
			ratio := actual * 4 / predicted
			return mk(fmt.Sprintf("A razão da região de confiança é real/previsto com real = %d e previsto = %d. Informe-a multiplicada por 4, usando divisão inteira.", actual, predicted), ratio,
				fmt.Sprintf("4·%d/%d = %d.", actual, predicted, ratio))
		},
		func() trio {
			radius, factor := limit(2, 8), limit(2, 4)
			return mk(fmt.Sprintf("Um passo rejeitado encolhe o raio de %d pelo fator %d. Informe o novo raio.", radius, factor), radius/factor,
				fmt.Sprintf("%d / %d = %d.", radius, factor, radius/factor))
		},
	},
	"optim.nonsmooth_optimality": {
		func() trio {
			c := limit(2, 40)
			return mk(fmt.Sprintf("Para f(x) = %d|x| o subdiferencial em x = 0 é [-%d, %d]. Informe o número de inteiros nesse intervalo.", c, c, c), 2*c+1,
				fmt.Sprintf("Os inteiros de -%d a %d são %d.", c, c, 2*c+1))
		},
		func() trio {
			c := limit(2, 40)
			return mk(fmt.Sprintf("Para f(x) = %d|x - a| o subdiferencial no ponto anguloso é [-%d, %d]. Informe a largura desse intervalo.", c, c, c), 2*c,
				fmt.Sprintf("%d - (-%d) = %d.", c, c, 2*c))
		},
		func() trio {
			a, c := limit(1, 6), limit(1, 6)
			upper := c + 1
			return mk(fmt.Sprintf("Para f(x) = |x - %d| + %d x o subdiferencial no ponto anguloso é [%d, %d]. Informe seu maior elemento.", a, c, c-1, c+1), upper,
				fmt.Sprintf("O maior elemento é %d.", upper))
		},
	},
}
