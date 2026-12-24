package discrete

import (
	"fmt"
	"math/rand"
	"strconv"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/mathutil"
)

func registerCombinatoricsBatch(reg *generator.Registry) {
	reg.Register("discrete.combinatorics.counting_principle", &countingPrincipleGen{})
	reg.Register("discrete.combinatorics.factorial", &factorialGen{})
	reg.Register("discrete.combinatorics.multinomial", &multinomialGen{})
	reg.Register("discrete.combinatorics.circular", &circularGen{})
	reg.Register("discrete.combinatorics.derangement", &derangementGen{})
	reg.Register("discrete.combinatorics.catalan", &catalanGen{})
}

// Factorial computation helper
func factorial(n int) int {
	if n <= 1 {
		return 1
	}
	res := 1
	for i := 2; i <= n; i++ {
		res *= i
	}
	return res
}

// Subfactorial (derangement) computation helper: D_n = (n - 1)(D_{n - 1} + D_{n - 2})
func derangement(n int) int {
	if n == 0 {
		return 1
	}
	if n == 1 {
		return 0
	}
	d0 := 1
	d1 := 0
	var curr int
	for i := 2; i <= n; i++ {
		curr = (i - 1) * (d1 + d0)
		d0 = d1
		d1 = curr
	}
	return curr
}

// Catalan number computation helper: C_n = (2n)! / ((n + 1)! * n!) = nCr(2n, n) / (n + 1)
func catalan(n int) int {
	if n <= 1 {
		return 1
	}
	return nCr(2*n, n) / (n + 1)
}

// Multinomial coefficient helper: n! / (k_1! * k_2! * ... * k_m!)
func multinomialCoeff(n int, parts []int) int {
	num := factorial(n)
	den := 1
	for _, p := range parts {
		den *= factorial(p)
	}
	return num / den
}

// batchWordCounts splits n letters into k positive counts, so a word built from it has exactly n
// letters and k distinct ones.
func batchWordCounts(n, k int) []int {
	counts := make([]int, k)
	for i := range counts {
		counts[i] = 1
	}
	for rest := n - k; rest > 0; rest-- {
		counts[rand.Intn(k)]++
	}
	return counts
}

// ----- 1. counting_principle (discrete.combinatorics.counting_principle) -----

type countingPrincipleGen struct{}

