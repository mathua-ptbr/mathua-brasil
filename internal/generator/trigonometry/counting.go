package trigonometry

import (
	"fmt"
	"math/rand"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
)

// A multiple-choice question asks the learner to recognise one value among
// several. A count question asks for every listed statement to be judged, so
// the same exact values become work rather than a choice. The pools below hold
// sixteen statements, eight true and eight false, and the answer is drawn
// uniformly from zero to eight before the statements are chosen. Drawing the
// answer first keeps the rare all-true and all-false cases as frequent as the
// middle ones, which a random sample of eight cannot do.

type trigVerdict struct {
	label string
	yes   bool
	note  string
}

const trigDraw = 8

func countTrigVerdicts(lead string, pool []trigVerdict) generator.Problem {
	var yes, no []trigVerdict
	for _, v := range pool {
		if v.yes {
			yes = append(yes, v)
		} else {
			no = append(no, v)
		}
	}
	count := rand.Intn(trigDraw + 1)
	if count > len(yes) {
		count = len(yes)
	}
	if trigDraw-count > len(no) {
		count = trigDraw - len(no)
	}
	var chosen []trigVerdict
	var question string
	for attempt := 0; attempt < 40; attempt++ {
		yesCopy := append([]trigVerdict(nil), yes...)
		noCopy := append([]trigVerdict(nil), no...)
		rand.Shuffle(len(yesCopy), func(i, j int) { yesCopy[i], yesCopy[j] = yesCopy[j], yesCopy[i] })
		rand.Shuffle(len(noCopy), func(i, j int) { noCopy[i], noCopy[j] = noCopy[j], noCopy[i] })
		chosen = append(append([]trigVerdict(nil), yesCopy[:count]...), noCopy[:trigDraw-count]...)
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
		verdict := "não"
		if v.yes {
			verdict = "sim"
		}
		notes[i] = fmt.Sprintf("%s: %s, %s", v.label, verdict, v.note)
	}
	return generator.Problem{
		Question:    question,
		Answer:      fmt.Sprintf("%d", count),
		Explanation: fmt.Sprintf("Exatamente %d das %d afirmações são verdadeiras.\n%s", count, trigDraw, strings.Join(notes, "\n")),
		Facts:       map[string]string{"count": fmt.Sprintf("%d", count)},
	}
}

func angleConversionProblem() generator.Problem {
	pool := []trigVerdict{
		{"30 graus = pi/6", true, "180 graus é pi, então 30 graus é um sexto de pi."},
		{"45 graus = pi/4", true, "45 graus é um oitavo de 360 graus."},
		{"60 graus = pi/3", true, "60 graus é um sexto de 360 graus."},
		{"90 graus = pi/2", true, "90 graus é um quarto de volta."},
		{"120 graus = 2pi/3", true, "120 graus é um terço de 360 graus."},
		{"180 graus = pi", true, "Meia volta é pi radianos."},
		{"270 graus = 3pi/2", true, "270 graus é três quartos de uma volta."},
		{"360 graus = 2pi", true, "Uma volta completa é 2pi radianos."},
		{"30 graus = pi/3", false, "30 graus é pi/6; pi/3 é 60 graus."},
		{"45 graus = pi/2", false, "45 graus é pi/4; pi/2 é 90 graus."},
		{"60 graus = pi/6", false, "60 graus é pi/3; pi/6 é 30 graus."},
		{"90 graus = pi", false, "90 graus é pi/2; pi é 180 graus."},
		{"120 graus = 3pi/2", false, "120 graus é 2pi/3; 3pi/2 é 270 graus."},
		{"135 graus = 2pi/3", false, "135 graus é 3pi/4; 2pi/3 é 120 graus."},
		{"210 graus = 5pi/6", false, "210 graus é 7pi/6; 5pi/6 é 150 graus."},
		{"300 graus = 4pi/3", false, "300 graus é 5pi/3; 4pi/3 é 240 graus."},
	}
	return countTrigVerdicts("Quantas dessas conversões de ângulos estão corretas?", pool)
}

