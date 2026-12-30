package numerical

import (
	"fmt"
	"math"
	"math/rand"
	"strconv"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
)

// Concepts added by the 2026 content expansion. Each one chooses its
// knowledge point from GeneratorContext.KPOrdinal so the question matches
// the section of the lesson the learner is reading.
var numaBridgeKinds = map[string]string{
	"numa.linear.cholesky":            "cholesky",
	"numa.interp.hermite":             "hermite",
	"numa.linear.sor":                 "sor",
	"numa.linear.iter_convergence":    "iter_convergence",
	"numa.linear.qr_algorithm":        "qr_algorithm",
	"numa.linear.cg":                  "cg",
	"numa.fourier.fft":                "fft",
	"numa.integration.monte_carlo":    "monte_carlo",
	"numa.least_squares.gauss_newton": "gauss_newton",
}

type numaBridgeGen struct{ kind string }

func (g *numaBridgeGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := ctx.KPOrdinal
	if o < 1 || o > 3 {
		o = 1 + rand.Intn(3)
	}
	switch g.kind {
	case "cholesky":
		return choleskyProblem(o)
	case "hermite":
		return hermiteProblem(o)
	case "sor":
		return sorProblem(o)
	case "iter_convergence":
		return iterConvergenceProblem(o)
	case "qr_algorithm":
		return qrAlgorithmProblem(o)
	case "cg":
		return conjugateGradientProblem(o)
	case "fft":
		return fftProblem(o)
	case "monte_carlo":
		return monteCarloProblem(o)
	default:
		return gaussNewtonProblem(o)
	}
}

func numaBridgeProblem(o int, question, answer, explanation string) generator.Problem {
	return generator.Problem{
		Question:    question,
		Answer:      answer,
		Explanation: explanation,
		Facts:       map[string]string{"answer": answer},
		KPOrdinal:   o,
	}
}

func numaBridgeDecimal(v float64, places int) string {
	s := strconv.FormatFloat(v, 'f', places, 64)
	for len(s) > 0 && s[len(s)-1] == '0' {
		s = s[:len(s)-1]
	}
	if len(s) > 0 && s[len(s)-1] == '.' {
		s = s[:len(s)-1]
	}
	if s == "-0" {
		s = "0"
	}
	return s
}

func choleskyProblem(o int) generator.Problem {
	switch o {
	case 1:
		k := 1 + rand.Intn(6)
		b := 1 + rand.Intn(5)
		return numaBridgeProblem(o,
			fmt.Sprintf("Uma matriz simétrica positiva definida tem a = %d e b = %d em sua primeira linha [[a, b], [b, c]]. Qual é a entrada (1,1) de seu fator de Cholesky L? (digite um número)", k*k, b),
			strconv.Itoa(k),
			fmt.Sprintf("A primeira entrada da diagonal é a raiz quadrada de a, e sqrt(%d) = %d.", k*k, k))
	case 2:
		k := 1 + rand.Intn(6)
		l := 1 + rand.Intn(5)
		return numaBridgeProblem(o,
			fmt.Sprintf("Para A = [[%d, %d], [%d, c]] com um c adequado, qual é a entrada (2,1) do fator de Cholesky L? (digite um número)", k*k, k*l, k*l),
			strconv.Itoa(l),
			fmt.Sprintf("A entrada (2,1) é b dividido por sqrt(a), então %d / %d = %d.", k*l, k, l))
	default:
		k := 1 + rand.Intn(6)
		l := 1 + rand.Intn(5)
		j := 1 + rand.Intn(5)
		c := l*l + j*j
		return numaBridgeProblem(o,
			fmt.Sprintf("Para A = [[%d, %d], [%d, %d]], qual é a entrada (2,2) do fator de Cholesky L? (digite um número)", k*k, k*l, k*l, c),
			strconv.Itoa(j),
			fmt.Sprintf("A entrada (2,2) é sqrt(c - l21^2) = sqrt(%d - %d) = %d.", c, l*l, j))
	}
}

