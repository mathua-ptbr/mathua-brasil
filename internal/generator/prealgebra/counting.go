package prealgebra

import (
	"fmt"
	"math/rand"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
)

// rationalCountProblem asks how many of eight listed numbers are rational.
// The pool holds eight rational and eight irrational values, so the count is
// drawn uniformly from zero to eight and every answer appears.
func rationalCountProblem() generator.Problem {
	type value struct {
		text     string
		rational bool
		note     string
	}
	pool := []value{
		{`\sqrt{2}`, false, "a raiz quadrada de um inteiro que não é quadrado perfeito é irracional"},
		{`\pi`, false, "pi tem uma expansão decimal não repetitiva e não terminante"},
		{`\sqrt{5}`, false, "5 não é um quadrado perfeito"},
		{`e`, false, "e é transcendente, então é irracional"},
		{`\sqrt{7}`, false, "7 não é um quadrado perfeito"},
		{`0.101101110\ldots`, false, "o decimal não termina nem se repete"},
		{`\sqrt[3]{2}`, false, "a raiz cúbica de 2 é irracional"},
		{`\sqrt{11}`, false, "11 não é um quadrado perfeito"},
		{`\frac{3}{4}`, true, "uma razão de dois inteiros"},
		{`0.75`, true, "ele termina, então é igual a 3/4"},
		{`0.333\ldots`, true, "ele se repete, então é igual a 1/3"},
		{`-7`, true, "um inteiro é uma razão sobre 1"},
		{`\sqrt{9}`, true, "a raiz quadrada é 3, um inteiro"},
		{`\frac{5}{2}`, true, "uma razão de dois inteiros"},
		{`0.121212\ldots`, true, "ele se repete, então é racional"},
		{`\sqrt{16}`, true, "a raiz quadrada é 4, um inteiro"},
	}
	answer := rand.Intn(9)
	var yes, no []value
	for _, v := range pool {
		if v.rational {
			yes = append(yes, v)
		} else {
			no = append(no, v)
		}
	}
	rand.Shuffle(len(yes), func(i, j int) { yes[i], yes[j] = yes[j], yes[i] })
	rand.Shuffle(len(no), func(i, j int) { no[i], no[j] = no[j], no[i] })
	chosen := append(append([]value{}, yes[:answer]...), no[:8-answer]...)
	rand.Shuffle(len(chosen), func(i, j int) { chosen[i], chosen[j] = chosen[j], chosen[i] })
	parts := make([]string, len(chosen))
	notes := make([]string, len(chosen))
	for i, v := range chosen {
		text := v.text
		plain := true
		for _, r := range text {
			if (r < '0' || r > '9') && r != '.' && r != '-' {
				plain = false
				break
			}
		}
		if plain {
			parts[i] = fmt.Sprintf("(%c) %s", 'a'+i, text)
		} else {
			parts[i] = fmt.Sprintf("(%c) \\(%s\\)", 'a'+i, text)
		}
		verdict := "irrational"
		if v.rational {
			verdict = "rational"
		}
		notes[i] = fmt.Sprintf("%s: %s, %s.", v.text, verdict, v.note)
	}
	var b strings.Builder
	b.WriteString("Quantos desses números são racionais? ")
	b.WriteString(strings.Join(parts, "\n"))
	b.WriteString(" (digite um número)")
	return generator.Problem{
		Question:    b.String(),
		Answer:      fmt.Sprintf("%d", answer),
		Explanation: fmt.Sprintf("Exatamente %d dos oito números são racionais. %s", answer, strings.Join(notes, " ")),
		Facts:       map[string]string{"count": fmt.Sprintf("%d", answer)},
	}
}

// propertyValueProblem asks for a value that follows from one algebraic
// property. Each family keeps the property visible in the reasoning.
func propertyValueProblem(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*8)
	switch rand.Intn(4) {
	case 0:
		k := 2 + rand.Intn(10+scale)
		return generator.Problem{
			Question:    fmt.Sprintf("Que número deve ser adicionado a %d para obter 0? (digite um número)", k),
			Answer:      fmt.Sprintf("%d", -k),
			Explanation: fmt.Sprintf("O inverso aditivo de %d é %d, porque %d + (%d) = 0.", k, -k, k, -k),
			Facts:       map[string]string{"k": fmt.Sprintf("%d", k), "answer": fmt.Sprintf("%d", -k)},
		}
	case 1:
		k := 2 + rand.Intn(10+scale)
		return generator.Problem{
			Question:    fmt.Sprintf("Usando a identidade multiplicativa, quanto é %d vezes 1? (digite um número)", k),
			Answer:      fmt.Sprintf("%d", k),
			Explanation: fmt.Sprintf("Multiplicar por 1 deixa o número inalterado, então %d vezes 1 é %d.", k, k),
			Facts:       map[string]string{"k": fmt.Sprintf("%d", k), "answer": fmt.Sprintf("%d", k)},
		}
	case 2:
		a := 2 + rand.Intn(6+scale)
		b := 2 + rand.Intn(6+scale)
		c := 2 + rand.Intn(6+scale)
		value := a * (b + c)
		return generator.Problem{
			Question:    fmt.Sprintf("Usando a propriedade distributiva, quanto é %d(%d + %d)? (digite um número)", a, b, c),
			Answer:      fmt.Sprintf("%d", value),
			Explanation: fmt.Sprintf("Distribua %d sobre a soma: %d vezes %d mais %d vezes %d é igual a %d.", a, a, b, a, c, value),
			Facts:       map[string]string{"a": fmt.Sprintf("%d", a), "b": fmt.Sprintf("%d", b), "c": fmt.Sprintf("%d", c), "answer": fmt.Sprintf("%d", value)},
		}
	default:
		a := 2 + rand.Intn(15+scale)
		b := 2 + rand.Intn(15+scale)
		return generator.Problem{
			Question:    fmt.Sprintf("Se %d + %d = %d + x, quanto é x? (digite um número)", a, b, b),
			Answer:      fmt.Sprintf("%d", a),
			Explanation: fmt.Sprintf("A adição é comutativa, então %d + %d é igual a %d + %d e x é %d.", a, b, b, a, a),
			Facts:       map[string]string{"a": fmt.Sprintf("%d", a), "b": fmt.Sprintf("%d", b), "answer": fmt.Sprintf("%d", a)},
		}
	}
}

