package realanalysis

import (
	"fmt"
	"math/rand"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
)

// raVerdict is one candidate in a counting question. The generator draws a
// fixed number of candidates and asks how many satisfy the condition, so a
// learner has to decide every case instead of recognising one option.
type raVerdict struct {
	label string
	yes   bool
	note  string
}

const raDraw = 8

// countRAVerdicts draws the answer first, then selects that many true cases
// and the rest false ones. Drawing first keeps the whole range 0..8 in play;
// sampling the pool directly makes the extreme counts vanishingly rare.
func countRAVerdicts(lead string, pool []raVerdict) generator.Problem {
	var yes, no []raVerdict
	for _, v := range pool {
		if v.yes {
			yes = append(yes, v)
		} else {
			no = append(no, v)
		}
	}

	count := rand.Intn(raDraw + 1)
	if count > len(yes) {
		count = len(yes)
	}
	if raDraw-count > len(no) {
		count = raDraw - len(no)
	}

	rand.Shuffle(len(yes), func(i, j int) { yes[i], yes[j] = yes[j], yes[i] })
	rand.Shuffle(len(no), func(i, j int) { no[i], no[j] = no[j], no[i] })

	chosen := append([]raVerdict{}, yes[:count]...)
	chosen = append(chosen, no[:raDraw-count]...)
	rand.Shuffle(len(chosen), func(i, j int) { chosen[i], chosen[j] = chosen[j], chosen[i] })

	parts := make([]string, len(chosen))
	notes := make([]string, len(chosen))
	for i, v := range chosen {
		parts[i] = fmt.Sprintf("(%c) %s", 'a'+i, v.label)
		verdict := "não"
		if v.yes {
			verdict = "sim"
		}
		notes[i] = fmt.Sprintf("%s: %s, %s", v.label, verdict, v.note)
	}

	return generator.Problem{
		Question:    fmt.Sprintf("%s %s (digite um número)", lead, strings.Join(parts, " ")),
		Answer:      fmt.Sprintf("%d", count),
		Explanation: fmt.Sprintf("Exatamente %d dos %d itens satisfazem a condição. %s", count, raDraw, strings.Join(notes, " ")),
		Facts:       map[string]string{"count": fmt.Sprintf("%d", count)},
	}
}

func countableProblem() generator.Problem {
	return countRAVerdicts("Quantos desses conjuntos são enumeráveis?", []raVerdict{
		{label: "N", yes: true, note: "os números naturais são a enumeração modelo"},
		{label: "Z", yes: true, note: "liste o zero, depois cada par positivo e negativo"},
		{label: "Q", yes: true, note: "os racionais são pares de inteiros até uma enumeração diagonal"},
		{label: "Q intersecção [0, 1]", yes: true, note: "um subconjunto de um conjunto enumerável é enumerável"},
		{label: "os números algébricos", yes: true, note: "enumeráveis polinômios de coeficientes inteiros, finitas raízes cada"},
		{label: "Z x Z", yes: true, note: "um produto enumerável de conjuntos enumeráveis é enumerável"},
		{label: "{1, 2, 3}", yes: true, note: "um conjunto finito é enumerável"},
		{label: "Q união {sqrt 2}", yes: true, note: "um conjunto enumerável mais um ponto permanece enumerável"},
		{label: "R", yes: false, note: "os reais são não enumeráveis pelo argumento diagonal de Cantor"},
		{label: "[0, 1]", yes: false, note: "um intervalo de comprimento positivo é não enumerável"},
		{label: "os números irracionais", yes: false, note: "se fossem enumeráveis, R seria uma união de dois conjuntos enumeráveis"},
		{label: "o conjunto de Cantor", yes: false, note: "está em bijeção com o conjunto das partes de N"},
		{label: "o conjunto das partes de N", yes: false, note: "o teorema de Cantor fornece uma cardinalidade estritamente maior"},
		{label: "os números transcendentes", yes: false, note: "os números algébricos são enumeráveis, então o complementar não é"},
		{label: "(0, 1)", yes: false, note: "tem a cardinalidade de R"},
		{label: "R menos Z", yes: false, note: "remover um conjunto enumerável de R deixa um conjunto não enumerável"},
	})
}

func openClosedProblem() generator.Problem {
	a := 1 + rand.Intn(5)
	b := a + 2 + rand.Intn(6)
	c := b + 2
	d := c + 2

	kind := "open"
	if rand.Intn(2) == 1 {
		kind = "closed"
	}

	pool := []raVerdict{
		{label: fmt.Sprintf("(%d, %d)", a, b), yes: kind == "open", note: "um intervalo aberto é aberto e seus extremos são pontos de acumulação fora dele"},
		{label: fmt.Sprintf("(%d, inf)", a), yes: kind == "open", note: "uma semirreta aberta é aberta e ilimitada, logo não é fechada"},
		{label: fmt.Sprintf("(-inf, %d)", b), yes: kind == "open", note: "uma semirreta aberta é aberta e ilimitada, logo não é fechada"},
		{label: fmt.Sprintf("R menos {%d}", a), yes: kind == "open", note: "o complementar é um conjunto unitário, que é fechado"},
		{label: fmt.Sprintf("(%d, %d) união (%d, %d)", a, b, c, d), yes: kind == "open", note: "uma união de intervalos abertos é aberta e não contém os pontos de acumulação"},
		{label: fmt.Sprintf("(-inf, %d) união (%d, inf)", a, b), yes: kind == "open", note: "o complementar é o intervalo fechado [a, b]"},
		{label: fmt.Sprintf("[%d, %d]", a, b), yes: kind == "closed", note: "um intervalo fechado contém seus extremos e é limitado"},
		{label: fmt.Sprintf("[%d, inf)", a), yes: kind == "closed", note: "uma semirreta fechada é fechada e ilimitada, logo não é aberta"},
		{label: fmt.Sprintf("{%d, %d}", a, b), yes: kind == "closed", note: "conjuntos finitos em um espaço métrico são fechados"},
		{label: fmt.Sprintf("[%d, %d] união [%d, %d]", a, b, c, d), yes: kind == "closed", note: "uma união finita de conjuntos fechados é fechada"},
		{label: "Z", yes: kind == "closed", note: "Z não tem pontos de acumulação finitos em R, logo é fechado e não é aberto"},
		{label: "{1/n} união {0}", yes: kind == "closed", note: "o único ponto de acumulação é o zero, que o conjunto contém"},
		{label: "R", yes: true, note: "R é aberto e fechado ao mesmo tempo"},
		{label: "o conjunto vazio", yes: true, note: "o conjunto vazio é aberto e fechado ao mesmo tempo"},
		{label: fmt.Sprintf("(%d, %d]", a, b), yes: false, note: "contém a sem nenhuma bola aberta contida nele e omite o ponto de acumulação b"},
		{label: fmt.Sprintf("[%d, %d)", a, b), yes: false, note: "contém o extremo a sem nenhuma bola aberta contida nele e omite o ponto de acumulação b"},
		{label: "Q", yes: false, note: "Q tem interior vazio, logo não é aberto, e seu fecho é R, logo não é fechado"},
		{label: "os números irracionais", yes: false, note: "o complementar Q é denso e o conjunto tem interior vazio"},
	}

	return countRAVerdicts(fmt.Sprintf("Quantos destes subconjuntos de R são %s?", kind), pool)
}

func uniformProblem() generator.Problem {
	return countRAVerdicts("Quantas destas funções são uniformemente contínuas no domínio indicado?", []raVerdict{
		{label: "x em R", yes: true, note: "uma função linear tem delta igual a épsilon"},
		{label: "sen x em R", yes: true, note: "a derivada é limitada por um"},
		{label: "cos x em R", yes: true, note: "a derivada é limitada por um"},
		{label: "arctan x em R", yes: true, note: "a derivada 1/(1+x^2) é limitada por um"},
		{label: "x/(1+x^2) em R", yes: true, note: "a derivada é limitada em toda a reta"},
		{label: "e^(-x^2) em R", yes: true, note: "a função é contínua e tende a zero em ambas as extremidades"},
		{label: "sqrt(x) em [0, 1]", yes: true, note: "uma função contínua em um intervalo compacto é uniformemente contínua"},
		{label: "1/(1+x^2) em R", yes: true, note: "a derivada é limitada em toda a reta"},
		{label: "x^2 em R", yes: false, note: "o mesmo delta não pode servir para pontos arbitrariamente distantes"},
		{label: "1/x em (0, 1)", yes: false, note: "a função explode perto de zero"},
		{label: "sin(1/x) em (0, 1)", yes: false, note: "a oscilação perto de zero inviabiliza qualquer delta único"},
		{label: "e^x em R", yes: false, note: "a derivada é ilimitada"},
		{label: "ln x em (0, 1)", yes: false, note: "a função tende a menos infinito em zero"},
		{label: "x sin x em R", yes: false, note: "a derivada é ilimitada"},
		{label: "tan x em (-pi/2, pi/2)", yes: false, note: "a função explode em ambas as extremidades"},
		{label: "1/(x-1) em (1, inf)", yes: false, note: "a função explode na extremidade ausente um"},
	})
}

