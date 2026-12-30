package optimization

import (
	"fmt"

	"github.com/chuma-beep/mathua/internal/generator"
)

// This file covers unconstrained optimization. Every answer is an integer
// because the numeric grading type compares a parsed number, and every family
// draws at least three parameters so a feed can offer twenty distinct
// instances of the same ordinal.

// ---------------------------------------------------------------------------
// The Hessian matrix
// ---------------------------------------------------------------------------

type hessianGen struct{}

func (g *hessianGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ordinal(ctx)
	switch kp {
	case 1:
		a, b, c := limit(2, 9), limit(1, 6), limit(2, 9)
		return at(kp, fmt.Sprintf("Para f(x, y) = %d x^2 + %d x y + %d y^2, some as duas entradas diagonais do hessiano. (digite um número)", a, b, c), 2*a+2*c,
			fmt.Sprintf("As entradas diagonais são 2·%d = %d e 2·%d = %d, então a soma é %d.", a, 2*a, c, 2*c, 2*a+2*c))
	case 2:
		a, b, c := limit(2, 9), limit(1, 6), limit(2, 9)
		return at(kp, fmt.Sprintf("Para f(x, y) = %d x^2 + %d x y + %d y^2, o hessiano é constante. Digite seu determinante.", a, b, c), 4*a*c-b*b,
			fmt.Sprintf("O hessiano é [[%d, %d], [%d, %d]], então seu determinante é 4·%d·%d - %d² = %d.", 2*a, b, b, 2*c, a, c, b, 4*a*c-b*b))
	default:
		a, b, c := limit(2, 7), limit(1, 5), limit(2, 7)
		return at(kp, fmt.Sprintf("Para f(x, y) = %d x^2 + %d x y + %d y^2 o determinante do hessiano é 4ac - b². Digite ac - b².", a, b, c), a*c-b*b,
			fmt.Sprintf("ac - b² = %d·%d - %d² = %d. Um valor positivo significa que o hessiano é positivo definido.", a, c, b, a*c-b*b))
	}
}

// ---------------------------------------------------------------------------
// A gradient descent step
// ---------------------------------------------------------------------------

type gradientStepGen struct{}

func (g *gradientStepGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ordinal(ctx)
	switch kp {
	case 1:
		a, b, x, t := limit(2, 9), limit(1, 12), limit(1, 9), limit(1, 3)
		next := x - t*(a*x+b)
		return at(kp, fmt.Sprintf("Para f'(x) = %d x + %d, dê um passo a partir de x = %d com tamanho de passo %d: x_novo = x - %d f'(x). Digite x_novo.", a, b, x, t, t), next,
			fmt.Sprintf("O gradiente é %d·%d + %d = %d, então x_novo = %d - %d·%d = %d.", a, x, b, a*x+b, x, t, a*x+b, next))
	case 2:
		a, b, x, t := limit(2, 6), limit(1, 8), limit(1, 6), limit(1, 2)
		first := x - t*(a*x+b)
		second := first - t*(a*first+b)
		return at(kp, fmt.Sprintf("Repita o passo x_novo = x - %d(%d x + %d) duas vezes, começando em x = %d. Digite o valor após dois passos.", t, a, b, x), second,
			fmt.Sprintf("Após um passo x = %d. O próximo gradiente é %d, então x = %d - %d·%d = %d.", first, a*first+b, first, t, a*first+b, second))
	default:
		a, b, x := limit(2, 9), limit(1, 12), limit(1, 9)
		step := x - (a*x + b)
		return at(kp, fmt.Sprintf("Com f'(x) = %d x + %d e x = %d, toma-se o passo x - f'(x). Digite a distância com sinal percorrida, x - x_novo.", a, b, x), x-step,
			fmt.Sprintf("O gradiente é %d, então o deslocamento é %d. x - x_novo = %d - %d = %d.", a*x+b, a*x+b, x, step, a*x+b))
	}
}

// ---------------------------------------------------------------------------
// Step size and convergence
// ---------------------------------------------------------------------------

type stepSizeGen struct{}