func (g *countingPrincipleGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	mode := rand.Intn(5)
	var prompt, expl string
	var ans int

	switch mode {
	case 0:
		// Product rule: 2 independent stages
		a := 3 + rand.Intn(3) + mathutil.ScaleInt(ctx.Difficulty, 0, 5)
		b := 2 + rand.Intn(3) + mathutil.ScaleInt(ctx.Difficulty, 0, 4)
		ans = a * b

		prompt = fmt.Sprintf("Um estudante universitário escolhe um curso entre %d eletivas de ciências e um curso entre %d eletivas de matemática. Pela regra do produto da contagem, quantos pares de cursos distintos podem ser escolhidos?", a, b)
		expl = fmt.Sprintf("Subobjetivo 1: Enunciar a regra de contagem aplicável. De acordo com a regra do produto da contagem, se uma primeira tarefa pode ser realizada de \\(|A|\\) maneiras e uma segunda tarefa independente pode ser realizada de \\(|B|\\) maneiras, a sequência das duas tarefas pode ser realizada de \\(|A \\times B| = |A| \\times |B|\\) maneiras.\nSubobjetivo 2: Substituir os parâmetros. Aqui, há %d opções de ciências e %d opções de matemática.\nSubobjetivo 3: Calcular e simplificar. Multiplique as escolhas independentes: %d \\times %d = %d.", a, b, a, b, ans)

	case 1:
		// Product rule: 3 independent stages
		a := 3 + rand.Intn(2) + mathutil.ScaleInt(ctx.Difficulty, 0, 4)
		b := 3 + rand.Intn(2) + mathutil.ScaleInt(ctx.Difficulty, 0, 3)
		c := 2 + rand.Intn(2) + mathutil.ScaleInt(ctx.Difficulty, 0, 3)
		ans = a * b * c

		prompt = fmt.Sprintf("Um código de acesso de segurança é criado escolhendo uma letra maiúscula entre %d letras disponíveis, seguida de um dígito entre %d dígitos disponíveis e um símbolo entre %d caracteres especiais. Quantos códigos de acesso distintos podem ser formados?", a, b, c)
		expl = fmt.Sprintf("Subobjetivo 1: Enunciar a regra de contagem aplicável. Ao formar um resultado em três etapas independentes com \\(n_1\\), \\(n_2\\) e \\(n_3\\) opções, o número total de resultados distintos é dado pela regra do produto: \\(N = n_1 \\times n_2 \\times n_3\\).\nSubobjetivo 2: Substituir os parâmetros. As etapas sequenciais oferecem %d letras, %d dígitos e %d símbolos.\nSubobjetivo 3: Calcular e simplificar. Multiplique as opções: %d \\times %d \\times %d = %d.", a, b, c, a, b, c, ans)

	case 2:
		// Sum rule: disjoint choices
		a := 4 + rand.Intn(4) + mathutil.ScaleInt(ctx.Difficulty, 0, 6)
		b := 3 + rand.Intn(4) + mathutil.ScaleInt(ctx.Difficulty, 0, 5)
		ans = a + b

		prompt = fmt.Sprintf("Um pesquisador escolhe um tema de pesquisa entre %d projetos de biologia ou %d projetos de química, em que nenhum projeto pertence aos dois campos. Pela regra da soma da contagem, quantas opções totais de projetos estão disponíveis?", a, b)
		expl = fmt.Sprintf("Subobjetivo 1: Enunciar a regra de contagem aplicável. Pela regra da soma da contagem, se o evento \\(A\\) pode ocorrer de \\(|A|\\) maneiras e o evento disjunto \\(B\\) pode ocorrer de \\(|B|\\) maneiras com \\(A \\cap B = \\emptyset\\), então o evento \\(A\\) ou o evento \\(B\\) pode ocorrer de \\(|A \\cup B| = |A| + |B|\\) maneiras.\nSubobjetivo 2: Substituir os parâmetros. As categorias disjuntas de temas contêm %d projetos de biologia e %d projetos de química.\nSubobjetivo 3: Calcular e simplificar. Some as contagens disjuntas: %d + %d = %d.", a, b, a, b, ans)

	case 3:
		// Combined sum and product rule: two distinct meal deals
		s1 := 2 + rand.Intn(2) + mathutil.ScaleInt(ctx.Difficulty, 0, 2)
		d1 := 2 + rand.Intn(2) + mathutil.ScaleInt(ctx.Difficulty, 0, 2)
		p2 := 2 + rand.Intn(2) + mathutil.ScaleInt(ctx.Difficulty, 0, 2)
		s2 := 2 + rand.Intn(2) + mathutil.ScaleInt(ctx.Difficulty, 0, 2)
		ans = s1*d1 + p2*s2

		prompt = fmt.Sprintf("Um refeitório oferece dois menus combinados. O Combo 1 oferece 1 sanduíche entre %d opções e 1 bebida entre %d opções. O Combo 2 oferece 1 massa entre %d opções e 1 sobremesa entre %d opções. Se um cliente escolhe exatamente um combo, quantas combinações totais de refeição são possíveis?", s1, d1, p2, s2)
		expl = fmt.Sprintf("Subobjetivo 1: Enunciar a regra de contagem aplicável. Calcule as combinações dentro de cada combo independente pela regra do produto e, em seguida, some os totais mutuamente exclusivos dos combos usando a regra da soma: \\(N = (s_1 \\times d_1) + (p_2 \\times s_2)\\).\nSubobjetivo 2: Substituir os parâmetros. O Combo 1 oferece %d \\times %d opções e o Combo 2 oferece %d \\times %d opções.\nSubobjetivo 3: Calcular e simplificar. Calcule cada produto e some: (%d \\times %d) + (%d \\times %d) = %d + %d = %d.", s1, d1, p2, s2, s1, d1, p2, s2, s1*d1, p2*s2, ans)

	case 4:
		// Product rule without replacement: sequential distinct positions
		n := 5 + rand.Intn(2) + mathutil.ScaleInt(ctx.Difficulty, 0, 4)
		ans = n * (n - 1) * (n - 2)

		prompt = fmt.Sprintf("Um grêmio estudantil com %d membros elege um presidente, um vice-presidente e um secretário. Se nenhuma pessoa pode ocupar mais de um cargo, quantas chapas distintas de dirigentes podem ser escolhidas?", n)
		expl = fmt.Sprintf("Subobjetivo 1: Enunciar a regra de contagem aplicável. Pela regra do produto sequencial sem reposição, selecionar 3 cargos distintos entre \\(n\\) candidatos produz \\(n \\times (n - 1) \\times (n - 2)\\) chapas possíveis.\nSubobjetivo 2: Substituir os parâmetros. Para \\(n = %d\\), há %d escolhas para presidente, %d escolhas restantes para vice-presidente e %d escolhas restantes para secretário.\nSubobjetivo 3: Calcular e simplificar. Multiplique as opções sequenciais: %d \\times %d \\times %d = %d.", n, n, n-1, n-2, n, n-1, n-2, ans)
	}

	return generator.Problem{
		Question:    prompt,
		Answer:      strconv.Itoa(ans),
		Explanation: expl,
		Facts: map[string]string{
			"answer":     strconv.Itoa(ans),
			"template":   strconv.Itoa(mode),
			"difficulty": fmt.Sprintf("%.2f", ctx.Difficulty),
		},
	}
}

// ----- 2. factorial (discrete.combinatorics.factorial) -----

type factorialGen struct{}

