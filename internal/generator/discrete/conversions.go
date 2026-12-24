package discrete

// Three multiple-choice discrete math concepts converted into computed numeric generators:
// stars and bars (discrete.combinatorics.stars_bars), the pigeonhole principle
// (discrete.combinatorics.pigeonhole), and the inclusion-exclusion principle
// (discrete.sets.inclusion_exclusion).
//
// These three concepts previously presented static option selections or yes/no questions.
// Each concept now algorithmically calculates exact combinatorial and set-theoretic answers
// from randomized parameters, publishes verified Facts, and satisfies the pool ratchet.

import (
	"fmt"
	"math/rand"
	"strconv"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
)

func nCr(n, k int) int {
	if k < 0 || k > n {
		return 0
	}
	if k == 0 || k == n {
		return 1
	}
	if k > n/2 {
		k = n - k
	}
	res := 1
	for i := 1; i <= k; i++ {
		res = res * (n - i + 1) / i
	}
	return res
}

// ----- stars and bars (discrete.combinatorics.stars_bars) -----

type starsBarsConvertedGen struct{}

func (g *starsBarsConvertedGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	mode := rand.Intn(4)

	k := 2 + rand.Intn(3) // 2..4 bins/variables
	if ctx.Difficulty >= 0.7 {
		k = 3 + rand.Intn(3) // 3..5 bins/variables
	}

	var n, ans int
	var q, exp string
	posOnly := false

	switch mode {
	case 0:
		n = 3 + rand.Intn(int(3+ctx.Difficulty*6))
		ans = nCr(n+k-1, k-1)
		parts := make([]string, k)
		for i := 0; i < k; i++ {
			parts[i] = fmt.Sprintf("x_%d", i+1)
		}
		varSum := strings.Join(parts, " + ")
		q = fmt.Sprintf("Quantas soluções inteiras não negativas existem para \\(%s = %d\\)? (onde cada \\(x_i \\ge 0\\))", varSum, n)
		exp = fmt.Sprintf("Usando estrelas e barras para inteiros não negativos, o número de soluções é \\(\\binom{n + k - 1}{k - 1} = \\binom{%d + %d - 1}{%d - 1} = \\binom{%d}{%d} = %d\\).",
			n, k, k, n+k-1, k-1, ans)

	case 1:
		posOnly = true
		n = k + 1 + rand.Intn(int(2+ctx.Difficulty*5))
		ans = nCr(n-1, k-1)
		parts := make([]string, k)
		for i := 0; i < k; i++ {
			parts[i] = fmt.Sprintf("x_%d", i+1)
		}
		varSum := strings.Join(parts, " + ")
		q = fmt.Sprintf("Quantas soluções inteiras positivas existem para \\(%s = %d\\)? (onde cada \\(x_i \\ge 1\\))", varSum, n)
		exp = fmt.Sprintf("Usando estrelas e barras para inteiros positivos (substituindo \\(y_i = x_i - 1 \\ge 0\\)), o número de soluções é \\(\\binom{n - 1}{k - 1} = \\binom{%d - 1}{%d - 1} = \\binom{%d}{%d} = %d\\).",
			n, k, n-1, k-1, ans)

	case 2:
		n = 3 + rand.Intn(int(3+ctx.Difficulty*6))
		ans = nCr(n+k-1, k-1)
		q = fmt.Sprintf("De quantas maneiras %d bolas idênticas podem ser distribuídas em %d caixas distintas (as caixas podem ficar vazias)?", n, k)
		exp = fmt.Sprintf("Distribuir %d objetos idênticos em %d caixas distintas com caixas vazias permitidas corresponde a estrelas e barras com \\(n = %d\\) estrelas e \\(k - 1 = %d\\) barras: \\(\\binom{%d}{%d} = %d\\).",
			n, k, n, k-1, n+k-1, k-1, ans)

	case 3:
		posOnly = true
		n = k + 1 + rand.Intn(int(2+ctx.Difficulty*5))
		ans = nCr(n-1, k-1)
		q = fmt.Sprintf("De quantas maneiras %d livros idênticos podem ser distribuídos entre %d estudantes de modo que cada estudante receba pelo menos um livro?", n, k)
		exp = fmt.Sprintf("Dar 1 livro a cada um dos %d estudantes deixa %d livros para distribuir livremente entre %d estudantes. Por estrelas e barras, isso é \\(\\binom{n - 1}{k - 1} = \\binom{%d - 1}{%d - 1} = \\binom{%d}{%d} = %d\\).",
			k, n-k, k, n, k, n-1, k-1, ans)
	}

	return generator.Problem{
		Question:    q,
		Answer:      strconv.Itoa(ans),
		Explanation: exp,
		Facts: map[string]string{
			"n":             strconv.Itoa(n),
			"k":             strconv.Itoa(k),
			"positive_only": strconv.FormatBool(posOnly),
			"answer":        strconv.Itoa(ans),
		},
	}
}

