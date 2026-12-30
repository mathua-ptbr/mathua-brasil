package numerical

import (
	"fmt"
	"math/rand"
	"strconv"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
)

// The numerical-analysis corpus used to label several concepts multiple
// choice only because their generators asked for a definition. These pools
// keep the idea but ask for a count, which is production work: the learner
// has to judge each statement instead of recognising one option.
type numaVerdict struct {
	label string
	yes   bool
	note  string
}

const numaDraw = 8

// countNumaVerdicts draws the answer uniformly from 0 to 8, then takes that
// many true statements and the rest false ones. Drawing the count first keeps
// every answer reachable; sampling eight from a pool with extra entries would
// make 0 and 8 vanishingly rare.
func countNumaVerdicts(lead string, pool []numaVerdict) generator.Problem {
	var yes, no []numaVerdict
	for _, v := range pool {
		if v.yes {
			yes = append(yes, v)
		} else {
			no = append(no, v)
		}
	}
	rand.Shuffle(len(yes), func(i, j int) { yes[i], yes[j] = yes[j], yes[i] })
	rand.Shuffle(len(no), func(i, j int) { no[i], no[j] = no[j], no[i] })

	var count int
	var chosen []numaVerdict
	for attempt := 0; attempt < 40; attempt++ {
		count = rand.Intn(numaDraw + 1)
		chosen = append([]numaVerdict{}, yes[:count]...)
		chosen = append(chosen, no[:numaDraw-count]...)
		rand.Shuffle(len(chosen), func(i, j int) { chosen[i], chosen[j] = chosen[j], chosen[i] })
		if !strings.Contains(lead, strconv.Itoa(count)) {
			break
		}
	}

	parts := make([]string, 0, len(chosen))
	notes := make([]string, 0, len(chosen))
	for i, v := range chosen {
		parts = append(parts, fmt.Sprintf("(%c) %s", rune('a'+i), v.label))
		verdict := "falso"
		if v.yes {
			verdict = "verdadeiro"
		}
		notes = append(notes, fmt.Sprintf("%s: %s, %s", v.label, verdict, v.note))
	}

	return generator.Problem{
		Question:    fmt.Sprintf("%s (a) ... (h) abaixo. Quantas são verdadeiras? (digite um número)\n\n%s", lead, strings.Join(parts, "\n")),
		Answer:      strconv.Itoa(count),
		Explanation: fmt.Sprintf("Exatamente %d das oito afirmações são verdadeiras.\n%s", count, strings.Join(notes, "\n")),
		Facts:       map[string]string{"count": strconv.Itoa(count)},
	}
}

func roundoffProblem() generator.Problem {
	return countNumaVerdicts("Considere estas afirmações sobre arredondamento em ponto flutuante.", []numaVerdict{
		{"o épsilon de máquina é a diferença entre 1 e o próximo número representável", true, "ele limita o arredondamento relativo em 1"},
		{"subtrair números quase iguais pode cancelar dígitos significativos", true, "isso é cancelamento catastrófico"},
		{"o erro relativo é |x - xhat|/|x| para x diferente de zero", true, "a normalização usual"},
		{"o erro de arredondamento vem da aritmética de precisão finita", true, "os reais são armazenados com um número finito de bits"},
		{"somar um número pequeno a um grande pode perder o pequeno", true, "seu expoente está muito abaixo"},
		{"a precisão dupla IEEE carrega cerca de 16 dígitos decimais", true, "53 bits equivalem a cerca de 15,95 dígitos"},
		{"o cancelamento é pior quando os operandos têm valores próximos", true, "os dígitos iniciais coincidem e desaparecem"},
		{"o erro pode crescer quando muitas operações são encadeadas", true, "cada passo pode adicionar um arredondamento"},
		{"o arredondamento é eliminado usando ponto flutuante exatamente", false, "o ponto flutuante não é exato para a maioria dos reais"},
		{"o épsilon de máquina é o maior número representável", false, "é uma diferença próxima de 1"},
		{"o erro relativo é sempre maior que o erro absoluto", false, "a comparação depende da magnitude"},
		{"subtrair dois números próximos é numericamente seguro", false, "isso pode cancelar dígitos"},
		{"a precisão dupla IEEE carrega cerca de 32 dígitos decimais", false, "ela carrega cerca de 16"},
		{"o arredondamento depende apenas da velocidade do hardware", false, "depende da precisão e das operações"},
		{"somar muitos números pequenos em qualquer ordem dá resultados idênticos", false, "a ordem altera o arredondamento"},
		{"o erro absoluto limita o erro relativo para todo número", false, "um x minúsculo quebra essa afirmação"},
	})
}