func absoluteProblem() generator.Problem {
	return countRAVerdicts("Quantas dessas séries convergem absolutamente?", []raVerdict{
		{label: "soma 1/n^2", yes: true, note: "uma p-série com p maior que um converge"},
		{label: "soma (-1)^n/n^2", yes: true, note: "a série dos valores absolutos é soma 1/n^2"},
		{label: "soma 1/2^n", yes: true, note: "uma série geométrica com razão menor que um"},
		{label: "soma (-1)^n/2^n", yes: true, note: "a série dos valores absolutos é geométrica com razão um meio"},
		{label: "soma 1/n^3", yes: true, note: "uma p-série com p maior que um converge"},
		{label: "soma (-1)^n/(n^2+1)", yes: true, note: "a série em valor absoluto é comparável a soma 1/n^2"},
		{label: "soma 1/(n^2+n)", yes: true, note: "ela é limitada por soma 1/n^2"},
		{label: "soma (-1)^n/n!", yes: true, note: "a série fatorial converge absolutamente"},
		{label: "soma 1/n", yes: false, note: "a série harmônica diverge"},
		{label: "soma (-1)^n/n", yes: false, note: "ela converge condicionalmente, não absolutamente"},
		{label: "soma 1/sqrt(n)", yes: false, note: "uma p-série com p no máximo um diverge"},
		{label: "soma (-1)^n/sqrt(n)", yes: false, note: "a série em valor absoluto é soma 1/sqrt(n), que diverge"},
		{label: "soma 1/(n+1)", yes: false, note: "ela é a série harmônica deslocada"},
		{label: "soma (-1)^n/(n+1)", yes: false, note: "ela converge condicionalmente, não absolutamente"},
		{label: "soma 1/(n ln n)", yes: false, note: "o teste da integral fornece divergência"},
		{label: "soma (-1)^n/ln n", yes: false, note: "os termos nem sequer tendem a zero, então a série diverge"},
	})
}

func uncountableProblem() generator.Problem {
	return countRAVerdicts("Quantos desses conjuntos são não enumeráveis?", []raVerdict{
		{label: "R", yes: true, note: "o argumento diagonal de Cantor se aplica a toda a reta"},
		{label: "(0, 1)", yes: true, note: "um intervalo aberto está em bijeção com toda a reta"},
		{label: "[0, 1]", yes: true, note: "um intervalo fechado tem a cardinalidade do contínuo"},
		{label: "os números irracionais", yes: true, note: "os racionais são enumeráveis e os reais não"},
		{label: "o conjunto de Cantor", yes: true, note: "ele está em bijeção com o conjunto das partes dos naturais"},
		{label: "o conjunto das partes de N", yes: true, note: "sua cardinalidade é estritamente maior que a de N"},
		{label: "os números transcendentes", yes: true, note: "os números algébricos são enumeráveis"},
		{label: "R x R", yes: true, note: "o plano tem a mesma cardinalidade que a reta"},
		{label: "N", yes: false, note: "os naturais podem ser listados por definição"},
		{label: "Z", yes: false, note: "os inteiros podem ser listados como 0, 1, -1, 2, -2, ..."},
		{label: "Q", yes: false, note: "os racionais formam um conjunto enumerável"},
		{label: "os números algébricos", yes: false, note: "há uma quantidade enumerável de polinômios com coeficientes racionais"},
		{label: "Q intersecção [0, 1]", yes: false, note: "um subconjunto de um conjunto enumerável é enumerável"},
		{label: "Z x Z", yes: false, note: "um produto enumerável de conjuntos enumeráveis é enumerável"},
		{label: "{1, 2, 3}", yes: false, note: "um conjunto finito é enumerável"},
		{label: "Q união {sqrt 2}", yes: false, note: "adicionar um ponto a um conjunto enumerável mantém-no enumerável"},
	})
}

func densityProblem() generator.Problem {
	return countRAVerdicts("Quantos desses conjuntos são densos em R?", []raVerdict{
		{label: "Q", yes: true, note: "todo intervalo aberto contém um racional"},
		{label: "os números irracionais", yes: true, note: "todo intervalo aberto contém um irracional"},
		{label: "R", yes: true, note: "a reta toda intersecta todo intervalo aberto"},
		{label: "os racionais diádicos", yes: true, note: "pontos de grade com denominador potência de dois caem em todo intervalo"},
		{label: "os decimais finitos", yes: true, note: "eles contêm os racionais diádicos"},
		{label: "Q menos {0}", yes: true, note: "remover um ponto deixa um conjunto denso"},
		{label: "os números algébricos", yes: true, note: "eles contêm os racionais"},
		{label: "Q + sqrt 2", yes: true, note: "uma translação de um conjunto denso permanece densa"},
		{label: "Z", yes: false, note: "o intervalo (0, 1) não contém nenhum inteiro"},
		{label: "N", yes: false, note: "o intervalo (0, 1) não contém nenhum número natural"},
		{label: "{0, 1, 2}", yes: false, note: "um conjunto finito deixa de fora a maioria dos intervalos abertos"},
		{label: "(0, 1)", yes: false, note: "ele deixa de fora o intervalo (2, 3)"},
		{label: "{1/n : n >= 1}", yes: false, note: "ele deixa de fora o intervalo (2, 3)"},
		{label: "o conjunto de Cantor", yes: false, note: "ele deixa de fora o terço médio de todo intervalo removido"},
		{label: "[0, 1]", yes: false, note: "ele deixa de fora o intervalo (2, 3)"},
		{label: "Q intersecção [0, 1]", yes: false, note: "seu fecho é [0, 1], não a reta toda"},
	})
}

func cauchyProblem() generator.Problem {
	return countRAVerdicts("Quantas dessas sequências são de Cauchy?", []raVerdict{
		{label: "a sequência constante 1", yes: true, note: "todos os termos são iguais"},
		{label: "1/n", yes: true, note: "ela converge para zero"},
		{label: "1/2^n", yes: true, note: "ela converge para zero"},
		{label: "(-1)^n/n", yes: true, note: "ela converge para zero"},
		{label: "as somas parciais de 1/k^2", yes: true, note: "a série converge, então suas somas parciais formam uma sequência de Cauchy"},
		{label: "1/n^2", yes: true, note: "ela converge para zero"},
		{label: "(n+1)/n", yes: true, note: "ela converge para um"},
		{label: "sin(n)/n", yes: true, note: "ela é espremida entre -1/n e 1/n"},
		{label: "(-1)^n", yes: false, note: "termos sucessivos permanecem a duas unidades de distância"},
		{label: "n", yes: false, note: "os termos crescem sem limite"},
		{label: "ln n", yes: false, note: "os termos crescem sem limite"},
		{label: "as somas parciais de 1/k", yes: false, note: "a série harmônica diverge"},
		{label: "sin n", yes: false, note: "ela não tem limite, então não é de Cauchy"},
		{label: "n^2", yes: false, note: "os termos crescem sem limite"},
		{label: "(-1)^n n", yes: false, note: "termos sucessivos estão distantes entre si"},
		{label: "2^n", yes: false, note: "os termos crescem sem limite"},
	})
}

func continuityProblem() generator.Problem {
	return countRAVerdicts("Quantas dessas funções são contínuas em x = 0?", []raVerdict{
		{label: "x", yes: true, note: "um polinômio é contínuo em toda parte"},
		{label: "x^2", yes: true, note: "um polinômio é contínuo em toda parte"},
		{label: "sin x", yes: true, note: "a função seno é contínua em toda parte"},
		{label: "cos x", yes: true, note: "a função cosseno é contínua em toda parte"},
		{label: "e^x", yes: true, note: "a exponencial é contínua em toda parte"},
		{label: "|x|", yes: true, note: "os dois limites laterais são ambos iguais a zero"},
		{label: "x sin(1/x), com f(0) = 0", yes: true, note: "a função é espremida por |x|"},
		{label: "1/(1+x^2)", yes: true, note: "o denominador é diferente de zero em zero"},
		{label: "1/x", yes: false, note: "a função é ilimitada perto de zero"},
		{label: "floor x", yes: false, note: "o limite à esquerda é -1 enquanto o limite à direita é 0"},
		{label: "sign x, com sign(0) = 0", yes: false, note: "o limite à esquerda é -1 e o limite à direita é 1"},
		{label: "sin(1/x), com f(0) = 0", yes: false, note: "a função oscila perto de zero"},
		{label: "|x|/x, com f(0) = 0", yes: false, note: "o limite à esquerda é -1 e o limite à direita é 1"},
		{label: "1/x^2", yes: false, note: "a função é ilimitada perto de zero"},
		{label: "cos(1/x), com f(0) = 0", yes: false, note: "a função oscila perto de zero"},
		{label: "a função escada com f(0) = 1", yes: false, note: "o limite à esquerda é 0 enquanto o valor é 1"},
	})
}

