package complex

import (
	"fmt"
	"math/rand"
	"strconv"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
)

// A complex analysis statement is either true or false, and the learner counts
// how many of eight are true. The answer is a number the grader checks, so the
// exercise tests the property rather than the recognition of a wording.
type complexVerdict struct {
	label string
	yes   bool
	note  string
}

const complexDraw = 8

func countComplexVerdicts(lead string, pool []complexVerdict) generator.Problem {
	var yes, no []complexVerdict
	for _, v := range pool {
		if v.yes {
			yes = append(yes, v)
		} else {
			no = append(no, v)
		}
	}
	for attempt := 0; attempt < 40; attempt++ {
		count := rand.Intn(complexDraw + 1)
		if count > len(yes) {
			count = len(yes)
		}
		if complexDraw-count > len(no) {
			count = complexDraw - len(no)
		}
		ys := append([]complexVerdict(nil), yes...)
		ns := append([]complexVerdict(nil), no...)
		rand.Shuffle(len(ys), func(i, j int) { ys[i], ys[j] = ys[j], ys[i] })
		rand.Shuffle(len(ns), func(i, j int) { ns[i], ns[j] = ns[j], ns[i] })
		chosen := append([]complexVerdict(nil), ys[:count]...)
		chosen = append(chosen, ns[:complexDraw-count]...)
		rand.Shuffle(len(chosen), func(i, j int) { chosen[i], chosen[j] = chosen[j], chosen[i] })

		parts := make([]string, len(chosen))
		notes := make([]string, len(chosen))
		for i, v := range chosen {
			parts[i] = fmt.Sprintf("(%c) %s", 'a'+i, v.label)
			verdict := "falso"
			if v.yes {
				verdict = "verdadeiro"
			}
			notes[i] = fmt.Sprintf("%s: %s, %s", v.label, verdict, v.note)
		}
		q := fmt.Sprintf("%s %s (digite um número)", lead, strings.Join(parts, "\n"))
		if strings.Contains(q, strconv.Itoa(count)) {
			continue
		}
		return generator.Problem{
			Question:    q,
			Answer:      strconv.Itoa(count),
			Explanation: fmt.Sprintf("Exatamente %d das 8 afirmações são verdadeiras. %s", count, strings.Join(notes, "; ")),
			Facts:       map[string]string{"count": strconv.Itoa(count)},
		}
	}
	return generator.Problem{
		Question:    lead + " (digite um número)",
		Answer:      "0",
		Explanation: "Nenhuma afirmação deste sorteio é verdadeira.",
		Facts:       map[string]string{"count": "0"},
	}
}

func eulerIdentityProblem() generator.Problem {
	pool := []complexVerdict{
		{"e^(i pi) = -1", true, "Identidade de Euler em theta = pi"},
		{"e^(i pi/2) = i", true, "um quarto de volta"},
		{"e^(i pi/3) = 1/2 + (sqrt 3/2) i", true, "cosseno e seno de pi/3"},
		{"e^(i pi/4) = (sqrt 2/2) + (sqrt 2/2) i", true, "cosseno e seno de pi/4"},
		{"e^(i pi/6) = (sqrt 3/2) + (1/2) i", true, "cosseno e seno de pi/6"},
		{"e^(i 3pi/2) = -i", true, "três quartos de volta"},
		{"e^(i 2pi) = 1", true, "uma volta completa"},
		{"|e^(i theta)| = 1 para todo theta real", true, "pontos na circunferência unitária"},
		{"e^(i pi) = 1", false, "é -1"},
		{"e^(i pi/2) = -1", false, "é i"},
		{"e^(i pi/4) = 1 + i", false, "o módulo seria sqrt 2"},
		{"e^(i pi/3) = 1/2 + (1/2) i", false, "o seno é sqrt 3/2"},
		{"e^(i pi/6) = (sqrt 3/2) + (sqrt 3/2) i", false, "o cosseno e o seno são diferentes"},
		{"e^(i 3pi/2) = i", false, "é -i"},
		{"e^(i 2pi) = -1", false, "uma volta completa retorna 1"},
		{"e^(i theta) é real para todo theta real", false, "apenas em múltiplos de pi"},
	}
	return countComplexVerdicts("Quantas dessas afirmações sobre a fórmula de Euler são verdadeiras?", pool)
}

