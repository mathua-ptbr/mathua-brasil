package abstract

// Counting problems for the abstract algebra concepts that used to ask a
// recognition question. Each pool holds sixteen statements, eight true and
// eight false. Drawing eight and asking for the number that are true gives
// nine possible answers without ever showing the answer in the stem.

import (
	"fmt"
	"math/rand"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
)

type aaVerdict struct {
	label string
	yes   bool
	note  string
}

const aaDraw = 8

func countAAVerdicts(lead string, pool []aaVerdict) generator.Problem {
	var yes, no []aaVerdict
	for _, v := range pool {
		if v.yes {
			yes = append(yes, v)
		} else {
			no = append(no, v)
		}
	}
	count := rand.Intn(aaDraw + 1)
	if count > len(yes) {
		count = len(yes)
	}
	if aaDraw-count > len(no) {
		count = aaDraw - len(no)
	}
	rand.Shuffle(len(yes), func(i, j int) { yes[i], yes[j] = yes[j], yes[i] })
	rand.Shuffle(len(no), func(i, j int) { no[i], no[j] = no[j], no[i] })
	chosen := append([]aaVerdict{}, yes[:count]...)
	chosen = append(chosen, no[:aaDraw-count]...)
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
		Question:    fmt.Sprintf("%s %s (insira um número)", lead, strings.Join(parts, " ")),
		Answer:      fmt.Sprintf("%d", count),
		Explanation: fmt.Sprintf("Exatamente %d das oito afirmações são verdadeiras. %s", count, strings.Join(notes, " ")),
		Facts:       map[string]string{"count": fmt.Sprintf("%d", count)},
	}
}

func groupDefProblem() generator.Problem {
	pool := []aaVerdict{
		{"um grupo é um conjunto com uma operação associativa, um elemento neutro e inversos", true, "estes são os três axiomas de grupo"},
		{"o elemento neutro de um grupo é único", true, "multiplicar dois elementos neutros dá cada um deles"},
		{"todo elemento de um grupo tem um inverso único", true, "dois inversos de um elemento devem coincidir"},
		{"(ab)^-1 = b^-1 a^-1 vale em todo grupo", true, "o produto invertido desfaz ab"},
		{"um subgrupo é fechado sob a operação e sob inversos", true, "fechamento e inversos são o teste de subgrupo"},
		{"a ordem de um elemento divide a ordem de um grupo finito", true, "este é o teorema de Lagrange"},
		{"todo grupo de ordem prima é cíclico", true, "um elemento diferente do neutro gera o grupo inteiro"},
		{"a interseção de dois subgrupos é um subgrupo", true, "ele contém o elemento neutro e é fechado"},
		{"todo grupo é abeliano", false, "o grupo simétrico S_3 não é abeliano"},
		{"todo elemento de um grupo tem ordem finita", false, "o grupo cíclico infinito tem elementos de ordem infinita"},
		{"um grupo pode ter dois elementos neutros distintos", false, "os elementos neutros são únicos"},
		{"(ab)^-1 = a^-1 b^-1 vale em todo grupo", false, "a ordem deve ser invertida"},
		{"a união de dois subgrupos é sempre um subgrupo", false, "duas retas pela origem têm união que não é fechada"},
		{"todo subconjunto que contém o elemento neutro é um subgrupo", false, "ele também deve ser fechado sob produtos e inversos"},
		{"todo grupo de ordem 6 é cíclico", false, "S_3 tem ordem 6 e não é cíclico"},
		{"o cancelamento falha em um grupo", false, "tanto o cancelamento à esquerda quanto à direita valem"},
	}
	return countAAVerdicts("Quantas dessas afirmações sobre grupos são verdadeiras?", pool)
}

func groupExamplesProblem() generator.Problem {
	pool := []aaVerdict{
		{"os inteiros sob adição", true, "o elemento neutro é 0 e o inverso de n é -n"},
		{"os números racionais sob adição", true, "o elemento neutro é 0 e os inversos são os opostos"},
		{"os números reais não nulos sob multiplicação", true, "o elemento neutro é 1 e os inversos são os recíprocos"},
		{"os números racionais não nulos sob multiplicação", true, "todo racional não nulo tem um recíproco"},
		{"as matrizes reais 2x2 invertíveis sob multiplicação", true, "GL_2(R) é fechado sob produtos e inversos"},
		{"Z_5 sob adição", true, "os resíduos módulo 5 formam um grupo cíclico"},
		{"os resíduos não nulos módulo 7 sob multiplicação", true, "7 é primo, então todo resíduo não nulo é invertível"},
		{"as simetrias de um quadrado sob composição", true, "o grupo diedral D_4 tem oito elementos"},
		{"os números naturais sob adição", false, "os números naturais positivos não têm inversos aditivos"},
		{"os inteiros sob multiplicação", false, "2 não tem inverso multiplicativo inteiro"},
		{"os inteiros ímpares sob adição", false, "a soma de dois inteiros ímpares é par"},
		{"todas as matrizes reais 2x2 sob multiplicação", false, "matrizes singulares não têm inversa"},
		{"os resíduos não nulos módulo 6 sob multiplicação", false, "2 e 3 multiplicam-se resultando em zero módulo 6"},
		{"os inteiros positivos sob multiplicação", false, "2 não tem recíproco inteiro positivo"},
		{"os números reais sob multiplicação", false, "0 não tem inverso multiplicativo"},
		{"os números racionais sob multiplicação", false, "0 não tem inverso multiplicativo"},
	}
	return countAAVerdicts("Quantas dessas estruturas são grupos sob a operação mostrada?", pool)
}

