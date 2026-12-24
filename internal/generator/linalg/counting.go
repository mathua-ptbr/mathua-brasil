package linalg

// The structural linear-algebra concepts used to ship as multiple-choice
// recognition questions. They now ask the learner to count how many of eight
// statements are true, which keeps the same ideas but requires a decision on
// every statement instead of one option.

import (
	"fmt"
	"math/rand"
	"strconv"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
)

type linalgVerdict struct {
	label string
	yes   bool
	note  string
}

const linalgDraw = 8

func countLinalgVerdicts(lead string, pool []linalgVerdict) generator.Problem {
	var yes, no []linalgVerdict
	for _, v := range pool {
		if v.yes {
			yes = append(yes, v)
		} else {
			no = append(no, v)
		}
	}

	// Draw the answer first so every count from 0 to 8 is equally likely; then
	// take that many true statements and fill the rest with false ones.
	answer := rand.Intn(linalgDraw + 1)
	rand.Shuffle(len(yes), func(i, j int) { yes[i], yes[j] = yes[j], yes[i] })
	rand.Shuffle(len(no), func(i, j int) { no[i], no[j] = no[j], no[i] })

	var chosen []linalgVerdict
	chosen = append(chosen, yes[:answer]...)
	chosen = append(chosen, no[:linalgDraw-answer]...)
	rand.Shuffle(len(chosen), func(i, j int) { chosen[i], chosen[j] = chosen[j], chosen[i] })

	var question string
	for attempt := 0; attempt < 40; attempt++ {
		parts := make([]string, len(chosen))
		for i, v := range chosen {
			parts[i] = fmt.Sprintf("(%c) %s", 'a'+i, v.label)
		}
		question = fmt.Sprintf("%s\n\n%s\n\n(digite um número)", lead, strings.Join(parts, "\n"))
		if !strings.Contains(question, strconv.Itoa(answer)) {
			break
		}
		answer = rand.Intn(linalgDraw + 1)
		chosen = chosen[:0]
		chosen = append(chosen, yes[:answer]...)
		chosen = append(chosen, no[:linalgDraw-answer]...)
		rand.Shuffle(len(chosen), func(i, j int) { chosen[i], chosen[j] = chosen[j], chosen[i] })
	}

	notes := make([]string, len(chosen))
	for i, v := range chosen {
		verdict := "falso"
		if v.yes {
			verdict = "verdadeiro"
		}
		notes[i] = fmt.Sprintf("%s: %s, %s", v.label, verdict, v.note)
	}

	return generator.Problem{
		Question:    question,
		Answer:      strconv.Itoa(answer),
		Explanation: fmt.Sprintf("Exatamente %d das oito afirmações são verdadeiras. %s", answer, strings.Join(notes, " ")),
		Facts:       map[string]string{"count": strconv.Itoa(answer)},
	}
}

func spaceAxiomsProblem() generator.Problem {
	return countLinalgVerdicts("Quantas destas afirmações sobre espaços vetoriais reais são verdadeiras?", []linalgVerdict{
		{"Um espaço vetorial é fechado sob adição e multiplicação por escalar", true, "ambos os fechamentos são axiomas"},
		{"O vetor nulo de um espaço vetorial é único", true, "dois elementos neutros aditivos devem ser iguais"},
		{"Todo vetor tem um inverso aditivo único", true, "o inverso é forçado pelos axiomas"},
		{"A multiplicação por escalar distribui sobre a adição de vetores", true, "c(u+v) = cu + cv é um axioma"},
		{"1 vezes v é igual a v para todo vetor v", true, "a unidade do corpo atua como identidade"},
		{"Um subconjunto é um subespaço exatamente quando contém 0 e é fechado sob adição e multiplicação por escalar", true, "este é o teste de subespaço"},
		{"A adição de vetores é comutativa", true, "um espaço vetorial é um grupo abeliano sob adição"},
		{"A interseção de dois subespaços é um subespaço", true, "ambos os fechamentos e o zero passam pela interseção"},
		{"Um espaço vetorial deve ser fechado apenas sob adição", false, "a multiplicação por escalar também é necessária"},
		{"Um espaço vetorial pode ter dois vetores nulos diferentes", false, "os elementos neutros aditivos são únicos"},
		{"A multiplicação por escalar não precisa distribuir sobre a adição de vetores", false, "a distributividade é um axioma"},
		{"Todo subconjunto que contém o vetor nulo é um subespaço", false, "o fechamento sob as operações também é necessário"},
		{"A união de dois subespaços é sempre um subespaço", false, "a união geralmente não contém somas entre os dois subespaços"},
		{"Um espaço vetorial sobre R deve ser de dimensão finita", false, "polinômios e funções são exemplos de dimensão infinita"},
		{"A adição de vetores não precisa ser associativa", false, "a associatividade é um axioma"},
		{"A multiplicação por 0 pode produzir um vetor não nulo", false, "0v é sempre o vetor nulo"},
	})
}