func (g *factorialGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	mode := rand.Intn(5)
	var prompt, expl string
	var ans int

	switch mode {
	case 0:
		// Direct factorial: shelf arrangement
		n := 3 + rand.Intn(2) + mathutil.ScaleInt(ctx.Difficulty, 0, 2) // 3..6
		ans = factorial(n)

		parts := make([]string, n)
		for i := 0; i < n; i++ {
			parts[i] = strconv.Itoa(n - i)
		}
		prodStr := strings.Join(parts, " \\times ")

		prompt = fmt.Sprintf("Quantos arranjos lineares distintos podem ser formados usando %d livros distintos em uma única prateleira?", n)
		expl = fmt.Sprintf("Subobjetivo 1: Enunciar a fórmula aplicável. O número de permutações lineares de \\(n\\) objetos distintos é dado pelo fatorial \\(n! = n \\times (n - 1) \\times \\cdots \\times 1\\).\nSubobjetivo 2: Substituir os parâmetros. Para \\(n = %d\\), escreva o produto fatorial: \\(%s\\).\nSubobjetivo 3: Calcular e simplificar. Multiplique os termos: %s = %d.", n, prodStr, prodStr, ans)

	case 1:
		// Factorial quotient: n! / (n - k)!
		k := 2 + rand.Intn(2)                                               // 2 or 3
		n := 4 + k + rand.Intn(2) + mathutil.ScaleInt(ctx.Difficulty, 0, 2) // 6..9
		denom := n - k
		ans = 1
		parts := make([]string, k)
		for i := 0; i < k; i++ {
			val := n - i
			ans *= val
			parts[i] = strconv.Itoa(val)
		}
		prodStr := strings.Join(parts, " \\times ")

		prompt = fmt.Sprintf("Calcule o quociente de fatoriais \\(\\frac{%d!}{%d!}\\).", n, denom)
		expl = fmt.Sprintf("Subobjetivo 1: Enunciar a fórmula aplicável. Pela definição de fatorial, expanda o numerador e cancele o fatorial idêntico do denominador: \\(\\frac{n!}{m!} = n \\times (n - 1) \\times \\cdots \\times (m + 1)\\).\nSubobjetivo 2: Substituir os parâmetros. Para \\(\\frac{%d!}{%d!}\\), cancele \\(%d!\\) do numerador e do denominador, restando \\(%s\\).\nSubobjetivo 3: Calcular e simplificar. Multiplique os fatores restantes: %s = %d.", n, denom, denom, prodStr, prodStr, ans)

	case 2:
		// Factorial fraction: n! / (a! * b!) where a + b = n
		n := 5 + rand.Intn(2) + mathutil.ScaleInt(ctx.Difficulty, 0, 2) // 5..8
		a := 2 + rand.Intn(n-3)
		b := n - a
		ans = nCr(n, a)

		prompt = fmt.Sprintf("Calcule a fração de fatoriais \\(\\frac{%d!}{%d! \\cdot %d!}\\).", n, a, b)
		expl = fmt.Sprintf("Subobjetivo 1: Enunciar a fórmula aplicável. Expanda o fatorial maior do denominador a partir do numerador para simplificar: \\(\\frac{n!}{a! \\cdot b!} = \\frac{n \\times (n - 1) \\times \\cdots \\times (a + 1)}{b!}\\).\nSubobjetivo 2: Substituir os parâmetros. Com \\(n = %d\\), \\(a = %d\\) e \\(b = %d\\), calcule o numerador %d! = %d e o denominador %d! \\cdot %d! = %d.\nSubobjetivo 3: Calcular e simplificar. Divida os termos calculados: %d / %d = %d.", n, a, b, n, factorial(n), a, b, factorial(a)*factorial(b), factorial(n), factorial(a)*factorial(b), ans)

	case 3:
		// Factorial algebraic simplification: (n! + (n - 1)!) / (n - 1)! = n + 1
		n := 4 + rand.Intn(3) + mathutil.ScaleInt(ctx.Difficulty, 0, 3) // 4..9
		ans = n + 1

		prompt = fmt.Sprintf("Calcule a expressão com fatoriais \\(\\frac{%d! + %d!}{%d!}\\).", n, n-1, n-1)
		expl = fmt.Sprintf("Subobjetivo 1: Enunciar a fórmula aplicável. Coloque \\((n - 1)!\\) em evidência no numerador usando a recorrência \\(n! = n \\times (n - 1)!\\): \\(\\frac{n! + (n - 1)!}{(n - 1)!} = \\frac{(n - 1)!(n + 1)}{(n - 1)!} = n + 1\\).\nSubobjetivo 2: Substituir os parâmetros. Substitua \\(n = %d\\) na fórmula simplificada \\(n + 1\\): %d + 1.\nSubobjetivo 3: Calcular e simplificar. Some os termos: %d + 1 = %d.", n, n, n, ans)

	case 4:
		// Partial permutation: P(n, 3) = n! / (n - 3)!
		n := 5 + rand.Intn(3) + mathutil.ScaleInt(ctx.Difficulty, 0, 3) // 5..10
		ans = n * (n - 1) * (n - 2)

		prompt = fmt.Sprintf("Calcule o número de permutações de %d itens tomados 3 a 3, definido por \\(P(%d, 3) = \\frac{%d!}{(%d - 3)!}\\).", n, n, n, n)
		expl = fmt.Sprintf("Subobjetivo 1: Enunciar a fórmula aplicável. A fórmula de permutação para \\(r\\) seleções ordenadas de \\(n\\) itens é \\(P(n, r) = \\frac{n!}{(n - r)!} = n \\times (n - 1) \\times \\cdots \\times (n - r + 1)\\).\nSubobjetivo 2: Substituir os parâmetros. Para \\(n = %d\\) e \\(r = 3\\), o produto é %d \\times %d \\times %d.\nSubobjetivo 3: Calcular e simplificar. Multiplique os termos consecutivos: %d \\times %d \\times %d = %d.", n, n, n-1, n-2, n, n-1, n-2, ans)
	}

	return generator.Problem{
		Question:    prompt,
		Answer:      strconv.Itoa(ans),
		Explanation: expl,
		Facts: map[string]string{
			"answer":     strconv.Itoa(ans),
			"template":   strconv.Itoa(mode),
			"difficulty": fmt.Sprintf("%.2f", ctx.Difficulty),
		},
	}
}

// ----- 3. multinomial (discrete.combinatorics.multinomial) -----

type multinomialGen struct{}

