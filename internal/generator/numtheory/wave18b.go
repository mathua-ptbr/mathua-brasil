package numtheory

// Wave 18 number theory, second batch: computational and additive topics.

import (
	"fmt"
	"math"
	"math/rand"
	"strconv"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
)

func registerWave18Rest(reg *generator.Registry) {
	for id, kind := range map[string]string{
		"nt.comp.trial_division":  "trial_division",
		"nt.comp.pollard_rho":     "pollard_rho",
		"nt.comp.quadratic_sieve": "quadratic_sieve",
		"nt.comp.aks":             "aks",
		"nt.comp.bsgs":            "bsgs",
		"nt.comp.pohlig_hellman":  "pohlig_hellman",
		"nt.comp.lll":             "lll",
		"nt.comp.pratt":           "pratt",
		"nt.comp.cf_factor":       "cf_factor",
		"nt.comp.nfs":             "nfs",
		"nt.add.partitions":       "partitions",
		"nt.add.vinogradov":       "vinogradov",
		"nt.add.circle_method":    "circle_method",
		"nt.add.schnirelmann":     "schnirelmann",
		"nt.add.sumsets":          "sumsets",
		"nt.add.cauchy_davenport": "cauchy_davenport",
		"nt.add.freiman":          "freiman",
		"nt.add.additive_bases":   "additive_bases",
		"nt.add.goldbach_count":   "goldbach_count",
		"nt.add.additive_energy":  "additive_energy",
	} {
		reg.Register(id, &w18Gen{kind: kind})
	}
}

func w18RestGenerate(kind string, o int) generator.Problem {
	switch kind {
	case "trial_division":
		return w18TrialDivision(o)
	case "pollard_rho":
		return w18PollardRho(o)
	case "quadratic_sieve":
		return w18QuadraticSieve(o)
	case "aks":
		return w18AKS(o)
	case "bsgs":
		return w18BSGS(o)
	case "pohlig_hellman":
		return w18PohligHellman(o)
	case "lll":
		return w18LLL(o)
	case "pratt":
		return w18Pratt(o)
	case "cf_factor":
		return w18CFFactor(o)
	case "nfs":
		return w18NFS(o)
	case "partitions":
		return w18Partitions(o)
	case "vinogradov":
		return w18Vinogradov(o)
	case "circle_method":
		return w18CircleMethod(o)
	case "schnirelmann":
		return w18Schnirelmann(o)
	case "sumsets":
		return w18Sumsets(o)
	case "cauchy_davenport":
		return w18CauchyDavenport(o)
	case "freiman":
		return w18Freiman(o)
	case "additive_bases":
		return w18AdditiveBases(o)
	case "goldbach_count":
		return w18GoldbachCount(o)
	case "additive_energy":
		return w18AdditiveEnergy(o)
	}
	return generator.Problem{
		Question:    "Quanto é 2 + 2? (digite um número)",
		Answer:      "4",
		Explanation: "2 + 2 = 4.",
	}
}

func w18SmallestFactor(n int) int {
	for d := 2; d*d <= n; d++ {
		if n%d == 0 {
			return d
		}
	}
	return n
}

func w18LargestFactor(n int) int {
	counts := w18FactorCounts(n)
	largest := 1
	for p := range counts {
		if p > largest {
			largest = p
		}
	}
	return largest
}

func w18Composite() int {
	primes := []int{3, 5, 7, 11, 13, 17, 19, 23, 29, 31, 37, 41, 43}
	for {
		n := w18N(50, 900)
		if !w18IsPrime(n) && n > 1 {
			_ = primes
			return n
		}
	}
}