func stabilityProblem() generator.Problem {
	return countNumaVerdicts("Considere estas afirmações sobre estabilidade numérica.", []numaVerdict{
		{"um algoritmo estável mantém limitado o efeito de perturbações na entrada", true, "o erro não explode"},
		{"um algoritmo estável no sentido reverso resolve exatamente um problema próximo", true, "a resposta calculada é exata para dados perturbados"},
		{"o condicionamento é uma propriedade do problema, não do algoritmo", true, "ele mede a sensibilidade"},
		{"um problema mal condicionado pode derrotar qualquer algoritmo", true, "os dados por si só perdem informação"},
		{"a estabilidade diz respeito ao crescimento do erro durante a computação", true, "o arredondamento não deve ser amplificado"},
		{"o erro direto mede a distância até a resposta exata", true, "erro de saída"},
		{"um algoritmo estável ainda pode ser impreciso em um problema mal condicionado", true, "a estabilidade não pode criar informação"},
		{"o pivoteamento melhora a estabilidade na eliminação de Gauss", true, "ele evita pivôs muito pequenos"},
		{"estabilidade e condicionamento são a mesma propriedade", false, "um é o algoritmo, o outro o problema"},
		{"um problema bem condicionado garante que todo algoritmo seja preciso", false, "um algoritmo instável ainda pode falhar"},
		{"um algoritmo instável sempre dá um sinal errado", false, "o erro pode ser pequeno em alguns dados"},
		{"a estabilidade reversa implica erro direto pequeno para todo problema", false, "o condicionamento intervém"},
		{"o condicionamento depende do algoritmo usado", false, "ele é intrínseco ao problema"},
		{"algoritmos instáveis são sempre mais rápidos", false, "velocidade e estabilidade são independentes"},
		{"um algoritmo estável não pode amplificar o arredondamento de forma alguma", false, "amplificação limitada é permitida"},
		{"erro direto e erro reverso são sempre iguais", false, "eles medem coisas diferentes"},
	})
}

func taylorErrorProblem() generator.Problem {
	return countNumaVerdicts("Considere estas afirmações sobre o erro de truncamento de Taylor.", []numaVerdict{
		{"O teorema de Taylor fornece um termo de resto para o erro de truncamento", true, "o resto limita a cauda"},
		{"truncar após o termo linear deixa um erro O(h^2)", true, "o termo quadrático é omitido primeiro"},
		{"o resto de Lagrange envolve uma derivada em um ponto desconhecido", true, "a forma do valor médio"},
		{"um passo menor geralmente reduz o erro de truncamento", true, "os termos omitidos diminuem"},
		{"o erro de truncamento vem de substituir uma função por um polinômio", true, "a série é cortada"},
		{"um método de Taylor de ordem n tem erro local O(h^(n+1))", true, "uma potência a mais que a ordem"},
		{"uma ordem maior geralmente dá um erro de truncamento menor", true, "mais termos são mantidos"},
		{"o resto pode ser limitado pelo máximo da próxima derivada", true, "uma estimativa padrão"},
		{"o erro de truncamento de Taylor é causado por arredondamento em ponto flutuante", false, "isso é erro de arredondamento, não de truncamento"},
		{"o resto de Taylor é não nulo apenas no ponto de expansão", false, "ele se anula ali e cresce ao se afastar"},
		{"aumentar o passo sempre reduz o erro de truncamento", false, "h maior significa uma cauda maior"},
		{"o teorema de Taylor se aplica apenas a polinômios", false, "ele se aplica a funções suaves"},
		{"o resto não depende do tamanho do passo", false, "ele escala com h"},
		{"erro de truncamento e erro de arredondamento são a mesma coisa", false, "um é matemático, o outro é de precisão finita"},
		{"um método de primeira ordem tem erro local O(h^3)", false, "ele tem O(h^2)"},
		{"as séries de Taylor convergem para toda função suave em todo intervalo", false, "o raio pode ser finito"},
	})
}