func ringAxiomsProblem() generator.Problem {
	pool := []aaVerdict{
		{"um anel é um grupo abeliano sob adição com multiplicação associativa distributiva sobre a adição", true, "esta é a definição de anel"},
		{"a multiplicação distribui-se sobre a adição em ambos os lados", true, "ambas as leis distributivas são necessárias"},
		{"o elemento neutro aditivo de um anel é único", true, "é o elemento neutro do grupo abeliano subjacente"},
		{"todo elemento de um anel tem inverso aditivo", true, "a estrutura aditiva é um grupo"},
		{"um anel comutativo satisfaz xy = yx para todos os elementos", true, "isto é o que comutativo significa"},
		{"um anel com unidade tem um elemento neutro multiplicativo", true, "a unidade é um elemento neutro bilateral"},
		{"os inteiros formam um anel comutativo com unidade", true, "a adição e a multiplicação satisfazem os axiomas"},
		{"as matrizes reais 2x2 formam um anel com unidade", true, "a matriz identidade é o elemento neutro multiplicativo"},
		{"todo anel é comutativo", false, "anéis de matrizes não são comutativos"},
		{"todo anel tem um elemento neutro multiplicativo", false, "os inteiros pares formam um anel sem unidade"},
		{"a multiplicação em um anel deve ser comutativa", false, "apenas anéis comutativos impõem que"},
		{"um anel pode não ter inversos aditivos", false, "a adição em um anel é uma operação de grupo"},
		{"a distributividade é opcional em um anel", false, "ambas as leis distributivas são axiomas"},
		{"todo anel é um domínio de integridade", false, "Z_6 tem divisores de zero"},
		{"o anel de polinômios R[x] é um corpo", false, "x não tem inverso multiplicativo em R[x]"},
		{"os inteiros pares têm elemento neutro multiplicativo", false, "1 é ímpar e não pertence a 2Z"},
	}
	return countAAVerdicts("Quantas dessas afirmações sobre anéis são verdadeiras?", pool)
}

func fieldExamplesProblem() generator.Problem {
	pool := []aaVerdict{
		{"os números racionais Q", true, "todo racional não nulo tem um recíproco"},
		{"os números reais R", true, "todo real não nulo tem recíproco"},
		{"os números complexos C", true, "todo número complexo não nulo tem inverso"},
		{"Z_2", true, "2 é primo, então o resíduo não nulo é invertível"},
		{"Z_3", true, "3 é primo, então todo resíduo não nulo é invertível"},
		{"Z_5", true, "5 é primo, então todo resíduo não nulo é invertível"},
		{"Z_7", true, "7 é primo, então todo resíduo não nulo é invertível"},
		{"Q(sqrt 2)", true, "o inverso de a+b sqrt 2 é (a-b sqrt 2)/(a^2-2b^2)"},
		{"os inteiros Z", false, "2 não tem recíproco inteiro"},
		{"os inteiros pares 2Z", false, "não há elemento neutro multiplicativo"},
		{"Z_4", false, "2 é um divisor de zero módulo 4"},
		{"Z_6", false, "2 e 3 são divisores de zero módulo 6"},
		{"Z_8", false, "2 é um divisor de zero módulo 8"},
		{"Z_9", false, "3 é um divisor de zero módulo 9"},
		{"as matrizes reais 2x2 M_2(R)", false, "a multiplicação não é comutativa e matrizes singulares não são invertíveis"},
		{"os inteiros gaussianos Z[i]", false, "2 não tem inverso em Z[i]"},
	}
	return countAAVerdicts("Quantas dessas estruturas são corpos sob as operações usuais?", pool)
}