func w18TrialDivision(o int) generator.Problem {
	n := w18Composite()
	f := map[string]string{}
	w18I(f, "n", n)
	switch o {
	case 1:
		ans := w18SmallestFactor(n)
		return w18P(o, fmt.Sprintf("A divisão por tentativa começa em dois. Qual é o menor fator primo de %d?", n), strconv.Itoa(ans), fmt.Sprintf("O menor divisor acima de um é %d.", ans), f)
	case 2:
		ans := len(w18PrimesUpTo(w18FloorSqrt(n)))
		return w18P(o, fmt.Sprintf("A divisão por tentativa de %d testa todos os primos até a raiz quadrada. Quantos primos são testados?", n), strconv.Itoa(ans), fmt.Sprintf("A raiz quadrada inteira de %d é %d, e há %d primos no máximo até ela.", n, w18FloorSqrt(n), ans), f)
	default:
		ans := w18LargestFactor(n)
		return w18P(o, fmt.Sprintf("Qual é o maior fator primo de %d?", n), strconv.Itoa(ans), fmt.Sprintf("Fatore %d completamente; o maior fator primo é %d.", n, ans), f)
	}
}

func w18PollardRho(o int) generator.Problem {
	var primes []int
	for _, q := range w18PrimesUpTo(97) {
		if q >= 11 {
			primes = append(primes, q)
		}
	}
	p := primes[rand.Intn(len(primes))]
	q := primes[rand.Intn(len(primes))]
	for q == p {
		q = primes[rand.Intn(len(primes))]
	}
	n := p * q
	c := w18N(1, 4)
	x0 := 2
	x1 := (x0*x0 + c) % n
	x2 := (x1*x1 + c) % n
	f := map[string]string{}
	w18I(f, "n", n)
	w18I(f, "c", c)
	w18I(f, "x0", x0)
	switch o {
	case 1:
		return w18P(o, fmt.Sprintf("O Pollard rho itera x ao quadrado mais %d módulo %d começando em x=%d. Qual é o próximo valor?", c, n, x0), strconv.Itoa(x1), fmt.Sprintf("Eleve %d ao quadrado, some %d e reduza módulo %d, obtendo %d.", x0, c, n, x1), f)
	case 2:
		return w18P(o, fmt.Sprintf("O Pollard rho itera x ao quadrado mais %d módulo %d. Começando em %d, qual é o valor após dois passos?", c, n, x0), strconv.Itoa(x2), fmt.Sprintf("Um passo dá %d, e elevar isso ao quadrado novamente dá %d.", x1, x2), f)
	default:
		ans := w18FloorSqrt(p)
		return w18P(o, fmt.Sprintf("Espera-se que o Pollard rho encontre um fator p após cerca de raiz quadrada de p passos. Para p=%d, qual é o piso dessa raiz quadrada?", p), strconv.Itoa(ans), fmt.Sprintf("A raiz quadrada inteira de %d é %d.", p, ans), f)
	}
}

func w18QuadraticSieve(o int) generator.Problem {
	b := 20 + 10*w18N(0, 18)
	pi := len(w18PrimesUpTo(b))
	f := map[string]string{}
	w18I(f, "b", b)
	switch o {
	case 1:
		return w18P(o, fmt.Sprintf("O crivo quadrático usa um limite de suavidade B=%d. Quantos primos são no máximo B?", b), strconv.Itoa(pi), fmt.Sprintf("Contar os primos até %d dá %d.", b, pi), f)
	case 2:
		ans := pi + 1
		return w18P(o, fmt.Sprintf("Com %d primos na base de fatores, quantas relações suaves são necessárias antes que uma dependência seja garantida?", pi), strconv.Itoa(ans), fmt.Sprintf("Uma relação a mais que o número de primos, que é %d.", ans), f)
	default:
		ans := pi - 1
		return w18P(o, fmt.Sprintf("A base de fatores do crivo quadrático para B=%d exclui o primo dois quando n é ímpar. Quantos primos restam?", b), strconv.Itoa(ans), fmt.Sprintf("Há %d primos no máximo %d, então excluir o dois deixa %d.", pi, b, ans), f)
	}
}

