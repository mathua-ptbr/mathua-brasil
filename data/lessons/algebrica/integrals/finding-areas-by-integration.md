# Cálculo de Áreas por Integração


## Área entre duas curvas usando integrais definidas

Partindo do conceito de integrais definidas, que medem a área entre uma curva e o eixo x, podemos estender a mesma ideia para encontrar a área delimitada entre duas curvas. Sejam \( f(x) \) e \( g(x) \) duas funções contínuas definidas no mesmo intervalo \([a, b]\), tais que \( f(x) \geq g(x) \) para todo \( x \in [a, b] \), e suponha que seus gráficos delimitem uma região. A área dessa região é dada por:

\[
A = \int_a^b [f(x) - g(x)] \\, dx \tag{1}
\]

> Como \( f \) e \( g \) são contínuas em \([a,b]\), sua diferença \( f(x) - g(x) \) também é contínua no mesmo intervalo. Uma função contínua em um intervalo fechado e limitado é integrável à Riemann. Portanto, a função \( f(x) - g(x) \) é integrável em \([a,b]\), e a área entre as duas curvas está bem definida por meio de uma integral definida.


Queremos calcular a área da região sombreada em cinza entre as curvas \( f(x) \) e \( g(x) \):

![Img. 1](svg/finding-areas-by-integration-1.svg)
Intuitivamente, podemos ver que a área \( A \) é dada pela diferença entre a área sob a curva \( f(x) \) e a área sob a curva \( g(x) \). Em outras palavras, formalmente:

\[
A = \int_a^b f(x) \\, dx  \\,\\,- \int_a^b g(x) \\, dx
\]

Pela linearidade da integral, isso se torna a equação (1).

## Áreas entre curvas que se intersectam

Até agora assumimos que \( f(x) \geq g(x) \) ao longo de todo o intervalo \( [a, b] \). Em muitos casos, porém, o intervalo em si não é dado: as duas curvas o determinam, e o primeiro passo é encontrar onde elas se encontram. Para localizar os pontos de interseção, iguale \( f(x) = g(x) \) e resolva para \( x \). As soluções são os limites de integração.

Uma vez conhecido o intervalo, as duas curvas podem se cruzar dentro dele, ou seja, \( f(x) \) e \( g(x) \) trocam sua posição relativa em algum ponto interior \( c \). Quando isso acontece, o integrando \( f(x) - g(x) \) muda de sinal, e uma única integral sobre \( [a, b] \) faria com que as áreas acima e abaixo do eixo x se cancelassem, produzindo um resultado incorreto. 


A abordagem correta é dividir o intervalo em cada ponto de cruzamento e integrar separadamente sobre cada subintervalo, subtraindo sempre a curva inferior da superior:

\[
A = \int_{a}^{c} [f(x) - g(x)] \\, dx + \int_{c}^{b} [g(x) - f(x)] \\, dx
\]

Uma forma compacta de escrever isso sem rastrear qual curva está por cima é:

\[
A = \int_{a}^{b} |f(x) - g(x)| \\, dx
\]

![Img. 2](svg/finding-areas-by-integration-2.svg)

O valor absoluto garante que cada pedaço de área seja contado como positivo, independentemente de qual função é maior naquele subintervalo.

> A fórmula \( A = \int_a^b |f(x)-g(x)|\\,dx \) é válida desde que todos os pontos de interseção das duas curvas estejam incluídos entre os limites de integração. O valor absoluto garante que a diferença entre as duas funções seja sempre tomada como positiva, de modo que nenhuma porção da região delimitada se cancele quando as curvas trocam sua posição relativa.

## Exemplo 1

Suponha que queremos encontrar a área delimitada entre as curvas \(y_1 = e^x\) e \(y_2 = x^2 - 1\) no intervalo \( x \in [-1, 1] \). Graficamente, temos a seguinte situação:

![Img. 3](svg/finding-areas-by-integration-3.svg)

Para calcular a área, usamos a equação \((1)\) e montamos a seguinte integral definida:

\[
A = \int_{-1}^{1} \left[ e^x - (x^2 - 1) \right] \\, dx
\]


Resolvendo a integral, obtemos:

