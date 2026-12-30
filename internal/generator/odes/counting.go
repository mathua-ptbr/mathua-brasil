package odes

import (
	"fmt"
	"math/rand"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
)

// The differential-equations batch used to ask recognition questions. These
// builders replace them with count problems over a pool of statements. Each
// pool holds sixteen statements, eight true and eight false, and the answer is
// drawn uniformly from zero to eight before the statements are chosen.

type odeVerdict struct {
	label string
	yes   bool
	note  string
}

const odeDraw = 8

func countOdeVerdicts(lead string, pool []odeVerdict) generator.Problem {
	var yes, no []odeVerdict
	for _, v := range pool {
		if v.yes {
			yes = append(yes, v)
		} else {
			no = append(no, v)
		}
	}

	question := ""
	chosen := make([]odeVerdict, 0, odeDraw)
	count := 0
	for attempt := 0; attempt < 40; attempt++ {
		count = rand.Intn(odeDraw + 1)
		yesCopy := append([]odeVerdict(nil), yes...)
		noCopy := append([]odeVerdict(nil), no...)
		rand.Shuffle(len(yesCopy), func(i, j int) { yesCopy[i], yesCopy[j] = yesCopy[j], yesCopy[i] })
		rand.Shuffle(len(noCopy), func(i, j int) { noCopy[i], noCopy[j] = noCopy[j], noCopy[i] })
		chosen = append(chosen[:0], yesCopy[:count]...)
		chosen = append(chosen, noCopy[:odeDraw-count]...)
		rand.Shuffle(len(chosen), func(i, j int) { chosen[i], chosen[j] = chosen[j], chosen[i] })

		parts := make([]string, len(chosen))
		for i, v := range chosen {
			parts[i] = fmt.Sprintf("(%c) %s", 'a'+i, v.label)
		}
		question = fmt.Sprintf("%s %s (digite um número)", lead, strings.Join(parts, " "))
		if !strings.Contains(question, fmt.Sprintf("%d", count)) {
			break
		}
	}

	notes := make([]string, len(chosen))
	for i, v := range chosen {
		verdict := "falso"
		if v.yes {
			verdict = "verdadeiro"
		}
		notes[i] = fmt.Sprintf("%s: %s. %s", v.label, verdict, v.note)
	}

	return generator.Problem{
		Question:    question,
		Answer:      fmt.Sprintf("%d", count),
		Explanation: fmt.Sprintf("Exatamente %d das %d afirmações são verdadeiras. %s", count, odeDraw, strings.Join(notes, " ")),
		Facts:       map[string]string{"count": fmt.Sprintf("%d", count)},
	}
}

func bernoulliProblem() generator.Problem {
	pool := []odeVerdict{
		{"Uma equação de Bernoulli tem a forma y' + P(x)y = Q(x)y^n com n diferente de 0 ou 1.", true, "A potência n é o que torna a equação não linear."},
		{"A substituição v = y^(1-n) lineariza uma equação de Bernoulli.", true, "Dividir por y^n e substituir transforma o termo não linear em um termo linear."},
		{"Para n = 2 a substituição de Bernoulli é v = 1/y.", true, "Um menos n é menos um, então v é o recíproco de y."},
		{"Após a substituição de Bernoulli a equação se torna linear de primeira ordem.", true, "Esse é o propósito da substituição."},
		{"A equação y' + y = y^2 tem expoente de Bernoulli n = 2.", true, "O fator não linear é y ao quadrado."},
		{"Uma equação de Bernoulli é não linear quando n não é 0 nem 1.", true, "Apenas esses dois expoentes colapsam para uma equação linear."},
		{"Resolver uma equação de Bernoulli geralmente divide por y^n.", true, "A divisão expõe a derivada de v."},
		{"A solução de uma equação de Bernoulli pode ser dada implicitamente.", true, "A equação linear em v ainda pode ser difícil de inverter."},
		{"Toda equação de primeira ordem é uma equação de Bernoulli.", false, "A forma de Bernoulli exige que o lado direito seja Q(x) vezes uma potência de y."},
		{"Uma equação de Bernoulli com n = 1 é não linear.", false, "Em n = 1 a equação já é linear."},
		{"A substituição de Bernoulli é v = y^n.", false, "O expoente correto é um menos n."},
		{"A substituição de Bernoulli produz uma equação de segunda ordem.", false, "Ela produz uma equação linear de primeira ordem."},
		{"A equação y' + xy = sin x é uma equação de Bernoulli.", false, "O lado direito não tem potência de y."},
		{"Uma equação de Bernoulli com n = 0 é não linear.", false, "Em n = 0 a equação é linear."},
		{"A substituição de Bernoulli é v = e^y.", false, "Essa substituição pertence a uma família diferente de equações."},
		{"A substituição de Bernoulli remove a dependência de x.", false, "Ela remove a potência não linear de y, não a dependência de x."},
	}
	return countOdeVerdicts("Quantas dessas afirmações sobre equações de Bernoulli são verdadeiras?", pool)
}

