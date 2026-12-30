package numerical

// Wave 16, part two: numerical partial differential equations and nonlinear
// systems. The families follow the same integer-valued contract as part one.

import "fmt"

var wave16FamiliesB = map[string][3]func() w16Trio{
	"numa.pde.cfl": {
		func() w16Trio {
			c := w16Limit(1, 6)
			k := w16Limit(1, 8)
			dx := c * k
			return w16Mk(fmt.Sprintf("Um esquema explícito de advecção roda a velocidade %d com espaçamento %d. Qual é o maior passo de tempo estável, nas mesmas unidades?", c, dx), k,
				fmt.Sprintf("O número de Courant não pode exceder um, então o maior passo é %d/%d = %d.", dx, c, k))
		},
		func() w16Trio {
			c := w16Limit(1, 6)
			dt := w16Limit(1, 5)
			return w16Mk(fmt.Sprintf("Um sinal viaja a velocidade %d e o passo de tempo é %d. Qual distância ele percorre em um passo?", c, dt), c*dt,
				fmt.Sprintf("A distância é velocidade vezes tempo, então %d · %d = %d.", c, dt, c*dt))
		},
		func() w16Trio {
			c := w16Limit(1, 5)
			dt := w16Limit(1, 4)
			k := w16Limit(2, 9)
			length := c * dt * k
			return w16Mk(fmt.Sprintf("Um sinal viaja a velocidade %d com passo de tempo %d ao longo de uma distância de %d. Quantos passos ele precisa?", c, dt, length), k,
				fmt.Sprintf("Cada passo cobre %d · %d = %d unidades, então são necessários %d/%d = %d passos.", c, dt, c*dt, length, c*dt, k))
		},
	},
	"numa.pde.explicit_heat": {
		func() w16Trio {
			dx := w16Limit(1, 3)
			k := w16Limit(1, 5)
			dt := w16Limit(1, 4)
			alpha := dx * dx * k
			return w16Mk(fmt.Sprintf("Um esquema explícito de calor tem difusividade %d, espaçamento %d e passo de tempo %d. Qual é a razão r = alpha dt / dx ao quadrado?", alpha, dx, dt), k*dt,
				fmt.Sprintf("O espaçamento ao quadrado é %d e alpha dt é %d, então r = %d · %d = %d.", dx*dx, alpha*dt, k, dt, k*dt))
		},
		func() w16Trio {
			k := w16Limit(1, 5)
			m := w16Limit(1, 5)
			alpha := k
			dx := 2 * k * m
			return w16Mk(fmt.Sprintf("Um esquema explícito de calor tem difusividade %d e espaçamento %d. Qual é o maior passo de tempo estável, dado dt <= dx ao quadrado / (2 alpha)?", alpha, dx), 2*k*m*m,
				fmt.Sprintf("O limite é (%d ao quadrado)/(2 · %d) = %d.", dx, alpha, 2*k*m*m))
		},
		func() w16Trio {
			dt := w16Limit(1, 5)
			k := w16Limit(2, 10)
			total := dt * k
			return w16Mk(fmt.Sprintf("Uma simulação roda até o tempo %d com um passo de tempo de %d. Quantos passos ela dá?", total, dt), k,
				fmt.Sprintf("A contagem de passos é %d/%d = %d.", total, dt, k))
		},
	},
	"numa.pde.implicit_heat": {
		func() w16Trio {
			n := w16Limit(5, 30)
			return w16Mk(fmt.Sprintf("Uma solução implícita de calor usa %d nós, incluindo ambas as fronteiras. Quantas incógnitas interiores o sistema linear tem?", n), n-2,
				fmt.Sprintf("Os dois valores de fronteira são conhecidos, então restam %d - 2 = %d incógnitas.", n, n-2))
		},
		func() w16Trio {
			n := w16Limit(5, 30)
			return w16Mk(fmt.Sprintf("A matriz implícita de calor para %d nós é tridiagonal. Quantas entradas podem ser não nulas?", n), 3*n-2,
				fmt.Sprintf("A diagonal contém %d entradas e as duas diagonais secundárias contêm %d, resultando em %d.", n, 2*(n-1), 3*n-2))
		},
		func() w16Trio {
			dt := w16Limit(1, 5)
			k := w16Limit(2, 12)
			total := dt * k
			return w16Mk(fmt.Sprintf("Um esquema implícito avança até o tempo %d com passo %d. Quantos sistemas lineares devem ser resolvidos?", total, dt), k,
				fmt.Sprintf("Um sistema é resolvido por passo, então %d/%d = %d sistemas.", total, dt, k))
		},
	},
	"numa.pde.crank_nicolson": {
		func() w16Trio {
			n := w16Limit(10, 60)
			m := w16Limit(3, 12)
			return w16Mk(fmt.Sprintf("Uma execução de Crank-Nicolson dá %d passos com %d incógnitas por passo. Quantos valores incógnitos são calculados no total?", n, m), n*m,
				fmt.Sprintf("%d passos vezes %d incógnitas dá %d valores.", n, m, n*m))
		},
		func() w16Trio {
			r := w16Limit(2, 4)
			p := w16Limit(2, 3)
			factor := 1
			for i := 0; i < p; i++ {
				factor *= r
			}
			return w16Mk(fmt.Sprintf("Um esquema de ordem %d no tempo refina o passo por um fator de %d. Por qual fator o erro temporal diminui?", p, r), factor,
				fmt.Sprintf("O erro escala como o passo elevado à potência %d, então ele diminui por %d elevado à potência %d = %d.", p, r, p, factor))
		},
		func() w16Trio {
			n := w16Limit(10, 80)
			return w16Mk(fmt.Sprintf("Uma execução de Crank-Nicolson dá %d passos. Quantos sistemas lineares ela resolve?", n), n,
				fmt.Sprintf("Cada passo resolve um sistema, então %d passos resolvem %d sistemas.", n, n))
		},
	},
	"numa.pde.method_of_lines": {
		func() w16Trio {
			n := w16Limit(6, 40)
			return w16Mk(fmt.Sprintf("O método das linhas usa %d nós espaciais incluindo ambas as fronteiras. Quantas equações diferenciais ordinárias compõem o sistema semidiscreto?", n), n-2,
				fmt.Sprintf("Os dois nós de fronteira são fixos, restando %d - 2 = %d equações.", n, n-2))
		},
		func() w16Trio {
			n := w16Limit(6, 40)
			return w16Mk(fmt.Sprintf("Uma discretização por diferenças segundas em %d nós produz um jacobiano tridiagonal. Quantas entradas podem ser não nulas?", n), 3*n-2,
				fmt.Sprintf("A diagonal tem %d entradas e as diagonais secundárias têm %d, resultando em %d.", n, 2*(n-1), 3*n-2))
		},
		func() w16Trio {
			alpha := w16Limit(1, 4)
			k := w16Limit(1, 4)
			dx := 2 * alpha * k
			return w16Mk(fmt.Sprintf("Um termo de difusão tem coeficiente %d e o espaçamento da malha é %d. Qual é o maior passo de tempo explícito estável, dt <= dx ao quadrado / (2 alpha)?", alpha, dx), 2*alpha*k*k,
				fmt.Sprintf("O limite é (%d ao quadrado)/(2 · %d) = %d.", dx, alpha, 2*alpha*k*k))
		},
	},
	"numa.pde.upwind": {
		func() w16Trio {
			c := 2 * w16Limit(1, 5)
			dx := w16Limit(1, 5)
			courant := 20 * w16Limit(0, 4)
			return w16Mk(fmt.Sprintf("O esquema upwind opera à velocidade %d com espaçamento %d e número de Courant %d por cento. Qual é o coeficiente de difusão artificial c dx (1 - C) / 2?", c, dx, courant),
				c*dx*(100-courant)/200,
				fmt.Sprintf("O coeficiente é %d · %d · (%d)/200 = %d.", c, dx, 100-courant, c*dx*(100-courant)/200))
		},
		func() w16Trio {
			i := w16Limit(2, 20)
			sign := 1
			if w16Limit(0, 1) == 0 {
				sign = -1
			}
			return w16Mk(fmt.Sprintf("Um esquema upwind no nó %d tem velocidade %+d. Qual índice vizinho i + s fornece o valor upwind? Digite s.", i, sign), sign,
				fmt.Sprintf("Velocidade positiva toma o valor da esquerda, então s = -1; velocidade negativa toma da direita, então s = +1. Aqui s = %d.", sign))
		},
		func() w16Trio {
			c := w16Limit(1, 6)
			k := w16Limit(1, 8)
			dx := c * k
			return w16Mk(fmt.Sprintf("Um esquema upwind opera à velocidade %d com espaçamento %d. Qual é o maior passo de tempo estável?", c, dx), k,
				fmt.Sprintf("O limite de Courant dá %d/%d = %d.", dx, c, k))
		},
	},
	"numa.pde.finite_element": {
		func() w16Trio {
			e := w16Limit(2, 30)
			return w16Mk(fmt.Sprintf("Uma malha unidimensional tem %d elementos com funções de base lineares. Quantos nós ela tem?", e), e+1,
				fmt.Sprintf("Elementos lineares compartilham nós, então %d elementos dão %d nós.", e, e+1))
		},
		func() w16Trio {
			p := w16Limit(1, 6)
			return w16Mk(fmt.Sprintf("Um elemento finito usa polinômios de grau %d em um triângulo. Quantas funções de base o elemento possui e, portanto, quantas entradas tem sua matriz local?", p), (p+1)*(p+2)/2,
				fmt.Sprintf("Um elemento triangular de grau %d tem (%d)(%d)/2 = %d funções de base, então sua matriz local tem %d entradas.", p, p+1, p+2, (p+1)*(p+2)/2, (p+1)*(p+2)/2))
		},
		func() w16Trio {
			e := w16Limit(2, 30)
			return w16Mk(fmt.Sprintf("Uma malha unidimensional de elementos finitos lineares tem %d elementos. Quantos não nulos tem a matriz global montada?", e), 3*e+1,
				fmt.Sprintf("A malha tem %d nós e uma matriz tridiagonal, então ela contém 3(%d) - 2 = %d não nulos.", e+1, e+1, 3*(e+1)-2))
		},
	},
	"numa.pde.stiffness_matrix": {
		func() w16Trio {
			e := w16Limit(2, 20)
			l := w16Limit(2, 6)
			return w16Mk(fmt.Sprintf("Uma malha tem %d elementos e cada matriz de elemento tem %d por %d entradas. Quantas entradas são montadas no total, contando repetições?", e, l, l), e*l*l,
				fmt.Sprintf("%d elementos vezes %d entradas cada dá %d.", e, l*l, e*l*l))
		},
		func() w16Trio {
			n := w16Limit(4, 30)
			return w16Mk(fmt.Sprintf("Uma matriz de rigidez unidimensional em %d nós é tridiagonal. Quantas entradas podem ser não nulas?", n), 3*n-2,
				fmt.Sprintf("A diagonal contém %d entradas e as diagonais secundárias contêm %d, resultando em %d.", n, 2*(n-1), 3*n-2))
		},
		func() w16Trio {
			r := w16Limit(1, 6)
			factor := 1
			for i := 0; i < r; i++ {
				factor *= 4
			}
			return w16Mk(fmt.Sprintf("O número de condição da matriz de rigidez cresce como h elevado à potência menos dois. A malha é refinada %d vezes, dividindo h pela metade a cada vez. Por qual fator o número de condição cresce?", r), factor,
				fmt.Sprintf("Dividir h pela metade multiplica o número de condição por quatro, então %d refinamentos o multiplicam por %d.", r, factor))
		},
	},
	"numa.pde.mesh": {
		func() w16Trio {
			e := w16Limit(2, 20)
			return w16Mk(fmt.Sprintf("Uma malha tem %d elementos e cada elemento é dividido uniformemente pela metade. Quantos elementos tem a malha refinada?", e), 2*e,
				fmt.Sprintf("Cada elemento se torna dois, então %d · 2 = %d.", e, 2*e))
		},
		func() w16Trio {
			r := w16Limit(2, 4)
			p := w16Limit(2, 3)
			factor := 1
			for i := 0; i < p; i++ {
				factor *= r
			}
			return w16Mk(fmt.Sprintf("Um método de ordem %d usa uma malha refinada por um fator de %d. Por qual fator o erro diminui?", p, r), factor,
				fmt.Sprintf("O erro escala como h elevado a %d, então o fator é %d elevado a %d = %d.", p, r, p, factor))
		},
		func() w16Trio {
			e := w16Limit(2, 10)
			r := w16Limit(1, 4)
			total := e
			for i := 0; i < r; i++ {
				total *= 2
			}
			return w16Mk(fmt.Sprintf("Uma malha começa com %d elementos e é refinada uniformemente %d vezes, dobrando a contagem de elementos a cada vez. Com quantos elementos ela termina?", e, r), total,
				fmt.Sprintf("%d · 2 elevado a %d = %d.", e, r, total))
		},
	},
	"numa.pde.spectral": {
		func() w16Trio {
			n := w16Limit(4, 30)
			return w16Mk(fmt.Sprintf("Um método espectral mantém %d modos de Fourier. Quantas multiplicações custa uma derivada no espaço de coeficientes?", n), n,
				fmt.Sprintf("A derivada multiplica cada coeficiente pelo seu número de onda, então custa %d multiplicações.", n))
		},
		func() w16Trio {
			levels := w16Limit(2, 10)
			n := 1 << levels
			return w16Mk(fmt.Sprintf("Uma transformada espectral usa %d pontos, uma potência de dois igual a 2^%d. A transformada rápida custa N log2 N. Quantas operações são essas?", n, levels), n*levels,
				fmt.Sprintf("O custo é %d · %d = %d.", n, levels, n*levels))
		},
		func() w16Trio {
			p := w16Limit(1, 12)
			return w16Mk(fmt.Sprintf("Uma base espectral usa polinômios de grau até %d. Quantos coeficientes são necessários para uma variável?", p), p+1,
				fmt.Sprintf("Os graus de 0 a %d dão %d coeficientes.", p, p+1))
		},
	},
	"numa.nonlinear.newton_system": {
		func() w16Trio {
			n := w16Limit(2, 12)
			return w16Mk(fmt.Sprintf("O método de Newton é aplicado a um sistema de %d equações em %d incógnitas. Quantas entradas tem o jacobiano?", n, n), n*n,
				fmt.Sprintf("O jacobiano é %d por %d, então tem %d entradas.", n, n, n*n))
		},
		func() w16Trio {
			n := w16Limit(2, 8)
			return w16Mk(fmt.Sprintf("Um passo de Newton denso resolve um sistema linear %d por %d por eliminação. Quantas operações custa a resolução, na contagem cúbica usual?", n, n), n*n*n,
				fmt.Sprintf("A eliminação densa custa cerca de n ao cubo, aqui %d.", n*n*n))
		},
		func() w16Trio {
			e := w16Limit(2, 9)
			return w16Mk(fmt.Sprintf("Perto de uma raiz simples, o erro de Newton satisfaz e_próximo = C e ao quadrado com C = 1. Se o erro atual é %d, qual é o próximo erro?", e), e*e,
				fmt.Sprintf("Elevar o erro ao quadrado dá %d ao quadrado = %d.", e, e*e))
		},
	},
	"numa.nonlinear.jacobian_cost": {
		func() w16Trio {
			n := w16Limit(2, 20)
			return w16Mk(fmt.Sprintf("Um jacobiano por diferenças avançadas é formado para %d incógnitas. Quantas avaliações de função ele precisa?", n), n+1,
				fmt.Sprintf("Uma avaliação para o ponto base mais uma por incógnita dá %d + 1 = %d.", n, n+1))
		},
		func() w16Trio {
			n := w16Limit(2, 20)
			return w16Mk(fmt.Sprintf("Um jacobiano por diferenças centrais é formado para %d incógnitas. Quantas avaliações de função ele precisa?", n), 2*n,
				fmt.Sprintf("Cada incógnita precisa de uma avaliação de cada lado, então 2 · %d = %d.", n, 2*n))
		},
		func() w16Trio {
			b := w16Limit(2, 6)
			return w16Mk(fmt.Sprintf("Um jacobiano tem largura de banda %d e suas colunas são coloridas de modo que colunas que compartilham uma linha não sejam perturbadas juntas. Quantas cores são necessárias?", b), b,
				fmt.Sprintf("Uma banda de largura %d precisa de %d cores, uma para cada deslocamento.", b, b))
		},
	},
	"numa.nonlinear.broyden": {
		func() w16Trio {
			n := w16Limit(2, 12)
			return w16Mk(fmt.Sprintf("O método de Broyden mantém um jacobiano aproximado para um sistema de %d incógnitas. Quantas entradas a atualização armazena?", n), n*n,
				fmt.Sprintf("A aproximação é uma matriz completa %d por %d, então armazena %d entradas.", n, n, n*n))
		},
		func() w16Trio {
			n := w16Limit(2, 9)
			return w16Mk(fmt.Sprintf("Um passo de Newton denso custa n ao cubo e um passo de Broyden custa n ao quadrado para um sistema de ordem %d. Por qual fator um passo de Broyden é mais barato?", n), n,
				fmt.Sprintf("A razão é n ao cubo sobre n ao quadrado, que é n = %d.", n))
		},
		func() w16Trio {
			n := w16Limit(2, 15)
			return w16Mk(fmt.Sprintf("Um passo de Newton avalia o jacobiano completo para %d incógnitas, precisando de %d avaliações, enquanto um passo de Broyden precisa de uma. Quantas avaliações Broyden economiza por passo?", n, n+1), n,
				fmt.Sprintf("Newton precisa de %d + 1 avaliações e Broyden precisa de 1, então a economia é %d.", n, n))
		},
	},
	"numa.nonlinear.secant_condition": {
		func() w16Trio {
			s := w16Limit(1, 8)
			k := w16Limit(2, 12)
			y := s * k
			return w16Mk(fmt.Sprintf("Um passo da secante altera x em %d e o resíduo em %d. Qual inclinação a condição da secante exige?", s, y), k,
				fmt.Sprintf("A inclinação é %d/%d = %d.", y, s, k))
		},
		func() w16Trio {
			n := w16Limit(2, 10)
			return w16Mk(fmt.Sprintf("A condição da secante é uma equação escalar para um jacobiano aproximado de ordem %d. Quantas entradas da matriz permanecem livres?", n), n*n-1,
				fmt.Sprintf("A matriz tem %d entradas e a condição fixa uma combinação, deixando %d.", n*n, n*n-1))
		},
		func() w16Trio {
			n := w16Limit(2, 12)
			return w16Mk(fmt.Sprintf("Uma atualização de posto um da secante é aplicada a um jacobiano aproximado de ordem %d. Quantas entradas a atualização toca?", n), n*n,
				fmt.Sprintf("Uma atualização de posto um é uma matriz completa %d por %d, então toca %d entradas.", n, n, n*n))
		},
	},
	"numa.nonlinear.continuation": {
		func() w16Trio {
			h := w16Limit(1, 5)
			k := w16Limit(2, 12)
			length := h * k
			return w16Mk(fmt.Sprintf("Uma continuação percorre um intervalo de parâmetro de comprimento %d com passo %d. Quantos passos ela dá?", length, h), k,
				fmt.Sprintf("A contagem de passos é %d/%d = %d.", length, h, k))
		},
		func() w16Trio {
			s := w16Limit(2, 12)
			return w16Mk(fmt.Sprintf("Uma continuação dá %d passos preditor-corretor, cada um custando duas resoluções lineares. Quantas resoluções lineares ela realiza?", s), 2*s,
				fmt.Sprintf("Dois cálculos por passo vezes %d passos dá %d.", s, 2*s))
		},
		func() w16Trio {
			s := w16Limit(2, 12)
			return w16Mk(fmt.Sprintf("Uma continuação dá %d passos e registra a solução a cada passo e no ponto inicial. Quantos pontos de solução ela registra?", s), s+1,
				fmt.Sprintf("O início mais %d passos dá %d pontos.", s, s+1))
		},
	},
	"numa.nonlinear.trust_region": {
		func() w16Trio {
			r := w16Limit(1, 8)
			return w16Mk(fmt.Sprintf("Um método de região de confiança tem raio %d e a razão de concordância excede 0,75, então o raio dobra. Qual é o novo raio?", r), 2*r,
				fmt.Sprintf("Dobrar %d dá %d.", r, 2*r))
		},
		func() w16Trio {
			k := w16Limit(1, 6)
			r := 4 * k
			return w16Mk(fmt.Sprintf("Um método de região de confiança tem raio %d e a razão de concordância fica abaixo de 0,25, então o raio é dividido por quatro. Qual é o novo raio?", r), k,
				fmt.Sprintf("Um quarto de %d é %d.", r, k))
		},
		func() w16Trio {
			k := w16Limit(2, 4)
			actual := w16Limit(1, 10)
			predicted := actual * k
			return w16Mk(fmt.Sprintf("Um passo de região de confiança dá uma redução real de %d e uma redução prevista de %d. Qual é a razão de concordância em porcentagem?", actual, predicted), 100/k,
				fmt.Sprintf("A razão é %d/%d = 1/%d, que é %d por cento.", actual, predicted, k, 100/k))
		},
	},
	"numa.nonlinear.levenberg_marquardt": {
		func() w16Trio {
			n := w16Limit(2, 12)
			return w16Mk(fmt.Sprintf("Um sistema de Levenberg-Marquardt tem %d incógnitas e o amortecimento adiciona um múltiplo da identidade. Quantas entradas diagonais são deslocadas?", n), n,
				fmt.Sprintf("A identidade é %d por %d, então ela desloca %d entradas diagonais.", n, n, n))
		},
		func() w16Trio {
			lambda := w16Limit(1, 20)
			return w16Mk(fmt.Sprintf("Um passo de Levenberg-Marquardt falha e o parâmetro de amortecimento %d é multiplicado por dez. Qual é o novo valor?", lambda), 10*lambda,
				fmt.Sprintf("Dez vezes %d é %d.", lambda, 10*lambda))
		},
		func() w16Trio {
			k := w16Limit(1, 20)
			lambda := 10 * k
			return w16Mk(fmt.Sprintf("Um passo de Levenberg-Marquardt tem sucesso e o parâmetro de amortecimento %d é dividido por dez. Qual é o novo valor?", lambda), k,
				fmt.Sprintf("Dividir %d por dez dá %d.", lambda, k))
		},
	},
	"numa.nonlinear.residual_norm": {
		func() w16Trio {
			k := w16Limit(1, 9)
			return w16Mk(fmt.Sprintf("Um vetor de resíduo é (%d, %d). Qual é a sua norma euclidiana?", 3*k, 4*k), 5*k,
				fmt.Sprintf("O vetor é %d vezes (3, 4), e o triângulo 3-4-5 dá norma %d.", k, 5*k))
		},
		func() w16Trio {
			residual := w16Limit(1, 10)
			k := w16Limit(2, 5)
			rhs := residual * k
			return w16Mk(fmt.Sprintf("Um resíduo tem norma %d e o lado direito tem norma %d. Qual é o resíduo relativo em porcentagem?", residual, rhs), 100/k,
				fmt.Sprintf("A razão é %d/%d = 1/%d, que é %d por cento.", residual, rhs, k, 100/k))
		},
		func() w16Trio {
			e := w16Limit(1, 12)
			return w16Mk(fmt.Sprintf("Um teste de parada exige um resíduo relativo abaixo de 10 elevado a menos %d. Quantos dígitos significativos isso requer?", e), e,
				fmt.Sprintf("Uma tolerância de 10^-%d fixa %d dígitos significativos.", e, e))
		},
	},
	"numa.nonlinear.armijo": {
		func() w16Trio {
			alpha := w16Limit(1, 5)
			g := 5 * w16Limit(1, 6)
			return w16Mk(fmt.Sprintf("Um teste de Armijo usa c = 0,2, passo alfa = %d e derivada direcional %d. Que decréscimo a condição exige? (insira o valor c alfa g)", alpha, g), alpha*(g/5),
				fmt.Sprintf("A exigência é 0,2 · %d · %d = %d.", alpha, g, alpha*(g/5)))
		},
		func() w16Trio {
			k := w16Limit(1, 8)
			return w16Mk(fmt.Sprintf("Uma busca linear com retrocesso divide o passo %d vezes antes que a condição de Armijo seja satisfeita. Quantas avaliações de função ela realiza, contando a tentativa inicial?", k), k+1,
				fmt.Sprintf("A tentativa inicial mais %d retrocessos dá %d avaliações.", k, k+1))
		},
		func() w16Trio {
			cPercent := []int{10, 20, 25, 50}[w16Limit(0, 3)]
			alpha := w16Limit(1, 8)
			return w16Mk(fmt.Sprintf("Um teste de Armijo usa c = 0,%02d e aceita passo alfa = %d. Que porcentagem da derivada direcional o decréscimo exigido representa?", cPercent, alpha), cPercent*alpha,
				fmt.Sprintf("A fração é 0,%02d · %d = %d por cento.", cPercent, alpha, cPercent*alpha))
		},
	},
	"numa.nonlinear.quadratic_convergence": {
		func() w16Trio {
			d := w16Limit(1, 8)
			return w16Mk(fmt.Sprintf("Uma iteração com convergência quadrática tem atualmente %d dígitos decimais corretos. Quantos dígitos ela tem após mais um passo?", d), 2*d,
				fmt.Sprintf("A convergência quadrática dobra os dígitos, então %d se torna %d.", d, 2*d))
		},
		func() w16Trio {
			d := w16Limit(1, 4)
			k := w16Limit(1, 5)
			p := d << k
			return w16Mk(fmt.Sprintf("A convergência quadrática começa com %d dígitos corretos. Quantos passos são necessários para alcançar %d dígitos corretos?", d, p), k,
				fmt.Sprintf("Cada passo dobra os dígitos: %d, %d, ... após %d passos alcança %d.", d, 2*d, k, p))
		},
		func() w16Trio {
			d := w16Limit(1, 5)
			k := w16Limit(1, 6)
			exp := d << k
			return w16Mk(fmt.Sprintf("A convergência quadrática tem erro 10 elevado a menos %d. Após %d passos, qual é o expoente do erro? (insira um número positivo)", d, k), exp,
				fmt.Sprintf("O expoente dobra a cada passo, então após %d passos ele é %d · 2^%d = %d.", k, d, k, exp))
		},
	},
}
