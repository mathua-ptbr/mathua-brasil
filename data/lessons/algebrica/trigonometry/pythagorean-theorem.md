# Teorema de Pitágoras


## Enunciado

O teorema de Pitágoras afirma que, em todo triângulo retângulo, o quadrado da hipotenusa é igual à soma dos quadrados dos dois catetos:

\[
a^2 + b^2 = c^2
\]

Nessa relação, \(c\) representa a hipotenusa, enquanto \(a\) e \(b\) representam os dois catetos. O teorema se aplica exclusivamente a triângulos retângulos, isto é, triângulos que contêm exatamente um ângulo de \(90^\circ\).

![Pythagorean theorem diagram](svg/pythagorean-theorem.svg)

A partir da identidade \(a^2 + b^2 = c^2\), pode-se isolar cada lado por vez, obtendo a hipotenusa em função dos dois catetos e cada cateto em função da hipotenusa e do outro cateto:

\[
\begin{align}
c &= \sqrt{a^2 + b^2} \\\\[6pt]
a &= \sqrt{c^2 - b^2} \\\\[6pt]
b &= \sqrt{c^2 - a^2}
\end{align}
\]

As raízes quadradas são tomadas com o sinal positivo porque \(a\), \(b\) e \(c\) representam comprimentos. A recíproca do teorema também é válida. Se, em um triângulo de lados \(a\), \(b\) e \(c\), a relação

\[
a^2 + b^2 = c^2
\]

for satisfeita, então o triângulo é retângulo, e o ângulo reto é o oposto ao lado \(c\).

## Aplicações

O teorema de Pitágoras pode ser aplicado sempre que uma figura admite uma decomposição que isola um triângulo retângulo. Isso permite determinar o comprimento de lados, diagonais ou outros segmentos pertencentes à figura original. Uma primeira ilustração é dada pelo quadrado mostrado abaixo:
Traçando a diagonal \(\overline{DB}\), o quadrado é dividido em dois triângulos retângulos congruentes, cada um tendo a diagonal como hipotenusa e dois lados do quadrado como catetos. O teorema de Pitágoras aplicado a qualquer um deles fornece:

\[
\begin{align}
\overline{DB}^2 &= \overline{AB}^2 + \overline{AD}^2 \\\\[6pt]
\overline{DB} &= \sqrt{\overline{AB}^2 + \overline{AD}^2}
\end{align}
\]

O mesmo princípio se estende aos triângulos isósceles e equiláteros, que podem ser divididos em dois triângulos retângulos traçando a altura do vértice até a base.

Denotando por \(H\) o pé da altura traçada de \(C\) até a base \(AB\), o triângulo retângulo \(CHB\) tem hipotenusa \(\overline{CB}\) e catetos \(\overline{CH}\) e \(\overline{HB}\). Aplicando o teorema e suas formas inversas, obtém-se:

\[
\begin{align}
\overline{CB} &= \sqrt{\overline{CH}^2 + \overline{HB}^2} \\\\[6pt]
\overline{CH} &= \sqrt{\overline{CB}^2 - \overline{HB}^2} \\\\[6pt]
\overline{HB} &= \sqrt{\overline{CB}^2 - \overline{CH}^2}
\end{align}
\]

> O mesmo princípio se estende a qualquer figura que possa ser dividida em triângulos retângulos, como retângulos, losangos ou partes de trapézios.

## Ternos pitagóricos

Um terno pitagórico é um conjunto de três números inteiros positivos \((a, b, c)\) que satisfazem a relação:

\[
a^2 + b^2 = c^2
\]

Os menores exemplos são os seguintes:

\[
\begin{align}
&(3,\ 4,\ 5) \\\\[6pt]
&(5,\ 12,\ 13) \\\\[6pt]
&(7,\ 24,\ 25) \\\\[6pt]
&(8,\ 15,\ 17)
\end{align}
\]

Um terno pitagórico cujos três elementos são dois a dois primos entre si é chamado de terno primitivo. Todo terno não primitivo é obtido multiplicando um terno primitivo por um número inteiro positivo, de modo que \((6, 8, 10)\) e \((9, 12, 15)\) são ambos ternos não primitivos derivados de \((3, 4, 5)\). Todos os ternos primitivos são, portanto, pitagóricos, mas a recíproca não é válida.

## Identidade pitagórica no círculo unitário

No círculo unitário, o seno e o cosseno de um ângulo \(\theta\) admitem uma interpretação geométrica direta. Traçando uma perpendicular do ponto do círculo identificado por \(\theta\) até o eixo horizontal, obtém-se um triângulo retângulo cuja hipotenusa é o raio, cujo cateto horizontal tem comprimento \(\cos\theta\) e cujo cateto vertical tem comprimento \(\sin\theta\).

Aplicando o teorema de Pitágoras a esse triângulo, com catetos de comprimento \(\sin\theta\) e \(\cos\theta\) e hipotenusa de comprimento 1, obtém-se a identidade trigonométrica fundamental:

\[
\sin^2\theta + \cos^2\theta = 1
\]

A identidade, portanto, vale para todo \(\theta\) real e é simplesmente o teorema de Pitágoras expresso na forma trigonométrica. A lei dos cossenos generaliza essa relação para triângulos arbitrários, reduzindo-se ao teorema de Pitágoras quando o ângulo entre os dois lados conhecidos é reto, enquanto a lei dos senos expressa uma ligação diferente entre lados e ângulos opostos e é usada para resolver triângulos nos quais se conhece um par lado-ângulo.

## Módulo de um número complexo

Um número complexo pode ser escrito na forma algébrica:

\[
z = a + bi
\]

A parte real \(a\) e a parte imaginária \(b\) identificam o ponto de coordenadas \((a, b)\) no plano complexo. O módulo \(|z|\) é definido como a distância da origem até esse ponto e, como essa distância é a hipotenusa do triângulo retângulo de catetos \(a\) e \(b\), o teorema de Pitágoras fornece:

\[
|z| = \sqrt{a^2 + b^2}
\]

O módulo de um número complexo é, portanto, uma aplicação geométrica direta do teorema de Pitágoras no plano cartesiano.

Essa construção vale para todo número complexo \(z = a + bi\). Seu módulo é sempre a distância da origem até o ponto \((a, b)\), calculada por meio do teorema de Pitágoras aplicado ao triângulo retângulo de catetos \(a\) e \(b\).
