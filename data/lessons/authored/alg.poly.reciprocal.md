# Polinômios recíprocos

Um polinômio recíproco inverte os coeficientes de um polinômio. Se \(P(x) = a_4x^4 + a_3x^3 + a_2x^2 + a_1x + a_0\), então seu polinômio recíproco é
\[
Q(x) = x^4P(1/x) = a_0x^4 + a_1x^3 + a_2x^2 + a_3x + a_4.
\]
O grau permanece o mesmo quando o termo constante de \(P\) é diferente de zero.

## Formando o polinômio recíproco

Leia os coeficientes de \(P\) da maior potência para a menor e, em seguida, escreva-os da menor potência para a maior. O coeficiente líder de \(P\) torna-se o termo constante de \(Q\), e o termo constante de \(P\) torna-se o coeficiente líder de \(Q\).

Por exemplo, se
\[
P(x) = 2x^4 - 3x^3 + 5x^2 + x - 4,
\]
então
\[
Q(x) = -4x^4 + x^3 + 5x^2 - 3x + 2.
\]
Cada coeficiente mantém seu sinal; apenas a ordem muda.

## Raízes e inversos

Se \(r\) é uma raiz não nula de \(P\), então \(1/r\) é uma raiz de \(Q\). Substitua \(x = 1/r\):
\[
Q(1/r) = (1/r)^4 P(r) = 0.
\]
As raízes de \(Q\) são, portanto, os inversos das raízes de \(P\), desde que nenhuma raiz seja zero. Uma raiz igual a zero reduziria o grau de \(Q\), e é por isso que o termo constante deve ser diferente de zero.

## Coeficientes e Girard

As relações de Girard conectam as raízes recíprocas aos coeficientes de \(P\). Para um polinômio do quarto grau,
\[
\sum_i \frac{1}{r_i} = -\frac{a_1}{a_0}
\]
e
\[
\prod_i \frac{1}{r_i} = \frac{a_4}{a_0}.
\]
A fórmula do produto não tem sinal extra porque o grau é par. Essas duas identidades permitem responder a perguntas sobre raízes recíprocas sem fatorar o polinômio.