func invertibleMapProblem() generator.Problem {
	return countLinalgVerdicts("Quantas dessas afirmações sobre transformações lineares invertíveis são verdadeiras?", []linalgVerdict{
		{"Uma matriz quadrada é invertível exatamente quando seu determinante é não nulo", true, "o determinante é o produto dos autovalores"},
		{"Uma transformação linear tem núcleo trivial exatamente quando é injetora", true, "T(u) = T(v) significa T(u-v) = 0"},
		{"Uma matriz quadrada que é injetora também é sobrejetora", true, "posto n preenche um contradomínio de dimensão n"},
		{"Uma matriz n por n é invertível exatamente quando seu posto é n", true, "posto completo é equivalente à invertibilidade"},
		{"Uma matriz quadrada é invertível exatamente quando zero não é um autovalor", true, "um autovalor zero dá um núcleo não trivial"},
		{"A inversa de uma transformação linear invertível é linear", true, "a matriz inversa a representa"},
		{"As colunas de uma matriz invertível formam uma base", true, "independência e geração valem ambas"},
		{"A inversa de AB é B inversa vezes A inversa", true, "a ordem se inverte"},
		{"Um determinante zero implica que a matriz é invertível", false, "determinante zero significa singular"},
		{"Uma transformação linear de R^3 para R^2 pode ser injetora", false, "posto e nulidade forçam um núcleo não trivial"},
		{"Uma matriz quadrada com um autovalor zero é invertível", false, "o autovalor zero dá um vetor não nulo no núcleo"},
		{"Uma transformação quadrada injetora não precisa ser sobrejetora", false, "dimensão finita torna transformações quadradas injetoras sobrejetoras"},
		{"A inversa de uma transformação linear é sempre não linear", false, "inversas de transformações lineares são lineares"},
		{"Uma matriz com autovalores repetidos nunca é invertível", false, "a identidade tem autovalores repetidos e é invertível"},
		{"Toda matriz quadrada é invertível", false, "matrizes singulares existem"},
		{"O escalonamento pode tornar uma matriz singular invertível", false, "operações elementares preservam a singularidade"},
	})
}

func spectralProblem() generator.Problem {
	return countLinalgVerdicts("Quantas dessas afirmações sobre o teorema espectral são verdadeiras?", []linalgVerdict{
		{"Uma matriz simétrica real tem apenas autovalores reais", true, "a simetria exclui autovalores não reais"},
		{"Uma matriz simétrica real tem uma base ortonormal de autovetores", true, "este é o conteúdo do teorema espectral"},
		{"Uma matriz simétrica real pode ser escrita Q D Q transposta com Q ortogonal", true, "diagonalização ortogonal"},
		{"Autovetores pertencentes a autovalores distintos de uma matriz simétrica são ortogonais", true, "a simetria força o produto interno a se anular"},
		{"Uma matriz simétrica é igual à sua transposta", true, "essa é a definição"},
		{"O teorema espectral se aplica a toda matriz simétrica real", true, "incluindo matrizes com autovalores repetidos"},
		{"Uma matriz simétrica com autovalores repetidos ainda pode ser diagonalizada", true, "os autoespaços são completos"},
		{"Uma matriz simétrica com autovalores 2 e 3 é positiva definida", true, "ambos os autovalores são positivos"},
		{"Toda matriz simétrica é invertível", false, "a matriz nula é simétrica e singular"},
		{"Autovetores de uma matriz simétrica são sempre paralelos", false, "eles são ortogonais para autovalores distintos"},
		{"Uma matriz simétrica deve ter autovalores distintos", false, "a identidade é um contraexemplo"},
		{"Uma matriz simétrica real pode ter autovalores não reais", false, "seus autovalores são sempre reais"},
		{"Apenas matrizes diagonais são ortogonalmente diagonalizáveis", false, "toda matriz simétrica é"},
		{"Toda matriz simétrica é positiva definida", false, "a matriz nula não é"},
		{"O teorema espectral exige que a matriz seja triangular", false, "a simetria é a hipótese"},
		{"Uma matriz simétrica não pode ter autovalor repetido", false, "a identidade repete seu autovalor"},
	})
}