func referenceAngleProblem() generator.Problem {
	pool := []trigVerdict{
		{"o ângulo de referência para 150 graus é 30 graus", true, "150 está 30 abaixo de 180."},
		{"o ângulo de referência para 210 graus é 30 graus", true, "210 está 30 além de 180."},
		{"o ângulo de referência para 300 graus é 60 graus", true, "300 está 60 abaixo de 360."},
		{"o ângulo de referência para 240 graus é 60 graus", true, "240 está 60 além de 180."},
		{"o ângulo de referência para 135 graus é 45 graus", true, "135 está 45 abaixo de 180."},
		{"o ângulo de referência para 225 graus é 45 graus", true, "225 está 45 além de 180."},
		{"o ângulo de referência para 120 graus é 60 graus", true, "120 está 60 abaixo de 180."},
		{"o ângulo de referência para 330 graus é 30 graus", true, "330 está 30 abaixo de 360."},
		{"o ângulo de referência para 150 graus é 60 graus", false, "O ângulo agudo em relação ao eixo x é 30 graus."},
		{"o ângulo de referência para 210 graus é 60 graus", false, "O ângulo agudo em relação ao eixo x é 30 graus."},
		{"o ângulo de referência para 300 graus é 30 graus", false, "O ângulo agudo em relação ao eixo x é 60 graus."},
		{"o ângulo de referência para 240 graus é 30 graus", false, "O ângulo agudo em relação ao eixo x é 60 graus."},
		{"o ângulo de referência para 135 graus é 30 graus", false, "O ângulo agudo em relação ao eixo x é 45 graus."},
		{"o ângulo de referência para 225 graus é 60 graus", false, "O ângulo agudo em relação ao eixo x é 45 graus."},
		{"o ângulo de referência para 120 graus é 30 graus", false, "O ângulo agudo em relação ao eixo x é 60 graus."},
		{"o ângulo de referência para 330 graus é 60 graus", false, "O ângulo agudo em relação ao eixo x é 30 graus."},
	}
	return countTrigVerdicts("Quantos desses ângulos de referência estão corretos?", pool)
}

func sineGraphProblem() generator.Problem {
	pool := []trigVerdict{
		{"y = sin x tem período 360 graus", true, "A função seno se repete a cada volta completa."},
		{"y = sin x tem amplitude 1", true, "Ela oscila uma unidade para cada lado do eixo."},
		{"y = sin x tem imagem [-1, 1]", true, "O máximo é 1 e o mínimo é -1."},
		{"y = sin x é uma função ímpar", true, "sin(-x) = -sin x."},
		{"y = sin x passa pela origem", true, "sen 0 = 0."},
		{"y = sen x tem zeros em múltiplos de 180 graus", true, "sen k pi = 0 para todo inteiro k."},
		{"y = sen x atinge seu máximo em 90 graus", true, "sen 90 graus = 1."},
		{"y = sen x tem mínimo de -1 em 270 graus", true, "sen 270 graus = -1."},
		{"y = sen x tem período 180 graus", false, "Esse é o período da tangente."},
		{"y = sen x tem amplitude 2", false, "A amplitude é 1."},
		{"y = sen x tem imagem [0, 1]", false, "Ele também assume valores negativos."},
		{"y = sen x é uma função par", false, "O cosseno é a função par."},
		{"y = sen x tem zeros em múltiplos de 90 graus", false, "Apenas os múltiplos de 180 graus são zeros."},
		{"y = sen x atinge seu máximo em 0 graus", false, "O máximo está em 90 graus."},
		{"y = sen x não tem mínimo", false, "O mínimo é -1."},
		{"y = sen x tem período pi radianos", false, "O período é 2pi radianos."},
	}
	return countTrigVerdicts("Quantas dessas afirmações sobre o gráfico do seno são verdadeiras?", pool)
}

