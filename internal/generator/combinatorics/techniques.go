package combinatorics

// The second combinatorics block: the counting techniques that are not a single formula.
//
// The first block was the four standard counts -- arrangements, multisets, circles, derangements --
// plus the Catalan numbers. These are the arguments instead: counting one set in two ways
// (double_counting), evaluating a convolution of binomial coefficients (vandermonde), counting by
// subtracting the cases that miss (surjections, and the Stirling number that divides them by the
// labelling), and the three classic sequences that a counting course ends on: partitions of a set
// (Bell), partitions of an integer, and shortest paths on a grid.
//
// Bell numbers and integer partitions are tabulated rather than computed, because a closed form does
// not exist for either; the tables stop where the values still fit in the answer field, and the
// generator never indexes past them.
import (
	"fmt"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

func registerCountingTechniques(reg *generator.Registry) {
	reg.Register("discrete.combinatorics.vandermonde", &vandermondeGen{})
	reg.Register("discrete.combinatorics.double_counting", &doubleCountingGen{})
	reg.Register("discrete.combinatorics.surjections", &surjectionGen{})
	reg.Register("discrete.combinatorics.stirling_second", &stirlingSecondGen{})
	reg.Register("discrete.combinatorics.bell", &bellGen{})
	reg.Register("discrete.combinatorics.integer_partitions", &integerPartitionGen{})
	reg.Register("discrete.combinatorics.lattice_paths", &latticePathGen{})
	reg.Register("discrete.combinatorics.compositions", &compositionGen{})
}

// kpOrdinal returns the knowledge-point ordinal the caller asked for, or a
// random one when the call is unguided. The random branch matters: the
// easy-pool ratchet samples every generator with no ordinal, and clamping to
// knowledge point 1 would measure a narrower generator than the one a lesson
// receives.
func kpOrdinal(ctx generator.GeneratorContext) int {
	if ctx.KPOrdinal >= 1 && ctx.KPOrdinal <= 3 {
		return ctx.KPOrdinal
	}
	return 1 + rand.Intn(3)
}

// vandermondeGen asks for the convolution sum of two binomial rows, which is one binomial
// coefficient: sum over i of C(a,i)C(b,r-i) = C(a+b,r).
type vandermondeGen struct{}

func (g *vandermondeGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	a := 2 + pick(2+int(ctx.Difficulty*3))
	b := 2 + pick(2+int(ctx.Difficulty*3))
	r := 1 + pick(a+b)
	v := choose(a+b, r)
	return generator.Problem{
		Question: fmt.Sprintf("Calcule \\(\\sum_{i=0}^{%d} \\binom{%d}{i}\\binom{%d}{%d-i}\\), considerando um coeficiente binomial igual a zero quando seu índice inferior estiver fora de \\(0 \\le i \\le n\\).", r, a, b, r),
		Answer:   fmt.Sprintf("%d", v),
		Explanation: fmt.Sprintf("A identidade de Vandermonde avalia a convolução de duas linhas binomiais como uma única: a soma é C(%d+%d, %d) = C(%d, %d) = %d.",
			a, b, r, a+b, r, v),
		Facts: map[string]string{"value": fmt.Sprintf("%d", v)},
	}
}

// doubleCountingGen asks for the number of subsets containing a fixed element, which is 2^(n-1) by
// the pairing argument.
type doubleCountingGen struct{}

func (g *doubleCountingGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := kpOrdinal(ctx)
	switch kp {
	case 1:
		n := 2 + rand.Intn(29) // 2..30
		value := 1 << uint(n-1)
		return generator.Problem{
			Question: fmt.Sprintf("Quantos dos subconjuntos de um conjunto com %d elementos contêm um elemento específico entre esses?", n),
			Answer:   fmt.Sprintf("%d", value),
			Explanation: fmt.Sprintf("Todo subconjunto dos outros %d elementos pode ser estendido pelo elemento fixo, resultando em 2^%d = %d subconjuntos. Como verificação, cada um dos %d elementos pertence ao mesmo número de subconjuntos, então a contagem dupla dá %d x %d pares no total.",
				n-1, n-1, value, n, n, value),
			Facts:     map[string]string{"n": fmt.Sprintf("%d", n), "subsets": fmt.Sprintf("%d", value), "value": fmt.Sprintf("%d", value)},
			KPOrdinal: kp,
		}
	case 2:
		n := 3 + rand.Intn(18) // 3..20
		k := 1 + rand.Intn(n-1)
		value := choose(n-1, k-1)
		return generator.Problem{
			Question: fmt.Sprintf("Quantos subconjuntos de %d elementos de um conjunto com %d elementos contêm um elemento específico entre esses?", k, n),
			Answer:   fmt.Sprintf("%d", value),
			Explanation: fmt.Sprintf("Um subconjunto de %d elementos que contém o elemento fixo é completado escolhendo %d dos outros %d elementos, então a contagem é C(%d, %d) = %d.",
				k, k-1, n-1, n-1, k-1, value),
			Facts:     map[string]string{"n": fmt.Sprintf("%d", n), "k": fmt.Sprintf("%d", k), "value": fmt.Sprintf("%d", value)},
			KPOrdinal: kp,
		}
	default:
		n := 1 + rand.Intn(24) // 1..24
		value := n * (1 << uint(n-1))
		return generator.Problem{
			Question:    fmt.Sprintf("Some os tamanhos de todos os subconjuntos de um conjunto com %d elementos. Qual é o total?", n),
			Answer:      fmt.Sprintf("%d", value),
			Explanation: fmt.Sprintf("Conte os pares (elemento, subconjunto que o contém) de duas maneiras. Cada um dos %d elementos pertence a 2^%d subconjuntos, resultando em %d x %d = %d pares, e cada subconjunto contribui com seu próprio tamanho para o mesmo total.", n, n-1, n, 1<<uint(n-1), value),
			Facts:       map[string]string{"n": fmt.Sprintf("%d", n), "sum": fmt.Sprintf("%d", value), "value": fmt.Sprintf("%d", value)},
			KPOrdinal:   kp,
		}
	}
}

// surjectionGen counts onto functions by inclusion and exclusion over the images that are missed.
type surjectionGen struct{}

func (g *surjectionGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := kpOrdinal(ctx)
	switch kp {
	case 1:
		n := 2 + rand.Intn(3) // the codomain, kept small so the count stays small
		m := n + 1 + rand.Intn(6)
		total := ontoCount(m, n)
		return generator.Problem{
			Question: fmt.Sprintf("Quantas funções sobrejetoras de um conjunto com %d elementos em um conjunto com %d elementos existem?", m, n),
			Answer:   fmt.Sprintf("%d", total),
			Explanation: fmt.Sprintf("Todas as %d^%d funções, menos as que não atingem pelo menos uma imagem: inclusão e exclusão sobre as %d imagens dá %d funções sobrejetoras.",
				n, m, n, total),
			Facts:     map[string]string{"n": fmt.Sprintf("%d", n), "m": fmt.Sprintf("%d", m), "onto": fmt.Sprintf("%d", total), "value": fmt.Sprintf("%d", total)},
			KPOrdinal: kp,
		}
	case 2:
		n := 2 + rand.Intn(4) // 2..5
		m := 2 + rand.Intn(7) // 2..8
		value := pow(n-1, m)
		return generator.Problem{
			Question: fmt.Sprintf("Quantas funções de um conjunto com %d elementos em um conjunto com %d elementos não atingem uma imagem específica?", m, n),
			Answer:   fmt.Sprintf("%d", value),
			Explanation: fmt.Sprintf("Fixar uma imagem como proibida deixa %d imagens para cada um dos %d elementos, então a contagem é %d^%d = %d.",
				n-1, m, n-1, m, value),
			Facts:     map[string]string{"n": fmt.Sprintf("%d", n), "m": fmt.Sprintf("%d", m), "value": fmt.Sprintf("%d", value)},
			KPOrdinal: kp,
		}
	default:
		n := 2 + rand.Intn(3) // 2..4
		m := 2 + rand.Intn(6) // 2..7
		total := pow(n, m) - ontoCount(m, n)
		return generator.Problem{
			Question: fmt.Sprintf("Quantas funções de um conjunto com %d elementos em um conjunto com %d elementos não são sobrejetoras?", m, n),
			Answer:   fmt.Sprintf("%d", total),
			Explanation: fmt.Sprintf("Há %d^%d = %d funções no total e %d delas são sobrejetoras, então %d - %d = %d não são sobrejetoras.",
				n, m, pow(n, m), ontoCount(m, n), pow(n, m), ontoCount(m, n), total),
			Facts:     map[string]string{"n": fmt.Sprintf("%d", n), "m": fmt.Sprintf("%d", m), "value": fmt.Sprintf("%d", total)},
			KPOrdinal: kp,
		}
	}
}

// stirlingSecondGen counts the partitions of a labelled set into k unlabelled blocks, which is the
// number of onto functions divided by the ways to label the blocks.
type stirlingSecondGen struct{}

func (g *stirlingSecondGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	k := 2 + pick(2) // 2 or 3 blocks
	n := k + 1 + pick(2+int(ctx.Difficulty*4))
	return generator.Problem{
		Question: fmt.Sprintf("De quantas maneiras um conjunto de %d itens distintos pode ser dividido em exatamente %d grupos não vazios, em que os próprios grupos não são rotulados?", n, k),
		Answer:   fmt.Sprintf("%d", stirling2(n, k)),
		Explanation: fmt.Sprintf("Essa contagem é o número de Stirling de segunda espécie S(%d, %d) = %d. Uma forma de ver: há %d atribuições sobrejetoras para %d grupos rotulados, e dividir pelas %d! maneiras de rotular os grupos remove a rotulação.",
			n, k, stirling2(n, k), ontoCount(n, k), k, k),
		Facts: map[string]string{"S": fmt.Sprintf("%d", stirling2(n, k))},
	}
}

// bellGen asks how many partitions a set has in total, which is the sum of its Stirling numbers.
type bellGen struct{}

func (g *bellGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	// Bell numbers up to B(15); beyond that the value stops reading as a count
	// a learner could check, but every result here is computed, not looked up.
	n := 1 + pick(2+int(ctx.Difficulty*13))
	if n > 15 {
		n = 15
	}
	b := bellNumber(n)
	switch rand.Intn(3) {
	case 0:
		return generator.Problem{
			Question:    fmt.Sprintf("De quantas maneiras um conjunto de %d itens distintos pode ser dividido em grupos não vazios, em que o número de grupos não é fixo e os grupos não são rotulados?", n),
			Answer:      strconv.Itoa(b),
			Explanation: fmt.Sprintf("Esse é o número de Bell B(%d) = %d: some os números de Stirling S(%d, k) para todo k de 1 a %d, o que conta as mesmas partições separadas por quantos grupos elas têm.", n, b, n, n),
			Facts:       map[string]string{"B": strconv.Itoa(b), "n": strconv.Itoa(n)},
		}
	case 1:
		return generator.Problem{
			Question:    fmt.Sprintf("Qual é o número de Bell B(%d), o número de partições de um conjunto com %d elementos?", n, n),
			Answer:      strconv.Itoa(b),
			Explanation: fmt.Sprintf("B(%d) = %d. A recorrência B(n+1) = soma sobre k de C(n,k) B(k) adiciona o bloco que contém o (n+1)-ésimo elemento, então a contagem cresce mais rápido que qualquer polinômio.", n, b),
			Facts:       map[string]string{"B": strconv.Itoa(b), "n": strconv.Itoa(n)},
		}
	default:
		return generator.Problem{
			Question:    fmt.Sprintf("Um poema tem %d versos. Quantos esquemas de rima são possíveis, contando esquemas que coincidem no padrão como iguais?", n),
			Answer:      strconv.Itoa(b),
			Explanation: fmt.Sprintf("Cada esquema de rima é uma partição das %d posições de versos em classes de rima, então a contagem é B(%d) = %d.", n, n, b),
			Facts:       map[string]string{"B": strconv.Itoa(b), "n": strconv.Itoa(n)},
		}
	}
}

// bellNumber returns the Bell number B(n) through the Stirling recurrence, so
// the generator owns no table of values.
func bellNumber(n int) int {
	stirling := make([][]int, n+1)
	for i := range stirling {
		stirling[i] = make([]int, n+1)
	}
	stirling[0][0] = 1
	for i := 1; i <= n; i++ {
		for k := 1; k <= i; k++ {
			stirling[i][k] = stirling[i-1][k-1] + k*stirling[i-1][k]
		}
	}
	total := 0
	for k := 0; k <= n; k++ {
		total += stirling[n][k]
	}
	return total
}

// integerPartitionGen asks for the number of ways to write n as a sum of positive integers where
// order does not matter. There is no closed form, so the values are tabulated.
type integerPartitionGen struct{}

func (g *integerPartitionGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := kpOrdinal(ctx)
	switch kp {
	case 1:
		n := 1 + rand.Intn(30) // 1..30
		value := partitionNumber(n)
		return generator.Problem{
			Question: fmt.Sprintf("De quantas maneiras %d pode ser escrito como uma soma de inteiros positivos, se duas somas que diferem apenas na ordem dos termos são iguais?", n),
			Answer:   fmt.Sprintf("%d", value),
			Explanation: fmt.Sprintf("Esse é o número de partições p(%d) = %d. Diferentemente das composições, a ordem é ignorada, então 1+2 e 2+1 são uma única partição, e por isso não existe forma fechada e o valor é calculado pela recorrência de partições.",
				n, value),
			Facts:     map[string]string{"n": fmt.Sprintf("%d", n), "p": fmt.Sprintf("%d", value), "value": fmt.Sprintf("%d", value)},
			KPOrdinal: kp,
		}
	case 2:
		n := 3 + rand.Intn(18) // 3..20
		k := 1 + rand.Intn(min(n, 10))
		value := partitionsIntoExactly(n, k)
		return generator.Problem{
			Question: fmt.Sprintf("De quantas maneiras %d pode ser escrito como uma soma de exatamente %d inteiros positivos, se duas somas que diferem apenas na ordem dos termos são iguais?", n, k),
			Answer:   fmt.Sprintf("%d", value),
			Explanation: fmt.Sprintf("Esse é p(%d, %d), o número de partições de %d em exatamente %d partes, que é igual ao número de partições de %d - %d = %d em no máximo %d partes. A recorrência o conta como %d.",
				n, k, n, k, n, k, n-k, k, value),
			Facts:     map[string]string{"n": fmt.Sprintf("%d", n), "k": fmt.Sprintf("%d", k), "p": fmt.Sprintf("%d", value), "value": fmt.Sprintf("%d", value)},
			KPOrdinal: kp,
		}
	default:
		n := 1 + rand.Intn(30) // 1..30
		value := distinctPartitionNumber(n)
		return generator.Problem{
			Question: fmt.Sprintf("Quantas partições de %d usam partes distintas, ou seja, nenhuma parte aparece duas vezes?", n),
			Answer:   fmt.Sprintf("%d", value),
			Explanation: fmt.Sprintf("Contar cada parte no máximo uma vez dá q(%d) = %d. O teorema de Euler diz que isso é igual ao número de partições de %d em partes ímpares, e por isso as duas contagens coincidem.",
				n, value, n),
			Facts:     map[string]string{"n": fmt.Sprintf("%d", n), "p": fmt.Sprintf("%d", value), "value": fmt.Sprintf("%d", value)},
			KPOrdinal: kp,
		}
	}
}

// partitionNumber returns p(n), the number of partitions of n, through the
// coin-change recurrence over parts 1..n. The old generator tabulated twelve
// values; the recurrence removes the ceiling that table imposed.
func partitionNumber(n int) int {
	dp := make([]int, n+1)
	dp[0] = 1
	for part := 1; part <= n; part++ {
		for sum := part; sum <= n; sum++ {
			dp[sum] += dp[sum-part]
		}
	}
	return dp[n]
}

// partitionsIntoExactly returns p(n, k), the number of partitions of n into
// exactly k positive parts, as p(n-k, at most k parts), which is the same
// conjugation identity the explanation cites.
func partitionsIntoExactly(n, k int) int {
	if k <= 0 || n < k {
		return 0
	}
	dp := make([]int, n-k+1)
	dp[0] = 1
	for part := 1; part <= k; part++ {
		for sum := part; sum <= n-k; sum++ {
			dp[sum] += dp[sum-part]
		}
	}
	return dp[n-k]
}

// distinctPartitionNumber returns q(n), the number of partitions of n into
// distinct parts.
func distinctPartitionNumber(n int) int {
	dp := make([]int, n+1)
	dp[0] = 1
	for part := 1; part <= n; part++ {
		for sum := n; sum >= part; sum-- {
			dp[sum] += dp[sum-part]
		}
	}
	return dp[n]
}

// latticePathGen counts monotone paths across a grid, which is a binomial coefficient.
type latticePathGen struct{}

func (g *latticePathGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	m := 1 + pick(2+int(ctx.Difficulty*3))
	n := 1 + pick(2+int(ctx.Difficulty*3))
	return generator.Problem{
		Question: fmt.Sprintf("Quantos caminhos mais curtos vão de \\((0,0)\\) até \\((%d,%d)\\) se cada passo move uma unidade para a direita ou uma unidade para cima?", m, n),
		Answer:   fmt.Sprintf("%d", choose(m+n, m)),
		Explanation: fmt.Sprintf("Um caminho mais curto é uma palavra de %d passos para a direita e %d passos para cima, então escolher quais das %d posições contêm os passos para a direita os conta: C(%d, %d) = %d.",
			m, n, m+n, m+n, m, choose(m+n, m)),
		Facts: map[string]string{"paths": fmt.Sprintf("%d", choose(m+n, m))},
	}
}

// compositionGen counts ordered sums into a fixed number of positive parts, which is stars and bars
// with the bars placed between items rather than among them.
type compositionGen struct{}

func (g *compositionGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	k := 2 + pick(1+int(ctx.Difficulty*2))
	n := k + 1 + pick(3+int(ctx.Difficulty*4))
	v := choose(n-1, k-1)
	return generator.Problem{
		Question: fmt.Sprintf("De quantas maneiras %d pode ser escrito como uma soma de exatamente %d inteiros positivos, se a ordem dos termos importa?", n, k),
		Answer:   fmt.Sprintf("%d", v),
		Explanation: fmt.Sprintf("Coloque %d uns em uma fileira; escolher %d dos %d espaços entre eles como os lugares para cortar dá C(%d, %d) = %d somas ordenadas.",
			n, k-1, n-1, n-1, k-1, v),
		Facts: map[string]string{"compositions": fmt.Sprintf("%d", v)},
	}
}

func pow(base, exp int) int {
	r := 1
	for i := 0; i < exp; i++ {
		r *= base
	}
	return r
}

// ontoCount is the number of surjections from m items onto n labelled images.
func ontoCount(m, n int) int {
	total := 0
	for i := 0; i <= n; i++ {
		term := choose(n, i) * pow(n-i, m)
		if i%2 == 0 {
			total += term
		} else {
			total -= term
		}
	}
	return total
}

// stirling2 is the number of partitions of an m-element set into exactly n non-empty blocks,
// computed by the recurrence S(m,n) = n*S(m-1,n) + S(m-1,n-1).
func stirling2(m, n int) int {
	if n == 0 || m < n {
		return 0
	}
	if n == 1 || m == n {
		return 1
	}
	return n*stirling2(m-1, n) + stirling2(m-1, n-1)
}
