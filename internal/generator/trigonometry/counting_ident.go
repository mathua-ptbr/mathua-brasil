package trigonometry

import "github.com/chuma-beep/mathua/internal/generator"

func unitCircleFactsProblem() generator.Problem {
	pool := []trigVerdict{
		{"sin 30 graus = 1/2", true, "A coordenada y em 30 graus é 1/2."},
		{"cos 60 graus = 1/2", true, "A coordenada x em 60 graus é 1/2."},
		{"sin 90 graus = 1", true, "O ponto em 90 graus é (0, 1)."},
		{"cos 180 graus = -1", true, "O ponto em 180 graus é (-1, 0)."},
		{"tan 45 graus = 1", true, "sin 45 e cos 45 são iguais, então a razão é 1."},
		{"sin 270 graus = -1", true, "O ponto em 270 graus é (0, -1)."},
		{"cos 0 graus = 1", true, "O ponto em 0 graus é (1, 0)."},
		{"tan 180 graus = 0", true, "sin 180 é 0 e cos 180 é -1, então a razão é 0."},
		{"sin 60 graus = 1/2", false, "sin 60 é sqrt(3)/2."},
		{"cos 30 graus = 1/2", false, "cos 30 é sqrt(3)/2."},
		{"tan 90 graus = 0", false, "tan 90 é indefinida porque cos 90 é 0."},
		{"sin 180 graus = 1", false, "sin 180 é 0."},
		{"cos 270 graus = 1", false, "cos 270 é 0."},
		{"tan 30 graus = 1/2", false, "tan 30 é 1/sqrt(3), aproximadamente 0,577."},
		{"sin 45 graus = sqrt(3)/2", false, "sin 45 é sqrt(2)/2."},
		{"cos 90 graus = 1", false, "cos 90 é 0."},
	}
	return countTrigVerdicts("Quantas dessas afirmações sobre o círculo trigonométrico são verdadeiras?", pool)
}

func specialAngleProblem() generator.Problem {
	pool := []trigVerdict{
		{"sin 30 graus = 1/2", true, "O triângulo 30-60-90 tem o cateto menor igual à metade da hipotenusa."},
		{"cos 30 graus = sqrt(3)/2", true, "O cateto adjacente é o cateto maior do triângulo 30-60-90."},
		{"tan 60 graus = sqrt(3)", true, "tan 60 é sin 60 sobre cos 60, que é sqrt(3)."},
		{"sin 45 graus = sqrt(2)/2", true, "Os catetos são iguais, então a razão é 1/sqrt(2)."},
		{"cos 45 graus = sqrt(2)/2", true, "Os catetos são iguais, então a razão é 1/sqrt(2)."},
		{"tan 45 graus = 1", true, "sin 45 e cos 45 são iguais."},
		{"sin 60 graus = sqrt(3)/2", true, "O cateto oposto é o cateto maior do triângulo 30-60-90."},
		{"cos 60 graus = 1/2", true, "O cateto adjacente é metade da hipotenusa."},
		{"sin 30 graus = sqrt(3)/2", false, "sin 30 é 1/2."},
		{"cos 30 graus = 1/2", false, "cos 30 é sqrt(3)/2."},
		{"tan 60 graus = 1/sqrt(3)", false, "tan 60 é sqrt(3); 1/sqrt(3) é tan 30."},
		{"sin 45 graus = 1/2", false, "sin 45 é sqrt(2)/2."},
		{"cos 60 graus = sqrt(3)/2", false, "cos 60 é 1/2."},
		{"tan 30 graus = sqrt(3)/2", false, "tan 30 é 1/sqrt(3)."},
		{"sin 60 graus = 1/2", false, "sin 60 é sqrt(3)/2."},
		{"tan 45 graus = sqrt(2)/2", false, "tan 45 é 1."},
	}
	return countTrigVerdicts("Quantas dessas afirmações de valor exato são verdadeiras?", pool)
}