func moduleAxiomsProblem() generator.Problem {
	pool := []aaVerdict{
		{"um módulo sobre um anel é um grupo abeliano com uma multiplicação escalar", true, "o grupo aditivo e a ação são os dados do módulo"},
		{"a multiplicação escalar satisfaz a(x+y) = ax + ay", true, "a ação distribui sobre a adição do módulo"},
		{"a multiplicação escalar satisfaz (a+b)x = ax + bx", true, "a ação distribui sobre a adição do anel"},
		{"a multiplicação escalar satisfaz (ab)x = a(bx)", true, "a ação é compatível com a multiplicação do anel"},
		{"um módulo unitário satisfaz 1x = x", true, "a identidade do anel age como a identidade"},
		{"todo grupo abeliano é um Z-módulo", true, "os múltiplos inteiros definem a ação"},
		{"todo espaço vetorial é um módulo sobre seu corpo", true, "os axiomas de espaço vetorial são os axiomas de módulo"},
		{"um submódulo é fechado sob adição e multiplicação escalar", true, "este é o teste de submódulo"},
		{"todo módulo é um espaço vetorial", false, "os escalares não precisam formar um corpo"},
		{"os escalares de um módulo podem vir de qualquer conjunto", false, "eles devem formar um anel"},
		{"um módulo não precisa ser um grupo abeliano sob adição", false, "a estrutura aditiva é um grupo abeliano"},
		{"a multiplicação escalar não precisa distribuir sobre a adição", false, "ambas as leis distributivas são necessárias"},
		{"todo módulo é livre", false, "Z_2 como Z-módulo tem torção e nenhuma base"},
		{"todo módulo tem uma base finita", false, "muitos módulos não são finitamente gerados"},
		{"os Z-módulos são exatamente os grupos abelianos finitos", false, "o próprio Z é um Z-módulo infinito"},
		{"todo submódulo é um somando direto", false, "2Z é um submódulo de Z, mas não um somando"},
	}
	return countAAVerdicts("Quantas dessas afirmações sobre módulos são verdadeiras?", pool)
}

func polynomialRingsProblem() generator.Problem {
	pool := []aaVerdict{
		{"Q[x] é um domínio de ideais principais", true, "o anel de polinômios sobre um corpo é euclidiano"},
		{"F[x] é um domínio de fatoração única para todo corpo F", true, "um domínio euclidiano é um DFU"},
		{"R[x]/(x^2+1) é isomorfo a C", true, "x^2+1 é irredutível sobre R"},
		{"Z[x]/(x) é isomorfo a Z", true, "avaliar em zero anula o ideal (x)"},
		{"R[x]/(x^2) tem um elemento nilpotente não nulo", true, "a classe de x ao quadrado é zero"},
		{"o ideal (2,x) em Z[x] é maximal", true, "o quociente é Z_2, um corpo"},
		{"deg(fg) = deg f + deg g sobre um domínio de integridade", true, "os coeficientes líderes se multiplicam para um elemento não nulo"},
		{"Q[x]/(x^2-2) é um corpo", true, "x^2-2 é irredutível sobre Q"},
		{"Z[x] é um domínio de ideais principais", false, "(2,x) não é principal"},
		{"R[x]/(x^2) é um corpo", false, "a classe de x é um divisor de zero não nulo"},
		{"todo quociente de um anel de polinômios é um domínio de integridade", false, "R[x]/(x^2) tem nilpotentes"},
		{"Q[x]/(x^2-2) é isomorfo a Q", false, "o quociente tem grau dois sobre Q"},
		{"Z[x] contém Q", false, "os coeficientes devem ser inteiros"},
		{"o ideal (x) é maximal em Z[x]", false, "Z[x]/(x) é Z, que não é um corpo"},
		{"um anel de polinômios sobre um corpo infinito tem finitos polinômios irredutíveis", false, "há infinitos irredutíveis"},
		{"as unidades de F[x] são todos os polinômios não nulos", false, "apenas as constantes não nulas são unidades"},
	}
	return countAAVerdicts("Quantas dessas afirmações sobre anéis de polinômios são verdadeiras?", pool)
}

func ufdProblem() generator.Problem {
	pool := []aaVerdict{
		{"Z é um domínio de fatoração única", true, "os inteiros têm fatoração prima única"},
		{"todo domínio de ideais principais é um domínio de fatoração única", true, "um DIP satisfaz a condição de cadeia ascendente e tem irredutíveis primos"},
		{"se R é um DFU então R[x] é um DFU", true, "O lema de Gauss eleva a fatoração"},
		{"Q[x] é um DFU", true, "um anel de polinômios sobre um corpo é euclidiano"},
		{"em um DFU todo elemento irredutível é primo", true, "isso caracteriza os DFUs entre os domínios de integridade"},
		{"Z[i] é um DFU", true, "os inteiros gaussianos são euclidianos"},
		{"k[x,y] é um DFU para um corpo k", true, "um anel de polinômios sobre um DFU é um DFU"},
		{"todo domínio euclidiano é um DFU", true, "o algoritmo euclidiano fornece a fatoração"},
		{"Z[sqrt(-5)] é um DFU", false, "6 tem duas fatorações distintas"},
		{"todo DFU é um domínio de ideais principais", false, "k[x,y] é um DFU mas não um DIP"},
		{"todo domínio de integridade é um DFU", false, "Z[sqrt(-5)] é um domínio que não é um DFU"},
		{"Z[x] é um domínio de ideais principais", false, "(2,x) não é principal"},
		{"em um DFU todo elemento primo é redutível", false, "elementos primos são irredutíveis e não nulos"},
		{"Q[x,y] é um domínio de ideais principais", false, "(x,y) não é principal"},
		{"um DFU deve ser um corpo", false, "Z é um DFU e não um corpo"},
		{"Z[sqrt(-5)] é um domínio euclidiano", false, "não é sequer um DFU"},
	}
	return countAAVerdicts("Quantas dessas afirmações sobre fatoração única são verdadeiras?", pool)
}

