package calculus

import (
	"fmt"
	"math/rand"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
)

// calcCountGen serves a computed count question instead of a recognition
// table. The nine calculus concepts it covers are conceptual, so the honest
// production form is a claim pool: the learner decides how many of the listed
// statements are true rather than picking a definition.
type calcCountGen struct {
	build func() generator.Problem
}

func (g *calcCountGen) Generate(generator.GeneratorContext) generator.Problem {
	return g.build()
}

type calcVerdict struct {
	label string
	yes   bool
	note  string
}

const calcDraw = 8

func countCalcVerdicts(lead string, pool []calcVerdict) generator.Problem {
	var yes, no []calcVerdict
	for _, c := range pool {
		if c.yes {
			yes = append(yes, c)
		} else {
			no = append(no, c)
		}
	}
	var chosen []calcVerdict
	count := 0
	var question string
	for attempt := 0; attempt < 40; attempt++ {
		count = rand.Intn(calcDraw + 1)
		rand.Shuffle(len(yes), func(i, j int) { yes[i], yes[j] = yes[j], yes[i] })
		rand.Shuffle(len(no), func(i, j int) { no[i], no[j] = no[j], no[i] })
		chosen = chosen[:0]
		chosen = append(chosen, yes[:count]...)
		chosen = append(chosen, no[:calcDraw-count]...)
		rand.Shuffle(len(chosen), func(i, j int) { chosen[i], chosen[j] = chosen[j], chosen[i] })
		parts := make([]string, len(chosen))
		for i, c := range chosen {
			parts[i] = fmt.Sprintf("(%s) %s", string(rune('a'+i)), c.label)
		}
		question = fmt.Sprintf("%s\n%s\n(digite um número)", lead, strings.Join(parts, "\n"))
		if !strings.Contains(question, fmt.Sprintf("%d", count)) {
			break
		}
	}
	notes := make([]string, len(chosen))
	for i, c := range chosen {
		verdict := "falso"
		if c.yes {
			verdict = "verdadeiro"
		}
		notes[i] = fmt.Sprintf("%s: %s, %s", c.label, verdict, c.note)
	}
	return generator.Problem{
		Question:    question,
		Answer:      fmt.Sprintf("%d", count),
		Explanation: fmt.Sprintf("Exatamente %d das %d afirmações são verdadeiras. %s", count, calcDraw, strings.Join(notes, "\n")),
		Facts:       map[string]string{"count": fmt.Sprintf("%d", count)},
	}
}

func continuityStatementsProblem() generator.Problem {
	return countCalcVerdicts("Quantas dessas afirmações sobre continuidade são verdadeiras?", []calcVerdict{
		{"Todo polinômio é contínuo em R", true, "polinômios são construídos a partir de somas e produtos de funções contínuas"},
		{"sen x é contínuo em R", true, "a função seno é contínua em toda parte"},
		{"|x| é contínua em 0", true, "os dois limites laterais são iguais a zero"},
		{"1/(x^2+1) é contínua em R", true, "o denominador nunca se anula"},
		{"Somas e produtos de funções contínuas são contínuos", true, "a continuidade é preservada pelas operações usuais"},
		{"Diferenciabilidade implica continuidade", true, "uma função diferenciável tem limite igual ao seu valor"},
		{"Uma função contínua em um ponto tem seu limite igual ao seu valor nesse ponto", true, "esta é a definição de continuidade em um ponto"},
		{"sqrt(x) é contínua em [0,infinito)", true, "a raiz quadrada é contínua em seu domínio"},
		{"Toda função que tem limite em um ponto é contínua nesse ponto", false, "o limite pode diferir do valor ou o valor pode não existir"},
		{"1/x é contínua em 0", false, "a função não está definida em zero"},
		{"A função piso é contínua em todo número inteiro", false, "ela salta em cada número inteiro"},
		{"Continuidade implica diferenciabilidade", false, "|x| é contínua, mas não diferenciável em zero"},
		{"Uma função contínua deve ser limitada", false, "x é contínua e ilimitada em R"},
		{"Uma descontinuidade removível torna uma função descontínua para sempre", false, "definir o valor que falta a conserta"},
		{"|x|/x é contínua em 0", false, "ela tem limites laterais diferentes"},
		{"tan x é contínua em pi/2", false, "tan não está definida ali"},
	})
}