func (g *multinomialGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	mode := rand.Intn(5)
	var prompt, expl string
	var ans int

	switch mode {
	case 0:
		// Word anagrams drawn from a composition, so the word itself varies rather than being
		// one of six fixed strings: the letters and their multiplicities both change.
		n := 5 + rand.Intn(3) + mathutil.ScaleInt(ctx.Difficulty, 0, 4) // 5..11
		kinds := 2 + rand.Intn(2)
		if kinds > n-1 {
			kinds = n - 1
		}
		counts := batchWordCounts(n, kinds)
		letters := "ABCD"
		var b strings.Builder
		descs := make([]string, len(counts))
		for i, k := range counts {
			for j := 0; j < k; j++ {
				b.WriteByte(letters[i])
			}
			descs[i] = fmt.Sprintf("%d %cs", k, letters[i])
		}
		runes := []rune(b.String())
		rand.Shuffle(len(runes), func(i, j int) { runes[i], runes[j] = runes[j], runes[i] })
		word := string(runes)
		desc := strings.Join(descs[:len(descs)-1], ", ") + " e " + descs[len(descs)-1]
		ans = multinomialCoeff(n, counts)

		factTerms := make([]string, len(counts))
		for i, c := range counts {
			factTerms[i] = fmt.Sprintf("%d!", c)
		}
		denomStr := strings.Join(factTerms, " · ")

		prompt = fmt.Sprintf("Quantos arranjos distintos de letras podem ser formados usando todas as letras da palavra \"%s\"?", word)
		expl = fmt.Sprintf("Subobjetivo 1: Enunciar a fórmula aplicável. O número de permutações distintas de um multiconjunto de n itens com frequências de repetição k_1, k_2, ..., k_m é o coeficiente multinomial: n! dividido por k_1! · k_2! · ... · k_m!.\nSubobjetivo 2: Substituir os parâmetros. A palavra \"%s\" tem %d letras, com contagens de caracteres %s, então a contagem é %d! / (%s).\nSubobjetivo 3: Calcular e simplificar. %d! = %d, e dividir pelas ordens das repetições dá %d.", word, n, desc, n, denomStr, n, factorial(n), ans)

	case 1:
		// Colored flags in a vertical line
		width := 2 + mathutil.ScaleInt(ctx.Difficulty, 0, 4)
		r := 2 + rand.Intn(width)
		b := 2 + rand.Intn(width)
		gCount := 1 + rand.Intn(2+mathutil.ScaleInt(ctx.Difficulty, 0, 2))
		n := r + b + gCount
		ans = multinomialCoeff(n, []int{r, b, gCount})

		prompt = fmt.Sprintf("Um mastro de sinais exibe %d bandeiras em uma linha vertical: %d bandeiras vermelhas idênticas, %d bandeiras azuis idênticas e %d bandeiras verdes idênticas. Quantos sinais de bandeiras distintos podem ser formados?", n, r, b, gCount)
		expl = fmt.Sprintf("Subobjetivo 1: Enunciar a fórmula aplicável. O número de arranjos lineares únicos de \\(n\\) objetos coloridos com contagens repetidas \\(n_1, n_2, n_3\\) é \\(\\frac{n!}{n_1! \\cdot n_2! \\cdot n_3!}\\).\nSubobjetivo 2: Substituir os parâmetros. Para \\(n = %d\\) bandeiras no total, com %d vermelhas, %d azuis e %d verdes, escreva \\(\\frac{%d!}{%d! \\cdot %d! \\cdot %d!}\\).\nSubobjetivo 3: Calcular e simplificar. Calcule os fatoriais: \\(\\frac{%d}{%d} = %d\\).", n, r, b, gCount, n, r, b, gCount, factorial(n), factorial(r)*factorial(b)*factorial(gCount), ans)

	case 2:
		// Partitioning into labeled groups of sizes k1, k2, k3
		width := 2 + mathutil.ScaleInt(ctx.Difficulty, 0, 4)
		k1 := 2 + rand.Intn(width)
		k2 := 2 + rand.Intn(width)
		k3 := 1 + rand.Intn(2+mathutil.ScaleInt(ctx.Difficulty, 0, 2))
		n := k1 + k2 + k3
		ans = multinomialCoeff(n, []int{k1, k2, k3})

		prompt = fmt.Sprintf("De quantas maneiras %d estudantes distintos podem ser divididos em três grupos de pesquisa distintos de tamanhos %d, %d e %d, respectivamente?", n, k1, k2, k3)
		expl = fmt.Sprintf("Subobjetivo 1: Enunciar a fórmula aplicável. Particionar \\(n\\) itens distintos em grupos rotulados de tamanhos \\(k_1, k_2, k_3\\) (em que \\(k_1 + k_2 + k_3 = n\\)) é dado por \\(\\binom{n}{k_1, k_2, k_3} = \\frac{n!}{k_1! \\cdot k_2! \\cdot k_3!}\\).\nSubobjetivo 2: Substituir os parâmetros. Com \\(n = %d\\) e tamanhos de grupo %d, %d e %d, escreva \\(\\frac{%d!}{%d! \\cdot %d! \\cdot %d!}\\).\nSubobjetivo 3: Calcular e simplificar. Calcule os fatoriais e simplifique: \\(\\frac{%d}{%d} = %d\\).", n, k1, k2, k3, n, k1, k2, k3, factorial(n), factorial(k1)*factorial(k2)*factorial(k3), ans)

	case 3:
		// Multinomial theorem coefficient: coeff of x^a y^b z^c in (x + y + z)^n
		width := 2 + mathutil.ScaleInt(ctx.Difficulty, 0, 4)
		a := 1 + rand.Intn(width)
		b := 1 + rand.Intn(width)
		c := 1 + mathutil.ScaleInt(ctx.Difficulty, 0, 2) + rand.Intn(2)
		n := a + b + c
		ans = multinomialCoeff(n, []int{a, b, c})

		prompt = fmt.Sprintf("Encontre o coeficiente de \\(x^{%d} y^{%d} z^{%d}\\) na expansão algébrica de \\((x + y + z)^{%d}\\).", a, b, c, n)
		expl = fmt.Sprintf("Subobjetivo 1: Enunciar a fórmula aplicável. Pelo teorema multinomial, o coeficiente de \\(x^a y^b z^c\\) em \\((x + y + z)^n\\), em que \\(a + b + c = n\\), é dado por \\(\\binom{n}{a, b, c} = \\frac{n!}{a! \\cdot b! \\cdot c!}\\).\nSubobjetivo 2: Substituir os parâmetros. Para os expoentes \\(a = %d\\), \\(b = %d\\) e \\(c = %d\\) com expoente total \\(n = %d\\), escreva \\(\\frac{%d!}{%d! \\cdot %d! \\cdot %d!}\\).\nSubobjetivo 3: Calcular e simplificar. Calcule os fatoriais e divida: \\(\\frac{%d}{%d} = %d\\).", a, b, c, n, n, a, b, c, factorial(n), factorial(a)*factorial(b)*factorial(c), ans)

	case 4:
		// 3D grid path walk
		width := 2 + mathutil.ScaleInt(ctx.Difficulty, 0, 4)
		x := 1 + rand.Intn(width)
		y := 1 + rand.Intn(width)
		z := 1 + mathutil.ScaleInt(ctx.Difficulty, 0, 2) + rand.Intn(2)
		n := x + y + z
		ans = multinomialCoeff(n, []int{x, y, z})

		prompt = fmt.Sprintf("Quantos caminhos de grade da origem \\((0, 0, 0)\\) até \\((%d, %d, %d)\\) existem no espaço tridimensional se cada passo se move uma unidade na direção positiva de \\(x\\), \\(y\\) ou \\(z\\)?", x, y, z)
		expl = fmt.Sprintf("Subobjetivo 1: Enunciar a fórmula aplicável. Um caminho de grade em três dimensões que exige \\(x\\) passos em \\(X\\), \\(y\\) passos em \\(Y\\) e \\(z\\) passos em \\(Z\\) é um arranjo de um multiconjunto de comprimento total \\(n = x + y + z\\): \\(\\frac{(x + y + z)!}{x! \\cdot y! \\cdot z!}\\).\nSubobjetivo 2: Substituir os parâmetros. Com %d passos em \\(x\\), %d passos em \\(y\\) e %d passos em \\(z\\), total de passos \\(n = %d\\).\nSubobjetivo 3: Calcular e simplificar. Calcule \\(\\frac{%d!}{%d! \\cdot %d! \\cdot %d!} = %d\\).", x, y, z, n, n, x, y, z, ans)
	}

	return generator.Problem{
		Question:    prompt,
		Answer:      strconv.Itoa(ans),
		Explanation: expl,
		Facts: map[string]string{
			"answer":     strconv.Itoa(ans),
			"template":   strconv.Itoa(mode),
			"difficulty": fmt.Sprintf("%.2f", ctx.Difficulty),
		},
	}
}