func nestedIntervalsProblem() generator.Problem {
	return countRAVerdicts("Quantas dessas famílias encaixadas de intervalos têm interseção não vazia?", []raVerdict{
		{label: "I_n = [0, 1/n], n >= 1", yes: true, note: "a interseção é {0}"},
		{label: "I_n = [-1/n, 1/n], n >= 1", yes: true, note: "a interseção é {0}"},
		{label: "I_n = [0, 1 + 1/n], n >= 1", yes: true, note: "a interseção é [0, 1]"},
		{label: "I_n = [-1, 1/n], n >= 1", yes: true, note: "a interseção é [-1, 0]"},
		{label: "I_n = [0, 1], n >= 1", yes: true, note: "todo intervalo é [0, 1]"},
		{label: "I_n = [-1/n, 1 + 1/n], n >= 1", yes: true, note: "a interseção é [0, 1]"},
		{label: "I_n = [0, 1 - 1/n], n >= 1", yes: true, note: "a interseção é {0}"},
		{label: "I_n = [-1 - 1/n, 1/n], n >= 1", yes: true, note: "a interseção é [-1, 0]"},
		{label: "I_n = (0, 1/n), n >= 1", yes: false, note: "nenhum número positivo é menor que todo 1/n"},
		{label: "I_n = (0, 1/n], n >= 1", yes: false, note: "zero é excluído de todo intervalo"},
		{label: "I_n = [1/n, 1/n + 1/n^2], n >= 1", yes: false, note: "os intervalos encolhem em direção a zero, que eles não contêm"},
		{label: "I_n = [n, n + 1], n >= 1", yes: false, note: "os intervalos se afastam para o infinito"},
		{label: "I_n = [1/n, 1/(n-1)], n >= 2", yes: false, note: "os intervalos encolhem em direção a zero, que eles não contêm"},
		{label: "I_n = (1/n, 1/n + 1/n^2), n >= 1", yes: false, note: "os intervalos encolhem em direção a zero, que eles não contêm"},
		{label: "I_n = [n, infinito), n >= 1", yes: false, note: "os intervalos se afastam para o infinito"},
		{label: "I_n = [1/n, 1), n >= 1", yes: false, note: "nenhum número positivo é menor que todo 1/n"},
	})
}

func subsequenceProblem() generator.Problem {
	return countRAVerdicts("Para a sequência a_n = 1/n, quantas destas são subsequências?", []raVerdict{
		{label: "a_1, a_2, a_3, ...", yes: true, note: "esta é a própria sequência"},
		{label: "a_2, a_4, a_6, ...", yes: true, note: "os índices são estritamente crescentes"},
		{label: "a_1, a_3, a_5, ...", yes: true, note: "os índices são estritamente crescentes"},
		{label: "a_2, a_3, a_4, ...", yes: true, note: "o primeiro termo é omitido"},
		{label: "a_1, a_4, a_9, ...", yes: true, note: "os índices são os quadrados"},
		{label: "a_2, a_3, a_5, a_7, ...", yes: true, note: "os índices são os primos"},
		{label: "a_1, a_2, a_4, a_8, ...", yes: true, note: "os índices são as potências de dois"},
		{label: "a_3, a_4, a_5, ...", yes: true, note: "os dois primeiros termos são omitidos"},
		{label: "0, a_1, a_2, ...", yes: false, note: "zero não é um termo da sequência"},
		{label: "a_1, a_1, a_2, ...", yes: false, note: "o índice 1 é repetido"},
		{label: "a_2, a_1, a_3, ...", yes: false, note: "os índices não são crescentes"},
		{label: "2, a_1, a_2, ...", yes: false, note: "dois não é um termo da sequência"},
		{label: "a_1, a_3, a_2, a_4, ...", yes: false, note: "os índices não são crescentes"},
		{label: "a_1, a_2, a_2, a_3, ...", yes: false, note: "um termo é repetido"},
		{label: "a_1, a_2, a_4, a_3, ...", yes: false, note: "os índices não são crescentes"},
		{label: "a_1, a_2, a_3, ..., 0", yes: false, note: "zero é o limite, não um termo"},
	})
}

func completeProblem() generator.Problem {
	return countRAVerdicts("Quantos desses espaços são completos com a métrica indicada?", []raVerdict{
		{label: "R com a métrica usual", yes: true, note: "toda sequência de Cauchy de reais converge"},
		{label: "C com a métrica usual", yes: true, note: "o plano complexo é completo"},
		{label: "R^2 com a métrica euclidiana", yes: true, note: "o espaço euclidiano de dimensão finita é completo"},
		{label: "[0, 1] com a métrica usual", yes: true, note: "um intervalo fechado e limitado é completo"},
		{label: "Z com a métrica usual", yes: true, note: "um subconjunto fechado de um espaço completo é completo"},
		{label: "o conjunto de Cantor com a métrica usual", yes: true, note: "ele é fechado em R"},
		{label: "um conjunto finito com a métrica discreta", yes: true, note: "toda sequência de Cauchy é eventualmente constante"},
		{label: "[0, 1] união [2, 3] com a métrica usual", yes: true, note: "uma união finita de conjuntos fechados é fechada"},
		{label: "Q com a métrica usual", yes: false, note: "uma sequência de racionais pode convergir para um irracional"},
		{label: "(0, 1) com a métrica usual", yes: false, note: "a sequência 1/n não tem limite no espaço"},
		{label: "os irracionais com a métrica usual", yes: false, note: "uma sequência de irracionais pode convergir para um racional"},
		{label: "R menos {0} com a métrica usual", yes: false, note: "a sequência 1/n não tem limite no espaço"},
		{label: "[0, 1) com a métrica usual", yes: false, note: "a sequência 1 - 1/n não tem limite no espaço"},
		{label: "Q intersecção [0, 1] com a métrica usual", yes: false, note: "ele não é fechado em R"},
		{label: "(0, infinito) com a métrica usual", yes: false, note: "a sequência 1/n não tem limite no espaço"},
		{label: "{1/n : n >= 1} com a métrica usual", yes: false, note: "a sequência é de Cauchy, mas seu limite zero está faltando"},
	})
}

func metricConvergenceProblem() generator.Problem {
	return countRAVerdicts("Na métrica discreta, quantas dessas sequências convergem?", []raVerdict{
		{label: "1, 1, 1, 1, ...", yes: true, note: "uma sequência constante converge"},
		{label: "0, 0, 0, 0, ...", yes: true, note: "uma sequência constante converge"},
		{label: "2, 2, 2, 2, ...", yes: true, note: "uma sequência constante converge"},
		{label: "3, 3, 3, 3, ...", yes: true, note: "uma sequência constante converge"},
		{label: "1, 2, 2, 2, ...", yes: true, note: "a sequência é eventualmente constante"},
		{label: "0, 0, 1, 1, ...", yes: true, note: "a sequência é eventualmente constante"},
		{label: "2, 2, 1, 1, ...", yes: true, note: "a sequência é eventualmente constante"},
		{label: "3, 3, 3, 1, ...", yes: true, note: "a sequência é eventualmente constante"},
		{label: "1/n", yes: false, note: "os termos nunca se tornam constantes"},
		{label: "(-1)^n", yes: false, note: "os termos continuam mudando"},
		{label: "n", yes: false, note: "os termos nunca se tornam constantes"},
		{label: "sin n", yes: false, note: "os termos continuam mudando"},
		{label: "0, 1, 0, 1, ...", yes: false, note: "os termos continuam mudando"},
		{label: "1, 1/2, 1/3, ...", yes: false, note: "os termos nunca se tornam constantes"},
		{label: "n mod 2", yes: false, note: "os termos continuam mudando"},
		{label: "2, 1, 1/2, 1/3, ...", yes: false, note: "os termos nunca se tornam constantes"},
	})
}