func reductionProblem() generator.Problem {
	pool := []odeVerdict{
		{"A redução de ordem precisa de uma solução conhecida não nula.", true, "O método troca essa solução por um procedimento que encontra a segunda."},
		{"A redução de ordem define y = y1 v.", true, "A solução conhecida multiplica uma função desconhecida."},
		{"A redução de ordem produz uma equação de primeira ordem para v'.", true, "O termo y1 v se cancela porque y1 resolve a equação homogênea."},
		{"Para y'' - y = 0 com y1 = e^x, a segunda solução é proporcional a e^{-x}.", true, "As duas soluções independentes são e^x e e^{-x}."},
		{"A fórmula da segunda solução é y2 = y1 vezes a integral de exp(-integral P) dividida por y1 ao quadrado.", true, "Esta é a fórmula padrão de redução de ordem."},
		{"O wronskiano de duas soluções independentes é não nulo no intervalo.", true, "Um wronskiano nulo tornaria as soluções dependentes."},
		{"A solução conhecida y1 deve ser não nula no intervalo.", true, "A equação reduzida divide por y1."},
		{"A redução de ordem se aplica a equações lineares homogêneas de segunda ordem.", true, "Esse é o contexto em que a substituição y1 v funciona."},
		{"A redução de ordem precisa de duas soluções conhecidas.", false, "Uma solução conhecida é suficiente."},
		{"A redução de ordem define y = y1 + v.", false, "A função incógnita multiplica y1."},
		{"A redução de ordem deixa uma equação de segunda ordem em v.", false, "A equação cai para primeira ordem em v'."},
		{"A redução de ordem se aplica diretamente a equações não lineares.", false, "Ela depende da linearidade e da superposição."},
		{"A redução de ordem encontra as raízes características.", false, "Esse é o método dos coeficientes constantes."},
		{"A segunda solução pode sempre ser tomada igual a y1.", false, "As duas soluções devem ser independentes."},
		{"O wronskiano de duas soluções independentes é zero.", false, "A independência é equivalente a um wronskiano não nulo."},
		{"A solução conhecida y1 pode se anular no intervalo.", false, "A divisão por y1 falharia onde ela se anula."},
	}
	return countOdeVerdicts("Quantas dessas afirmações sobre redução de ordem são verdadeiras?", pool)
}