// ----- 4. circular (discrete.combinatorics.circular) -----

type circularGen struct{}

func (g *circularGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	mode := rand.Intn(5)
	var prompt, expl string
	var ans int

	switch mode {
	case 0:
		// Standard circular seating: (n - 1)!
		n := 4 + rand.Intn(2) + mathutil.ScaleInt(ctx.Difficulty, 0, 2) // 4..7
		ans = factorial(n - 1)

		prompt = fmt.Sprintf("De quantas maneiras distintas %d pessoas podem se sentar ao redor de uma mesa circular, em que arranjos que diferem apenas por rotação são considerados equivalentes?", n)
		expl = fmt.Sprintf("Subobjetivo 1: Enunciar a fórmula aplicável. O número de permutações circulares de \\(n\\) objetos distintos em que rotações são idênticas é \\(P_c(n) = (n - 1)!\\).\nSubobjetivo 2: Substituir os parâmetros. Fixar uma pessoa para quebrar a simetria rotacional deixa \\((%d - 1)! = %d!\\) maneiras de arranjar os convidados restantes.\nSubobjetivo 3: Calcular e simplificar. Calcule o fatorial: %d! = %d.", n, n-1, n-1, ans)

	case 1:
		// Circular seating with 2 adjacent people: 2 * (n - 2)!
		n := 5 + rand.Intn(2) + mathutil.ScaleInt(ctx.Difficulty, 0, 2) // 5..8
		ans = 2 * factorial(n-2)

		prompt = fmt.Sprintf("De quantas maneiras %d pessoas podem se sentar ao redor de uma mesa circular se dois convidados específicos (Alice e Bob) devem se sentar um ao lado do outro?", n)
		expl = fmt.Sprintf("Meta 1: Enunciar a fórmula geral. Trate os dois convidados adjacentes como um único bloco combinado. Isso deixa \\(n - 1\\) entidades para se sentarem em círculo de \\(((n - 1) - 1)! = (n - 2)!\\) maneiras. Dentro do bloco, os dois convidados podem se organizar de \\(2! = 2\\) maneiras. Total: \\(2 \\times (n - 2)!\\).\nMeta 2: Substituir os parâmetros. Para \\(n = %d\\), a fórmula dá \\(2 \\times (%d - 2)! = 2 \\times %d!\\).\nMeta 3: Calcular e simplificar. Multiplique pelos arranjos internos: 2 \\times %d = %d.", n, n, n-2, factorial(n-2), ans)

	case 2:
		// Circular seating with 2 people NOT adjacent: (n - 3) * (n - 2)!
		n := 5 + rand.Intn(2) + mathutil.ScaleInt(ctx.Difficulty, 0, 2) // 5..8
		total := factorial(n - 1)
		adj := 2 * factorial(n-2)
		ans = total - adj

		prompt = fmt.Sprintf("De quantas maneiras %d pessoas podem se sentar ao redor de uma mesa circular se dois convidados específicos NÃO devem se sentar um ao lado do outro?", n)
		expl = fmt.Sprintf("Meta 1: Enunciar a fórmula geral. Aplique o princípio do complemento: subtraia os arranjos em que os dois convidados estão adjacentes do total de arranjos circulares: \\(N = (n - 1)! - 2(n - 2)!\\).\nMeta 2: Substituir os parâmetros. O total de arranjos circulares é \\((%d - 1)! = %d! = %d\\), e os arranjos adjacentes são \\(2 \\times (%d - 2)! = 2 \\times %d = %d\\).\nMeta 3: Calcular e simplificar. Subtraia para encontrar os arranjos não adjacentes: %d - %d = %d.", n, n-1, total, n, factorial(n-2), adj, total, adj, ans)

	case 3:
		// Alternating seating: (n - 1)! * n!
		n := 3 + rand.Intn(2) + mathutil.ScaleInt(ctx.Difficulty, 0, 1) // 3..5
		ans = factorial(n-1) * factorial(n)

		prompt = fmt.Sprintf("De quantas maneiras %d homens e %d mulheres podem se sentar alternadamente ao redor de uma mesa circular?", n, n)
		expl = fmt.Sprintf("Meta 1: Enunciar a fórmula geral. Primeiro, organize os \\(n\\) homens em círculo de \\((n - 1)!\\) maneiras. Isso define \\(n\\) espaços intermediários distintos para as \\(n\\) mulheres, que podem ser organizadas de \\(n!\\) maneiras. Total: \\((n - 1)! \\times n!\\).\nMeta 2: Substituir os parâmetros. Para \\(n = %d\\), o produto é \\((%d - 1)! \\times %d! = %d! \\times %d!\\).\nMeta 3: Calcular e simplificar. Multiplique os fatoriais: %d \\times %d = %d.", n, n, n, n-1, n, factorial(n-1), factorial(n), ans)

	case 4:
		// Key ring / necklace with reflection symmetry: (n - 1)! / 2
		n := 4 + rand.Intn(2) + mathutil.ScaleInt(ctx.Difficulty, 0, 2) // 4..7
		ans = factorial(n-1) / 2

		prompt = fmt.Sprintf("Quantos chaveiros distintos podem ser formados usando %d chaves distintas se tanto as rotações quanto virar o chaveiro de cabeça para baixo forem considerados equivalentes?", n)
		expl = fmt.Sprintf("Meta 1: Enunciar a fórmula geral. Quando tanto as simetrias de rotação quanto as de reflexão são equivalentes (como em um chaveiro ou colar), o número de arranjos distintos é dado por \\(\\frac{(n - 1)!}{2}\\).\nMeta 2: Substituir os parâmetros. Para \\(n = %d\\), calcule \\(\\frac{(%d - 1)!}{2} = \\frac{%d!}{2}\\).\nMeta 3: Calcular e simplificar. Calcule o fatorial e divida por 2: %d / 2 = %d.", n, n, n-1, factorial(n-1), ans)
	}

	return generator.Problem{
		Question:    prompt,
		Answer:      strconv.Itoa(ans),
		Explanation: expl,
		Facts: map[string]string{
			"answer":     strconv.Itoa(ans),
			"template":   strconv.Itoa(mode),
			"difficulty": fmt.Sprintf("%.2f", ctx.Difficulty),
		},
	}
}

