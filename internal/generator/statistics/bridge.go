package statistics

import (
	"fmt"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

// The descriptive and regression concepts added in the bridge pilot change
// question shape at each knowledge point, so every generator reads KPOrdinal:
// the first point asks for the definition or a direct computation, the second
// applies the formula, and the third asks the learner to interpret or choose.

type stdDevGen struct{}

func (g *stdDevGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := bridgeOrdinal(ctx)
	d := 1 + rand.Intn(5)
	k := 5 + rand.Intn(15)
	switch o {
	case 1:
		return generator.Problem{
			Question: fmt.Sprintf("Um conjunto de dados é %d, %d, %d, %d. Qual é o seu desvio padrão populacional? (insira um número)", k-d, k-d, k+d, k+d),
			Answer:   strconv.Itoa(d),
			Explanation: fmt.Sprintf("A média é %d. Cada valor está a %d de distância da média, então a variância populacional é %d e o desvio padrão é %d.",
				k, d, d*d, d),
			Facts: map[string]string{"kind": "population_sd", "answer": strconv.Itoa(d)},
		}
	case 2:
		return generator.Problem{
			Question: fmt.Sprintf("Um conjunto de dados é %d, %d, %d, %d, %d. Qual é a sua variância populacional? (insira um número)", k-2*d, k-d, k, k+d, k+2*d),
			Answer:   strconv.Itoa(2 * d * d),
			Explanation: fmt.Sprintf("A média é %d. Os desvios ao quadrado são %d, %d, 0, %d e %d, cuja média é %d.",
				k, 4*d*d, d*d, d*d, 4*d*d, 2*d*d),
			Facts: map[string]string{"kind": "population_variance", "answer": strconv.Itoa(2 * d * d)},
		}
	default:
		d2 := d + 1 + rand.Intn(3)
		return generator.Problem{
			Question: fmt.Sprintf("O conjunto de dados A é %d, %d, %d, %d. O conjunto de dados B é %d, %d, %d, %d. Qual conjunto tem o maior desvio padrão? (insira 1 para A ou 2 para B)",
				k-d, k-d, k+d, k+d, k-d2, k-d2, k+d2, k+d2),
			Answer: "2",
			Explanation: fmt.Sprintf("Ambos os conjuntos estão centrados em %d. O conjunto A tem dispersão %d e o conjunto B tem dispersão %d, então B tem o maior desvio padrão.",
				k, d, d2),
			Facts: map[string]string{"kind": "compare", "answer": "2"},
		}
	}
}

type boxPlotGen struct{}

func (g *boxPlotGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := bridgeOrdinal(ctx)
	a := 2 + rand.Intn(6)
	step := 2 + rand.Intn(5)
	switch o {
	case 1:
		vals := []int{a, a + step, a + 2*step, a + 3*step, a + 4*step}
		return generator.Problem{
			Question:    fmt.Sprintf("Um conjunto de dados ordenado é %d, %d, %d, %d, %d. Qual é a mediana? (insira um número)", vals[0], vals[1], vals[2], vals[3], vals[4]),
			Answer:      strconv.Itoa(vals[2]),
			Explanation: fmt.Sprintf("Com cinco valores ordenados, a mediana é o terceiro valor, %d.", vals[2]),
			Facts:       map[string]string{"kind": "median", "answer": strconv.Itoa(vals[2])},
		}
	case 2:
		vals := []int{a, a + step, a + 2*step, a + 3*step, a + 4*step, a + 5*step, a + 6*step}
		q1 := vals[1]
		q3 := vals[5]
		return generator.Problem{
			Question: fmt.Sprintf("Um conjunto de dados ordenado é %d, %d, %d, %d, %d, %d, %d. Qual é o intervalo interquartil? (insira um número)",
				vals[0], vals[1], vals[2], vals[3], vals[4], vals[5], vals[6]),
			Answer:      strconv.Itoa(q3 - q1),
			Explanation: fmt.Sprintf("O quartil inferior é %d e o quartil superior é %d, então o intervalo interquartil é %d.", q1, q3, q3-q1),
			Facts:       map[string]string{"kind": "iqr", "answer": strconv.Itoa(q3 - q1)},
		}
	default:
		vals := []int{a, a + step, a + 2*step, a + 3*step, a + 4*step, a + 10*step, a + 11*step}
		q1 := vals[1]
		q3 := vals[5]
		iqr := q3 - q1
		low := q1 - 3*iqr/2
		high := q3 + 3*iqr/2
		outliers := 0
		for _, v := range vals {
			if v < low || v > high {
				outliers++
			}
		}
		return generator.Problem{
			Question: fmt.Sprintf("Um conjunto de dados ordenado é %d, %d, %d, %d, %d, %d, %d. Usando a regra de 1,5 IIQ, quantos valores são atípicos? (insira um número)",
				vals[0], vals[1], vals[2], vals[3], vals[4], vals[5], vals[6]),
			Answer: strconv.Itoa(outliers),
			Explanation: fmt.Sprintf("Os quartis são %d e %d, então IIQ = %d e os limites são %d e %d. Exatamente %d valores estão fora dos limites.",
				q1, q3, iqr, low, high, outliers),
			Facts: map[string]string{"kind": "outliers", "answer": strconv.Itoa(outliers)},
		}
	}
}

type correlationGen struct{}

func (g *correlationGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := bridgeOrdinal(ctx)
	switch o {
	case 1:
		type scenario struct {
			text string
			sign string
			word string
		}
		scenarios := []scenario{
			{"A temperatura externa e as vendas de sorvete tendem a aumentar juntas.", "1", "positiva"},
			{"A idade e a altura de uma criança tendem a aumentar juntas.", "1", "positiva"},
			{"As horas praticadas e o número de erros tendem a variar em direções opostas.", "-1", "negativa"},
			{"O preço de um produto e a quantidade demandada tendem a variar em direções opostas.", "-1", "negativa"},
			{"O tamanho do sapato e a pontuação em um teste de vocabulário não mostram um padrão linear.", "0", "sem relação linear"},
			{"A altura e o primeiro dígito de um número de telefone não mostram um padrão linear.", "0", "sem relação linear"},
			{"Horas estudadas e nota na prova tendem a aumentar juntas.", "1", "positiva"},
			{"Velocidade e tempo de viagem para uma distância fixa tendem a variar em direções opostas.", "-1", "negativa"},
		}
		s := scenarios[rand.Intn(len(scenarios))]
		return generator.Problem{
			Question:    fmt.Sprintf("%s Qual é o sinal do coeficiente de correlação? (digite 1 para positivo, -1 para negativo ou 0 para nenhuma associação linear)", s.text),
			Answer:      s.sign,
			Explanation: fmt.Sprintf("Esta é uma associação %s, então o sinal da correlação é %s.", s.word, s.sign),
			Facts:       map[string]string{"kind": "sign", "answer": s.sign},
		}
	case 2:
		sign := 1
		if rand.Intn(2) == 0 {
			sign = -1
		}
		return generator.Problem{
			Question:    fmt.Sprintf("Cada ponto está exatamente sobre a reta y = %dx + %d. Qual é o coeficiente de correlação? (digite um número)", sign*(1+rand.Intn(4)), 1+rand.Intn(9)),
			Answer:      strconv.Itoa(sign),
			Explanation: fmt.Sprintf("Um ajuste perfeitamente linear dá correlação %d, com o sinal da inclinação.", sign),
			Facts:       map[string]string{"kind": "perfect", "answer": strconv.Itoa(sign)},
		}
	default:
		type triple struct {
			r      string
			sx, sy int
			cov    int
		}
		options := []triple{
			{"0.5", 4, 5, 10},
			{"0.5", 6, 10, 30},
			{"0.5", 8, 15, 60},
			{"-0.5", 4, 5, -10},
			{"-0.5", 6, 10, -30},
			{"-0.5", 8, 15, -60},
			{"0.8", 5, 5, 20},
			{"0.8", 10, 5, 40},
			{"0.8", 5, 10, 40},
			{"-0.8", 5, 5, -20},
			{"-0.8", 10, 5, -40},
			{"-0.8", 5, 10, -40},
		}
		t := options[rand.Intn(len(options))]
		return generator.Problem{
			Question:    fmt.Sprintf("Um conjunto de dados tem correlação r = %s, desvio padrão de x igual a %d e desvio padrão de y igual a %d. Qual é a covariância? (digite um número)", t.r, t.sx, t.sy),
			Answer:      strconv.Itoa(t.cov),
			Explanation: fmt.Sprintf("A covariância é r vezes sx vezes sy: %s x %d x %d = %d.", t.r, t.sx, t.sy, t.cov),
			Facts:       map[string]string{"kind": "covariance", "answer": strconv.Itoa(t.cov)},
		}
	}
}

type leastSquaresGen struct{}

func (g *leastSquaresGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := bridgeOrdinal(ctx)
	x1 := 1 + rand.Intn(6)
	x2 := x1 + 2 + rand.Intn(4)
	m := 1 + rand.Intn(4)
	b := 1 + rand.Intn(10)
	y1 := m*x1 + b
	y2 := m*x2 + b
	switch o {
	case 1:
		return generator.Problem{
			Question:    fmt.Sprintf("A reta de mínimos quadrados passa por (%d, %d) e (%d, %d). Qual é a sua inclinação? (digite um número)", x1, y1, x2, y2),
			Answer:      strconv.Itoa(m),
			Explanation: fmt.Sprintf("Inclinação = (%d - %d) / (%d - %d) = %d.", y2, y1, x2, x1, m),
			Facts:       map[string]string{"kind": "slope", "answer": strconv.Itoa(m)},
		}
	case 2:
		return generator.Problem{
			Question:    fmt.Sprintf("Uma reta de mínimos quadrados tem inclinação %d e passa por (%d, %d). Qual é o seu intercepto em y? (digite um número)", m, x1, y1),
			Answer:      strconv.Itoa(b),
			Explanation: fmt.Sprintf("Usando y = mx + b: %d = %d(%d) + b, então b = %d.", y1, m, x1, b),
			Facts:       map[string]string{"kind": "intercept", "answer": strconv.Itoa(b)},
		}
	default:
		x0 := x2 + 1 + rand.Intn(4)
		y0 := m*x0 + b
		return generator.Problem{
			Question:    fmt.Sprintf("Uma reta ajustada é y = %dx + %d. Qual é o y previsto quando x = %d? (digite um número)", m, b, x0),
			Answer:      strconv.Itoa(y0),
			Explanation: fmt.Sprintf("Substitua x = %d: y = %d(%d) + %d = %d.", x0, m, x0, b, y0),
			Facts:       map[string]string{"kind": "predict", "answer": strconv.Itoa(y0)},
		}
	}
}

type chiSquareIndependenceGen struct{}

func (g *chiSquareIndependenceGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := bridgeOrdinal(ctx)
	switch o {
	case 1:
		r := 2 + rand.Intn(3)
		c := 2 + rand.Intn(3)
		return generator.Problem{
			Question:    fmt.Sprintf("Uma tabela de contingência tem %d linhas e %d colunas. Quantos graus de liberdade o teste de independência qui-quadrado usa? (digite um número)", r, c),
			Answer:      strconv.Itoa((r - 1) * (c - 1)),
			Explanation: fmt.Sprintf("Graus de liberdade = (l - 1)(c - 1) = (%d - 1)(%d - 1) = %d.", r, c, (r-1)*(c-1)),
			Facts:       map[string]string{"kind": "df", "answer": strconv.Itoa((r - 1) * (c - 1))},
		}
	case 2:
		n := 20 * (2 + rand.Intn(4))
		row := 4 * (2 + rand.Intn(5))
		col := 5 * (2 + rand.Intn(5))
		expected := row * col / n
		return generator.Problem{
			Question:    fmt.Sprintf("Uma tabela tem contagem total %d. Uma linha totaliza %d e uma coluna totaliza %d. Qual é a contagem esperada nessa célula? (digite um número)", n, row, col),
			Answer:      strconv.Itoa(expected),
			Explanation: fmt.Sprintf("Contagem esperada = (total da linha x total da coluna) / total = (%d x %d) / %d = %d.", row, col, n, expected),
			Facts:       map[string]string{"kind": "expected", "answer": strconv.Itoa(expected)},
		}
	default:
		e := 2 + rand.Intn(6)
		k := 1 + rand.Intn(3)
		observed := e + k*e
		contrib := k * k * e
		return generator.Problem{
			Question:    fmt.Sprintf("Uma célula tem contagem observada %d e contagem esperada %d. Qual é a sua contribuição para o qui-quadrado? (digite um número)", observed, e),
			Answer:      strconv.Itoa(contrib),
			Explanation: fmt.Sprintf("Contribuição = (O - E)^2 / E = (%d - %d)^2 / %d = %d.", observed, e, e, contrib),
			Facts:       map[string]string{"kind": "contribution", "answer": strconv.Itoa(contrib)},
		}
	}
}

type studyDesignGen struct{}

func (g *studyDesignGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := bridgeOrdinal(ctx)
	switch o {
	case 1:
		groups := 2 + rand.Intn(4)
		per := 5 + rand.Intn(20)
		return generator.Problem{
			Question:    fmt.Sprintf("Um experimento tem %d grupos de tratamento com %d participantes em cada grupo. Quantos participantes há no estudo? (digite um número)", groups, per),
			Answer:      strconv.Itoa(groups * per),
			Explanation: fmt.Sprintf("Total de participantes = %d grupos x %d por grupo = %d.", groups, per, groups*per),
			Facts:       map[string]string{"kind": "total", "answer": strconv.Itoa(groups * per)},
		}
	case 2:
		groups := 2 + rand.Intn(4)
		blocks := 2 + rand.Intn(4)
		return generator.Problem{
			Question:    fmt.Sprintf("Um delineamento em blocos casualizados tem %d tratamentos e %d blocos. Quantas células de tratamento-bloco existem? (digite um número)", groups, blocks),
			Answer:      strconv.Itoa(groups * blocks),
			Explanation: fmt.Sprintf("Cada tratamento aparece uma vez em cada bloco, então há %d x %d = %d células.", groups, blocks, groups*blocks),
			Facts:       map[string]string{"kind": "cells", "answer": strconv.Itoa(groups * blocks)},
		}
	default:
		stratum := 40 * (2 + rand.Intn(4))
		population := 4 * stratum
		sample := 4 * (5 + rand.Intn(10))
		alloc := sample / 4
		return generator.Problem{
			Question:    fmt.Sprintf("Uma população de %d é dividida em quatro estratos iguais. Uma amostra de %d é alocada proporcionalmente. Quantas pessoas são amostradas de um estrato? (digite um número)", population, sample),
			Answer:      strconv.Itoa(alloc),
			Explanation: fmt.Sprintf("Cada estrato é um quarto da população, então recebe um quarto da amostra: %d / 4 = %d.", sample, alloc),
			Facts:       map[string]string{"kind": "allocation", "answer": strconv.Itoa(alloc)},
		}
	}
}

type samplingMethodsGen struct{}

func (g *samplingMethodsGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := bridgeOrdinal(ctx)
	switch o {
	case 1:
		n := 100 * (2 + rand.Intn(4))
		k := 5 * (2 + rand.Intn(4))
		return generator.Problem{
			Question:    fmt.Sprintf("Uma lista de %d pessoas é amostrada sistematicamente tomando cada %dª pessoa. Quantas pessoas são selecionadas? (digite um número)", n, k),
			Answer:      strconv.Itoa(n / k),
			Explanation: fmt.Sprintf("O intervalo de amostragem é %d, então o número selecionado é %d / %d = %d.", k, n, k, n/k),
			Facts:       map[string]string{"kind": "systematic", "answer": strconv.Itoa(n / k)},
		}
	case 2:
		n := 100 * (2 + rand.Intn(4))
		k := 5 * (2 + rand.Intn(4))
		return generator.Problem{
			Question:    fmt.Sprintf("Uma população de %d é dividida em conglomerados de %d. Uma amostra por conglomerados seleciona 3 conglomerados. Quantas pessoas são selecionadas? (digite um número)", n, k),
			Answer:      strconv.Itoa(3 * k),
			Explanation: fmt.Sprintf("Cada conglomerado selecionado contribui com %d pessoas, então 3 conglomerados contribuem com 3 x %d = %d.", k, k, 3*k),
			Facts:       map[string]string{"kind": "cluster", "answer": strconv.Itoa(3 * k)},
		}
	default:
		total := 200 * (2 + rand.Intn(4))
		part := total / 4
		sample := 40 * (2 + rand.Intn(4))
		alloc := part * sample / total
		return generator.Problem{
			Question:    fmt.Sprintf("Uma população de %d tem um estrato de %d. Uma amostra proporcional de %d é retirada. Quantas pessoas vêm desse estrato? (digite um número)", total, part, sample),
			Answer:      strconv.Itoa(alloc),
			Explanation: fmt.Sprintf("O estrato é um quarto da população, então fornece um quarto da amostra: %d / 4 = %d.", sample, alloc),
			Facts:       map[string]string{"kind": "stratified", "answer": strconv.Itoa(alloc)},
		}
	}
}

func bridgeOrdinal(ctx generator.GeneratorContext) int {
	if ctx.KPOrdinal >= 1 && ctx.KPOrdinal <= 3 {
		return ctx.KPOrdinal
	}
	return 1 + rand.Intn(3)
}