func productToSumProblem() generator.Problem {
	pool := []trigVerdict{
		{"sin A cos B = 1/2[sin(A+B) + sin(A-B)]", true, "Esta é a identidade padrão de produto para soma."},
		{"cos A sen B = 1/2[sen(A+B) - sen(A-B)]", true, "O cosseno primeiro inverte o sinal do termo da diferença."},
		{"cos A cos B = 1/2[cos(A+B) + cos(A-B)]", true, "O produto de cossenos resulta em uma soma de cossenos."},
		{"sen A sen B = 1/2[cos(A-B) - cos(A+B)]", true, "O produto de senos resulta em uma diferença de cossenos."},
		{"2 sen A cos B = sen(A+B) + sen(A-B)", true, "Multiplique a primeira identidade por 2."},
		{"2 cos A sen B = sen(A+B) - sen(A-B)", true, "Multiplique a segunda identidade por 2."},
		{"2 cos A cos B = cos(A+B) + cos(A-B)", true, "A multiplicação por 2 elimina o fator 1/2."},
		{"2 sen A sen B = cos(A-B) - cos(A+B)", true, "Nesta forma, a diferença é ordenada com o menor primeiro."},
		{"sen A cos B = 1/2[sen(A+B) - sen(A-B)]", false, "O produto de senos tem sinal de mais."},
		{"cos A sen B = 1/2[sen(A+B) + sen(A-B)]", false, "O produto com cosseno primeiro tem sinal de menos."},
		{"cos A cos B = 1/2[cos(A+B) - cos(A-B)]", false, "O produto de cossenos tem sinal de mais."},
		{"sen A sen B = 1/2[cos(A+B) - cos(A-B)]", false, "A ordem dos termos em cosseno é invertida."},
		{"2 sen A cos B = sen(A+B) - sen(A-B)", false, "A forma da diferença pertence a cos A sen B."},
		{"2 cos A sen B = sen(A+B) + sen(A-B)", false, "A forma com cosseno primeiro tem sinal de menos."},
		{"2 cos A cos B = cos(A-B) - cos(A+B)", false, "O produto de cossenos soma os dois cossenos."},
		{"2 sen A sen B = cos(A+B) - cos(A-B)", false, "A ordem dos termos em cosseno é invertida."},
	}
	return countTrigVerdicts("Quantas dessas identidades de produto para soma estão enunciadas corretamente?", pool)
}

func sumToProductProblem() generator.Problem {
	pool := []trigVerdict{
		{"sen A + sen B = 2 sen((A+B)/2) cos((A-B)/2)", true, "A soma de senos usa a metade da soma e a metade da diferença."},
		{"sen A - sen B = 2 cos((A+B)/2) sen((A-B)/2)", true, "A diferença de senos troca seno por cosseno."},
		{"cos A + cos B = 2 cos((A+B)/2) cos((A-B)/2)", true, "A soma de cossenos é um produto de cossenos."},
		{"cos A - cos B = -2 sen((A+B)/2) sen((A-B)/2)", true, "A diferença de cossenos tem sinal de menos."},
		{"sen A + sen B tem fator sen((A+B)/2)", true, "O seno da metade da soma é um dos fatores."},
		{"cos A + cos B tem fator cos((A+B)/2)", true, "O cosseno da semissoma é um fator."},
		{"cos A - cos B tem sinal de menos na frente", true, "A forma padrão é negativa."},
		{"2 sen((A+B)/2) cos((A-B)/2) = sen A + sen B", true, "Esta é a mesma identidade lida da direita para a esquerda."},
		{"sen A + sen B = 2 cos((A+B)/2) cos((A-B)/2)", false, "A soma de senos usa um fator seno e um fator cosseno."},
		{"sen A - sen B = 2 sen((A+B)/2) cos((A-B)/2)", false, "Essa é a soma, não a diferença."},
		{"cos A + cos B = 2 sen((A+B)/2) sen((A-B)/2)", false, "A soma de cossenos usa fatores cosseno."},
		{"cos A - cos B = 2 sen((A+B)/2) sen((A-B)/2)", false, "O sinal de menos está faltando."},
		{"sen A + sen B tem fator cos((A+B)/2)", false, "O fator da semissoma é seno."},
		{"cos A - cos B tem fator cos((A-B)/2)", false, "Ela usa dois fatores seno."},
		{"sen A - sen B tem sinal de menos na frente", false, "Somente a diferença de cossenos carrega o sinal de menos."},
		{"2 cos((A+B)/2) sen((A-B)/2) = sen A + sen B", false, "Esse produto é sen A - sen B."},
	}
	return countTrigVerdicts("Quantas dessas identidades de soma para produto estão escritas corretamente?", pool)
}