func littleOStatementsProblem() generator.Problem {
	return countCalcVerdicts("Quantas dessas afirmações sobre o little-o são verdadeiras?", []calcVerdict{
		{"x^2 = o(x) quando x tende a 0", true, "x^2/x tende a zero"},
		{"x = o(x^2) quando x tende ao infinito", true, "x/x^2 tende a zero"},
		{"x^3 = o(x^2) quando x tende a 0", true, "x^3/x^2 tende a zero"},
		{"1/x = o(1) quando x tende ao infinito", true, "1/x tende a zero"},
		{"x^2 = o(x^3) quando x tende ao infinito", true, "x^2/x^3 tende a zero"},
		{"f = o(g) implica f = O(g)", true, "o little-o é mais forte que o big-O"},
		{"f = o(g) significa que f/g tende a zero", true, "esta é a definição"},
		{"x log x = o(x^2) quando x tende ao infinito", true, "log x cresce mais devagar que x"},
		{"x = o(x)", false, "a razão é sempre um"},
		{"x^2 = o(x) quando x tende ao infinito", false, "a razão x cresce sem limite"},
		{"Little-o e big-O significam a mesma coisa", false, "o little-o exclui uma razão limite não nula"},
		{"f = o(g) implica g = o(f)", false, "a relação não é simétrica"},
		{"Uma constante não nula é o(1)", false, "sua razão em relação a um não tende a zero"},
		{"log x = o(1) quando x tende ao infinito", false, "log x cresce sem limite"},
		{"e^x = o(x) quando x tende ao infinito", false, "a exponencial domina todo polinômio"},
		{"sen x = o(x) quando x tende a 0", false, "sen x / x tende a um, não a zero"},
	})
}

func discontinuityCountProblem() generator.Problem {
	return countCalcVerdicts("Quantas dessas afirmações sobre descontinuidades são verdadeiras?", []calcVerdict{
		{"1/x tem uma descontinuidade infinita em 0", true, "a função cresce sem limite perto de zero"},
		{"A função piso tem uma descontinuidade de salto em todo inteiro", true, "os limites laterais diferem em uma unidade"},
		{"Uma descontinuidade removível ocorre quando o limite existe mas difere do valor", true, "o buraco pode ser preenchido"},
		{"|x|/x tem uma descontinuidade de salto em 0", true, "os limites laterais são -1 e 1"},
		{"sen(1/x) tem uma descontinuidade oscilatória em 0", true, "ela oscila entre -1 e 1"},
		{"x^2 é contínua em toda parte", true, "é um polinômio"},
		{"Uma descontinuidade pode ser removida redefinindo um valor", true, "esta é uma descontinuidade removível"},
		{"1/(x-2) tem uma descontinuidade infinita em 2", true, "o denominador se anula ali"},
		{"Toda descontinuidade é removível", false, "saltos e descontinuidades infinitas não são"},
		{"Uma descontinuidade de salto tem limites laterais iguais", false, "isso a tornaria removível"},
		{"1/x é contínua em 0", false, "ela é indefinida em zero"},
		{"Uma descontinuidade removível não pode ser reparada", false, "o valor que falta pode ser fornecido"},
		{"A função piso é contínua em todo número inteiro", false, "ela salta ali"},
		{"sin(1/x) tem limite em 0", false, "ela oscila sem se estabilizar"},
		{"Uma descontinuidade sempre significa que a função é ilimitada", false, "uma descontinuidade de salto pode ser limitada"},
		{"Um polinômio pode ter uma descontinuidade de salto", false, "polinômios são contínuos em toda parte"},
	})
}

func seqConvergenceStatementsProblem() generator.Problem {
	return countCalcVerdicts("Quantas dessas afirmações sobre convergência de sequências são verdadeiras?", []calcVerdict{
		{"1/n converge para 0", true, "os termos tornam-se arbitrariamente pequenos"},
		{"Toda sequência constante converge", true, "ela converge para a constante"},
		{"Toda sequência convergente é limitada", true, "a convergência força a cauda a permanecer próxima do limite"},
		{"(-1)^n diverge", true, "ela alterna entre -1 e 1"},
		{"(1+1/n)^n converge para e", true, "este é um limite padrão"},
		{"Uma sequência monótona limitada converge", true, "o teorema da convergência monótona"},
		{"Uma subsequência de uma sequência convergente converge para o mesmo limite", true, "subsequências herdam o limite"},
		{"n/(n+1) converge para 1", true, "divida numerador e denominador por n"},
		{"Toda sequência limitada converge", false, "(-1)^n é limitada e divergente"},
		{"(-1)^n converge", false, "ela tem dois limites subsequenciais"},
		{"1/n converge para 1", false, "ela converge para zero"},
		{"Toda sequência convergente é ilimitada", false, "sequências convergentes são limitadas"},
		{"n/(n+1) converge para 0", false, "ela converge para um"},
		{"Toda sequência divergente é ilimitada", false, "(-1)^n diverge e é limitada"},
		{"Uma sequência pode convergir para dois limites diferentes", false, "os limites são únicos"},
		{"sen n converge para 0", false, "sen n não converge"},
	})
}