// betterBuyProblem asks how many cents per ounce separate the two unit
// prices, which is the quantity a shopper compares.
func betterBuyProblem() generator.Problem {
	sizes := []int{8, 12, 16, 20, 24, 32}
	unitPrices := []int{10, 15, 20, 25, 30, 40}
	i := rand.Intn(len(sizes))
	j := rand.Intn(len(sizes))
	for j == i {
		j = rand.Intn(len(sizes))
	}
	k := rand.Intn(len(unitPrices))
	l := rand.Intn(len(unitPrices))
	for l == k {
		l = rand.Intn(len(unitPrices))
	}
	size1, size2 := sizes[i], sizes[j]
	unit1, unit2 := unitPrices[k], unitPrices[l]
	price1 := moneyCents(size1 * unit1)
	price2 := moneyCents(size2 * unit2)
	diff := unit1 - unit2
	if diff < 0 {
		diff = -diff
	}
	better := "Pacote 1"
	if unit2 < unit1 {
		better = "Pacote 2"
	}
	return generator.Problem{
		Question: fmt.Sprintf("Pacote 1: %d g por %s reais. Pacote 2: %d g por %s reais. Quantos centavos por grama mais barato é a melhor compra? (digite um número)",
			size1, price1, size2, price2),
		Answer: fmt.Sprintf("%d", diff),
		Explanation: fmt.Sprintf("O Pacote 1 custa %s centavos por grama e o Pacote 2 custa %s centavos por grama, então %s é mais barato em %d centavos por grama.",
			moneyCents(unit1), moneyCents(unit2), better, diff),
		Facts: map[string]string{
			"size_1": fmt.Sprintf("%d", size1), "price_1": price1, "unit_1": moneyCents(unit1),
			"size_2": fmt.Sprintf("%d", size2), "price_2": price2, "unit_2": moneyCents(unit2),
			"answer": fmt.Sprintf("%d", diff),
		},
	}
}

// inequalityIntegerProblem counts the integers in a bounded window that
// satisfy the inequality, so the direction and the open or closed endpoint
// both change the answer.
func inequalityIntegerProblem() generator.Problem {
	bound := rand.Intn(7) - 3
	symbols := []string{">", ">=", "<", "<="}
	symbol := symbols[rand.Intn(len(symbols))]
	low, high := -6, 6
	count := 0
	for x := low; x <= high; x++ {
		ok := false
		switch symbol {
		case ">":
			ok = x > bound
		case ">=":
			ok = x >= bound
		case "<":
			ok = x < bound
		case "<=":
			ok = x <= bound
		}
		if ok {
			count++
		}
	}
	strict := symbol == ">" || symbol == "<"
	endpoint := "closed"
	if strict {
		endpoint = "open"
	}
	return generator.Problem{
		Question: fmt.Sprintf("Quantos inteiros de %d a %d inclusive satisfazem \\(x %s %d\\)? (digite um número)",
			low, high, map[string]string{">": ">", ">=": `\ge`, "<": "<", "<=": `\le`}[symbol], bound),
		Answer: fmt.Sprintf("%d", count),
		Explanation: fmt.Sprintf("O gráfico usa um círculo %s em %d e sombreia para a %s. Contando os inteiros de %d a %d que satisfazem a inequação, obtém-se %d.",
			endpoint, bound, map[bool]string{true: "direita", false: "esquerda"}[symbol == ">" || symbol == ">="], low, high, count),
		Facts: map[string]string{
			"bound": fmt.Sprintf("%d", bound), "symbol": symbol, "low": fmt.Sprintf("%d", low),
			"high": fmt.Sprintf("%d", high), "answer": fmt.Sprintf("%d", count),
		},
	}
}