func w18AKS(o int) generator.Problem {
	n := w18N(50, 500)
	rPrimes := w18PrimesUpTo(60)
	r := rPrimes[1+rand.Intn(len(rPrimes)-1)]
	phi := w18Totient(r)
	bound := int(math.Floor(math.Sqrt(float64(phi)) * math.Log2(float64(n))))
	f := map[string]string{}
	w18I(f, "n", n)
	w18I(f, "r", r)
	switch o {
	case 1:
		return w18P(o, fmt.Sprintf("O teste AKS verifica identidades polinomiais para deslocamentos a até o piso da raiz quadrada de phi(r) vezes log na base dois de n. Para r=%d e n=%d, qual é esse limite?", r, n), strconv.Itoa(bound), fmt.Sprintf("A totiente de %d é %d, e sua raiz quadrada vezes log na base dois de %d dá um limite de %d.", r, phi, n, bound), f)
	case 2:
		return w18P(o, fmt.Sprintf("Para o módulo AKS r=%d, qual é phi(r)?", r), strconv.Itoa(phi), fmt.Sprintf("Contar os inteiros até %d coprimos com ele dá %d.", r, phi), f)
	default:
		return w18P(o, fmt.Sprintf("O teste AKS funciona módulo X elevado a r menos um. Para r=%d, qual é o grau desse polinômio?", r), strconv.Itoa(r), fmt.Sprintf("O polinômio X elevado a %d menos um tem grau %d.", r, r), f)
	}
}

func w18BSGS(o int) generator.Problem {
	n := 100 + 10*w18N(0, 90)
	m := w18CeilSqrt(n)
	f := map[string]string{}
	w18I(f, "n", n)
	switch o {
	case 1:
		return w18P(o, fmt.Sprintf("O baby-step giant-step define m como o teto da raiz quadrada da ordem do grupo. Para ordem %d, qual é m?", n), strconv.Itoa(m), fmt.Sprintf("A raiz quadrada inteira de %d arredondada para cima é %d.", n, m), f)
	case 2:
		ans := 2 * m
		return w18P(o, fmt.Sprintf("Com m=%d baby steps e m giant steps, quantas operações de grupo o baby-step giant-step realiza no total?", m), strconv.Itoa(ans), fmt.Sprintf("Duas tabelas de tamanho %d dão %d operações.", m, ans), f)
	default:
		ans := m * m
		return w18P(o, fmt.Sprintf("O baby-step giant-step compara m baby steps com m giant steps. Com m=%d, quantas comparações são feitas no pior caso?", m), strconv.Itoa(ans), fmt.Sprintf("Multiplicar %d por ele mesmo dá %d.", m, ans), f)
	}
}

func w18PohligHellman(o int) generator.Problem {
	n := 1
	for n < 100 || n > 5000 {
		n = 1
		for _, p := range []int{2, 3, 5, 7} {
			n *= w18IPow(p, w18N(0, 3))
		}
	}
	largest := w18LargestFactor(n)
	f := map[string]string{}
	w18I(f, "n", n)
	switch o {
	case 1:
		return w18P(o, fmt.Sprintf("O Pohlig-Hellman trabalha mais intensamente no maior fator primo da ordem do grupo. Para ordem %d, qual é esse fator?", n), strconv.Itoa(largest), fmt.Sprintf("Fatore %d; o maior fator primo é %d.", n, largest), f)
	case 2:
		ans := w18Omega(n)
		return w18P(o, fmt.Sprintf("Para o Pohlig-Hellman em um grupo de ordem %d, quantos fatores primos a ordem tem contando multiplicidade?", n), strconv.Itoa(ans), fmt.Sprintf("A fatoração de %d tem %d fatores primos no total.", n, ans), f)
	default:
		ans := w18DistinctFactors(n)
		return w18P(o, fmt.Sprintf("Quantos fatores primos distintos a ordem do grupo %d tem?", n), strconv.Itoa(ans), fmt.Sprintf("Fatorar %d dá %d primos distintos.", n, ans), f)
	}
}

func w18LLL(o int) generator.Problem {
	d := w18N(3, 30)
	f := map[string]string{}
	w18I(f, "d", d)
	switch o {
	case 1:
		ans := d - 1
		return w18P(o, fmt.Sprintf("O LLL garante um vetor dentro de um fator de dois elevado a (d-1)/2 na dimensão d. Para d=%d, qual é o numerador desse expoente?", d), strconv.Itoa(ans), fmt.Sprintf("O expoente é (d-1)/2, então o numerador é %d.", ans), f)
	case 2:
		return w18P(o, fmt.Sprintf("Uma base de reticulado na dimensão %d é reduzida pelo LLL. Quantos vetores de base existem?", d), strconv.Itoa(d), fmt.Sprintf("A dimensão é igual ao número de vetores de base, que é %d.", d), f)
	default:
		ans := d * (d - 1) / 2
		return w18P(o, fmt.Sprintf("Um reticulado na dimensão %d tem quantos pares não ordenados de vetores de base?", d), strconv.Itoa(ans), fmt.Sprintf("Escolha dois de %d, dando %d.", d, ans), f)
	}
}