func fieldExtensionsProblem() generator.Problem {
	pool := []aaVerdict{
		{"[C:R] = 2", true, "C é um espaço vetorial real bidimensional"},
		{"[Q(sqrt 2):Q] = 2", true, "sqrt 2 tem polinômio minimal x^2-2"},
		{"[Q(sqrt 2, sqrt 3):Q] = 4", true, "as duas raízes quadradas são independentes sobre Q"},
		{"toda extensão finita é algébrica", true, "uma base finita fornece uma relação polinomial"},
		{"se [L:K] = n então L é um espaço vetorial K de dimensão n", true, "o grau é a dimensão"},
		{"[F_{p^n}:F_p] = n", true, "a extensão tem p^n elementos"},
		{"Q(sqrt 2) é algébrico sobre Q", true, "sqrt 2 satisfaz x^2-2"},
		{"um corpo de decomposição de x^2-2 sobre Q tem grau 2", true, "as raízes são mais e menos sqrt 2"},
		{"toda extensão algébrica é finita", false, "o fecho algébrico de Q é infinito sobre Q"},
		{"[Q(pi):Q] é finito", false, "pi é transcendente"},
		{"[Q(sqrt 2, sqrt 3):Q] = 2", false, "o grau é quatro"},
		{"toda extensão algébrica é separável", false, "extensões inseparáveis existem em característica positiva"},
		{"R tem grau finito sobre Q", false, "R é não enumerável sobre um corpo enumerável"},
		{"Q(sqrt 2) é transcendente sobre Q", false, "sqrt 2 é algébrico"},
		{"[C:Q] = 2", false, "C tem grau infinito sobre Q"},
		{"toda extensão finita é normal", false, "Q(2^(1/3)) não é normal sobre Q"},
	}
	return countAAVerdicts("Quantas dessas afirmações sobre extensões de corpos são verdadeiras?", pool)
}

func galoisTheoryProblem() generator.Problem {
	pool := []aaVerdict{
		{"Gal(Q(sqrt 2)/Q) tem ordem 2", true, "o automorfismo não trivial envia sqrt 2 em menos sqrt 2"},
		{"uma extensão finita é de Galois exatamente quando é normal e separável", true, "esta é a caracterização padrão"},
		{"o grupo de Galois de um corpo de decomposição age transitivamente sobre as raízes", true, "para um polinômio irredutível separável a ação é transitiva"},
		{"Gal(Q(zeta_n)/Q) é isomorfo a (Z/nZ)^*", true, "os automorfismos são determinados pelos expoentes coprimos a n"},
		{"corpos intermediários correspondem a subgrupos do grupo de Galois", true, "o teorema fundamental da teoria de Galois"},
		{"Gal(C/R) tem ordem 2", true, "a conjugação complexa é o elemento não trivial"},
		{"uma extensão de Galois com grupo G tem |G| = [L:K]", true, "a ordem é igual ao grau"},
		{"o grupo de Galois de x^3-2 sobre Q tem ordem 6", true, "o corpo de decomposição tem grau seis"},
		{"toda extensão finita é de Galois", false, "Q(2^(1/3)) não é normal"},
		{"Gal(Q(sqrt 2)/Q) tem ordem 4", false, "o grau é dois"},
		{"o grupo de Galois de x^3-2 sobre Q é cíclico de ordem 3", false, "o grupo é S_3"},
		{"corpos intermediários correspondem apenas a subgrupos normais", false, "todos os subgrupos correspondem a corpos intermediários"},
		{"Gal(Q(zeta_n)/Q) é cíclico para todo n", false, "é (Z/nZ)^*, que não precisa ser cíclico"},
		{"uma extensão de Galois de grau 4 sempre tem grupo Z/4", false, "o grupo de Klein também ocorre"},
		{"Gal(Q(pi)/Q) é finito", false, "pi é transcendente"},
		{"o grupo de Galois de x^2+1 sobre R tem ordem 4", false, "o polinômio se decompõe sobre C com grupo de ordem 2"},
	}
	return countAAVerdicts("Quantas dessas afirmações sobre teoria de Galois são verdadeiras?", pool)
}

