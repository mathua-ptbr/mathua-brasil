package algebra

import (
	"fmt"
	"math/rand"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
)

// algVerdict is one statement in a count question. The generators in this
// package that used to ask "which of these is true" now ask how many of a
// fixed set are true, so the answer is a number the learner can enter rather
// than an option to recognise.
type algVerdict struct {
	label string
	yes   bool
	note  string
}

const algDraw = 8

// countAlgVerdicts draws a count from 0 to 8, takes that many true statements
// and the rest false, shuffles them, and asks for the count. Drawing the count
// first keeps every value 0..8 reachable; sampling eight from a pool with eight
// of each would make 0 and 8 vanishingly rare.
func countAlgVerdicts(lead string, pool []algVerdict) generator.Problem {
	yes := make([]algVerdict, 0, algDraw)
	no := make([]algVerdict, 0, algDraw)
	for _, v := range pool {
		if v.yes {
			yes = append(yes, v)
		} else {
			no = append(no, v)
		}
	}
	var chosen []algVerdict
	var count int
	question := ""
	for attempt := 0; attempt < 40; attempt++ {
		count = rand.Intn(algDraw + 1)
		if count > len(yes) {
			count = len(yes)
		}
		if algDraw-count > len(no) {
			continue
		}
		rand.Shuffle(len(yes), func(i, j int) { yes[i], yes[j] = yes[j], yes[i] })
		rand.Shuffle(len(no), func(i, j int) { no[i], no[j] = no[j], no[i] })
		chosen = append(append([]algVerdict{}, yes[:count]...), no[:algDraw-count]...)
		rand.Shuffle(len(chosen), func(i, j int) { chosen[i], chosen[j] = chosen[j], chosen[i] })
		var parts []string
		for i, v := range chosen {
			parts = append(parts, fmt.Sprintf("(%c) %s", 'a'+i, v.label))
		}
		question = fmt.Sprintf("%s %s (digite um número)", lead, strings.Join(parts, " "))
		if !strings.Contains(question, fmt.Sprintf("%d", count)) {
			break
		}
	}
	var notes []string
	for _, v := range chosen {
		verdict := "falso"
		if v.yes {
			verdict = "verdadeiro"
		}
		notes = append(notes, fmt.Sprintf("%s: %s, %s", v.label, verdict, v.note))
	}
	return generator.Problem{
		Question:    question,
		Answer:      fmt.Sprintf("%d", count),
		Explanation: fmt.Sprintf("Exatamente %d das %d afirmações são verdadeiras. %s", count, algDraw, strings.Join(notes, "; ")),
		Facts:       map[string]string{"count": fmt.Sprintf("%d", count)},
	}
}

func inductionProblem() generator.Problem {
	pool := []algVerdict{
		{"Um caso base mais um passo de indução provam a afirmação para todo inteiro a partir do caso base.", true, "o caso base inicia a corrente e o passo a leva adiante"},
		{"O passo de indução assume a afirmação para n e a prova para n + 1.", true, "o passo é um condicional de um degrau para o próximo"},
		{"O caso base é o ponto de partida da corrente.", true, "sem ele, nenhuma instância é alcançada"},
		{"Se o caso base falha, a prova não estabelece a afirmação.", true, "a corrente nunca começa"},
		{"A indução forte pode assumir a afirmação para todo valor abaixo de n.", true, "a hipótese mais forte é equivalente à indução comum"},
		{"A boa ordenação e a indução são princípios equivalentes nos números naturais.", true, "cada um pode provar o outro"},
		{"Se P(1) vale e P(n) implica P(n + 1) para todo n, então P(5) vale.", true, "aplique o passo quatro vezes"},
		{"Uma prova por indução deve estabelecer o passo para um n arbitrário, não para um valor escolhido.", true, "uma única instância não leva a corrente adiante"},
		{"Uma prova por indução não precisa de caso base.", false, "sem um caso base, a corrente não tem ponto de partida"},
		{"O passo de indução prova P(n) a partir de P(n + 1).", false, "a direção é de n para n + 1"},
		{"Verificar um n muito grande prova a afirmação para todos os n.", false, "uma instância não diz nada sobre as outras"},
		{"O caso base sozinho prova a afirmação para todo n.", false, "o passo é o que a leva adiante"},
		{"A indução se aplica diretamente aos números reais em sua ordem usual.", false, "ela precisa de um sucessor discreto ou de uma boa ordenação"},
		{"A indução forte precisa de infinitos casos base.", false, "um caso base mais o passo forte é suficiente"},
		{"Um caso base válido prova a afirmação mesmo se o passo de indução for inválido.", false, "o passo é necessário para alcançar valores posteriores"},
		{"A indução pode ser usada para refutar uma afirmação sobre todos os números naturais.", false, "ela prova afirmações universalmente quantificadas, não as refuta"},
	}
	return countAlgVerdicts("Quantas dessas afirmações sobre indução matemática são verdadeiras?", pool)
}

func conicClassifyProblem() generator.Problem {
	targets := []string{"circle", "ellipse", "parabola", "hyperbola"}
	target := targets[rand.Intn(len(targets))]
	makeEquation := func(class string) string {
		switch class {
		case "circle":
			r := rand.Intn(7) + 2
			return fmt.Sprintf("x^2 + y^2 = %d", r*r)
		case "ellipse":
			p := rand.Intn(7) + 2
			q := rand.Intn(7) + 2
			for q == p {
				q = rand.Intn(7) + 2
			}
			return fmt.Sprintf("x^2/%d + y^2/%d = 1", p*p, q*q)
		case "parabola":
			a := rand.Intn(3) + 1
			if rand.Intn(2) == 0 {
				a = -a
			}
			b := rand.Intn(7) - 3
			c := rand.Intn(11) - 5
			return "y = " + formatPoly(polyTerm{a, 2}, polyTerm{b, 1}, polyTerm{c, 0})
		default:
			p := rand.Intn(7) + 2
			q := rand.Intn(7) + 2
			return fmt.Sprintf("x^2/%d - y^2/%d = 1", p*p, q*q)
		}
	}
	pool := make([]algVerdict, 0, 16)
	for i := 0; i < algDraw; i++ {
		pool = append(pool, algVerdict{makeEquation(target), true, fmt.Sprintf("esta equação tem a forma de uma %s", target)})
	}
	for i := 0; i < algDraw; i++ {
		other := targets[rand.Intn(len(targets))]
		for other == target {
			other = targets[rand.Intn(len(targets))]
		}
		pool = append(pool, algVerdict{makeEquation(other), false, fmt.Sprintf("esta equação tem a forma de uma %s", other)})
	}
	targetPT := map[string]string{"circle": "uma circunferência", "ellipse": "uma elipse", "hyperbola": "uma hipérbole", "parabola": "uma parábola"}[target]
	if targetPT == "" {
		targetPT = target
	}
	return countAlgVerdicts(fmt.Sprintf("Quantas dessas equações representam %s?", targetPT), pool)
}