func sequentialProblem() generator.Problem {
	return countRAVerdicts("Quantas dessas funções têm limite em x = 0?", []raVerdict{
		{label: "f(x) = x^2", yes: true, note: "um polinômio é contínuo em 0"},
		{label: "f(x) = sin x", yes: true, note: "a função seno é contínua em 0"},
		{label: "f(x) = cos x", yes: true, note: "a função cosseno é contínua em 0"},
		{label: "f(x) = e^x", yes: true, note: "a função exponencial é contínua em 0"},
		{label: "f(x) = |x|", yes: true, note: "o valor absoluto é contínuo em 0"},
		{label: "f(x) = x sen(1/x) para x diferente de 0", yes: true, note: "o teorema do confronto dá limite 0"},
		{label: "f(x) = (e^x - 1)/x para x diferente de 0", yes: true, note: "o limite é 1"},
		{label: "f(x) = sqrt(|x|)", yes: true, note: "o limite é 0"},
		{label: "f(x) = 1/x para x diferente de 0", yes: false, note: "os valores escapam para o infinito perto de 0"},
		{label: "f(x) = sen(1/x) para x diferente de 0", yes: false, note: "os valores oscilam entre -1 e 1"},
		{label: "f(x) = cos(1/x) para x diferente de 0", yes: false, note: "os valores oscilam entre -1 e 1"},
		{label: "f(x) = sinal x", yes: false, note: "os limites laterais esquerdo e direito diferem"},
		{label: "f(x) = piso x", yes: false, note: "os limites laterais esquerdo e direito diferem"},
		{label: "f(x) = |x|/x para x diferente de 0", yes: false, note: "os limites laterais esquerdo e direito diferem"},
		{label: "f(x) = 1/x^2 para x diferente de 0", yes: false, note: "os valores escapam para o infinito perto de 0"},
		{label: "f(x) = 0 para x < 0 e 1 para x >= 0", yes: false, note: "os limites laterais esquerdo e direito diferem"},
	})
}

func ivtProblem() generator.Problem {
	return countRAVerdicts("Para quantas dessas o teorema do valor intermediário garante um zero a partir dos sinais nos extremos?", []raVerdict{
		{label: "f(x) = x^2 - 4 em [0, 3]", yes: true, note: "f(0) = -4 e f(3) = 5 têm sinais opostos"},
		{label: "f(x) = x^3 - 2 em [0, 2]", yes: true, note: "f(0) = -2 e f(2) = 6 têm sinais opostos"},
		{label: "f(x) = e^x - 2 em [0, 1]", yes: true, note: "f(0) = -1 e f(1) = e - 2 têm sinais opostos"},
		{label: "f(x) = cos x em [0, 3]", yes: true, note: "cos 0 = 1 e cos 3 é negativo"},
		{label: "f(x) = sin x em [1, 4]", yes: true, note: "sin 1 é positivo e sin 4 é negativo"},
		{label: "f(x) = ln x em [1/2, 2]", yes: true, note: "ln(1/2) é negativo e ln 2 é positivo"},
		{label: "f(x) = x^5 + x - 1 em [0, 1]", yes: true, note: "f(0) = -1 e f(1) = 1 têm sinais opostos"},
		{label: "f(x) = x^3 - 3x + 1 em [0, 1]", yes: true, note: "f(0) = 1 e f(1) = -1 têm sinais opostos"},
		{label: "f(x) = x^2 + 1 em [-1, 1]", yes: false, note: "ambos os valores nos extremos são positivos"},
		{label: "f(x) = e^x em [0, 1]", yes: false, note: "ambos os valores nos extremos são positivos"},
		{label: "f(x) = 1/x em [-1, 1]", yes: false, note: "a função não é contínua no intervalo"},
		{label: "f(x) = x^2 - 4 em [2, 3]", yes: false, note: "ambos os valores nos extremos são positivos"},
		{label: "f(x) = sin x em [0, 1]", yes: false, note: "ambos os valores nos extremos são positivos"},
		{label: "f(x) = |x| em [-1, 1]", yes: false, note: "ambos os valores nos extremos são positivos"},
		{label: "f(x) = floor x em [0, 1]", yes: false, note: "a função não é contínua no intervalo"},
		{label: "f(x) = x^2 em [-1, 1]", yes: false, note: "ambos os valores nos extremos são positivos"},
	})
}

func evtProblem() generator.Problem {
	return countRAVerdicts("Quantas dessas funções atingem tanto um máximo quanto um mínimo no domínio indicado?", []raVerdict{
		{label: "f(x) = x^2 em [0, 1]", yes: true, note: "uma função contínua em um intervalo compacto atinge seus extremos"},
		{label: "f(x) = sin x em [0, pi]", yes: true, note: "uma função contínua em um intervalo compacto atinge seus extremos"},
		{label: "f(x) = e^x em [0, 1]", yes: true, note: "uma função contínua em um intervalo compacto atinge seus extremos"},
		{label: "f(x) = |x| em [-1, 1]", yes: true, note: "uma função contínua em um intervalo compacto atinge seus extremos"},
		{label: "f(x) = x^3 - x em [-1, 1]", yes: true, note: "uma função contínua em um intervalo compacto atinge seus extremos"},
		{label: "f(x) = cos x em [0, 2]", yes: true, note: "uma função contínua em um intervalo compacto atinge seus extremos"},
		{label: "f(x) = 1/(1 + x^2) em [0, 2]", yes: true, note: "uma função contínua em um intervalo compacto atinge seus extremos"},
		{label: "f(x) = x em [0, 1]", yes: true, note: "uma função contínua em um intervalo compacto atinge seus extremos"},
		{label: "f(x) = x em (0, 1)", yes: false, note: "os valores nos extremos são aproximados, mas nunca atingidos"},
		{label: "f(x) = 1/x em (0, 1]", yes: false, note: "a função é ilimitada superiormente"},
		{label: "f(x) = x^2 em R", yes: false, note: "a função é ilimitada superiormente"},
		{label: "f(x) = e^x em R", yes: false, note: "a função é ilimitada superiormente"},
		{label: "f(x) = sin x em (0, pi)", yes: false, note: "o máximo é aproximado mas nunca atingido"},
		{label: "f(x) = 1/(1 + x^2) em R", yes: false, note: "o mínimo é aproximado mas nunca atingido"},
		{label: "f(x) = tan x em (-pi/2, pi/2)", yes: false, note: "a função é ilimitada"},
		{label: "f(x) = ln x em (0, 1]", yes: false, note: "a função é ilimitada inferiormente"},
	})
}

func closureProblem() generator.Problem {
	return countRAVerdicts("Quantos desses conjuntos têm fecho igual a [0, 1]?", []raVerdict{
		{label: "(0, 1)", yes: true, note: "os extremos são pontos de acumulação"},
		{label: "[0, 1)", yes: true, note: "o extremo ausente 1 é um ponto de acumulação"},
		{label: "(0, 1]", yes: true, note: "o extremo ausente 0 é um ponto de acumulação"},
		{label: "Q intersecção [0, 1]", yes: true, note: "os racionais são densos no intervalo"},
		{label: "os irracionais intersectam [0, 1]", yes: true, note: "os irracionais são densos no intervalo"},
		{label: "[0, 1] menos {1/2}", yes: true, note: "o ponto removido ainda é um ponto de acumulação"},
		{label: "os racionais diádicos em [0, 1]", yes: true, note: "os racionais diádicos são densos no intervalo"},
		{label: "(0, 1) união {0, 1}", yes: true, note: "o conjunto já contém ambos os extremos"},
		{label: "{1/n : n >= 1}", yes: false, note: "o fecho também contém 0"},
		{label: "Z", yes: false, note: "o fecho é o próprio Z"},
		{label: "{0}", yes: false, note: "o fecho é {0}"},
		{label: "(0, 1) união (2, 3)", yes: false, note: "o fecho também contém 1 e 2"},
		{label: "[0, 1] união {2}", yes: false, note: "o fecho contém 2"},
		{label: "o conjunto de Cantor", yes: false, note: "o fecho é o próprio conjunto de Cantor"},
		{label: "(0, 1/2)", yes: false, note: "o fecho é [0, 1/2]"},
		{label: "[0, 1) união {2}", yes: false, note: "o fecho contém 2"},
	})
}

func completenessProblem() generator.Problem {
	return countRAVerdicts("Quantos desses subconjuntos de R têm supremo em R?", []raVerdict{
		{label: "(0, 1)", yes: true, note: "limitada superiormente, então a completude garante um supremo"},
		{label: "[0, 1]", yes: true, note: "limitada superiormente, então a completude garante um supremo"},
		{label: "{1/n : n >= 1}", yes: true, note: "limitada superiormente, então a completude garante um supremo"},
		{label: "Q intersecção [0, 1]", yes: true, note: "limitada superiormente, então a completude garante um supremo"},
		{label: "{x : x^2 < 2}", yes: true, note: "limitada superiormente, então a completude garante um supremo"},
		{label: "(0, 1) união {2}", yes: true, note: "limitada superiormente, então a completude garante um supremo"},
		{label: "[0, raiz de 2]", yes: true, note: "limitada superiormente, então a completude garante um supremo"},
		{label: "{1 - 1/n : n >= 1}", yes: true, note: "limitada superiormente, então a completude garante um supremo"},
		{label: "N", yes: false, note: "ilimitada superiormente, então não tem supremo"},
		{label: "Z", yes: false, note: "ilimitada superiormente, então não tem supremo"},
		{label: "{2^n : n >= 0}", yes: false, note: "ilimitada superiormente, então não tem supremo"},
		{label: "[0, infinito)", yes: false, note: "ilimitada superiormente, então não tem supremo"},
		{label: "R", yes: false, note: "ilimitada superiormente, então não tem supremo"},
		{label: "(0, infinito)", yes: false, note: "ilimitada superiormente, então não tem supremo"},
		{label: "{n + 1/n : n >= 1}", yes: false, note: "ilimitada superiormente, então não tem supremo"},
		{label: "Q", yes: false, note: "ilimitada superiormente, então não tem supremo"},
	})
}

