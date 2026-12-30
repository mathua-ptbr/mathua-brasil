package abstract

// Wave 23 abstract algebra: group structure, commutative algebra, homological
// algebra, field theory and representation theory. Every family returns an
// integer and publishes its drawn parameters in Facts.

import (
	"fmt"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

func registerWave23(reg *generator.Registry) {
	for id, kind := range map[string]string{
		"abstract.group.conjugacy":              "conjugacy",
		"abstract.group.normalizer":             "normalizer",
		"abstract.group.derived_series":         "derived",
		"abstract.group.frattini":               "frattini",
		"abstract.group.hall":                   "hall",
		"abstract.group.exponent":               "exponent",
		"abstract.group.transfer":               "transfer",
		"abstract.group.cohomology":             "cohomology",
		"abstract.group.burnside_lemma":         "burnside",
		"abstract.group.permutation_character":  "permchar",
		"abstract.rings.groebner":               "groebner",
		"abstract.rings.regular":                "regular",
		"abstract.rings.krull":                  "krull",
		"abstract.rings.integral_closure":       "integral",
		"abstract.rings.dvr":                    "dvr",
		"abstract.rings.artinian":               "artinian",
		"abstract.rings.local":                  "localt",
		"abstract.rings.symmetric_algebra":      "symalg",
		"abstract.rings.flat":                   "flat",
		"abstract.rings.completion":             "completion",
		"abstract.structures.projective":        "projective",
		"abstract.structures.injective":         "injective",
		"abstract.structures.spectral_sequence": "spectral",
		"abstract.structures.chain_homotopy":    "homotopy",
		"abstract.structures.derived_functor":   "derivedfun",
		"abstract.structures.exact_functor":     "exactfun",
		"abstract.structures.direct_limit":      "directlimit",
		"abstract.structures.free_resolution":   "resolution",
		"abstract.field.perfect":                "perfect",
		"abstract.field.normal":                 "normal",
		"abstract.field.primitive_element":      "primitive",
		"abstract.field.artin":                  "artin",
		"abstract.field.kummer":                 "kummer",
		"abstract.field.hilbert90":              "hilbert90",
		"abstract.field.local":                  "localfield",
		"abstract.field.padic":                  "padic",
		"abstract.rep.orthogonality":            "orthogonality",
		"abstract.rep.regular":                  "regularrep",
		"abstract.rep.tensor":                   "tensor",
		"abstract.rep.restriction":              "restriction",
		"abstract.rep.frobenius":                "frobenius",
		"abstract.rep.fourier":                  "fourier",
		"abstract.rep.young":                    "young",
		"abstract.rep.burnside_pq":              "burnsidepq",
	} {
		reg.Register(id, &w23Gen{kind: kind})
	}
}

type w23Gen struct{ kind string }

func (g *w23Gen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ctx.KPOrdinal
	if kp < 1 || kp > 3 {
		kp = 1 + rand.Intn(3)
	}
	switch g.kind {
	case "conjugacy":
		return w23Conjugacy(kp)
	case "normalizer":
		return w23Normalizer(kp)
	case "derived":
		return w23Derived(kp)
	case "frattini":
		return w23Frattini(kp)
	case "hall":
		return w23Hall(kp)
	case "exponent":
		return w23Exponent(kp)
	case "transfer":
		return w23Transfer(kp)
	case "cohomology":
		return w23Cohomology(kp)
	case "burnside":
		return w23Burnside(kp)
	case "permchar":
		return w23PermChar(kp)
	case "groebner":
		return w23Groebner(kp)
	case "regular":
		return w23Regular(kp)
	case "krull":
		return w23Krull(kp)
	case "integral":
		return w23Integral(kp)
	case "dvr":
		return w23DVR(kp)
	case "artinian":
		return w23Artinian(kp)
	case "localt":
		return w23Local(kp)
	case "symalg":
		return w23SymAlg(kp)
	case "flat":
		return w23Flat(kp)
	case "completion":
		return w23Completion(kp)
	case "projective":
		return w23Projective(kp)
	case "injective":
		return w23Injective(kp)
	case "spectral":
		return w23Spectral(kp)
	case "homotopy":
		return w23Homotopy(kp)
	case "derivedfun":
		return w23DerivedFunctor(kp)
	case "exactfun":
		return w23ExactFunctor(kp)
	case "directlimit":
		return w23DirectLimit(kp)
	case "resolution":
		return w23Resolution(kp)
	case "perfect":
		return w23Perfect(kp)
	case "normal":
		return w23Normal(kp)
	case "primitive":
		return w23Primitive(kp)
	case "artin":
		return w23Artin(kp)
	case "kummer":
		return w23Kummer(kp)
	case "hilbert90":
		return w23Hilbert90(kp)
	case "localfield":
		return w23LocalField(kp)
	case "padic":
		return w23PAdic(kp)
	case "orthogonality":
		return w23Orthogonality(kp)
	case "regularrep":
		return w23RegularRep(kp)
	case "tensor":
		return w23Tensor(kp)
	case "restriction":
		return w23Restriction(kp)
	case "frobenius":
		return w23Frobenius(kp)
	case "fourier":
		return w23Fourier(kp)
	case "young":
		return w23Young(kp)
	case "burnsidepq":
		return w23BurnsidePQ(kp)
	}
	return w23P(kp, "Quanto é 2 + 2? (digite um número)", "4", "2 + 2 = 4.", nil)
}

func w23N(lo, hi int) int { return lo + rand.Intn(hi-lo+1) }

func w23P(o int, q, a, ex string, f map[string]string) generator.Problem {
	if f == nil {
		f = map[string]string{}
	}
	f["answer"] = a
	return generator.Problem{Question: q, Answer: a, Explanation: ex, Facts: f, KPOrdinal: o}
}

func w23I(f map[string]string, k string, v int) { f[k] = strconv.Itoa(v) }

func w23Pow(b, e int) int {
	out := 1
	for i := 0; i < e; i++ {
		out *= b
	}
	return out
}

func w23Binom(n, k int) int {
	if k < 0 || k > n {
		return 0
	}
	if k > n-k {
		k = n - k
	}
	out := 1
	for i := 1; i <= k; i++ {
		out = out * (n - k + i) / i
	}
	return out
}

func w23Factorial(n int) int {
	out := 1
	for i := 2; i <= n; i++ {
		out *= i
	}
	return out
}

func w23LCM(a, b int) int {
	x, y := a, b
	for y != 0 {
		x, y = y, x%y
	}
	return a / x * b
}

func w23Totient(n int) int {
	out := n
	m := n
	for p := 2; p*p <= m; p++ {
		if m%p == 0 {
			for m%p == 0 {
				m /= p
			}
			out -= out / p
		}
	}
	if m > 1 {
		out -= out / m
	}
	return out
}

func w23Prime(n int) bool {
	if n < 2 {
		return false
	}
	for i := 2; i*i <= n; i++ {
		if n%i == 0 {
			return false
		}
	}
	return true
}

func w23Primes(lo, hi int) []int {
	out := []int{}
	for i := lo; i <= hi; i++ {
		if w23Prime(i) {
			out = append(out, i)
		}
	}
	return out
}

func w23Partitions(n int) int {
	dp := make([]int, n+1)
	dp[0] = 1
	for part := 1; part <= n; part++ {
		for s := part; s <= n; s++ {
			dp[s] += dp[s-part]
		}
	}
	return dp[n]
}

func w23Conjugacy(o int) generator.Problem {
	n := w23N(2, 20)
	f := map[string]string{}
	w23I(f, "n", n)
	switch o {
	case 1:
		return w23P(o, fmt.Sprintf("Quantas classes de conjugação o grupo simétrico S_%d tem?", n), strconv.Itoa(w23Partitions(n)), "As classes de conjugação de S_n são indexadas pelas partições de n.", f)
	case 2:
		return w23P(o, fmt.Sprintf("Quantos elementos pertencem à classe de conjugação das transposições em S_%d?", n), strconv.Itoa(w23Binom(n, 2)), "Uma transposição é escolhida pelo seu par não ordenado de pontos.", f)
	default:
		return w23P(o, fmt.Sprintf("Quantos elementos o grupo simétrico S_%d tem?", n), strconv.Itoa(w23Factorial(n)), "A ordem é n fatorial.", f)
	}
}

func w23Normalizer(o int) generator.Problem {
	n := w23N(3, 20)
	f := map[string]string{}
	w23I(f, "n", n)
	switch o {
	case 1:
		return w23P(o, fmt.Sprintf("Quantos elementos tem o centralizador de um n-ciclo em S_%d?", n), strconv.Itoa(n), "O centralizador de um n-ciclo é o grupo cíclico que ele gera.", f)
	case 2:
		return w23P(o, fmt.Sprintf("Qual é o índice do centralizador de um n-ciclo em S_%d?", n), strconv.Itoa(w23Factorial(n)/n), "O índice é o tamanho da classe.", f)
	default:
		return w23P(o, fmt.Sprintf("Qual é a ordem do centro de S_%d?", n), "1", "O grupo simétrico tem centro trivial.", f)
	}
}

func w23Derived(o int) generator.Problem {
	n := w23N(3, 20)
	f := map[string]string{}
	w23I(f, "n", n)
	length := 2
	if n == 4 {
		length = 3
	}
	switch o {
	case 1:
		return w23P(o, fmt.Sprintf("Qual é o comprimento derivado do grupo simétrico S_%d?", n), strconv.Itoa(length), "S_4 precisa de três passos; todos os outros S_n precisam de dois.", f)
	case 2:
		return w23P(o, fmt.Sprintf("Quantos elementos tem o subgrupo derivado de S_%d?", n), strconv.Itoa(w23Factorial(n)/2), "O subgrupo derivado é o grupo alternado.", f)
	default:
		return w23P(o, fmt.Sprintf("Qual é o comprimento derivado de um grupo abeliano agindo sobre S_%d?", n), "1", "Um grupo abeliano tem subgrupo derivado trivial.", f)
	}
}

func w23Frattini(o int) generator.Problem {
	p := w23Primes(2, 13)[rand.Intn(len(w23Primes(2, 13)))]
	k := w23N(1, 7)
	f := map[string]string{}
	w23I(f, "p", p)
	w23I(f, "k", k)
	switch o {
	case 1:
		return w23P(o, fmt.Sprintf("Um grupo de ordem p^%d tem subgrupo de Frattini de índice p. Se p=%d, qual é a ordem do subgrupo de Frattini?", k, p), strconv.Itoa(w23Pow(p, k-1)), "O quociente tem ordem p.", f)
	case 2:
		return w23P(o, fmt.Sprintf("Para um grupo de ordem p^%d com p=%d, qual é a ordem do quociente de Frattini?", k, p), strconv.Itoa(p), "O quociente é abeliano elementar de posto k.", f)
	default:
		return w23P(o, fmt.Sprintf("Quantos geradores um grupo de ordem p^%d com p=%d precisa no mínimo?", k, p), strconv.Itoa(k), "O número mínimo de geradores é igual ao posto.", f)
	}
}

func w23Hall(o int) generator.Problem {
	ps := w23Primes(2, 13)
	p := ps[rand.Intn(len(ps))]
	q := ps[rand.Intn(len(ps))]
	a := w23N(1, 4)
	b := w23N(1, 4)
	f := map[string]string{}
	w23I(f, "p", p)
	w23I(f, "q", q)
	w23I(f, "a", a)
	w23I(f, "b", b)
	switch o {
	case 1:
		return w23P(o, fmt.Sprintf("Um grupo tem ordem p^%d q^%d com p=%d. Qual é a ordem de seu subgrupo de Hall p?", a, b, p), strconv.Itoa(w23Pow(p, a)), "O subgrupo de Hall p reúne toda a parte p.", f)
	case 2:
		return w23P(o, fmt.Sprintf("Um grupo de ordem p^%d q^%d com q=%d tem um subgrupo de Hall p. Qual é o seu índice?", a, b, q), strconv.Itoa(w23Pow(q, b)), "O índice é a parte q.", f)
	default:
		return w23P(o, fmt.Sprintf("Quantos primos distintos dividem a ordem de um grupo de ordem p^%d q^%d?", a, b), "2", "Aparecem duas potências de primos.", f)
	}
}

func w23Exponent(o int) generator.Problem {
	n := w23N(2, 15)
	f := map[string]string{}
	w23I(f, "n", n)
	l := 1
	for i := 2; i <= n; i++ {
		l = w23LCM(l, i)
	}
	switch o {
	case 1:
		return w23P(o, fmt.Sprintf("Qual é o expoente do grupo cíclico C_%d?", n), strconv.Itoa(n), "Um grupo cíclico de ordem n tem expoente n.", f)
	case 2:
		return w23P(o, fmt.Sprintf("Qual é o expoente do grupo simétrico S_%d?", n), strconv.Itoa(l), "O expoente é o mínimo múltiplo comum dos comprimentos dos ciclos.", f)
	default:
		return w23P(o, fmt.Sprintf("Qual é o expoente do grupo diedral D_%d?", n), strconv.Itoa(w23LCM(2, n)), "Rotações e reflexões têm ordens que dividem n e 2.", f)
	}
}

func w23Transfer(o int) generator.Problem {
	p := w23Primes(3, 97)[rand.Intn(len(w23Primes(3, 97)))]
	n := w23N(3, 30)
	f := map[string]string{}
	w23I(f, "p", p)
	w23I(f, "n", n)
	switch o {
	case 1:
		return w23P(o, fmt.Sprintf("Um subgrupo de Sylow p com p=%d tem índice congruente a um módulo p. Qual é o menor índice maior que um?", p), strconv.Itoa(p+1), "O próximo inteiro congruente a um módulo p é p+1.", f)
	case 2:
		return w23P(o, fmt.Sprintf("Qual é a ordem da abelianização de S_%d?", n), "2", "A abelianização de S_n é cíclica de ordem dois.", f)
	default:
		return w23P(o, fmt.Sprintf("O mapa de transferência para S_%d cai em um grupo abeliano. Qual é o expoente desse alvo?", n), "2", "O caráter de sinal gera a abelianização.", f)
	}
}

func w23Cohomology(o int) generator.Problem {
	r := w23N(1, 15)
	f := map[string]string{}
	w23I(f, "r", r)
	switch o {
	case 1:
		return w23P(o, fmt.Sprintf("Um grupo livre tem posto %d. Qual é a dimensão de sua primeira cohomologia com coeficientes inteiros triviais?", r), strconv.Itoa(r), "H^1 de um grupo livre tem posto r.", f)
	case 2:
		return w23P(o, fmt.Sprintf("Um grupo livre de posto %d age trivialmente. Qual é a dimensão de sua cohomologia de grau zero?", r), "1", "H^0 é o módulo dos invariantes, aqui Z.", f)
	default:
		return w23P(o, fmt.Sprintf("Qual é a característica de Euler de um grupo livre de posto %d?", r), strconv.Itoa(1-r), "Um grafo com r laços tem característica 1-r.", f)
	}
}

func w23Burnside(o int) generator.Problem {
	n := w23N(2, 30)
	m := w23N(2, 30)
	f := map[string]string{}
	w23I(f, "n", n)
	w23I(f, "m", m)
	switch o {
	case 1:
		return w23P(o, fmt.Sprintf("Um grupo de ordem %d age transitivamente sobre %d pontos. Quantas órbitas a ação tem?", n, m), "1", "Transitividade significa uma órbita.", f)
	case 2:
		return w23P(o, fmt.Sprintf("A identidade de um grupo de ordem %d age sobre um conjunto de %d pontos. Quantos pontos ela fixa?", n, m), strconv.Itoa(m), "A identidade fixa todos os pontos.", f)
	default:
		return w23P(o, fmt.Sprintf("O lema de Burnside divide a soma dos pontos fixos pela ordem do grupo. Para um grupo de ordem %d agindo sobre %d pontos, qual divisor é usado?", n, m), strconv.Itoa(n), "O divisor é a ordem do grupo.", f)
	}
}

func w23PermChar(o int) generator.Problem {
	n := w23N(3, 15)
	k := w23N(1, n-1)
	f := map[string]string{}
	w23I(f, "n", n)
	w23I(f, "k", k)
	switch o {
	case 1:
		return w23P(o, fmt.Sprintf("Qual é o grau do caráter de permutação natural de S_%d?", n), strconv.Itoa(n), "O grau é o número de pontos.", f)
	case 2:
		return w23P(o, fmt.Sprintf("O caráter de permutação sobre os k-subconjuntos de um n-conjunto com n=%d e k=%d tem qual grau?", n, k), strconv.Itoa(w23Binom(n, k)), "O grau conta os k-subconjuntos.", f)
	default:
		return w23P(o, fmt.Sprintf("O caráter de permutação natural de S_%d contém o caráter trivial com qual multiplicidade?", n), "1", "A ação é transitiva, então a multiplicidade trivial é um.", f)
	}
}

func w23Groebner(o int) generator.Problem {
	a := w23N(2, 20)
	b := w23N(2, 20)
	f := map[string]string{}
	w23I(f, "a", a)
	w23I(f, "b", b)
	switch o {
	case 1:
		return w23P(o, fmt.Sprintf("Um ideal monomial é gerado por x^%d e y^%d. Quantos monômios padrão existem?", a, b), strconv.Itoa(a*b), "Os monômios padrão são x^i y^j com i<a e j<b.", f)
	case 2:
		return w23P(o, fmt.Sprintf("Um ideal monomial em duas variáveis tem %d monômios padrão em x. Quantos monômios padrão da forma x^i y^j a escada contém em uma linha?", a), strconv.Itoa(a), "Um por expoente de x permitido.", f)
	default:
		return w23P(o, fmt.Sprintf("Um ideal monomial de dimensão zero tem função de Hilbert igual a um no grau zero, independentemente de suas %d linhas. Qual é esse valor?", b), "1", "A componente de grau zero é o corpo.", f)
	}
}

func w23Regular(o int) generator.Problem {
	d := w23N(1, 15)
	f := map[string]string{}
	w23I(f, "d", d)
	switch o {
	case 1:
		return w23P(o, fmt.Sprintf("Um anel local regular tem dimensão %d. Qual é a sua dimensão de imersão?", d), strconv.Itoa(d), "A regularidade faz a dimensão de imersão ser igual à dimensão.", f)
	case 2:
		return w23P(o, fmt.Sprintf("Quantos geradores minimais o ideal maximal de um anel local regular de dimensão %d precisa?", d), strconv.Itoa(d), "O ideal maximal é gerado por um sistema regular de parâmetros.", f)
	default:
		return w23P(o, fmt.Sprintf("Um anel local regular de dimensão %d tem corpo residual de qual dimensão sobre si mesmo?", d), "1", "Todo corpo é unidimensional sobre si mesmo.", f)
	}
}

func w23Krull(o int) generator.Problem {
	n := w23N(1, 15)
	f := map[string]string{}
	w23I(f, "n", n)
	switch o {
	case 1:
		return w23P(o, fmt.Sprintf("Qual é a dimensão de Krull do anel de polinômios k[x_1,...,x_%d]?", n), strconv.Itoa(n), "Cada variável acrescenta um à dimensão.", f)
	case 2:
		return w23P(o, fmt.Sprintf("O anel dos inteiros tem dimensão de Krull um. Quantos ideais primos tem uma cadeia de comprimento maximal além do ideal zero para um corpo de números de grau %d?", n), "1", "O anel dos inteiros tem dimensão um independentemente do grau.", f)
	default:
		return w23P(o, fmt.Sprintf("Um corpo de grau de transcendência %d sobre seu corpo primo tem quantos ideais primos em uma cadeia maximal?", n), "1", "Um corpo tem dimensão zero, então um ideal primo.", f)
	}
}

func w23Integral(o int) generator.Problem {
	n := w23N(2, 30)
	f := map[string]string{}
	w23I(f, "n", n)
	switch o {
	case 1:
		return w23P(o, fmt.Sprintf("Quantos elementos de base-Z tem o fecho integral de Z em um corpo quadrático de grau %d?", n), "2", "Toda ordem quadrática é um Z-módulo de posto dois.", f)
	case 2:
		return w23P(o, fmt.Sprintf("Um inteiro algébrico de grau %d gera uma extensão de qual grau sobre Q?", n), strconv.Itoa(n), "O grau é o grau do polinômio minimal.", f)
	default:
		return w23P(o, fmt.Sprintf("O fecho integral de Z em Q é Z. Para um inteiro algébrico de grau %d, quantos elementos de base-Z esse fecho tem?", n), "1", "Z é livre de posto um.", f)
	}
}

func w23DVR(o int) generator.Problem {
	ps := w23Primes(2, 97)
	p := ps[rand.Intn(len(ps))]
	f := map[string]string{}
	w23I(f, "p", p)
	switch o {
	case 1:
		return w23P(o, fmt.Sprintf("Um anel de valoração discreta tem corpo residual de tamanho %d. Qual é a valoração de um uniformizante?", p), "1", "Um uniformizante tem valoração um.", f)
	case 2:
		return w23P(o, fmt.Sprintf("Um anel de valoração discreta tem corpo residual F_p com p=%d. Quantos elementos o corpo residual tem?", p), strconv.Itoa(p), "O corpo residual é o corpo primo.", f)
	default:
		return w23P(o, fmt.Sprintf("O grupo de valores de um anel de valoração discreta com corpo residual de tamanho %d é isomorfo a Z. Qual é o seu posto?", p), "1", "O grupo de valores tem posto um.", f)
	}
}

func w23Artinian(o int) generator.Problem {
	n := w23N(1, 30)
	f := map[string]string{}
	w23I(f, "n", n)
	switch o {
	case 1:
		return w23P(o, fmt.Sprintf("Qual é o comprimento do anel artiniano k[x]/(x^%d)?", n), strconv.Itoa(n), "A série de composição tem um passo por potência.", f)
	case 2:
		return w23P(o, fmt.Sprintf("Quantos ideais maximais tem o anel artiniano local k[x]/(x^%d)?", n), "1", "Um anel local tem um ideal maximal.", f)
	default:
		return w23P(o, fmt.Sprintf("O anel k^%d se decompõe em quantas componentes simples?", n), strconv.Itoa(n), "Um fator de corpo por componente.", f)
	}
}

func w23Local(o int) generator.Problem {
	n := w23N(1, 30)
	f := map[string]string{}
	w23I(f, "n", n)
	switch o {
	case 1:
		return w23P(o, fmt.Sprintf("Um anel local de dimensão %d tem quantos ideais maximais?", n), "1", "Localidade significa um único ideal maximal.", f)
	case 2:
		primes := w23Primes(2, 97)
		p := primes[w23N(0, len(primes)-1)]
		w23I(f, "p", p)
		return w23P(o, fmt.Sprintf("Um anel local tem corpo residual com %d elementos. Quantos elementos esse corpo tem?", p), strconv.Itoa(p), "O corpo residual é o corpo finito indicado.", f)
	default:
		return w23P(o, fmt.Sprintf("Um anel local de dimensão %d tem um ideal maximal cuja altura é igual à dimensão. Qual é essa altura?", n), strconv.Itoa(n), "Em um anel local, o ideal maximal tem altura igual à dimensão.", f)
	}
}

func w23SymAlg(o int) generator.Problem {
	n := w23N(2, 30)
	d := w23N(1, 6)
	f := map[string]string{}
	w23I(f, "n", n)
	w23I(f, "d", d)
	switch o {
	case 1:
		return w23P(o, fmt.Sprintf("Qual é a dimensão da %d-ésima potência simétrica de um espaço de dimensão %d?", d, n), strconv.Itoa(w23Binom(n+d-1, d)), "As potências simétricas são contadas por combinações com repetição.", f)
	case 2:
		return w23P(o, fmt.Sprintf("A primeira potência simétrica de um espaço de dimensão %d é o próprio espaço. Qual é a sua dimensão?", n), strconv.Itoa(n), "A primeira potência simétrica é o espaço original.", f)
	default:
		return w23P(o, fmt.Sprintf("A potência simétrica de grau zero de um espaço de dimensão %d tem qual dimensão?", n), "1", "A potência simétrica de grau zero é o corpo base.", f)
	}
}

func w23Flat(o int) generator.Problem {
	n := w23N(2, 40)
	f := map[string]string{}
	w23I(f, "n", n)
	switch o {
	case 1:
		return w23P(o, fmt.Sprintf("O anel Z é plano como módulo sobre si mesmo? Digite 1 para sim e 0 para não (módulo %d).", n), "1", "Um anel é plano sobre si mesmo.", f)
	case 2:
		return w23P(o, fmt.Sprintf("O corpo Q é plano como Z-módulo? Digite 1 para sim e 0 para não (compare com Z/%d).", n), "1", "Q é uma localização de Z e, portanto, é plano.", f)
	default:
		return w23P(o, fmt.Sprintf("Z/%d é plano como Z-módulo? Digite 1 para sim e 0 para não.", n), "0", "Um quociente finito não trivial tem torção e não é plano.", f)
	}
}

func w23Completion(o int) generator.Problem {
	ps := w23Primes(2, 97)
	p := ps[rand.Intn(len(ps))]
	k := w23N(1, 8)
	f := map[string]string{}
	w23I(f, "p", p)
	w23I(f, "k", k)
	switch o {
	case 1:
		return w23P(o, fmt.Sprintf("O anel Z/p^k tem ordem p^k. Com p=%d e k=%d, qual é a sua ordem?", p, k), strconv.Itoa(w23Pow(p, k)), "Eleve p à k-ésima potência.", f)
	case 2:
		return w23P(o, fmt.Sprintf("O corpo residual dos inteiros p-ádicos com p=%d tem quantos elementos?", p), strconv.Itoa(p), "O corpo residual é F_p.", f)
	default:
		return w23P(o, fmt.Sprintf("A k-ésima etapa da completação p-ádica tem p=%d e k=%d. Quantas etapas precedem o limite?", k, p), strconv.Itoa(k), "Uma etapa por expoente.", f)
	}
}

func w23Projective(o int) generator.Problem {
	n := w23N(1, 20)
	f := map[string]string{}
	w23I(f, "n", n)
	switch o {
	case 1:
		return w23P(o, fmt.Sprintf("Um módulo livre tem posto %d. Qual é a sua dimensão projetiva?", n), "0", "Módulos livres são projetivos.", f)
	case 2:
		return w23P(o, fmt.Sprintf("Um módulo livre de posto %d tem quantos elementos de base?", n), strconv.Itoa(n), "O posto conta a base.", f)
	default:
		return w23P(o, fmt.Sprintf("Um módulo projetivo de posto %d sobre um anel local é livre. Quantos geradores ele precisa no mínimo?", n), strconv.Itoa(n), "Sobre um anel local, projetivo implica livre.", f)
	}
}

func w23Injective(o int) generator.Problem {
	n := w23N(1, 20)
	f := map[string]string{}
	w23I(f, "n", n)
	switch o {
	case 1:
		return w23P(o, fmt.Sprintf("Quantas de %d cópias de Q são injetivas como Z-módulos?", n), strconv.Itoa(n), "Q é divisível e, portanto, injetivo.", f)
	case 2:
		return w23P(o, fmt.Sprintf("Z é injetivo como Z-módulo? Digite 1 para sim e 0 para não (compare com %d cópias de Q).", n), "0", "Z não é divisível.", f)
	default:
		return w23P(o, fmt.Sprintf("A dimensão injetiva de um corpo de característica zero é zero. Que valor é esse, verificado em relação a %d cópias de Q?", n), "0", "Um corpo é injetivo sobre si mesmo.", f)
	}
}

func w23Spectral(o int) generator.Problem {
	r := w23N(1, 20)
	f := map[string]string{}
	w23I(f, "r", r)
	switch o {
	case 1:
		return w23P(o, fmt.Sprintf("Na página r=%d de uma sequência espectral, qual é o quadrado do índice da página?", r), strconv.Itoa(r*r), "A diferencial na página r tem bigrau de grau total um.", f)
	case 2:
		return w23P(o, fmt.Sprintf("A diferencial d_r na página r=%d tem qual grau total?", r), "1", "Toda diferencial aumenta o grau total em um.", f)
	default:
		return w23P(o, fmt.Sprintf("Uma sequência espectral se estabiliza após a página %d. Quantas páginas ela imprime antes de se estabilizar?", r), strconv.Itoa(r), "Uma página por índice.", f)
	}
}

func w23Homotopy(o int) generator.Problem {
	n := w23N(2, 30)
	f := map[string]string{}
	w23I(f, "n", n)
	switch o {
	case 1:
		return w23P(o, fmt.Sprintf("Um complexo de cadeias tem %d termos. Quantas componentes tem uma homotopia de cadeias?", n), strconv.Itoa(n), "Uma componente por termo.", f)
	case 2:
		return w23P(o, fmt.Sprintf("Um complexo de cadeias com %d termos tem quantos mapas de bordo?", n), strconv.Itoa(n-1), "Os mapas ligam termos consecutivos.", f)
	default:
		return w23P(o, fmt.Sprintf("Um complexo de cadeias com %d termos tem quantos grupos de homologia?", n), strconv.Itoa(n), "Um grupo de homologia por termo.", f)
	}
}

func w23DerivedFunctor(o int) generator.Problem {
	n := w23N(1, 20)
	f := map[string]string{}
	w23I(f, "n", n)
	switch o {
	case 1:
		return w23P(o, fmt.Sprintf("Um módulo tem uma resolução projetiva de comprimento %d. Quantos funtores derivados são não nulos, no máximo?", n), strconv.Itoa(n+1), "Os funtores derivados vão do grau zero até n.", f)
	case 2:
		return w23P(o, fmt.Sprintf("Uma resolução de comprimento %d tem quantos termos projetivos?", n), strconv.Itoa(n+1), "A resolução começa no grau zero.", f)
	default:
		return w23P(o, fmt.Sprintf("Um módulo de dimensão projetiva %d tem Ext que se anula acima de qual grau? Digite esse grau.", n), strconv.Itoa(n), "Ext se anula acima da dimensão projetiva.", f)
	}
}

func w23ExactFunctor(o int) generator.Problem {
	n := w23N(2, 30)
	f := map[string]string{}
	w23I(f, "n", n)
	switch o {
	case 1:
		return w23P(o, fmt.Sprintf("Uma sequência exata tem %d termos. Quantos mapas ela contém?", n), strconv.Itoa(n-1), "Os mapas ligam termos consecutivos.", f)
	case 2:
		return w23P(o, fmt.Sprintf("Uma sequência exata tem %d termos. Em quantos termos internos a exatidão pode ser verificada?", n), strconv.Itoa(n-2), "Os dois termos extremos não têm par de entrada ou saída.", f)
	default:
		return w23P(o, fmt.Sprintf("Um funtor preserva uma sequência de %d termos. Quantos termos são comparados?", n), strconv.Itoa(n), "A exatidão é termo a termo.", f)
	}
}

func w23DirectLimit(o int) generator.Problem {
	n := w23N(2, 30)
	f := map[string]string{}
	w23I(f, "n", n)
	switch o {
	case 1:
		return w23P(o, fmt.Sprintf("Um limite direto tem %d estágios. Quantos mapas de transição ele usa?", n), strconv.Itoa(n-1), "Os mapas ligam estágios consecutivos.", f)
	case 2:
		return w23P(o, fmt.Sprintf("Um sistema direto tem %d objetos. Quantos objetos ele contém?", n), strconv.Itoa(n), "Um por estágio.", f)
	default:
		return w23P(o, fmt.Sprintf("Um limite direto de %d cópias de Z sob multiplicação por dois tem qual posto?", n), "1", "O colimite são os racionais diádicos, de posto um.", f)
	}
}

func w23Resolution(o int) generator.Problem {
	n := w23N(1, 20)
	f := map[string]string{}
	w23I(f, "n", n)
	switch o {
	case 1:
		return w23P(o, fmt.Sprintf("Uma resolução livre de comprimento %d tem quantos módulos livres?", n), strconv.Itoa(n+1), "A resolução começa no grau zero.", f)
	case 2:
		return w23P(o, fmt.Sprintf("Uma resolução livre de comprimento %d tem quantos mapas entre seus módulos?", n), strconv.Itoa(n), "Um mapa por grau positivo.", f)
	default:
		return w23P(o, fmt.Sprintf("A soma alternada dos números de Betti de uma resolução de comprimento %d de um módulo é igual à sua característica de Euler. Qual é esse valor para um módulo de posto um?", n), "1", "A característica de Euler de um módulo de posto um é um.", f)
	}
}

func w23Perfect(o int) generator.Problem {
	ps := w23Primes(2, 97)
	p := ps[rand.Intn(len(ps))]
	e := w23N(1, 5)
	f := map[string]string{}
	w23I(f, "p", p)
	w23I(f, "e", e)
	switch o {
	case 1:
		return w23P(o, fmt.Sprintf("Um corpo perfeito de característica p=%d tem grau de inseparabilidade um para uma extensão finita. Qual é esse grau?", p), "1", "Corpos perfeitos não têm parte inseparável.", f)
	case 2:
		return w23P(o, fmt.Sprintf("Um corpo finito de característica p=%d é perfeito. Digite 1 para sim e 0 para não.", p), "1", "Corpos finitos são perfeitos.", f)
	default:
		return w23P(o, fmt.Sprintf("Uma extensão tem grau de inseparabilidade p^e com p=%d e e=%d. Qual é esse grau?", p, e), strconv.Itoa(w23Pow(p, e)), "Eleve p à e-ésima potência.", f)
	}
}

func w23Normal(o int) generator.Problem {
	n := w23N(3, 40)
	f := map[string]string{}
	w23I(f, "n", n)
	switch o {
	case 1:
		return w23P(o, fmt.Sprintf("Qual é o grau do corpo ciclotômico Q(zeta_%d) sobre Q?", n), strconv.Itoa(w23Totient(n)), "O grau é a função totiente de Euler.", f)
	case 2:
		return w23P(o, fmt.Sprintf("Quantos automorfismos tem o corpo ciclotômico Q(zeta_%d)?", n), strconv.Itoa(w23Totient(n)), "Cada unidade módulo n dá um automorfismo.", f)
	default:
		return w23P(o, fmt.Sprintf("O fecho normal de Q(zeta_%d) é ele mesmo. Qual é o seu grau sobre Q?", n), strconv.Itoa(w23Totient(n)), "Extensões ciclotômicas são normais.", f)
	}
}

func w23Primitive(o int) generator.Problem {
	n := w23N(2, 20)
	f := map[string]string{}
	w23I(f, "n", n)
	switch o {
	case 1:
		return w23P(o, fmt.Sprintf("Uma extensão separável finita de grau %d tem quantos elementos primitivos no mínimo?", n), "1", "O teorema do elemento primitivo garante um.", f)
	case 2:
		return w23P(o, fmt.Sprintf("Uma extensão simples gerada por um elemento de grau %d tem qual grau?", n), strconv.Itoa(n), "O grau é o grau do polinômio minimal.", f)
	default:
		return w23P(o, fmt.Sprintf("Uma extensão simples de grau %d é gerada por quantos elementos?", n), "1", "Simples significa um gerador.", f)
	}
}

func w23Artin(o int) generator.Problem {
	n := w23N(2, 20)
	f := map[string]string{}
	w23I(f, "n", n)
	switch o {
	case 1:
		return w23P(o, fmt.Sprintf("Um grupo finito de ordem %d age fielmente sobre um corpo. Qual é o grau da extensão do corpo fixo?", n), strconv.Itoa(n), "O teorema de Artin faz o grau ser a ordem do grupo.", f)
	case 2:
		return w23P(o, fmt.Sprintf("Um grupo de ordem %d age sobre um corpo. Quantos elementos o grupo tem?", n), strconv.Itoa(n), "A ordem conta os elementos.", f)
	default:
		return w23P(o, fmt.Sprintf("O corpo fixo de um grupo de ordem %d tem índice de que tamanho na extensão de corpos ambiente?", n), strconv.Itoa(n), "O índice é igual à ordem do grupo.", f)
	}
}

func w23Kummer(o int) generator.Problem {
	k := w23N(1, 20)
	f := map[string]string{}
	w23I(f, "k", k)
	switch o {
	case 1:
		return w23P(o, fmt.Sprintf("Uma extensão de Kummer adjunta uma raiz k-ésima com k=%d. Qual é o seu grau sobre o corpo base?", k), strconv.Itoa(k), "O grau divide k e é igual a k no caso genérico.", f)
	case 2:
		return w23P(o, fmt.Sprintf("O grupo de Galois de uma extensão de Kummer de grau %d tem quantos elementos?", k), strconv.Itoa(k), "O grupo é cíclico de ordem k.", f)
	case 3:
		return w23P(o, fmt.Sprintf("Uma equação de raiz k-ésima com k=%d tem quantas raízes em um corpo de decomposição?", k), strconv.Itoa(k), "Uma raiz para cada fase de raiz k-ésima da unidade.", f)
	}
	return w23Kummer(1)
}

func w23Hilbert90(o int) generator.Problem {
	n := w23N(2, 30)
	f := map[string]string{}
	w23I(f, "n", n)
	switch o {
	case 1:
		return w23P(o, fmt.Sprintf("Uma extensão cíclica de grau %d tem núcleo de Hilbert 90 de que tamanho?", n), strconv.Itoa(n), "O núcleo é a imagem do subgrupo de norma um, de tamanho n.", f)
	case 2:
		return w23P(o, fmt.Sprintf("O teorema 90 de Hilbert faz um primeiro grupo de cohomologia se anular para uma extensão cíclica de grau %d. Qual é o seu tamanho?", n), "1", "Um grupo que se anula tem um elemento.", f)
	default:
		return w23P(o, fmt.Sprintf("A aplicação norma de uma extensão cíclica de grau %d tem imagem de qual índice nas unidades do corpo base?", n), strconv.Itoa(n), "O conúcleo tem ordem n.", f)
	}
}

func w23LocalField(o int) generator.Problem {
	ps := w23Primes(2, 13)
	p := ps[rand.Intn(len(ps))]
	e := w23N(1, 20)
	ff := w23N(1, 20)
	f := map[string]string{}
	w23I(f, "p", p)
	w23I(f, "e", e)
	w23I(f, "f", ff)
	switch o {
	case 1:
		return w23P(o, fmt.Sprintf("Uma extensão de corpos local tem índice de ramificação %d e grau de resíduo %d. Qual é o seu grau total?", e, ff), strconv.Itoa(e*ff), "O grau total é o produto.", f)
	case 2:
		return w23P(o, fmt.Sprintf("Um corpo local tem corpo de resíduos com p=%d e grau de resíduo %d. Quantos elementos tem o corpo de resíduos?", p, ff), strconv.Itoa(w23Pow(p, ff)), "O corpo de resíduos tem p^f elementos.", f)
	default:
		return w23P(o, fmt.Sprintf("Uma extensão de corpos local totalmente ramificada tem grau de resíduo um e índice de ramificação %d. Qual é o seu grau total?", e), strconv.Itoa(e), "O grau de resíduo é um.", f)
	}
}

func w23PAdic(o int) generator.Problem {
	ps := w23Primes(2, 97)
	p := ps[rand.Intn(len(ps))]
	k := w23N(1, 12)
	f := map[string]string{}
	w23I(f, "p", p)
	w23I(f, "k", k)
	switch o {
	case 1:
		return w23P(o, fmt.Sprintf("Qual é a valuação p-ádica de p^k com p=%d e k=%d?", p, k), strconv.Itoa(k), "A valuação conta a potência.", f)
	case 2:
		return w23P(o, fmt.Sprintf("Os inteiros p-ádicos com p=%d têm corpo de resíduos de qual tamanho?", p), strconv.Itoa(p), "O corpo residual é F_p.", f)
	default:
		return w23P(o, fmt.Sprintf("Uma expansão p-ádica é truncada após k=%d dígitos com p=%d. Quantos dígitos são mantidos?", k, p), strconv.Itoa(k), "O truncamento mantém k dígitos.", f)
	}
}

func w23Orthogonality(o int) generator.Problem {
	n := w23N(2, 60)
	c := w23N(1, 12)
	f := map[string]string{}
	w23I(f, "n", n)
	w23I(f, "c", c)
	switch o {
	case 1:
		return w23P(o, fmt.Sprintf("Para um grupo finito de ordem %d, qual é a soma dos quadrados dos graus de seus caracteres irredutíveis?", n), strconv.Itoa(n), "A soma dos quadrados é igual à ordem do grupo.", f)
	case 2:
		return w23P(o, fmt.Sprintf("Um grupo finito tem %d classes de conjugação. Quantas representações irredutíveis ele tem sobre os números complexos?", c), strconv.Itoa(c), "As representações irredutíveis são indexadas pelas classes de conjugação.", f)
	default:
		return w23P(o, fmt.Sprintf("Um grupo de ordem %d tem uma representação trivial de qual dimensão?", n), "1", "A representação trivial é unidimensional.", f)
	}
}

func w23RegularRep(o int) generator.Problem {
	n := w23N(2, 30)
	d := w23N(1, 30)
	f := map[string]string{}
	w23I(f, "n", n)
	w23I(f, "d", d)
	switch o {
	case 1:
		return w23P(o, fmt.Sprintf("A representação regular de um grupo de ordem %d tem qual dimensão?", n), strconv.Itoa(n), "A representação regular age sobre a álgebra do grupo.", f)
	case 2:
		return w23P(o, fmt.Sprintf("A representação trivial aparece na representação regular de um grupo de ordem %d com qual multiplicidade?", n), "1", "O caráter trivial aparece uma vez.", f)
	default:
		return w23P(o, fmt.Sprintf("Uma representação irredutível de dimensão %d aparece na representação regular com qual multiplicidade?", d), strconv.Itoa(d), "Cada irredutível aparece com multiplicidade igual ao seu grau.", f)
	}
}

func w23Tensor(o int) generator.Problem {
	m := w23N(2, 20)
	n := w23N(2, 20)
	f := map[string]string{}
	w23I(f, "m", m)
	w23I(f, "n", n)
	switch o {
	case 1:
		return w23P(o, fmt.Sprintf("Representações de dimensões %d e %d são tensorizadas. Qual é a dimensão do produto tensorial?", m, n), strconv.Itoa(m*n), "As dimensões se multiplicam.", f)
	case 2:
		return w23P(o, fmt.Sprintf("Qual é a dimensão do quadrado simétrico de uma representação de dimensão %d?", m), strconv.Itoa(m*(m+1)/2), "Os pares simétricos são contados sem ordem.", f)
	default:
		return w23P(o, fmt.Sprintf("Qual é a dimensão do quadrado exterior de uma representação de dimensão %d?", m), strconv.Itoa(m*(m-1)/2), "Os pares exteriores são contados sem repetição.", f)
	}
}

func w23Restriction(o int) generator.Problem {
	k := w23N(1, 30)
	n := k * w23N(1, 10)
	f := map[string]string{}
	w23I(f, "n", n)
	w23I(f, "k", k)
	switch o {
	case 1:
		return w23P(o, fmt.Sprintf("Uma representação de um grupo de ordem %d é restrita a um subgrupo de índice %d. Qual é a dimensão após a restrição?", n, k), strconv.Itoa(n/k), "A dimensão permanece inalterada; o índice conta as classes laterais.", f)
	case 2:
		return w23P(o, fmt.Sprintf("Um subgrupo tem índice %d em um grupo de ordem %d. Quantas classes laterais ele tem?", k, n), strconv.Itoa(k), "O índice conta as classes laterais.", f)
	default:
		return w23P(o, fmt.Sprintf("Uma representação é restrita a um subgrupo de índice %d. Quantas cópias do subgrupo agem sobre o espaço restrito?", k), "1", "A restrição mantém uma cópia do subgrupo.", f)
	}
}

func w23Frobenius(o int) generator.Problem {
	d := w23N(1, 30)
	k := w23N(1, 30)
	f := map[string]string{}
	w23I(f, "d", d)
	w23I(f, "k", k)
	switch o {
	case 1:
		return w23P(o, fmt.Sprintf("Uma representação de dimensão %d é induzida de um subgrupo de índice %d. Qual é a dimensão induzida?", d, k), strconv.Itoa(d*k), "A indução multiplica pelo índice.", f)
	case 2:
		return w23P(o, fmt.Sprintf("Um subgrupo tem índice %d. Quantas classes laterais aparecem na representação induzida?", k), strconv.Itoa(k), "Uma cópia por classe lateral.", f)
	default:
		return w23P(o, fmt.Sprintf("A reciprocidade de Frobenius emparelha uma representação induzida de dimensão %d com uma restrição. Qual é a multiplicidade da componente trivial?", d), "1", "O caráter trivial emparelha uma vez.", f)
	}
}

func w23Fourier(o int) generator.Problem {
	n := w23N(2, 40)
	f := map[string]string{}
	w23I(f, "n", n)
	switch o {
	case 1:
		return w23P(o, fmt.Sprintf("Um grupo abeliano finito de ordem %d tem quantos caracteres?", n), strconv.Itoa(n), "O grupo dual tem a mesma ordem.", f)
	case 2:
		return w23P(o, fmt.Sprintf("A transformada de Fourier inversa em um grupo de ordem %d soma quantos termos por coeficiente?", n), strconv.Itoa(n), "Um termo por caráter.", f)
	case 3:
		return w23P(o, fmt.Sprintf("A identidade de Plancherel para um grupo de ordem %d soma quantos coeficientes ao quadrado?", n), strconv.Itoa(n), "Um por elemento do grupo.", f)
	}
	return w23Fourier(1)
}

func w23Young(o int) generator.Problem {
	n := w23N(2, 15)
	k := w23N(1, n-1)
	f := map[string]string{}
	w23I(f, "n", n)
	w23I(f, "k", k)
	switch o {
	case 1:
		return w23P(o, fmt.Sprintf("Um diagrama de Young de duas linhas tem forma (%d,%d). Quantas caixas ele contém?", n-k, k), strconv.Itoa(n), "As partes somam n.", f)
	case 2:
		return w23P(o, fmt.Sprintf("O número de tableaux padrão de forma de duas linhas (%d,%d) é dado pela fórmula do gancho. Qual é o coeficiente binomial C(%d,%d) que o limita?", n-k, k, n, k), strconv.Itoa(w23Binom(n, k)), "A contagem pela fórmula do gancho é uma diferença de coeficientes binomiais.", f)
	default:
		return w23P(o, fmt.Sprintf("Um tableau de forma (%d,%d) de duas linhas tem quantas linhas?", n-k, k), "2", "Duas partes significam duas linhas.", f)
	}
}

func w23BurnsidePQ(o int) generator.Problem {
	ps := w23Primes(2, 13)
	p := ps[rand.Intn(len(ps))]
	q := ps[rand.Intn(len(ps))]
	a := w23N(1, 20)
	b := w23N(1, 20)
	f := map[string]string{}
	w23I(f, "p", p)
	w23I(f, "q", q)
	w23I(f, "a", a)
	w23I(f, "b", b)
	switch o {
	case 1:
		return w23P(o, fmt.Sprintf("Um grupo de ordem p^%d q^%d é solúvel. Digite 1 para sim e 0 para não.", a, b), "1", "O teorema p^q de Burnside torna todo grupo desse tipo solúvel.", f)
	case 2:
		return w23P(o, fmt.Sprintf("Quantos primos distintos dividem a ordem de um grupo de ordem p^%d q^%d?", a, b), "2", "Aparecem duas potências de primos.", f)
	default:
		return w23P(o, fmt.Sprintf("Um grupo tem ordem p^%d q^%d com p=%d e q=%d. Qual é a sua ordem?", a, b, p, q), strconv.Itoa(w23Pow(p, a)*w23Pow(q, b)), "Multiplique as duas potências de primos.", f)
	}
}