func cauchyRiemannProblem() generator.Problem {
	pool := []complexVerdict{
		{"u_x = v_y", true, "primeira equação de Cauchy-Riemann"},
		{"u_y = -v_x", true, "segunda equação de Cauchy-Riemann"},
		{"as equações são necessárias para a diferenciabilidade", true, "a derivada não existiria caso contrário"},
		{"as equações mais as derivadas parciais contínuas são suficientes", true, "a condição suficiente padrão"},
		{"uma função analítica satisfaz as equações", true, "analítica significa diferenciável no sentido complexo"},
		{"f(z) = z^2 satisfaz as equações", true, "u = x^2 - y^2 e v = 2xy"},
		{"f(z) = e^z satisfaz as equações", true, "u = e^x cos y e v = e^x sin y"},
		{"as partes real e imaginária de uma função analítica são harmônicas", true, "uma consequência das equações"},
		{"u_x = -v_y", false, "o sinal está errado"},
		{"u_y = v_x", false, "a segunda equação tem um menos"},
		{"as equações sozinhas são suficientes", false, "as derivadas parciais também devem ser contínuas"},
		{"f(z) = z barra satisfaz as equações", false, "seu v tem o sinal oposto"},
		{"f(z) = |z|^2 satisfaz as equações em todos os pontos", false, "apenas na origem"},
		{"toda função contínua satisfaz as equações", false, "a continuidade é fraca demais"},
		{"as equações implicam que a função é um polinômio", false, "e^z não é um polinômio"},
		{"as equações são necessárias apenas na origem", false, "elas valem no domínio de diferenciabilidade"},
	}
	return countComplexVerdicts("Quantas dessas afirmações sobre as equações de Cauchy-Riemann são verdadeiras?", pool)
}

func residueProblem() generator.Problem {
	pool := []complexVerdict{
		{"Res(1/(z-a), a) = 1", true, "um polo simples com numerador unitário"},
		{"Res(1/(z-a)^2, a) = 0", true, "não há termo 1/(z-a)"},
		{"Res(e^z, 0) = 1", true, "o termo constante"},
		{"Res(sen z / z, 0) = 1", true, "o valor removível"},
		{"a soma de todos os resíduos na esfera de Riemann é 0", true, "o resíduo no infinito os equilibra"},
		{"Res(1/(z^2+1), i) = 1/(2i)", true, "um polo simples em i"},
		{"um polo simples tem resíduo lim (z-a) f(z)", true, "a fórmula padrão"},
		{"o teorema dos resíduos multiplica a soma por 2 pi i", true, "para um contorno orientado positivamente"},
		{"Res(1/(z-a), a) = 0", false, "o coeficiente de 1/(z-a) é 1"},
		{"Res(1/(z-a)^2, a) = 1", false, "o coeficiente é 0"},
		{"Res(e^z, 0) = 0", false, "e^z tem termo constante 1"},
		{"o teorema dos resíduos omite o fator 2 pi i", false, "o fator é essencial"},
		{"os resíduos dependem do contorno escolhido", false, "o resíduo é uma grandeza local"},
		{"Res(1/z, 0) = 0", false, "é 1"},
		{"o resíduo é o coeficiente a_1", false, "é a_{-1}"},
		{"uma singularidade removível tem resíduo 1", false, "tem resíduo 0"},
	}
	return countComplexVerdicts("Quantas dessas afirmações sobre resíduos são verdadeiras?", pool)
}

