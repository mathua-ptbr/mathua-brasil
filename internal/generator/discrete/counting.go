package discrete

// Counting problems for the discrete mathematics concepts that used to ask a
// recognition question. Each pool holds sixteen statements, eight true and
// eight false. Drawing eight and asking for the number that are true gives
// nine possible answers without ever showing the answer in the stem.

import (
	"fmt"
	"math/rand"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
)

type discreteVerdict struct {
	label string
	yes   bool
	note  string
}

const discreteDraw = 8

func countDiscreteVerdicts(lead string, pool []discreteVerdict) generator.Problem {
	var yes, no []discreteVerdict
	for _, v := range pool {
		if v.yes {
			yes = append(yes, v)
		} else {
			no = append(no, v)
		}
	}
	count := rand.Intn(discreteDraw + 1)
	if count > len(yes) {
		count = len(yes)
	}
	if discreteDraw-count > len(no) {
		count = discreteDraw - len(no)
	}
	rand.Shuffle(len(yes), func(i, j int) { yes[i], yes[j] = yes[j], yes[i] })
	rand.Shuffle(len(no), func(i, j int) { no[i], no[j] = no[j], no[i] })
	chosen := append([]discreteVerdict{}, yes[:count]...)
	chosen = append(chosen, no[:discreteDraw-count]...)
	rand.Shuffle(len(chosen), func(i, j int) { chosen[i], chosen[j] = chosen[j], chosen[i] })

	parts := make([]string, 0, len(chosen))
	notes := make([]string, 0, len(chosen))
	for i, v := range chosen {
		parts = append(parts, fmt.Sprintf("(%c) %s", 'a'+i, v.label))
		verdict := "não"
		if v.yes {
			verdict = "sim"
		}
		notes = append(notes, fmt.Sprintf("%s: %s, %s", v.label, verdict, v.note))
	}
	return generator.Problem{
		Question:    fmt.Sprintf("%s %s (digite um número)", lead, strings.Join(parts, " ")),
		Answer:      fmt.Sprintf("%d", count),
		Explanation: fmt.Sprintf("Exatamente %d das oito afirmações são verdadeiras. %s", count, strings.Join(notes, " ")),
		Facts:       map[string]string{"count": fmt.Sprintf("%d", count)},
	}
}

func setOperationsProblem() generator.Problem {
	return countDiscreteVerdicts(
		"Quantas dessas identidades de conjuntos valem para todos os conjuntos A, B e C?",
		[]discreteVerdict{
			{"A união B = B união A", true, "a união é comutativa"},
			{"A interseção B = B interseção A", true, "a interseção é comutativa"},
			{"A união (B interseção C) = (A união B) interseção (A união C)", true, "a união distribui sobre a interseção"},
			{"A interseção (B união C) = (A interseção B) união (A interseção C)", true, "a interseção distribui sobre a união"},
			{"A menos B = A interseção complemento de B", true, "a diferença é a interseção com o complemento"},
			{"(complemento de A) complemento = A", true, "complemento duplo"},
			{"A é subconjunto de A união B", true, "uma união contém ambas as partes"},
			{"(A união B) complemento = complemento de A interseção complemento de B", true, "De Morgan"},
			{"A união B = A interseção B", false, "somente quando A = B"},
			{"A menos B = B menos A", false, "a diferença não é simétrica"},
			{"A união o conjunto vazio = o conjunto vazio", false, "a união é A"},
			{"A interseção complemento de A = A", false, "a interseção é vazia"},
			{"(A interseção B) complemento = complemento de A interseção complemento de B", false, "o dual usa união"},
			{"A é um subconjunto de A interseção B", false, "não, a menos que A seja um subconjunto de B"},
			{"A união A complemento = o conjunto vazio", false, "a união é o universo"},
			{"A menos A = A", false, "a diferença é vazia"},
		})
}