func localizationProblem() generator.Problem {
	pool := []aaVerdict{
		{"S^{-1}R consiste em frações r/s com s em S", true, "esta é a construção da localização"},
		{"R_p é um anel local", true, "ele tem um único ideal maximal"},
		{"localizar um domínio em todos os elementos não nulos dá seu corpo de frações", true, "todo elemento não nulo se torna invertível"},
		{"Z[1/2] inverte as potências de 2", true, "os denominadores permitidos são potências de dois"},
		{"a localização é um funtor exato", true, "ela preserva sequências exatas curtas"},
		{"uma localização de um anel noetheriano é noetheriana", true, "a localização preserva a condição de cadeia ascendente"},
		{"o ideal maximal de R_p é pR_p", true, "o ideal primo gera o único ideal maximal"},
		{"a localização em um ideal primo tem exatamente um ideal maximal", true, "isto é o que torna R_p local"},
		{"a localização sempre produz um corpo", false, "Z_(p) é local, mas não é um corpo"},
		{"R_p não tem ideais maximais", false, "pR_p é maximal"},
		{"localizar um domínio pode criar divisores de zero", false, "um subanel do corpo de frações continua sendo um domínio"},
		{"Z_(p) é o corpo com p elementos", false, "é um anel local que contém Z"},
		{"a localização em S = {1} dá o anel nulo", false, "dá o próprio R"},
		{"todo mapa de localização é injetivo", false, "divisores de zero em S podem ser eliminados"},
		{"a localização em um ideal maximal sempre dá um corpo", false, "dá um anel local, não um corpo em geral"},
		{"R_p é um domínio de ideais principais para todo anel comutativo R", false, "a localização não precisa simplificar a estrutura de ideais a esse ponto"},
	}
	return countAAVerdicts("Quantas dessas afirmações sobre localização são verdadeiras?", pool)
}

func nilpotentGroupsProblem() generator.Problem {
	pool := []aaVerdict{
		{"todo p-grupo finito é nilpotente", true, "seu centro é não trivial, então a série central ascendente cresce"},
		{"todo grupo nilpotente é solúvel", true, "a série derivada chega à identidade"},
		{"um produto direto de grupos nilpotentes é nilpotente", true, "a classe de nilpotência é o máximo dos fatores"},
		{"a série central ascendente de um grupo nilpotente alcança o grupo inteiro", true, "esta é uma definição de nilpotência"},
		{"todo grupo abeliano é nilpotente de classe 1", true, "o centro é o grupo inteiro"},
		{"o grupo de Heisenberg sobre um corpo é nilpotente de classe 2", true, "seu centro é unidimensional"},
		{"subgrupos de grupos nilpotentes são nilpotentes", true, "a nilpotência é herdada por subgrupos"},
		{"um grupo finito é nilpotente exatamente quando é o produto de seus subgrupos de Sylow", true, "esta é uma caracterização padrão"},
		{"S_3 é nilpotente", false, "seu centro é trivial e ele não é um p-grupo"},
		{"todo grupo solúvel é nilpotente", false, "S_3 é solúvel mas não nilpotente"},
		{"grupos nilpotentes têm centro trivial", false, "o centro de um grupo nilpotente não trivial é não trivial"},
		{"a classe de nilpotência de um grupo abeliano é 2", false, "é 1"},
		{"todo grupo de ordem 12 é nilpotente", false, "A_4 tem ordem 12 e não é nilpotente"},
		{"quocientes de grupos nilpotentes não precisam ser nilpotentes", false, "quocientes de grupos nilpotentes são nilpotentes"},
		{"D_4 tem classe de nilpotência 3", false, "D_4 tem classe 2"},
		{"todo grupo nilpotente é abeliano", false, "D_4 e o grupo de Heisenberg são não abelianos"},
	}
	return countAAVerdicts("Quantas dessas afirmações sobre grupos nilpotentes são verdadeiras?", pool)
}

func tensorProductsProblem() generator.Problem {
	pool := []aaVerdict{
		{"dim(V tensor W) = dim V vezes dim W para espaços vetoriais de dimensão finita", true, "uma base do produto tensorial é construída a partir de ambas as bases"},
		{"Z/2 tensor Z/3 = 0", true, "as ordens são coprimas"},
		{"R tensor_R M é isomorfo a M", true, "o anel age como a identidade"},
		{"o produto tensorial é exato à direita", true, "ele preserva a extremidade direita de uma sequência exata curta"},
		{"Q tensor Z/n = 0", true, "todo elemento de Z/n é de torção e Q é livre de torção"},
		{"C tensor_R C é isomorfo a C x C", true, "o produto tensorial se decompõe nas duas estruturas complexas"},
		{"módulos livres de postos m e n têm produto tensorial de posto mn", true, "os pares da base formam uma base"},
		{"Z/m tensor Z/n é isomorfo a Z/mdc(m,n)", true, "o produto tensorial é o co-núcleo da multiplicação por ambas as ordens"},
		{"Z/2 tensor Z/2 = 0", false, "é isomorfo a Z/2"},
		{"o produto tensorial é exato à esquerda em geral", false, "tensorizar com Z/2 não preserva a injetividade"},
		{"Q tensor Q = 0", false, "é isomorfo a Q"},
		{"dim(V tensor W) = dim V + dim W", false, "as dimensões se multiplicam"},
		{"Z tensor Z/2 = 0", false, "é isomorfo a Z/2"},
		{"o produto tensorial de dois domínios de integridade é um domínio de integridade", false, "C tensor_R C tem divisores de zero"},
		{"todo produto tensorial é livre de torção", false, "Z/2 tensor Z/2 tem torção"},
		{"se M tensor N = 0 então M = 0 ou N = 0", false, "Z/2 tensor Z/3 se anula com ambos os fatores não nulos"},
	}
	return countAAVerdicts("Quantas dessas afirmações sobre produtos tensoriais são verdadeiras?", pool)
}

