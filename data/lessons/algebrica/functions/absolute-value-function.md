> Conteúdo adaptado de [Algebrica](https://algebrica.org/absolute-value-function/), CC BY-NC 4.0

## Introdução

O [valor absoluto](<../absolute-value>) de um número é definido da seguinte forma:

\[|x| = \begin{cases} +x & \text{se } x \geq 0 \\\\[0.5em] -x & \text{se } x < 0 \end{cases} \quad \forall \, x \in \mathbb{R} \]

A função valor absoluto associa a cada número real a sua distância até o zero na reta numérica. Isso significa que os números negativos são levados aos seus correspondentes positivos, enquanto os números positivos permanecem inalterados, já que a distância é sempre não negativa.

![Geometricamente, o valor absoluto de x, escrito |x|, representa a distância entre x e 0 na reta numérica.](/diagrams/algebrica/absolute-value-1.png)

De modo mais geral, a expressão de valor absoluto \(|x - a|\) pode ser interpretada como a distância entre o ponto \(x\) e o ponto \(a\) na reta numérica. Temos:

\[|x-a| = |a-x| \]

De fato, podemos observar que \( a - x \) é simplesmente o oposto de \( x - a \); em outras palavras, \(a - x = -(x - a)\). Segue que \(|a - x| = |- (x - a)| = |x - a|\). Isso mostra que as duas expressões têm o mesmo valor absoluto, ainda que os termos dentro dos parênteses apareçam em ordem inversa.

## Gráfico e simetria da função valor absoluto

A função valor absoluto é:

\[y = |x| = \begin{cases} +x & \text{se } x \geq 0 \\\\[0.5em] -x & \text{se } x < 0 \end{cases} \]

O gráfico de \(y= |x|\) é:

![O gráfico da função valor absoluto é simétrico em relação ao eixo y. Essa simetria implica que a função é par.](/diagrams/algebrica/absolute-value-6.png)


O gráfico da função valor absoluto \( |x| \) é simétrico em relação ao eixo y. Essa simetria implica que a função é [par](<../even-and-odd-functions/>), ou seja, satisfaz a identidade:

\[|{-x}| = |x| \quad \text{para todo } x \in \mathbb{R}\]

## Propriedades

  * [Domínio](<../determining-the-domain-of-a-function/>): \( \mathbb{R} \).
  * Imagem: \( \mathbb{R}^+_0 \).
  * A função é [decrescente](<../increasing-and-decreasing-functions/>) em \( (-\infty, 0] \) e crescente em \( [0, +\infty) \).
  * A função é [par](<../even-and-odd-functions/>), pois \( |{-x}| = |x| \).
  * A função é [contínua](<../continuous-functions/>) em toda a reta real \( \mathbb{R} \).
  * A função é diferenciável em todos os pontos, exceto em \( x = 0 \), onde apresenta um [ponto anguloso](<../points-of-non-differentiability/>).
  * A função tem um [mínimo absoluto](<../maximum-minimum-and-inflection-points/>) em \( x = 0 \), onde \( |x| = 0 \), e não tem máximo.
  * Limites quando \( x \) se aproxima dos extremos do domínio: \[\begin{align} \lim_{x \to -\infty} |x| &= +\infty \\\\[0.5em] \lim_{x \to +\infty} |x| &= +\infty \end{align} \]


## Como esboçar o gráfico do valor absoluto de uma função: rebater a parte negativa

Consideremos a [parábola](<../parabola>) definida pela equação

\[y = x^2 - 1 \]

Esse gráfico inclui uma porção da curva que fica abaixo do eixo x, especificamente no intervalo em que a função assume valores negativos.

![](/diagrams/algebrica/absolute-value-3.png)

Para encontrar esse intervalo, resolvemos:

\[x^2 - 1 < 0 \rightarrow -1 < x < 1\. \]

Assim, a função \( y = x^2 - 1 \) é negativa no intervalo aberto \( (-1, 1) \), e o gráfico fica abaixo do eixo x nessa região.


Para esboçar o gráfico da função \( f(x) = |x^2 - 1| \), partimos do gráfico de \( y = x^2 - 1 \). Deixamos inalteradas as porções do gráfico que estão sobre o eixo x ou acima dele, e rebatemos em relação ao eixo x todas as porções que originalmente estavam abaixo dele. Obtemos:

![](/diagrams/algebrica/absolute-value-4.png)

Essa transformação garante que todos os valores da função se tornem não negativos, como exige o valor absoluto.

## Limites, derivadas e integrais da função valor absoluto

O [limite](<../limits>) fundamental associado à função valor absoluto é: \[\lim_{x \to 0} \frac{|x|}{x} \] Esse limite não existe, porque os limites laterais à esquerda e à direita são diferentes: \[\lim_{x \to 0^-} \frac{|x|}{x} = -1 \quad \text{e} \quad \lim_{x \to 0^+} \frac{|x|}{x} = 1 \] Esse comportamento evidencia a não diferenciabilidade de \( |x| \) em \( x = 0 \).


A [derivada](<../derivatives>) da função valor absoluto é definida por partes como: \[\frac{d}{dx} |x| = \begin{cases} 1 & \text{se } x > 0 \\\\[0.5em] -1 & \text{se } x < 0 \end{cases} \] A derivada não existe em \( x = 0 \), porque a função tem um [ponto anguloso](<../points-of-non-differentiability/>) nesse ponto.


A [integral indefinida](<../indefinite-integrals>) da função valor absoluto é: \[\int |x| \, dx = \frac{x^2 \cdot \operatorname{sgn}(x)}{2} + c \] em que \( \operatorname{sgn}(x) \) é a [função sinal](<../sign-function/>), definida como: \[\operatorname{sgn}(x) = \begin{cases} -1 & \text{se } x < 0 \\\\[0.5em] 0 & \text{se } x = 0 \\\\[0.5em] 1 & \text{se } x > 0 \end{cases} \]