func (g *stepSizeGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ordinal(ctx)
	switch kp {
	case 1:
		a, t, x := limit(2, 5), limit(1, 4), limit(2, 9)
		next := absInt(1-t*a) * x
		return at(kp, fmt.Sprintf("A descida do gradiente em f(x) = %d x^2 / 2 com passo %d multiplica a distância até zero por |1 - %d·%d|. Partindo de x = %d, informe a nova distância até zero.", a, t, t, a, x), next,
			fmt.Sprintf("O fator de contração é |1 - %d| = %d, então a distância se torna %d·%d = %d.", t*a, absInt(1-t*a), absInt(1-t*a), x, next))
	case 2:
		a, x := 2, 1<<limit(5, 24)
		steps := 0
		for v := x; v >= 2; v /= a {
			steps++
		}
		return at(kp, fmt.Sprintf("Com passo 1 em f(x) = x^2, a iterada se reduz à metade a cada passo. Partindo de x = %d, quantos passos até a distância até zero ficar abaixo de 2 pela primeira vez?", x), steps,
			fmt.Sprintf("Após k passos a distância é %d/2^k, que fica abaixo de 2 quando 2^k > %d, logo k = %d.", x, x/2, steps))
	default:
		a, t := limit(1, 5), limit(1, 5)
		return at(kp, fmt.Sprintf("Para f(x) = %d x^2 / 2 com passo %d, informe o fator de contração |1 - t a| como um inteiro.", a, t), absInt(1-t*a),
			fmt.Sprintf("O fator é |1 - %d·%d| = %d. Um fator menor que 1 contrai, um fator exatamente igual a 1 estagna e um fator maior diverge.", t, a, absInt(1-t*a)))
	}
}

// ---------------------------------------------------------------------------
// Newton's method for minimization
// ---------------------------------------------------------------------------

type newtonOptimGen struct{}

func (g *newtonOptimGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ordinal(ctx)
	switch kp {
	case 1:
		a, k, x := limit(2, 9), limit(1, 9), limit(1, 9)
		return at(kp, fmt.Sprintf("Para f(x) = %d x^2 / 2 + %d x, um passo de Newton a partir de x = %d chega ao minimizador. Informe esse minimizador.", a, a*k, x), x-k,
			fmt.Sprintf("O passo de Newton é -f'(x)/f''(x) = -(%d x + %d)/%d, que em x = %d vale -%d.", a, a*k, a, x, k))
	case 2:
		a, g := limit(2, 9), limit(1, 12)
		step := (a * g)
		return at(kp, fmt.Sprintf("Uma quadrática tem segunda derivada %d e gradiente %d no ponto atual. Informe o módulo do passo de Newton.", a, step), step/a,
			fmt.Sprintf("O módulo do passo de Newton é |gradiente| / f'' = %d / %d = %d.", step, a, step/a))
	default:
		a, x := limit(2, 9), limit(1, 9)
		grad := a * x
		return at(kp, fmt.Sprintf("Uma quadrática tem segunda derivada %d e gradiente %d em x = %d. Compare um passo de gradiente de tamanho 1 com um passo de Newton: informe o módulo do passo de gradiente dividido pelo módulo do passo de Newton.", a, grad, x), a,
			fmt.Sprintf("Newton se desloca %d/%d = %d enquanto o passo de gradiente se desloca %d, então o passo de gradiente é %d vezes maior.", grad, a, x, grad, a))
	}
}

// ---------------------------------------------------------------------------
// The BFGS update
// ---------------------------------------------------------------------------

type bfgsGen struct{}

func (g *bfgsGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ordinal(ctx)
	switch kp {
	case 1:
		s, y := limit(2, 9), limit(1, 6)
		return at(kp, fmt.Sprintf("Em uma dimensão, a atualização BFGS da inversa da Hessiana a partir de H = 1 com passo s = %d e variação de gradiente y = %d dá H_new = s / y. Informe H_new.", s*y, y), s,
			fmt.Sprintf("H_new = %d / %d = %d. A inversa da Hessiana é a razão entre o passo e a variação do gradiente.", s*y, y, s))
	case 2:
		a, b := limit(2, 9), limit(2, 9)
		return at(kp, fmt.Sprintf("Com B = diag(%d, %d) e passo s = (1, 1), a condição secante dá y = B s. Informe a soma das duas entradas de y.", a, b), a+b,
			fmt.Sprintf("B s = (%d, %d), então a soma é %d.", a, b, a+b))
	default:
		a, c, s1 := limit(2, 9), limit(2, 9), limit(1, 6)
		return at(kp, fmt.Sprintf("Com B = diag(%d, %d) e s = (%d, %d), informe a primeira entrada de B s.", a, c, s1, limit(1, 6)), a*s1,
			fmt.Sprintf("A primeira entrada de B s é %d·%d = %d.", a, s1, a*s1))
	}
}

// ---------------------------------------------------------------------------
// Coordinate descent
// ---------------------------------------------------------------------------

type coordinateDescentGen struct{}