func cosineGraphProblem() generator.Problem {
	pool := []trigVerdict{
		{"y = cos x tem período 360 graus", true, "A função cosseno se repete a cada volta completa."},
		{"y = cos x tem amplitude 1", true, "Ela oscila uma unidade para cada lado do eixo."},
		{"y = cos x tem imagem [-1, 1]", true, "O máximo é 1 e o mínimo é -1."},
		{"y = cos x é uma função par", true, "cos(-x) = cos x."},
		{"y = cos x tem valor 1 em 0 graus", true, "cos 0 = 1."},
		{"y = cos x tem zeros em 90 graus mais múltiplos de 180 graus", true, "cos 90 graus = 0."},
		{"y = cos x atinge seu máximo em 0 graus", true, "O valor ali é 1."},
		{"y = cos x tem mínimo de -1 em 180 graus", true, "cos 180 graus = -1."},
		{"y = cos x tem período 180 graus", false, "Esse é o período da tangente."},
		{"y = cos x tem amplitude 2", false, "A amplitude é 1."},
		{"y = cos x tem imagem [0, 1]", false, "Ele também assume valores negativos."},
		{"y = cos x é uma função ímpar", false, "O seno é a ímpar."},
		{"y = cos x tem valor 0 em 0 graus", false, "cos 0 = 1."},
		{"y = cos x tem zeros em múltiplos de 180 graus", false, "Os zeros são 90 graus mais múltiplos de 180 graus."},
		{"y = cos x atinge seu máximo em 90 graus", false, "O máximo é em 0 graus."},
		{"y = cos x tem período pi radianos", false, "O período é 2pi radianos."},
	}
	return countTrigVerdicts("Quantas dessas afirmações sobre o gráfico do cosseno são verdadeiras?", pool)
}

func tangentGraphProblem() generator.Problem {
	pool := []trigVerdict{
		{"y = tan x tem período 180 graus", true, "A tangente se repete a cada meia volta."},
		{"y = tan x tem imagem todos os números reais", true, "Ela assume todos os valores reais."},
		{"y = tan x é uma função ímpar", true, "tan(-x) = -tan x."},
		{"y = tan x tem assíntotas em 90 graus mais múltiplos de 180 graus", true, "O cosseno é zero ali."},
		{"y = tan x tem valor 0 em 0 graus", true, "tan 0 = 0."},
		{"y = tan x é crescente em (-90 graus, 90 graus)", true, "Sua derivada é secante ao quadrado, que é positiva."},
		{"y = tan x não tem amplitude", true, "Ela é ilimitada, então nenhuma amplitude é definida."},
		{"y = tan x tem zeros em múltiplos de 180 graus", true, "tan k pi = 0."},
		{"y = tan x tem período 360 graus", false, "O período é 180 graus."},
		{"y = tan x tem imagem [-1, 1]", false, "Ela é ilimitada."},
		{"y = tan x é uma função par", false, "A tangente é ímpar."},
		{"y = tan x tem assíntotas em múltiplos de 180 graus", false, "As assíntotas estão em 90 graus mais múltiplos de 180 graus."},
		{"y = tan x tem valor 1 em 0 graus", false, "tan 0 = 0."},
		{"y = tan x é decrescente em (-90 graus, 90 graus)", false, "Ela é crescente em cada ramo."},
		{"y = tan x tem amplitude 1", false, "Ela é ilimitada, então nenhuma amplitude é definida."},
		{"y = tan x tem zeros em 90 graus mais múltiplos de 180 graus", false, "Essas são suas assíntotas."},
	}
	return countTrigVerdicts("Quantas dessas afirmações sobre o gráfico da tangente são verdadeiras?", pool)
}