\[
\begin{aligned}
A &= \int_{-1}^{1} \left[ e^x - x^2 + 1 \right] \\, dx \\\\
&= \left[ e^x - \frac{x^3}{3} + x \right]_{-1}^{1} \\\\
&= \left( e - \frac{1}{3} + 1 \right) - \left( e^{-1} + \frac{1}{3} - 1 \right) \\\\
&= e - \frac{1}{e} + \frac{4}{3}
\end{aligned}
\]

Portanto, a área entre as duas curvas é:

\[
A = e - \frac{1}{e} + \frac{4}{3}
\]

## Exemplo 2

Encontre a área da região delimitada entre as curvas \(f(x) = x^3 - 3x\) e \(g(x) = x
\). O intervalo não é dado. Começamos encontrando onde as duas curvas se intersectam, igualando \( f(x) = g(x) \):

\[
\begin{aligned}
x^3 - 3x &= x \\\\[6pt]
x^3 - 4x &= 0 \\\\[6pt]
x(x^2 - 4) &= 0
\end{aligned}
\]

As soluções são \( x = -2 \), \( x = 0 \) e \( x = 2 \). Esses são os limites de integração.


Como as curvas se cruzam em \( x = 0 \), verificamos qual função está por cima em cada subintervalo. Calculando em \( x = -1 \) obtemos:

\[
\begin{aligned}
f(-1) &= (-1)^3 - 3(-1) = 2 \\\\
g(-1) &= -1
\end{aligned}
\]

Logo \( f(x) \geq g(x) \) em \( [-2, 0] \). Por simetria, \( g(x) \geq f(x) \) em \( [0, 2] \).


Agora dividimos a integral de acordo:

\[
A = \int_{-2}^{0} [f(x) - g(x)] \\, dx + \int_{0}^{2} [g(x) - f(x)] \\, dx
\]

\[
A = \int_{-2}^{0} (x^3 - 4x) \\, dx + \int_{0}^{2} (4x - x^3) \\, dx
\]


Calculando a primeira integral, temos:

\[
\begin{aligned}
\int_{-2}^{0} (x^3 - 4x) \\, dx &= \left[ \frac{x^4}{4} - 2x^2 \right]_{-2}^{0} \\\\
&= \left(0\right) - \left(\frac{16}{4} - 2 \cdot 4\right) \\\\
&= 0 - (4 - 8) \\\\
&= 4
\end{aligned}
\]

Calculando a segunda integral, obtemos:

\[
\begin{aligned}
\int_{0}^{2} (4x - x^3) \\, dx &= \left[ 2x^2 - \frac{x^4}{4} \right]_{0}^{2} \\\\
&= \left(2 \cdot 4 - \frac{16}{4}\right) - 0 \\\\
&= 8 - 4 \\\\
&= 4
\end{aligned}
\]

A área total é:

\[
A = 4 + 4 = 8
\]

A simetria do resultado não é coincidência: \( f(x) = x^3 - 3x \) é uma função ímpar, e as duas regiões são imagens espelhadas uma da outra em relação à origem.

## Fluxograma

- `Área a calcular`
  - **SE** o intervalo \([a, b]\) é dado e \( f(x) \geq g(x) \) ao longo de todo ele
    - _aplique a fórmula padrão diretamente_
      \[A = \int_a^b [f(x) - g(x)] \, dx\]
    - _calcule e pare_
  - `SENÃO SE` o intervalo não é dado
    - _encontre os pontos de interseção_
      iguale \( f(x) = g(x) \) e resolva para \( x \); as soluções são os limites de integração
    - _verifique qual curva está por cima_
      calcule \( f(x) - g(x) \) em um ponto de teste em cada subintervalo
    - **SE** as curvas não se cruzam dentro do intervalo
      - _integre diretamente_
        \[A = \int_a^b [f(x) - g(x)] \, dx\]
      - _calcule e pare_
    - `SENÃO`
      - _divida em cada ponto de cruzamento \( c \)_
        \[A = \int_a^c [f(x) - g(x)] \, dx + \int_c^b [g(x) - f(x)] \, dx\]
      - _calcule cada parte e some_
  - `SENÃO SE` o intervalo é dado, mas as curvas se cruzam dentro dele
    - _localize todos os pontos de cruzamento interiores_
      resolva \( f(x) = g(x) \) restrita a \((a, b)\)
    - _divida e integre sobre cada subintervalo_
      subtraia sempre a curva inferior da superior em cada parte
    - _some os resultados_
