package numerical

// Wave 16, part three: stochastic numerics. The families follow the same
// integer-valued contract as the rest of the wave.

import "fmt"

var wave16FamiliesC = map[string][3]func() w16Trio{
	"numa.stochastic.standard_error": {
		func() w16Trio {
			sigma := w16Limit(1, 10)
			k := w16Limit(2, 9)
			n := k * k
			return w16Mk(fmt.Sprintf("Uma média de Monte Carlo usa %d amostras independentes com desvio padrão %d. Qual é o seu erro padrão?", n, sigma), sigma/k,
				fmt.Sprintf("O erro é %d/sqrt(%d) = %d/%d = %d.", sigma, n, sigma, k, sigma/k))
		},
		func() w16Trio {
			n := w16Limit(1, 20) * 100
			return w16Mk(fmt.Sprintf("Uma estimativa de Monte Carlo usa %d amostras. Quantas amostras são necessárias para reduzir o erro padrão pela metade?", n), 4*n,
				fmt.Sprintf("O erro cai com a raiz quadrada da contagem, então reduzi-lo à metade exige quatro vezes mais amostras: %d.", 4*n))
		},
		func() w16Trio {
			f := w16Limit(2, 10)
			return w16Mk(fmt.Sprintf("Uma simulação deve reduzir seu erro padrão por um fator de %d. Por qual fator a contagem de amostras deve crescer?", f), f*f,
				fmt.Sprintf("A contagem deve crescer pelo quadrado do fator de erro, %d ao quadrado = %d.", f, f*f))
		},
	},
	"numa.stochastic.antithetic": {
		func() w16Trio {
			pairs := w16Limit(10, 200)
			return w16Mk(fmt.Sprintf("Um estimador antitético usa %d pares, cada um custando duas avaliações. Quantas avaliações ele realiza?", pairs), 2*pairs,
				fmt.Sprintf("Duas avaliações por par vezes %d pares dá %d.", pairs, 2*pairs))
		},
		func() w16Trio {
			rho := -10 * w16Limit(1, 9)
			return w16Mk(fmt.Sprintf("Duas respostas antitéticas têm correlação de %d por cento. A média do par tem variância sigma ao quadrado (1 + rho)/2. Que porcentagem de sigma ao quadrado é isso?", rho), (100+rho)/2,
				fmt.Sprintf("O fator é (100 + (%d))/2 por cento = %d por cento.", rho, (100+rho)/2))
		},
		func() w16Trio {
			pairs := w16Limit(10, 300)
			return w16Mk(fmt.Sprintf("Um estimador antitético usa %d pares, cada um construído a partir de um sorteio uniforme e seu complemento. Quantos sorteios uniformes distintos ele gera?", pairs), pairs,
				fmt.Sprintf("Cada par precisa de um uniforme novo, pois o parceiro é seu complemento, então %d sorteios.", pairs))
		},
	},
	"numa.stochastic.control_variates": {
		func() w16Trio {
			rho := 10 * w16Limit(1, 9)
			return w16Mk(fmt.Sprintf("Uma variável de controle tem correlação de %d por cento com o estimador. A variância cai para (10000 - rho ao quadrado)/10000 de seu valor. Que porcentagem da variância original permanece?", rho),
				100-rho*rho/100,
				fmt.Sprintf("A fração restante é 100 - %d ao quadrado/100 = %d por cento.", rho, 100-rho*rho/100))
		},
		func() w16Trio {
			cov := w16Limit(1, 20)
			vr := w16Limit(1, 5) * 10
			return w16Mk(fmt.Sprintf("Uma variável de controle tem covariância %d com o estimador e variância %d. Qual é o coeficiente ótimo beta = cov/var, em porcentagem?", cov, vr), 100*cov/vr,
				fmt.Sprintf("O coeficiente é %d/%d = %d por cento.", cov, vr, 100*cov/vr))
		},
		func() w16Trio {
			x := w16Limit(10, 50)
			beta := w16Limit(1, 4)
			y := w16Limit(1, 9)
			mu := w16Limit(1, 5)
			return w16Mk(fmt.Sprintf("Um estimador com variável de controle tem X = %d, beta = %d, Y = %d e média conhecida mu = %d. Quanto é X - beta(Y - mu)?", x, beta, y, mu), x-beta*(y-mu),
				fmt.Sprintf("A correção é %d · (%d - %d) = %d, então a estimativa é %d - %d = %d.", beta, y, mu, beta*(y-mu), x, beta*(y-mu), x-beta*(y-mu)))
		},
	},
	"numa.stochastic.importance": {
		func() w16Trio {
			q := w16Limit(2, 10)
			k := w16Limit(2, 10)
			p := q * k
			return w16Mk(fmt.Sprintf("Uma amostra tem densidade alvo %d e densidade proposta %d. Qual é seu peso de importância p/q?", p, q), k,
				fmt.Sprintf("O peso é %d/%d = %d.", p, q, k))
		},
		func() w16Trio {
			q := []int{1, 2, 4, 5, 10, 20, 25}[w16Limit(0, 6)]
			return w16Mk(fmt.Sprintf("Uma amostra é sorteada de uma proposta com densidade %d enquanto o alvo tem densidade 1. Qual é o peso de importância como porcentagem da densidade alvo?", q), 100/q,
				fmt.Sprintf("O peso é 1/%d, que é %d por cento.", q, 100/q))
		},
		func() w16Trio {
			n := w16Limit(50, 500)
			return w16Mk(fmt.Sprintf("Uma execução de amostragem por importância dá a cada uma das %d amostras o mesmo peso. Qual é o tamanho efetivo da amostra?", n), n,
				fmt.Sprintf("Pesos iguais deixam o tamanho efetivo igual à contagem de amostras, %d.", n))
		},
	},
	"numa.stochastic.stratified": {
		func() w16Trio {
			strata := w16Limit(2, 10)
			per := w16Limit(5, 40)
			return w16Mk(fmt.Sprintf("Um estimador estratificado sorteia %d amostras de cada um de %d estratos. Quantas amostras ele sorteia no total?", per, strata), per*strata,
				fmt.Sprintf("%d por estrato vezes %d estratos dá %d.", per, strata, per*strata))
		},
		func() w16Trio {
			between := 10 * w16Limit(1, 9)
			return w16Mk(fmt.Sprintf("A variação entre estratos responde por %d por cento da variância total e a estratificação a remove. Que porcentagem da variância permanece?", between), 100-between,
				fmt.Sprintf("Remover %d por cento deixa %d por cento.", between, 100-between))
		},
		func() w16Trio {
			total := w16Limit(2, 10) * 100
			strata := w16Limit(2, 10)
			return w16Mk(fmt.Sprintf("Uma execução estratificada usa alocação proporcional com %d amostras em %d estratos. Quantas amostras cada estrato recebe?", total, strata), total/strata,
				fmt.Sprintf("A alocação proporcional divide igualmente aqui: %d/%d = %d.", total, strata, total/strata))
		},
	},
	"numa.stochastic.quasi": {
		func() w16Trio {
			e := 2 * w16Limit(1, 6)
			return w16Mk(fmt.Sprintf("Uma regra de quase-Monte Carlo usa 10 elevado a %d pontos, onde seu erro é cerca de 1/N e o erro aleatório é cerca de 1/sqrt(N). Quantos dígitos decimais melhor que a amostragem aleatória ela é?", e), e/2,
				fmt.Sprintf("Os dois expoentes são %d e %d, então o ganho é %d dígitos.", e, e/2, e/2))
		},
		func() w16Trio {
			d := w16Limit(2, 8)
			return w16Mk(fmt.Sprintf("O limitante de erro de quase-Monte Carlo carrega um fator (log N) elevado a d. Informe o expoente d para uma integral de dimensão %d.", d), d,
				fmt.Sprintf("A dimensão é o expoente do logaritmo, então d = %d.", d))
		},
		func() w16Trio {
			n := w16Limit(1, 10) * 1000
			return w16Mk(fmt.Sprintf("Uma sequência de baixa discrepância fornece %d pontos. Quantos pontos a regra avalia?", n), n,
				fmt.Sprintf("A regra avalia cada ponto uma vez, então %d avaliações.", n))
		},
	},
	"numa.stochastic.metropolis": {
		func() w16Trio {
			ratio := 10 * w16Limit(1, 10)
			accept := ratio
			if accept > 100 {
				accept = 100
			}
			return w16Mk(fmt.Sprintf("Uma proposta de Metropolis-Hastings tem razão de aceitação de %d por cento. Qual é a probabilidade de aceitação em porcentagem?", ratio), accept,
				fmt.Sprintf("A probabilidade de aceitação é o mínimo entre a razão e um, então %d por cento.", accept))
		},
		func() w16Trio {
			piX := w16Limit(2, 10)
			piY := w16Limit(1, piX)
			return w16Mk(fmt.Sprintf("Uma proposta simétrica se move de um ponto com densidade alvo %d para um com densidade %d. Qual é a probabilidade de aceitação em porcentagem?", piX, piY), 100*piY/piX,
				fmt.Sprintf("A razão é %d/%d, então a probabilidade é %d por cento.", piY, piX, 100*piY/piX))
		},
		func() w16Trio {
			n := w16Limit(2, 10) * 100
			rate := w16Limit(1, 9) * 10
			return w16Mk(fmt.Sprintf("Uma cadeia faz %d propostas e aceita %d por cento delas. Quantas propostas são aceitas?", n, rate), n*rate/100,
				fmt.Sprintf("%d por cento de %d é %d.", rate, n, n*rate/100))
		},
	},
	"numa.stochastic.gibbs": {
		func() w16Trio {
			d := w16Limit(2, 12)
			return w16Mk(fmt.Sprintf("Um amostrador de Gibbs atualiza cada coordenada uma vez por varredura. Quantas atualizações uma varredura de um alvo %d-dimensional realiza?", d), d,
				fmt.Sprintf("Uma varredura atualiza cada uma das %d coordenadas uma vez.", d))
		},
		func() w16Trio {
			d := w16Limit(2, 12)
			k := w16Limit(2, 10)
			return w16Mk(fmt.Sprintf("Um amostrador de Gibbs executa %d varreduras em um alvo %d-dimensional. Quantas atualizações de coordenadas ele realiza?", k, d), k*d,
				fmt.Sprintf("%d atualizações por varredura vezes %d varreduras dá %d.", d, k, k*d))
		},
		func() w16Trio {
			n := w16Limit(10, 100)
			return w16Mk(fmt.Sprintf("Um amostrador de Gibbs sorteia cada coordenada de sua condicional completa exata. De %d propostas, quantas são aceitas?", n), n,
				fmt.Sprintf("Todo sorteio da condicional completa é aceito, então todas as %d propostas são aceitas.", n))
		},
	},
	"numa.stochastic.bootstrap": {
		func() w16Trio {
			n := w16Limit(5, 200)
			return w16Mk(fmt.Sprintf("Um bootstrap reamostra um conjunto de dados de %d observações. Quantas observações cada réplica contém?", n), n,
				fmt.Sprintf("Cada réplica tem o mesmo tamanho da amostra original, %d.", n))
		},
		func() w16Trio {
			b := w16Limit(2, 20) * 100
			n := w16Limit(5, 50)
			return w16Mk(fmt.Sprintf("Um bootstrap sorteia %d réplicas, cada uma de tamanho %d. Quantas observações ele sorteia no total?", b, n), b*n,
				fmt.Sprintf("%d réplicas vezes %d observações dá %d.", b, n, b*n))
		},
		func() w16Trio {
			b := w16Limit(2, 20) * 100
			return w16Mk(fmt.Sprintf("Um bootstrap usa %d réplicas. Quantos valores de estatística ele calcula?", b), b,
				fmt.Sprintf("Uma estatística por réplica, então %d valores.", b))
		},
	},
	"numa.stochastic.rng": {
		func() w16Trio {
			a := w16Limit(2, 5)
			x := w16Limit(1, 9)
			c := w16Limit(1, 9)
			m := w16Limit(10, 30)
			return w16Mk(fmt.Sprintf("Um gerador linear congruencial tem a = %d, c = %d e m = %d. Partindo de x = %d, qual é o próximo valor (a x + c) mod m?", a, c, m, x), (a*x+c)%m,
				fmt.Sprintf("%d · %d + %d = %d, e %d mod %d = %d.", a, x, c, a*x+c, a*x+c, m, (a*x+c)%m))
		},
		func() w16Trio {
			m := w16Limit(10, 100)
			return w16Mk(fmt.Sprintf("Um gerador linear congruencial trabalha módulo %d. Qual é o maior período que ele pode ter?", m), m,
				fmt.Sprintf("O espaço de estados tem %d valores, então nenhum período pode exceder %d.", m, m))
		},
		func() w16Trio {
			k := w16Limit(2, 12)
			return w16Mk(fmt.Sprintf("Uma simulação paralela executa %d trabalhadores e cada um precisa de um fluxo independente. Quantas sementes devem ser escolhidas?", k), k,
				fmt.Sprintf("Uma semente independente por trabalhador, então %d sementes.", k))
		},
	},
}