func graphTransformationProblem() generator.Problem {
	pool := []trigVerdict{
		{"y = 2 sen x tem amplitude 2", true, "O coeficiente do seno é a amplitude."},
		{"y = 3 cos x tem amplitude 3", true, "O coeficiente do cosseno é a amplitude."},
		{"y = sen(2x) tem período 180 graus", true, "O período é 360 dividido por 2."},
		{"y = cos(3x) tem período 120 graus", true, "O período é 360 dividido por 3."},
		{"y = sen x + 4 tem deslocamento vertical 4", true, "A constante somada fora da função desloca o gráfico para cima."},
		{"y = sen(x - 30 graus) tem deslocamento de fase 30 graus para a direita", true, "Subtrair dentro da função desloca o gráfico para a direita."},
		{"y = -sen x é uma reflexão de y = sen x em relação ao eixo x", true, "O sinal negativo inverte todos os valores."},
		{"y = sen x + 2 tem imagem [1, 3]", true, "Somar 2 desloca [-1, 1] para [1, 3]."},
		{"y = 2 sen x tem amplitude 1", false, "A amplitude é 2."},
		{"y = sen(2x) tem período 360 graus", false, "O período é 180 graus."},
		{"y = cos(3x) tem período 360 graus", false, "O período é 120 graus."},
		{"y = sen x + 4 tem deslocamento vertical -4", false, "O deslocamento é 4 para cima."},
		{"y = sen(x - 30 graus) tem deslocamento de fase 30 graus para a esquerda", false, "Ele desloca 30 graus para a direita."},
		{"y = sen x + 2 tem imagem [-1, 1]", false, "Somar 2 altera a imagem para [1, 3]."},
		{"y = -sen x tem amplitude -1", false, "A amplitude é positiva; é 1."},
		{"y = 3 cos x tem amplitude 1/3", false, "A amplitude é 3."},
	}
	return countTrigVerdicts("Quantas dessas afirmações sobre gráficos de seno e cosseno transformados são verdadeiras?", pool)
}

func inverseFunctionProblem() generator.Problem {
	pool := []trigVerdict{
		{"arcsin tem domínio [-1, 1]", true, "O seno só assume valores entre -1 e 1."},
		{"arccos tem imagem [0, pi]", true, "O arco-cosseno principal retorna ângulos de 0 a pi."},
		{"arctan tem imagem (-pi/2, pi/2)", true, "O arco-tangente principal fica entre as duas assíntotas verticais."},
		{"arcsin(sen x) = x apenas em [-pi/2, pi/2]", true, "Fora desse intervalo, a inversa retorna o ângulo principal."},
		{"arctan é definida para todo número real", true, "A tangente cobre todos os valores reais em (-pi/2, pi/2)."},
		{"arccos é decrescente em [-1, 1]", true, "Valores maiores de cosseno correspondem a ângulos menores."},
		{"arcsin é uma função ímpar", true, "arcsin(-x) = -arcsin(x)."},
		{"arctan tem assíntotas horizontais y = pi/2 e y = -pi/2", true, "O gráfico se aproxima desses níveis, mas nunca os alcança."},
		{"arcsin tem imagem [0, pi]", false, "Sua imagem é [-pi/2, pi/2]."},
		{"arccos tem domínio [-pi/2, pi/2]", false, "Seu domínio é [-1, 1]."},
		{"arctan tem imagem igual a todos os números reais", false, "Sua imagem é (-pi/2, pi/2)."},
		{"arcsin é definida para todo número real", false, "Seu domínio é [-1, 1]."},
		{"arccos é uma função ímpar", false, "arccos(-x) = pi - arccos(x), então não é nem ímpar nem par."},
		{"toda função trigonométrica inversa tem período 2pi", false, "As funções inversas principais não são periódicas."},
		{"arcsin(sin x) = x para todo x real", false, "Isso falha fora de [-pi/2, pi/2]."},
		{"arctan tem uma assíntota vertical em x = pi/2", false, "Ela tem assíntotas horizontais, em vez disso."},
	}
	return countTrigVerdicts("Quantas dessas afirmações sobre funções trigonométricas inversas são verdadeiras?", pool)
}

