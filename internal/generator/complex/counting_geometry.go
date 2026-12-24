package complex

import "github.com/chuma-beep/mathua/internal/generator"

func conformalProblem() generator.Problem {
	pool := []complexVerdict{
		{"uma função analítica com derivada não nula é conforme", true, "a derivada fornece uma aplicação linear invertível"},
		{"w = 1/z é conforme em C menos {0}", true, "sua derivada é -1/z^2"},
		{"w = z^2 é conforme em C menos {0}", true, "a derivada 2z se anula apenas em 0"},
		{"w = e^z é conforme em toda parte", true, "sua derivada nunca se anula"},
		{"toda aplicação de Möbius é conforme", true, "a derivada é não nula"},
		{"um mapa conforme preserva ângulos entre curvas", true, "a definição"},
		{"um mapa conforme é localmente invertível", true, "o teorema da função inversa"},
		{"um mapa analítico com f'(a) diferente de zero é conforme em a", true, "o critério local"},
		{"w = z^2 é conforme em 0", false, "a derivada se anula ali"},
		{"w = z barra é conforme", false, "ela inverte a orientação"},
		{"w = |z|^2 é conforme", false, "não é analítica fora de 0"},
		{"w = 1/z é conforme em 0", false, "ela tem um polo ali"},
		{"toda função analítica é conforme", false, "a derivada pode se anular"},
		{"todo mapa conforme é constante", false, "mapas de Möbius são não constantes"},
		{"w = Re z é conforme", false, "é de valor real"},
		{"w = z^3 é conforme em 0", false, "a derivada se anula ali"},
	}
	return countComplexVerdicts("Quantas dessas afirmações sobre mapas conformes são verdadeiras?", pool)
}

func cauchyGoursatProblem() generator.Problem {
	pool := []complexVerdict{
		{"a integral de uma função analítica ao longo de um contorno fechado simples é 0", true, "o teorema de Cauchy"},
		{"a demonstração de Goursat não supõe que a derivada seja contínua", true, "essa é a melhoria em relação a Cauchy"},
		{"o teorema se aplica em um domínio simplesmente conexo", true, "sem buracos dentro do contorno"},
		{"uma integral não se altera por deformação que evita singularidades", true, "invariância por deformação"},
		{"a integral de 1/z ao longo de |z|=1 é 2 pi i", true, "a singularidade está dentro"},
		{"a integral de z^2 ao longo de qualquer contorno fechado é 0", true, "z^2 tem uma primitiva"},
		{"uma função analítica em um disco tem uma primitiva ali", true, "o disco é simplesmente conexo"},
		{"a fórmula integral de Cauchy recupera f a partir de seus valores na fronteira", true, "para f analítica dentro do contorno"},
		{"o teorema precisa que a derivada seja contínua", false, "Goursat removeu essa hipótese"},
		{"o teorema se aplica através de uma singularidade", false, "o integrando deve ser analítico no interior"},
		{"a integral de 1/z ao longo de |z|=1 é 0", false, "ela é 2 pi i"},
		{"a integral de z^2 em torno de |z|=1 é 2 pi i", false, "ela é 0"},
		{"o teorema vale apenas para círculos", false, "qualquer contorno fechado simples funciona"},
		{"o teorema vale apenas para polinômios", false, "todas as funções analíticas se qualificam"},
		{"toda integral de contorno fechado é 0", false, "singularidades podem contribuir"},
		{"a analiticidade fora do contorno é suficiente", false, "a analiticidade dentro é necessária"},
	}
	return countComplexVerdicts("Quantas dessas afirmações sobre o teorema de Cauchy-Goursat são verdadeiras?", pool)
}

func powerSeriesProblem() generator.Problem {
	pool := []complexVerdict{
		{"o raio decorre do teste da razão ou da raiz", true, "os coeficientes o determinam"},
		{"1/(1-z) tem raio 1", true, "a singularidade em 1 está na circunferência unitária"},
		{"e^z tem raio infinito", true, "sua série converge em toda parte"},
		{"o coeficiente é f^(n)(0)/n!", true, "a fórmula do coeficiente de Taylor"},
		{"uma expansão em série de potências é única", true, "os coeficientes ficam determinados"},
		{"a convergência é uniforme em subconjuntos compactos dentro do raio", true, "o teorema padrão"},
		{"a série geométrica é o exemplo modelo", true, "soma z^n = 1/(1-z)"},
		{"uma série de potências pode ser diferenciada termo a termo dentro de seu raio", true, "analiticidade da soma"},
		{"o raio é sempre 1", false, "e^z tem raio infinito"},
		{"e^z tem raio 0", false, "ela é inteira"},
		{"o coeficiente é f(n)", false, "derivadas, não valores, fornecem os coeficientes"},
		{"a série converge fora de seu raio", false, "ela diverge lá em geral"},
		{"uma série de potências é única apenas no centro", false, "a unicidade vale no disco"},
		{"1/(1-z) é inteira", false, "ela tem um polo em 1"},
		{"a integração termo a termo é inválida", false, "ela é válida dentro do raio"},
		{"toda série de potências é inteira", false, "o raio pode ser finito"},
	}
	return countComplexVerdicts("Quantas dessas afirmações sobre séries de potências são verdadeiras?", pool)
}