func w18Pratt(o int) generator.Problem {
	primes := w18PrimesUpTo(997)
	p := primes[w18N(25, len(primes)-1)]
	counts := w18FactorCounts(p - 1)
	largest := 0
	for q := range counts {
		if q > largest {
			largest = q
		}
	}
	f := map[string]string{}
	w18I(f, "p", p)
	switch o {
	case 1:
		ans := len(counts)
		return w18P(o, fmt.Sprintf("Um certificado de Pratt para %d certifica recursivamente cada fator primo de p menos um. Quantos fatores distintos %d tem?", p, p-1), strconv.Itoa(ans), fmt.Sprintf("Fatorar %d dá %d primos distintos.", p-1, ans), f)
	case 2:
		ans := w18Omega(p - 1)
		return w18P(o, fmt.Sprintf("Contando a multiplicidade, quantos fatores primos %d tem?", p-1), strconv.Itoa(ans), fmt.Sprintf("A fatoração de %d contém %d fatores primos no total.", p-1, ans), f)
	default:
		return w18P(o, fmt.Sprintf("Qual é o maior fator primo de %d, o primeiro passo recursivo de um certificado de Pratt para %d?", p-1, p), strconv.Itoa(largest), fmt.Sprintf("Fatorar %d resulta em um maior fator primo igual a %d.", p-1, largest), f)
	}
}

func w18CFFactor(o int) generator.Problem {
	n := w18N(20, 200)
	for w18FloorSqrt(n)*w18FloorSqrt(n) == n {
		n++
	}
	m, d, a := 0, 1, w18FloorSqrt(n)
	a0 := a
	period := 0
	firstA1 := 0
	for {
		m = d*a - m
		d = (n - m*m) / d
		a = (a0 + m) / d
		period++
		if period == 1 {
			firstA1 = a
		}
		if a == 2*a0 {
			break
		}
		if period > 200 {
			break
		}
	}
	f := map[string]string{}
	w18I(f, "n", n)
	switch o {
	case 1:
		return w18P(o, fmt.Sprintf("Qual é o comprimento do período da fração continuada da raiz quadrada de %d?", n), strconv.Itoa(period), fmt.Sprintf("Expandir a fração continuada retorna ao dobro do piso após %d passos.", period), f)
	case 2:
		return w18P(o, fmt.Sprintf("Qual é a parte inteira da raiz quadrada de %d, o primeiro termo de sua fração continuada?", n), strconv.Itoa(a0), fmt.Sprintf("A raiz quadrada inteira de %d é %d.", n, a0), f)
	default:
		ans := a0*firstA1 + 1
		return w18P(o, fmt.Sprintf("A fração continuada da raiz quadrada de %d começa com os termos %d e %d. Qual é o numerador do segundo convergente?", n, a0, firstA1), strconv.Itoa(ans), fmt.Sprintf("O numerador é a0 vezes a1 mais um, que é %d.", ans), f)
	}
}