func hermiteProblem(o int) generator.Problem {
	switch o {
	case 1:
		a := rand.Intn(10)
		b := rand.Intn(10)
		c := rand.Intn(6)
		d := rand.Intn(6)
		y0 := 2 * a
		y1 := 2 * b
		m0 := 8 * c
		m1 := 8 * d
		ans := a + b + c - d
		return numaBridgeProblem(o,
			fmt.Sprintf("Um interpolante cúbico de Hermite tem y(0) = %d, y(1) = %d, y'(0) = %d e y'(1) = %d. Qual é y(1/2)? (digite um número)", y0, y1, m0, m1),
			strconv.Itoa(ans),
			fmt.Sprintf("No ponto médio o valor é (y0+y1)/2 + (m0-m1)/8 = %d + %d = %d.", a+b, c-d, ans))
	case 2:
		n := 2 + rand.Intn(7)
		return numaBridgeProblem(o,
			fmt.Sprintf("A interpolação de Hermite casa um valor e uma primeira derivada em cada um de %d nós. Quantas condições isso impõe? (digite um número)", n),
			strconv.Itoa(2*n),
			fmt.Sprintf("Cada nó fornece duas condições, então %d nós fornecem %d condições.", n, 2*n))
	default:
		n := 2 + rand.Intn(7)
		return numaBridgeProblem(o,
			fmt.Sprintf("A interpolação de Hermite casa um valor e uma primeira derivada em cada um de %d nós distintos. Qual é o grau do polinômio interpolador? (digite um número)", n),
			strconv.Itoa(2*n-1),
			fmt.Sprintf("Há %d condições, então o polinômio tem grau no máximo %d - 1 = %d.", 2*n, 2*n, 2*n-1))
	}
}

func sorProblem(o int) generator.Problem {
	switch o {
	case 1:
		old := rand.Intn(11)
		gs := old + 1 + rand.Intn(5)
		ws := []float64{0.5, 1.0, 1.5, 1.8}
		w := ws[rand.Intn(len(ws))]
		ans := (1-w)*float64(old) + w*float64(gs)
		return numaBridgeProblem(o,
			fmt.Sprintf("Uma varredura SOR tem valor antigo %d, valor de Gauss-Seidel %d e parâmetro de relaxação ômega = %s. Qual é o valor atualizado? (digite um decimal)", old, gs, numaBridgeDecimal(w, 2)),
			numaBridgeDecimal(ans, 2),
			fmt.Sprintf("A atualização é (1-ômega)x_antigo + ômega x_gs = %s.", numaBridgeDecimal(ans, 2)))
	case 2:
		rhos := []float64{0, 0.25, 0.3, 0.4, 0.6, 0.7, 0.8, 0.9}
		rho := rhos[rand.Intn(len(rhos))]
		opt := 2 / (1 + math.Sqrt(1-rho*rho))
		return numaBridgeProblem(o,
			fmt.Sprintf("A matriz de iteração de Jacobi tem raio espectral %s. Qual é o parâmetro de relaxação SOR ótimo? (digite um decimal)", numaBridgeDecimal(rho, 1)),
			numaBridgeDecimal(opt, 4),
			fmt.Sprintf("ômega = 2 / (1 + sqrt(1 - rho^2)) = %s.", numaBridgeDecimal(opt, 4)))
	default:
		values := []float64{0.5, 1.0, 1.5, 1.9, 2.0, 2.5}
		rand.Shuffle(len(values), func(i, j int) { values[i], values[j] = values[j], values[i] })
		chosen := values[:4]
		count := 0
		parts := make([]string, 0, len(chosen))
		for _, v := range chosen {
			if v > 0 && v < 2 {
				count++
			}
			parts = append(parts, numaBridgeDecimal(v, 1))
		}
		return numaBridgeProblem(o,
			fmt.Sprintf("Para quantos desses parâmetros de relaxação o SOR converge em todo sistema simétrico positivo definido? %s (digite um número)", strings.Join(parts, ", ")),
			strconv.Itoa(count),
			fmt.Sprintf("%d dos quatro valores estão estritamente entre 0 e 2.", count))
	}
}