func bolzanoProblem() generator.Problem {
	return countRAVerdicts("Quantas dessas sequências têm uma subsequência convergente?", []raVerdict{
		{label: "(-1)^n", yes: true, note: "limitada, então o teorema de Bolzano-Weierstrass se aplica"},
		{label: "sin n", yes: true, note: "limitada, então o teorema de Bolzano-Weierstrass se aplica"},
		{label: "cos n", yes: true, note: "limitada, então o teorema de Bolzano-Weierstrass se aplica"},
		{label: "1/n", yes: true, note: "limitada, então o teorema de Bolzano-Weierstrass se aplica"},
		{label: "(-1)^n/n", yes: true, note: "limitada, então o teorema de Bolzano-Weierstrass se aplica"},
		{label: "n mod 3", yes: true, note: "limitada, então o teorema de Bolzano-Weierstrass se aplica"},
		{label: "sen(n pi/4)", yes: true, note: "limitada, então o teorema de Bolzano-Weierstrass se aplica"},
		{label: "1 + (-1)^n/n", yes: true, note: "limitada, então o teorema de Bolzano-Weierstrass se aplica"},
		{label: "n", yes: false, note: "ilimitada, sem subsequência convergente"},
		{label: "(-1)^n n", yes: false, note: "ilimitada, sem subsequência convergente"},
		{label: "2^n", yes: false, note: "ilimitada, sem subsequência convergente"},
		{label: "n^2", yes: false, note: "ilimitada, sem subsequência convergente"},
		{label: "ln n", yes: false, note: "ilimitada, sem subsequência convergente"},
		{label: "n + sen n", yes: false, note: "ilimitada, sem subsequência convergente"},
		{label: "(-2)^n", yes: false, note: "ilimitada, sem subsequência convergente"},
		{label: "n!", yes: false, note: "ilimitada, sem subsequência convergente"},
	})
}

func seriesTestsProblem() generator.Problem {
	return countRAVerdicts("Quantas dessas séries convergem?", []raVerdict{
		{label: "soma 1/n^2", yes: true, note: "uma p-série com p = 2"},
		{label: "soma 1/2^n", yes: true, note: "uma série geométrica de razão 1/2"},
		{label: "soma (-1)^n/n", yes: true, note: "a série harmônica alternada"},
		{label: "soma n/2^n", yes: true, note: "o teste da razão dá um limite de 1/2"},
		{label: "soma 1/(n^2 + n)", yes: true, note: "ela telescopa para 1"},
		{label: "soma (-1)^n/n^2", yes: true, note: "ela converge absolutamente"},
		{label: "soma 1/n!", yes: true, note: "o teste da razão dá um limite de 0"},
		{label: "soma 1/(n (ln n)^2)", yes: true, note: "o teste da integral com u = ln n converge"},
		{label: "soma 1/n", yes: false, note: "a série harmônica diverge"},
		{label: "soma 1/raiz de n", yes: false, note: "uma p-série com p = 1/2"},
		{label: "soma (-1)^n", yes: false, note: "os termos não tendem a zero"},
		{label: "soma n/(n + 1)", yes: false, note: "os termos não tendem a zero"},
		{label: "soma 1/ln n", yes: false, note: "os termos não tendem a zero"},
		{label: "soma 2^n", yes: false, note: "uma série geométrica de razão 2"},
		{label: "soma n", yes: false, note: "os termos não tendem a zero"},
		{label: "soma 1/(n ln n)", yes: false, note: "o teste da integral com u = ln n diverge"},
	})
}

func rearrangementProblem() generator.Problem {
	return countRAVerdicts("Para quantas dessas séries toda reordenação converge para a mesma soma?", []raVerdict{
		{label: "soma 1/n^2", yes: true, note: "a série converge absolutamente"},
		{label: "soma 1/2^n", yes: true, note: "a série converge absolutamente"},
		{label: "soma (-1)^n/n^2", yes: true, note: "a série converge absolutamente"},
		{label: "soma 1/n^3", yes: true, note: "a série converge absolutamente"},
		{label: "soma 1/n!", yes: true, note: "a série converge absolutamente"},
		{label: "soma (-1)^n/2^n", yes: true, note: "a série converge absolutamente"},
		{label: "soma 1/(n^2 + 1)", yes: true, note: "a série converge absolutamente"},
		{label: "soma 1/(n^2 + n)", yes: true, note: "a série converge absolutamente"},
		{label: "soma (-1)^n/n", yes: false, note: "condicionalmente convergente, então o teorema de Riemann se aplica"},
		{label: "soma 1/n", yes: false, note: "a série diverge"},
		{label: "soma 1/raiz de n", yes: false, note: "a série diverge"},
		{label: "soma (-1)^n/sqrt n", yes: false, note: "condicionalmente convergente, então o teorema de Riemann se aplica"},
		{label: "soma 1/(n ln n)", yes: false, note: "a série diverge"},
		{label: "soma (-1)^n/ln n", yes: false, note: "condicionalmente convergente, então o teorema de Riemann se aplica"},
		{label: "soma 1/(n + 1)", yes: false, note: "a série diverge"},
		{label: "soma (-1)^n/(n + 1)", yes: false, note: "condicionalmente convergente, então o teorema de Riemann se aplica"},
	})
}

func compactStatementsProblem() generator.Problem {
	return countRAVerdicts("Quantas dessas afirmações sobre compacidade são verdadeiras?", []raVerdict{
		{label: "um subconjunto de R é compacto exatamente quando é fechado e limitado", yes: true, note: "o teorema de Heine-Borel"},
		{label: "a imagem contínua de um conjunto compacto é compacta", yes: true, note: "a compacidade é preservada por aplicações contínuas"},
		{label: "um subconjunto fechado de um espaço compacto é compacto", yes: true, note: "subconjuntos fechados herdam toda subcobertura finita"},
		{label: "uma união finita de conjuntos compactos é compacta", yes: true, note: "combine uma subcobertura finita de cada parte"},
		{label: "uma função contínua em um conjunto compacto é uniformemente contínua", yes: true, note: "a compacidade melhora a continuidade"},
		{label: "um subconjunto compacto de R atinge seu máximo e mínimo", yes: true, note: "o teorema de Weierstrass"},
		{label: "um espaço métrico compacto é completo", yes: true, note: "toda sequência de Cauchy tem uma subsequência convergente"},
		{label: "toda sequência em um espaço métrico compacto tem uma subsequência convergente", yes: true, note: "compacidade sequencial"},
		{label: "o intervalo aberto (0, 1) é compacto", yes: false, note: "ele não é fechado"},
		{label: "todo subconjunto compacto de R é aberto", yes: false, note: "subconjuntos compactos de R são fechados"},
		{label: "Q intersect [0, 1] é compacto", yes: false, note: "ele não é fechado em R"},
		{label: "um conjunto compacto infinito deve ser enumerável", yes: false, note: "[0, 1] é não enumerável e compacto"},
		{label: "todo conjunto compacto é conexo", yes: false, note: "um conjunto de dois pontos é compacto e desconexo"},
		{label: "[0, infinity) é compacto", yes: false, note: "é ilimitada"},
		{label: "todo subconjunto limitado de R é compacto", yes: false, note: "Q intersectado com [0, 1] é limitado mas não compacto"},
		{label: "os subconjuntos compactos de R são densos em R", yes: false, note: "um subconjunto compacto de R é fechado e limitado"},
	})
}