func w18NFS(o int) generator.Problem {
	d := w18N(20, 120)
	n := math.Pow(10, float64(d))
	ln := math.Log(n)
	lnln := math.Log(ln)
	degree := int(math.Floor(math.Pow(3*ln/lnln, 1.0/3.0)))
	root := int(math.Floor(math.Pow(ln, 1.0/3.0)))
	f := map[string]string{}
	w18I(f, "d", d)
	switch o {
	case 1:
		return w18P(o, fmt.Sprintf("O crivo do corpo de números escolhe um grau de polinômio próximo à raiz cúbica de três log n sobre log log n. Para n com %d dígitos, qual é esse grau arredondado para baixo?", d), strconv.Itoa(degree), fmt.Sprintf("Avaliar a fórmula em dez elevado a %d dá %d.", d, degree), f)
	case 2:
		return w18P(o, fmt.Sprintf("O expoente subexponencial do crivo do corpo de números contém a raiz cúbica de log n. Para n com %d dígitos, qual é essa raiz cúbica arredondada para baixo?", d), strconv.Itoa(root), fmt.Sprintf("A raiz cúbica do logaritmo natural de dez elevado a %d é aproximadamente %d.", d, root), f)
	default:
		return w18P(o, fmt.Sprintf("Para n igual a dez elevado a %d, quantos dígitos decimais n tem?", d), strconv.Itoa(d+1), fmt.Sprintf("Dez elevado a %d tem %d dígitos.", d, d+1), f)
	}
}

func w18Partitions(o int) generator.Problem {
	n := w18N(5, 40)
	p := make([]int, n+1)
	p[0] = 1
	for part := 1; part <= n; part++ {
		for total := part; total <= n; total++ {
			p[total] += p[total-part]
		}
	}
	q := make([]int, n+1)
	q[0] = 1
	for part := 1; part <= n; part++ {
		for total := n; total >= part; total-- {
			q[total] += q[total-part]
		}
	}
	f := map[string]string{}
	w18I(f, "n", n)
	switch o {
	case 1:
		return w18P(o, fmt.Sprintf("Quantas partições o inteiro %d tem?", n), strconv.Itoa(p[n]), fmt.Sprintf("A contagem de partições p(%d) é %d.", n, p[n]), f)
	case 2:
		return w18P(o, fmt.Sprintf("Quantas partições de %d em partes distintas existem?", n), strconv.Itoa(q[n]), fmt.Sprintf("Contar partições sem parte repetida dá %d.", q[n]), f)
	default:
		ans := n/2 + 1
		return w18P(o, fmt.Sprintf("Quantas partições de %d têm no máximo duas partes?", n), strconv.Itoa(ans), fmt.Sprintf("As partes são os inteiros de zero até a metade de %d, dando %d partições.", n, ans), f)
	}
}

func w18Vinogradov(o int) generator.Problem {
	primes := w18PrimesUpTo(60)
	switch o {
	case 1:
		n := 7 + 2*rand.Intn(23)
		count := 0
		for i := 0; i < len(primes); i++ {
			for j := i; j < len(primes); j++ {
				for k := j; k < len(primes); k++ {
					if primes[i]+primes[j]+primes[k] == n {
						count++
					}
				}
			}
		}
		f := map[string]string{}
		w18I(f, "n", n)
		return w18P(o, fmt.Sprintf("Quantas maneiras não ordenadas existem de escrever %d como soma de três primos?", n), strconv.Itoa(count), fmt.Sprintf("Contar triplas não ordenadas de primos com soma %d dá %d.", n, count), f)
	case 2:
		n := 7 + 2*rand.Intn(23)
		ans := len(w18PrimesUpTo(n))
		f := map[string]string{}
		w18I(f, "n", n)
		return w18P(o, fmt.Sprintf("Quantos primos são no máximo %d?", n), strconv.Itoa(ans), fmt.Sprintf("Contar os primos até %d dá %d.", n, ans), f)
	default:
		n := 9 + 2*rand.Intn(22)
		ans := 0
		if w18IsPrime(n - 2) {
			ans = 1
		}
		f := map[string]string{}
		w18I(f, "n", n)
		return w18P(o, fmt.Sprintf("Quantas maneiras não ordenadas existem de escrever o número ímpar %d como soma de dois primos?", n), strconv.Itoa(ans), fmt.Sprintf("Uma parcela deve ser dois, então a contagem é um exatamente quando %d é primo; aqui é %d.", n-2, ans), f)
	}
}