func pythagoreanVariantProblem() generator.Problem {
	pool := []trigVerdict{
		{"sen^2 x + cos^2 x = 1", true, "Esta é a identidade fundamental."},
		{"1 + tg^2 x = sec^2 x", true, "Divida a identidade fundamental por cos^2 x."},
		{"1 + cotg^2 x = cossec^2 x", true, "Divida a identidade fundamental por sen^2 x."},
		{"sec^2 x - tg^2 x = 1", true, "Reorganize a forma da tangente."},
		{"cossec^2 x - cotg^2 x = 1", true, "Reorganize a forma da cotangente."},
		{"tg^2 x = sec^2 x - 1", true, "Subtraia 1 da forma da tangente."},
		{"cotg^2 x = cossec^2 x - 1", true, "Subtraia 1 da forma da cotangente."},
		{"sen^2 x = 1 - cos^2 x", true, "Reorganize a identidade fundamental."},
		{"1 + tg^2 x = cossec^2 x", false, "A forma da tangente dá sec^2 x."},
		{"1 + cot^2 x = sec^2 x", false, "A forma da cotangente dá csc^2 x."},
		{"sec^2 x + tan^2 x = 1", false, "A relação correta subtrai o termo da tangente."},
		{"sin^2 x - cos^2 x = 1", false, "Os quadrados somam 1, não subtraem."},
		{"sec^2 x - csc^2 x = 1", false, "As formas da secante e da cossecante são separadas."},
		{"tan^2 x + cot^2 x = 1", false, "Não existe tal identidade."},
		{"1 - tan^2 x = sec^2 x", false, "O termo da tangente é somado."},
		{"cos^2 x - sin^2 x = 1", false, "Os quadrados somam 1; a diferença deles é cos 2x."},
	}
	return countTrigVerdicts("Quantas dessas variantes pitagóricas estão corretas?", pool)
}

func generalSolutionProblem() generator.Problem {
	pool := []trigVerdict{
		{"sin x = 0 dá x = 180k graus", true, "Os zeros do seno são múltiplos de 180 graus."},
		{"cos x = 0 dá x = 90 + 180k graus", true, "O cosseno se anula nos múltiplos ímpares de 90 graus."},
		{"tan x = 0 dá x = 180k graus", true, "A tangente compartilha os zeros do seno."},
		{"sin x = 1 dá x = 90 + 360k graus", true, "O máximo ocorre uma vez por volta completa."},
		{"cos x = 1 dá x = 360k graus", true, "O máximo do cosseno ocorre em voltas completas."},
		{"sin x = -1 dá x = 270 + 360k graus", true, "O mínimo ocorre uma vez por volta completa."},
		{"cos x = -1 dá x = 180 + 360k graus", true, "O mínimo do cosseno ocorre em meias voltas."},
		{"tan x = 1 dá x = 45 + 180k graus", true, "A tangente se repete a cada 180 graus."},
		{"sin x = 0 dá x = 90 + 180k graus", false, "Esses são os zeros do cosseno."},
		{"cos x = 0 dá x = 180k graus", false, "Esses são os zeros do seno."},
		{"tan x = 0 dá x = 90 + 180k graus", false, "A tangente é indefinida ali."},
		{"sin x = 1 dá x = 180 + 360k graus", false, "Isso é cos x = -1."},
		{"cos x = 1 dá x = 180 + 360k graus", false, "Isso é cos x = -1."},
		{"tan x = 1 dá x = 45 + 360k graus", false, "A tangente se repete a cada 180 graus, então metade das soluções está faltando."},
		{"sin x = -1 dá x = 90 + 360k graus", false, "Isso é sin x = 1."},
		{"cos x = -1 dá x = 360k graus", false, "Isso é cos x = 1."},
	}
	return countTrigVerdicts("Quantas dessas soluções gerais estão corretas, com k inteiro?", pool)
}