// ----- 5. derangement (discrete.combinatorics.derangement) -----

type derangementGen struct{}

func (g *derangementGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	mode := rand.Intn(5)
	var prompt, expl string
	var ans int

	switch mode {
	case 0:
		// Direct derangement / Secret Santa
		n := 3 + rand.Intn(2) + mathutil.ScaleInt(ctx.Difficulty, 0, 2) // 3..6
		ans = derangement(n)

		prompt = fmt.Sprintf("Em um amigo secreto entre %d participantes, cada pessoa traz um presente e recebe um presente. Quantos resultados fazem com que ninguém receba o próprio presente (um desarranjo completo \\(D_{%d}\\))?", n, n)
		expl = fmt.Sprintf("Meta 1: Enunciar a fórmula geral. Um desarranjo \\(D_n\\) é uma permutação sem pontos fixos, dada pela fórmula de inclusão-exclusão \\(D_n = n! \\sum_{k=0}^n \\frac{(-1)^k}{k!}\\).\nMeta 2: Substituir os parâmetros. Para \\(n = %d\\), calcule a expansão alternada do subfatorial.\nMeta 3: Calcular e simplificar. O valor do desarranjo é \\(D_{%d} = %d\\).", n, n, ans)

	case 1:
		// Exactly 1 fixed point: n * D_{n - 1}
		n := 4 + rand.Intn(2) + mathutil.ScaleInt(ctx.Difficulty, 0, 1) // 4..6
		dSub := derangement(n - 1)
		ans = n * dSub

		prompt = fmt.Sprintf("Quantas permutações de \\(\\{1, 2, \\dots, %d\\}\\) deixam exatamente um elemento fixo em sua posição original?", n)
		expl = fmt.Sprintf("Meta 1: Enunciar a fórmula geral. Para ter exatamente um ponto fixo, escolha o elemento fixo de \\(\\binom{n}{1} = n\\) maneiras e desarranje os \\(n - 1\\) elementos restantes de \\(D_{n-1}\\) maneiras: \\(N = n \\times D_{n-1}\\).\nMeta 2: Substituir os parâmetros. Para \\(n = %d\\), há %d escolhas para o elemento fixo e \\(D_{%d} = %d\\) desarranjos para o restante.\nMeta 3: Calcular e simplificar. Multiplique as escolhas: %d \\times %d = %d.", n, n, n-1, dSub, n, dSub, ans)

	case 2:
		// Exactly 2 fixed points: nCr(n, 2) * D_{n - 2}
		n := 4 + rand.Intn(2) + mathutil.ScaleInt(ctx.Difficulty, 0, 1) // 4..6
		comb := nCr(n, 2)
		dSub := derangement(n - 2)
		ans = comb * dSub

		prompt = fmt.Sprintf("Quantas permutações de \\(\\{1, 2, \\dots, %d\\}\\) deixam exatamente dois elementos fixos em suas posições originais?", n)
		expl = fmt.Sprintf("Meta 1: Enunciar a fórmula geral. Escolha as 2 posições fixas de \\(\\binom{n}{2}\\) maneiras e desarranje os \\(n - 2\\) elementos restantes de \\(D_{n-2}\\) maneiras: \\(N = \\binom{n}{2} \\times D_{n-2}\\).\nMeta 2: Substituir os parâmetros. Para \\(n = %d\\), \\(\\binom{%d}{2} = %d\\) e \\(D_{%d} = %d\\).\nMeta 3: Calcular e simplificar. Multiplique as combinações e os desarranjos: %d \\times %d = %d.", n, n, comb, n-2, dSub, comb, dSub, ans)

	case 3:
		// At least one fixed point: n! - D_n
		n := 3 + rand.Intn(2) + mathutil.ScaleInt(ctx.Difficulty, 0, 2) // 3..6
		total := factorial(n)
		dVal := derangement(n)
		ans = total - dVal

		prompt = fmt.Sprintf("Quantas permutações de %d elementos deixam pelo menos um elemento fixo em sua posição original?", n)
		expl = fmt.Sprintf("Meta 1: Enunciar a fórmula geral. Pelo princípio do complemento, o número de permutações com pelo menos um ponto fixo é o total de permutações menos os desarranjos completos: \\(N = n! - D_n\\).\nMeta 2: Substituir os parâmetros. Para \\(n = %d\\), o total de permutações é \\(%d! = %d\\) e os desarranjos são \\(D_{%d} = %d\\).\nMeta 3: Calcular e simplificar. Subtraia os desarranjos do total: %d - %d = %d.", n, n, total, n, dVal, total, dVal, ans)

	case 4:
		// Derangement recurrence step: D_n = (n - 1)(D_{n - 1} + D_{n - 2})
		n := 4 + rand.Intn(2) + mathutil.ScaleInt(ctx.Difficulty, 0, 1) // 4..6
		dPrev2 := derangement(n - 2)
		dPrev1 := derangement(n - 1)
		ans = (n - 1) * (dPrev1 + dPrev2)

		prompt = fmt.Sprintf("Usando a relação de recorrência dos desarranjos \\(D_n = (n - 1)(D_{n-1} + D_{n-2})\\), dado que \\(D_{%d} = %d\\) e \\(D_{%d} = %d\\), calcule o valor de \\(D_{%d}\\).", n-2, dPrev2, n-1, dPrev1, n)
		expl = fmt.Sprintf("Meta 1: Enunciar a fórmula geral. A recorrência linear padrão para desarranjos é \\(D_n = (n - 1)(D_{n-1} + D_{n-2})\\).\nMeta 2: Substituir os parâmetros. Com \\(n = %d\\), substitua \\(D_{%d} = %d\\) e \\(D_{%d} = %d\\): \\((%d - 1)(%d + %d)\\).\nMeta 3: Calcular e simplificar. Some dentro dos parênteses e multiplique: %d \\times %d = %d.", n, n-1, dPrev1, n-2, dPrev2, n, dPrev1, dPrev2, n-1, dPrev1+dPrev2, ans)
	}

	return generator.Problem{
		Question:    prompt,
		Answer:      strconv.Itoa(ans),
		Explanation: expl,
		Facts: map[string]string{
			"answer":     strconv.Itoa(ans),
			"template":   strconv.Itoa(mode),
			"difficulty": fmt.Sprintf("%.2f", ctx.Difficulty),
		},
	}
}