func analyticProblem() generator.Problem {
	pool := []complexVerdict{
		{"todo polinômio é inteiro", true, "polinômios são diferenciáveis em toda parte"},
		{"e^z é inteira", true, "a série exponencial converge em toda parte"},
		{"sen z é inteira", true, "sua série de potências tem raio infinito"},
		{"cos z é inteira", true, "sua série de potências tem raio infinito"},
		{"1/z é analítica em C menos {0}", true, "a regra do quociente se aplica fora de 0"},
		{"uma função racional é analítica onde seu denominador é não nulo", true, "quocientes de funções analíticas"},
		{"z^3 + 2z é inteira", true, "um polinômio"},
		{"uma composição de funções analíticas é analítica", true, "a regra da cadeia"},
		{"z barra é analítica", false, "ela inverte a orientação"},
		{"|z|^2 é analítica", false, "ela satisfaz Cauchy-Riemann apenas em 0"},
		{"Re z é analítica", false, "sua parte imaginária é 0 e Cauchy-Riemann falha"},
		{"1/z é analítica em 0", false, "ela tem um polo ali"},
		{"sqrt z é analítica em todo o plano", false, "ela precisa de um corte de ramificação"},
		{"arg z é analítica em C menos {0}", false, "ela nem sequer é contínua em torno da origem"},
		{"a função conjugada é inteira", false, "ela não é diferenciável no sentido complexo"},
		{"toda função contínua é analítica", false, "a analiticidade é muito mais forte"},
	}
	return countComplexVerdicts("Quantas dessas funções são analíticas no domínio indicado?", pool)
}

func laurentProblem() generator.Problem {
	pool := []complexVerdict{
		{"uma série de Laurent converge em uma coroa circular", true, "o domínio natural de uma expansão de Laurent"},
		{"a parte principal determina o tipo de singularidade", true, "as potências negativas carregam a informação"},
		{"uma singularidade removível não tem potências negativas", true, "a série é uma série de Taylor"},
		{"um polo tem parte principal finita", true, "as potências negativas terminam"},
		{"uma singularidade essencial tem infinitas potências negativas", true, "a parte principal nunca termina"},
		{"o resíduo é o coeficiente a_{-1}", true, "a definição"},
		{"uma expansão de Laurent é única em sua coroa circular", true, "os coeficientes ficam determinados"},
		{"uma coroa circular dá uma região de convergência anular", true, "a série converge ali"},
		{"uma série de Taylor cobre toda singularidade", false, "ela falha fora do maior disco"},
		{"as potências positivas formam a parte principal", false, "as potências negativas também"},
		{"uma singularidade removível tem um polo", false, "esses são tipos diferentes"},
		{"uma singularidade essencial tem parte principal finita", false, "ela tem infinitos termos"},
		{"o resíduo é o coeficiente a_0", false, "é a_{-1}"},
		{"uma série de Laurent é única apenas em um disco", false, "a unicidade vale na coroa circular"},
		{"a ordem do polo é lida a partir de a_0", false, "ela é lida a partir da primeira potência negativa não nula"},
		{"toda série de Laurent define uma função inteira", false, "potências negativas divergem no centro"},
	}
	return countComplexVerdicts("Quantas dessas afirmações sobre séries de Laurent são verdadeiras?", pool)
}

func contourProblem() generator.Problem {
	pool := []complexVerdict{
		{"a integral de dz/z em torno de |z|=1 é 2 pi i", true, "número de enrolamento um"},
		{"a integral de z^n em torno de um contorno fechado é 0 para n diferente de -1", true, "existe uma primitiva"},
		{"a integral de dz/z^2 em torno de |z|=1 é 0", true, "o expoente não é -1"},
		{"integrais de contorno são aditivas sobre arcos adjacentes", true, "divida o caminho"},
		{"inverter a orientação muda o sinal", true, "a integral é orientada"},
		{"o teorema de Cauchy dá 0 para uma função analítica no interior do contorno", true, "nenhuma singularidade no interior"},
		{"uma integral não se altera por deformação que evita singularidades", true, "teorema da deformação de Cauchy"},
		{"a estimativa ML limita uma integral pelo comprimento vezes o módulo máximo", true, "a estimativa padrão"},
		{"a integral de dz/z em torno de |z|=1 é 0", false, "ela é 2 pi i"},
		{"a integral de dz/z é independente da orientação", false, "a orientação muda o sinal"},
		{"a integral de z^2 em torno de |z|=1 é 2 pi i", false, "ela é 0"},
		{"uma integral de contorno é sempre real", false, "ela é geralmente complexa"},
		{"o teorema de Cauchy se aplica através de uma singularidade", false, "a singularidade deve estar fora"},
		{"todo contorno fechado tem integral 0", false, "somente quando o integrando é analítico no interior"},
		{"a integral de 1/z em torno de um círculo de raio 2 é 0", false, "o número de enrolamento ainda é um"},
		{"deformar um contorno através de um polo preserva a integral", false, "o resíduo altera o valor"},
	}
	return countComplexVerdicts("Quantas dessas afirmações sobre integrais de contorno são verdadeiras?", pool)
}