func definiteProblem() generator.Problem {
	return countLinalgVerdicts("Quantas dessas afirmações sobre formas quadráticas são verdadeiras?", []linalgVerdict{
		{"Uma matriz simétrica é positiva definida exatamente quando todos os seus autovalores são positivos", true, "a forma é uma soma de quadrados ponderados pelos autovalores"},
		{"A forma x^2 + y^2 é positiva definida", true, "ela se anula apenas na origem"},
		{"A forma x^2 - y^2 é indefinida", true, "ela assume ambos os sinais"},
		{"Uma matriz simétrica 2 por 2 é positiva definida exatamente quando a é positivo e ac - b^2 é positivo", true, "critério de Sylvester para os menores principais"},
		{"As curvas de nível de uma forma positiva definida são elipses", true, "a forma é limitada inferiormente longe da origem"},
		{"Uma matriz simétrica é negativa definida exatamente quando todos os seus autovalores são negativos", true, "aplique o teste de positiva definida à negativa"},
		{"A matriz identidade é positiva definida", true, "seus autovalores são todos 1"},
		{"Uma matriz diagonal com entradas diagonais positivas é positiva definida", true, "ela é uma soma de quadrados positivos"},
		{"Uma matriz simétrica é positiva definida exatamente quando todas as suas entradas são positivas", false, "sinais fora da diagonal ainda podem deixar a forma indefinida"},
		{"Um determinante zero implica que a matriz é positiva definida", false, "um autovalor nulo descarta a definitude"},
		{"Uma matriz positiva definida pode ter um autovalor negativo", false, "todos os autovalores devem ser positivos"},
		{"A forma x^2 + y^2 é indefinida", false, "ela nunca assume valores negativos"},
		{"A forma x^2 - y^2 é definida positiva", false, "ela assume valores negativos"},
		{"Um determinante positivo por si só implica que uma matriz 2 por 2 é definida positiva", false, "ambos os menores principais devem ser positivos"},
		{"Matrizes definidas positivas são sempre singulares", false, "autovalores positivos tornam a matriz invertível"},
		{"Os conjuntos de nível de uma forma definida positiva são hipérboles", false, "eles são curvas fechadas limitadas"},
	})
}

func cayleyHamiltonProblem() generator.Problem {
	return countLinalgVerdicts("Quantas dessas afirmações sobre o teorema de Cayley-Hamilton são verdadeiras?", []linalgVerdict{
		{"Toda matriz quadrada satisfaz seu próprio polinômio característico", true, "esse é o teorema"},
		{"O polinômio característico de uma matriz n por n tem grau n", true, "o determinante se expande com n fatores"},
		{"Uma matriz com polinômio característico lambda^2 - 5 lambda + 6 satisfaz A^2 - 5A + 6I = 0", true, "substitua A por lambda"},
		{"O polinômio minimal divide o polinômio característico", true, "Cayley-Hamilton força a divisibilidade"},
		{"Cayley-Hamilton reduz potências de A a combinações de I até A elevado a n-1", true, "a relação resolve para a potência mais alta"},
		{"Cayley-Hamilton vale para matrizes que não são diagonalizáveis", true, "nenhuma hipótese de diagonalizabilidade"},
		{"Cayley-Hamilton pode calcular uma inversa quando o determinante é não nulo", true, "fatore A da relação"},
		{"O traço e o determinante aparecem nos coeficientes do polinômio característico", true, "a menos de sinais e posição"},
		{"Cayley-Hamilton diz que toda matriz é diagonalizável", false, "ele não diz nada sobre diagonalizabilidade"},
		{"O polinômio minimal sempre é igual ao polinômio característico", false, "ele apenas o divide em geral"},
		{"O polinômio característico de uma matriz 3 por 3 tem grau 9", false, "o grau é igual ao tamanho, 3"},
		{"Cayley-Hamilton só vale para matrizes simétricas", false, "ele vale para toda matriz quadrada"},
		{"Cayley-Hamilton implica que toda matriz é invertível", false, "matrizes singulares também o satisfazem"},
		{"O polinômio minimal tem grau maior que o polinômio característico", false, "ele divide o polinômio característico"},
		{"Cayley-Hamilton diz que A é igual à sua transposta", false, "isso é simetria, não o teorema"},
		{"O grau do polinômio característico é igual ao número de entradas não nulas", false, "é igual ao tamanho da matriz"},
	})
}