func inductionProblem() generator.Problem {
	return countDiscreteVerdicts(
		"Quantas dessas afirmações sobre indução matemática são verdadeiras?",
		[]discreteVerdict{
			{"Uma prova por indução começa com um caso base", true, "o caso base ancora a cadeia"},
			{"O passo indutivo assume P(k) e prova P(k+1)", true, "indução comum"},
			{"A indução pode provar uma afirmação para todo número natural", true, "a conclusão cobre todos os n"},
			{"A indução forte pode assumir P(j) para todo j até k", true, "indução completa"},
			{"A indução forte e a indução comum têm a mesma força", true, "cada uma prova a outra"},
			{"O princípio da boa ordenação é equivalente à indução", true, "uma equivalência padrão"},
			{"Um caso base falso pode tornar o passo indutivo inútil", true, "a cadeia nunca começa"},
			{"A indução pode provar que 1 + ... + n = n(n+1)/2", true, "um exemplo padrão"},
			{"O passo indutivo assume P(k+1) e prova P(k)", false, "a direção está invertida"},
			{"Um caso base é opcional em uma prova por indução", false, "sem ele a cadeia não tem início"},
			{"A indução só pode provar afirmações sobre conjuntos finitos", false, "ela prova afirmações sobre todos os naturais"},
			{"A indução forte precisa de um caso base separado para cada k", false, "um caso base ou alguns poucos bastam"},
			{"A indução não pode provar desigualdades", false, "muitas desigualdades são provadas por indução"},
			{"Se o passo indutivo vale, então a afirmação é sempre verdadeira", false, "o caso base também é necessário"},
			{"A indução exige que a afirmação valha para inteiros negativos", false, "a forma usual começa em um inteiro fixo"},
			{"O passo indutivo sozinho prova o caso base", false, "o caso base é separado"},
		})
}

func equivalenceProblem() generator.Problem {
	return countDiscreteVerdicts(
		"Quantas dessas equivalências proposicionais são válidas?",
		[]discreteVerdict{
			{"P implica Q é equivalente a não P ou Q", true, "implicação material"},
			{"não (P e Q) é equivalente a não P ou não Q", true, "De Morgan"},
			{"não (P ou Q) é equivalente a não P e não Q", true, "De Morgan"},
			{"P se e somente se Q é equivalente a (P implica Q) e (Q implica P)", true, "definição do bicondicional"},
			{"P implica Q é equivalente a não Q implica não P", true, "contrapositive"},
			{"não não P é equivalente a P", true, "dupla negação"},
			{"P ou P é equivalente a P", true, "idempotence"},
			{"P e P é equivalente a P", true, "idempotence"},
			{"P implica Q é equivalente a Q implica P", false, "essa é a recíproca"},
			{"P e Q é equivalente a P ou Q", false, "eles diferem quando exatamente um é verdadeiro"},
			{"não (P implica Q) é equivalente a P e Q", false, "é P e não Q"},
			{"P se e somente se Q é equivalente a P e Q", false, "ambos falsos também satisfazem o bicondicional"},
			{"P ou não P é equivalente a P", false, "é uma tautologia"},
			{"não (P implica Q) é equivalente a não P ou Q", false, "essa é a própria implicação"},
			{"P implica Q é equivalente a P e Q", false, "a implicação é mais fraca"},
			{"P se e somente se Q é equivalente a P ou Q", false, "o bicondicional é mais forte"},
		})
}

func relationsProblem() generator.Problem {
	return countDiscreteVerdicts(
		"Quantas dessas afirmações sobre relações são verdadeiras?",
		[]discreteVerdict{
			{"A igualdade em um conjunto é uma relação de equivalência", true, "reflexiva, simétrica e transitiva"},
			{"A ordem menor ou igual nos números reais é uma ordem parcial", true, "reflexiva, antissimétrica e transitiva"},
			{"A congruência módulo n é uma relação de equivalência nos inteiros", true, "o exemplo padrão"},
			{"A divisibilidade nos inteiros positivos é uma ordem parcial", true, "reflexiva, antissimétrica e transitiva"},
			{"Toda função de A para B é uma relação de A para B", true, "uma função é uma relação especial"},
			{"A composição de relações é associativa", true, "a composição é associativa"},
			{"A inversa de uma relação de equivalência é uma relação de equivalência", true, "todas as três propriedades são simétricas"},
			{"Uma relação em A é um subconjunto de A vezes A", true, "a definição"},
			{"Toda relação é simétrica", false, "as relações de ordem não são"},
			{"Toda relação reflexiva é uma relação de equivalência", false, "pode falhar na simetria ou na transitividade"},
			{"A ordem menor ou igual nos números reais é uma relação de equivalência", false, "não é simétrica"},
			{"Toda relação simétrica é transitiva", false, "uma relação pode ser apenas simétrica"},
			{"A relação vazia em um conjunto não vazio é reflexiva", false, "nenhum elemento se relaciona consigo mesmo"},
			{"Toda relação é uma função", false, "uma entrada pode ter várias saídas"},
			{"A inversa de uma ordem parcial não precisa ser uma ordem parcial", false, "a inversa é sempre uma ordem parcial"},
			{"Uma relação em A é um subconjunto de A união A", false, "a relação vive no produto"},
		})
}

