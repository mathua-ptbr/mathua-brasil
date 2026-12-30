package odes

// Wave 15, second half: stiff solvers and the calculus of variations.

import (
	"fmt"
	"math/rand"
)

// wave15FamiliesC covers stiff numerical methods and variational problems.
var wave15FamiliesC = map[string][3]func() w15Trio{
	"ode.stiff.ratio": {
		func() w15Trio {
			slow, ratio := w15Limit(1, 5), w15Limit(2, 9)
			return w15Mk(fmt.Sprintf("A taxa mais rápida é %d e a mais lenta é %d. Insira a razão de rigidez.", slow*ratio, slow), ratio,
				fmt.Sprintf("%d dividido por %d é %d.", slow*ratio, slow, ratio))
		},
		func() w15Trio {
			short, long := w15Limit(2, 5), w15Limit(2, 5)
			return w15Mk(fmt.Sprintf("A escala de tempo mais curta é 1 sobre %d e a mais longa é %d. Insira a razão entre elas.", short, long), short*long,
				fmt.Sprintf("A razão é %d dividido por 1 sobre %d, que é %d.", long, short, short*long))
		},
		func() w15Trio {
			steps := w15Limit(2, 20)
			return w15Mk(fmt.Sprintf("Um método explícito dá %d passos rápidos para cada passo lento. Insira o número de passos que apenas a escala de tempo lenta permitiria.", steps), steps-1,
				fmt.Sprintf("%d - 1 = %d passos desperdiçados.", steps, steps-1))
		},
	},
	"ode.stiff.a_stability": {
		func() w15Trio {
			unit, denominator := w15Limit(1, 8), w15Limit(2, 9)
			return w15Mk(fmt.Sprintf("O método de Euler regressivo tem função de estabilidade 1 sobre (1 - z). Com z igual a -%d sobre %d, insira o numerador de 1 - z escrito sobre o denominador %d.", unit, denominator, denominator), unit+denominator,
				fmt.Sprintf("1 - (-%d sobre %d) = 1 + %d sobre %d = %d sobre %d, então o numerador é %d.", unit, denominator, unit, denominator, denominator+unit, denominator, unit+denominator))
		},
		func() w15Trio {
			order := w15Limit(1, 12)
			return w15Mk(fmt.Sprintf("Um método A-estável tem função de estabilidade 1 sobre (1 - z) elevado a %d. Com z igual a -1, insira o denominador.", order), 1<<order,
				fmt.Sprintf("O denominador é 2 elevado a %d, que é %d.", order, 1<<order))
		},
		func() w15Trio {
			rate := w15Limit(1, 14)
			return w15Mk(fmt.Sprintf("O parâmetro de teste é z igual a -%d. Insira a parte real de z como um número positivo.", rate), rate,
				fmt.Sprintf("A parte real é -%d, cujo módulo é %d.", rate, rate))
		},
	},
	"ode.stiff.l_stability": {
		func() w15Trio {
			rate := w15Limit(1, 12)
			return w15Mk(fmt.Sprintf("O método de Euler regressivo com z igual a -%d dá um fator de 1 sobre %d. Insira o denominador.", rate, 1+rate), 1+rate,
				fmt.Sprintf("1 - (-%d) = %d.", rate, 1+rate))
		},
		func() w15Trio {
			steps := w15Limit(1, 12)
			return w15Mk(fmt.Sprintf("Com z igual a -1 o fator é um meio, e %d passos multiplicam os fatores. Insira o denominador do resultado.", steps), 1<<steps,
				fmt.Sprintf("Um meio elevado a %d tem denominador 2 elevado a %d, que é %d.", steps, steps, 1<<steps))
		},
		func() w15Trio {
			rate := w15Limit(2, 13)
			return w15Mk(fmt.Sprintf("A regra do trapézio dá (2 - m) sobre (2 + m) com z igual a -m. Para m igual a %d, insira o módulo do numerador.", rate), rate-2,
				fmt.Sprintf("O numerador é 2 - %d, cujo módulo é %d.", rate, rate-2))
		},
	},
	"ode.stiff.trapezoidal": {
		func() w15Trio {
			rate := w15Limit(2, 13)
			return w15Mk(fmt.Sprintf("A regra do trapézio com z igual a -2k dá um fator cujo módulo é (k - 1) sobre (k + 1). Para k igual a %d, insira o numerador.", rate), rate-1,
				fmt.Sprintf("O numerador é %d - 1, que é %d.", rate, rate-1))
		},
		func() w15Trio {
			rate := w15Limit(2, 13)
			return w15Mk(fmt.Sprintf("Em z igual a -2k, a regra do trapézio fornece um fator cujo módulo é (k - 1) sobre (k + 1). Para k igual a %d, insira o denominador.", rate), rate+1,
				fmt.Sprintf("O denominador é %d + 1, que é %d.", rate, rate+1))
		},
		func() w15Trio {
			intervals, length := w15Limit(2, 6), w15Limit(2, 5)
			return w15Mk(fmt.Sprintf("A regra do trapézio é aplicada sobre %d subintervalos iguais, cada um de comprimento %d. Insira o comprimento total.", intervals, length), intervals*length,
				fmt.Sprintf("%d subintervalos de comprimento %d cobrem um comprimento total de %d.", intervals, length, intervals*length))
		},
	},
	"ode.stiff.bdf": {
		func() w15Trio {
			order, components := w15Limit(1, 6), w15Limit(2, 4)
			return w15Mk(fmt.Sprintf("Um método BDF de ordem %d usa o novo valor mais os valores anteriores, uma vez para cada um dos %d componentes acoplados. Insira o número de valores que a fórmula armazena por passo.", order, components), components*(order+1),
				fmt.Sprintf("O novo valor mais %d valores passados dá %d valores por componente, e %d componentes dão %d valores.", order, order+1, components, components*(order+1)))
		},
		func() w15Trio {
			order := w15Limit(1, 6)
			if rand.Intn(2) == 0 {
				return w15Mk(fmt.Sprintf("A família BDF é zero-estável para ordens até seis. Uma fórmula de ordem %d é estável. Insira seis menos essa ordem.", order), 6-order,
					fmt.Sprintf("6 - %d = %d.", order, 6-order))
			}
			return w15Mk(fmt.Sprintf("A família BDF é zero-estável para ordens até seis. Insira quantas ordens de %d até seis, inclusive, são zero-estáveis.", order), 7-order,
				fmt.Sprintf("As ordens %d, ..., 6 são %d em número, pois 6 - %d + 1 = %d.", order, 7-order, order, 7-order))
		},
		func() w15Trio {
			order := w15Limit(1, 6)
			if rand.Intn(2) == 0 {
				return w15Mk(fmt.Sprintf("Um método BDF de ordem %d usa os %d valores anteriores. Insira o número de valores passados.", order, order), order,
					fmt.Sprintf("O método usa %d valores passados.", order))
			}
			return w15Mk(fmt.Sprintf("Um método BDF de ordem %d usa um novo valor e um valor para cada ordem inferior. Insira o número total de valores na fórmula.", order), order+1,
				fmt.Sprintf("Um novo valor mais %d valores passados dá %d valores no total.", order, order+1))
		},
	},
	"ode.stiff.rosenbrock": {
		func() w15Trio {
			stages := w15Limit(2, 7)
			return w15Mk(fmt.Sprintf("Um método de Rosenbrock tem %d estágios e cada estágio resolve um sistema linear. Insira o número de resoluções por passo.", stages), stages,
				fmt.Sprintf("Uma resolução por estágio dá %d resoluções.", stages))
		},
		func() w15Trio {
			size := w15Limit(2, 9)
			return w15Mk(fmt.Sprintf("Um jacobiano denso tem tamanho %d. Insira o número de entradas.", size), size*size,
				fmt.Sprintf("%d ao quadrado é %d.", size, size*size))
		},
		func() w15Trio {
			stages, steps := w15Limit(2, 5), w15Limit(2, 9)
			return w15Mk(fmt.Sprintf("Um método de Rosenbrock tem %d estágios e dá %d passos. Insira o número total de resoluções lineares.", stages, steps), stages*steps,
				fmt.Sprintf("%d vezes %d é %d.", stages, steps, stages*steps))
		},
	},
	"ode.stiff.stability_region": {
		func() w15Trio {
			quotient := w15Limit(1, 4)
			rate := w15Limit(2, 6)
			reach := quotient * rate
			return w15Mk(fmt.Sprintf("Um método é estável no eixo real negativo até %d e a taxa do modo é %d. Insira o maior passo estável como um inteiro.", reach, rate), quotient,
				fmt.Sprintf("%d dividido por %d é %d.", reach, rate, quotient))
		},
		func() w15Trio {
			total, left := w15Limit(4, 9), w15Limit(1, 4)
			return w15Mk(fmt.Sprintf("Uma região de estabilidade cobre %d setores, e %d deles estão no semiplano esquerdo. Insira o número no semiplano direito.", total, left), total-left,
				fmt.Sprintf("%d - %d = %d.", total, left, total-left))
		},
		func() w15Trio {
			real, imaginary := w15Limit(1, 9), w15Limit(1, 9)
			return w15Mk(fmt.Sprintf("Uma fronteira de estabilidade cruza o eixo real em -%d e o eixo imaginário em %d. Insira a soma das duas magnitudes.", real, imaginary), real+imaginary,
				fmt.Sprintf("%d + %d = %d.", real, imaginary, real+imaginary))
		},
	},
	"ode.stiff.step_control": {
		func() w15Trio {
			order := w15Limit(1, 6)
			return w15Mk(fmt.Sprintf("Um controlador com um método de ordem %d eleva a razão de erro à potência 1 sobre a ordem mais um. Insira o denominador desse expoente.", order), order+1,
				fmt.Sprintf("O denominador é %d + 1, que é %d.", order, order+1))
		},
		func() w15Trio {
			attempts := w15Limit(3, 20)
			rejected := w15Limit(1, 2)
			return w15Mk(fmt.Sprintf("Um solucionador tenta %d passos e rejeita %d. Insira a contagem de aceitos.", attempts, rejected), attempts-rejected,
				fmt.Sprintf("%d - %d = %d.", attempts, rejected, attempts-rejected))
		},
		func() w15Trio {
			halvings := w15Limit(1, 5)
			return w15Mk(fmt.Sprintf("Um passo é dividido pela metade %d vezes. Insira o denominador do passo resultante como um múltiplo do original.", halvings), 1<<halvings,
				fmt.Sprintf("O denominador é 2 elevado a %d, que é %d.", halvings, 1<<halvings))
		},
	},
	"ode.stiff.dae_index": {
		func() w15Trio {
			index := w15Limit(2, 7)
			return w15Mk(fmt.Sprintf("Uma restrição de índice %d deve ser diferenciada antes de poder ser resolvida para a variável algébrica. Insira o número de diferenciações.", index), index-1,
				fmt.Sprintf("%d - 1 = %d.", index, index-1))
		},
		func() w15Trio {
			differential := w15Limit(2, 9)
			algebraic := w15Limit(1, 5)
			return w15Mk(fmt.Sprintf("Um DAE tem %d variáveis diferenciais e %d variáveis algébricas. Insira a dimensão do estado diferencial.", differential, algebraic), differential,
				fmt.Sprintf("O estado diferencial tem dimensão %d.", differential))
		},
		func() w15Trio {
			differentiated := w15Limit(1, 7)
			return w15Mk(fmt.Sprintf("Diferenciar a restrição %d vezes reduz o índice a um. Insira o índice original.", differentiated), differentiated+1,
				fmt.Sprintf("Cada diferenciação diminui o índice em um, então o índice original é %d + 1, que é %d.", differentiated, differentiated+1))
		},
	},
	"ode.stiff.symplectic": {
		func() w15Trio {
			steps := w15Limit(1, 14)
			return w15Mk(fmt.Sprintf("Stormer-Verlet usa uma avaliação de força por passo. Insira o número de avaliações ao longo de %d passos.", steps), steps,
				fmt.Sprintf("Uma por passo ao longo de %d passos é %d.", steps, steps))
		},
		func() w15Trio {
			dimension := w15Limit(1, 14)
			return w15Mk(fmt.Sprintf("Uma forma simplética no espaço de fase tem dimensão par 2n, e n é igual a %d. Insira n.", dimension), dimension,
				fmt.Sprintf("A metade da dimensão é %d.", dimension))
		},
		func() w15Trio {
			bound := w15Limit(1, 12)
			return w15Mk(fmt.Sprintf("Um método simplético mantém o erro de energia entre -%d e %d. Insira a amplitude pico a pico.", bound, bound), 2*bound,
				fmt.Sprintf("%d - (-%d) = %d.", bound, bound, 2*bound))
		},
	},
	"ode.variational.functional": {
		func() w15Trio {
			integrand, length := w15Limit(2, 9), w15Limit(2, 9)
			return w15Mk(fmt.Sprintf("Um funcional integra a constante %d ao longo de um intervalo de comprimento %d. Insira seu valor.", integrand, length), integrand*length,
				fmt.Sprintf("%d vezes %d é %d.", integrand, length, integrand*length))
		},
		func() w15Trio {
			amplitude, inverse := w15Limit(1, 4), w15Limit(2, 3)
			change := amplitude * inverse
			return w15Mk(fmt.Sprintf("Uma variação tem amplitude %d e parâmetro 1 sobre %d. Insira a mudança como um inteiro.", change, inverse), amplitude,
				fmt.Sprintf("%d dividido por %d é %d.", change, inverse, amplitude))
		},
		func() w15Trio {
			derivatives := w15Limit(1, 7)
			return w15Mk(fmt.Sprintf("Um lagrangiano depende de derivadas até a ordem %d. Informe a ordem da equação de Euler-Lagrange.", derivatives), 2*derivatives,
				fmt.Sprintf("A equação tem ordem duas vezes %d, que é %d.", derivatives, 2*derivatives))
		},
	},
	"ode.variational.euler_lagrange": {
		func() w15Trio {
			slope := w15Limit(1, 14)
			return w15Mk(fmt.Sprintf("O lagrangiano é metade do quadrado da inclinação. Na inclinação %d, informe a derivada do lagrangiano em relação à inclinação.", slope), slope,
				fmt.Sprintf("Derivar metade do quadrado dá a própria inclinação, que é %d.", slope))
		},
		func() w15Trio {
			coefficient := w15Limit(1, 12)
			return w15Mk(fmt.Sprintf("O lagrangiano é %d vezes o quadrado da inclinação. Informe sua segunda derivada em relação à inclinação.", coefficient), 2*coefficient,
				fmt.Sprintf("A segunda derivada é duas vezes %d, que é %d.", coefficient, 2*coefficient))
		},
		func() w15Trio {
			coefficient, position := w15Limit(1, 12), w15Limit(1, 3)
			return w15Mk(fmt.Sprintf("O lagrangiano é %d vezes x vezes o quadrado da inclinação. Em x igual a %d e inclinação igual a 1, informe sua derivada em relação à inclinação.", coefficient, position), 2*coefficient*position,
				fmt.Sprintf("A derivada é duas vezes %d vezes x vezes a inclinação, que é %d no ponto dado.", coefficient, 2*coefficient*position))
		},
	},
	"ode.variational.natural_bc": {
		func() w15Trio {
			endpoints := w15Limit(2, 6)
			free := w15Limit(0, 2)
			if free >= endpoints {
				free = endpoints - 1
			}
			return w15Mk(fmt.Sprintf("Um problema tem %d extremidades e %d delas são livres. Informe o número de condições de contorno essenciais.", endpoints, free), endpoints-free,
				fmt.Sprintf("%d - %d = %d extremidades fixas, cada uma fornecendo uma condição essencial.", endpoints, free, endpoints-free))
		},
		func() w15Trio {
			endpoints := w15Limit(2, 6)
			fixed := w15Limit(1, endpoints-1)
			return w15Mk(fmt.Sprintf("Um problema tem %d extremidades e %d delas são fixas. Informe o número de condições de contorno naturais.", endpoints, fixed), endpoints-fixed,
				fmt.Sprintf("%d - %d = %d extremidades livres, cada uma fornecendo uma condição natural.", endpoints, fixed, endpoints-fixed))
		},
		func() w15Trio {
			free := w15Limit(1, 6)
			return w15Mk(fmt.Sprintf("Um problema variacional tem %d extremidades livres. Informe o número de condições naturais.", free), free,
				fmt.Sprintf("Cada extremidade livre fornece uma condição natural, então há %d.", free))
		},
	},
	"ode.variational.legendre": {
		func() w15Trio {
			coefficient := w15Limit(1, 12)
			return w15Mk(fmt.Sprintf("A função é %d vezes x ao quadrado. Informe sua derivada em x igual a 1.", coefficient), 2*coefficient,
				fmt.Sprintf("A derivada é duas vezes %d vezes x, que é %d em x igual a 1.", coefficient, 2*coefficient))
		},
		func() w15Trio {
			coefficient := w15Limit(1, 12)
			return w15Mk(fmt.Sprintf("A função é %d vezes x ao quadrado e a variável conjugada é duas vezes %d. Informe a transformada de Legendre.", coefficient, coefficient), coefficient,
				fmt.Sprintf("Para esta quadrática a transformada é igual ao valor da função no ponto conjugado, que é %d.", coefficient))
		},
		func() w15Trio {
			slope := w15Limit(1, 12)
			return w15Mk(fmt.Sprintf("A função é x ao quadrado, então a transformada de Legendre é o quadrado da variável conjugada dividido por quatro. Na variável conjugada %d, informe a transformada.", 2*slope), slope*slope,
				fmt.Sprintf("A transformada é (2 vezes %d) ao quadrado sobre quatro, que é %d.", slope, slope*slope))
		},
	},
	"ode.variational.hamilton_equations": {
		func() w15Trio {
			p, q := w15Limit(1, 6), w15Limit(1, 6)
			return w15Mk(fmt.Sprintf("O hamiltoniano é p ao quadrado mais q ao quadrado. Informe-o em p igual a %d e q igual a %d.", p, q), p*p+q*q,
				fmt.Sprintf("%d ao quadrado mais %d ao quadrado é %d.", p, q, p*p+q*q))
		},
		func() w15Trio {
			coefficient, momentum := w15Limit(2, 4), w15Limit(1, 9)
			return w15Mk(fmt.Sprintf("O hamiltoniano é o quadrado de p, então q' é igual a duas vezes p. Em p igual a %d e com o coeficiente %d, informe q'.", momentum, coefficient), coefficient*momentum,
				fmt.Sprintf("%d vezes %d é %d.", coefficient, momentum, coefficient*momentum))
		},
		func() w15Trio {
			coefficient, position := w15Limit(2, 4), w15Limit(1, 9)
			return w15Mk(fmt.Sprintf("O hamiltoniano é o quadrado de q, então o módulo de p' é igual a duas vezes q. Em q igual a %d e com o coeficiente %d, informe esse módulo.", position, coefficient), coefficient*position,
				fmt.Sprintf("%d vezes %d é %d.", coefficient, position, coefficient*position))
		},
	},
	"ode.variational.noether": {
		func() w15Trio {
			mass, velocity := w15Limit(1, 6), w15Limit(1, 9)
			return w15Mk(fmt.Sprintf("A simetria de translação conserva o momento massa vezes velocidade. Com massa %d e velocidade %d, informe o momento.", mass, velocity), mass*velocity,
				fmt.Sprintf("%d vezes %d é %d.", mass, velocity, mass*velocity))
		},
		func() w15Trio {
			kinetic, potential := w15Limit(1, 9), w15Limit(1, 9)
			return w15Mk(fmt.Sprintf("A translação temporal conserva a energia. Com energia cinética %d e energia potencial %d, informe a energia.", kinetic, potential), kinetic+potential,
				fmt.Sprintf("%d + %d = %d.", kinetic, potential, kinetic+potential))
		},
		func() w15Trio {
			x, vy := w15Limit(1, 9), w15Limit(1, 9)
			return w15Mk(fmt.Sprintf("A simetria de rotação conserva o momento angular. Em x igual a %d, y igual a 0 e velocidade vertical %d com massa unitária, informe o momento angular.", x, vy), x*vy,
				fmt.Sprintf("%d vezes %d é %d.", x, vy, x*vy))
		},
	},
	"ode.variational.geodesic": {
		func() w15Trio {
			a, b := w15Limit(1, 9), w15Limit(1, 9)
			return w15Mk(fmt.Sprintf("Em coordenadas planas uma geodésica vai de (0, 0) a (%d, %d). Informe seu comprimento ao quadrado.", a, b), a*a+b*b,
				fmt.Sprintf("%d ao quadrado mais %d ao quadrado é %d.", a, b, a*a+b*b))
		},
		func() w15Trio {
			radius := w15Limit(2, 9)
			return w15Mk(fmt.Sprintf("Em coordenadas polares a componente angular da métrica é r ao quadrado. Em r igual a %d, informe essa componente.", radius), radius*radius,
				fmt.Sprintf("%d ao quadrado é %d.", radius, radius*radius))
		},
		func() w15Trio {
			components := w15Limit(2, 6)
			return w15Mk(fmt.Sprintf("Uma métrica diagonal em %d coordenadas tem uma entrada independente por coordenada. Informe o número de entradas diagonais independentes.", components), components,
				fmt.Sprintf("Uma entrada por coordenada dá %d entradas.", components))
		},
	},
	"ode.variational.brachistochrone": {
		func() w15Trio {
			scale := w15Limit(1, 12)
			return w15Mk(fmt.Sprintf("A cicloide tem y igual a a vezes (1 - cos theta). Em theta igual a pi e a igual a %d, informe y.", scale), 2*scale,
				fmt.Sprintf("1 - cos pi é 2, então y é duas vezes %d, que é %d.", scale, 2*scale))
		},
		func() w15Trio {
			scale := w15Limit(1, 12)
			return w15Mk(fmt.Sprintf("A cicloide tem y igual a a vezes (1 - cos theta). Em theta igual a pi sobre 2 e a igual a %d, informe y.", scale), scale,
				fmt.Sprintf("1 - cos pi sobre 2 é 1, então y é igual a %d.", scale))
		},
		func() w15Trio {
			scale := w15Limit(2, 13)
			return w15Mk(fmt.Sprintf("O tempo de descida escala com a raiz quadrada de a. Se a é multiplicado por %d ao quadrado, informe o fator pelo qual o tempo cresce.", scale), scale,
				fmt.Sprintf("A raiz quadrada de %d ao quadrado é %d.", scale, scale))
		},
	},
	"ode.variational.isoperimetric": {
		func() w15Trio {
			radius := w15Limit(1, 12)
			return w15Mk(fmt.Sprintf("Um círculo tem raio %d. Digite sua área dividida por pi vezes seu raio.", radius), radius,
				fmt.Sprintf("A área é pi vezes %d ao quadrado, e dividindo por pi vezes %d resta %d.", radius, radius, radius))
		},
		func() w15Trio {
			quotient := w15Limit(1, 12)
			return w15Mk(fmt.Sprintf("Um círculo de perímetro 2 pi k tem raio k. Para perímetro igual a 2 pi vezes %d, digite o raio.", quotient), quotient,
				fmt.Sprintf("O raio é o fator %d.", quotient))
		},
		func() w15Trio {
			side := w15Limit(2, 13)
			return w15Mk(fmt.Sprintf("Um quadrado com perímetro 4s tem lado s. Para perímetro %d, digite o lado.", 4*side), side,
				fmt.Sprintf("%d dividido por 4 é %d.", 4*side, side))
		},
	},
	"ode.variational.second_variation": {
		func() w15Trio {
			first, second := w15Limit(1, 9), w15Limit(1, 9)
			return w15Mk(fmt.Sprintf("O integrando da segunda variação é P vezes o quadrado de eta linha mais Q vezes o quadrado de eta. Com P igual a %d, Q igual a %d, eta igual a 1 e eta linha igual a 1, digite seu valor.", first, second), first+second,
				fmt.Sprintf("%d + %d = %d.", first, second, first+second))
		},
		func() w15Trio {
			length := w15Limit(3, 12)
			conjugate := w15Limit(1, length-1)
			return w15Mk(fmt.Sprintf("Um extremal vai até %d e tem um ponto conjugado em %d. Digite a distância do ponto conjugado até o ponto final.", length, conjugate), length-conjugate,
				fmt.Sprintf("%d - %d = %d.", length, conjugate, length-conjugate))
		},
		func() w15Trio {
			coefficient := w15Limit(1, 9)
			return w15Mk(fmt.Sprintf("A segunda variação tem Q igual a %d e eta igual a 2. Digite Q vezes o quadrado de eta.", coefficient), 4*coefficient,
				fmt.Sprintf("%d vezes 2 ao quadrado é %d.", coefficient, 4*coefficient))
		},
	},
}
