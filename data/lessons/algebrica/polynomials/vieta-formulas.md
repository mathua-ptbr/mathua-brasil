# Fórmulas de Girard


## Introdução

Dada uma equação polinomial com raízes atribuídas, os coeficientes não são parâmetros livres e ficam determinados, a menos de uma constante multiplicativa, pelas próprias raízes. As identidades que relacionam explicitamente as raízes aos coeficientes são conhecidas como fórmulas de Girard. Elas fornecem um dos exemplos mais simples de como relações simétricas entre as raízes se refletem nos coeficientes de um polinômio.

As fórmulas podem ser enunciadas de duas maneiras equivalentes.

+ Do ponto de vista da resolução de uma equação, elas fornecem a soma, o produto e uma hierarquia de expressões simétricas intermediárias das raízes, todas em termos dos coeficientes.
+ Do ponto de vista da construção de um polinômio, elas descrevem como montar os coeficientes uma vez fixadas as raízes.

## Caso quadrático

Considere a equação do 2º grau na forma geral:

\[
ax^2 + bx + c = 0, \qquad a \neq 0
\]

Se \(x_1\) e \(x_2\) denotam suas duas raízes em \(\mathbb{C}\), contadas com multiplicidade, o polinômio admite a fatoração \(a(x - x_1)(x - x_2)\). Desenvolvendo o produto, obtemos:

\[
a(x - x_1)(x - x_2) = ax^2 - a(x_1 + x_2)\,x + a\,x_1 x_2
\]

Igualando os coeficientes de \(x^2\), de \(x\) e do termo constante aos de \(ax^2 + bx + c\), obtemos as fórmulas de Girard no caso quadrático:

\[
x_1 + x_2 = -\frac{b}{a}, \qquad x_1 x_2 = \frac{c}{a}
\]

Essas duas identidades codificam toda a informação sobre as raízes que pode ser lida diretamente dos coeficientes sem resolver a equação. Elas valem para qualquer valor do discriminante, inclusive no caso em que as raízes formam um par de conjugados complexos.

> As mesmas identidades podem ser obtidas a partir da fórmula de Bhaskara, calculando a soma e o produto das duas expressões \(\frac{-b + \sqrt{\Delta}}{2a}\) e \(\frac{-b - \sqrt{\Delta}}{2a}\). O argumento por fatoração é mais curto e se generaliza para graus mais altos sem nenhuma modificação.

## Forma geral

O mesmo raciocínio se aplica, sem mudança essencial, a um polinômio de grau arbitrário. Seja \(p(x)\) um polinômio de grau \(n\) com coeficiente líder \(a_n \neq 0\):

\[
p(x) = a_n x^n + a_{n-1} x^{n-1} + \cdots + a_1 x + a_0
\]

Pelo teorema fundamental da álgebra, \(p(x)\) admite exatamente \(n\) raízes em \(\mathbb{C}\), contadas com multiplicidade. Denotando-as por \(x_1, x_2, \ldots, x_n\), o polinômio se fatora como:

\[
p(x) = a_n (x - x_1)(x - x_2) \cdots (x - x_n)
\]

Desenvolvendo o produto e reduzindo os termos semelhantes, obtemos um polinômio cujos coeficientes são eles próprios expressões polinomiais nas raízes. Essas expressões compartilham duas características estruturais: são simétricas, no sentido de que qualquer permutação das raízes as deixa inalteradas, e elementares, no sentido de que cada uma consiste em uma soma de produtos de raízes distintas. Elas são os polinômios simétricos elementares.

Para \(k = 1, 2, \ldots, n\), o \(k\)-ésimo polinômio simétrico elementar nas raízes é definido como segue.

\[
e_k(x_1, \ldots, x_n) = \sum_{1 \le i_1 < i_2 < \cdots < i_k \le n} x_{i_1} x_{i_2} \cdots x_{i_k}
\]

Em outras palavras, \(e_k\) é a soma de todos os produtos distintos de \(k\) raízes. Os casos primeiro e último são os mais familiares:

