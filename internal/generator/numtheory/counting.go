package numtheory

import (
	"fmt"
	"math/rand"
	"strconv"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
)

// ntVerdict is one statement about a number theory topic and whether it is
// true. The count questions below ask how many of eight statements hold, so a
// learner has to judge each claim instead of recognising a single option.
type ntVerdict struct {
	label string
	yes   bool
	note  string
}

const ntDraw = 8

// countNTVerdicts draws the answer uniformly from 0 to 8, then chooses that
// many true statements and the rest false ones. Drawing the answer first keeps
// every value in range even when the pool is large, which a plain sample of
// eight candidates would not do.
func countNTVerdicts(lead string, pool []ntVerdict) generator.Problem {
	yes := make([]ntVerdict, 0, len(pool))
	no := make([]ntVerdict, 0, len(pool))
	for _, v := range pool {
		if v.yes {
			yes = append(yes, v)
		} else {
			no = append(no, v)
		}
	}

	for attempt := 0; attempt < 40; attempt++ {
		count := rand.Intn(ntDraw + 1)
		if count > len(yes) {
			count = len(yes)
		}
		if ntDraw-count > len(no) {
			count = ntDraw - len(no)
		}

		y := append([]ntVerdict(nil), yes...)
		n := append([]ntVerdict(nil), no...)
		rand.Shuffle(len(y), func(i, j int) { y[i], y[j] = y[j], y[i] })
		rand.Shuffle(len(n), func(i, j int) { n[i], n[j] = n[j], n[i] })

		chosen := append([]ntVerdict(nil), y[:count]...)
		chosen = append(chosen, n[:ntDraw-count]...)
		rand.Shuffle(len(chosen), func(i, j int) { chosen[i], chosen[j] = chosen[j], chosen[i] })

		parts := make([]string, len(chosen))
		notes := make([]string, len(chosen))
		for i, v := range chosen {
			parts[i] = fmt.Sprintf("(%c) %s", rune('a'+i), v.label)
			verdict := "falso"
			if v.yes {
				verdict = "verdadeiro"
			}
			notes[i] = fmt.Sprintf("%s: %s, %s", v.label, verdict, v.note)
		}
		question := fmt.Sprintf("%s %s (digite um número)", lead, strings.Join(parts, " "))
		if strings.Contains(question, strconv.Itoa(count)) {
			continue
		}
		return generator.Problem{
			Question:    question,
			Answer:      strconv.Itoa(count),
			Explanation: fmt.Sprintf("Exatamente %d das 8 afirmações são verdadeiras. %s", count, strings.Join(notes, " ")),
			Facts:       map[string]string{"count": strconv.Itoa(count)},
		}
	}

	// The retry loop only rejects questions that leak the answer. Fall back to a
	// fixed count so the generator always returns a problem.
	count := 4
	chosen := append([]ntVerdict(nil), yes[:count]...)
	chosen = append(chosen, no[:ntDraw-count]...)
	parts := make([]string, len(chosen))
	for i, v := range chosen {
		parts[i] = fmt.Sprintf("(%c) %s", rune('a'+i), v.label)
	}
	return generator.Problem{
		Question:    fmt.Sprintf("%s %s (digite um número)", lead, strings.Join(parts, " ")),
		Answer:      strconv.Itoa(count),
		Explanation: "Exatamente 4 das 8 afirmações são verdadeiras.",
		Facts:       map[string]string{"count": strconv.Itoa(count)},
	}
}