func w18CircleMethod(o int) generator.Problem {
	switch o {
	case 1:
		q := w18N(5, 40)
		ans := w18Totient(q)
		f := map[string]string{}
		w18I(f, "q", q)
		return w18P(o, fmt.Sprintf("Os arcos maiores do método do círculo são indexados por frações irredutíveis com denominador %d. Quantos resíduos desse tipo existem?", q), strconv.Itoa(ans), fmt.Sprintf("A contagem de resíduos coprimos com %d é %d.", q, ans), f)
	case 2:
		q := w18N(3, 40)
		ans := 1
		for i := 1; i <= q; i++ {
			ans += w18Totient(i)
		}
		f := map[string]string{}
		w18I(f, "q", q)
		return w18P(o, fmt.Sprintf("Quantas frações estão na sequência de Farey de ordem %d, incluindo zero e um?", q), strconv.Itoa(ans), fmt.Sprintf("O comprimento é um mais a soma das totientes até %d, que é %d.", q, ans), f)
	default:
		q := w18N(5, 40)
		a := w18N(1, q-1)
		for w18GCD(a, q) != 1 {
			a = w18N(1, q-1)
		}
		f := map[string]string{}
		w18I(f, "q", q)
		w18I(f, "a", a)
		return w18P(o, fmt.Sprintf("A fração %d sobre %d é escrita em termos mínimos como um ponto de arco maior. Qual é o seu denominador?", a, q), strconv.Itoa(q), fmt.Sprintf("O numerador %d é coprimo com %d, então o denominador permanece %d.", a, q, q), f)
	}
}

func w18Schnirelmann(o int) generator.Problem {
	m := w18N(2, 40)
	f := map[string]string{}
	w18I(f, "m", m)
	switch o {
	case 1:
		return w18P(o, fmt.Sprintf("O conjunto dos múltiplos de %d, junto com zero, tem densidade de Schnirelmann um sobre m. Qual é m?", m), strconv.Itoa(m), fmt.Sprintf("A densidade é um sobre %d, então o denominador é %d.", m, m), f)
	case 2:
		return w18P(o, fmt.Sprintf("O conjunto dos inteiros congruentes a um resíduo fixo módulo %d tem densidade de Schnirelmann um sobre m. Qual é m?", m), strconv.Itoa(m), fmt.Sprintf("A densidade é um sobre %d.", m), f)
	default:
		ans := m
		return w18P(o, fmt.Sprintf("Um conjunto com densidade de Schnirelmann um sobre %d precisa de quantas cópias de si mesmo, no mínimo, em uma soma de conjuntos para cobrir todos os inteiros positivos, pelo limitante elementar?", m), strconv.Itoa(ans), fmt.Sprintf("O limitante é o recíproco da densidade, que é %d.", ans), f)
	}
}

func w18Sumsets(o int) generator.Problem {
	switch o {
	case 1:
		a := w18N(3, 15)
		b := w18N(3, 15)
		ans := a + b - 1
		f := map[string]string{}
		w18I(f, "a", a)
		w18I(f, "b", b)
		return w18P(o, fmt.Sprintf("Um intervalo de %d inteiros é somado a um intervalo de %d inteiros. Quantos inteiros há na soma dos conjuntos?", a, b), strconv.Itoa(ans), fmt.Sprintf("A soma dos conjuntos é um intervalo de tamanho a+b-1, que é %d.", ans), f)
	case 2:
		a := w18N(3, 30)
		ans := 2*a - 1
		f := map[string]string{}
		w18I(f, "a", a)
		return w18P(o, fmt.Sprintf("Um intervalo de %d inteiros é somado a si mesmo. Quantos inteiros há na soma dos conjuntos?", a), strconv.Itoa(ans), fmt.Sprintf("Dobrar um intervalo de tamanho %d dá tamanho 2a-1, que é %d.", a, ans), f)
	default:
		m := w18N(5, 12)
		setA := w18RandomSet(m, w18N(2, 4))
		setB := w18RandomSet(m, w18N(2, 4))
		seen := map[int]bool{}
		for _, x := range setA {
			for _, y := range setB {
				seen[(x+y)%m] = true
			}
		}
		ans := len(seen)
		f := map[string]string{}
		w18I(f, "m", m)
		f["a"] = w18JoinInts(setA)
		f["b"] = w18JoinInts(setB)
		return w18P(o, fmt.Sprintf("Nos inteiros módulo %d, o conjunto A é %v e o conjunto B é %v. Quantos resíduos há na soma dos conjuntos A+B?", m, setA, setB), strconv.Itoa(ans), fmt.Sprintf("Somando todos os pares módulo %d e removendo duplicatas, obtêm-se %d resíduos.", m, ans), f)
	}
}