func simpleGroupsProblem() generator.Problem {
	pool := []aaVerdict{
		{"A_n é simples para n >= 5", true, "o grupo alternado não tem subgrupo normal próprio não trivial"},
		{"Z/p é simples para todo primo p", true, "não tem subgrupo próprio não trivial"},
		{"todo grupo de ordem prima é simples", true, "Lagrange deixa apenas os subgrupos triviais"},
		{"A_5 tem ordem 60", true, "metade de 5! é 60"},
		{"S_n não é simples para n >= 3", true, "A_n é um subgrupo normal próprio não trivial"},
		{"um grupo simples tem exatamente dois subgrupos normais", true, "o subgrupo trivial e o próprio grupo"},
		{"todo grupo simples finito é cíclico, de tipo Lie ou esporádico", true, "esta é a classificação dos grupos simples finitos"},
		{"um grupo simples não abeliano tem centro trivial", true, "o centro é um subgrupo normal"},
		{"Z/6 é simples", false, "tem um subgrupo de ordem 2 e um de ordem 3"},
		{"A_4 é simples", false, "o grupo de Klein é um subgrupo normal"},
		{"todo grupo simples é abeliano", false, "A_5 é não abeliano"},
		{"um grupo simples não tem subgrupo próprio não trivial", false, "A_5 tem subgrupos de ordem 2, 3 e 5"},
		{"S_5 é simples", false, "A_5 é um subgrupo normal"},
		{"todo grupo de ordem 60 é simples", false, "muitos grupos de ordem 60 não são simples"},
		{"o grupo dos quatérnios Q_8 é simples", false, "ele tem o subgrupo normal {1,-1}"},
		{"todo grupo simples é finito", false, "PSL_2(Z) contém subgrupos simples infinitos"},
	}
	return countAAVerdicts("Quantas dessas afirmações sobre grupos simples são verdadeiras?", pool)
}

func solvableGroupsProblem() generator.Problem {
	pool := []aaVerdict{
		{"S_3 é solúvel", true, "a série 1 < A_3 < S_3 tem quocientes abelianos"},
		{"todo p-grupo finito é solúvel", true, "p-grupos são nilpotentes"},
		{"todo grupo nilpotente é solúvel", true, "a série derivada chega à identidade"},
		{"todo grupo abeliano é solúvel", true, "o primeiro subgrupo derivado é trivial"},
		{"S_n é solúvel exatamente para n <= 4", true, "S_5 contém o A_5 não solúvel"},
		{"quocientes de grupos solúveis são solúveis", true, "a série derivada desce ao quociente"},
		{"subgrupos de grupos solúveis são solúveis", true, "a solubilidade é herdada por subgrupos"},
		{"um polinômio é solúvel por radicais exatamente quando seu grupo de Galois é solúvel", true, "este é o teorema de Abel-Ruffini-Galois em característica zero"},
		{"S_5 é solúvel", false, "A_5 é um fator de composição não solúvel"},
		{"A_5 é solúvel", false, "A_5 é simples e não abeliano"},
		{"todo grupo finito é solúvel", false, "A_5 é um contraexemplo"},
		{"solúvel implica nilpotente", false, "S_3 é solúvel mas não nilpotente"},
		{"todo grupo simples é solúvel", false, "A_5 é simples e não solúvel"},
		{"grupos solúveis são sempre abelianos", false, "S_3 é solúvel e não abeliano"},
		{"A_6 é solúvel", false, "A_n é não solúvel para n >= 5"},
		{"D_4 não é solúvel", false, "D_4 é nilpotente, logo solúvel"},
	}
	return countAAVerdicts("Quantas dessas afirmações sobre grupos solúveis são verdadeiras?", pool)
}