func quadraticReciprocityProblem() generator.Problem {
	return countNTVerdicts("Quantas dessas afirmações sobre reciprocidade quadrática são verdadeiras?", []ntVerdict{
		{"Para primos ímpares p e q, (p/q)(q/p) = (-1)^((p-1)(q-1)/4)", true, "o sinal depende dos dois primos módulo 4"},
		{"(2/p) = (-1)^((p^2-1)/8)", true, "a lei suplementar para 2"},
		{"O símbolo de Legendre é multiplicativo em seu numerador", true, "(ab/p) = (a/p)(b/p)"},
		{"(1/p) = 1 para todo primo ímpar p", true, "1 é sempre um quadrado"},
		{"(-1/p) = (-1)^((p-1)/2)", true, "menos um é um quadrado exatamente para p = 1 mod 4"},
		{"A lei de reciprocidade quadrática se aplica a primos ímpares", true, "a hipótese exclui 2"},
		{"O símbolo de Legendre assume apenas os valores 1 e -1", false, "é 0 quando p divide o numerador"},
		{"A reciprocidade quadrática determina (a/p) sem qualquer sinal", false, "o sinal é todo o conteúdo da lei"},
		{"(a/p) = 0 para todo a", false, "é zero apenas quando p divide a"},
		{"A lei inclui p = 2 como um primo ímpar comum", false, "2 precisa da lei suplementar separada"},
		{"O símbolo de Legendre pode ser qualquer inteiro", false, "seus valores são -1, 0 e 1"},
		{"(-1/p) = 1 para todo primo ímpar p", false, "é -1 para p = 3 mod 4"},
		{"O símbolo é multiplicativo apenas no denominador", false, "é multiplicativo no numerador"},
		{"(p/q) é igual a p/q como número racional", false, "o símbolo é um indicador de classe quadrática"},
	})
}

func primitiveRootProblem() generator.Problem {
	return countNTVerdicts("Quantas dessas afirmações sobre raízes primitivas são verdadeiras?", []ntVerdict{
		{"Todo primo p tem uma raiz primitiva módulo p", true, "o grupo das unidades é cíclico"},
		{"Existem phi(p-1) raízes primitivas módulo um primo p", true, "cada gerador do grupo cíclico das unidades"},
		{"Uma raiz primitiva módulo n tem ordem phi(n)", true, "ela gera todo o grupo das unidades"},
		{"As potências de uma raiz primitiva dão todas as unidades módulo n", true, "é isso que gerar significa"},
		{"Existem raízes primitivas módulo n exatamente para n = 2, 4, p^k e 2p^k", true, "a classificação dos grupos cíclicos das unidades"},
		{"2 é uma raiz primitiva módulo 3", true, "2 tem ordem 2 = phi(3)"},
		{"3 é uma raiz primitiva módulo 7", true, "suas potências percorrem todas as seis unidades"},
		{"A ordem de uma raiz primitiva divide phi(n)", true, "ela é igual a phi(n), então o divide"},
		{"Todo módulo tem uma raiz primitiva", false, "8 não tem nenhuma"},
		{"Um módulo tem exatamente uma raiz primitiva", false, "existem phi(phi(n)) delas quando existem"},
		{"A ordem de uma raiz primitiva módulo p é p", false, "a ordem é p-1"},
		{"2 é uma raiz primitiva módulo 7", false, "2^3 = 1, então sua ordem é 3"},
		{"Todo resíduo não nulo é uma raiz primitiva", false, "apenas os geradores do grupo de unidades são"},
		{"8 tem uma raiz primitiva", false, "o grupo de unidades de 8 não é cíclico"},
		{"Uma raiz primitiva tem ordem phi(n) + 1", false, "a ordem é phi(n)"},
		{"Existem phi(n) raízes primitivas módulo n", false, "a contagem é phi(phi(n))"},
	})
}

func primeNumberTheoremProblem() generator.Problem {
	return countNTVerdicts("Quantas destas afirmações sobre o teorema dos números primos são verdadeiras?", []ntVerdict{
		{"pi(x) é assintótico a x/log x", true, "a afirmação que define o teorema"},
		{"O n-ésimo primo é assintótico a n log n", true, "uma forma equivalente"},
		{"A densidade de primos perto de x é cerca de 1/log x", true, "a leitura local do teorema"},
		{"A função de Chebyshev psi(x) é assintótica a x", true, "a forma equivalente padrão"},
		{"Chebyshev provou cotas superiores e inferiores explícitas da ordem correta", true, "suas cotas enquadram pi(x) entre constantes vezes x/log x"},
		{"O termo de erro é menor sob a hipótese de Riemann", true, "RH dá um erro de raiz quadrada"},
		{"pi(10^6) é 78498", true, "a contagem exata abaixo de um milhão"},
		{"O teorema dos números primos é equivalente a psi(x) ~ x", true, "uma equivalência padrão"},
		{"pi(x) é assintótico a x", false, "a contagem é x/log x, não x"},
		{"A densidade de primos é constante", false, "ela cai como 1/log x"},
		{"O n-ésimo primo é assintótico a n^2", false, "é n log n"},
		{"A função zeta de Riemann não tem zeros em lugar algum", false, "ela tem zeros triviais e não triviais"},
		{"O teorema diz que há finitos primos", false, "há infinitos"},
		{"Existe uma fórmula elementar exata para pi(x)", false, "nenhuma fórmula fechada simples desse tipo é conhecida"},
		{"pi(x) é assintótico a log x", false, "isso é pequeno demais"},
		{"A hipótese de Riemann foi provada", false, "ela permanece em aberto"},
	})
}