func iterConvergenceProblem(o int) generator.Problem {
	switch o {
	case 1:
		rhos := []float64{0.5, 0.1, 0.2, 0.25}
		rho := rhos[rand.Intn(len(rhos))]
		n := 2 + rand.Intn(4)
		err := math.Pow(rho, float64(n))
		return numaBridgeProblem(o,
			fmt.Sprintf("Uma iteração tem raio espectral %s. Por qual fator o erro é multiplicado após %d iterações? (digite um decimal)", numaBridgeDecimal(rho, 2), n),
			numaBridgeDecimal(err, 6),
			fmt.Sprintf("O fator é rho^n = %s^%d = %s.", numaBridgeDecimal(rho, 2), n, numaBridgeDecimal(err, 6)))
	case 2:
		rhos := []float64{0.5, 0.1, 0.2, 0.25}
		rho := rhos[rand.Intn(len(rhos))]
		k := 2 + rand.Intn(5)
		need := int(math.Ceil(float64(k) / math.Log10(1/rho)))
		return numaBridgeProblem(o,
			fmt.Sprintf("Uma iteração tem raio espectral %s. Quantas iterações são necessárias para reduzir o erro por um fator de 10^%d? (digite um número)", numaBridgeDecimal(rho, 2), k),
			strconv.Itoa(need),
			fmt.Sprintf("Resolva rho^n <= 10^-%d, então n = ceil(%d / log10(1/rho)) = %d.", k, k, need))
	default:
		values := []float64{0.1, 0.2, 0.5, 0.8, 0.9, 1.0, 1.1, 1.5}
		rand.Shuffle(len(values), func(i, j int) { values[i], values[j] = values[j], values[i] })
		chosen := values[:5]
		count := 0
		parts := make([]string, 0, len(chosen))
		for _, v := range chosen {
			if v < 1 {
				count++
			}
			parts = append(parts, numaBridgeDecimal(v, 1))
		}
		return numaBridgeProblem(o,
			fmt.Sprintf("Quantos desses raios espectrais garantem a convergência da iteração? %s (digite um número)", strings.Join(parts, ", ")),
			strconv.Itoa(count),
			fmt.Sprintf("%d dos cinco raios são estritamente menores que 1.", count))
	}
}

func qrAlgorithmProblem(o int) generator.Problem {
	a := 1 + rand.Intn(9)
	d := 1 + rand.Intn(9)
	b := 1 + rand.Intn(9)
	large := a
	if d > large {
		large = d
	}
	switch o {
	case 1:
		return numaBridgeProblem(o,
			fmt.Sprintf("O algoritmo QR é aplicado à matriz triangular superior [[%d, %d], [0, %d]]. Qual é o seu autovalor maior? (digite um número)", a, b, d),
			strconv.Itoa(large),
			fmt.Sprintf("Os autovalores de uma matriz triangular superior são suas entradas diagonais, então o maior é max(%d, %d) = %d.", a, d, large))
	case 2:
		return numaBridgeProblem(o,
			fmt.Sprintf("O algoritmo QR é aplicado à matriz triangular superior [[%d, %d], [0, %d]]. Qual é o produto de seus autovalores? (digite um número)", a, b, d),
			strconv.Itoa(a*d),
			fmt.Sprintf("O produto é o determinante, e para uma matriz triangular isso é %d x %d = %d.", a, d, a*d))
	default:
		return numaBridgeProblem(o,
			fmt.Sprintf("O algoritmo QR é aplicado à matriz triangular superior [[%d, %d], [0, %d]]. Qual é a soma de seus autovalores? (digite um número)", a, b, d),
			strconv.Itoa(a+d),
			fmt.Sprintf("A soma é o traço, e para uma matriz triangular isso é %d + %d = %d.", a, d, a+d))
	}
}

func conjugateGradientProblem(o int) generator.Problem {
	switch o {
	case 1:
		a := 1 + rand.Intn(6)
		b := 1 + rand.Intn(6)
		p := rand.Intn(7) - 3
		q := rand.Intn(7) - 3
		if p == 0 && q == 0 {
			q = 1
		}
		ans := a*p*p + b*q*q
		return numaBridgeProblem(o,
			fmt.Sprintf("Para A = [[%d, 0], [0, %d]] e x = (%d, %d), qual é a forma quadrática x^T A x? (digite um número)", a, b, p, q),
			strconv.Itoa(ans),
			fmt.Sprintf("A forma é %d x %d^2 + %d x %d^2 = %d.", a, p, b, q, ans))
	case 2:
		a := 1 + rand.Intn(9)
		b := 1 + rand.Intn(9)
		if a == b {
			b = a%9 + 1
		}
		lo, hi := a, b
		if lo > hi {
			lo, hi = hi, lo
		}
		return numaBridgeProblem(o,
			fmt.Sprintf("Uma matriz diagonal tem entradas diagonais %d e %d. Qual é o seu número de condição? (digite um decimal)", lo, hi),
			numaBridgeDecimal(float64(hi)/float64(lo), 4),
			fmt.Sprintf("O número de condição é o maior autovalor dividido pelo menor, %d / %d = %s.", hi, lo, numaBridgeDecimal(float64(hi)/float64(lo), 4)))
	default:
		n := 2 + rand.Intn(9)
		return numaBridgeProblem(o,
			fmt.Sprintf("O gradiente conjugado é aplicado a um sistema simétrico positivo definido de ordem %d em aritmética exata. Em no máximo quantas iterações ele atinge a solução? (digite um número)", n),
			strconv.Itoa(n),
			fmt.Sprintf("O método é exato após no máximo n = %d iterações.", n))
	}
}

