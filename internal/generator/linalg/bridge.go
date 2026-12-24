package linalg

import (
	"fmt"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

func linalgBridgeOrdinal(ctx generator.GeneratorContext) int {
	if ctx.KPOrdinal >= 1 && ctx.KPOrdinal <= 3 {
		return ctx.KPOrdinal
	}
	return 1 + rand.Intn(3)
}

func linalgBridgeProblem(ordinal int, question, answer, explanation string, facts map[string]string) generator.Problem {
	return generator.Problem{
		Question:    question,
		Answer:      answer,
		Explanation: explanation,
		Facts:       facts,
		KPOrdinal:   ordinal,
	}
}

type rowReductionGen struct{}

func (g *rowReductionGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := linalgBridgeOrdinal(ctx)
	switch o {
	case 1:
		a := 1 + rand.Intn(5)
		b := 1 + rand.Intn(5)
		c := 1 + rand.Intn(5)
		d := 1 + rand.Intn(5)
		k := 2 + rand.Intn(3)
		ans := c + k*a
		return linalgBridgeProblem(o,
			fmt.Sprintf("A matriz [[%d, %d], [%d, %d]] é alterada substituindo R2 por R2 + %d R1. Qual é a nova entrada na linha 2, coluna 1? (digite um número)", a, b, c, d, k),
			strconv.Itoa(ans),
			fmt.Sprintf("A operação soma %d vezes a entrada %d da primeira linha à entrada antiga %d, resultando em %d + %d x %d = %d.", k, a, c, c, k, a, ans),
			map[string]string{"kind": "row_operation", "answer": strconv.Itoa(ans)},
		)
	case 2:
		rank := 1 + rand.Intn(3)
		var m [3][3]int
		for i := 0; i < rank; i++ {
			m[i][i] = 1
			for j := i + 1; j < 3; j++ {
				m[i][j] = rand.Intn(5)
			}
		}
		return linalgBridgeProblem(o,
			fmt.Sprintf("Quantos pivôs tem a matriz escalonada [[%d, %d, %d], [%d, %d, %d], [%d, %d, %d]]? (digite um número)",
				m[0][0], m[0][1], m[0][2], m[1][0], m[1][1], m[1][2], m[2][0], m[2][1], m[2][2]),
			strconv.Itoa(rank),
			fmt.Sprintf("A matriz tem %d entradas principais não nulas, então tem %d pivôs e posto %d.", rank, rank, rank),
			map[string]string{"kind": "pivot_count", "answer": strconv.Itoa(rank)},
		)
	default:
		x := 1 + rand.Intn(6)
		y := 1 + rand.Intn(6)
		return linalgBridgeProblem(o,
			fmt.Sprintf("Um sistema tem forma escalonada reduzida por linhas [[1, 0, %d], [0, 1, %d]]. Quanto é x? (digite um número)", x, y),
			strconv.Itoa(x),
			fmt.Sprintf("A primeira linha diz x = %d e a segunda linha diz y = %d.", x, y),
			map[string]string{"kind": "read_solution", "answer": strconv.Itoa(x)},
		)
	}
}

type fundamentalSubspacesGen struct{}

func (g *fundamentalSubspacesGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := linalgBridgeOrdinal(ctx)
	m := 2 + rand.Intn(4)
	n := 2 + rand.Intn(4)
	maxRank := m
	if n < maxRank {
		maxRank = n
	}
	rank := 1 + rand.Intn(maxRank)
	switch o {
	case 1:
		return linalgBridgeProblem(o,
			fmt.Sprintf("Uma matriz %d por %d tem posto %d. Qual é a dimensão do seu espaço coluna? (digite um número)", m, n, rank),
			strconv.Itoa(rank),
			fmt.Sprintf("O espaço coluna tem dimensão igual ao posto, que é %d.", rank),
			map[string]string{"kind": "column_space", "answer": strconv.Itoa(rank)},
		)
	case 2:
		ans := m - rank
		return linalgBridgeProblem(o,
			fmt.Sprintf("Uma matriz %d por %d tem posto %d. Qual é a dimensão do seu espaço nulo à esquerda? (digite um número)", m, n, rank),
			strconv.Itoa(ans),
			fmt.Sprintf("O espaço nulo à esquerda está em R^%d e tem dimensão %d - %d = %d.", m, m, rank, ans),
			map[string]string{"kind": "left_null_space", "answer": strconv.Itoa(ans)},
		)
	default:
		ans := n - rank
		return linalgBridgeProblem(o,
			fmt.Sprintf("Uma matriz %d por %d tem posto %d. Qual é a sua nulidade? (digite um número)", m, n, rank),
			strconv.Itoa(ans),
			fmt.Sprintf("A nulidade é o número de colunas menos o posto: %d - %d = %d.", n, rank, ans),
			map[string]string{"kind": "nullity", "answer": strconv.Itoa(ans)},
		)
	}
}

type gramSchmidtGen struct{}

func (g *gramSchmidtGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := linalgBridgeOrdinal(ctx)
	a := 1 + rand.Intn(5)
	b := 1 + rand.Intn(5)
	c := 1 + rand.Intn(6)
	d := 1 + rand.Intn(6)
	switch o {
	case 1:
		ans := c*a + d*b
		return linalgBridgeProblem(o,
			fmt.Sprintf("Sejam v1 = (%d, %d) e v2 = (%d, %d). Quanto é v2 escalar v1? (digite um número)", a, b, c, d),
			strconv.Itoa(ans),
			fmt.Sprintf("O produto escalar é %d x %d + %d x %d = %d, o numerador do coeficiente de projeção.", c, a, d, b, ans),
			map[string]string{"kind": "dot_product", "answer": strconv.Itoa(ans)},
		)
	case 2:
		ans := a*a + b*b
		return linalgBridgeProblem(o,
			fmt.Sprintf("Seja v1 = (%d, %d). Quanto é v1 escalar v1, o denominador do coeficiente de projeção? (digite um número)", a, b),
			strconv.Itoa(ans),
			fmt.Sprintf("O comprimento ao quadrado é %d^2 + %d^2 = %d.", a, b, ans),
			map[string]string{"kind": "squared_length", "answer": strconv.Itoa(ans)},
		)
	default:
		k := 1 + rand.Intn(4)
		ans := a*a + b*b
		return linalgBridgeProblem(o,
			fmt.Sprintf("Sejam u = (%d, %d) e v = %d u + (%d, %d), onde o vetor somado é perpendicular a u. Qual é o comprimento ao quadrado da componente de v ortogonal a u? (digite um número)", a, b, k, -b, a),
			strconv.Itoa(ans),
			fmt.Sprintf("A componente perpendicular é (%d, %d), cujo comprimento ao quadrado é %d^2 + %d^2 = %d.", -b, a, b, a, ans),
			map[string]string{"kind": "orthogonal_norm", "answer": strconv.Itoa(ans)},
		)
	}
}

type transformMatrixGen struct{}

func (g *transformMatrixGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := linalgBridgeOrdinal(ctx)
	a := 1 + rand.Intn(5)
	b := 1 + rand.Intn(5)
	c := 1 + rand.Intn(5)
	d := 1 + rand.Intn(5)
	switch o {
	case 1:
		if rand.Intn(2) == 0 {
			return linalgBridgeProblem(o,
				fmt.Sprintf("Uma transformação linear leva e1 em (%d, %d) e e2 em (%d, %d). Qual é a entrada na linha 1, coluna 1 da sua matriz padrão? (digite um número)", a, b, c, d),
				strconv.Itoa(a),
				fmt.Sprintf("A primeira coluna é a imagem de e1, então a entrada de cima é %d.", a),
				map[string]string{"kind": "matrix_entry", "answer": strconv.Itoa(a)},
			)
		}
		return linalgBridgeProblem(o,
			fmt.Sprintf("Uma transformação linear envia e1 para (%d, %d) e e2 para (%d, %d). Qual é a entrada na linha 2, coluna 1 de sua matriz padrão? (digite um número)", a, b, c, d),
			strconv.Itoa(b),
			fmt.Sprintf("A primeira coluna é a imagem de e1, então sua segunda entrada é %d.", b),
			map[string]string{"kind": "matrix_entry", "answer": strconv.Itoa(b)},
		)
	case 2:
		x := 1 + rand.Intn(4)
		y := 1 + rand.Intn(4)
		first := a*x + b*y
		second := c*x + d*y
		if rand.Intn(2) == 0 {
			return linalgBridgeProblem(o,
				fmt.Sprintf("A matriz [[%d, %d], [%d, %d]] age sobre (%d, %d). Qual é a primeira componente da imagem? (digite um número)", a, b, c, d, x, y),
				strconv.Itoa(first),
				fmt.Sprintf("A primeira componente é %d x %d + %d x %d = %d.", a, x, b, y, first),
				map[string]string{"kind": "image_component", "answer": strconv.Itoa(first)},
			)
		}
		return linalgBridgeProblem(o,
			fmt.Sprintf("A matriz [[%d, %d], [%d, %d]] age sobre (%d, %d). Qual é a segunda componente da imagem? (digite um número)", a, b, c, d, x, y),
			strconv.Itoa(second),
			fmt.Sprintf("A segunda componente é %d x %d + %d x %d = %d.", c, x, d, y, second),
			map[string]string{"kind": "image_component", "answer": strconv.Itoa(second)},
		)
	default:
		if rand.Intn(2) == 0 {
			ans := a*d - b*c
			return linalgBridgeProblem(o,
				fmt.Sprintf("Uma transformação linear tem matriz padrão [[%d, %d], [%d, %d]]. Qual é o seu determinante? (digite um número)", a, b, c, d),
				strconv.Itoa(ans),
				fmt.Sprintf("O determinante é %d x %d - %d x %d = %d.", a, d, b, c, ans),
				map[string]string{"kind": "determinant", "answer": strconv.Itoa(ans)},
			)
		}
		ans := a + d
		return linalgBridgeProblem(o,
			fmt.Sprintf("Uma transformação linear tem matriz padrão [[%d, %d], [%d, %d]]. Qual é o seu traço? (digite um número)", a, b, c, d),
			strconv.Itoa(ans),
			fmt.Sprintf("O traço é a soma das entradas da diagonal: %d + %d = %d.", a, d, ans),
			map[string]string{"kind": "trace", "answer": strconv.Itoa(ans)},
		)
	}
}

type eigenspaceGen struct{}

func (g *eigenspaceGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := linalgBridgeOrdinal(ctx)
	switch o {
	case 1:
		a := 1 + rand.Intn(4)
		b := 1 + rand.Intn(4)
		lambda := a
		if rand.Intn(2) == 0 {
			lambda = b
		}
		count := 0
		if a == lambda {
			count++
		}
		if b == lambda {
			count++
		}
		return linalgBridgeProblem(o,
			fmt.Sprintf("A matriz diagonal [[%d, 0], [0, %d]] tem autovalor %d. Qual é a dimensão do seu autoespaço? (digite um número)", a, b, lambda),
			strconv.Itoa(count),
			fmt.Sprintf("O autovalor aparece %d vez%s na diagonal, então o autoespaço tem dimensão %d.", count, plural(count), count),
			map[string]string{"kind": "eigenspace_dimension", "answer": strconv.Itoa(count)},
		)
	case 2:
		n := 3 + rand.Intn(3)
		rank := 1 + rand.Intn(n-1)
		ans := n - rank
		return linalgBridgeProblem(o,
			fmt.Sprintf("Uma matriz %d por %d tem autovalor lambda, e a matriz A - lambda I tem posto %d. Qual é a multiplicidade geométrica de lambda? (digite um número)", n, n, rank),
			strconv.Itoa(ans),
			fmt.Sprintf("O autoespaço tem dimensão %d - %d = %d.", n, rank, ans),
			map[string]string{"kind": "geometric_multiplicity", "answer": strconv.Itoa(ans)},
		)
	default:
		a := 1 + rand.Intn(3)
		b := 1 + rand.Intn(3)
		p := 1 + rand.Intn(3)
		q := 1 + rand.Intn(2)
		if a == b {
			b = a%3 + 1
		}
		return linalgBridgeProblem(o,
			fmt.Sprintf("Uma matriz 3 por 3 tem polinômio característico (t - %d)^%d (t - %d)^%d. Qual é a multiplicidade algébrica do autovalor %d? (digite um número)", a, p, b, q, a),
			strconv.Itoa(p),
			fmt.Sprintf("O expoente do fator (t - %d) é %d, então a multiplicidade algébrica é %d.", a, p, p),
			map[string]string{"kind": "algebraic_multiplicity", "answer": strconv.Itoa(p)},
		)
	}
}

func plural(n int) string {
	if n == 1 {
		return ""
	}
	return "s"
}

type homogeneousSystemsGen struct{}

func (g *homogeneousSystemsGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := linalgBridgeOrdinal(ctx)
	switch o {
	case 1:
		a := 1 + rand.Intn(5)
		b := 1 + rand.Intn(5)
		c := 1 + rand.Intn(5)
		d := 1 + rand.Intn(5)
		det := a*d - b*c
		return linalgBridgeProblem(o,
			fmt.Sprintf("Para A = [[%d, %d], [%d, %d]], o sistema A x = 0 tem solução não trivial exatamente quando det A = 0. Qual é det A? (digite um número)", a, b, c, d),
			strconv.Itoa(det),
			fmt.Sprintf("det A = (%d)(%d) - (%d)(%d) = %d.", a, d, b, c, det),
			map[string]string{"kind": "determinant", "answer": strconv.Itoa(det)},
		)
	case 2:
		n := 2 + rand.Intn(4)
		rank := 1 + rand.Intn(n)
		nullity := n - rank
		return linalgBridgeProblem(o,
			fmt.Sprintf("Um sistema homogêneo tem %d variáveis e matriz de coeficientes de posto %d. Qual é a dimensão do seu espaço solução? (digite um número)", n, rank),
			strconv.Itoa(nullity),
			fmt.Sprintf("A nulidade é n - posto = %d - %d = %d.", n, rank, nullity),
			map[string]string{"kind": "nullity", "answer": strconv.Itoa(nullity)},
		)
	default:
		k := 1 + rand.Intn(5)
		t := 2 + rand.Intn(4)
		ans := -k * t
		return linalgBridgeProblem(o,
			fmt.Sprintf("O sistema homogêneo x + %d y = 0 tem variável livre y. Se y = %d, qual é x? (digite um número)", k, t),
			strconv.Itoa(ans),
			fmt.Sprintf("Substitua y = %d: x + %d(%d) = 0, então x = %d.", t, k, t, ans),
			map[string]string{"kind": "free_variable", "answer": strconv.Itoa(ans)},
		)
	}
}

type leontiefGen struct{}

func linalgDecimal4(numer int) string {
	s := fmt.Sprintf("%d.%04d", numer/10000, numer%10000)
	for len(s) > 0 && s[len(s)-1] == '0' {
		s = s[:len(s)-1]
	}
	if len(s) > 0 && s[len(s)-1] == '.' {
		s = s[:len(s)-1]
	}
	return s
}

func (g *leontiefGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := linalgBridgeOrdinal(ctx)
	switch o {
	case 1:
		a := 10 + rand.Intn(31)
		b := 10 + rand.Intn(31)
		ans := a + b
		return linalgBridgeProblem(o,
			fmt.Sprintf("Uma matriz tecnológica de dois setores tem primeira linha [%d%%, %d%%]. Qual porcentagem da produção do setor 1 é consumida internamente por unidade de produção total? (digite um número)", a, b),
			strconv.Itoa(ans),
			fmt.Sprintf("Some os coeficientes da primeira linha: %d + %d = %d por cento.", a, b, ans),
			map[string]string{"kind": "row_sum", "answer": strconv.Itoa(ans)},
		)
	case 2:
		a := 10 + 10*rand.Intn(5)
		d := 20 + 20*rand.Intn(5)
		val := float64(100*d) / float64(100-a)
		ans := strconv.FormatFloat(val, 'f', 2, 64)
		if len(ans) > 3 && ans[len(ans)-3:] == ".00" {
			ans = ans[:len(ans)-3]
		}
		return linalgBridgeProblem(o,
			fmt.Sprintf("Uma economia de um setor consome %d%% de sua própria produção e deve atender à demanda final %d. Qual produção total é necessária? (digite um número)", a, d),
			ans,
			fmt.Sprintf("A produção é d/(1-a) = %d/(1-%d/100) = %s.", d, a, ans),
			map[string]string{"kind": "one_sector_output", "answer": ans},
		)
	default:
		a := 10 + rand.Intn(31)
		b := 10 + rand.Intn(31)
		c := 10 + rand.Intn(31)
		d := 10 + rand.Intn(31)
		numer := (100-a)*(100-d) - b*c
		ans := linalgDecimal4(numer)
		return linalgBridgeProblem(o,
			fmt.Sprintf("Uma matriz tecnológica de dois setores é A = [[%d%%, %d%%], [%d%%, %d%%]]. Qual é det(I - A)? (digite um decimal)", a, b, c, d),
			ans,
			fmt.Sprintf("det(I - A) = (1 - %d/100)(1 - %d/100) - (%d/100)(%d/100) = %s.", a, d, b, c, ans),
			map[string]string{"kind": "determinant_i_minus_a", "answer": ans},
		)
	}
}

type transposeGen struct{}

func (g *transposeGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := linalgBridgeOrdinal(ctx)
	a := 1 + rand.Intn(8)
	b := 1 + rand.Intn(8)
	c := 1 + rand.Intn(8)
	d := 1 + rand.Intn(8)
	switch o {
	case 1:
		if rand.Intn(2) == 0 {
			return linalgBridgeProblem(o,
				fmt.Sprintf("Para A = [[%d, %d], [%d, %d]], qual é a entrada na linha 1, coluna 2 de A transposta? (digite um número)", a, b, c, d),
				strconv.Itoa(c),
				fmt.Sprintf("A linha 1, coluna 2 da transposta é a linha 2, coluna 1 de A, que é %d.", c),
				map[string]string{"kind": "transpose_entry", "answer": strconv.Itoa(c)},
			)
		}
		return linalgBridgeProblem(o,
			fmt.Sprintf("Para A = [[%d, %d], [%d, %d]], qual é a entrada na linha 2, coluna 1 de A transposta? (digite um número)", a, b, c, d),
			strconv.Itoa(b),
			fmt.Sprintf("A linha 2, coluna 1 da transposta é a linha 1, coluna 2 de A, que é %d.", b),
			map[string]string{"kind": "transpose_entry", "answer": strconv.Itoa(b)},
		)
	case 2:
		ans := a*a + b*b + c*c + d*d
		return linalgBridgeProblem(o,
			fmt.Sprintf("Para A = [[%d, %d], [%d, %d]], qual é o traço de A transposta vezes A? (digite um número)", a, b, c, d),
			strconv.Itoa(ans),
			fmt.Sprintf("As entradas da diagonal de A transposta A somam os quadrados de todas as entradas: %d + %d + %d + %d = %d.", a*a, b*b, c*c, d*d, ans),
			map[string]string{"kind": "gram_trace", "answer": strconv.Itoa(ans)},
		)
	default:
		det := a*d - b*c
		return linalgBridgeProblem(o,
			fmt.Sprintf("Para A = [[%d, %d], [%d, %d]], qual é det(A transposta)? (digite um número)", a, b, c, d),
			strconv.Itoa(det),
			fmt.Sprintf("A transposição troca as entradas fora da diagonal, então o determinante não muda: %d x %d - %d x %d = %d.", a, d, b, c, det),
			map[string]string{"kind": "transpose_determinant", "answer": strconv.Itoa(det)},
		)
	}
}

type determinantPropertiesGen struct{}

func (g *determinantPropertiesGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := linalgBridgeOrdinal(ctx)
	switch o {
	case 1:
		n := 2 + rand.Intn(2)
		k := 2 + rand.Intn(3)
		base := 1 + rand.Intn(4)
		ans := 1
		for i := 0; i < n; i++ {
			ans *= k
		}
		ans *= base
		return linalgBridgeProblem(o,
			fmt.Sprintf("Uma matriz A %d por %d tem det A = %d. Qual é det(%dA)? (digite um número)", n, n, base, k),
			strconv.Itoa(ans),
			fmt.Sprintf("Multiplicar uma matriz %d por %d por um escalar multiplica o determinante por %d^%d = %d, então a resposta é %d x %d = %d.", n, n, k, n, ans/base, base, ans/base, ans),
			map[string]string{"kind": "scaled_determinant", "answer": strconv.Itoa(ans)},
		)
	case 2:
		a := 1 + rand.Intn(5)
		d := 1 + rand.Intn(5)
		e := 1 + rand.Intn(5)
		f := 1 + rand.Intn(5)
		p := a * d
		q := e * f
		ans := p * q
		return linalgBridgeProblem(o,
			fmt.Sprintf("A e B são diagonais, com det A = %d x %d e det B = %d x %d. Qual é det(AB)? (digite um número)", a, d, e, f),
			strconv.Itoa(ans),
			fmt.Sprintf("A regra do produto dá det(AB) = det A det B = %d x %d = %d.", p, q, ans),
			map[string]string{"kind": "product_determinant", "answer": strconv.Itoa(ans)},
		)
	default:
		base := 2 + 2*rand.Intn(3)
		if rand.Intn(2) == 0 {
			ans := strconv.FormatFloat(1/float64(base), 'f', 2, 64)
			return linalgBridgeProblem(o,
				fmt.Sprintf("Uma matriz A tem det A = %d. Qual é det(A inversa)? (digite um decimal)", base),
				ans,
				fmt.Sprintf("O determinante da inversa é o recíproco: 1/%d = %s.", base, ans),
				map[string]string{"kind": "inverse_determinant", "answer": ans},
			)
		}
		ans := base * base
		return linalgBridgeProblem(o,
			fmt.Sprintf("Uma matriz A tem det A = %d. Qual é det(A ao quadrado)? (digite um número)", base),
			strconv.Itoa(ans),
			fmt.Sprintf("det(A ao quadrado) = (det A)^2 = %d^2 = %d.", base, ans),
			map[string]string{"kind": "squared_determinant", "answer": strconv.Itoa(ans)},
		)
	}
}

type invertibleTheoremGen struct{}

func (g *invertibleTheoremGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := linalgBridgeOrdinal(ctx)
	switch o {
	case 1:
		n := 2 + rand.Intn(4)
		rank := 1 + rand.Intn(n)
		ans := n - rank
		return linalgBridgeProblem(o,
			fmt.Sprintf("Uma matriz %d por %d tem posto %d. Quantas variáveis livres tem seu sistema homogêneo? (digite um número)", n, n, rank),
			strconv.Itoa(ans),
			fmt.Sprintf("A nulidade é n - posto = %d - %d = %d. Uma nulidade não nula significa que a matriz não é invertível.", n, rank, ans),
			map[string]string{"kind": "nullity", "answer": strconv.Itoa(ans)},
		)
	case 2:
		n := 3 + rand.Intn(6)
		pivots := n
		return linalgBridgeProblem(o,
			fmt.Sprintf("Quantos pivôs uma matriz %d por %d deve ter para ser invertível? (digite um número)", n, n),
			strconv.Itoa(pivots),
			fmt.Sprintf("Uma matriz invertível %d por %d tem um pivô em cada linha e coluna, então precisa de %d pivôs.", n, n, pivots),
			map[string]string{"kind": "pivot_count", "answer": strconv.Itoa(pivots)},
		)
	default:
		det := 0
		if rand.Intn(2) == 0 {
			det = 1 + rand.Intn(9)
		}
		ans := 0
		if det != 0 {
			ans = 1
		}
		return linalgBridgeProblem(o,
			fmt.Sprintf("Uma matriz quadrada tem determinante %d. Ela é invertível? (digite 1 para sim e 0 para não)", det),
			strconv.Itoa(ans),
			fmt.Sprintf("Uma matriz quadrada é invertível exatamente quando seu determinante é não nulo, então a resposta é %d.", ans),
			map[string]string{"kind": "invertible_flag", "answer": strconv.Itoa(ans)},
		)
	}
}

type similarMatricesGen struct{}

func (g *similarMatricesGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := linalgBridgeOrdinal(ctx)
	a := 1 + rand.Intn(6)
	b := 2 + rand.Intn(6)
	switch o {
	case 1:
		ans := a + b
		return linalgBridgeProblem(o,
			fmt.Sprintf("Uma matriz A é semelhante a B. A tem traço %d e B tem entradas diagonais %d e %d. Qual é o traço de A? (digite um número)", ans, a, b),
			strconv.Itoa(ans),
			fmt.Sprintf("Matrizes semelhantes têm traço igual, então o traço é %d + %d = %d.", a, b, ans),
			map[string]string{"kind": "trace", "answer": strconv.Itoa(ans)},
		)
	case 2:
		det := a * b
		return linalgBridgeProblem(o,
			fmt.Sprintf("Uma matriz A é semelhante a B, e B tem autovalores %d e %d. Qual é det A? (digite um número)", a, b),
			strconv.Itoa(det),
			fmt.Sprintf("Matrizes semelhantes têm determinantes iguais, e o determinante é o produto dos autovalores: %d x %d = %d.", a, b, det),
			map[string]string{"kind": "determinant", "answer": strconv.Itoa(det)},
		)
	default:
		p := 2 + rand.Intn(5)
		q := 1 + rand.Intn(4)
		ans := p + q
		return linalgBridgeProblem(o,
			fmt.Sprintf("Uma matriz A é semelhante a uma matriz diagonal com entradas %d e %d. Qual é a soma dos autovalores de A? (digite um número)", p, q),
			strconv.Itoa(ans),
			fmt.Sprintf("Matrizes semelhantes compartilham autovalores, então a soma é %d + %d = %d.", p, q, ans),
			map[string]string{"kind": "eigenvalue_sum", "answer": strconv.Itoa(ans)},
		)
	}
}

type complexEigenGen struct{}

func (g *complexEigenGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := linalgBridgeOrdinal(ctx)
	a := 1 + rand.Intn(8)
	p := rand.Intn(5) - 2
	q := 1 + rand.Intn(4)
	switch o {
	case 1:
		ans := -4 * a * a
		return linalgBridgeProblem(o,
			fmt.Sprintf("A matriz de rotação [[0, -%d], [%d, 0]] tem polinômio característico lambda^2 + %d. Qual é o discriminante de lambda^2 + %d? (digite um número)", a, a, a*a, a*a),
			strconv.Itoa(ans),
			fmt.Sprintf("Para lambda^2 + %d, o discriminante é 0^2 - 4 x 1 x %d = %d, então os autovalores não são reais.", a*a, a*a, ans),
			map[string]string{"kind": "discriminant", "answer": strconv.Itoa(ans)},
		)
	case 2:
		ans := 2 * p
		return linalgBridgeProblem(o,
			fmt.Sprintf("Uma matriz real 2 por 2 tem autovalores %d + %di e %d - %di. Qual é seu traço? (digite um número)", p, q, p, q),
			strconv.Itoa(ans),
			fmt.Sprintf("O traço é a soma dos autovalores: (%d + %di) + (%d - %di) = %d.", p, q, p, q, ans),
			map[string]string{"kind": "trace", "answer": strconv.Itoa(ans)},
		)
	default:
		ans := p*p + q*q
		return linalgBridgeProblem(o,
			fmt.Sprintf("Uma matriz real 2 por 2 tem autovalores %d + %di e %d - %di. Qual é seu determinante? (digite um número)", p, q, p, q),
			strconv.Itoa(ans),
			fmt.Sprintf("O determinante é o produto do par conjugado: (%d + %di)(%d - %di) = %d + %d = %d.", p, q, p, q, p*p, q*q, ans),
			map[string]string{"kind": "determinant", "answer": strconv.Itoa(ans)},
		)
	}
}

type planeEquationGen struct{}

func (g *planeEquationGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := linalgBridgeOrdinal(ctx)
	a := 1 + rand.Intn(5)
	b := 1 + rand.Intn(5)
	c := 1 + rand.Intn(5)
	x0 := rand.Intn(5) - 2
	y0 := rand.Intn(5) - 2
	z0 := rand.Intn(5) - 2
	switch o {
	case 1:
		ans := a*x0 + b*y0 + c*z0
		return linalgBridgeProblem(o,
			fmt.Sprintf("Um plano tem normal (%d, %d, %d) e passa por (%d, %d, %d). Qual é a constante d em %dx + %dy + %dz = d? (digite um número)", a, b, c, x0, y0, z0, a, b, c),
			strconv.Itoa(ans),
			fmt.Sprintf("Substitua o ponto: %d(%d) + %d(%d) + %d(%d) = %d.", a, x0, b, y0, c, z0, ans),
			map[string]string{"kind": "plane_constant", "answer": strconv.Itoa(ans)},
		)
	case 2:
		ans := a*x0 + b*y0 + c*z0
		return linalgBridgeProblem(o,
			fmt.Sprintf("Para o plano %dx + %dy + %dz = %d, qual é o lado esquerdo avaliado em (%d, %d, %d)? (digite um número)", a, b, c, ans, x0, y0, z0),
			strconv.Itoa(ans),
			fmt.Sprintf("O ponto pertence ao plano porque %d(%d) + %d(%d) + %d(%d) = %d.", a, x0, b, y0, c, z0, ans),
			map[string]string{"kind": "plane_evaluation", "answer": strconv.Itoa(ans)},
		)
	default:
		d := c * (1 + rand.Intn(5))
		ans := d / c
		return linalgBridgeProblem(o,
			fmt.Sprintf("O plano %dx + %dy + %dz = %d intersecta o eixo z em z = ? (digite um número)", a, b, c, d),
			strconv.Itoa(ans),
			fmt.Sprintf("Faça x = 0 e y = 0: %dz = %d, então z = %d.", c, d, ans),
			map[string]string{"kind": "z_intercept", "answer": strconv.Itoa(ans)},
		)
	}
}

type leastSquaresGen struct{}

func (g *leastSquaresGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := linalgBridgeOrdinal(ctx)
	switch o {
	case 1:
		y1 := 1 + rand.Intn(6)
		y2 := 1 + rand.Intn(6)
		y3 := 1 + rand.Intn(6)
		ans := y1 + 2*y2 + 3*y3
		return linalgBridgeProblem(o,
			fmt.Sprintf("Os pontos (1, %d), (2, %d) e (3, %d) são ajustados por uma reta. Para as equações normais, qual é a soma de x vezes y? (digite um número)", y1, y2, y3),
			strconv.Itoa(ans),
			fmt.Sprintf("A soma é 1 x %d + 2 x %d + 3 x %d = %d.", y1, y2, y3, ans),
			map[string]string{"kind": "sum_xy", "answer": strconv.Itoa(ans)},
		)
	case 2:
		m := 1 + rand.Intn(8)
		ans := m
		return linalgBridgeProblem(o,
			fmt.Sprintf("Uma reta pela origem é ajustada aos pontos (1, %d) e (2, %d). Qual é seu coeficiente angular por mínimos quadrados? (digite um número)", m, 2*m),
			strconv.Itoa(ans),
			fmt.Sprintf("A equação normal dá coeficiente angular (1 x %d + 2 x %d)/(1^2 + 2^2) = %d/5 = %d.", m, 2*m, 5*m, ans),
			map[string]string{"kind": "slope", "answer": strconv.Itoa(ans)},
		)
	default:
		m := 1 + rand.Intn(4)
		c := rand.Intn(5) - 2
		x := 2 + rand.Intn(3)
		obs := m*x + c + 1 + rand.Intn(4)
		pred := m*x + c
		ans := obs - pred
		return linalgBridgeProblem(o,
			fmt.Sprintf("Uma reta ajustada dá y = %d em x = %d, mas o y observado é %d. Qual é o resíduo? (digite um número)", pred, x, obs),
			strconv.Itoa(ans),
			fmt.Sprintf("O resíduo é o observado menos o previsto: %d - %d = %d.", obs, pred, ans),
			map[string]string{"kind": "residual", "answer": strconv.Itoa(ans)},
		)
	}
}
