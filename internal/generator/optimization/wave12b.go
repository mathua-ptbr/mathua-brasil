package optimization

import "fmt"

var wave12FamiliesB = map[string][3]func() trio{
	// -----------------------------------------------------------------------
	// Multiobjective optimization
	// -----------------------------------------------------------------------
	"optim.pareto_dominance": {
		func() trio {
			a1, a2 := limit(2, 9), limit(2, 9)
			b1, b2 := a1+limit(1, 3), a2+limit(1, 3)
			return mk(fmt.Sprintf("O ponto A tem objetivos (%d, %d) e o ponto B tem (%d, %d), ambos minimizados. Insira quanto B é maior que A no primeiro objetivo.", a1, a2, b1, b2), b1-a1,
				fmt.Sprintf("B é pior em ambos os objetivos, por %d no primeiro e %d no segundo, então A domina B.", b1-a1, b2-a2))
		},
		func() trio {
			a1, a2, b1, b2 := limit(1, 6), limit(1, 6), limit(1, 6), limit(1, 6)
			worse := 0
			if b1 > a1 {
				worse++
			}
			if b2 > a2 {
				worse++
			}
			return mk(fmt.Sprintf("A tem objetivos (%d, %d) e B tem (%d, %d), ambos minimizados. Insira em quantos objetivos B é pior.", a1, a2, b1, b2), worse,
				fmt.Sprintf("B é pior em %d dos dois objetivos, então a dominância exige ambos.", worse))
		},
		func() trio {
			a1, a2, b1, b2 := limit(1, 9), limit(1, 9), limit(1, 9), limit(1, 9)
			sumA, sumB := a1+a2, b1+b2
			return mk(fmt.Sprintf("A tem objetivos (%d, %d) e B tem (%d, %d). Insira a soma dos objetivos de B menos a de A.", a1, a2, b1, b2), sumB-sumA,
				fmt.Sprintf("%d + %d - (%d + %d) = %d.", b1, b2, a1, a2, sumB-sumA))
		},
	},
	"optim.pareto_front": {
		func() trio {
			a1, a2 := limit(1, 8), limit(1, 8)
			b1, b2 := limit(1, 9), limit(1, 9)
			nondominated := 0
			if !(a1 <= b1 && a2 <= b2 && (a1 < b1 || a2 < b2)) {
				nondominated++
			}
			if !(b1 <= a1 && b2 <= a2 && (b1 < a1 || b2 < a2)) {
				nondominated++
			}
			return mk(fmt.Sprintf("Dois pontos (%d, %d) e (%d, %d) são minimizados. Insira quantos deles estão na fronteira de Pareto.", a1, a2, b1, b2), nondominated,
				fmt.Sprintf("Um ponto está na fronteira quando o outro não o domina; aqui %d dos dois se qualificam.", nondominated))
		},
		func() trio {
			a1, a2, b1 := limit(1, 6), limit(1, 6), limit(1, 6)
			b2 := a2 + limit(1, 4)
			return mk(fmt.Sprintf("Um ponto da fronteira é (%d, %d). Um novo ponto é (%d, %d). Insira quanto pior é o novo segundo objetivo.", a1, a2, b1, b2), b2-a2,
				fmt.Sprintf("%d - %d = %d.", b2, a2, b2-a2))
		},
		func() trio {
			points1 := []int{limit(1, 5), limit(1, 5), limit(1, 5)}
			points2 := []int{points1[0] + limit(0, 4), points1[1] + limit(0, 4), points1[2] + limit(0, 4)}
			dominated := 0
			for i := range points1 {
				if points2[i] > points1[i] {
					dominated++
				}
			}
			return mk(fmt.Sprintf("Três pontos têm valores do primeiro objetivo %d, %d e %d, e o conjunto comparado é uniformemente maior. Insira quantos dos três são dominados.", points1[0], points1[1], points1[2]), dominated,
				fmt.Sprintf("%d dos três são superados pelo conjunto uniformemente maior.", dominated))
		},
	},
	"optim.weighted_sum": {
		func() trio {
			w1, w2, f1, f2 := limit(1, 5), limit(1, 5), limit(1, 9), limit(1, 9)
			return mk(fmt.Sprintf("Uma soma ponderada usa pesos %d e %d nos objetivos %d e %d. Insira o valor ponderado.", w1, w2, f1, f2), w1*f1+w2*f2,
				fmt.Sprintf("%d·%d + %d·%d = %d.", w1, f1, w2, f2, w1*f1+w2*f2))
		},
		func() trio {
			w1, w2 := limit(1, 7), limit(1, 7)
			total := w1 + w2
			return mk(fmt.Sprintf("Os pesos %d e %d são normalizados para somar um. Insira o numerador do primeiro peso normalizado quando ambos são escalonados por %d.", w1, w2, total), w1,
				fmt.Sprintf("Escalonar por %d deixa %d/%d, cujo numerador é %d.", total, w1, total, w1))
		},
		func() trio {
			a1, a2 := limit(1, 9), limit(1, 9)
			b1, b2 := limit(1, 9), limit(1, 9)
			w1, w2 := limit(1, 3), limit(1, 3)
			va, vb := w1*a1+w2*a2, w1*b1+w2*b2
			best := 0
			if vb < va {
				best = 1
			}
			return mk(fmt.Sprintf("Com pesos %d e %d, A pontua %d e B pontua %d. Insira 0 quando A é melhor e 1 quando B é melhor.", w1, w2, va, vb), best,
				fmt.Sprintf("%d versus %d seleciona %s.", va, vb, map[bool]string{true: "B", false: "A"}[best == 1]))
		},
	},
	"optim.epsilon_constraint": {
		func() trio {
			limitValue, actual := limit(4, 15), limit(2, 12)
			return mk(fmt.Sprintf("Uma restrição épsilon permite o segundo objetivo no máximo %d. O candidato atinge %d. Insira a folga.", limitValue, actual), limitValue-actual,
				fmt.Sprintf("%d - %d = %d; um valor não negativo é viável.", limitValue, actual, limitValue-actual))
		},
		func() trio {
			a1, a2, eps := limit(1, 6), limit(1, 6), limit(1, 8)
			return mk(fmt.Sprintf("Um problema minimiza o primeiro objetivo com o segundo no máximo %d. Nos objetivos (%d, %d), insira o primeiro objetivo mais o segundo.", eps, a1, a2), a1+a2,
				fmt.Sprintf("O valor é %d + %d = %d, e a viabilidade exige que o segundo não exceda %d.", a1, a2, a1+a2, eps))
		},
		func() trio {
			eps, step := limit(6, 20), limit(1, 3)
			return mk(fmt.Sprintf("Apertando épsilon de %d em %d por resolução. Após duas resoluções, insira o novo épsilon.", eps, step), eps-2*step,
				fmt.Sprintf("%d - 2·%d = %d.", eps, step, eps-2*step))
		},
	},
	"optim.goal_programming": {
		func() trio {
			target, reached := limit(10, 40), limit(1, 9)
			return mk(fmt.Sprintf("Uma meta é %d e o plano atinge %d. Insira o déficit.", target, reached), target-reached,
				fmt.Sprintf("%d - %d = %d.", target, reached, target-reached))
		},
		func() trio {
			d1, d2, w1, w2 := limit(1, 9), limit(1, 9), limit(1, 4), limit(1, 4)
			return mk(fmt.Sprintf("Dois desvios %d e %d são ponderados por %d e %d. Insira o desvio ponderado.", d1, d2, w1, w2), w1*d1+w2*d2,
				fmt.Sprintf("%d·%d + %d·%d = %d.", w1, d1, w2, d2, w1*d1+w2*d2))
		},
		func() trio {
			d1, d2, d3 := limit(1, 6), limit(1, 6), limit(1, 6)
			return mk(fmt.Sprintf("Três metas são perdidas por %d, %d e %d. Insira o desvio total.", d1, d2, d3), d1+d2+d3,
				fmt.Sprintf("%d + %d + %d = %d.", d1, d2, d3, d1+d2+d3))
		},
	},
	"optim.tradeoff_rate": {
		func() trio {
			df1, df2 := limit(1, 6), limit(1, 9)
			return mk(fmt.Sprintf("Aumentar o primeiro objetivo em %d permite que o segundo caia em %d. Insira a taxa de troca df2/df1, usando divisão inteira.", df1, df2), df2/df1,
				fmt.Sprintf("%d / %d = %d.", df2, df1, df2/df1))
		},
		func() trio {
			p1, p2, q1, q2 := limit(1, 5), limit(1, 9), limit(6, 9), limit(1, 4)
			return mk(fmt.Sprintf("Uma fronteira se move de (%d, %d) para (%d, %d). Insira a variação no segundo objetivo.", p1, p2, q1, q2), q2-p2,
				fmt.Sprintf("%d - %d = %d; o sinal indica se o segundo objetivo melhorou.", q2, p2, q2-p2))
		},
		func() trio {
			slope, dx := limit(2, 6), limit(1, 4)
			return mk(fmt.Sprintf("Uma inclinação de troca de %d se aplica a uma variação de %d no primeiro objetivo. Insira a variação resultante no segundo.", slope, dx), slope*dx,
				fmt.Sprintf("%d·%d = %d.", slope, dx, slope*dx))
		},
	},
	"optim.kkt_multiobjective": {
		func() trio {
			w1, g1, w2, g2 := limit(1, 4), limit(1, 6), limit(1, 4), limit(1, 6)
			return mk(fmt.Sprintf("Uma condição de estacionariedade ponderada é w1 g1 + w2 g2. Com pesos %d e %d e gradientes %d e %d, insira o resíduo.", w1, w2, g1, g2), w1*g1+w2*g2,
				fmt.Sprintf("%d·%d + %d·%d = %d.", w1, g1, w2, g2, w1*g1+w2*g2))
		},
		func() trio {
			w1, w2, w3 := limit(1, 4), limit(1, 4), limit(1, 4)
			return mk(fmt.Sprintf("A estacionariedade de Pareto usa pesos não negativos somando um. Com pesos não normalizados %d, %d e %d, insira a soma deles.", w1, w2, w3), w1+w2+w3,
				fmt.Sprintf("%d + %d + %d = %d, o que normaliza os três pesos.", w1, w2, w3, w1+w2+w3))
		},
		func() trio {
			m1, g1, m2, g2 := limit(1, 5), limit(1, 6), limit(1, 5), limit(1, 6)
			return mk(fmt.Sprintf("A estacionariedade com multiplicadores m1 = %d e m2 = %d e gradientes %d e %d dá m1 g1 + m2 g2. Insira a magnitude quando ambos os termos são positivos.", m1, m2, g1, g2), m1*g1+m2*g2,
				fmt.Sprintf("%d·%d + %d·%d = %d.", m1, g1, m2, g2, m1*g1+m2*g2))
		},
	},
	"optim.pareto_optimality": {
		func() trio {
			w1, g1, w2, g2 := limit(1, 3), limit(1, 8), limit(1, 3), limit(1, 8)
			return mk(fmt.Sprintf("Um ponto é Pareto ótimo quando alguns pesos positivos fazem o gradiente ponderado se anular. Com pesos %d e %d e gradientes %d e %d, insira o gradiente ponderado.", w1, w2, g1, g2), w1*g1+w2*g2,
				fmt.Sprintf("%d·%d + %d·%d = %d, que deve ser zero em um ótimo suportado.", w1, g1, w2, g2, w1*g1+w2*g2))
		},
		func() trio {
			w1, w2, w3 := limit(1, 9), limit(1, 9), limit(1, 9)
			return mk(fmt.Sprintf("Os pesos de suporte %d, %d e %d são todos positivos. Insira o produto deles.", w1, w2, w3), w1*w2*w3,
				fmt.Sprintf("%d·%d·%d = %d, e a positividade de cada peso suporta o ponto.", w1, w2, w3, w1*w2*w3))
		},
		func() trio {
			w1, w2 := limit(1, 9), limit(1, 9)
			return mk(fmt.Sprintf("Os pesos de suporte %d e %d são ambos positivos. Insira o produto deles.", w1, w2), w1*w2,
				fmt.Sprintf("%d·%d = %d, e a positividade de ambos os pesos suporta o ponto.", w1, w2, w1*w2))
		},
	},
	"optim.nondominated_sort": {
		func() trio {
			first, second := limit(2, 9), limit(2, 9)
			return mk(fmt.Sprintf("A primeira fronteira contém %d pontos e a segunda contém %d. Insira o total delas.", first, second), first+second,
				fmt.Sprintf("%d + %d = %d.", first, second, first+second))
		},
		func() trio {
			n := limit(2, 40)
			return mk(fmt.Sprintf("Um conjunto tem %d pontos e cada par é comparado uma vez. Informe o número de comparações.", n), n*(n-1)/2,
				fmt.Sprintf("%d·%d/2 = %d comparações.", n, n-1, n*(n-1)/2))
		},
		func() trio {
			size, distance := limit(2, 9), limit(1, 9)
			return mk(fmt.Sprintf("%d pontos em uma frente têm distância de aglomeração %d cada. Informe a soma delas.", size, distance), size*distance,
				fmt.Sprintf("%d·%d = %d.", size, distance, size*distance))
		},
	},
	"optim.crowding_distance": {
		func() trio {
			left, right := limit(1, 8), limit(9, 20)
			return mk(fmt.Sprintf("Um ponto tem vizinhos com valores de objetivo %d e %d. Informe sua distância de aglomeração, a diferença entre eles.", left, right), right-left,
				fmt.Sprintf("%d - %d = %d.", right, left, right-left))
		},
		func() trio {
			g1, g2, range1, range2 := limit(1, 6), limit(1, 6), limit(7, 12), limit(7, 12)
			return mk(fmt.Sprintf("As diferenças normalizadas %d/%d e %d/%d são somadas. Informe a distância de aglomeração multiplicada por %d, usando divisão inteira.", g1, range1, g2, range2, range1*range2), g1*range2+g2*range1,
				fmt.Sprintf("Multiplicar por %d elimina ambos os denominadores, resultando em %d.", range1*range2, g1*range2+g2*range1))
		},
		func() trio {
			d1, d2, d3 := limit(1, 9), limit(1, 9), limit(1, 9)
			return mk(fmt.Sprintf("Três pontos em uma frente têm distâncias de aglomeração %d, %d e %d. Informe a média delas, usando divisão inteira.", d1, d2, d3), (d1+d2+d3)/3,
				fmt.Sprintf("(%d + %d + %d)/3 = %d.", d1, d2, d3, (d1+d2+d3)/3))
		},
	},
	// -----------------------------------------------------------------------
	// Large-scale optimization
	// -----------------------------------------------------------------------
	"optim.sparsity": {
		func() trio {
			n, zero := limit(6, 20), limit(1, 5)
			return mk(fmt.Sprintf("Um vetor de comprimento %d tem %d entradas nulas. Informe o número de entradas não nulas.", n, zero), n-zero,
				fmt.Sprintf("%d - %d = %d entradas não nulas.", n, zero, n-zero))
		},
		func() trio {
			a, b, c := limit(1, 5), -limit(1, 5), limit(1, 5)
			return mk(fmt.Sprintf("Um vetor esparso tem entradas %d, %d e %d. Informe sua norma l1.", a, b, c), absInt(a)+absInt(b)+absInt(c),
				fmt.Sprintf("%d + %d + %d = %d.", absInt(a), absInt(b), absInt(c), absInt(a)+absInt(b)+absInt(c)))
		},
		func() trio {
			n, nnz := limit(20, 90), limit(2, 9)
			return mk(fmt.Sprintf("Uma matriz tem %d entradas e %d não nulas. Informe a porcentagem de entradas nulas, usando divisão inteira.", n, nnz), (n-nnz)*100/n,
				fmt.Sprintf("(%d - %d)·100/%d = %d por cento.", n, nnz, n, (n-nnz)*100/n))
		},
	},
	"optim.first_order_method": {
		func() trio {
			x, g, t := limit(1, 9), limit(1, 9), limit(1, 3)
			return mk(fmt.Sprintf("Um passo de primeira ordem é x - t g com x = %d, g = %d e t = %d. Informe o novo x.", x, g, t), x-t*g,
				fmt.Sprintf("%d - %d·%d = %d.", x, t, g, x-t*g))
		},
		func() trio {
			cond, factor := limit(2, 8), limit(2, 6)
			return mk(fmt.Sprintf("Um método de primeira ordem precisa de cerca de %d vezes as iterações de um método de segunda ordem porque o número de condição é %d. Informe a desaceleração, usando divisão inteira.", factor-1, cond), (factor - 1),
				fmt.Sprintf("O número de condição %d custa um fator de cerca de %d.", cond, factor-1))
		},
		func() trio {
			initial, tol := limit(20, 90), limit(1, 4)
			start, steps := initial, 0
			for start > tol {
				start /= 2
				steps++
			}
			return mk(fmt.Sprintf("Uma taxa de primeira ordem reduz o erro de %d até que ele seja no máximo %d. Informe o número de iterações.", initial, tol), steps,
				fmt.Sprintf("A partir de %d, %d reduções pela metade chegam a %d ou menos.", 2*start, steps+1, tol))
		},
	},
	"optim.dual_coordinate": {
		func() trio {
			y, a, x, c := limit(1, 6), limit(1, 5), limit(1, 8), limit(2, 9)
			return mk(fmt.Sprintf("Um passo de coordenada dual move y em direção a (c - a x)/a. Com y = %d, a = %d, x = %d e c = %d, informe o alvo inteiro.", y, a, x, c), (c-a*x)/a,
				fmt.Sprintf("(%d - %d·%d)/%d = %d.", c, a, x, a, (c-a*x)/a))
		},
		func() trio {
			y1, y2 := limit(1, 9), limit(1, 9)
			return mk(fmt.Sprintf("Duas coordenadas duais mudam em %d e %d. Informe a variação l1.", y1, y2), y1+y2,
				fmt.Sprintf("%d + %d = %d.", y1, y2, y1+y2))
		},
		func() trio {
			n, chosen := limit(4, 20), limit(1, 3)
			return mk(fmt.Sprintf("Um problema dual tem %d coordenadas e %d são atualizadas por varredura. Informe o número de varreduras necessárias para tocar cada coordenada uma vez, usando divisão inteira arredondada para cima.", n, chosen), (n+chosen-1)/chosen,
				fmt.Sprintf("ceil(%d/%d) = %d varreduras.", n, chosen, (n+chosen-1)/chosen))
		},
	},
	"optim.decomposition": {
		func() trio {
			parts, size := limit(2, 6), limit(3, 9)
			return mk(fmt.Sprintf("Um problema se divide em %d subproblemas de %d variáveis cada. Informe o número total de variáveis dos subproblemas.", parts, size), parts*size,
				fmt.Sprintf("%d·%d = %d.", parts, size, parts*size))
		},
		func() trio {
			total, coupled := limit(10, 40), limit(1, 6)
			return mk(fmt.Sprintf("Uma decomposição tem %d variáveis e %d variáveis de acoplamento. Informe o número que cada subproblema resolve localmente.", total, coupled), total-coupled,
				fmt.Sprintf("%d - %d = %d.", total, coupled, total-coupled))
		},
		func() trio {
			s1, s2, s3 := limit(2, 9), limit(2, 9), limit(2, 9)
			return mk(fmt.Sprintf("Três subproblemas reportam valores de objetivo %d, %d e %d. Informe a soma deles.", s1, s2, s3), s1+s2+s3,
				fmt.Sprintf("%d + %d + %d = %d.", s1, s2, s3, s1+s2+s3))
		},
	},
	"optim.admm": {
		func() trio {
			x1, x2 := limit(1, 9), limit(1, 9)
			return mk(fmt.Sprintf("Uma atualização x do ADMM calcula a média de dois valores locais %d e %d. Informe a média, usando divisão inteira.", x1, x2), (x1+x2)/2,
				fmt.Sprintf("(%d + %d)/2 = %d.", x1, x2, (x1+x2)/2))
		},
		func() trio {
			y, rho, residual := limit(1, 6), limit(1, 5), limit(1, 8)
			return mk(fmt.Sprintf("A atualização dual é y_new = y + ρ r com y = %d, ρ = %d e resíduo r = %d. Informe y_new.", y, rho, residual), y+rho*residual,
				fmt.Sprintf("%d + %d·%d = %d.", y, rho, residual, y+rho*residual))
		},
		func() trio {
			primal, dual := limit(1, 9), limit(1, 9)
			return mk(fmt.Sprintf("Uma regra de parada testa o resíduo primal %d mais o resíduo dual %d contra uma tolerância. Informe a soma deles.", primal, dual), primal+dual,
				fmt.Sprintf("%d + %d = %d.", primal, dual, primal+dual))
		},
	},
	"optim.consensus": {
		func() trio {
			a, b, c := limit(1, 9), limit(1, 9), limit(1, 9)
			return mk(fmt.Sprintf("Três agentes possuem valores %d, %d e %d. Informe a média deles, usando divisão inteira.", a, b, c), (a+b+c)/3,
				fmt.Sprintf("(%d + %d + %d)/3 = %d.", a, b, c, (a+b+c)/3))
		},
		func() trio {
			a, b := limit(1, 9), limit(1, 9)
			return mk(fmt.Sprintf("Dois agentes diferem pelos valores %d e %d. Informe a discordância entre eles.", a, b), absInt(a-b),
				fmt.Sprintf("|%d - %d| = %d.", a, b, absInt(a-b)))
		},
		func() trio {
			initial, factor := limit(10, 60), limit(2, 4)
			start, steps := initial, 0
			for start > 1 {
				start /= factor
				steps++
			}
			return mk(fmt.Sprintf("O consenso contrai a discordância de %d pelo fator %d a cada rodada. Informe o número de rodadas até ela chegar a 1, usando divisão inteira.", initial, factor), steps,
				fmt.Sprintf("%d diminui para 1 em %d rodadas.", initial, steps))
		},
	},
	"optim.stochastic_averaging": {
		func() trio {
			avg, sample, n := limit(1, 9), limit(1, 9), limit(2, 8)
			return mk(fmt.Sprintf("Uma média corrente sobre %d amostras é %d. Uma nova amostra %d chega. Informe o novo numerador da média, avg·%d + amostra.", n, avg, sample, n), avg*n+sample,
				fmt.Sprintf("%d·%d + %d = %d.", avg, n, sample, avg*n+sample))
		},
		func() trio {
			n := limit(2, 40)
			return mk(fmt.Sprintf("Uma média corrente pondera a amostra mais recente por 1/%d. Informe esse peso multiplicado por %d, usando divisão inteira.", n, n*n), n,
				fmt.Sprintf("Multiplicar 1/%d por %d resulta em %d.", n, n*n, n))
		},
		func() trio {
			a, b, c, d := limit(1, 6), limit(1, 6), limit(1, 6), limit(1, 6)
			return mk(fmt.Sprintf("Quatro amostras %d, %d, %d e %d são promediadas. Informe a soma delas.", a, b, c, d), a+b+c+d,
				fmt.Sprintf("%d + %d + %d + %d = %d.", a, b, c, d, a+b+c+d))
		},
	},
	"optim.subsampling": {
		func() trio {
			n, fraction := limit(40, 200), limit(2, 5)
			return mk(fmt.Sprintf("Um conjunto de dados tem %d linhas e uma subamostra mantém uma linha em cada %d. Informe o tamanho da subamostra, usando divisão inteira.", n, fraction), n/fraction,
				fmt.Sprintf("%d / %d = %d.", n, fraction, n/fraction))
		},
		func() trio {
			full, sub := limit(20, 60), limit(2, 9)
			return mk(fmt.Sprintf("Uma passagem completa custa %d unidades e uma passagem subamostrada custa %d. Informe a economia.", full, sub), full-sub,
				fmt.Sprintf("%d - %d = %d.", full, sub, full-sub))
		},
		func() trio {
			n, k := limit(2, 6), limit(2, 5)
			return mk(fmt.Sprintf("Uma subamostra de 1/%d de %d linhas é repetida %d vezes. Informe o total de linhas processadas.", k, n*n, k), n*n,
				fmt.Sprintf("%d linhas por passagem, vezes %d, cobre %d linhas.", n*n/k, k, n*n))
		},
	},
	"optim.matrix_free": {
		func() trio {
			n, cost := limit(10, 50), limit(2, 6)
			return mk(fmt.Sprintf("Um produto matriz-vetor com uma matriz densa %d por %d custa %d operações por entrada. Informe o custo total.", n, n, cost), n*n*cost,
				fmt.Sprintf("%d·%d·%d = %d.", n, n, cost, n*n*cost))
		},
		func() trio {
			a, x := limit(2, 9), limit(1, 9)
			return mk(fmt.Sprintf("Um produto hessiano-vetor para f(x) = a x² / 2 retorna a x. Com a = %d e x = %d, informe o produto.", a, x), a*x,
				fmt.Sprintf("%d·%d = %d.", a, x, a*x))
		},
		func() trio {
			dense, structured := limit(20, 60), limit(2, 9)
			return mk(fmt.Sprintf("Uma representação densa armazena %d entradas e uma estruturada armazena %d. Informe a memória economizada.", dense, structured), dense-structured,
				fmt.Sprintf("%d - %d = %d.", dense, structured, dense-structured))
		},
	},
	"optim.preconditioning": {
		func() trio {
			before, after := limit(20, 90), limit(2, 9)
			return mk(fmt.Sprintf("Um pré-condicionador reduz o número de condição de %d para %d. Informe o fator de melhoria, usando divisão inteira.", before, after), before/after,
				fmt.Sprintf("%d / %d = %d.", before, after, before/after))
		},
		func() trio {
			diag, value := limit(2, 9), limit(1, 9)
			return mk(fmt.Sprintf("Um pré-condicionador diagonal usa a entrada %d. No valor %d, informe o valor escalonado, usando divisão inteira.", diag, value), value/diag,
				fmt.Sprintf("%d / %d = %d.", value, diag, value/diag))
		},
		func() trio {
			iterations, factor := limit(20, 80), limit(2, 5)
			return mk(fmt.Sprintf("O pré-condicionamento reduz o número de iterações pelo fator %d. A partir de %d iterações, informe a nova contagem, usando divisão inteira.", factor, iterations), iterations/factor,
				fmt.Sprintf("%d / %d = %d.", iterations, factor, iterations/factor))
		},
	},
}