func connectedStatementsProblem() generator.Problem {
	return countRAVerdicts("Quantas dessas afirmações sobre conexidade são verdadeiras?", []raVerdict{
		{label: "a imagem contínua de um conjunto conexo é conexa", yes: true, note: "a conexidade é preservada por aplicações contínuas"},
		{label: "R com a topologia usual é conexo", yes: true, note: "R é um intervalo"},
		{label: "todo intervalo em R é conexo", yes: true, note: "os subconjuntos conexos de R são exatamente os intervalos"},
		{label: "um subconjunto conexo de R é um intervalo", yes: true, note: "este é o teorema dos intervalos"},
		{label: "a união de conjuntos conexos que compartilham um ponto é conexa", yes: true, note: "o ponto compartilhado une as partes"},
		{label: "o fecho de um conjunto conexo é conexo", yes: true, note: "o fecho preserva a conexidade"},
		{label: "todo espaço conexo por caminhos é conexo", yes: true, note: "um caminho une quaisquer dois pontos"},
		{label: "um subconjunto conexo de R com mais de um ponto é não enumerável", yes: true, note: "ele contém um intervalo"},
		{label: "Q é conexo", yes: false, note: "Q é totalmente desconexo"},
		{label: "um conjunto de dois pontos é conexo", yes: false, note: "cada ponto é uma componente separada"},
		{label: "todo espaço conexo é compacto", yes: false, note: "R é conexo e não compacto"},
		{label: "todo espaço conexo é conexo por caminhos", yes: false, note: "a curva do seno do topólogo é um contraexemplo"},
		{label: "o conjunto de Cantor é conexo", yes: false, note: "o conjunto de Cantor é totalmente desconexo"},
		{label: "R menos {0} é conexo", yes: false, note: "ele tem duas componentes"},
		{label: "todo subconjunto conexo de R é aberto", yes: false, note: "[0, 1] é conexo e não é aberto"},
		{label: "a união de dois conjuntos conexos disjuntos é conexa", yes: false, note: "as duas partes separam a união"},
	})
}

func discontinuityStatementsProblem() generator.Problem {
	return countRAVerdicts("Quantas dessas afirmações sobre descontinuidades são verdadeiras?", []raVerdict{
		{label: "uma descontinuidade removível tem limite bilateral finito", yes: true, note: "o limite existe, mas o valor difere ou não está definido"},
		{label: "uma descontinuidade de salto tem limites laterais desiguais", yes: true, note: "ambos os limites laterais existem e diferem"},
		{label: "sin(1/x) em 0 tem uma descontinuidade essencial quando f(0) = 0", yes: true, note: "a função oscila sem limite"},
		{label: "uma função monótona tem apenas descontinuidades de salto", yes: true, note: "os limites laterais sempre existem"},
		{label: "o conjunto de descontinuidades de uma função monótona é no máximo enumerável", yes: true, note: "cada salto contém um intervalo racional disjunto"},
		{label: "1/x em 0 tem uma descontinuidade infinita", yes: true, note: "a função é ilimitada perto de zero"},
		{label: "a função piso é descontínua em todo inteiro", yes: true, note: "os limites laterais diferem em uma unidade"},
		{label: "uma descontinuidade removível pode ser removida alterando um valor", yes: true, note: "defina o valor igual ao limite"},
		{label: "toda descontinuidade é removível", yes: false, note: "saltos e descontinuidades essenciais não são"},
		{label: "uma função monótona tem finitas descontinuidades", yes: false, note: "o conjunto pode ser infinito enumerável"},
		{label: "uma descontinuidade de salto é essencial", yes: false, note: "um salto tem ambos os limites laterais"},
		{label: "uma função descontínua em um ponto não pode ter limite nesse ponto", yes: false, note: "uma descontinuidade removível tem limite"},
		{label: "sin(1/x) em 0 tem uma descontinuidade removível", yes: false, note: "o limite não existe"},
		{label: "as descontinuidades de uma função monótona são não enumeráveis", yes: false, note: "são no máximo enumeráveis"},
		{label: "1/x tem uma descontinuidade de salto em 0", yes: false, note: "a descontinuidade é infinita"},
		{label: "a função piso é contínua em todo inteiro", yes: false, note: "ela salta em cada inteiro"},
	})
}

func monotoneStatementsProblem() generator.Problem {
	return countRAVerdicts("Quantas dessas afirmações sobre funções monótonas são verdadeiras?", []raVerdict{
		{label: "limites laterais existem em todo ponto interior", yes: true, note: "a monotonicidade limita cada lado"},
		{label: "o conjunto de descontinuidades é no máximo enumerável", yes: true, note: "cada salto contém um intervalo racional disjunto"},
		{label: "uma função monótona em um intervalo fechado tem variação limitada", yes: true, note: "a variação é igual à diferença nos extremos"},
		{label: "uma função estritamente crescente com a propriedade do valor intermediário é contínua", yes: true, note: "um salto omitiria valores"},
		{label: "a inversa de uma função contínua estritamente crescente é contínua", yes: true, note: "a monotonicidade estrita preserva a ordem"},
		{label: "uma função monótona é diferenciável quase em toda parte", yes: true, note: "teorema de Lebesgue"},
		{label: "uma função monótona tem no máximo uma quantidade enumerável de saltos", yes: true, note: "o conjunto de saltos é no máximo enumerável"},
		{label: "a soma de duas funções crescentes é crescente", yes: true, note: "some as duas desigualdades"},
		{label: "toda função monótona é contínua", yes: false, note: "a função piso é monótona e descontínua"},
		{label: "uma função monótona tem apenas finitas descontinuidades", yes: false, note: "o conjunto pode ser infinito enumerável"},
		{label: "toda função monótona é diferenciável em toda parte", yes: false, note: "ela é diferenciável apenas quase em toda parte"},
		{label: "a inversa de uma função monótona é sempre contínua", yes: false, note: "a continuidade exige um domínio que seja intervalo ou uma função contínua"},
		{label: "uma função monótona em um intervalo fechado é limitada apenas se for contínua", yes: false, note: "uma função monótona em um intervalo fechado é sempre limitada"},
		{label: "toda função estritamente crescente tem a propriedade do valor intermediário", yes: false, note: "um salto pode omitir valores"},
		{label: "uma função monótona pode ter uma descontinuidade essencial", yes: false, note: "os limites laterais sempre existem"},
		{label: "toda função monótona é uniformemente contínua", yes: false, note: "x^2 é crescente em [0, infinito) mas não é uniformemente contínua"},
	})
}

func extendedStatementsProblem() generator.Problem {
	return countRAVerdicts("Quantas dessas afirmações sobre a reta real estendida são verdadeiras?", []raVerdict{
		{label: "a reta real estendida acrescenta mais infinito e menos infinito", yes: true, note: "os dois extremos infinitos"},
		{label: "todo subconjunto dos reais estendidos tem um supremo", yes: true, note: "a ordem é completa"},
		{label: "a reta real estendida é completa em ordem", yes: true, note: "todo subconjunto não vazio tem menor cota superior"},
		{label: "o supremo de um conjunto ilimitado superiormente é mais infinito", yes: true, note: "a convenção absorve conjuntos ilimitados"},
		{label: "o ínfimo de um conjunto ilimitado inferiormente é menos infinito", yes: true, note: "a convenção absorve conjuntos ilimitados"},
		{label: "a reta real estendida é compacta", yes: true, note: "a compactificação de dois pontos de R é compacta"},
		{label: "infinito mais um número finito é infinito", yes: true, note: "os extremos infinitos absorvem deslocamentos finitos"},
		{label: "uma sequência monótona nos reais estendidos converge para seu supremo", yes: true, note: "a convergência monótona vale na ordem estendida"},
		{label: "a reta real estendida é um corpo", yes: false, note: "a aritmética do infinito não é um corpo"},
		{label: "infinito menos infinito é zero", yes: false, note: "esta expressão é indefinida"},
		{label: "zero vezes infinito é zero", yes: false, note: "esta expressão é indefinida"},
		{label: "a reta real estendida é enumerável", yes: false, note: "ela contém todos os números reais"},
		{label: "todo subconjunto dos reais estendidos tem um máximo", yes: false, note: "o supremo não precisa pertencer ao conjunto"},
		{label: "infinito dividido por infinito é um", yes: false, note: "esta expressão é indefinida"},
		{label: "os reais estendidos contêm um maior real finito", yes: false, note: "os reais finitos são ilimitados"},
		{label: "a reta real estendida é desconexa", yes: false, note: "é um intervalo compacto conexo"},
	})
}