func matrixExpProblem() generator.Problem {
	pool := []odeVerdict{
		{"A exponencial de matriz é definida pela série de potências da soma de (At)^n dividida por n fatorial.", true, "A definição copia a série exponencial escalar."},
		{"Para uma matriz diagonal a exponencial exponencia cada entrada diagonal.", true, "As potências de uma matriz diagonal agem entrada por entrada."},
		{"A derivada de e^(At) em relação a t é A e^(At).", true, "Derivar a série produz A vezes a série."},
		{"e^(At) resolve x' = Ax com x(0) igual à identidade.", true, "A derivada é A e^(At), e o valor em zero é a identidade."},
		{"Se A é nilpotente a série exponencial termina.", true, "Alguma potência de A é zero, então apenas finitos termos sobrevivem."},
		{"Se A e B comutam então e^(A+B) é igual a e^A e^B.", true, "A lei usual dos expoentes precisa da comutatividade."},
		{"A inversa de e^A é e^(-A).", true, "As duas exponenciais se multiplicam resultando na identidade."},
		{"O determinante de e^A é igual à exponencial do traço de A.", true, "Esta é a fórmula de Jacobi para a exponencial de matriz."},
		{"A exponencial de matriz é calculada exponenciando cada entrada.", false, "Isso só funciona para matrizes diagonais."},
		{"Toda exponencial de matriz é diagonalizável.", false, "Uma matriz nilpotente dá uma exponencial não diagonal."},
		{"e^(A+B) sempre é igual a e^A e^B.", false, "A identidade pode falhar quando A e B não comutam."},
		{"A derivada de e^(At) é e^(At) A^(-1).", false, "A derivada é A e^(At)."},
		{"A exponencial de matriz pode ser singular.", false, "Sua inversa é e^(-A), então é sempre invertível."},
		{"Se A ao quadrado é zero, então e^A é zero.", false, "A série se torna a identidade mais A."},
		{"e^(At) resolve x' = A^(-1)x.", false, "Ela resolve x' = Ax."},
		{"O determinante de e^A é igual ao traço de A.", false, "O determinante é a exponencial do traço."},
	}
	return countOdeVerdicts("Quantas dessas afirmações sobre a exponencial de matriz são verdadeiras?", pool)
}

func stepProblem() generator.Problem {
	pool := []odeVerdict{
		{"A transformada de Laplace do degrau unitário em a é e^(-a s)/s.", true, "Esta é a regra do deslocamento temporal aplicada a 1/s."},
		{"A transformada de Laplace do delta de Dirac em a é e^(-a s).", true, "O delta amostra o núcleo exponencial em t = a."},
		{"A derivada do degrau unitário é o delta de Dirac.", true, "O degrau salta em a, e o delta é a derivada distribucional desse salto."},
		{"Uma função degrau modela um interruptor ligado no tempo a.", true, "Ela é zero antes de a e um depois."},
		{"A resposta ao impulso é a solução quando a entrada é um delta.", true, "Sua transformada é a função de transferência."},
		{"A transformada de Laplace do delta em zero é um.", true, "Fazer a igual a zero dá e^0."},
		{"O degrau unitário em a é zero antes de a e um depois.", true, "Essa é a definição da função degrau de Heaviside."},
		{"A resposta a um impulso atrasado é a resposta ao impulso deslocada no tempo.", true, "A invariância no tempo desloca a resposta junto com a entrada."},
		{"A transformada de Laplace de todo degrau unitário é 1/s.", false, "Um degrau em a carrega o fator e^(-a s)."},
		{"A transformada de Laplace do delta de Dirac é 1/s.", false, "O delta se transforma em e^(-a s), que é um quando a é igual a zero."},
		{"A derivada do degrau unitário é zero em todos os pontos.", false, "O salto produz um delta em a."},
		{"Uma função degrau modela uma senoide suave.", false, "Ela é constante por partes com um salto."},
		{"A resposta ao impulso é a solução com entrada nula.", false, "É a resposta a um impulso unitário."},
		{"O delta de Dirac é uma função comum.", false, "É uma distribuição definida por sua ação sobre funções teste."},
		{"O degrau em zero se transforma em e^(-s).", false, "O degrau em zero se transforma em 1/s."},
		{"A derivada do delta de Dirac é o degrau unitário.", false, "A relação vai no sentido contrário."},
	}
	return countOdeVerdicts("Quantas dessas afirmações sobre degraus e impulsos são verdadeiras?", pool)
}