\[
e_1 = x_1 + x_2 + \cdots + x_n, \qquad e_n = x_1 x_2 \cdots x_n
\]

Com essa notação, as fórmulas de Girard em sua forma geral assumem o enunciado compacto:

\[
\frac{a_{n-k}}{a_n} = (-1)^k\, e_k(x_1, \ldots, x_n), \qquad k = 1, 2, \ldots, n
\]

Dois casos merecem destaque. O coeficiente adjacente ao líder corresponde ao oposto da soma das raízes:

\[
\frac{a_{n-1}}{a_n} = -(x_1 + x_2 + \cdots + x_n)
\]

O termo constante codifica o produto das raízes, com um sinal que depende da paridade do grau:

\[
\frac{a_0}{a_n} = (-1)^n\, x_1 x_2 \cdots x_n
\]

> Quando o polinômio é mônico, isto é, quando \(a_n = 1\), as fórmulas se simplificam de acordo. O fator no denominador desaparece, e cada coeficiente \(a_{n-k}\) coincide, a menos do sinal \((-1)^k\), com o polinômio simétrico elementar correspondente nas raízes.

## O caso cúbico

Particularizando o enunciado geral para o grau três, obtemos um caso intermediário útil entre as identidades quadráticas e a expressão formal em grau arbitrário. Considere a equação do 3º grau na forma geral:

\[
ax^3 + bx^2 + cx + d = 0, \qquad a \neq 0
\]

Chamando as raízes de \(x_1\), \(x_2\), \(x_3\), as fórmulas de Girard ficam:

\[
\begin{align}
x_1 + x_2 + x_3 &= -\frac{b}{a} \\[6pt]
x_1 x_2 + x_1 x_3 + x_2 x_3 &= \frac{c}{a} \\[6pt]
x_1 x_2 x_3 &= -\frac{d}{a}
\end{align}
\]

As três identidades correspondem aos polinômios simétricos elementares \(e_1\), \(e_2\) e \(e_3\). A do meio, frequentemente a menos familiar, é a soma de todos os produtos dois a dois distintos das raízes. O padrão de sinais alternados, já visível no caso quadrático, é ditado pela fórmula \((-1)^k e_k = a_{n-k}/a_n\).

## Exemplo 1

Considere a equação do 2º grau:

\[
x^2 - 5x + 6 = 0
\]

As fórmulas de Girard exigem que as duas raízes tenham soma igual a 5 e produto igual a 6. Entre os pares de inteiros cujo produto é 6, a saber \((1, 6)\), \((-1, -6)\), \((2, 3)\) e \((-2, -3)\), apenas o par \((2, 3)\) também tem a soma exigida. O polinômio admite, portanto, a fatoração:

\[
x^2 - 5x + 6 = (x - 2)(x - 3)
\]

As raízes são \(x_1 = 2\) e \(x_2 = 3\). O procedimento funciona sempre que as raízes são racionais e pequenas o bastante para serem localizadas por inspeção. Quando isso falha, a fórmula de Bhaskara continua sendo o método de propósito geral.

## Exemplo 2

Considere a equação do 3º grau:

\[
x^3 - 6x^2 + 11x - 6 = 0
\]

Suponha, por inspeção ou por tentativa, que suas raízes sejam 1, 2 e 3. Para confirmar, calculamos os polinômios simétricos elementares nesses três valores:

\[
\begin{align}
e_1 &= 1 + 2 + 3 = 6 \\[6pt]
e_2 &= 1 \cdot 2 + 1 \cdot 3 + 2 \cdot 3 = 11 \\[6pt]
e_3 &= 1 \cdot 2 \cdot 3 = 6
\end{align}
\]

O coeficiente líder é \(a = 1\), então as fórmulas de Girard ficam \(-b = e_1\), \(c = e_2\) e \(-d = e_3\). Substituindo os valores da equação, obtemos \(-(-6) = 6\), \(11 = 11\) e \(-(-6) = 6\), todos em concordância. A fatoração é, portanto:

\[
x^3 - 6x^2 + 11x - 6 = (x - 1)(x - 2)(x - 3)
\]