func w18RandomSet(m, size int) []int {
	if size > m {
		size = m
	}
	chosen := map[int]bool{}
	var out []int
	for len(out) < size {
		v := rand.Intn(m)
		if chosen[v] {
			continue
		}
		chosen[v] = true
		out = append(out, v)
	}
	return out
}

func w18JoinInts(xs []int) string {
	parts := make([]string, len(xs))
	for i, x := range xs {
		parts[i] = strconv.Itoa(x)
	}
	return strings.Join(parts, ",")
}

func w18CauchyDavenport(o int) generator.Problem {
	var fieldPrimes []int
	for _, q := range w18PrimesUpTo(97) {
		if q >= 5 {
			fieldPrimes = append(fieldPrimes, q)
		}
	}
	p := fieldPrimes[rand.Intn(len(fieldPrimes))]
	a := w18N(1, p)
	b := w18N(1, p)
	f := map[string]string{}
	w18I(f, "p", p)
	w18I(f, "a", a)
	w18I(f, "b", b)
	raw := a + b - 1
	ans := raw
	if ans > p {
		ans = p
	}
	switch o {
	case 1:
		return w18P(o, fmt.Sprintf("No corpo módulo %d, conjuntos de tamanhos %d e %d são somados. Cauchy-Davenport dá um limitante inferior igual ao mínimo entre p e a+b-1. Qual é esse limitante?", p, a, b), strconv.Itoa(ans), fmt.Sprintf("O limitante bruto é %d, limitado a %d, resultando em %d.", raw, p, ans), f)
	case 2:
		return w18P(o, fmt.Sprintf("Para tamanhos de conjuntos %d e %d, quanto é a+b-1 antes do limite do tamanho do corpo?", a, b), strconv.Itoa(raw), fmt.Sprintf("Somando os tamanhos e subtraindo um, obtém-se %d.", raw), f)
	default:
		return w18P(o, fmt.Sprintf("Em um corpo primo de tamanho p, uma soma de conjuntos não pode exceder o corpo inteiro. Qual é o maior tamanho possível da soma de conjuntos quando p=%d?", p), strconv.Itoa(p), fmt.Sprintf("O primo é %d, então a soma de conjuntos é limitada a esse valor.", p), f)
	}
}

func w18Freiman(o int) generator.Problem {
	k := w18N(3, 20)
	f := map[string]string{}
	w18I(f, "k", k)
	switch o {
	case 1:
		ans := 3*k - 4
		return w18P(o, fmt.Sprintf("O teorema 3k-4 de Freiman limita um conjunto de %d inteiros com uma soma pequena. Quanto é 3k-4 para k=%d?", k, k), strconv.Itoa(ans), fmt.Sprintf("Três vezes %d menos quatro é %d.", k, ans), f)
	case 2:
		ans := 2*k - 3
		return w18P(o, fmt.Sprintf("A conclusão do teorema 3k-4 coloca o conjunto em um intervalo de comprimento no máximo 2k-3. Para k=%d, qual é esse comprimento?", k), strconv.Itoa(ans), fmt.Sprintf("Duas vezes %d menos três é %d.", k, ans), f)
	default:
		ans := 2*k - 1
		return w18P(o, fmt.Sprintf("Um conjunto de %d inteiros tem soma de conjuntos de tamanho pelo menos 2k-1. Qual é esse limitante inferior?", k), strconv.Itoa(ans), fmt.Sprintf("Duas vezes %d menos um é %d.", k, ans), f)
	}
}