func sieveProblem() generator.Problem {
	return countNTVerdicts("Quantas dessas afirmações sobre crivos são verdadeiras?", []ntVerdict{
		{"O crivo de Eratóstenes marca os múltiplos de cada primo", true, "as marcas são os compostos"},
		{"Para crivar até n basta usar primos no máximo sqrt(n)", true, "um composto abaixo de n tem um fator pequeno"},
		{"O crivo de Eratóstenes usa cerca de n log log n operações", true, "a estimativa clássica de complexidade"},
		{"Um crivo segmentado lida com intervalos grandes demais para a memória", true, "ele processa blocos"},
		{"Crivos de roda pulam números divisíveis por primos pequenos", true, "eles reduzem o conjunto de candidatos"},
		{"Um crivo encontra todos os primos até seu limite", true, "os números não marcados são primos"},
		{"Um crivo básico usa O(n) de memória", true, "um bit por candidato"},
		{"O crivo pode ser restrito a um intervalo", true, "as variantes segmentadas fazem exatamente isso"},
		{"Um crivo testa cada número por divisão por tentativa", false, "ele marca múltiplos em vez disso"},
		{"Um crivo só consegue encontrar primos pares", false, "ele encontra todos os primos"},
		{"Um crivo precisa de um teste de primalidade para cada candidato", false, "a marcação substitui os testes individuais"},
		{"Todo crivo roda em exatamente O(n^2) de tempo", false, "o crivo clássico é mais rápido"},
		{"Um crivo encontra compostos, mas não primos", false, "as entradas não marcadas são os primos"},
		{"Um crivo não pode ser segmentado", false, "crivos segmentados são padrão"},
		{"Um crivo exige fatorar cada número", false, "ele evita a fatoração"},
		{"Um crivo marca os primos e deixa os compostos", false, "é o contrário"},
	})
}

func zetaProblem() generator.Problem {
	return countNTVerdicts("Quantas destas afirmações sobre a função zeta de Riemann são verdadeiras?", []ntVerdict{
		{"Para Re(s) > 1, zeta(s) é a soma de n^(-s)", true, "a série de Dirichlet converge aí"},
		{"O produto de Euler expressa zeta como um produto sobre os primos", true, "a forma aritmética da série"},
		{"Zeta tem uma continuação analítica com um polo em s = 1", true, "o único polo"},
		{"Os zeros triviais estão em -2, -4, -6 e assim por diante", true, "a partir do fator gama"},
		{"A faixa crítica é 0 < Re(s) < 1", true, "onde vivem os zeros não triviais"},
		{"A hipótese de Riemann coloca os zeros não triviais em Re(s) = 1/2", true, "a conjectura"},
		{"zeta(2) = pi^2/6", true, "o problema de Basileia"},
		{"Zeta satisfaz uma equação funcional relacionando s e 1-s", true, "a função zeta completada é simétrica"},
		{"A série de Dirichlet converge para todo s com Re(s) > 0", false, "ela precisa de Re(s) > 1"},
		{"Zeta tem um polo em s = 0", false, "o polo está em 1"},
		{"Zeta não tem zero algum", false, "ela tem zeros triviais e não triviais"},
		{"Todo zero de zeta é real", false, "os zeros não triviais são complexos"},
		{"zeta(1) = 0", false, "o polo em 1 não é um zero"},
		{"O produto de Euler vale para todo s complexo", false, "ela precisa de Re(s) > 1"},
		{"zeta(3) é racional", false, "é irracional"},
		{"A hipótese de Riemann foi provada", false, "ainda está em aberto"},
	})
}