func arcsineProblem() generator.Problem {
	pool := []trigVerdict{
		{"y = arcsin x tem domínio [-1, 1]", true, "Apenas essas entradas são valores de seno."},
		{"y = arcsin x tem imagem [-pi/2, pi/2]", true, "Este é o ramo principal."},
		{"y = arcsin x é crescente", true, "O seno é crescente no intervalo principal."},
		{"y = arcsin x é ímpar", true, "arcsin(-x) = -arcsin(x)."},
		{"arcsin 0 = 0", true, "sen 0 = 0."},
		{"arcsin 1 = pi/2", true, "sin(pi/2) = 1."},
		{"arcsin(-1) = -pi/2", true, "sin(-pi/2) = -1."},
		{"o gráfico de arcsin passa pela origem", true, "arcsin 0 = 0."},
		{"y = arcsin x tem imagem [0, pi]", false, "Esse é o contradomínio de arccos."},
		{"y = arcsin x tem domínio todos os números reais", false, "Seu domínio é [-1, 1]."},
		{"y = arcsin x é decrescente", false, "Ela é crescente."},
		{"y = arcsin x é par", false, "Ela é ímpar."},
		{"arcsin 1 = 0", false, "arcsin 1 = pi/2."},
		{"arcsin 0 = pi/2", false, "arcsin 0 = 0."},
		{"arcsin(-1) = pi/2", false, "arcsin(-1) = -pi/2."},
		{"y = arcsin x tem período 2pi", false, "O ramo principal não é periódico."},
	}
	return countTrigVerdicts("Quantas dessas afirmações sobre y = arcsin x são verdadeiras?", pool)
}

func arccosineProblem() generator.Problem {
	pool := []trigVerdict{
		{"y = arccos x tem domínio [-1, 1]", true, "Apenas esses valores de entrada são valores de cosseno."},
		{"y = arccos x tem contradomínio [0, pi]", true, "Este é o ramo principal."},
		{"y = arccos x é decrescente", true, "Valores maiores de cosseno dão ângulos menores."},
		{"arccos 1 = 0", true, "cos 0 = 1."},
		{"arccos 0 = pi/2", true, "cos(pi/2) = 0."},
		{"arccos(-1) = pi", true, "cos pi = -1."},
		{"arccos(-x) = pi - arccos x", true, "Essa identidade decorre do círculo trigonométrico."},
		{"a interseção com o eixo y de y = arccos x é pi/2", true, "arccos 0 = pi/2."},
		{"y = arccos x tem contradomínio [-pi/2, pi/2]", false, "Esse é o contradomínio de arcsin."},
		{"y = arccos x é crescente", false, "Ela é decrescente."},
		{"y = arccos x é ímpar", false, "Ela não é par nem ímpar."},
		{"arccos 0 = 0", false, "arccos 0 = pi/2."},
		{"arccos 1 = pi/2", false, "arccos 1 = 0."},
		{"arccos(-1) = 0", false, "arccos(-1) = pi."},
		{"y = arccos x tem domínio todos os números reais", false, "Seu domínio é [-1, 1]."},
		{"y = arccos x tem período 2pi", false, "O ramo principal não é periódico."},
	}
	return countTrigVerdicts("Quantas dessas afirmações sobre y = arccos x são verdadeiras?", pool)
}

func arctangentProblem() generator.Problem {
	pool := []trigVerdict{
		{"y = arctan x tem domínio todos os números reais", true, "Todo número real é um valor de tangente."},
		{"y = arctan x tem imagem (-pi/2, pi/2)", true, "Este é o ramo principal."},
		{"y = arctan x é crescente", true, "A tangente é crescente no intervalo principal."},
		{"y = arctan x é ímpar", true, "arctan(-x) = -arctan(x)."},
		{"arctan 0 = 0", true, "tan 0 = 0."},
		{"arctan 1 = pi/4", true, "tan(pi/4) = 1."},
		{"y = arctan x tem assíntotas horizontais y = pi/2 e y = -pi/2", true, "O gráfico se aproxima desses níveis."},
		{"y = arctan x passa pela origem", true, "arctan 0 = 0."},
		{"y = arctan x tem imagem [0, pi]", false, "Esse é o contradomínio de arccos."},
		{"y = arctan x é decrescente", false, "Ela é crescente."},
		{"y = arctan x é par", false, "Ela é ímpar."},
		{"y = arctan x tem período pi", false, "O ramo principal não é periódico."},
		{"y = arctan x tem assíntotas verticais", false, "Ela tem assíntotas horizontais."},
		{"arctan 1 = pi/2", false, "arctan 1 = pi/4."},
		{"arctan 0 = pi/2", false, "arctan 0 = 0."},
		{"y = arctan x tem um máximo em x = 1", false, "Ela é crescente e não tem máximo."},
	}
	return countTrigVerdicts("Quantas dessas afirmações sobre y = arctan x são verdadeiras?", pool)
}