func mobiusProblem() generator.Problem {
	pool := []complexVerdict{
		{"uma transformação de Möbius envia círculos generalizados em círculos generalizados", true, "círculos e retas são preservados"},
		{"uma transformação de Möbius é conforme", true, "sua derivada é não nula"},
		{"uma transformação de Möbius é invertível", true, "a inversa também é de Möbius"},
		{"uma composição de transformações de Möbius é de Möbius", true, "elas formam um grupo"},
		{"uma transformação de Möbius é determinada por três pontos", true, "três imagens a determinam"},
		{"a razão cruzada é invariante sob transformações de Möbius", true, "a propriedade que a define"},
		{"uma transformação de Möbius se estende à esfera de Riemann", true, "é um homeomorfismo da esfera"},
		{"os pontos fixos satisfazem uma equação quadrática", true, "a menos que a transformação seja a identidade"},
		{"uma transformação de Möbius leva todo círculo em um círculo", false, "um círculo que passa pelo polo pode virar uma reta"},
		{"uma transformação de Möbius não é invertível", false, "seu determinante é não nulo"},
		{"uma transformação de Möbius altera ângulos arbitrariamente", false, "ela é conforme"},
		{"uma transformação de Möbius é determinada por dois pontos", false, "são necessários três pontos"},
		{"uma transformação de Möbius preserva a distância euclidiana", false, "ela distorce a distância"},
		{"toda transformação de Möbius tem dois pontos fixos distintos", false, "as parabólicas têm um"},
		{"toda transformação de Möbius é uma rotação", false, "translações e inversões estão incluídas"},
		{"uma transformação de Möbius sempre leva o infinito no infinito", false, "somente quando o grau do denominador coincide"},
	}
	return countComplexVerdicts("Quantas dessas afirmações sobre transformações de Möbius são verdadeiras?", pool)
}

func schwarzLemmaProblem() generator.Problem {
	pool := []complexVerdict{
		{"|f(z)| é no máximo |z| no disco unitário", true, "a cota do lema de Schwarz"},
		{"se a igualdade vale em um ponto não nulo, então f é uma rotação", true, "o caso de igualdade"},
		{"|f'(0)| é no máximo 1", true, "derive a cota em 0"},
		{"aplica-se a transformações do disco nele mesmo com f(0)=0", true, "as hipóteses"},
		{"o lema de Schwarz-Pick o generaliza", true, "para pontos arbitrários do disco"},
		{"automorfismos do disco são fatores de Blaschke", true, "a classificação"},
		{"se f'(0)=1 então f é a identidade", true, "o caso de rigidez"},
		{"a cota é estrita a menos que f seja uma rotação", true, "a igualdade força uma rotação"},
		{"|f(z)| é pelo menos |z|", false, "a desigualdade vai no sentido contrário"},
		{"a igualdade implica que f é constante", false, "a igualdade dá uma rotação"},
		{"|f'(0)| é pelo menos 1", false, "é no máximo 1"},
		{"leva o disco sobre todo o plano", false, "a imagem permanece no disco"},
		{"toda aplicação holomorfa do disco é uma rotação", false, "apenas o caso de igualdade é"},
		{"o lema precisa de f(0)=1", false, "a hipótese é f(0)=0"},
		{"a cota é igualdade em toda parte", false, "a desigualdade estrita é o típico"},
		{"o lema se aplica a aplicações do plano no disco", false, "é um enunciado de disco para disco"},
	}
	return countComplexVerdicts("Quantas destas afirmações sobre o lema de Schwarz são verdadeiras?", pool)
}