// ----- 6. catalan (discrete.combinatorics.catalan) -----

type catalanGen struct{}

func (g *catalanGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	mode := rand.Intn(5)
	var prompt, expl string
	var ans int

	switch mode {
	case 0:
		// Direct Catalan number
		n := 2 + rand.Intn(3) + mathutil.ScaleInt(ctx.Difficulty, 0, 4) // 2..8
		ans = catalan(n)
		comb := nCr(2*n, n)

		prompt = fmt.Sprintf("Calcule o %d-ésimo número de Catalan \\(C_{%d} = \\frac{1}{%d + 1}\\binom{%d}{%d}\\).", n, n, n, 2*n, n)
		expl = fmt.Sprintf("Meta 1: Enunciar a fórmula geral. O \\(n\\)-ésimo número de Catalan é definido por \\(C_n = \\frac{1}{n + 1}\\binom{2n}{n} = \\frac{(2n)!}{(n + 1)! \\cdot n!}\\).\nMeta 2: Substituir os parâmetros. Para \\(n = %d\\), escreva \\(\\frac{1}{%d}\\binom{%d}{%d} = \\frac{1}{%d} \\times %d\\).\nMeta 3: Calcular e simplificar. Divida por \\(n + 1\\): %d / %d = %d.", n, n+1, 2*n, n, n+1, comb, comb, n+1, ans)

	case 1:
		// Valid parentheses strings
		n := 2 + rand.Intn(3) + mathutil.ScaleInt(ctx.Difficulty, 0, 4) // 2..8
		ans = catalan(n)
		comb := nCr(2*n, n)

		prompt = fmt.Sprintf("Quantas cadeias de %d pares de parênteses corretamente balanceadas (como \"((()))\" ou \"()()()\") podem ser formadas?", n)
		expl = fmt.Sprintf("Meta 1: Enunciar a fórmula geral. O número de expressões válidas formadas a partir de \\(n\\) pares de parênteses balanceados corresponde bijetivamente às palavras de Dyck contadas pelo \\(n\\)-ésimo número de Catalan: \\(C_n = \\frac{1}{n + 1}\\binom{2n}{n}\\).\nMeta 2: Substituir os parâmetros. Para %d pares de parênteses, calcule \\(C_{%d} = \\frac{1}{%d}\\binom{%d}{%d}\\).\nMeta 3: Calcular e simplificar. Calcule o coeficiente binomial \\(\\binom{%d}{%d} = %d\\) e divida: %d / %d = %d.", n, n, n+1, 2*n, n, 2*n, n, comb, comb, n+1, ans)

	case 2:
		// Monotonic lattice paths not crossing diagonal
		n := 2 + rand.Intn(3) + mathutil.ScaleInt(ctx.Difficulty, 0, 4) // 2..8
		ans = catalan(n)
		comb := nCr(2*n, n)

		prompt = fmt.Sprintf("Quantos caminhos monótonos em grade de \\((0, 0)\\) até \\((%d, %d)\\) usam apenas passos unitários \\((+1, 0)\\) e \\((0, +1)\\) sem nunca passar estritamente acima da linha diagonal \\(y = x\\)?", n, n)
		expl = fmt.Sprintf("Meta 1: Enunciar a fórmula geral. Caminhos monótonos em grade de \\((0, 0)\\) até \\((n, n)\\) que permanecem sobre ou abaixo da linha diagonal \\(y = x\\) são contados pelo número de Catalan \\(C_n = \\frac{1}{n + 1}\\binom{2n}{n}\\).\nMeta 2: Substituir os parâmetros. Para dimensões de grade %d \\times %d, calcule \\(C_{%d} = \\frac{1}{%d}\\binom{%d}{%d}\\).\nMeta 3: Calcular e simplificar. Calcule \\(\\binom{%d}{%d} = %d\\) e simplifique: %d / %d = %d.", n, n, n, n+1, 2*n, n, 2*n, n, comb, comb, n+1, ans)

	case 3:
		// Full binary trees with n internal nodes
		n := 2 + rand.Intn(3) + mathutil.ScaleInt(ctx.Difficulty, 0, 4) // 2..8
		ans = catalan(n)
		comb := nCr(2*n, n)

		prompt = fmt.Sprintf("Quantas árvores binárias completas com raiz distintas têm exatamente %d vértices internos (nós que possuem exatamente dois vértices filhos)?", n)
		expl = fmt.Sprintf("Meta 1: Enunciar a fórmula geral. O número de árvores binárias com raiz distintas com \\(n\\) nós internos (ou \\(n + 1\\) folhas) é dado pelo \\(n\\)-ésimo número de Catalan \\(C_n = \\frac{1}{n + 1}\\binom{2n}{n}\\).\nMeta 2: Substituir os parâmetros. Para \\(n = %d\\) vértices internos, escreva \\(C_{%d} = \\frac{1}{%d}\\binom{%d}{%d}\\).\nMeta 3: Calcular e simplificar. Calcule o termo binomial \\(\\binom{%d}{%d} = %d\\) e divida: %d / %d = %d.", n, n, n+1, 2*n, n, 2*n, n, comb, comb, n+1, ans)

	case 4:
		// Convex polygon triangulation
		// vertices k = n + 2, where n in 2..5 => k in 4..7
		n := 2 + rand.Intn(3) + mathutil.ScaleInt(ctx.Difficulty, 0, 4) // 2..8
		k := n + 2
		polyNames := map[int]string{
			4: "quadrilateral",
			5: "pentagon",
			6: "hexagon",
			7: "heptagon",
			8: "octagon",
		}
		ans = catalan(n)
		comb := nCr(2*n, n)

		prompt = fmt.Sprintf("De quantas maneiras um %s convexo (com %d vértices) pode ser triangulado em triângulos traçando diagonais internas que não se cruzam?", polyNames[k], k)
		expl = fmt.Sprintf("Meta 1: Enunciar a fórmula geral. O teorema da divisão de polígonos de Euler afirma que um polígono convexo com \\(k\\) vértices pode ser particionado em triângulos por diagonais que não se cruzam de \\(C_{k-2}\\) maneiras, onde \\(C_m = \\frac{1}{m + 1}\\binom{2m}{m}\\).\nMeta 2: Substituir os parâmetros. Para um %d-gono, o índice é \\(m = %d - 2 = %d\\). Calcule \\(C_{%d} = \\frac{1}{%d}\\binom{%d}{%d}\\).\nMeta 3: Calcular e simplificar. Calcule \\(\\binom{%d}{%d} = %d\\) e divida: %d / %d = %d.", k, k, n, n, n+1, 2*n, n, 2*n, n, comb, comb, n+1, ans)
	}

	return generator.Problem{
		Question:    prompt,
		Answer:      strconv.Itoa(ans),
		Explanation: expl,
		Facts: map[string]string{
			"answer":     strconv.Itoa(ans),
			"template":   strconv.Itoa(mode),
			"difficulty": fmt.Sprintf("%.2f", ctx.Difficulty),
		},
	}
}