func (g *coordinateDescentGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ordinal(ctx)
	switch kp {
	case 1:
		a, k, y := limit(1, 6), limit(1, 8), limit(1, 8)
		return at(kp, fmt.Sprintf("Para f(x, y) = %d x^2 + %d x y + y^2, fixe y = %d e minimize em relação a x. Informe o novo x.", a, 2*a*k, y), -k*y,
			fmt.Sprintf("A derivada em x é %d x + %d y, então x = -%d·%d / (2·%d) = %d.", 2*a, 2*a*k, 2*a*k, y, a, -k*y))
	case 2:
		a, b, c := limit(2, 9), limit(1, 6), limit(2, 9)
		x, y := limit(1, 9), limit(1, 9)
		px, py := 2*a*x+b*y, 2*c*y+b*x
		answer := py
		if absInt(px) > absInt(py) {
			answer = px
		}
		return at(kp, fmt.Sprintf("Para f(x, y) = %d x^2 + %d x y + %d y^2 em (%d, %d), a descida por coordenadas escolhe a coordenada com maior derivada parcial em módulo. Informe essa derivada parcial.", a, b, c, x, y), answer,
			fmt.Sprintf("As parciais são %d e %d, então o valor escolhido é %d.", px, py, answer))
	default:
		a, b, c := limit(2, 9), limit(1, 6), limit(2, 9)
		x, y := limit(1, 9), limit(1, 9)
		return at(kp, fmt.Sprintf("Para f(x, y) = %d x^2 + %d x y + %d y^2 em (%d, %d), informe a derivada parcial em x.", a, b, c, x, y), 2*a*x+b*y,
			fmt.Sprintf("A parcial em x é 2·%d·%d + %d·%d = %d.", a, x, b, y, 2*a*x+b*y))
	}
}

// ---------------------------------------------------------------------------
// Conjugate directions
// ---------------------------------------------------------------------------

type conjugateDirectionGen struct{}

func (g *conjugateDirectionGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ordinal(ctx)
	switch kp {
	case 1:
		a, c := limit(2, 9), limit(2, 9)
		p1, p2, q1, q2 := limit(1, 6), limit(1, 6), limit(1, 6), limit(1, 6)
		return at(kp, fmt.Sprintf("Com A = diag(%d, %d), p = (%d, %d) e q = (%d, %d), informe pᵀAq.", a, c, p1, p2, q1, q2), a*p1*q1+c*p2*q2,
			fmt.Sprintf("pᵀAq = %d·%d·%d + %d·%d·%d = %d. As direções são A-conjugadas exatamente quando essa quantidade é zero.", a, p1, q1, c, p2, q2, a*p1*q1+c*p2*q2))
	case 2:
		a, c, p2 := limit(2, 9), limit(2, 9), limit(1, 6)
		return at(kp, fmt.Sprintf("Com A = diag(%d, %d) e p = (1, %d), uma direção q = (-%d·%d, %d) é A-conjugada a p. Informe a primeira entrada de q.", a, c, p2, c, p2, a), -c*p2,
			fmt.Sprintf("A A-conjugação exige %d·1·q1 + %d·%d·%d = 0, então q1 = -%d·%d = %d.", a, c, p2, a, c, p2, -c*p2))
	default:
		n, k := limit(3, 9), limit(1, 3)
		return at(kp, fmt.Sprintf("Um método de direções conjugadas roda em R^%d. Após %d passos exatos em uma quadrática, informe a dimensão do complemento A-ortogonal restante.", n, k), n-k,
			fmt.Sprintf("Cada passo remove uma direção, então restam %d - %d = %d direções.", n, k, n-k))
	}
}

// ---------------------------------------------------------------------------
// The Armijo condition
// ---------------------------------------------------------------------------

type armijoGen struct{}

func (g *armijoGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ordinal(ctx)
	switch kp {
	case 1:
		a, x := 2*limit(1, 5), limit(2, 9)
		return at(kp, fmt.Sprintf("Para f(x) = %d x^2 / 2 com x = %d, a descida do gradiente com passo 1 se desloca -f'(x). Informe a redução em f: f(x) - f(x - f'(x)).", a, x), (a*a/2)*(2-a)*x*x,
			fmt.Sprintf("O deslocamento é %d, então a redução é (%d/2)(2 - %d)·%d² = %d.", a*x, a, a, x, (a*a/2)*(2-a)*x*x))
	case 2:
		a, x := 2*limit(1, 5), limit(1, 8)
		return at(kp, fmt.Sprintf("Um teste de Armijo usa c = 0.5, passo 1 e f(x) = %d x^2 / 2, então a redução exigida é c·1·f'(x)². Em x = %d, informe essa redução exigida.", a, x), (a*a/2)*x*x,
			fmt.Sprintf("f'(x) = %d, então a redução exigida é 0.5·%d² = %d.", a*x, a*x, (a*a/2)*x*x))
	default:
		a, x, t := 2*limit(1, 4), limit(1, 8), limit(1, 3)
		value := (a / 2) * (x - t*a*x) * (x - t*a*x)
		return at(kp, fmt.Sprintf("Para f(x) = %d x^2 / 2, x = %d e passo %d, informe 2·f(x - t f'(x)).", a, x, t), 2*value,
			fmt.Sprintf("x_new = %d - %d·%d = %d, então 2 f(x_new) = %d.", x, t, a*x, x-t*a*x, 2*value))
	}
}