func eulerianProblem() generator.Problem {
	return countDiscreteVerdicts(
		"Quantas dessas afirmações sobre grafos eulerianos são verdadeiras?",
		[]discreteVerdict{
			{"K_3 tem um circuito euleriano", true, "todo vértice tem grau 2"},
			{"Um grafo conexo com todo vértice de grau par tem um circuito euleriano", true, "teorema de Euler"},
			{"Um grafo conexo com exatamente dois vértices de grau ímpar tem uma trilha euleriana", true, "a trilha percorre entre os vértices ímpares"},
			{"K_5 tem um circuito euleriano", true, "todo vértice tem grau 4"},
			{"Todo grafo ciclo C_n tem um circuito euleriano", true, "o próprio ciclo"},
			{"Um circuito euleriano usa cada aresta exatamente uma vez", true, "a definição"},
			{"Um grafo conexo com quatro vértices de grau ímpar não tem trilha euleriana", true, "uma trilha precisa de zero ou dois vértices ímpares"},
			{"O grafo bipartido completo K_2,2 tem um circuito euleriano", true, "é um ciclo de comprimento 4"},
			{"K_4 tem um circuito euleriano", false, "todo vértice tem grau ímpar 3"},
			{"O caminho A-B-C tem um circuito euleriano", false, "tem dois extremos ímpares"},
			{"Um grafo conexo com exatamente dois vértices de grau ímpar tem um circuito euleriano", false, "ele tem uma trilha, mas não um circuito"},
			{"Um grafo pode ter exatamente um vértice de grau ímpar", false, "o lema do aperto de mãos proíbe isso"},
			{"Todo grafo euleriano é um grafo completo", false, "ciclos são eulerianos e não completos"},
			{"Uma trilha euleriana deve retornar ao seu vértice inicial", false, "apenas um circuito faz isso"},
			{"Um grafo com uma ponte sempre tem um circuito euleriano", false, "uma ponte bloqueia um circuito"},
			{"K_3,3 tem um circuito euleriano", false, "todos os seis vértices têm grau ímpar 3"},
		})
}

func strongInductionProblem() generator.Problem {
	return countDiscreteVerdicts(
		"Quantas dessas afirmações sobre indução forte são verdadeiras?",
		[]discreteVerdict{
			{"A indução forte assume P(j) para todo j no máximo k", true, "a hipótese forte"},
			{"A indução forte implica a indução comum", true, "a hipótese forte contém P(k)"},
			{"O princípio da boa ordenação é equivalente à indução forte", true, "uma equivalência padrão"},
			{"A indução forte pode provar a fatoração única em primos", true, "dividir n em fatores menores"},
			{"A indução forte pode precisar de mais de um caso base", true, "algumas recorrências precisam de vários valores iniciais"},
			{"A indução forte também é chamada de indução completa", true, "um nome comum"},
			{"Uma prova por indução forte pode dividir k+1 em casos menores", true, "o mecanismo usual"},
			{"A indução comum implica a indução forte", true, "os dois princípios são equivalentes"},
			{"A indução forte assume apenas P(k)", false, "isso é indução comum"},
			{"A indução forte não precisa de caso base", false, "o caso base ainda é necessário"},
			{"A indução forte é mais fraca que a indução comum", false, "elas são equivalentes"},
			{"A indução forte se aplica apenas a conjuntos finitos", false, "ela se aplica a todos os naturais a partir de um ponto inicial"},
			{"A indução forte não pode provar afirmações sobre inteiros", false, "ela é usada em toda a teoria dos números"},
			{"A indução forte exige que a afirmação valha para todos os inteiros", false, "apenas a partir do valor inicial para cima"},
			{"A indução forte assume P(k+1) para provar P(k)", false, "a direção está invertida"},
			{"O caso base da indução forte deve ser k = 0", false, "qualquer inteiro inicial funciona"},
		})
}