func arccotangentProblem() generator.Problem {
	pool := []trigVerdict{
		{"y = arccot x tem domínio todos os números reais", true, "Todo número real é um valor de cotangente."},
		{"y = arccot x tem imagem (0, pi)", true, "Este é o ramo principal padrão."},
		{"y = arccot x é decrescente", true, "A cotangente é decrescente em (0, pi)."},
		{"arccot 0 = pi/2", true, "cot(pi/2) = 0."},
		{"arccot 1 = pi/4", true, "cot(pi/4) = 1."},
		{"y = arccot x tem assíntotas horizontais y = 0 e y = pi", true, "O gráfico se aproxima desses níveis."},
		{"arccot(-x) = pi - arccot x", true, "Esta identidade decorre do ramo principal."},
		{"o gráfico de arccot nunca toca o eixo x", true, "Ele se aproxima de 0 apenas como assíntota."},
		{"y = arccot x tem imagem (-pi/2, pi/2)", false, "Essa é a imagem de arctan."},
		{"y = arccot x é crescente", false, "Ela é decrescente."},
		{"y = arccot x é ímpar", false, "Ela não é par nem ímpar."},
		{"arccot 0 = 0", false, "arccot 0 = pi/2."},
		{"arccot 1 = pi/2", false, "arccot 1 = pi/4."},
		{"y = arccot x tem período pi", false, "O ramo principal não é periódico."},
		{"y = arccot x tem assíntotas verticais", false, "Ela tem assíntotas horizontais."},
		{"y = arccot x passa pela origem", false, "Ele tem intercepto y igual a pi/2."},
	}
	return countTrigVerdicts("Quantas dessas afirmações sobre y = arccot x são verdadeiras?", pool)
}

func inverseGraphProblem() generator.Problem {
	pool := []trigVerdict{
		{"o gráfico de arcsin passa pela origem", true, "arcsin 0 = 0."},
		{"o gráfico de arccos vai de (-1, pi) a (1, 0)", true, "Ele é decrescente em todo o seu domínio."},
		{"o gráfico de arctan tem duas assíntotas horizontais", true, "Elas são y = pi/2 e y = -pi/2."},
		{"o gráfico de arccot é decrescente", true, "A cotangente é decrescente em (0, pi)."},
		{"o gráfico de uma função trigonométrica inversa é a reflexão da função original restrita em relação a y = x", true, "Os gráficos inversos trocam x e y."},
		{"o domínio de um gráfico inverso é a imagem da função original restrita", true, "Entradas e saídas são trocadas."},
		{"o gráfico de arctan cruza a origem", true, "arctan 0 = 0."},
		{"o intercepto y de arccos é pi/2", true, "arccos 0 = pi/2."},
		{"o gráfico de arcsin tem assíntotas verticais", false, "Ele é definido no intervalo fechado [-1, 1]."},
		{"o gráfico de arccos é crescente", false, "Ela é decrescente."},
		{"o gráfico de arctan tem imagem [0, pi]", false, "Sua imagem é (-pi/2, pi/2)."},
		{"o gráfico de arccot passa pela origem", false, "Seu intercepto y é pi/2."},
		{"o gráfico de arcsin tem imagem [0, pi]", false, "Sua imagem é [-pi/2, pi/2]."},
		{"o gráfico de arccos tem uma assíntota vertical em x = 0", false, "Ele é definido em x = 0."},
		{"o gráfico de arctan é periódico", false, "O ramo principal não é periódico."},
		{"o gráfico de arccot é o mesmo que o gráfico de arctan deslocado para cima", false, "Suas formas e assíntotas diferem."},
	}
	return countTrigVerdicts("Quantas dessas afirmações sobre gráficos de funções trigonométricas inversas são verdadeiras?", pool)
}