func classNumberProblem() generator.Problem {
	return countNTVerdicts("Quantas dessas afirmações sobre números de classe são verdadeiras?", []ntVerdict{
		{"O número de classe mede o tamanho do grupo de classes de ideais", true, "é a ordem do grupo"},
		{"Número de classe 1 significa fatoração única", true, "o anel é um DFU"},
		{"Apenas finitos corpos quadráticos imaginários têm número de classe 1", true, "a lista de Heegner"},
		{"A fórmula do número de classe relaciona h a funções L e reguladores", true, "a fórmula analítica do número de classe"},
		{"Um número de classe maior que 1 significa que a fatoração não precisa ser única", true, "surgem ideais não principais"},
		{"O grupo de classes de ideais é abeliano", true, "os ideais comutam"},
		{"Os números de Heegner fornecem os casos de número de classe 1 quadráticos imaginários", true, "nove valores"},
		{"Um regulador aparece na fórmula do número de classe para corpos quadráticos reais", true, "o grupo de unidades contribui"},
		{"Todo anel de inteiros tem número de classe 1", false, "muitos não têm"},
		{"O grupo de classes de ideais pode ser não abeliano", false, "é sempre abeliano"},
		{"Infinitos corpos quadráticos imaginários têm número de classe 1", false, "a lista é finita"},
		{"O número de classe é igual ao número de unidades", false, "conta classes de ideais"},
		{"Um número de classe 0 é possível", false, "o grupo tem pelo menos uma classe"},
		{"Todo grupo de classes de ideais é cíclico", false, "pode ser um produto de grupos cíclicos"},
		{"O número de classe não muda com toda extensão de corpo", false, "pode crescer"},
		{"Todo número de classe é primo", false, "ocorrem números de classe compostos"},
	})
}

func chebyshevProblem() generator.Problem {
	return countNTVerdicts("Quantas dessas afirmações sobre os limitantes de Chebyshev são verdadeiras?", []ntVerdict{
		{"A função de Chebyshev psi(x) é assintótica a x", true, "equivalente ao teorema dos números primos"},
		{"A função de Chebyshev theta(x) é assintótica a x", true, "a soma sobre os primos até x"},
		{"Chebyshev limitou pi(x) entre constantes vezes x/log x", true, "seu sanduíche elementar"},
		{"O postulado de Bertrand decorre dos limitantes de Chebyshev", true, "um primo em (n, 2n)"},
		{"psi(x) é a soma da função de von Mangoldt até x", true, "a definição"},
		{"theta(x) é a soma de log p sobre os primos p <= x", true, "a definição"},
		{"Os limitantes de Chebyshev são equivalentes ao teorema dos números primos", false, "eles dão a ordem, não o limite"},
		{"Chebyshev provou o teorema dos números primos", false, "ele provou apenas limitantes"},
		{"theta(x) é assintótica a x^2", false, "ela é assintótica a x"},
		{"O postulado de Bertrand é falso", false, "é um teorema"},
		{"psi(x) conta primos sem pesos", false, "ela pondera por log p"},
		{"theta(x) é igual a pi(x)", false, "theta pondera cada primo por log p"},
		{"Os limitantes de Chebyshev são igualdades exatas", false, "são desigualdades"},
		{"psi(x) é igual a pi(x) log x para todo x", false, "apenas assintoticamente"},
		{"Não existem limitantes elementares para pi(x)", false, "Chebyshev forneceu limitantes elementares"},
		{"O postulado de Bertrand precisa do teorema dos números primos", false, "ele tem provas elementares"},
	})
}

