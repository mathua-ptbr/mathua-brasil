package optimization

import (
	"fmt"

	"github.com/chuma-beep/mathua/internal/generator"
)

// Wave 12 extends the optimization domain to one hundred concepts. Every
// family computes an integer from drawn parameters, so the numeric grader can
// check it and a feed can offer twenty distinct instances of each ordinal.
type trio struct {
	question    string
	answer      int
	explanation string
}

func mk(question string, answer int, explanation string) trio {
	return trio{question: question, answer: answer, explanation: explanation}
}

// w12Gen adapts three family functions to the generator interface.
type w12Gen struct {
	families [3]func() trio
}

func (g *w12Gen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ordinal(ctx)
	out := g.families[kp-1]()
	return at(kp, out.question, out.answer, out.explanation)
}

var wave12Families = map[string][3]func() trio{
	// -----------------------------------------------------------------------
	// Interior point methods and conic optimization
	// -----------------------------------------------------------------------
	"optim.central_path": {
		func() trio {
			mu := limit(1, 40)
			return mk(fmt.Sprintf("Minimize x sujeito a x ≥ 1 com a barreira -%d log(x - 1). Insira o ponto central x.", mu), 1+mu,
				fmt.Sprintf("A estacionariedade dá 1 - %d/(x - 1) = 0, então x - 1 = %d e x = %d.", mu, mu, 1+mu))
		},
		func() trio {
			x, y := limit(2, 12), limit(1, 9)
			return mk(fmt.Sprintf("No caminho central o multiplicador e a distância até a fronteira satisfazem λ(x - 1) = μ. Em x = %d e λ = %d, insira μ.", x, y), y*(x-1),
				fmt.Sprintf("μ = %d·%d = %d.", y, x-1, y*(x-1)))
		},
		func() trio {
			mu, tol := limit(8, 64), limit(1, 3)
			steps, value := 0, mu
			for value > tol {
				value /= 2
				steps++
			}
			return mk(fmt.Sprintf("Um método de seguimento de caminho divide o parâmetro de barreira por dois a partir de %d até que ele seja no máximo %d. Insira o número de divisões por dois.", mu, tol), steps,
				fmt.Sprintf("%d dividido por dois %d vezes atinge pela primeira vez %d ou menos.", mu, steps, tol))
		},
	},
	"optim.path_following": {
		func() trio {
			mu, sigma := limit(10, 60), limit(1, 5)
			return mk(fmt.Sprintf("Um passo de seguimento de caminho reduz o parâmetro de barreira de %d pelo fator %d. Insira o novo parâmetro de barreira, usando divisão inteira.", mu, sigma), mu/sigma,
				fmt.Sprintf("%d / %d = %d.", mu, sigma, mu/sigma))
		},
		func() trio {
			sigma, mu := limit(1, 4), 5*limit(2, 12)
			return mk(fmt.Sprintf("Um passo preditor-corretor prevê uma diminuição de σμ com σ = %d e μ = %d. Insira essa diminuição.", sigma, mu), sigma*mu,
				fmt.Sprintf("A diminuição é %d·%d = %d.", sigma, mu, sigma*mu))
		},
		func() trio {
			x, s := limit(2, 9), limit(1, 8)
			return mk(fmt.Sprintf("Um resíduo de centralidade é x s - μ. Em x = %d e s = %d com μ = 1, insira o resíduo.", x, s), x*s-1,
				fmt.Sprintf("%d·%d - 1 = %d.", x, s, x*s-1))
		},
	},
	"optim.primal_dual_interior": {
		func() trio {
			a, x, b := limit(2, 9), limit(1, 8), limit(1, 40)
			return mk(fmt.Sprintf("Um resíduo primal é a x - b. Com a = %d, x = %d e b = %d, insira-o.", a, x, b), a*x-b,
				fmt.Sprintf("%d·%d - %d = %d.", a, x, b, a*x-b))
		},
		func() trio {
			x, s := limit(1, 9), limit(1, 9)
			return mk(fmt.Sprintf("Um produto de complementaridade é x s. Em x = %d e s = %d, insira-o.", x, s), x*s,
				fmt.Sprintf("O produto é %d·%d = %d, e o método o leva a zero.", x, s, x*s))
		},
		func() trio {
			dx, x, ds, s := limit(1, 4), limit(4, 9), limit(1, 4), limit(4, 9)
			bound := minInt(x/dx, s/ds)
			return mk(fmt.Sprintf("Um passo deve manter dx·t ≤ x e ds·t ≤ s. Com dx = %d, x = %d, ds = %d e s = %d, insira o maior inteiro t, usando divisão inteira.", dx, x, ds, s), bound,
				fmt.Sprintf("Os limites são %d/%d = %d e %d/%d = %d, então o maior passo inteiro é %d.", x, dx, x/dx, s, ds, s/ds, bound))
		},
	},
	"optim.newton_system": {
		func() trio {
			a, b := limit(2, 9), limit(2, 30)
			return mk(fmt.Sprintf("Resolva %d x = %d para o sistema de Newton. Insira x, usando divisão inteira.", a, b), b/a,
				fmt.Sprintf("x = %d / %d = %d.", b, a, b/a))
		},
		func() trio {
			h, g := limit(2, 9), limit(1, 20)
			return mk(fmt.Sprintf("Um passo de Newton resolve h s = -g. Com h = %d e g = %d, insira o módulo do passo inteiro.", h, g), g/h,
				fmt.Sprintf("|s| = %d / %d = %d.", g, h, g/h))
		},
		func() trio {
			a, b, c, d := limit(1, 6), limit(1, 6), limit(1, 6), limit(1, 6)
			return mk(fmt.Sprintf("Um sistema dois por dois tem a matriz [[%d, %d], [%d, %d]]. Insira seu determinante.", a, b, c, d), a*d-b*c,
				fmt.Sprintf("O determinante é %d·%d - %d·%d = %d.", a, d, b, c, a*d-b*c))
		},
	},
	"optim.conic_program": {
		func() trio {
			x, c := limit(1, 12), limit(2, 9)
			return mk(fmt.Sprintf("Um programa cônico minimiza c x sobre o cone não negativo com c = %d. Em x = %d, insira o objetivo.", c, x), c*x,
				fmt.Sprintf("O valor é %d·%d = %d.", c, x, c*x))
		},
		func() trio {
			x, t := limit(0, 9), limit(0, 9)
			return mk(fmt.Sprintf("Um ponto deve satisfazer x ≥ 0. Em x = %d, insira sua folga de cone medida como x mais o deslocamento %d.", x, t), x+t,
				fmt.Sprintf("%d + %d = %d; um valor não negativo significa que o ponto está no cone.", x, t, x+t))
		},
		func() trio {
			a, y, c := limit(1, 5), limit(1, 6), limit(2, 9)
			return mk(fmt.Sprintf("A viabilidade dual exige que c - A y esteja no cone dual. Com uma coluna a = %d, y = %d e c = %d, insira c - a y.", a, y, c), c-a*y,
				fmt.Sprintf("%d - %d·%d = %d.", c, a, y, c-a*y))
		},
	},
	"optim.second_order_cone": {
		func() trio {
			tv, x := limit(3, 12), limit(0, 9)
			return mk(fmt.Sprintf("Um ponto (t, x) pertence ao cone de segunda ordem quando t² ≥ x². Para t = %d e x = %d, insira t² - x².", tv, x), tv*tv-x*x,
				fmt.Sprintf("%d² - %d² = %d; um valor não negativo coloca o ponto no cone.", tv, x, tv*tv-x*x))
		},
		func() trio {
			u, v := limit(1, 9), limit(1, 9)
			return mk(fmt.Sprintf("A desigualdade do cone é t ≥ sqrt(u² + v²). Para u = %d e v = %d, insira o menor inteiro t que a satisfaz.", u, v), ceilSqrt(u*u+v*v),
				fmt.Sprintf("sqrt(%d² + %d²) é no máximo %d, então o menor inteiro t é %d.", u, v, ceilSqrt(u*u+v*v), ceilSqrt(u*u+v*v)))
		},
		func() trio {
			s, t, x := limit(1, 5), limit(2, 9), limit(0, 5)
			return mk(fmt.Sprintf("Uma folga do cone é s(t - x) com s = %d, t = %d e x = %d. Insira-a.", s, t, x), s*(t-x),
				fmt.Sprintf("%d·(%d - %d) = %d.", s, t, x, s*(t-x)))
		},
	},
	"optim.semidefinite": {
		func() trio {
			a, b, c := limit(1, 9), limit(0, 9), limit(1, 9)
			return mk(fmt.Sprintf("Uma matriz simétrica dois por dois tem entradas %d na primeira diagonal, %d fora da diagonal e %d na segunda diagonal. Insira seu traço.", a, b, c), a+c,
				fmt.Sprintf("O traço é %d + %d = %d.", a, c, a+c))
		},
		func() trio {
			a, b, c := limit(1, 9), limit(0, 6), limit(1, 9)
			return mk(fmt.Sprintf("Uma matriz simétrica [[%d, %d], [%d, %d]] deve ser semidefinida positiva. Insira seu determinante.", a, b, b, c), a*c-b*b,
				fmt.Sprintf("O determinante é %d·%d - %d² = %d; um valor não negativo é necessário para a semidefinitude positiva.", a, c, b, a*c-b*b))
		},
		func() trio {
			a, b := limit(1, 9), limit(0, 6)
			return mk(fmt.Sprintf("Uma matriz simétrica dois por dois [[%d, %d], [%d, %d]] tem soma dos autovalores igual ao seu traço. Insira o maior autovalor quando o menor é zero.", a, b, b, a), a+a,
				fmt.Sprintf("O traço é %d + %d = %d, então o outro autovalor é %d.", a, a, 2*a, 2*a))
		},
	},
	"optim.dual_certificate": {
		func() trio {
			c, a, y := limit(2, 9), limit(1, 5), limit(1, 6)
			return mk(fmt.Sprintf("Um certificado dual verifica c - a y ≥ 0. Com c = %d, a = %d e y = %d, insira c - a y.", c, a, y), c-a*y,
				fmt.Sprintf("%d - %d·%d = %d.", c, a, y, c-a*y))
		},
		func() trio {
			b, y := limit(2, 20), limit(1, 9)
			return mk(fmt.Sprintf("Um objetivo dual é b y com b = %d e y = %d. Insira-o.", b, y), b*y,
				fmt.Sprintf("%d·%d = %d; o valor é um limite inferior.", b, y, b*y))
		},
		func() trio {
			p, d := limit(20, 60), limit(1, 15)
			return mk(fmt.Sprintf("Um candidato primal é %d e um certificado dual fornece %d. Insira a folga.", p, p-d), d,
				fmt.Sprintf("%d - %d = %d, que nenhum certificado pode tornar negativo.", p, p-d, d))
		},
	},
	"optim.infeasibility_certificate": {
		func() trio {
			a, y, b := limit(1, 6), limit(-6, 6), limit(1, 20)
			return mk(fmt.Sprintf("Um certificado de Farkas precisa de y A ≥ 0 e y b < 0. Com a = %d, y = %d e b = %d, insira y a.", a, y, b), y*a,
				fmt.Sprintf("%d·%d = %d; o certificado também precisa que y b = %d seja negativo.", y, a, y*a, y*b))
		},
		func() trio {
			y, b := limit(1, 9), limit(5, 30)
			return mk(fmt.Sprintf("Um certificado de inviabilidade tem y b = %d·%d. Insira seu módulo.", y, b), y*b,
				fmt.Sprintf("O módulo é %d·%d = %d.", y, b, y*b))
		},
		func() trio {
			a, y := limit(1, 5), limit(1, 8)
			return mk(fmt.Sprintf("Um certificado exige que o produto y a seja pelo menos zero com a = %d e y = %d. Insira y a.", a, y), y*a,
				fmt.Sprintf("%d·%d = %d, que é não negativo.", y, a, y*a))
		},
	},
	"optim.interior_convergence": {
		func() trio {
			start, tol := 2*limit(10, 40), limit(1, 4)
			value, steps := start, 0
			for value > tol {
				value /= 2
				steps++
			}
			return mk(fmt.Sprintf("Um método de ponto interior divide a medida de dualidade de %d até que ela seja no máximo %d. Insira o número de iterações.", start, tol), steps,
				fmt.Sprintf("Dividir %d pela metade atinge no máximo %d após %d iterações.", start, tol, steps))
		},
		func() trio {
			gap, factor := limit(30, 90), limit(2, 5)
			return mk(fmt.Sprintf("Um método reduz a folga de dualidade pelo fator %d por iteração. A partir de uma folga de %d, insira a folga após uma iteração, usando divisão inteira.", factor, gap), gap/factor,
				fmt.Sprintf("%d / %d = %d.", gap, factor, gap/factor))
		},
		func() trio {
			mu, sigma := limit(4, 20), limit(1, 3)
			return mk(fmt.Sprintf("Um passo define μ_new = σ μ com σ = %d e μ = %d. Insira a redução μ - μ_new.", sigma, mu), mu-sigma*mu,
				fmt.Sprintf("%d - %d·%d = %d.", mu, sigma, mu, mu-sigma*mu))
		},
	},
	// -----------------------------------------------------------------------
	// Stochastic optimization
	// -----------------------------------------------------------------------
	"optim.sgd": {
		func() trio {
			x, t, g := limit(1, 10), limit(1, 3), limit(1, 9)
			return mk(fmt.Sprintf("Dê um passo estocástico x_new = x - t g com x = %d, tamanho do passo %d e gradiente amostrado %d. Insira x_new.", x, t, g), x-t*g,
				fmt.Sprintf("%d - %d·%d = %d.", x, t, g, x-t*g))
		},
		func() trio {
			a, x := limit(2, 9), limit(1, 8)
			return mk(fmt.Sprintf("Para f(x) = a x² / 2 com a = %d, insira o gradiente em x = %d.", a, x), a*x,
				fmt.Sprintf("O gradiente é %d·%d = %d.", a, x, a*x))
		},
		func() trio {
			x, t, g := limit(2, 12), limit(1, 2), limit(1, 6)
			first := x - t*g
			second := first - t*g
			return mk(fmt.Sprintf("Aplique o mesmo passo x_new = x - %d·%d duas vezes a partir de x = %d. Insira o valor após dois passos.", t, g, x), second,
				fmt.Sprintf("Após um passo x = %d, e após o segundo x = %d.", first, second))
		},
	},
	"optim.mini_batch": {
		func() trio {
			g1, g2 := limit(1, 9), limit(1, 9)
			return mk(fmt.Sprintf("Um mini-lote de duas amostras tem gradientes %d e %d. Insira sua média, usando divisão inteira.", g1, g2), (g1+g2)/2,
				fmt.Sprintf("(%d + %d)/2 = %d.", g1, g2, (g1+g2)/2))
		},
		func() trio {
			n, batch := limit(20, 90), limit(2, 9)
			return mk(fmt.Sprintf("Um conjunto de dados tem %d amostras e o tamanho do lote é %d. Insira o número de lotes completos, usando divisão inteira.", n, batch), n/batch,
				fmt.Sprintf("%d / %d = %d lotes completos.", n, batch, n/batch))
		},
		func() trio {
			sigma, n := limit(2, 9), limit(2, 9)
			return mk(fmt.Sprintf("Um gradiente por amostra tem desvio padrão %d e o tamanho do lote é %d. Insira o desvio padrão do lote escalado por %d, usando divisão inteira.", sigma, n, n), sigma,
				fmt.Sprintf("O desvio do lote é %d/sqrt(%d), e a escala por sqrt(%d) retorna %d.", sigma, n, n, sigma))
		},
	},
	"optim.variance_reduction": {
		func() trio {
			v, n := limit(10, 60), limit(2, 9)
			return mk(fmt.Sprintf("Um estimador de gradiente tem variância %d. A média de %d amostras independentes a divide por %d. Insira a nova variância, usando divisão inteira.", v, n, n), v/n,
				fmt.Sprintf("%d / %d = %d.", v, n, v/n))
		},
		func() trio {
			g, c, e := limit(2, 9), limit(1, 6), limit(1, 4)
			return mk(fmt.Sprintf("Um estimador de variável de controle reporta g - c + e com g = %d, c = %d e e = %d. Insira a estimativa.", g, c, e), g-c+e,
				fmt.Sprintf("%d - %d + %d = %d.", g, c, e, g-c+e))
		},
		func() trio {
			sigma, rho := limit(4, 20), limit(1, 3)
			return mk(fmt.Sprintf("Uma variável de controle reduz a variância pelo fator %d. A partir da variância %d, insira a variância reduzida, usando divisão inteira.", rho, sigma), sigma/rho,
				fmt.Sprintf("%d / %d = %d.", sigma, rho, sigma/rho))
		},
	},
	"optim.momentum": {
		func() trio {
			v, beta, g := limit(1, 9), limit(1, 3), limit(1, 9)
			return mk(fmt.Sprintf("Uma atualização de momento é v_new = β v + g com β = %d, v = %d e g = %d. Insira v_new.", beta, v, g), beta*v+g,
				fmt.Sprintf("%d·%d + %d = %d.", beta, v, g, beta*v+g))
		},
		func() trio {
			x, t, v := limit(2, 12), limit(1, 3), limit(1, 8)
			return mk(fmt.Sprintf("Com velocidade de momento %d e tamanho de passo %d, um passo a partir de x = %d chega a x = %d - %d·%d. Insira o novo x.", v, t, x, x, t, v), x-t*v,
				fmt.Sprintf("%d - %d·%d = %d.", x, t, v, x-t*v))
		},
		func() trio {
			beta, g := limit(2, 4), limit(1, 9)
			return mk(fmt.Sprintf("A velocidade de estado estacionário com gradiente constante %d e β = %d é g/(1 - 1/β). Insira o valor inteiro quando β = %d.", g, beta, beta), g*beta/(beta-1),
				fmt.Sprintf("%d·%d/(%d - 1) = %d, usando divisão inteira.", g, beta, beta, g*beta/(beta-1)))
		},
	},
	"optim.adagrad": {
		func() trio {
			g1, g2 := limit(1, 9), limit(1, 9)
			return mk(fmt.Sprintf("O AdaGrad acumula gradientes ao quadrado. Após os gradientes %d e %d, insira a soma acumulada.", g1, g2), g1*g1+g2*g2,
				fmt.Sprintf("%d² + %d² = %d.", g1, g2, g1*g1+g2*g2))
		},
		func() trio {
			g := limit(2, 50)
			return mk(fmt.Sprintf("Um passo do AdaGrad usa taxa sqrt(G)/2 com G = %d. Insira o dobro da magnitude do passo no gradiente %d, usando divisão inteira.", g*g, g), g,
				fmt.Sprintf("O dobro do passo é 2·%d/sqrt(%d) = %d.", g, g*g, g))
		},
		func() trio {
			acc, g := limit(4, 25), limit(1, 9)
			return mk(fmt.Sprintf("Uma coordenada tem gradiente ao quadrado acumulado %d. Adicione o próximo gradiente ao quadrado %d² e insira a nova soma.", acc, g), acc+g*g,
				fmt.Sprintf("%d + %d = %d.", acc, g*g, acc+g*g))
		},
	},
	"optim.adam": {
		func() trio {
			m, g, beta := limit(1, 9), limit(1, 9), limit(1, 4)
			return mk(fmt.Sprintf("O primeiro momento do Adam atualiza como m_new = β m + (1 - β) g. Com β = %d em quartos, m = %d e g = %d, insira 4·m_new.", beta, m, g), beta*m+(4-beta)*g,
				fmt.Sprintf("4 m_new = %d·%d + (%d)·%d = %d.", beta, m, 4-beta, g, beta*m+(4-beta)*g))
		},
		func() trio {
			m, step := limit(2, 9), limit(1, 4)
			return mk(fmt.Sprintf("A correção de viés divide o primeiro momento %d por 1 - β^t com β = 1/2 e t = %d. Insira o valor corrigido, usando divisão inteira.", m, step), m*(1<<step)/((1<<step)-1),
				fmt.Sprintf("%d·%d/(%d - 1) = %d, usando divisão inteira.", m, 1<<step, 1<<step, m*(1<<step)/((1<<step)-1)))
		},
		func() trio {
			m, v := limit(1, 9), limit(1, 9)
			return mk(fmt.Sprintf("Uma atualização do Adam usa a razão m/sqrt(v). Com m = %d e v = %d, insira m escalado por sqrt(v), usando divisão inteira.", m, v), m,
				fmt.Sprintf("m/sqrt(%d) vezes sqrt(%d) retorna %d.", v, v, m))
		},
	},
	"optim.learning_rate_schedule": {
		func() trio {
			rate, decay, step := limit(4, 20), limit(1, 3), limit(1, 4)
			value := rate
			for i := 0; i < step; i++ {
				value /= (1 + decay)
			}
			return mk(fmt.Sprintf("Uma taxa de aprendizado começa em %d e é dividida por %d a cada passo durante %d passos. Insira a taxa após esses passos, usando divisão inteira.", rate, 1+decay, step), value,
				fmt.Sprintf("%d dividido por %d, %d vezes, deixa %d.", rate, 1+decay, step, value))
		},
		func() trio {
			base, step := limit(2, 9), limit(1, 5)
			return mk(fmt.Sprintf("Um cronograma define a taxa como base/(1 + passo) com base = %d e passo = %d. Insira a taxa, usando divisão inteira.", base, step), base/(1+step),
				fmt.Sprintf("%d / %d = %d.", base, 1+step, base/(1+step)))
		},
		func() trio {
			rate, factor := limit(6, 24), limit(2, 4)
			return mk(fmt.Sprintf("Um cronograma multiplica a taxa por 1/%d. A partir de %d, insira a redução, usando divisão inteira.", factor, rate), rate-rate/factor,
				fmt.Sprintf("%d - %d/%d = %d.", rate, rate, factor, rate-rate/factor))
		},
	},
	"optim.stochastic_noise": {
		func() trio {
			variance, n := limit(4, 36), limit(2, 9)
			return mk(fmt.Sprintf("Um gradiente tem variância %d e um lote faz a média de %d amostras. Insira a variância reduzida, usando divisão inteira.", variance, n), variance/n,
				fmt.Sprintf("A média de %d amostras divide a variância por %d: %d/%d = %d.", n, n, variance, n, variance/n))
		},
		func() trio {
			v1, v2 := limit(1, 20), limit(1, 20)
			return mk(fmt.Sprintf("Duas variâncias de ruído independentes são %d e %d. Insira a soma delas.", v1, v2), v1+v2,
				fmt.Sprintf("%d + %d = %d.", v1, v2, v1+v2))
		},
		func() trio {
			signal, noise := limit(4, 20), limit(1, 4)
			return mk(fmt.Sprintf("Um sinal de intensidade %d compete com ruído %d. Insira a razão sinal-ruído, usando divisão inteira.", signal, noise), signal/noise,
				fmt.Sprintf("%d / %d = %d.", signal, noise, signal/noise))
		},
	},
	"optim.sample_complexity": {
		func() trio {
			sigma, eps := limit(4, 20), limit(1, 4)
			return mk(fmt.Sprintf("Um limite amostral é σ²/ε² com σ = %d e ε = %d. Insira-o.", sigma, eps), (sigma*sigma)/(eps*eps),
				fmt.Sprintf("%d²/%d² = %d.", sigma, eps, (sigma*sigma)/(eps*eps)))
		},
		func() trio {
			delta := limit(2, 30)
			return mk(fmt.Sprintf("Um limite precisa de 1/δ² amostras com δ = 1/%d. Insira esse número.", delta), delta*delta,
				fmt.Sprintf("1/(1/%d)² = %d² = %d.", delta, delta, delta*delta))
		},
		func() trio {
			s1, s2 := limit(10, 40), limit(1, 9)
			return mk(fmt.Sprintf("Um estimador precisa de %d amostras e outro precisa de %d. Insira quantas a mais o primeiro precisa.", s1, s2), s1-s2,
				fmt.Sprintf("%d - %d = %d.", s1, s2, s1-s2))
		},
	},
	"optim.online_gradient": {
		func() trio {
			x, g, t := limit(1, 9), limit(1, 9), limit(1, 4)
			return mk(fmt.Sprintf("Uma atualização online é x_new = x - g/t com x = %d, g = %d e t = %d. Insira x_new, usando divisão inteira.", x, g, t), x-g/t,
				fmt.Sprintf("%d - %d/%d = %d.", x, g, t, x-g/t))
		},
		func() trio {
			losses := []int{limit(1, 5), limit(1, 5), limit(1, 5)}
			return mk(fmt.Sprintf("Três rodadas online incorrem em perdas %d, %d e %d. Insira a perda acumulada.", losses[0], losses[1], losses[2]), losses[0]+losses[1]+losses[2],
				fmt.Sprintf("%d + %d + %d = %d.", losses[0], losses[1], losses[2], losses[0]+losses[1]+losses[2]))
		},
		func() trio {
			rounds, total := limit(2, 6), limit(1, 5)
			return mk(fmt.Sprintf("Um limite de arrependimento é sqrt(T) = %d após T = %d rodadas, e o arrependimento observado é %d. Insira a folga.", rounds, rounds*rounds, total), rounds-total,
				fmt.Sprintf("O limite %d menos o arrependimento %d deixa %d.", rounds, total, rounds-total))
		},
	},
}

// ceilSqrt returns the smallest integer whose square is at least v.
func ceilSqrt(v int) int {
	n := 0
	for n*n < v {
		n++
	}
	return n
}

// registerWave12 adds the fifty Wave 12 concepts. Each concept is one generator
// backed by its three per-ordinal family functions.
func registerWave12(reg *generator.Registry) {
	for id, families := range wave12Families {
		reg.Register(id, &w12Gen{families: families})
	}
	for id, families := range wave12FamiliesB {
		reg.Register(id, &w12Gen{families: families})
	}
	for id, families := range wave12FamiliesC {
		reg.Register(id, &w12Gen{families: families})
	}
}