func reciprocalGraphProblem() generator.Problem {
	pool := []trigVerdict{
		{"y = csc x tem assíntotas verticais em múltiplos de pi", true, "O seno é zero nesses pontos."},
		{"y = sec x tem assíntotas verticais em pi/2 mais múltiplos de pi", true, "O cosseno é zero ali."},
		{"y = cot x tem assíntotas verticais em múltiplos de pi", true, "A tangente é zero nesses pontos."},
		{"o contradomínio de csc é (-infinito, -1] união [1, infinito)", true, "É a recíproca do seno."},
		{"sec é uma função par", true, "sec(-x) = sec(x)."},
		{"csc é uma função ímpar", true, "csc(-x) = -csc(x)."},
		{"cot é decrescente em cada intervalo entre suas assíntotas", true, "Sua derivada é -csc^2 x."},
		{"o período de cot é pi", true, "A cotangente se repete a cada pi."},
		{"o contradomínio de csc é [-1, 1]", false, "A cossecante nunca assume valores entre -1 e 1."},
		{"sec é uma função ímpar", false, "É par."},
		{"o período de cot é 2pi", false, "É pi."},
		{"csc está definida em x = 0", false, "O seno é zero em 0, então a cossecante é indefinida."},
		{"sec tem zeros em pi/2 mais múltiplos de pi", false, "Essas são suas assíntotas."},
		{"o contradomínio de cot é [-1, 1]", false, "Seu contradomínio é todos os números reais."},
		{"csc tem amplitude 1", false, "Gráficos de recíprocas são ilimitados, então não têm amplitude."},
		{"cot é uma função par", false, "Ela é ímpar."},
	}
	return countTrigVerdicts("Quantas dessas afirmações sobre gráficos de funções trigonométricas recíprocas são verdadeiras?", pool)
}

func hyperbolicDerivativeProblem() generator.Problem {
	pool := []trigVerdict{
		{"d/dx sinh x = cosh x", true, "O seno e o cosseno hiperbólicos se diferenciam um no outro."},
		{"d/dx cosh x = sinh x", true, "Esta é a derivada padrão."},
		{"d/dx tanh x = sech^2 x", true, "A derivada é positiva e atinge o máximo em zero."},
		{"d/dx sech x = -sech x tanh x", true, "Isso espelha a derivada da secante."},
		{"d/dx coth x = -csch^2 x", true, "A derivada é negativa em todos os pontos onde está definida."},
		{"d/dx csch x = -csch x coth x", true, "Isso espelha a derivada da cossecante."},
		{"d/dx arcsinh x = 1/sqrt(x^2 + 1)", true, "O seno hiperbólico inverso tem esta derivada."},
		{"d/dx arctanh x = 1/(1 - x^2)", true, "Isso vale para |x| < 1."},
		{"d/dx sinh x = sech x", false, "A derivada é cosh x."},
		{"d/dx cosh x = -sinh x", false, "A derivada é sinh x."},
		{"d/dx tanh x = tanh^2 x", false, "A derivada é sech^2 x."},
		{"d/dx sech x = sech x tanh x", false, "A derivada correta tem um sinal de menos."},
		{"d/dx coth x = csch^2 x", false, "A derivada correta tem um sinal de menos."},
		{"d/dx arcsinh x = 1/sqrt(1 - x^2)", false, "Essa é a derivada de arcsin."},
		{"d/dx arctanh x = 1/(x^2 - 1)", false, "O denominador é 1 - x^2."},
		{"d/dx csch x = csch x coth x", false, "A derivada correta tem um sinal de menos."},
	}
	return countTrigVerdicts("Quantas dessas afirmações sobre derivadas hiperbólicas são verdadeiras?", pool)
}