func lociProblem() generator.Problem {
	pool := []complexVerdict{
		{"|z-a| = r é uma circunferência", true, "pontos à distância r de a"},
		{"|z-a| < r é um disco aberto", true, "a desigualdade estrita dá a abertura"},
		{"|z-a| = |z-b| é uma mediatriz", true, "distâncias iguais a dois pontos"},
		{"Re z = c é uma reta vertical", true, "uma parte real fixa"},
		{"Im z = c é uma reta horizontal", true, "uma parte imaginária fixa"},
		{"|z-a| <= r é um disco fechado", true, "a fronteira está incluída"},
		{"arg z = theta é uma semirreta", true, "uma direção fixa a partir da origem"},
		{"|z-a| = 2|z-b| é uma circunferência de Apolônio", true, "uma razão de distâncias fixa"},
		{"|z-a| = r é uma reta", false, "é uma circunferência"},
		{"|z-a| = |z-b| é uma circunferência", false, "é uma reta"},
		{"Re z = c é uma circunferência", false, "é uma reta"},
		{"|z-a| < r é uma circunferência", false, "é um disco"},
		{"Im z = c é uma reta vertical", false, "é horizontal"},
		{"arg z = theta é uma reta", false, "é uma semirreta"},
		{"|z-a| = r é um disco", false, "é a circunferência limite"},
		{"|z-a| = 2|z-b| é uma reta", false, "é uma circunferência"},
	}
	return countComplexVerdicts("Quantas dessas descrições de lugares geométricos estão corretas?", pool)
}

func conjugateRootsProblem() generator.Problem {
	pool := []complexVerdict{
		{"um polinômio real tem raízes em pares conjugados", true, "conjugar a equação a preserva"},
		{"um polinômio real de grau ímpar tem uma raiz real", true, "raízes não reais se emparelham"},
		{"raízes conjugadas têm multiplicidade igual", true, "o fator conjugado tem a mesma potência"},
		{"os coeficientes de um polinômio real são reais", true, "essa é a hipótese"},
		{"x^2 + 1 tem raízes i e -i", true, "as duas raízes quadradas de -1"},
		{"uma raiz mais seu conjugado tem soma real", true, "as partes imaginárias se cancelam"},
		{"uma raiz vezes seu conjugado é real", true, "é o módulo ao quadrado"},
		{"se 3+i é raiz, então 3-i é raiz", true, "o par conjugado"},
		{"todo polinômio complexo tem pares de raízes conjugadas", false, "coeficientes complexos não precisam ser reais"},
		{"se 3+i é raiz, então -3+i é raiz", false, "o conjugado é 3-i"},
		{"um polinômio real pode ter exatamente uma raiz não real", false, "raízes não reais vêm em pares"},
		{"raízes conjugadas podem ter multiplicidades diferentes", false, "as multiplicidades coincidem"},
		{"x^2 + 1 tem raízes reais", false, "suas raízes são imaginárias"},
		{"um polinômio de coeficientes complexos sempre tem raízes conjugadas", false, "apenas coeficientes reais forçam isso"},
		{"o conjugado de uma raiz nunca é raiz", false, "isso vale para polinômios reais"},
		{"um polinômio real de grau par não pode ter raízes reais", false, "x^2 - 1 tem duas"},
	}
	return countComplexVerdicts("Quantas dessas afirmações sobre raízes conjugadas são verdadeiras?", pool)
}

func trigExponentialProblem() generator.Problem {
	pool := []complexVerdict{
		{"cos theta = (e^(i theta) + e^(-i theta))/2", true, "a identidade do cosseno"},
		{"sin theta = (e^(i theta) - e^(-i theta))/(2i)", true, "a identidade do seno"},
		{"e^(i theta) = cos theta + i sin theta", true, "fórmula de Euler"},
		{"cosh(i theta) = cos theta", true, "cosseno hiperbólico em termos do cosseno"},
		{"sinh(i theta) = i sin theta", true, "seno hiperbólico em termos do seno"},
		{"|e^(i theta)| = 1", true, "está sobre a circunferência unitária"},
		{"de Moivre decorre da forma exponencial", true, "(e^(i theta))^n = e^(i n theta)"},
		{"e^(i theta) e^(i phi) = e^(i(theta+phi))", true, "a lei dos expoentes"},
		{"cos theta = (e^(i theta) - e^(-i theta))/(2i)", false, "isso é o seno"},
		{"sin theta = (e^(i theta) + e^(-i theta))/2", false, "isso é o cosseno"},
		{"cosh(i theta) = i cos theta", false, "o i extra está errado"},
		{"sinh(i theta) = sin theta", false, "o fator i é necessário"},
		{"e^(i theta) = cos theta - i sin theta", false, "o sinal do termo do seno está errado"},
		{"|e^(i theta)| = theta", false, "o módulo é sempre 1"},
		{"e^(i theta) é sempre real", false, "é real apenas em múltiplos de pi"},
		{"cos theta = e^(i theta) + e^(-i theta)", false, "falta o fator 1/2"},
	}
	return countComplexVerdicts("Quantas dessas identidades estão corretas?", pool)
}

