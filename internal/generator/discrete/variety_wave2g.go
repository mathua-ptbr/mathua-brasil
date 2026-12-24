package discrete

// Wave 2g of the generator variety pass.
//
// Fourteen discrete-mathematics concepts answered at least one knowledge point
// from a fixed claim table, a nine-value parameter pair or a generator that
// ignored the knowledge-point ordinal. Each one now draws its instance from a
// range wide enough that a single ordinal supplies more than ten distinct
// questions, and each branch serves the material its lesson section teaches.
//
// The maths is unchanged where it was right. One table was not: burnsideProblem
// answered 21 for the square with three colours and 100 for four colours, while
// the rotation group gives 24 and 70. Those entries were the dihedral count for
// three colours and an unidentifiable number for four, so the branch now
// computes the rotation count from the group action rather than reading a
// table.

import (
	"fmt"
	"math/rand"
	"strconv"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
)

// w2gN draws an integer in [lo, hi].
func w2gN(lo, hi int) int { return lo + rand.Intn(hi-lo+1) }

func w2gGCD(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func w2gPow(base, exp int) int {
	out := 1
	for i := 0; i < exp; i++ {
		out *= base
	}
	return out
}

// w2gNecklace counts the colourings of n positions with k colours up to
// rotation, by Burnside's lemma over the cyclic group: the average of the
// colourings fixed by each rotation, which is k^gcd(n,d) for a rotation by d.
func w2gNecklace(n, k int) int {
	total := 0
	for d := 0; d < n; d++ {
		total += w2gPow(k, w2gGCD(n, d))
	}
	return total / n
}

// w2gBooleanFunctions covers three knowledge points: the number of Boolean
// functions, the number of satisfying assignments of a two-variable formula and
// the same count for four variables. The formulas are drawn as expression
// trees, so the tables of eight and seven expressions are gone.
func w2gBooleanFunctions(o int) generator.Problem {
	switch o {
	case 1:
		n := w2gN(1, 5)
		answer := 1 << uint(1<<uint(n))
		var question string
		switch rand.Intn(3) {
		case 0:
			question = fmt.Sprintf("Quantas funções booleanas distintas de %d variável(is) existem? (digite um número)", n)
		case 1:
			question = fmt.Sprintf("Uma função booleana de %d variável(is) é especificada por sua tabela-verdade. Quantas funções diferentes desse tipo existem? (digite um número)", n)
		default:
			question = fmt.Sprintf("Quantas funções booleanas têm %d entradas? (digite um número)", n)
		}
		return discProblem(o, question, strconv.Itoa(answer),
			fmt.Sprintf("Há 2^%d = %d linhas na tabela-verdade, e cada linha pode ter saída 0 ou 1, então a contagem é 2^(2^%d) = %d.", n, 1<<uint(n), n, answer))
	case 2:
		vars := []string{"x", "y"}
		expr := w2gRandomBoolExpr(vars, 2)
		ones := w2gSatisfying(expr, vars)
		return discProblem(o,
			fmt.Sprintf("Para duas variáveis booleanas x e y, quantas das quatro atribuições tornam %s verdadeira? (digite um número)", expr.String()),
			strconv.Itoa(ones),
			fmt.Sprintf("Avaliar %s sobre as quatro atribuições resulta em %d linhas verdadeiras.", expr.String(), ones))
	default:
		vars := []string{"x", "y", "z", "w"}
		expr := w2gRandomBoolExpr(vars, 3)
		ones := w2gSatisfying(expr, vars)
		return discProblem(o,
			fmt.Sprintf("Para quatro variáveis booleanas x, y, z e w, quantas das dezesseis atribuições tornam %s verdadeira? (digite um número)", expr.String()),
			strconv.Itoa(ones),
			fmt.Sprintf("Avaliar %s sobre as dezesseis atribuições resulta em %d linhas verdadeiras.", expr.String(), ones))
	}
}

// w2gBoolExpr is a small Boolean expression tree. Leaves are a variable or its
// negation, internal nodes are a binary connective or a negation.
type w2gBoolExpr struct {
	leaf        string
	neg         bool
	op          string
	left, right *w2gBoolExpr
}

func (e *w2gBoolExpr) String() string {
	if e.left == nil {
		if e.neg {
			return "NÃO " + e.leaf
		}
		return e.leaf
	}
	if e.op == "NOT" {
		return "NÃO (" + e.left.String() + ")"
	}
	opPT := e.op
	switch e.op {
	case "AND":
		opPT = "E"
	case "OR":
		opPT = "OU"
	}
	return "(" + e.left.String() + " " + opPT + " " + e.right.String() + ")"
}

func (e *w2gBoolExpr) eval(assign map[string]bool) bool {
	if e.left == nil {
		v := assign[e.leaf]
		if e.neg {
			return !v
		}
		return v
	}
	if e.op == "NOT" {
		return !e.left.eval(assign)
	}
	l, r := e.left.eval(assign), e.right.eval(assign)
	switch e.op {
	case "AND":
		return l && r
	case "OR":
		return l || r
	case "XOR":
		return l != r
	case "->":
		return !l || r
	case "<->":
		return l == r
	case "NAND":
		return !(l && r)
	case "NOR":
		return !(l || r)
	}
	return false
}

func w2gRandomBoolExpr(vars []string, depth int) *w2gBoolExpr {
	if depth <= 0 || rand.Intn(100) < 30 {
		return &w2gBoolExpr{leaf: vars[rand.Intn(len(vars))], neg: rand.Intn(3) == 0}
	}
	if rand.Intn(5) == 0 {
		return &w2gBoolExpr{op: "NOT", left: w2gRandomBoolExpr(vars, depth-1)}
	}
	ops := []string{"AND", "OR", "XOR", "->", "<->", "NAND", "NOR"}
	return &w2gBoolExpr{
		op:    ops[rand.Intn(len(ops))],
		left:  w2gRandomBoolExpr(vars, depth-1),
		right: w2gRandomBoolExpr(vars, depth-1),
	}
}

func w2gSatisfying(e *w2gBoolExpr, vars []string) int {
	ones := 0
	for mask := 0; mask < 1<<uint(len(vars)); mask++ {
		assign := make(map[string]bool, len(vars))
		for i, name := range vars {
			assign[name] = mask&(1<<uint(i)) != 0
		}
		if e.eval(assign) {
			ones++
		}
	}
	return ones
}

func w2gResolution(o int) generator.Problem {
	switch o {
	case 1:
		p, q := w2gN(2, 8), w2gN(2, 8)
		answer := p + q - 2
		return discProblem(o,
			fmt.Sprintf("Uma cláusula tem %d literais e outra tem %d literais. Elas compartilham exatamente um par complementar. Quantos literais há no resolvente delas? (digite um número)", p, q),
			strconv.Itoa(answer),
			fmt.Sprintf("Exclua os dois literais complementares: %d + %d - 2 = %d.", p, q, answer))
	case 2:
		left, right := w2gResolutionClauses()
		pairs := 0
		for _, name := range []string{"x", "y", "z", "w"} {
			lp, lok := left.polarity[name]
			rp, rok := right.polarity[name]
			if lok && rok && lp != rp {
				pairs++
			}
		}
		return discProblem(o,
			fmt.Sprintf("Quantos resolventes podem ser formados a partir das cláusulas (%s) e (%s), contando um por par complementar de literais? (digite um número)", left.text, right.text),
			strconv.Itoa(pairs),
			fmt.Sprintf("Um resolvente precisa de uma variável que seja positiva em uma cláusula e negativa na outra. As duas cláusulas contêm %d par(es) assim, então elas dão %d resolvente(s).", pairs, pairs))
	default:
		clauses := w2gN(3, 5)
		units := 0
		parts := make([]string, 0, clauses)
		for i := 0; i < clauses; i++ {
			vars := []string{"x", "y", "z", "w"}
			rand.Shuffle(len(vars), func(a, b int) { vars[a], vars[b] = vars[b], vars[a] })
			width := w2gN(1, 3)
			lits := make([]string, 0, width)
			for _, name := range vars[:width] {
				if rand.Intn(2) == 0 {
					lits = append(lits, "NÃO "+name)
				} else {
					lits = append(lits, name)
				}
			}
			if width == 1 {
				units++
			}
			parts = append(parts, "("+strings.Join(lits, " OU ")+")")
		}
		formula := strings.Join(parts, " E ")
		return discProblem(o,
			fmt.Sprintf("Quantas cláusulas unitárias aparecem na fórmula %s? (digite um número)", formula),
			strconv.Itoa(units),
			fmt.Sprintf("Uma cláusula unitária tem exatamente um literal. Contar as cláusulas de um único literal na fórmula dá %d.", units))
	}
}

type w2gClause struct {
	text     string
	polarity map[string]bool
}

// w2gResolutionClauses builds two non-empty clauses over a random subset of
// x, y, z and w. Each variable appears at most once per clause, so the count of
// complementary pairs is the count of resolvents.
func w2gResolutionClauses() (w2gClause, w2gClause) {
	for {
		names := []string{"x", "y", "z", "w"}
		rand.Shuffle(len(names), func(a, b int) { names[a], names[b] = names[b], names[a] })
		n := w2gN(2, 4)
		names = names[:n]
		left := w2gClause{polarity: map[string]bool{}}
		right := w2gClause{polarity: map[string]bool{}}
		var leftLits, rightLits []string
		for _, name := range names {
			if rand.Intn(2) == 0 {
				pos := rand.Intn(2) == 0
				left.polarity[name] = pos
				leftLits = append(leftLits, w2gLiteral(name, pos))
			}
			if rand.Intn(2) == 0 {
				pos := rand.Intn(2) == 0
				right.polarity[name] = pos
				rightLits = append(rightLits, w2gLiteral(name, pos))
			}
		}
		if len(leftLits) == 0 || len(rightLits) == 0 {
			continue
		}
		left.text = strings.Join(leftLits, " OU ")
		right.text = strings.Join(rightLits, " OU ")
		return left, right
	}
}

func w2gLiteral(name string, positive bool) string {
	if positive {
		return name
	}
	return "NÃO " + name
}

func w2gProofCases(o int) generator.Problem {
	switch o {
	case 1:
		m := w2gN(2, 15)
		return discProblem(o,
			fmt.Sprintf("Uma prova divide os inteiros em casos de acordo com seu resto módulo %d. Quantos casos são necessários? (digite um número)", m),
			strconv.Itoa(m),
			fmt.Sprintf("Os restos possíveis módulo %d são de 0 a %d, então há %d casos.", m, m-1, m))
	case 2:
		k := w2gN(1, 16)
		answer := w2gPow(2, k)
		return discProblem(o,
			fmt.Sprintf("Uma prova analisa o sinal de um produto de %d fatores. Cada fator é positivo ou negativo. Quantos casos de sinal existem? (digite um número)", k),
			strconv.Itoa(answer),
			fmt.Sprintf("Cada fator tem dois sinais, então %d fatores dão 2^%d = %d casos.", k, k, answer))
	default:
		m := w2gN(1, 20)
		return discProblem(o,
			fmt.Sprintf("Uma prova divide pelo resto módulo %d e também por o inteiro ser positivo, negativo ou zero. Quantos casos existem? (digite um número)", m),
			strconv.Itoa(3*m),
			fmt.Sprintf("Há %d resíduos e três sinais, então o total é 3 x %d = %d.", m, m, 3*m))
	}
}

func w2gBurnside(o int) generator.Problem {
	switch o {
	case 1:
		n, k := w2gN(3, 10), w2gN(2, 6)
		answer := w2gNecklace(n, k)
		return discProblem(o,
			fmt.Sprintf("Quantos colares distintos podem ser feitos com %d contas e %d cores, considerando dois colares iguais quando um é uma rotação do outro? (digite um número)", n, k),
			strconv.Itoa(answer),
			fmt.Sprintf("Burnside faz a média das colorações fixas sobre as %d rotações, o que dá %d.", n, answer))
	case 2:
		n, k := w2gN(3, 12), w2gN(2, 4)
		d := rand.Intn(n)
		answer := w2gPow(k, w2gGCD(n, d))
		return discProblem(o,
			fmt.Sprintf("%d posições são coloridas com %d cores. Quantas colorações são fixadas por uma rotação das posições em %d passo(s)? (digite um número)", n, k, d),
			strconv.Itoa(answer),
			fmt.Sprintf("A rotação divide as posições em gcd(%d, %d) = %d ciclos, então %d elevado a essa potência dá %d colorações fixas.", n, d, w2gGCD(n, d), k, answer))
	default:
		names := map[int]string{3: "triangle", 4: "square", 5: "pentagon", 6: "hexagon", 7: "heptagon", 8: "octagon"}
		n, k := w2gN(3, 8), w2gN(2, 6)
		answer := w2gNecklace(n, k)
		return discProblem(o,
			fmt.Sprintf("Quantas colorações distintas dos vértices de um %s regular com %d cores existem, a menos de rotação? (digite um número)", names[n], k),
			strconv.Itoa(answer),
			fmt.Sprintf("O lema de Burnside faz a média das colorações fixadas por cada uma das %d rotações do %s, o que dá %d.", n, names[n], answer))
	}
}

func w2gPascal(o int) generator.Problem {
	switch o {
	case 1:
		n := w2gN(0, 14)
		row := pascalRow(n)
		parts := make([]string, len(row))
		for i, v := range row {
			parts[i] = strconv.Itoa(v)
		}
		answer := strings.Join(parts, ",")
		return discProblem(o,
			fmt.Sprintf("Qual é a linha %d do triângulo de Pascal, contando o 1 do topo como linha 0? (responda com números separados por vírgula)", n),
			answer,
			fmt.Sprintf("A linha %d, contando o 1 do topo como linha 0, é %s.", n, answer))
	case 2:
		n := w2gN(2, 14)
		k := w2gN(1, n-1)
		answer := nCr(n, k)
		return discProblem(o,
			fmt.Sprintf("Quanto é C(%d,%d), uma entrada da linha %d do triângulo de Pascal contando o 1 do topo como linha 0? (digite um número)", n, k, n),
			strconv.Itoa(answer),
			fmt.Sprintf("Na linha %d, contando o 1 do topo como linha 0, a entrada na posição %d é C(%d,%d) = %d.", n, k, n, k, answer))
	default:
		n := w2gN(1, 16)
		answer := w2gPow(2, n)
		return discProblem(o,
			fmt.Sprintf("Qual é a soma das entradas na linha %d do triângulo de Pascal, contando o 1 do topo como linha 0? (digite um número)", n),
			strconv.Itoa(answer),
			fmt.Sprintf("A linha %d, contando o 1 do topo como linha 0, tem %d entradas e sua soma é 2^%d = %d.", n, n+1, n, answer))
	}
}

func w2gPermutations(o int) generator.Problem {
	switch o {
	case 1:
		n := w2gN(2, 14)
		answer := factorial(n)
		return discProblem(o,
			fmt.Sprintf("De quantas maneiras %d livros distintos podem ser organizados em uma fileira em uma estante? (digite um número)", n),
			strconv.Itoa(answer),
			fmt.Sprintf("Cada ordenação dos %d livros distintos é uma permutação, então há %d! = %d.", n, n, answer))
	case 2:
		n, k := w2gN(4, 15), w2gN(2, 4)
		answer := 1
		for i := 0; i < k; i++ {
			answer *= n - i
		}
		return discProblem(o,
			fmt.Sprintf("De quantas maneiras %d prêmios distintos podem ser concedidos a %d participantes, com no máximo um prêmio por participante? (digite um número)", k, n),
			strconv.Itoa(answer),
			fmt.Sprintf("Os prêmios vão para uma seleção ordenada de %d dos %d participantes, então a contagem é P(%d,%d) = %d x ... x %d = %d.", k, n, n, k, n, n-k+1, answer))
	default:
		n := w2gN(3, 15)
		answer := factorial(n - 1)
		return discProblem(o,
			fmt.Sprintf("De quantas maneiras %d pessoas podem se sentar ao redor de uma mesa circular, considerando rotações da mesa como o mesmo arranjo? (digite um número)", n),
			strconv.Itoa(answer),
			fmt.Sprintf("Fixe uma pessoa para remover as %d rotações, depois arranje as outras %d pessoas: %d! = %d.", n, n-1, n-1, answer))
	}
}

func w2gMasterTheorem(o int) generator.Problem {
	switch o {
	case 1:
		b := w2gN(2, 9)
		p := w2gN(1, 4)
		a := w2gPow(b, p)
		return discProblem(o,
			fmt.Sprintf("Uma recorrência tem a forma T(n) = %d T(n/%d) + f(n). Qual é o log na base %d de %d? (digite um número)", a, b, b, a),
			strconv.Itoa(p),
			fmt.Sprintf("%d^%d = %d, então o log na base %d de %d = %d.", b, p, a, b, a, p))
	case 2:
		b := w2gN(2, 5)
		k := w2gN(0, 5)
		bk := w2gPow(b, k)
		a := w2gN(2, bk+4)
		class := 2
		verdict := "Os dois termos são iguais"
		switch {
		case a > bk:
			class = 1
			verdict = "O termo recursivo domina o trabalho extra"
		case a < bk:
			class = 3
			verdict = "O trabalho extra domina o termo recursivo"
		}
		return discProblem(o,
			fmt.Sprintf("Para T(n) = %d T(n/%d) + n^%d, qual caso do teorema mestre se aplica? Digite 1 se o termo recursivo domina, 2 para empate, ou 3 se o trabalho extra domina.", a, b, k),
			strconv.Itoa(class),
			fmt.Sprintf("Compare a = %d com b^k = %d^%d = %d. %s, então a comparação resulta no caso %d.", a, b, k, bk, verdict, class))
	default:
		b := w2gN(2, 6)
		e := w2gN(1, 4)
		a := w2gPow(b, e)
		k := w2gN(0, 5)
		p := e
		if k > p {
			p = k
		}
		return discProblem(o,
			fmt.Sprintf("Para T(n) = %d T(n/%d) + n^%d, a solução é Theta(n^p) vezes no máximo um fator logarítmico. Qual é o p? (digite um número)", a, b, k),
			strconv.Itoa(p),
			fmt.Sprintf("O expoente p é o maior entre log na base %d de %d = %d e %d, que é %d.", b, a, e, k, p))
	}
}

func w2gRecurrence(o int) generator.Problem {
	switch o {
	case 1:
		d := w2gN(2, 9)
		first := w2gN(1, 12)
		n := w2gN(3, 9)
		answer := first + (n-1)*d
		return discProblem(o,
			fmt.Sprintf("Se a(n) = a(n-1) + %d e a(1) = %d, qual é a(%d)? (digite um número)", d, first, n),
			strconv.Itoa(answer),
			fmt.Sprintf("Cada passo soma %d, então a(%d) = a(1) + %d x %d = %d + %d = %d.", d, n, n-1, d, first, (n-1)*d, answer))
	case 2:
		r := w2gN(2, 4)
		first := w2gN(1, 8)
		n := w2gN(3, 6)
		answer := first * w2gPow(r, n-1)
		return discProblem(o,
			fmt.Sprintf("Se a(n) = %d a(n-1) e a(1) = %d, qual é a(%d)? (digite um número)", r, first, n),
			strconv.Itoa(answer),
			fmt.Sprintf("Cada passo multiplica por %d, então a(%d) = %d x %d^%d = %d.", r, n, first, r, n-1, answer))
	default:
		first := w2gN(1, 5)
		second := w2gN(1, 5)
		n := w2gN(4, 10)
		a, b := first, second
		for i := 3; i <= n; i++ {
			a, b = b, a+b
		}
		answer := b
		return discProblem(o,
			fmt.Sprintf("Se a(n) = a(n-1) + a(n-2), a(1) = %d e a(2) = %d, qual é a(%d)? (digite um número)", first, second, n),
			strconv.Itoa(answer),
			fmt.Sprintf("Some os dois termos anteriores a cada passo, começando de a(1) = %d e a(2) = %d, para chegar a a(%d) = %d.", first, second, n, answer))
	}
}

func w2gEntropy(o int) generator.Problem {
	switch o {
	case 1:
		k := w2gN(2, 20)
		return w2gEntropyProblem(o, k,
			fmt.Sprintf("Uma fonte tem %d resultados. Quantas probabilidades entram na sua entropia? (digite um número)", k),
			strconv.Itoa(k),
			fmt.Sprintf("Uma probabilidade por resultado, então %d probabilidades entram na entropia da fonte.", k))
	case 2:
		k := 1 << uint(w2gN(1, 10))
		bits := 0
		for v := 1; v < k; v *= 2 {
			bits++
		}
		if rand.Intn(2) == 0 {
			return w2gEntropyProblem(o, k,
				fmt.Sprintf("Uma fonte uniforme tem %d resultados igualmente prováveis. Quantos bits cada símbolo carrega? (digite um número)", k),
				strconv.Itoa(bits),
				fmt.Sprintf("A entropia é o log na base dois de %d = %d bits, porque 2^%d = %d.", k, bits, bits, k))
		}
		return w2gEntropyProblem(o, k,
			fmt.Sprintf("Uma fonte uniforme tem %d resultados igualmente prováveis, então sua entropia é o log na base dois de %d bits. Quantos bits é isso? (digite um número)", k, k),
			strconv.Itoa(bits),
			fmt.Sprintf("log na base dois de %d = %d, porque 2^%d = %d.", k, bits, bits, k))
	default:
		k := w2gN(2, 30)
		var question string
		switch rand.Intn(3) {
		case 0:
			question = fmt.Sprintf("As probabilidades de %d resultados somam qual valor? (digite um número)", k)
		case 1:
			question = fmt.Sprintf("Uma fonte com %d resultados tem uma probabilidade para cada um. Qual é a soma dessas %d probabilidades? (digite um número)", k, k)
		default:
			question = fmt.Sprintf("As massas de probabilidade dos %d resultados de uma fonte formam uma distribuição. Quanto elas devem totalizar? (digite um número)", k)
		}
		return w2gEntropyProblem(o, k, question, "1",
			fmt.Sprintf("Uma distribuição de probabilidade é normalizada, então suas %d massas somam 1.", k))
	}
}

func w2gEntropyProblem(o, k int, question, answer, explanation string) generator.Problem {
	return generator.Problem{
		Question:    question,
		Answer:      answer,
		Explanation: explanation,
		Facts:       map[string]string{"answer": answer, "k": strconv.Itoa(k)},
		KPOrdinal:   o,
	}
}

func w2gComplement(o int) generator.Problem {
	m := w2gN(2, 9)
	length := w2gN(2, 9)
	total := w2gPow(m, length)
	none := w2gPow(m-1, length)
	answer := total - none
	var question string
	switch o {
	case 1:
		question = fmt.Sprintf("Quantas cadeias de comprimento %d sobre um alfabeto de %d letras contêm pelo menos um ‘a’? (digite um número)", length, m)
	case 2:
		question = fmt.Sprintf("Uma cadeia de comprimento %d é construída a partir de um alfabeto de %d letras, uma das quais é ‘a’. Quantas dessas cadeias contêm ‘a’ pelo menos uma vez? (digite um número)", length, m)
	default:
		question = fmt.Sprintf("Das cadeias de comprimento %d sobre um alfabeto de %d letras, quantas contêm a letra ‘a’ pelo menos uma vez? (digite um número)", length, m)
	}
	return generator.Problem{
		Question: question,
		Answer:   strconv.Itoa(answer),
		Explanation: fmt.Sprintf("Conte o complemento: %d^%d = %d cadeias no total, e %d^%d = %d não contêm ‘a’. A diferença é %d.",
			m, length, total, m-1, length, none, answer),
		Facts: map[string]string{
			"letters": strconv.Itoa(m), "length": strconv.Itoa(length),
			"total": strconv.Itoa(total), "none": strconv.Itoa(none), "value": strconv.Itoa(answer),
		},
		KPOrdinal: o,
	}
}

func w2gDegreeSequence(o int) generator.Problem {
	a, b := w2gN(2, 10), w2gN(2, 10)
	degrees := make([]int, 0, a+b)
	for i := 0; i < a; i++ {
		degrees = append(degrees, b)
	}
	for i := 0; i < b; i++ {
		degrees = append(degrees, a)
	}
	sortInts(degrees)
	for i, j := 0, len(degrees)-1; i < j; i, j = i+1, j-1 {
		degrees[i], degrees[j] = degrees[j], degrees[i]
	}
	answer := intsString(degrees, ",")
	sum := 2 * a * b
	var question string
	switch o {
	case 1:
		question = fmt.Sprintf("Dê a sequência de graus do grafo bipartido completo K(%d, %d) em ordem não crescente, separados por vírgulas (por exemplo 3,3,2).", a, b)
	case 2:
		question = fmt.Sprintf("Liste os graus dos vértices do grafo bipartido completo K(%d, %d) em ordem não crescente, separados por vírgulas.", a, b)
	default:
		question = fmt.Sprintf("Escreva a sequência de graus de K(%d, %d) do maior para o menor, separados por vírgulas.", a, b)
	}
	return generator.Problem{
		Question: question,
		Answer:   answer,
		Explanation: fmt.Sprintf("Cada um dos %d vértices da primeira parte tem grau %d e cada um dos %d da segunda tem grau %d, então a sequência é %s. Sua soma é %d = 2 · %d, como exige o lema do aperto de mãos.",
			a, b, b, a, answer, sum, a*b),
		Facts: map[string]string{
			"a": strconv.Itoa(a), "b": strconv.Itoa(b), "sequence": answer,
			"sum": strconv.Itoa(sum), "edges": strconv.Itoa(a * b),
		},
		KPOrdinal: o,
	}
}