func harmonicProblem() generator.Problem {
	pool := []complexVerdict{
		{"u = x^2 - y^2 é harmônica", true, "a parte real de z^2"},
		{"u = x^3 - 3xy^2 é harmônica", true, "a parte real de z^3"},
		{"u = e^x cos y é harmônica", true, "a parte real de e^z"},
		{"u = ln|z| é harmônica fora de 0", true, "a parte real de log z"},
		{"a parte real de uma função analítica é harmônica", true, "Cauchy-Riemann fornece a equação de Laplace"},
		{"uma função harmônica satisfaz u_xx + u_yy = 0", true, "a definição"},
		{"uma função harmônica tem um conjugado harmônico local", true, "em um domínio simplesmente conexo"},
		{"u = 2xy é harmônica", true, "a parte imaginária de z^2"},
		{"u = x^2 + y^2 é harmônica", false, "seu laplaciano é 4"},
		{"u = |z|^2 é harmônica", false, "a mesma falha em outra forma"},
		{"u = x^2 y é harmônica", false, "u_xx + u_yy = 2y"},
		{"u = x^3 + y^3 é harmônica", false, "o laplaciano é 6x + 6y"},
		{"u = x y^2 é harmônica", false, "o laplaciano é 2x"},
		{"u = x^4 + y^4 é harmônica", false, "o laplaciano é 12x^2 + 12y^2"},
		{"toda função harmônica é a parte real de um polinômio", false, "ln|z| não é um polinômio"},
		{"uma função harmônica deve ser limitada", false, "u = x é harmônica e ilimitada"},
	}
	return countComplexVerdicts("Quantas dessas afirmações sobre funções harmônicas são verdadeiras?", pool)
}

func riemannSphereProblem() generator.Problem {
	pool := []complexVerdict{
		{"a esfera de Riemann é C junto com um ponto no infinito", true, "a compactificação de um ponto"},
		{"a esfera de Riemann é compacta", true, "é uma superfície fechada e limitada"},
		{"a esfera de Riemann é homeomorfa a S^2", true, "projeção estereográfica"},
		{"exatamente um ponto é adicionado a C", true, "o ponto no infinito"},
		{"a aplicação 1/z envia 0 ao infinito", true, "o recíproco troca os dois pontos"},
		{"vizinhanças do infinito são complementos de conjuntos compactos", true, "a topologia de um ponto"},
		{"toda aplicação de Möbius se estende à esfera", true, "aplicações de Möbius agem no plano estendido"},
		{"a esfera de Riemann é conexa", true, "é uma esfera"},
		{"dois pontos são adicionados a C", false, "apenas um"},
		{"a esfera de Riemann não é compacta", false, "a compacidade é o objetivo da construção"},
		{"a esfera de Riemann é homeomorfa a um toro", false, "o toro tem um furo"},
		{"a aplicação 1/z envia 0 a 0", false, "ela envia 0 ao infinito"},
		{"o infinito é um ponto isolado de C", false, "o infinito não está em C"},
		{"a esfera de Riemann é desconexa", false, "é uma superfície conexa"},
		{"C em si é compacto", false, "C não é compacto"},
		{"um círculo é adicionado no infinito", false, "um único ponto é adicionado"},
	}
	return countComplexVerdicts("Quantas dessas afirmações sobre a esfera de Riemann são verdadeiras?", pool)
}