func coloringProblem() generator.Problem {
	return countDiscreteVerdicts(
		"Quantas dessas afirmações sobre coloração de grafos são verdadeiras?",
		[]discreteVerdict{
			{"Um grafo é bipartido exatamente quando é 2-colorível", true, "as duas partes são as classes de cores"},
			{"O grafo completo K_n precisa de n cores", true, "todo par é adjacente"},
			{"Um ciclo ímpar precisa de 3 cores", true, "ele não é bipartido"},
			{"Todo grafo planar é 4-colorível", true, "o teorema das quatro cores"},
			{"Toda árvore é 2-colorível", true, "árvores são bipartidas"},
			{"O grafo bipartido completo K_m,n tem número cromático 2", true, "para m e n positivos"},
			{"O número de clique é um limite inferior para o número cromático", true, "uma clique precisa de cores distintas"},
			{"O número cromático é pelo menos o número de clique", true, "o mesmo fato"},
			{"Todo grafo é 2-colorível", false, "ciclos ímpares não são"},
			{"O grafo completo K_n tem número cromático 2 para n pelo menos 3", false, "ele precisa de n cores"},
			{"Todo ciclo par precisa de 3 cores", false, "um ciclo par é 2-colorível"},
			{"Três cores sempre bastam", false, "grafos completos precisam de mais"},
			{"Todo grafo planar precisa de 5 cores", false, "quatro sempre bastam"},
			{"O número cromático é igual ao número de vértices", false, "apenas para grafos completos"},
			{"Todo grafo bipartido precisa de 3 cores", false, "grafos bipartidos precisam de 2"},
			{"O número cromático é sempre menor que o número de clique", false, "ele é pelo menos o número de clique"},
		})
}

func contradictionProblem() generator.Problem {
	return countDiscreteVerdicts(
		"Quantas dessas afirmações sobre prova por contradição são verdadeiras?",
		[]discreteVerdict{
			{"Uma prova por contradição assume não P", true, "a negação do objetivo"},
			{"Deduzir Q e não Q a partir de não P prova P", true, "a regra da contradição"},
			{"A prova de que a raiz quadrada de 2 é irracional geralmente é por contradição", true, "suponha uma fração irredutível"},
			{"A prova de Euclides de que existem infinitos primos é por contradição", true, "suponha uma lista finita"},
			{"A contradição prova P mostrando que não P implica Q e não Q", true, "a forma lógica"},
			{"Uma prova por contradição pode usar qualquer consequência falsa de não P", true, "qualquer contradição é suficiente"},
			{"Se não P é impossível, então P é verdadeiro", true, "lógica clássica"},
			{"A prova por contradição é um método de prova clássico válido", true, "é padrão"},
			{"Uma prova por contradição assume P", false, "ela assume a negação"},
			{"A prova por contrapositiva é o mesmo que a prova por contradição", false, "são métodos diferentes"},
			{"A prova por contradição exige um contraexemplo", false, "uma contradição é suficiente"},
			{"Uma prova por contradição prova não P", false, "ela prova P"},
			{"Deduzir P a partir de P é uma prova por contradição", false, "não há contradição"},
			{"A contradição é inválida na lógica clássica", false, "é uma regra clássica fundamental"},
			{"Toda prova por contradição também é uma prova direta", false, "os métodos diferem"},
			{"Uma prova por contradição deve assumir Q e deduzir P", false, "ela assume não P"},
		})
}

func inferenceProblem() generator.Problem {
	return countDiscreteVerdicts(
		"Quantas dessas regras de inferência são válidas?",
		[]discreteVerdict{
			{"De P e P implica Q, inferir Q", true, "modus ponens"},
			{"De P implica Q e não Q, inferir não P", true, "modus tollens"},
			{"De P implica Q e Q implica R, inferir P implica R", true, "silogismo hipotético"},
			{"De P ou Q e não P, inferir Q", true, "silogismo disjuntivo"},
			{"De P, inferir P ou Q", true, "addition"},
			{"De P e Q, inferir P", true, "simplification"},
			{"De P e Q infere P e Q", true, "conjunction"},
			{"De P se e somente se Q e P infere Q", true, "eliminação do bicondicional"},
			{"De P implica Q e Q infere P", false, "afirmação do consequente"},
			{"De P implica Q e não P infere não Q", false, "negação do antecedente"},
			{"De P ou Q e P infere não Q", false, "ambos podem ser verdadeiros"},
			{"De P implica Q infere Q implica P", false, "essa é a recíproca"},
			{"De não (P e Q) infere não P e não Q", false, "pelo menos um é falso, não ambos"},
			{"De P implica Q e Q implica P infere P e Q", false, "ambos podem ser falsos"},
			{"De P ou Q infere P", false, "Q pode ser o disjunto verdadeiro"},
			{"De P implica Q e P infere não Q", false, "modus ponens dá Q"},
		})
}