func advancedInequalityProblem() generator.Problem {
	pool := []trigVerdict{
		{"sin x > 0 em (0, 180) graus, módulo 360", true, "O seno é positivo nos quadrantes I e II."},
		{"cos x > 0 em (-90, 90) graus, módulo 360", true, "O cosseno é positivo nos quadrantes I e IV."},
		{"tan x > 0 nos quadrantes I e III", true, "O seno e o cosseno têm o mesmo sinal ali."},
		{"sin x < 0 em (180, 360) graus, módulo 360", true, "O seno é negativo nos quadrantes III e IV."},
		{"cos x < 0 em (90, 270) graus, módulo 360", true, "O cosseno é negativo nos quadrantes II e III."},
		{"sin x >= 1 apenas em 90 + 360k graus", true, "O valor máximo do seno é 1."},
		{"cos x <= -1 apenas em 180 + 360k graus", true, "O valor mínimo do cosseno é -1."},
		{"tan x < 0 nos quadrantes II e IV", true, "O seno e o cosseno têm sinais opostos ali."},
		{"sin x > 0 em (180, 360) graus", false, "O seno é negativo ali."},
		{"cos x > 0 em (90, 270) graus", false, "O cosseno é negativo ali."},
		{"tan x > 0 nos quadrantes II e IV", false, "A tangente é negativa ali."},
		{"sin x < 0 em (0, 180) graus", false, "O seno é positivo ali."},
		{"cos x < 0 em (-90, 90) graus", false, "O cosseno é positivo ali."},
		{"sin x >= 1 para todo x", false, "O seno nunca ultrapassa 1."},
		{"cos x <= -1 para todo x", false, "O cosseno nunca é menor que -1."},
		{"tan x < 0 nos quadrantes I e III", false, "A tangente é positiva ali."},
	}
	return countTrigVerdicts("Quantas dessas afirmações de desigualdade estão corretas, sendo k um número inteiro?", pool)
}

func hyperbolicIdentityProblem() generator.Problem {
	pool := []trigVerdict{
		{"cosh^2 x - sinh^2 x = 1", true, "Esta é a identidade fundamental hiperbólica."},
		{"sinh(x+y) = sinh x cosh y + cosh x sinh y", true, "Isso corresponde à fórmula de adição do seno com os sinais removidos."},
		{"cosh(x+y) = cosh x cosh y + sinh x sinh y", true, "A fórmula de adição do cosseno hiperbólico soma ambos os produtos."},
		{"sinh 2x = 2 sinh x cosh x", true, "Esta é a fórmula do arco duplo para o sinh."},
		{"cosh 2x = cosh^2 x + sinh^2 x", true, "Esta é uma forma do arco duplo para o cosh."},
		{"cosh 2x = 2 cosh^2 x - 1", true, "Esta é a forma equivalente usando apenas cosh."},
		{"tanh x = sinh x / cosh x", true, "A tangente é definida como seno sobre cosseno, e o caso hiperbólico é análogo."},
		{"sech^2 x = 1 - tanh^2 x", true, "Divida a identidade fundamental por cosh^2 x."},
		{"cosh^2 x + sinh^2 x = 1", false, "A identidade fundamental subtrai."},
		{"sinh(x+y) = sinh x cosh y - cosh x sinh y", false, "Essa é a fórmula do seno circular; a forma hiperbólica soma."},
		{"cosh(x+y) = cosh x cosh y - sinh x sinh y", false, "Essa é a fórmula do cosseno circular; a forma hiperbólica soma."},
		{"sinh 2x = sinh x cosh x", false, "O fator 2 está faltando."},
		{"cosh 2x = cosh^2 x - sinh^2 x", false, "Essa diferença é 1, não cosh 2x."},
		{"tanh x = cosh x / sinh x", false, "Isso é coth x."},
		{"sech^2 x = 1 + tanh^2 x", false, "A relação correta subtrai tanh^2 x."},
		{"cosh^2 x - sinh^2 x = 0", false, "A diferença é 1."},
	}
	return countTrigVerdicts("Quantas dessas identidades hiperbólicas estão corretas?", pool)
}