func freeGroupsProblem() generator.Problem {
	pool := []aaVerdict{
		{"F_1 é isomorfo a Z", true, "um gerador sem relações"},
		{"F_n é infinito para n >= 2", true, "palavras de comprimento crescente são distintas"},
		{"todo grupo é um quociente de um grupo livre", true, "grupos livres são objetos livres"},
		{"subgrupos de grupos livres são livres", true, "o teorema de Nielsen-Schreier"},
		{"F_2 é não abeliano", true, "as palavras ab e ba são distintas"},
		{"Z * Z é isomorfo a F_2", true, "o produto livre de dois grupos cíclicos infinitos"},
		{"o posto de F_n é n", true, "o posto é o número de geradores livres"},
		{"grupos livres são livres de torção", true, "nenhuma palavra reduzida não vazia tem ordem finita"},
		{"F_2 é abeliano", false, "ab e ba são palavras reduzidas diferentes"},
		{"todo grupo livre é finitamente gerado", false, "um grupo livre sobre um conjunto infinito não é"},
		{"um subgrupo de F_2 tem posto no máximo 2", false, "o subgrupo comutador tem posto infinito"},
		{"F_n tem exatamente n elementos", false, "é infinito para n >= 1"},
		{"grupos livres são finitos", false, "F_1 já é infinito"},
		{"todo grupo é livre", false, "Z/2 tem uma relação"},
		{"F_2 tem uma relação não trivial", false, "livre significa sem relações"},
		{"F_0 é cíclico infinito", false, "o grupo livre sobre nenhum gerador é trivial"},
	}
	return countAAVerdicts("Quantas dessas afirmações sobre grupos livres são verdadeiras?", pool)
}

func noetherianRingsProblem() generator.Problem {
	pool := []aaVerdict{
		{"Z é Noetheriano", true, "um DIP satisfaz a condição de cadeia ascendente"},
		{"todo corpo é Noetheriano", true, "ele tem apenas dois ideais"},
		{"se R é Noetheriano então R[x] é Noetheriano", true, "o teorema da base de Hilbert"},
		{"quocientes de anéis Noetherianos são Noetherianos", true, "os ideais do quociente correspondem a ideais acima do núcleo"},
		{"localizações de anéis Noetherianos são Noetherianas", true, "a localização preserva a condição de cadeia ascendente"},
		{"todo DIP é Noetheriano", true, "um DIP tem a condição de cadeia ascendente"},
		{"k[x,y] é Noetheriano para um corpo k", true, "ele é um quociente de um anel de polinômios em duas variáveis"},
		{"um produto direto finito de anéis Noetherianos é Noetheriano", true, "os ideais se decompõem componente a componente"},
		{"k[x1,x2,...] é Noetheriano", false, "a cadeia (x1) < (x1,x2) < ... nunca se estabiliza"},
		{"todo domínio de integridade é Noetheriano", false, "k[x1,x2,...] é um domínio não Noetheriano"},
		{"todo anel Noetheriano é um DIP", false, "k[x,y] é Noetheriano mas não é um DIP"},
		{"Z[x1,x2,...] é Noetheriano", false, "a mesma cadeia ascendente de ideais falha"},
		{"um anel Noetheriano tem finitos ideais", false, "Z é Noetheriano com infinitos ideais"},
		{"subanéis de anéis Noetherianos são Noetherianos", false, "subanéis podem falhar a condição de cadeia ascendente"},
		{"todo anel Noetheriano é Artiniano", false, "Z é Noetheriano mas não é Artiniano"},
		{"o anel zero não é Noetheriano", false, "ele tem apenas um ideal e satisfaz a condição"},
	}
	return countAAVerdicts("Quantas dessas afirmações sobre anéis Noetherianos são verdadeiras?", pool)
}

func galoisGroupsProblem() generator.Problem {
	pool := []aaVerdict{
		{"Gal(Q(sqrt 2)/Q) é isomorfo a Z/2", true, "a conjugação é o único automorfismo não trivial"},
		{"Gal(C/R) é isomorfo a Z/2", true, "a conjugação complexa gera o grupo"},
		{"Gal(Q(zeta_n)/Q) é isomorfo a (Z/nZ)^*", true, "os expoentes coprimos com n dão os automorfismos"},
		{"o grupo de Galois de x^3-2 sobre Q é S_3", true, "o corpo de decomposição tem grau seis"},
		{"o grupo de Galois de x^4-2 sobre Q tem ordem 8", true, "o corpo de decomposição tem grau oito"},
		{"o grupo de Galois de x^2+1 sobre R é Z/2", true, "x^2+1 se decompõe sobre C e a conjugação age"},
		{"Gal(Q(sqrt 2, sqrt 3)/Q) é isomorfo a Z/2 x Z/2", true, "os três subcorpos quadráticos dão três involuções"},
		{"um grupo de Galois de uma extensão de grau n tem no máximo n elementos", true, "os automorfismos são determinados pelas imagens de uma base"},
		{"Gal(Q(sqrt 2)/Q) é isomorfo a Z/4", false, "o grupo tem ordem dois"},
		{"o grupo de Galois de x^3-2 sobre Q é cíclico de ordem 3", false, "é S_3"},
		{"Gal(Q(zeta_n)/Q) é cíclico para todo n", false, "(Z/8Z)^* não é cíclico"},
		{"Gal(C/R) é trivial", false, "a conjugação complexa é não trivial"},
		{"Gal(Q(sqrt 2, sqrt 3)/Q) é isomorfo a Z/4", false, "todo elemento não identidade tem ordem dois"},
		{"o grupo de Galois de x^5-2 sobre Q é cíclico", false, "é um produto semidireto de ordem 20"},
		{"todo grupo de Galois é abeliano", false, "S_3 é um grupo de Galois"},
		{"o grupo de Galois de x^2+1 sobre Q tem ordem 4", false, "o corpo de decomposição Q(i) tem grau dois"},
	}
	return countAAVerdicts("Quantas dessas afirmações sobre grupos de Galois são verdadeiras?", pool)
}