func falsePositionProblem() generator.Problem {
	return countNumaVerdicts("Considere estas afirmações sobre o método da falsa posição.", []numaVerdict{
		{"a regula falsi mantém um intervalo com mudança de sinal", true, "o intervalo é o invariante do método"},
		{"o método usa uma reta secante pelos extremos do intervalo", true, "essa é a falsa posição"},
		{"a convergência geralmente é linear", true, "a forma básica não é quadrática"},
		{"a forma básica sempre mantém um extremo após uma atualização", true, "ela substitui apenas um lado"},
		{"é geralmente mais lenta que o método da secante", true, "o intervalo pode travar um lado"},
		{"precisa de f(a) e f(b) com sinais opostos", true, "é necessário um intervalo"},
		{"pode travar quando um extremo nunca é atualizado", true, "a variante de Illinois resolve isso"},
		{"a variante de Illinois acelera o método básico", true, "ela reescala o lado estagnado"},
		{"regula falsi pode ser aplicada sem mudança de sinal", false, "então nenhum intervalo é garantido"},
		{"sua convergência é quadrática em geral", false, "esse é o comportamento do método da secante"},
		{"ela sempre descarta ambos os extremos a cada passo", false, "um extremo permanece"},
		{"ela usa a derivada de f", false, "ela usa apenas valores da função"},
		{"é idêntica ao método de Newton", false, "Newton usa uma reta tangente em um ponto"},
		{"não pode travar", false, "a forma básica pode"},
		{"exige um intervalo inicial de largura um", false, "qualquer largura com mudança de sinal funciona"},
		{"converge apenas para polinômios", false, "a continuidade é o requisito usual"},
	})
}

func multipleRootProblem() generator.Problem {
	return countNumaVerdicts("Considere estas afirmações sobre raízes múltiplas.", []numaVerdict{
		{"uma raiz de multiplicidade maior que um também faz f' ser zero", true, "a derivada compartilha o fator"},
		{"o método de Newton converge linearmente em uma raiz múltipla em geral", true, "a taxa quadrática é perdida"},
		{"o Newton modificado com multiplicidade conhecida m usa x - m f/f'", true, "a multiplicidade reescala o passo"},
		{"a deflação remove um fator de raiz encontrada", true, "divida por (x - r)"},
		{"uma raiz dupla toca o eixo sem cruzá-lo", true, "o sinal não muda"},
		{"a multiplicidade é a ordem da primeira derivada não nula", true, "uma caracterização padrão"},
		{"métodos de bracketing podem perder uma raiz de multiplicidade par", true, "não há mudança de sinal"},
		{"raízes múltiplas tornam o problema mal condicionado", true, "pequenas mudanças nos dados deslocam a raiz"},
		{"em uma raiz dupla f' é não nula", false, "f' se anula ali"},
		{"o método de Newton é quadrático em uma raiz múltipla sem modificação", false, "ele degrada para linear"},
		{"uma raiz múltipla sempre muda de sinal", false, "multiplicidade par não"},
		{"a deflação aumenta a multiplicidade", false, "ela remove um fator"},
		{"a multiplicidade é o valor de f na raiz", false, "esse valor é zero"},
		{"a bissecção sempre encontra raízes de multiplicidade par", false, "ela precisa de uma mudança de sinal"},
		{"raízes múltiplas são bem condicionadas", false, "elas são sensíveis"},
		{"uma raiz tripla faz f'' ser não nula", false, "f'' também se anula"},
	})
}