func limsupStatementsProblem() generator.Problem {
	return countCalcVerdicts("Quantas dessas afirmações sobre o limsup são verdadeiras?", []calcVerdict{
		{"o limsup é pelo menos o liminf", true, "o maior limite de subsequência domina o menor"},
		{"O limsup de (-1)^n é 1", true, "uma subsequência tende a um"},
		{"O limsup de 1/n é 0", true, "a sequência tende a zero"},
		{"O limsup de n é infinito", true, "a sequência é ilimitada superiormente"},
		{"Uma sequência limitada tem limsup finito", true, "a limitação limita todo limite de subsequência"},
		{"Um limsup é um limite de subsequência", true, "alguma subsequência o atinge"},
		{"O limsup de sen n é 1", true, "os valores se tornam arbitrariamente próximos de um"},
		{"O limsup de -1/n é 0", true, "a sequência cresce para zero"},
		{"O limsup sempre é igual ao limite", false, "eles diferem quando a sequência oscila"},
		{"O limsup de (-1)^n é -1", false, "o limite superior de subsequência é um"},
		{"o limsup é no máximo o liminf", false, "a desigualdade vai no sentido contrário"},
		{"Toda sequência tem limsup finito", false, "sequências ilimitadas têm limsup infinito"},
		{"O limsup de 1/n é 1", false, "é zero"},
		{"O limsup ignora subsequências", false, "ele é definido por meio de limites de subsequências"},
		{"O limsup de n é 0", false, "é infinito"},
		{"O limsup de sin n é -1", false, "o limite superior é um"},
	})
}

func oscillationStatementsProblem() generator.Problem {
	return countCalcVerdicts("Quantas dessas afirmações sobre oscilação são verdadeiras?", []calcVerdict{
		{"A oscilação de sin(1/x) em 0 é 2", true, "os valores preenchem o intervalo de -1 a 1"},
		{"Uma função é contínua em um ponto exatamente quando sua oscilação ali é 0", true, "oscilação pequena é a condição épsilon-delta"},
		{"A oscilação de 1/x em 0 é infinita", true, "a função é ilimitada perto de zero"},
		{"A oscilação de x^2 em 2 é 0", true, "x^2 é contínua em 2"},
		{"A oscilação é sempre não negativa", true, "é um supremo menos um ínfimo"},
		{"A oscilação da função piso em um inteiro é 1", true, "o salto tem tamanho um"},
		{"Uma função limitada pode ter oscilação positiva", true, "sin(1/x) é limitada com oscilação 2"},
		{"A oscilação mede a dispersão dos valores perto de um ponto", true, "é o sup menos o inf"},
		{"A oscilação é sempre zero", false, "funções descontínuas têm oscilação positiva"},
		{"Funções contínuas têm oscilação positiva", false, "continuidade significa oscilação zero"},
		{"A oscilação de sin(1/x) em 0 é 0", false, "a função oscila entre -1 e 1"},
		{"A oscilação pode ser negativa", false, "um supremo menos um ínfimo não pode ser negativo"},
		{"A oscilação de x em 0 é 1", false, "x é contínua em zero"},
		{"Toda descontinuidade tem oscilação infinita", false, "uma descontinuidade de salto tem oscilação finita"},
		{"A oscilação ignora valores próximos", false, "é definida por valores próximos ao ponto"},
		{"A oscilação de uma função constante é 1", false, "é zero"},
	})
}

func inverseHyperbolicStatementsProblem() generator.Problem {
	return countCalcVerdicts("Quantas dessas afirmações sobre funções hiperbólicas inversas são verdadeiras?", []calcVerdict{
		{"A derivada de arcsenh x é 1/sqrt(x^2+1)", true, "derive a forma logarítmica"},
		{"O domínio de arccosh é [1,infinito)", true, "cosh só atinge valores no mínimo um"},
		{"O domínio de arctanh é (-1,1)", true, "tanh só assume valores entre -1 e 1"},
		{"A derivada de arctanh x é 1/(1-x^2)", true, "esta é a derivada padrão"},
		{"arcsenh 0 = 0", true, "senh 0 = 0"},
		{"arccosh 1 = 0", true, "cosh 0 = 1"},
		{"arctanh 0 = 0", true, "tanh 0 = 0"},
		{"As funções hiperbólicas inversas têm formas logarítmicas", true, "cada uma pode ser escrita com logaritmos"},
		{"A derivada de arcsenh x é 1/sqrt(1-x^2)", false, "essa é a derivada de arcsen"},
		{"O domínio de arccosh é todos os números reais", false, "cosh nunca fica abaixo de um"},
		{"O domínio de arctanh é todos os números reais", false, "ele exclui o exterior fechado de (-1,1)"},
		{"A derivada de arctanh x é 1/(1+x^2)", false, "essa é a derivada de arctan"},
		{"arcsenh 1 = 1", false, "arcsenh 1 é log(1+sqrt 2)"},
		{"arccosh 0 = 0", false, "zero está fora do domínio"},
		{"arctanh 1 = 0", false, "arctanh não está definida em um"},
		{"arcsenh é limitada", false, "ela cresce como log x e é ilimitada"},
	})
}