func predicatesProblem() generator.Problem {
	return countDiscreteVerdicts(
		"Quantas dessas proposições da lógica de predicados são verdadeiras?",
		[]discreteVerdict{
			{"Para todo x P(x) implica P(a) para qualquer a no domínio", true, "instanciação universal"},
			{"não para todo x P(x) é equivalente a existe x não P(x)", true, "negação de quantificador"},
			{"não existe x P(x) é equivalente a para todo x não P(x)", true, "negação de quantificador"},
			{"Existe x com P(x) e Q(x) implica existe x P(x) e existe x Q(x)", true, "a mesma testemunha serve para ambos"},
			{"Para todo x P(x) implica existe x P(x) quando o domínio é não vazio", true, "uma afirmação universal tem uma testemunha"},
			{"Existe x para todo y R(x,y) implica para todo y existe x R(x,y)", true, "o mesmo x funciona para todo y"},
			{"Para todo x (P(x) e Q(x)) implica para todo x P(x)", true, "eliminação da conjunção sob um universal"},
			{"Para todo x P(x) e para todo x (P(x) implica Q(x)) implicam para todo x Q(x)", true, "modus ponens universal"},
			{"Para todo x existe y R(x,y) implica existe y para todo x R(x,y)", false, "a testemunha pode depender de x"},
			{"Existe x P(x) e existe x Q(x) implica existe x (P(x) e Q(x))", false, "as testemunhas podem ser diferentes"},
			{"Para todo x P(x) implica P(x) apenas para algum x", false, "implica para todo x"},
			{"Existe x P(x) implica para todo x P(x)", false, "uma testemunha não cobre todos"},
			{"Para todo x (P(x) ou Q(x)) implica para todo x P(x) ou para todo x Q(x)", false, "a escolha pode variar com x"},
			{"não existe x P(x) é equivalente a existe x não P(x)", false, "o dual usa para todo"},
			{"Para todo x P(x) é falso quando P(a) é verdadeiro para um a", false, "um caso não refuta um universal"},
			{"Existe x P(x) é verdadeiro apenas quando P(x) vale para todo x", false, "uma testemunha é suficiente"},
		})
}

func satisfiabilityProblem() generator.Problem {
	return countDiscreteVerdicts(
		"Quantas dessas afirmações sobre satisfatibilidade são verdadeiras?",
		[]discreteVerdict{
			{"Toda tautologia é satisfatível", true, "toda atribuição a satisfaz"},
			{"Uma contradição é insatisfatível", true, "nenhuma atribuição a satisfaz"},
			{"P e não P é insatisfatível", true, "os dois conjuntos se contradizem"},
			{"P ou não P é uma tautologia", true, "terceiro excluído"},
			{"Uma fórmula satisfatível não precisa ser válida", true, "ela pode falhar em alguma atribuição"},
			{"2-SAT é decidível em tempo polinomial", true, "algoritmo do grafo de implicações"},
			{"Uma fórmula sem cláusulas é satisfatível", true, "a conjunção vazia é verdadeira"},
			{"Se uma fórmula é insatisfatível, então sua negação é uma tautologia", true, "a negação inverte a satisfatibilidade"},
			{"Toda fórmula satisfatível é uma tautologia", false, "satisfatível é mais fraco"},
			{"P e não P é satisfatível", false, "nenhuma atribuição funciona"},
			{"Uma tautologia é insatisfatível", false, "toda atribuição funciona"},
			{"Toda fórmula é satisfatível ou uma tautologia", false, "uma fórmula contingente não é nenhuma das duas"},
			{"SAT geral é decidível em tempo polinomial", false, "é o problema NP-completo canônico"},
			{"Uma fórmula é válida exatamente quando é satisfatível", false, "validade é mais forte"},
			{"Uma fórmula insatisfatível tem uma atribuição satisfatória", false, "por definição, não tem nenhuma"},
			{"P ou Q é insatisfatível", false, "três atribuições a satisfazem"},
		})
}