func cauchyCriterionStatementsProblem() generator.Problem {
	return countRAVerdicts("Quantas destas afirmações sobre o critério de Cauchy para séries são verdadeiras?", []raVerdict{
		{label: "uma série converge exatamente quando suas somas residuais podem ser tornadas arbitrariamente pequenas", yes: true, note: "as somas parciais formam uma sequência de Cauchy"},
		{label: "a série harmônica diverge mesmo que seus termos tendam a zero", yes: true, note: "blocos de comprimento igual somam uma quantidade fixa"},
		{label: "termos tendendo a zero é necessário, mas não suficiente", yes: true, note: "a série harmônica é o contraexemplo padrão"},
		{label: "o critério é formulado com diferenças de somas parciais", yes: true, note: "um bloco de termos consecutivos deve ter soma pequena"},
		{label: "a completude torna o critério de Cauchy equivalente à convergência", yes: true, note: "sequências de Cauchy convergem em um espaço completo"},
		{label: "uma série absolutamente convergente satisfaz o critério de Cauchy", yes: true, note: "a convergência absoluta implica convergência"},
		{label: "o critério se aplica em todo espaço métrico completo", yes: true, note: "a demonstração usa apenas a completude"},
		{label: "uma série cujas somas parciais da cauda não tendem a zero diverge", yes: true, note: "a contrapositiva do critério"},
		{label: "termos tendendo a zero é suficiente para a convergência", yes: false, note: "a série harmônica diverge"},
		{label: "a série harmônica converge", yes: false, note: "suas somas parciais crescem sem limite"},
		{label: "o critério se aplica apenas a séries de termos positivos", yes: false, note: "ele se aplica a toda série em um espaço completo"},
		{label: "uma sequência de Cauchy de somas parciais pode não convergir em R", yes: false, note: "R é completo"},
		{label: "o critério trata da razão entre termos consecutivos", yes: false, note: "esse é o teste da razão"},
		{label: "somas parciais limitadas implicam convergência", yes: false, note: "as somas parciais de 1/n são ilimitadas, mas a limitação por si só não basta para outras séries"},
		{label: "o critério de Cauchy é equivalente à convergência absoluta", yes: false, note: "a convergência condicional ainda satisfaz o critério"},
		{label: "toda série com termos limitados converge", yes: false, note: "os termos de 1/n são limitados e a série diverge"},
	})
}

func metricCompactStatementsProblem() generator.Problem {
	return countRAVerdicts("Quantas dessas afirmações sobre espaços métricos compactos são verdadeiras?", []raVerdict{
		{label: "compacto é equivalente a sequencialmente compacto em espaços métricos", yes: true, note: "sequências caracterizam a compacidade em espaços métricos"},
		{label: "um espaço métrico compacto é completo", yes: true, note: "toda sequência de Cauchy tem uma subsequência convergente"},
		{label: "um espaço métrico compacto é totalmente limitado", yes: true, note: "finitas bolas de todo raio o cobrem"},
		{label: "uma função real contínua em um espaço métrico compacto atinge seus extremos", yes: true, note: "o teorema de Weierstrass"},
		{label: "um subconjunto fechado de um espaço métrico compacto é compacto", yes: true, note: "subconjuntos fechados herdam a compacidade"},
		{label: "a imagem contínua de um espaço métrico compacto é compacta", yes: true, note: "a compacidade é preservada por aplicações contínuas"},
		{label: "um espaço métrico compacto é separável", yes: true, note: "a limitação total fornece um conjunto denso enumerável"},
		{label: "um espaço métrico compacto é limitado", yes: true, note: "finitas bolas de raio um o cobrem"},
		{label: "todo espaço métrico completo é compacto", yes: false, note: "R é completo e não compacto"},
		{label: "todo espaço métrico limitado é compacto", yes: false, note: "(0, 1) é limitado e não compacto"},
		{label: "um espaço métrico compacto deve ser finito", yes: false, note: "[0, 1] é compacto e infinito"},
		{label: "Q intersect [0, 1] é compacto", yes: false, note: "ele não é fechado em R"},
		{label: "espaços métricos compactos são discretos", yes: false, note: "[0, 1] é compacto e não discreto"},
		{label: "um espaço métrico compacto é isométrico a um intervalo", yes: false, note: "uma circunferência é compacta e não é um intervalo"},
		{label: "todo subconjunto fechado e limitado de um espaço métrico é compacto", yes: false, note: "isso vale em R^n, mas não em todo espaço métrico"},
		{label: "a compacidade depende apenas da cardinalidade", yes: false, note: "a topologia importa"},
	})
}

func metricContinuityStatementsProblem() generator.Problem {
	return countRAVerdicts("Quantas dessas afirmações sobre continuidade em espaços métricos são verdadeiras?", []raVerdict{
		{label: "a continuidade em um ponto é equivalente a preservar sequências convergentes", yes: true, note: "o critério sequencial"},
		{label: "a continuidade é equivalente a imagens inversas de conjuntos abertos serem abertas", yes: true, note: "a caracterização por conjuntos abertos"},
		{label: "a continuidade é equivalente a imagens inversas de conjuntos fechados serem fechadas", yes: true, note: "tome complementares de conjuntos abertos"},
		{label: "uma aplicação lipschitziana é contínua", yes: true, note: "escolha delta igual a épsilon dividido pela constante de Lipschitz"},
		{label: "uma isometria é contínua", yes: true, note: "as distâncias são preservadas exatamente"},
		{label: "a composição de aplicações contínuas é contínua", yes: true, note: "a continuidade é preservada por composição"},
		{label: "uma aplicação contínua em um domínio compacto é uniformemente contínua", yes: true, note: "a compacidade melhora a continuidade"},
		{label: "uma aplicação contínua de um espaço compacto em um espaço de Hausdorff é fechada", yes: true, note: "a imagem de um conjunto fechado é compacta e, portanto, fechada"},
		{label: "toda aplicação contínua é lipschitziana", yes: false, note: "sqrt x em [0, 1] é contínua, mas não lipschitziana"},
		{label: "a continuidade implica continuidade uniforme em todo espaço métrico", yes: false, note: "x^2 em R é contínua, mas não uniformemente contínua"},
		{label: "uma aplicação contínua leva conjuntos abertos em conjuntos abertos", yes: false, note: "somente aplicações abertas têm essa propriedade"},
		{label: "continuidade é equivalente à limitação", yes: false, note: "x é contínua e ilimitada em R"},
		{label: "toda aplicação contínua é uma isometria", yes: false, note: "x^2 é contínua e não é uma isometria"},
		{label: "uma aplicação contínua leva conjuntos compactos em conjuntos fechados em todo contradomínio", yes: false, note: "a imagem é compacta e fechada apenas quando o contradomínio é de Hausdorff"},
		{label: "a continuidade em um ponto exige que a função seja limitada", yes: false, note: "uma função contínua não precisa ser limitada perto de um ponto"},
		{label: "uma aplicação descontínua não pode ter limite em um ponto", yes: false, note: "uma descontinuidade removível tem limite"},
	})
}

func darbouxStatementsProblem() generator.Problem {
	return countRAVerdicts("Quantas destas afirmações sobre o teorema de Darboux são verdadeiras?", []raVerdict{
		{label: "toda derivada tem a propriedade do valor intermediário", yes: true, note: "este é o teorema de Darboux"},
		{label: "uma derivada não pode ter descontinuidade de salto", yes: true, note: "um salto omitiria valores intermediários"},
		{label: "uma derivada atinge todo valor entre dois de seus valores", yes: true, note: "a propriedade do valor intermediário"},
		{label: "a propriedade de Darboux não implica continuidade", yes: true, note: "uma derivada pode ser descontínua"},
		{label: "uma derivada tem a propriedade de Darboux mesmo quando é descontínua", yes: true, note: "o teorema de Darboux precisa apenas da diferenciabilidade da primitiva"},
		{label: "se f é diferenciável em [a, b] então f' assume todo valor entre f'(a) e f'(b)", yes: true, note: "aplicar Darboux no intervalo"},
		{label: "uma derivada pode ser descontínua, mas não com um salto", yes: true, note: "a descontinuidade deve ser essencial"},
		{label: "o teorema de Darboux se aplica a derivadas e não a funções arbitrárias", yes: true, note: "o teorema é específico para derivadas"},
		{label: "toda função contínua é uma derivada", yes: false, note: "nem toda função contínua tem primitiva em termos elementares"},
		{label: "toda derivada é contínua", yes: false, note: "x^2 sin(1/x) tem derivada descontínua em zero"},
		{label: "uma derivada pode ter descontinuidade de salto", yes: false, note: "o teorema de Darboux proíbe saltos"},
		{label: "a propriedade de Darboux implica diferenciabilidade", yes: false, note: "a propriedade nada diz sobre a existência de uma derivada"},
		{label: "uma função com a propriedade de Darboux deve ser contínua", yes: false, note: "uma derivada descontínua ainda tem a propriedade"},
		{label: "derivadas são sempre monótonas", yes: false, note: "a derivada de sin x muda de sinal"},
		{label: "o teorema de Darboux diz que toda derivada é integrável à Riemann", yes: false, note: "uma derivada não precisa ser integrável à Riemann"},
		{label: "toda função com a propriedade do valor intermediário é uma derivada", yes: false, note: "a propriedade sozinha não produz uma primitiva"},
	})
}