func fftProblem(o int) generator.Problem {
	k := 1 + rand.Intn(6)
	n := 1 << k
	switch o {
	case 1:
		return numaBridgeProblem(o,
			fmt.Sprintf("Uma transformada rápida de Fourier radix-2 tem comprimento %d. Quantas borboletas são realizadas em um estágio? (digite um número)", n),
			strconv.Itoa(n/2),
			fmt.Sprintf("Cada estágio emparelha as entradas, então usa n/2 = %d borboletas.", n/2))
	case 2:
		return numaBridgeProblem(o,
			fmt.Sprintf("Uma transformada rápida de Fourier radix-2 tem comprimento %d. Qual é o número total de estágios? (digite um número)", n),
			strconv.Itoa(k),
			fmt.Sprintf("O comprimento é 2^%d, então há %d estágios.", k, k))
	default:
		return numaBridgeProblem(o,
			fmt.Sprintf("Uma transformada rápida de Fourier radix-2 tem comprimento %d. Quantas multiplicações complexas ela usa, até o termo dominante n log2(n)? (digite um número)", n),
			strconv.Itoa(n*k),
			fmt.Sprintf("A contagem dominante é n log2(n) = %d x %d = %d.", n, k, n*k))
	}
}

func monteCarloProblem(o int) generator.Problem {
	k := 2 + rand.Intn(5)
	n := k * k
	s := 1 + rand.Intn(5)
	switch o {
	case 1:
		return numaBridgeProblem(o,
			fmt.Sprintf("Uma estimativa de Monte Carlo usa %d amostras e o integrando tem desvio padrão %d. Qual é o erro padrão? (digite um número)", n, s*k),
			strconv.Itoa(s),
			fmt.Sprintf("O erro padrão é sigma/sqrt(n) = %d / %d = %d.", s*k, k, s))
	case 2:
		return numaBridgeProblem(o,
			fmt.Sprintf("Uma estimativa de Monte Carlo usa %d amostras e o integrando tem desvio padrão %d. Qual é a variância do estimador? (digite um número)", n, s*k),
			strconv.Itoa(s*s),
			fmt.Sprintf("A variância é sigma^2/n = %d / %d = %d.", s*s*k*k, n, s*s))
	default:
		factor := 2 + rand.Intn(5)
		mult := factor * factor
		return numaBridgeProblem(o,
			fmt.Sprintf("Usar %d vezes mais amostras de Monte Carlo reduz o erro padrão por qual fator? (digite um número)", mult),
			strconv.Itoa(factor),
			fmt.Sprintf("O erro escala como 1/sqrt(n), então multiplicar n por %d divide o erro por sqrt(%d) = %d.", mult, mult, factor))
	}
}

func gaussNewtonProblem(o int) generator.Problem {
	m := 3 + rand.Intn(10)
	n := 2 + rand.Intn(7)
	switch o {
	case 1:
		return numaBridgeProblem(o,
			fmt.Sprintf("Um problema de mínimos quadrados não linear tem %d resíduos e %d parâmetros. Quantas entradas o jacobiano tem? (digite um número)", m, n),
			strconv.Itoa(m*n),
			fmt.Sprintf("O jacobiano tem uma linha por resíduo e uma coluna por parâmetro, então tem %d x %d = %d entradas.", m, n, m*n))
	case 2:
		return numaBridgeProblem(o,
			fmt.Sprintf("Um problema de mínimos quadrados não linear tem %d resíduos e %d parâmetros. O passo de Gauss-Newton resolve um sistema normal construído a partir de J^T J. Qual é a sua ordem? (digite um número)", m, n),
			strconv.Itoa(n),
			fmt.Sprintf("J^T J é n por n, e aqui n = %d.", n))
	default:
		return numaBridgeProblem(o,
			fmt.Sprintf("Um problema de mínimos quadrados não linear tem %d resíduos e %d parâmetros. Formar J^T J custa cerca de m n^2 multiplicações. Qual é essa contagem? (digite um número)", m, n),
			strconv.Itoa(m*n*n),
			fmt.Sprintf("O custo é m n^2 = %d x %d^2 = %d.", m, n, m*n*n))
	}
}