func hyperbolicProblem() generator.Problem {
	pool := []complexVerdict{
		{"cosh^2 x - sinh^2 x = 1", true, "a identidade pitagórica hiperbólica"},
		{"sinh(x+y) = sinh x cosh y + cosh x sinh y", true, "a fórmula de adição"},
		{"cosh(x+y) = cosh x cosh y + sinh x sinh y", true, "a fórmula de adição"},
		{"d/dx sinh x = cosh x", true, "a derivada básica"},
		{"d/dx cosh x = sinh x", true, "a derivada básica"},
		{"cosh é par", true, "cosh(-x) = cosh x"},
		{"sinh é ímpar", true, "sinh(-x) = -sinh x"},
		{"cosh(i theta) = cos theta", true, "a conexão circular"},
		{"cosh^2 x + sinh^2 x = 1", false, "o sinal deveria ser menos"},
		{"d/dx sinh x = -cosh x", false, "a derivada é positiva"},
		{"cosh é ímpar", false, "é par"},
		{"sinh é par", false, "é ímpar"},
		{"sinh(i theta) = sin theta", false, "falta o fator i"},
		{"cosh^2 x - sinh^2 x = 0", false, "a diferença é 1"},
		{"d/dx tanh x = sech x", false, "a derivada é sech^2 x"},
		{"cosh x é sempre positivo e nunca 1", false, "cosh 0 = 1"},
	}
	return countComplexVerdicts("Quantas dessas afirmações sobre funções hiperbólicas são verdadeiras?", pool)
}

func openSetsProblem() generator.Problem {
	pool := []complexVerdict{
		{"{z : Re z > a}", true, "um semiplano aberto"},
		{"{z : |z-a| < r}", true, "um disco aberto"},
		{"C menos {0}", true, "um plano perfurado"},
		{"o semiplano superior", true, "um semiplano aberto"},
		{"uma união de discos abertos", true, "uniões de conjuntos abertos são abertas"},
		{"o complementar de um conjunto finito", true, "conjuntos finitos são fechados"},
		{"C", true, "todo o plano é aberto"},
		{"o conjunto vazio", true, "vacuamente aberto"},
		{"{z : |z-a| <= r}", false, "ele inclui sua fronteira"},
		{"um único ponto {a}", false, "nenhuma vizinhança se encaixa"},
		{"o eixo real", false, "ele não tem vizinhança planar"},
		{"o disco unitário fechado", false, "a fronteira está incluída"},
		{"os inteiros Z", false, "ele é discreto e fechado"},
		{"o intervalo [0,1] no eixo real", false, "ele não é aberto em C"},
		{"{z : Re z >= a}", false, "a reta de fronteira está incluída"},
		{"a circunferência unitária |z|=1", false, "ela é uma curva fechada"},
	}
	return countComplexVerdicts("Quantos desses subconjuntos de C são abertos?", pool)
}

func domainProblem() generator.Problem {
	pool := []complexVerdict{
		{"o disco unitário aberto", true, "aberto e conexo"},
		{"o semiplano superior", true, "aberto e conexo"},
		{"o plano perfurado C menos {0}", true, "aberto e conexo"},
		{"C", true, "todo o plano"},
		{"{z : |z| > 1}", true, "o exterior do disco fechado"},
		{"a coroa circular 1 < |z| < 2", true, "aberto e conexo"},
		{"{z : Re z > 0}", true, "um semiplano aberto"},
		{"C menos o eixo real negativo", true, "um plano com corte"},
		{"o disco unitário fechado", false, "ele não é aberto"},
		{"o eixo real", false, "ele tem interior vazio em C"},
		{"dois discos abertos disjuntos", false, "ele é desconexo"},
		{"{z : |z| >= 1}", false, "ele é fechado e não aberto"},
		{"a circunferência unitária |z| = 1", false, "ele tem interior vazio"},
		{"{z : Re z > 1} união {z : Re z < -1}", false, "ele é desconexo"},
		{"um único ponto", false, "ele não é aberto"},
		{"os inteiros Z", false, "ele não é aberto"},
	}
	return countComplexVerdicts("Quantos desses conjuntos são domínios, ou seja, subconjuntos abertos e conexos de C?", pool)
}