func exactSequencesProblem() generator.Problem {
	pool := []aaVerdict{
		{"a exatidão em B significa que a imagem de f é igual ao núcleo de g", true, "esta é a definição de exatidão"},
		{"0 -> A -> B é exata exatamente quando A -> B é injetiva", true, "o núcleo em A é zero"},
		{"B -> C -> 0 é exata exatamente quando B -> C é sobrejetiva", true, "a imagem é todo o C"},
		{"uma sequência exata curta 0 -> A -> B -> C -> 0 dá B/A isomorfo a C", true, "o primeiro teorema do isomorfismo"},
		{"uma sequência exata curta cindida tem B isomorfo à soma direta de A com C", true, "uma cisão exibe o somando direto"},
		{"a soma alternada das dimensões em uma sequência exata de espaços vetoriais é zero", true, "a característica de Euler de um complexo exato finito se anula"},
		{"para uma transformação linear T a sequência 0 -> ker T -> V -> im T -> 0 é exata", true, "a aplicação sobre a imagem é sobrejetora"},
		{"Z -> Z -> Z/2 -> 0 é exata com multiplicação por 2", true, "a imagem é 2Z, o núcleo da redução módulo 2"},
		{"a exatidão em B significa que a imagem de f e o núcleo de g se intersectam trivialmente", false, "eles devem ser iguais, não apenas disjuntos"},
		{"toda sequência exata curta cinde", false, "0 -> Z -> Z -> Z/2 -> 0 não cinde"},
		{"uma sequência exata curta sempre dá B isomorfo à soma direta de A com C", false, "isso vale apenas quando a sequência cinde"},
		{"sequências exatas são definidas apenas para espaços vetoriais", false, "elas fazem sentido em qualquer categoria abeliana"},
		{"em uma sequência exata toda aplicação é injetora", false, "apenas a primeira aplicação de 0 -> A -> B é forçada a ser injetora"},
		{"uma sequência exata de cinco termos tem todos os termos isomorfos", false, "as aplicações não precisam ser isomorfismos"},
		{"a exatidão é preservada por todo funtor", false, "apenas funtores exatos à esquerda ou à direita preservam a metade relevante"},
		{"a aplicação nula nunca faz parte de uma sequência exata", false, "aplicações nulas aparecem nas extremidades de toda sequência exata curta"},
	}
	return countAAVerdicts("Quantas dessas afirmações sobre sequências exatas são verdadeiras?", pool)
}

func algebraicElementsProblem() generator.Problem {
	pool := []aaVerdict{
		{"sqrt 2 é algébrico sobre Q", true, "ele satisfaz x^2-2"},
		{"pi é transcendente sobre Q", true, "Lindemann provou que pi não é algébrico"},
		{"todo elemento de uma extensão finita é algébrico", true, "uma base finita dá uma dependência linear"},
		{"o conjunto dos números algébricos é enumerável", true, "há uma quantidade enumerável de polinômios com coeficientes racionais"},
		{"os números algébricos formam um corpo", true, "somas e produtos de elementos algébricos permanecem algébricos"},
		{"o polinômio minimal de sqrt 2 sobre Q é x^2-2", true, "x^2-2 é irredutível e se anula em sqrt 2"},
		{"Q(sqrt 2) tem grau 2 sobre Q", true, "o polinômio minimal tem grau dois"},
		{"e é transcendente sobre Q", true, "Hermite provou que e não é algébrico"},
		{"todo número real é algébrico", false, "pi e e são transcendentes"},
		{"sqrt 2 é transcendente sobre Q", false, "ele satisfaz x^2-2"},
		{"os números algébricos são não enumeráveis", false, "eles são enumeráveis"},
		{"pi satisfaz um polinômio não nulo sobre Q", false, "pi é transcendente"},
		{"o polinômio minimal de sqrt 2 sobre Q é x-2", false, "x-2 se anula em 2, não em sqrt 2"},
		{"a soma de dois números transcendentes é sempre transcendente", false, "pi + (-pi) = 0 é algébrico"},
		{"todo número algébrico é racional", false, "sqrt 2 é algébrico e irracional"},
		{"Q(sqrt 2) contém todo número algébrico", false, "ele não contém sqrt 3"},
	}
	return countAAVerdicts("Quantas dessas afirmações sobre elementos algébricos são verdadeiras?", pool)
}