func bracketingProblem() generator.Problem {
	return countNumaVerdicts("Considere estas afirmações sobre métodos de bracketing.", []numaVerdict{
		{"a bissecção precisa de uma mudança de sinal no intervalo", true, "isso garante uma raiz"},
		{"o teorema do valor intermediário justifica um bracketing", true, "continuidade mais sinais opostos"},
		{"a bissecção divide o intervalo pela metade a cada passo", true, "o ponto médio substitui um dos lados"},
		{"a bissecção converge linearmente com taxa 1/2", true, "o erro é reduzido à metade a cada passo"},
		{"uma raiz de multiplicidade par pode não produzir mudança de sinal", true, "a função pode permanecer de um lado"},
		{"o intervalo sempre contém uma raiz se f for contínua", true, "pelo teorema do valor intermediário"},
		{"a bissecção é robusta, mas lenta", true, "ela ignora informações da derivada"},
		{"um intervalo de largura w precisa de cerca de log2(w/tol) passos", true, "cada passo divide a largura pela metade"},
		{"a bissecção exige a derivada", false, "ela usa apenas valores da função"},
		{"a bissecção converge quadraticamente", false, "ela é linear"},
		{"uma mudança de sinal garante uma raiz simples", false, "a raiz pode ser um cruzamento de multiplicidade ímpar"},
		{"a bissecção dobra o intervalo a cada passo", false, "ela o divide pela metade"},
		{"o método do intervalo funciona para funções descontínuas sem suposições", false, "a continuidade é necessária"},
		{"a bissecção sempre encontra todas as raízes de uma vez", false, "ela encontra uma raiz em um intervalo"},
		{"um intervalo deve ter largura um", false, "qualquer largura é permitida"},
		{"a bissecção pode divergir para funções contínuas", false, "o intervalo se contrai até uma raiz"},
	})
}

func interpErrorProblem() generator.Problem {
	return countNumaVerdicts("Considere estas afirmações sobre o erro de interpolação.", []numaVerdict{
		{"o erro tem um fator igual ao produto de (x - x_i)", true, "o polinômio nodal"},
		{"mais nós nem sempre reduzem o erro máximo", true, "o fenômeno de Runge é o contraexemplo"},
		{"o fenômeno de Runge mostra que a interpolação de alto grau pode oscilar", true, "as extremidades oscilam mais"},
		{"um polinômio de grau n é determinado por n+1 pontos", true, "contando os coeficientes"},
		{"a fórmula do erro envolve uma derivada de ordem n+1", true, "uma ordem acima do interpolante"},
		{"nós igualmente espaçados podem gerar grandes oscilações nas extremidades", true, "a constante de Lebesgue cresce"},
		{"o interpolante coincide exatamente com os dados nos nós", true, "essa é a condição de interpolação"},
		{"o erro de interpolação é zero em cada nó", true, "o interpolante passa por eles"},
		{"o erro de interpolação é zero em toda parte para quaisquer dados", false, "apenas nos nós"},
		{"adicionar nós sempre reduz o erro", false, "fenômeno de Runge"},
		{"o fenômeno de Runge afeta apenas a interpolação de grau baixo", false, "ele aparece em grau alto"},
		{"n+1 pontos determinam um polinômio de grau n+1", false, "eles determinam grau no máximo n"},
		{"a fórmula do erro não envolve derivada", false, "a (n+1)-ésima derivada aparece"},
		{"nós igualmente espaçados sempre minimizam o erro", false, "os nós de Chebyshev se saem melhor"},
		{"o interpolante não precisa passar pelos dados", false, "ele deve interpolar"},
		{"o erro de interpolação é independente da posição dos nós", false, "o polinômio nodal depende disso"},
	})
}

