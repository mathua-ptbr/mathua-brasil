# Limites superior e inferior para raízes

Antes de encontrar uma raiz, é possível limitar seu tamanho possível. Duas ferramentas clássicas fazem esse trabalho. O teorema das raízes racionais restringe a busca a uma lista finita de candidatos, e o limite de Cauchy coloca toda raiz real dentro de um intervalo simétrico.

## Divisores do termo constante

Para um polinômio mônico com coeficientes inteiros, toda raiz inteira divide o termo constante. Se \(P(x) = x^3 - 4x + 6\), então qualquer raiz inteira deve ser um divisor de 6. Os divisores positivos são 1, 2, 3 e 6, e cada um tem um par negativo.

O teste é rápido porque a lista de divisores é curta. Ele também indica quando parar de procurar: se nenhum dos divisores anula o polinômio, então o polinômio não tem nenhuma raiz inteira.

O enunciado exige que o polinômio seja mônico. Quando o coeficiente líder não é um, o teorema das raízes racionais substitui o teste de inteiros por um teste de frações.

## Limite de Cauchy

O limite de Cauchy diz que toda raiz real satisfaz \(|x| < 1 + \max |a_i| / |a_n|\), em que \(a_n\) é o coeficiente líder e o máximo percorre os demais coeficientes. O lado direito é um limite superior para o valor absoluto de toda raiz.

Para \(P(x) = x^3 - 4x + 6\), o maior coeficiente inferior em valor absoluto é 6, e o coeficiente líder é 1. O limite é \(1 + 6 = 7\), então toda raiz real está entre -7 e 7.

O limite costuma ser folgado. Um polinômio pode satisfazê-lo com folga enquanto suas raízes ficam bem mais próximas de zero. Seu valor está em transformar uma busca ilimitada em um intervalo finito.

## Candidatos do teorema das raízes racionais

Para um polinômio com coeficientes inteiros, toda raiz racional escrita na forma irredutível tem um numerador que divide o termo constante e um denominador que divide o coeficiente líder. Cada par de numerador e denominador produz um candidato positivo e um negativo.

Se o termo constante tem 4 divisores positivos e o coeficiente líder tem 2, o teorema produz \(2 \times 4 \times 2 = 16\) candidatos com sinal. A lista pode conter repetições após a simplificação, mas ainda assim é finita.

Testar candidatos é o último passo. Um candidato que sobrevive é uma raiz. Um candidato que falha é descartado, e a contagem de limites e divisores explica por que a lista era completa desde o início.