func w18AdditiveBases(o int) generator.Problem {
	switch o {
	case 1:
		k := w18N(2, 20)
		ans := w18IPow(2, k) + w18IPow(3, k)/w18IPow(2, k) - 2
		f := map[string]string{}
		w18I(f, "k", k)
		return w18P(o, fmt.Sprintf("O conjunto das k-ésimas potências é uma base aditiva de ordem g(k). Para k=%d, quanto é g(k)?", k), strconv.Itoa(ans), fmt.Sprintf("A fórmula de Waring para %d dá %d.", k, ans), f)
	case 2:
		n := w18N(10, 200)
		f := map[string]string{}
		w18I(f, "n", n)
		return w18P(o, fmt.Sprintf("O teorema de Lagrange representa o inteiro %d como uma soma de no máximo quantos quadrados?", n), "4", "Quatro quadrados sempre bastam, e alguns inteiros precisam de todos os quatro, então a ordem dos quadrados como base aditiva é quatro.", f)
	default:
		k := w18N(2, 4)
		n := w18N(10, 200)
		ans := 0
		for v := 1; w18IPow(v, k) <= n; v++ {
			ans++
		}
		f := map[string]string{}
		w18I(f, "k", k)
		w18I(f, "n", n)
		return w18P(o, fmt.Sprintf("Quantas %d-ésimas potências positivas são no máximo %d?", k, n), strconv.Itoa(ans), fmt.Sprintf("Conte as bases cuja %d-ésima potência não excede %d, obtendo %d.", k, n, ans), f)
	}
}

func w18GoldbachCount(o int) generator.Problem {
	n := 8 + 2*rand.Intn(27)
	primes := w18PrimesUpTo(n)
	count := 0
	firstQ := 0
	for _, p := range primes {
		if p > n-p {
			break
		}
		if w18IsPrime(n - p) {
			count++
			if firstQ == 0 {
				firstQ = n - p
			}
		}
	}
	f := map[string]string{}
	w18I(f, "n", n)
	switch o {
	case 1:
		return w18P(o, fmt.Sprintf("Quantas maneiras não ordenadas existem de escrever %d como soma de dois primos?", n), strconv.Itoa(count), fmt.Sprintf("Contar os pares de primos que somam %d dá %d.", n, count), f)
	case 2:
		ans := len(primes)
		return w18P(o, fmt.Sprintf("Quantos primos são no máximo %d?", n), strconv.Itoa(ans), fmt.Sprintf("Contar os primos até %d dá %d.", n, ans), f)
	default:
		return w18P(o, fmt.Sprintf("Na primeira partição de Goldbach de %d, em que o primo menor é o menor possível, qual é o primo maior?", n), strconv.Itoa(firstQ), fmt.Sprintf("O menor primo p tal que n-p é primo dá o parceiro maior %d.", firstQ), f)
	}
}

func w18AdditiveEnergy(o int) generator.Problem {
	m := w18N(5, 30)
	set := w18RandomSet(m, w18N(2, 25))
	counts := map[int]int{}
	for _, a := range set {
		for _, b := range set {
			counts[(a+b)%m]++
		}
	}
	energy := 0
	for _, c := range counts {
		energy += c * c
	}
	size := len(set)
	f := map[string]string{}
	w18I(f, "m", m)
	f["a"] = w18JoinInts(set)
	switch o {
	case 1:
		return w18P(o, fmt.Sprintf("Nos inteiros módulo %d, o conjunto A é %v. Qual é sua energia aditiva, o número de quádruplas ordenadas com a+b igual a c+d?", m, set), strconv.Itoa(energy), fmt.Sprintf("Agrupar os pares ordenados pela sua soma e somar os quadrados dos tamanhos dos grupos dá %d.", energy), f)
	case 2:
		ans := size * size * size
		return w18P(o, fmt.Sprintf("Um conjunto A tem %d elementos. Qual é o cubo do seu tamanho, o limitante inferior trivial para a energia aditiva?", size), strconv.Itoa(ans), fmt.Sprintf("O cubo de %d é %d.", size, ans), f)
	default:
		ans := size * size
		return w18P(o, fmt.Sprintf("Um conjunto A tem %d elementos. Quantos pares ordenados de elementos A possui?", size), strconv.Itoa(ans), fmt.Sprintf("Elevar o tamanho ao quadrado dá %d.", ans), f)
	}
}