func chebyshevProblem() generator.Problem {
	return countNumaVerdicts("Considere estas afirmações sobre a interpolação de Chebyshev.", []numaVerdict{
		{"os nós de Chebyshev minimizam o erro máximo de interpolação em [-1,1]", true, "eles controlam o polinômio nodal"},
		{"os nós de Chebyshev são cos((2k+1)pi/(2n))", true, "a fórmula padrão"},
		{"os polinômios de Chebyshev satisfazem T_n(cos t) = cos(nt)", true, "a identidade que os define"},
		{"os extremos de T_n em [-1,1] têm módulo um", true, "equioscillation"},
		{"os nós de Chebyshev se concentram perto das extremidades", true, "o espaçamento em cosseno"},
		{"T_n tem n raízes simples em (-1,1)", true, "os nós de Chebyshev"},
		{"a interpolação de Chebyshev reduz as oscilações de Runge", true, "o erro nas extremidades é controlado"},
		{"T_0 = 1 e T_1 = x", true, "os dois primeiros polinômios"},
		{"os nós de Chebyshev são igualmente espaçados", false, "eles se agrupam nas extremidades"},
		{"os nós de Chebyshev maximizam o erro de interpolação", false, "eles o minimizam"},
		{"T_n(cos t) = sin(nt)", false, "a identidade usa cosseno"},
		{"os extremos de T_n crescem como 2^n em [-1,1]", false, "eles permanecem com magnitude um"},
		{"os nós de Chebyshev se agrupam no ponto médio", false, "eles se agrupam nas extremidades"},
		{"T_n tem n raízes duplas", false, "as raízes são simples"},
		{"a interpolação de Chebyshev aumenta as oscilações de Runge", false, "ela as reduz"},
		{"T_1 = 2x", false, "T_1 = x"},
	})
}

func splinesProblem() generator.Problem {
	return countNumaVerdicts("Considere estas afirmações sobre splines cúbicas.", []numaVerdict{
		{"uma spline cúbica é polinomial por partes de grau três e duas vezes continuamente diferenciável", true, "a suavidade padrão"},
		{"splines naturais definem a segunda derivada como zero nas extremidades", true, "a condição de contorno natural"},
		{"splines fixadas prescrevem as inclinações nas extremidades", true, "a condição fixada"},
		{"os coeficientes da spline resolvem um sistema tridiagonal", true, "cada nó acopla os vizinhos"},
		{"uma spline cúbica interpola todos os pontos de dados", true, "essa é a condição de interpolação"},
		{"splines evitam a oscilação de Runge de polinômios de grau alto", true, "grau baixo em cada parte"},
		{"uma spline cúbica não é um único polinômio cúbico em todo o intervalo", true, "ela é por partes"},
		{"os nós são os pontos de dados onde as partes se unem", true, "a escolha usual"},
		{"uma spline cúbica é um único polinômio cúbico em toda parte", false, "ela muda os coeficientes nos nós"},
		{"uma spline natural define a primeira derivada como zero nas extremidades", false, "ela define a segunda derivada"},
		{"splines fixos prescrevem a curvatura nos extremos", false, "eles prescrevem as inclinações"},
		{"o sistema do spline é denso e não estruturado", false, "ele é tridiagonal"},
		{"um spline cúbico não precisa coincidir com os dados", false, "ele interpola"},
		{"splines sempre oscilam mais que interpolantes de grau alto", false, "eles reduzem a oscilação"},
		{"um spline cúbico é diferenciável apenas uma vez", false, "ele é duas vezes diferenciável"},
		{"os nós são apenas os extremos", false, "eles são os pontos de dados interiores"},
	})
}