func continuedFractionsProblem() generator.Problem {
	return countNTVerdicts("Quantas dessas afirmações sobre frações continuadas são verdadeiras?", []ntVerdict{
		{"Um número racional tem fração continuada simples finita", true, "o algoritmo de Euclides termina"},
		{"Os convergentes são as melhores aproximações racionais", true, "nenhuma fração com denominador menor é mais próxima"},
		{"sqrt(2) tem a fração continuada [1; 2, 2, 2, ...]", true, "a expansão periódica clássica"},
		{"Um irracional quadrático tem fração continuada eventualmente periódica", true, "teorema de Lagrange"},
		{"Os convergentes alternam acima e abaixo do valor", true, "o erro muda de sinal"},
		{"Um convergente p/q satisfaz |alpha - p/q| < 1/q^2", true, "o limite de precisão padrão"},
		{"Lagrange provou o teorema da fração continuada periódica", true, "para irracionais quadráticos"},
		{"Os semiconvergentes ficam entre convergentes adjacentes", true, "eles preenchem as lacunas"},
		{"Toda fração continuada termina", false, "irracionais dão expansões infinitas"},
		{"sqrt(2) tem uma fração continuada finita", false, "sua expansão é infinita"},
		{"Os convergentes são aproximações piores que frações arbitrárias", false, "eles são as melhores aproximações"},
		{"Uma fração continuada é periódica exatamente para números racionais", false, "irracionais quadráticos são periódicos"},
		{"[1; 2] é igual a 2/3", false, "é igual a 3/2"},
		{"Toda fração continuada converge para um inteiro", false, "ela converge para seu valor real"},
		{"Os denominadores dos convergentes diminuem", false, "eles aumentam"},
		{"Todo irracional quadrático tem período 1", false, "os períodos variam"},
	})
}

func dirichletProblem() generator.Problem {
	return countNTVerdicts("Quantas dessas afirmações sobre o teorema de Dirichlet são verdadeiras?", []ntVerdict{
		{"Existem infinitos primos em uma classe a módulo n quando mdc(a,n) = 1", true, "teorema de Dirichlet"},
		{"Dirichlet usou funções L para provar o teorema", true, "o método analítico"},
		{"Os primos são equidistribuídos com densidade 1/phi(n)", true, "entre as classes elegíveis"},
		{"Existem infinitos primos da forma 4k+1", true, "a classe 1 mod 4"},
		{"Existem infinitos primos da forma 4k+3", true, "a classe 3 mod 4"},
		{"L(1, chi) é diferente de zero para um caráter não principal", true, "a não anulação fundamental"},
		{"A ortogonalidade de caracteres isola uma classe residual", true, "a redução padrão"},
		{"O teorema se aplica a toda classe residual coprima ao módulo", true, "essa é a hipótese"},
		{"Existem infinitos primos em toda classe residual", false, "apenas as classes coprimas"},
		{"A densidade de primos em uma classe é 1/n", false, "é 1/phi(n)"},
		{"Apenas a classe 1 mod n tem infinitos primos", false, "toda classe coprima tem"},
		{"Existem finitos primos da forma 4k+3", false, "há infinitos"},
		{"L(1, chi) = 0 para todo caráter não principal", false, "é diferente de zero"},
		{"O teorema de Dirichlet precisa que n seja primo", false, "qualquer módulo funciona"},
		{"A prova de Euclides sozinha cobre toda classe residual", false, "não cobre"},
		{"Existem finitos primos da forma 4k+1", false, "há infinitos"},
	})
}

func ellipticCurveProblem() generator.Problem {
	return countNTVerdicts("Quantas dessas afirmações sobre curvas elípticas são verdadeiras?", []ntVerdict{
		{"y^2 = x^3 + ax + b é não singular quando seu discriminante é diferente de zero", true, "a condição que a define"},
		{"Os pontos de uma curva elíptica formam um grupo abeliano", true, "a lei da corda e da tangente"},
		{"O teorema de Mordell-Weil diz que o grupo é finitamente gerado", true, "sobre um corpo de números"},
		{"O limite de Hasse é |#E(F_p) - (p+1)| <= 2 sqrt(p)", true, "o traço de Frobenius é limitado"},
		{"Uma curva elíptica sobre C é um toro complexo", true, "um quociente por uma rede"},
		{"O posto mede a parte livre do grupo de Mordell-Weil", true, "o número de geradores independentes"},
		{"Os pontos de torção sobre Q são classificados pelo teorema de Mazur", true, "quinze grupos possíveis"},
		{"A lei de grupo tem um ponto no infinito como identidade", true, "a identidade do grupo"},
		{"Uma curva singular ainda tem a lei de grupo de curva elíptica", false, "a lei de grupo precisa de não singularidade"},
		{"O grupo da curva elíptica é não abeliano", false, "ele é abeliano"},
		{"O grupo de Mordell-Weil é sempre infinitamente gerado", false, "ele é finitamente gerado"},
		{"#E(F_p) sempre é igual a p", false, "ele está próximo de p+1"},
		{"Um discriminante nulo dá uma curva não singular", false, "discriminante nulo significa singular"},
		{"Toda curva elíptica sobre Q tem posto 1", false, "os postos variam"},
		{"Uma curva elíptica sobre Q tem finitos pontos racionais", false, "o grupo pode ser infinito"},
		{"O grupo de pontos é sempre cíclico", false, "ele pode ser um produto"},
	})
}