func uniformConvStatementsProblem() generator.Problem {
	return countRAVerdicts("Quantas dessas afirmações sobre convergência uniforme são verdadeiras?", []raVerdict{
		{label: "convergência uniforme implica convergência pontual", yes: true, note: "uma única cota serve para todo ponto"},
		{label: "o limite uniforme de funções contínuas é contínuo", yes: true, note: "o teorema padrão de intercâmbio"},
		{label: "uma sequência uniformemente convergente de funções limitadas é uniformemente limitada", yes: true, note: "a cauda é limitada por uma única constante"},
		{label: "a convergência uniforme permite passar um limite por uma integral de Riemann em [a, b]", yes: true, note: "as integrais convergem uniformemente"},
		{label: "o critério de Cauchy caracteriza a convergência uniforme", yes: true, note: "a norma do supremo torna o espaço de funções completo"},
		{label: "o teste M de Weierstrass dá a convergência uniforme de uma série", yes: true, note: "dominar os termos por constantes somáveis"},
		{label: "a convergência uniforme preserva a continuidade do limite", yes: true, note: "o teorema do limite uniforme"},
		{label: "uma sequência de funções uniformemente de Cauchy tem um limite uniforme", yes: true, note: "completude da norma do supremo"},
		{label: "convergência pontual implica convergência uniforme", yes: false, note: "x^n em [0, 1] converge pontualmente, mas não uniformemente"},
		{label: "o limite uniforme de funções contínuas pode ser descontínuo", yes: false, note: "limites uniformes preservam a continuidade"},
		{label: "a convergência uniforme preserva a diferenciabilidade", yes: false, note: "o limite das derivadas não precisa existir"},
		{label: "a derivação termo a termo é válida apenas com convergência uniforme", yes: false, note: "ela precisa da convergência uniforme das derivadas"},
		{label: "o limite pontual de funções contínuas é contínuo", yes: false, note: "x^n em [0, 1] tem um limite pontual descontínuo"},
		{label: "a convergência uniforme de uma série é equivalente à convergência absoluta", yes: false, note: "as duas noções são independentes"},
		{label: "convergência uniforme é o mesmo que convergência pontual em conjuntos compactos", yes: false, note: "convergência pontual em conjuntos compactos é mais fraca"},
		{label: "convergência uniforme sempre permite a integração termo a termo em um intervalo ilimitado", yes: false, note: "o intervalo deve ter comprimento finito"},
	})
}

func interchangeStatementsProblem() generator.Problem {
	return countRAVerdicts("Quantas dessas afirmações sobre a troca de limites são verdadeiras?", []raVerdict{
		{label: "convergência uniforme justifica trocar um limite e uma integral em um intervalo fechado", yes: true, note: "o teorema do limite uniforme para integrais"},
		{label: "convergência uniforme das derivadas justifica trocar um limite e uma derivada", yes: true, note: "o teorema da convergência uniforme C1"},
		{label: "a continuidade de uma função de duas variáveis justifica trocar dois limites sob as hipóteses corretas", yes: true, note: "o teorema do limite duplo"},
		{label: "convergência uniforme justifica trocar um limite e uma soma infinita", yes: true, note: "a série é uniformemente de Cauchy"},
		{label: "uma sequência uniformemente convergente pode ser integrada termo a termo", yes: true, note: "a integral do limite é o limite das integrais"},
		{label: "convergência uniforme em conjuntos compactos permite que um limite passe por um funcional contínuo", yes: true, note: "funcionais contínuos preservam limites uniformes"},
		{label: "o teorema da convergência dominada justifica trocar um limite e uma integral", yes: true, note: "uma função dominante integrável controla a cauda"},
		{label: "o teorema da convergência monótona justifica trocar um limite e uma integral", yes: true, note: "uma sequência crescente de funções não negativas"},
		{label: "a convergência pontual sozinha justifica trocar um limite e uma integral", yes: false, note: "picos podem escapar para o infinito"},
		{label: "a convergência pontual sozinha justifica trocar um limite e uma derivada", yes: false, note: "as derivadas precisam de convergência uniforme"},
		{label: "a ordem de dois limites pode sempre ser trocada", yes: false, note: "os limites iterados não precisam coincidir"},
		{label: "a continuidade sozinha justifica trocar um limite e uma integral em um intervalo ilimitado", yes: false, note: "a integrabilidade do limite deve ser controlada"},
		{label: "um limite pontual de funções contínuas pode sempre ser integrado termo a termo", yes: false, note: "o limite não precisa ser integrável"},
		{label: "convergência uniforme é desnecessária para a derivação termo a termo", yes: false, note: "convergência uniforme das derivadas é a hipótese padrão"},
		{label: "o limite duplo sempre é igual ao limite iterado", yes: false, note: "os limites iterados podem diferir"},
		{label: "toda troca de limite e soma é válida para uma série convergente", yes: false, note: "a convergência uniforme é necessária"},
	})
}

func baireStatementsProblem() generator.Problem {
	return countRAVerdicts("Quantas dessas afirmações sobre categoria de Baire são verdadeiras?", []raVerdict{
		{label: "todo espaço métrico completo é um espaço de Baire", yes: true, note: "o teorema da categoria de Baire"},
		{label: "R não é uma união enumerável de conjuntos densos em lugar nenhum", yes: true, note: "R é completo"},
		{label: "Q é magro em R", yes: true, note: "Q é uma união enumerável de conjuntos unitários"},
		{label: "uma interseção enumerável de abertos densos é densa em um espaço métrico completo", yes: true, note: "a formulação padrão"},
		{label: "o teorema da categoria de Baire vale para espaços de Hausdorff localmente compactos", yes: true, note: "a segunda formulação"},
		{label: "um espaço métrico completo não é uma união enumerável de conjuntos fechados com interior vazio", yes: true, note: "a formulação com conjuntos fechados"},
		{label: "o complementar de um conjunto magro é comagro", yes: true, note: "esta é a definição de comagro"},
		{label: "os irracionais são comagros em R", yes: true, note: "seu complementar Q é magro"},
		{label: "todo espaço métrico é um espaço de Baire", yes: false, note: "Q com a métrica usual não é de Baire"},
		{label: "Q é um espaço de Baire", yes: false, note: "Q é magro em si mesmo"},
		{label: "uma união enumerável de conjuntos densos em lugar nenhum sempre tem interior vazio", yes: false, note: "Q é magro e denso em R"},
		{label: "R é magro em si mesmo", yes: false, note: "R é um espaço de Baire"},
		{label: "os irracionais são magros em R", yes: false, note: "os irracionais são comagros"},
		{label: "todo espaço de Baire é completo", yes: false, note: "a compacidade local também fornece espaços de Baire"},
		{label: "uma união enumerável de conjuntos fechados é fechada", yes: false, note: "uniões enumeráveis de conjuntos fechados não precisam ser fechadas"},
		{label: "o teorema da categoria de Baire exige compacidade", yes: false, note: "completude ou compacidade local é suficiente"},
	})
}

func equivalentStatementsProblem() generator.Problem {
	return countRAVerdicts("Quantas destas afirmações sobre métricas equivalentes são verdadeiras?", []raVerdict{
		{label: "métricas equivalentes induzem a mesma topologia", yes: true, note: "cada bola aberta contém uma bola da outra métrica"},
		{label: "métricas uniformemente equivalentes preservam a continuidade uniforme", yes: true, note: "a aplicação identidade é uniformemente contínua nos dois sentidos"},
		{label: "métricas Lipschitz equivalentes são uniformemente equivalentes", yes: true, note: "uma cota linear controla a uniformidade"},
		{label: "métricas equivalentes têm as mesmas sequências convergentes", yes: true, note: "a convergência é uma propriedade topológica"},
		{label: "métricas equivalentes têm as mesmas funções contínuas", yes: true, note: "a continuidade depende apenas da topologia"},
		{label: "métricas equivalentes têm os mesmos conjuntos compactos", yes: true, note: "a compacidade é uma propriedade topológica"},
		{label: "métricas equivalentes têm os mesmos conjuntos abertos", yes: true, note: "as topologias coincidem"},
		{label: "a métrica usual e a métrica discreta em N são topologicamente equivalentes", yes: true, note: "ambas dão a topologia discreta em N"},
		{label: "métricas equivalentes sempre têm as mesmas sequências de Cauchy", yes: false, note: "isso exige equivalência uniforme"},
		{label: "métricas equivalentes sempre preservam a limitação", yes: false, note: "d e d/(1+d) são equivalentes mas alteram a limitação"},
		{label: "métricas equivalentes são sempre Lipschitz equivalentes", yes: false, note: "a equivalência topológica é mais fraca"},
		{label: "métricas equivalentes sempre têm a mesma completude", yes: false, note: "a completude não é uma propriedade topológica"},
		{label: "métricas equivalentes sempre têm o mesmo diâmetro", yes: false, note: "o diâmetro não é topológico"},
		{label: "toda métrica é equivalente à métrica discreta", yes: false, note: "R com sua métrica usual não é discreto"},
		{label: "métricas equivalentes têm valores de distância idênticos", yes: false, note: "apenas a topologia induzida deve coincidir"},
		{label: "métricas uniformemente equivalentes são sempre Lipschitz equivalentes", yes: false, note: "o módulo não precisa ser linear"},
	})
}