func contrapositiveProblem() generator.Problem {
	return countDiscreteVerdicts(
		"Quantas destas afirmações sobre prova por contrapositiva são verdadeiras?",
		[]discreteVerdict{
			{"Para provar P implica Q por contrapositiva, prove não Q implica não P", true, "a contrapositiva"},
			{"P implica Q e não Q implica não P são equivalentes", true, "equivalência da contrapositiva"},
			{"A contrapositiva de P implica Q é não Q implica não P", true, "a definição"},
			{"A contrapositiva de não P implica Q é não Q implica P", true, "dupla negação"},
			{"Uma prova por contrapositiva assume não Q", true, "a hipótese da contrapositiva"},
			{"Contrapositiva e prova direta são ambas válidas", true, "ambas provam a mesma implicação"},
			{"A contrapositiva de P implica não Q é Q implica não P", true, "negar e trocar"},
			{"A contrapositiva de não P implica não Q é Q implica P", true, "negar e trocar"},
			{"A contrapositiva de P implica Q é Q implica P", false, "essa é a recíproca"},
			{"A contrapositiva de P implica Q é não P implica não Q", false, "essa é a inversa"},
			{"Uma prova por contrapositiva assume P", false, "ela assume não Q"},
			{"A recíproca de P implica Q é não Q implica não P", false, "essa é a contrapositiva"},
			{"P implica Q é equivalente à sua recíproca", false, "elas diferem quando P é falso e Q verdadeiro"},
			{"Uma prova por contrapositiva deriva uma contradição", false, "essa é a prova por contradição"},
			{"A contrapositiva de P implica Q é P e não Q", false, "essa é a negação"},
			{"A contrapositiva é inválida na lógica clássica", false, "ela é válida"},
		})
}

func structuralProblem() generator.Problem {
	return countDiscreteVerdicts(
		"Quantas destas afirmações sobre indução estrutural são verdadeiras?",
		[]discreteVerdict{
			{"A indução estrutural prova propriedades de objetos definidos recursivamente", true, "o método geral"},
			{"Uma prova por indução estrutural precisa de um caso base para objetos atômicos", true, "o caso base ancora a recursão"},
			{"A indução estrutural pode provar propriedades de árvores binárias", true, "uma aplicação padrão"},
			{"A indução estrutural pode provar propriedades de cadeias de caracteres", true, "strings são construídas recursivamente"},
			{"O passo indutivo trata cada construtor recursivo", true, "um caso por construtor"},
			{"A indução estrutural é uma forma de indução bem-fundada", true, "ela segue a ordem de construção"},
			{"O caso base cobre folhas ou estruturas vazias", true, "os objetos atômicos"},
			{"A indução estrutural pode provar propriedades de expressões aritméticas", true, "as expressões são recursivas"},
			{"A indução estrutural se aplica apenas aos números naturais", false, "ela se aplica a qualquer tipo recursivo"},
			{"A indução estrutural não precisa de caso base", false, "os objetos atômicos ainda precisam de um caso"},
			{"A indução estrutural assume a propriedade para todos os objetos de uma vez", false, "ela a assume para os subobjetos"},
			{"A indução estrutural não pode provar propriedades de árvores", false, "as árvores são o exemplo padrão"},
			{"O passo indutivo trata apenas um construtor", false, "cada construtor precisa de um caso"},
			{"A indução estrutural é inválida para definições mutuamente recursivas", false, "ela se estende à recursão mútua"},
			{"A indução estrutural exige uma medida numérica em cada objeto", false, "a ordem de construção é suficiente"},
			{"A indução estrutural prova apenas objetos finitos de tamanho um", false, "ela cobre todas as construções finitas"},
		})
}

func countableProblem() generator.Problem {
	return countDiscreteVerdicts(
		"Quantos desses conjuntos são enumeráveis?",
		[]discreteVerdict{
			{"Os números naturais", true, "o exemplo que define o conceito"},
			{"Os números inteiros", true, "intercale positivos e negativos"},
			{"Os números racionais", true, "uma enumeração diagonal"},
			{"Todo conjunto finito", true, "liste seus elementos"},
			{"Uma união enumerável de conjuntos enumeráveis", true, "um teorema padrão"},
			{"O produto N vezes N", true, "enumere por diagonais"},
			{"Os números algébricos", true, "enumeravelmente muitos polinômios"},
			{"O conjunto dos subconjuntos finitos de N", true, "uma união enumerável de produtos finitos"},
			{"Os números reais", false, "O argumento diagonal de Cantor"},
			{"O conjunto das partes de N", false, "não enumerável pelo teorema de Cantor"},
			{"Os números irracionais", false, "não enumerável como R menos um conjunto enumerável"},
			{"O intervalo aberto de 0 a 1", false, "em bijeção com R"},
			{"O conjunto de Cantor", false, "ele é não enumerável"},
			{"Todo conjunto infinito", false, "R é um contraexemplo"},
			{"O produto Q vezes R", false, "ele tem a cardinalidade de R"},
			{"O conjunto de todos os subconjuntos de N", false, "o mesmo que o conjunto das partes"},
		})
}