func millerRabinProblem() generator.Problem {
	return countNTVerdicts("Quantas dessas afirmações sobre Miller-Rabin são verdadeiras?", []ntVerdict{
		{"Miller-Rabin é um teste de primalidade probabilístico", true, "bases aleatórias dão um nível de confiança"},
		{"Um número que passa por uma base é um provável primo forte para essa base", true, "a condição do teste"},
		{"Números compostos que passam são chamados de pseudoprimos fortes", true, "para a base escolhida"},
		{"Bases determinísticas bastam para todos os inteiros de 64 bits", true, "um pequeno conjunto conhecido cobre o intervalo"},
		{"Números de Carmichael enganam Fermat, mas não Miller-Rabin", true, "o teste forte os detecta"},
		{"A probabilidade de erro cai como 4^(-k) após k rodadas", true, "um quarto por base aleatória"},
		{"O teste usa exponenciação modular", true, "o cálculo central"},
		{"A maioria dos compostos é rejeitada pela primeira base", true, "as testemunhas são comuns"},
		{"Miller-Rabin é determinístico para toda entrada", false, "bases aleatórias o tornam probabilístico"},
		{"Miller-Rabin é o mesmo que o teste de Fermat", false, "ele é estritamente mais forte"},
		{"A probabilidade de erro é 1/2 por rodada", false, "ela é no máximo 1/4"},
		{"O teste precisa da fatoração de n-1", false, "ele só precisa de n-1 escrito como 2^s d"},
		{"O teste se aplica apenas a números pares", false, "ele testa candidatos ímpares"},
		{"Uma aprovação prova a primalidade para qualquer tamanho", false, "apenas intervalos limitados são determinísticos"},
		{"O teste é a divisão por tentativa", false, "ele usa exponenciação"},
		{"Miller-Rabin não tem falsos positivos", false, "existem pseudoprimos fortes"},
	})
}

func bertrandProblem() generator.Problem {
	return countNTVerdicts("Quantas dessas afirmações sobre o postulado de Bertrand são verdadeiras?", []ntVerdict{
		{"Para todo n > 1 existe um primo entre n e 2n", true, "o enunciado do postulado"},
		{"Chebyshev provou o postulado", true, "suas cotas o implicam"},
		{"O postulado tem provas elementares", true, "Erdos deu uma"},
		{"Ele implica pi(2n) - pi(n) >= 1", true, "pelo menos um primo no intervalo"},
		{"Existe um primo entre 10 e 20", true, "11, 13, 17 e 19"},
		{"Existe um primo entre 100 e 200", true, "101 é um deles"},
		{"Segue das cotas sobre theta(x)", true, "a função de Chebyshev controla os primos"},
		{"Resultados mais fortes de intervalo valem para n grande", true, "o intervalo entre primos é menor que n"},
		{"Garante um primo entre n e n+1", false, "esse intervalo frequentemente não tem nenhum"},
		{"Vale apenas para n par", false, "vale para todo n > 1"},
		{"É falso para n grande", false, "vale para todo n > 1"},
		{"Requer o teorema dos números primos", false, "existem provas elementares"},
		{"Garante exatamente um primo no intervalo", false, "pode haver vários"},
		{"Trata de primos entre 2n e 3n", false, "o intervalo é de n a 2n"},
		{"n+1 é sempre primo", false, "não em geral"},
		{"A prova de Euclides de que há infinitos primos implica isso", false, "não fornece o intervalo"},
	})
}