// ---------------------------------------------------------------------------
// The Wolfe conditions
// ---------------------------------------------------------------------------

type wolfeGen struct{}

func (g *wolfeGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ordinal(ctx)
	switch kp {
	case 1:
		a, x, t := limit(2, 6), limit(1, 8), limit(1, 3)
		slope := -a * x * a * x
		after := -a * (x - t*a*x) * a * x
		return at(kp, fmt.Sprintf("Para f(x) = %d x^2 / 2 e p = -f'(x), insira a razão de curvatura (nova inclinação · p) / (inclinação antiga · p), ou seja, %d / %d.", a, after, slope), after/slope,
			fmt.Sprintf("A nova inclinação é -%d·%d·%d, a inclinação antiga é -%d·%d, e a razão é %d.", a, x-t*a*x, a*x, a*x, a*x, after/slope))
	case 2:
		a, x := limit(2, 6), limit(1, 8)
		return at(kp, fmt.Sprintf("Um teste de Wolfe com c2 = 0,5 exige que a nova inclinação seja pelo menos -0,5 vezes o módulo da inclinação antiga. Para f(x) = %d x^2 em x = %d, insira o módulo da inclinação antiga.", a, x), 2*a*x,
			fmt.Sprintf("f'(x) = 2·%d·%d = %d, então o módulo é %d.", a, x, 2*a*x, 2*a*x))
	default:
		x, t := limit(1, 8), limit(1, 3)
		next := x - 2*t*x
		return at(kp, fmt.Sprintf("Para f(x) = x^2 com x = %d e tamanho de passo %d ao longo de p = -f'(x), insira o novo ponto x + t p.", x, t), next,
			fmt.Sprintf("p = -2x = %d, então o novo ponto é %d + %d·(%d) = %d.", -2*x, x, t, -2*x, next))
	}
}

// ---------------------------------------------------------------------------
// The trust-region ratio
// ---------------------------------------------------------------------------

type trustRegionRatioGen struct{}

func (g *trustRegionRatioGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ordinal(ctx)
	switch kp {
	case 1:
		a, x, s := limit(1, 5), limit(3, 8), limit(1, 2)
		actual := a * (x*x - (x+s)*(x+s))
		return at(kp, fmt.Sprintf("Para f(x) = %d x^2 em x = %d, um passo de %d altera a função. Insira a redução real f(x) - f(x + s).", a, x, s), actual,
			fmt.Sprintf("f(%d) - f(%d) = %d - %d = %d, que é negativo porque o passo aumenta a função.", x, x+s, a*x*x, a*(x+s)*(x+s), actual))
	case 2:
		grad, step, curv := limit(2, 9), limit(1, 6), limit(2, 8)
		return at(kp, fmt.Sprintf("Um modelo quadrático tem gradiente %d e curvatura %d. Para um passo s = %d, insira 2 vezes a redução prevista, 2(g s + 0,5 B s²).", grad, curv, step), 2*grad*step+curv*step*step,
			fmt.Sprintf("g s + 0,5 B s² = %d·%d + 0,5·%d·%d² = %d, então o dobro é %d.", grad, step, curv, step, grad*step+curv*step*step/2, 2*grad*step+curv*step*step))
	default:
		r, actual, predicted := limit(2, 6), limit(2, 9), limit(2, 9)
		factor := 4
		if 4*actual >= 3*predicted {
			factor = 2
		}
		return at(kp, fmt.Sprintf("Uma região de confiança tem raio %d. A razão entre a redução real e a prevista decide o próximo raio: dobre-o quando a razão for pelo menos 0,75, caso contrário divida-o por quatro. Para redução real %d e redução prevista %d, insira o novo raio.", r, actual, predicted), r*factor,
			fmt.Sprintf("A razão é %d/%d, então o raio é multiplicado por %d e se torna %d.", actual, predicted, factor, r*factor))
	}
}

func registerUnconstrained(reg *generator.Registry) {
	reg.Register("optim.hessian", &hessianGen{})
	reg.Register("optim.gradient_step", &gradientStepGen{})
	reg.Register("optim.step_size", &stepSizeGen{})
	reg.Register("optim.newton_optim", &newtonOptimGen{})
	reg.Register("optim.bfgs", &bfgsGen{})
	reg.Register("optim.coordinate_descent", &coordinateDescentGen{})
	reg.Register("optim.conjugate_direction", &conjugateDirectionGen{})
	reg.Register("optim.armijo", &armijoGen{})
	reg.Register("optim.wolfe", &wolfeGen{})
	reg.Register("optim.trust_region_ratio", &trustRegionRatioGen{})
}