func generatingFunctionsProblem() generator.Problem {
	return countDiscreteVerdicts("Quantas dessas afirmações sobre funções geradoras são verdadeiras?", []discreteVerdict{
		{"1/(1-x) = 1 + x + x^2 + ...", true, "a expansão da série geométrica"},
		{"o coeficiente de x^3 em x/(1-x-x^2) é 2", true, "a série é x + x^2 + 2x^3 + 3x^4 + ..."},
		{"o produto de duas funções geradoras dá uma convolução", true, "os coeficientes são somas a_k b_{n-k}"},
		{"a função geradora exponencial é a soma de a_n x^n/n!", true, "o denominador fatorial define a FGE"},
		{"derivar uma função geradora ordinária multiplica a_n por n", true, "A'(x) tem coeficientes n a_n"},
		{"1/(1-2x) tem coeficientes 2^n", true, "a razão é 2, então os coeficientes dobram"},
		{"o coeficiente de x^n em (1+x)^m é C(m,n)", true, "o teorema binomial"},
		{"uma função geradora transforma uma recorrência em álgebra", true, "resolva para A(x), depois expanda"},
		{"1/(1-x) tem coeficientes n", false, "todo coeficiente é 1"},
		{"o produto de funções geradoras multiplica os coeficientes ponto a ponto", false, "o produto os convolve"},
		{"a função geradora exponencial de 1, 1, 1, ... é 1/(1-x)", false, "ela é e^x"},
		{"x/(1-x) é a função geradora ordinária de 1, 1, 1, ...", false, "é 0, 1, 1, 1, ...; 1/(1-x) é a sequência constante"},
		{"o coeficiente de x^2 em 1/(1-x)^2 é 1", false, "os coeficientes são n+1, então é 3"},
		{"toda função geradora converge para todo x real", false, "séries formais não precisam convergir"},
		{"o coeficiente de x^n em 1/(1-x)^2 é n", false, "é n+1"},
		{"funções geradoras só se aplicam a sequências finitas", false, "seu principal uso é com sequências infinitas"},
	})
}

func growthRatesProblem() generator.Problem {
	return countDiscreteVerdicts("Quantas destas afirmações sobre taxas de crescimento são verdadeiras?", []discreteVerdict{
		{"n! cresce mais rápido que 2^n", true, "o fatorial eventualmente domina toda exponencial"},
		{"log n cresce mais devagar que sqrt(n)", true, "o logaritmo é dominado por toda potência positiva"},
		{"n log n cresce mais devagar que n^2", true, "divida ambos os lados por n"},
		{"2^n cresce mais rápido que n^3", true, "a exponencial eventualmente supera o polinômio"},
		{"n^2 + 3n é Theta(n^2)", true, "o termo de ordem inferior é absorvido"},
		{"n log n é O(n^2)", true, "log n é O(n)"},
		{"2n^2 + 5 é O(n^2)", true, "constantes e termos de ordem inferior são absorvidos"},
		{"log(n!) é Theta(n log n)", true, "aproximação de Stirling"},
		{"n^2 cresce mais rápido que 2^n", false, "a exponencial vence no limite"},
		{"sqrt(n) cresce mais rápido que n log n", false, "n log n domina sqrt(n)"},
		{"3^n é O(2^n)", false, "a razão (3/2)^n é ilimitada"},
		{"n! é O(2^n)", false, "o fatorial domina toda exponencial"},
		{"log n é Theta(n)", false, "o logaritmo cresce muito mais devagar"},
		{"n^3 é O(n^2)", false, "a razão n é ilimitada"},
		{"n! é Theta(2^n)", false, "a razão é ilimitada"},
		{"n é O(log n)", false, "o logaritmo cresce mais devagar que n"},
	})
}