// ----- pigeonhole principle (discrete.combinatorics.pigeonhole) -----

type pigeonholeConvertedGen struct{}

func (g *pigeonholeConvertedGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	mode := rand.Intn(3)

	var q, exp, ansStr string
	var facts map[string]string

	switch mode {
	case 0:
		k := 2 + rand.Intn(int(3+ctx.Difficulty*4))
		m := 2 + rand.Intn(int(2+ctx.Difficulty*3))
		ans := k*(m-1) + 1
		items := []string{"socks", "marbles", "cards", "tokens"}[rand.Intn(4)]
		q = fmt.Sprintf("Uma gaveta contém %s de %d cores diferentes. Qual é o número mínimo de %s que você deve retirar no escuro para garantir pelo menos %d da mesma cor?", items, k, items, m)
		exp = fmt.Sprintf("Pelo princípio generalizado da casa dos pombos, o pior cenário retira \\(%d \\times (%d - 1) = %d\\) %s sem que nenhuma cor atinja %d. Retirar mais um força uma cor a ter %d %s: \\(%d \\times (%d - 1) + 1 = %d\\).",
			k, m, k*(m-1), items, m, m, items, k, m, ans)
		ansStr = strconv.Itoa(ans)
		facts = map[string]string{
			"holes":  strconv.Itoa(k),
			"target": strconv.Itoa(m),
			"answer": ansStr,
		}

	case 1:
		k := 2 + rand.Intn(int(3+ctx.Difficulty*4))
		mult := 2 + rand.Intn(int(2+ctx.Difficulty*3))
		rem := 1 + rand.Intn(k-1)
		n := mult*k + rem
		ans := (n + k - 1) / k
		q = fmt.Sprintf("Se %d pombos são colocados em %d casas de pombos, qual é o número mínimo de pombos que a casa mais ocupada deve conter?", n, k)
		exp = fmt.Sprintf("Pelo princípio da casa dos pombos, se \\(n = %d\\) itens são colocados em \\(k = %d\\) caixas, pelo menos uma caixa deve conter pelo menos \\(\\lceil n / k \\rceil = \\lceil %d / %d \\rceil = %d\\) itens.",
			n, k, n, k, ans)
		ansStr = strconv.Itoa(ans)
		facts = map[string]string{
			"items":  strconv.Itoa(n),
			"holes":  strconv.Itoa(k),
			"answer": ansStr,
		}

	case 2:
		mod := 3 + rand.Intn(int(4+ctx.Difficulty*8))
		ans := mod + 1
		q = fmt.Sprintf("Quantos inteiros devem ser escolhidos para garantir que pelo menos dois deles tenham o mesmo resto quando divididos por %d?", mod)
		exp = fmt.Sprintf("Existem %d restos possíveis módulo %d (a saber, \\(0, 1, \\dots, %d\\)). Pelo princípio da casa dos pombos, escolher \\(%d + 1 = %d\\) inteiros garante que pelo menos dois compartilhem o mesmo resto.",
			mod, mod, mod-1, mod, ans)
		ansStr = strconv.Itoa(ans)
		facts = map[string]string{
			"modulus": strconv.Itoa(mod),
			"answer":  ansStr,
		}
	}

	return generator.Problem{
		Question:    q,
		Answer:      ansStr,
		Explanation: exp,
		Facts:       facts,
	}
}

// ----- inclusion-exclusion principle (discrete.sets.inclusion_exclusion) -----

type inclusionExclusionConvertedGen struct{}

func (g *inclusionExclusionConvertedGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	mode := rand.Intn(4)

	var q, exp, ansStr string
	var facts map[string]string

	switch mode {
	case 0:
		both := 2 + rand.Intn(int(3+ctx.Difficulty*5))
		onlyA := 3 + rand.Intn(int(4+ctx.Difficulty*8))
		onlyB := 3 + rand.Intn(int(4+ctx.Difficulty*8))
		a := onlyA + both
		b := onlyB + both
		union := a + b - both
		q = fmt.Sprintf("Se \\(|A| = %d\\), \\(|B| = %d\\) e \\(|A \\cap B| = %d\\), encontre \\(|A \\cup B|\\).", a, b, both)
		exp = fmt.Sprintf("Pelo princípio da inclusão-exclusão para dois conjuntos, \\(|A \\cup B| = |A| + |B| - |A \\cap B| = %d + %d - %d = %d\\).", a, b, both, union)
		ansStr = strconv.Itoa(union)
		facts = map[string]string{"setA": strconv.Itoa(a), "setB": strconv.Itoa(b), "intersection": strconv.Itoa(both), "answer": ansStr}

	case 1:
		both := 2 + rand.Intn(int(3+ctx.Difficulty*5))
		onlyA := 3 + rand.Intn(int(4+ctx.Difficulty*8))
		onlyB := 3 + rand.Intn(int(4+ctx.Difficulty*8))
		a := onlyA + both
		b := onlyB + both
		union := a + b - both
		q = fmt.Sprintf("Se \\(|A| = %d\\), \\(|B| = %d\\) e \\(|A \\cup B| = %d\\), encontre \\(|A \\cap B|\\).", a, b, union)
		exp = fmt.Sprintf("Reorganizando a fórmula da inclusão-exclusão \\(|A \\cup B| = |A| + |B| - |A \\cap B|\\), obtém-se \\(|A \\cap B| = |A| + |B| - |A \\cup B| = %d + %d - %d = %d\\).", a, b, union, both)
		ansStr = strconv.Itoa(both)
		facts = map[string]string{"setA": strconv.Itoa(a), "setB": strconv.Itoa(b), "union": strconv.Itoa(union), "answer": ansStr}

	case 2:
		both := 2 + rand.Intn(int(3+ctx.Difficulty*5))
		onlyA := 3 + rand.Intn(int(4+ctx.Difficulty*8))
		a := onlyA + both
		q = fmt.Sprintf("Se \\(|A| = %d\\) e \\(|A \\cap B| = %d\\), quantos elementos estão em \\(A\\) mas não em \\(B\\) (ou seja, \\(|A \\setminus B|\\))?", a, both)
		exp = fmt.Sprintf("A diferença de conjuntos \\(|A \\setminus B| = |A| - |A \\cap B| = %d - %d = %d\\).", a, both, onlyA)
		ansStr = strconv.Itoa(onlyA)
		facts = map[string]string{"setA": strconv.Itoa(a), "intersection": strconv.Itoa(both), "answer": ansStr}

	case 3:
		type pair struct{ p, q int }
		pairs := []pair{{2, 3}, {2, 5}, {3, 5}, {3, 7}, {2, 7}}
		chosen := pairs[rand.Intn(len(pairs))]
		p, qVal := chosen.p, chosen.q
		pq := p * qVal
		N := 20 + rand.Intn(int(20+ctx.Difficulty*40))
		multP := N / p
		multQ := N / qVal
		multBoth := N / pq
		ans := N - multP - multQ + multBoth
		q = fmt.Sprintf("Quantos inteiros positivos menores ou iguais a %d são divisíveis nem por %d nem por %d?", N, p, qVal)
		exp = fmt.Sprintf("Seja \\(A\\) o conjunto dos inteiros \\(\\le %d\\) divisíveis por %d (\\(|A| = \\lfloor %d/%d \\rfloor = %d\\)) e \\(B\\) o conjunto dos inteiros divisíveis por %d (\\(|B| = \\lfloor %d/%d \\rfloor = %d\\)). A interseção \\(A \\cap B\\) é formada pelos divisíveis por %d (\\(|A \\cap B| = \\lfloor %d/%d \\rfloor = %d\\)). Pela inclusão-exclusão, a contagem dos divisíveis por nenhum dos dois é \\(%d - (%d + %d - %d) = %d\\).",
			N, p, N, p, multP, qVal, N, qVal, multQ, pq, N, pq, multBoth, N, multP, multQ, multBoth, ans)
		ansStr = strconv.Itoa(ans)
		facts = map[string]string{"N": strconv.Itoa(N), "p": strconv.Itoa(p), "q": strconv.Itoa(qVal), "answer": ansStr}
	}

	return generator.Problem{
		Question:    q,
		Answer:      ansStr,
		Explanation: exp,
		Facts:       facts,
	}
}