func convexJensenStatementsProblem() generator.Problem {
	return countCalcVerdicts("Quantas dessas afirmações sobre convexidade e a desigualdade de Jensen são verdadeiras?", []calcVerdict{
		{"f'' > 0 implica que f é convexa", true, "curvatura positiva significa convexa"},
		{"Jensen dá f((x+y)/2) <= (f(x)+f(y))/2 para f convexa", true, "o valor no ponto médio fica abaixo do ponto médio da corda"},
		{"e^x é convexa", true, "sua segunda derivada é e^x, que é positiva"},
		{"x^2 é convexa", true, "sua segunda derivada é 2"},
		{"Funções lineares são tanto convexas quanto côncavas", true, "a desigualdade que a define vale com igualdade"},
		{"Uma função convexa fica abaixo da corda entre dois pontos do gráfico", true, "esta é a definição por corda"},
		{"|x| é convexa", true, "é uma função definida por partes linear com um mínimo"},
		{"log x é côncava", true, "sua segunda derivada é negativa"},
		{"f'' < 0 implica que f é convexa", false, "curvatura negativa significa côncava"},
		{"Toda função convexa é linear", false, "x^2 é convexa e não é linear"},
		{"x^3 é convexa em R", false, "sua segunda derivada muda de sinal em zero"},
		{"Toda função convexa é limitada", false, "x^2 é convexa e ilimitada"},
		{"A desigualdade de Jensen se inverte para funções convexas", false, "a desigualdade vale na direção indicada"},
		{"e^x é côncava", false, "sua segunda derivada é positiva"},
		{"|x| é côncava", false, "ela é convexa"},
		{"A convexidade exige f'' > 0 em todo lugar", false, "uma função convexa não precisa ser duas vezes diferenciável"},
	})
}

func epsilonDeltaStatementsProblem() generator.Problem {
	return countCalcVerdicts("Quantas destas afirmações sobre a definição épsilon-delta da derivada são verdadeiras?", []calcVerdict{
		{"Ser diferenciável significa que o quociente de diferenças tem limite", true, "a derivada é esse limite"},
		{"A forma épsilon-delta controla o quociente de diferenças perto do ponto", true, "ela limita o erro em relação à derivada"},
		{"Diferenciabilidade implica continuidade", true, "uma função diferenciável tem limite igual ao seu valor"},
		{"A derivada de x^2 em 3 é 6", true, "a regra da potência dá 2x, e 2 vezes 3 é 6"},
		{"A derivada fornece a aproximação linear f(a+h) = f(a) + Lh + o(h)", true, "esta é a expansão de primeira ordem"},
		{"Estimativas épsilon-delta podem provar a diferenciabilidade", true, "elas verificam a definição de limite"},
		{"|x| não é diferenciável em 0", true, "os quocientes de diferenças laterais diferem"},
		{"A derivada em um ponto é única", true, "um limite é único"},
		{"Continuidade implica diferenciabilidade", false, "|x| é contínua, mas não diferenciável em zero"},
		{"A definição épsilon-delta de derivada só testa a continuidade", false, "ela controla o quociente de diferenças"},
		{"|x| é diferenciável em 0", false, "as inclinações à esquerda e à direita discordam"},
		{"A derivada de x^2 em 3 é 9", false, "9 é o valor da função, não a derivada"},
		{"Diferenciabilidade significa que a função é linear", false, "significa que existe uma aproximação linear localmente"},
		{"Métodos épsilon-delta não podem provar a diferenciabilidade", false, "eles são a definição"},
		{"Uma derivada pode assumir dois valores diferentes em um ponto", false, "os limites são únicos"},
		{"O limite do quociente de diferenças ignora o ponto", false, "ele é tomado quando x se aproxima desse ponto"},
	})
}