## Construindo um polinômio a partir de suas raízes

As fórmulas de Girard podem ser lidas na direção oposta: dada uma lista de números, o polinômio mônico que tem exatamente esses números como raízes fica determinado por seus polinômios simétricos elementares. Se \(\alpha_1, \alpha_2, \ldots, \alpha_n\) são as raízes atribuídas, o polinômio é:

\[
p(x) = x^n - e_1\, x^{n-1} + e_2\, x^{n-2} - \cdots + (-1)^n e_n
\]

Como ilustração, suponha que queremos o polinômio mônico cujas raízes são 2, \(-1\) e 3. Calculando os três polinômios simétricos elementares nesses valores:

\[
\begin{align}
e_1 &= 2 + (-1) + 3 = 4 \\[6pt]
e_2 &= 2 \cdot (-1) + 2 \cdot 3 + (-1) \cdot 3 = 1 \\[6pt]
e_3 &= 2 \cdot (-1) \cdot 3 = -6
\end{align}
\]

Substituindo na fórmula geral, obtemos:

\[
p(x) = x^3 - 4x^2 + x + 6
\]

O polinômio tem as raízes prescritas, como se pode verificar por substituição direta de \(x = 2\), \(x = -1\) e \(x = 3\), cada um dos quais anula \(p(x)\).

## Aplicações

As fórmulas de Girard sustentam uma série de técnicas que reaparecem ao longo da álgebra elementar e além dela. Três usos merecem registro.

O primeiro é a verificação de uma fatoração candidata. Dado um par proposto de raízes \(x_1\) e \(x_2\) para uma equação do 2º grau com coeficientes \(a\), \(b\), \(c\), as condições \(x_1 + x_2 = -b/a\) e \(x_1 x_2 = c/a\) fornecem uma verificação rápida de consistência que não exige recalcular o discriminante.

O segundo é o método AC para fatorar trinômios quadráticos. As condições \(mn = ac\) e \(m + n = b\) impostas por esse procedimento são precisamente as fórmulas de Girard aplicadas ao polinômio reescalado \(u^2 + bu + ac\), com \(u = ax\). O verbete dedicado desenvolve a correspondência em detalhe.

O terceiro surge no estudo das raízes da unidade, em que o polinômio \(z^n - 1\) tem todos os seus coeficientes não líderes iguais a zero, exceto o termo constante. As fórmulas de Girard então afirmam que a soma das \(n\)-ésimas raízes da unidade se anula sempre que \(n \geq 2\), e que seu produto é igual a \((-1)^{n+1}\). Ambos os resultados decorrem da inspeção dos coeficientes de \(z^n - 1\).

## Interpretação estrutural

Por trás das fórmulas de Girard está um fenômeno mais geral. Os polinômios simétricos elementares \(e_1, e_2, \ldots, e_n\) formam um sistema de geradores para o anel dos polinômios simétricos nas variáveis \(x_1, \ldots, x_n\): toda expressão polinomial nas raízes que é invariante por permutação pode ser escrita, de modo único, como um polinômio nos \(e_k\). Esse enunciado é o teorema fundamental dos polinômios simétricos.

As fórmulas de Girard registram uma metade desse quadro, expressando os coeficientes do polinômio em termos dos polinômios simétricos elementares. A outra metade consiste em expressar outras quantidades simétricas das raízes, como as somas de potências \(x_1^p + x_2^p + \cdots + x_n^p\), em termos dos mesmos \(e_k\). Essas conversões são organizadas pelas identidades de Newton. Juntos, os dois resultados formam a base sobre a qual repousam desenvolvimentos mais avançados, incluindo o estudo sistemático de como as raízes de um polinômio se transformam sob permutações, o que acaba levando ao arcabouço da teoria de Galois.

> Quando as raízes não são todas distintas, as fórmulas de Girard continuam válidas desde que cada raiz seja listada nos polinômios simétricos elementares de acordo com sua multiplicidade. Uma raiz dupla \(x_0\), por exemplo, aparece como \(x_1 = x_2 = x_0\) na lista e contribui correspondentemente para cada \(e_k\).
