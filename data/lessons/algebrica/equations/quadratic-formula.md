# Fórmula de Bhaskara


## Definição

Dada uma equação do 2º grau na forma geral \(ax^2 + bx + c = 0\), a fórmula de Bhaskara fornece uma expressão explícita para suas raízes em termos dos coeficientes \(a\), \(b\) e \(c\):

\[
x_{1,2} = \frac{-b \pm \sqrt{b^2 - 4ac}}{2a}
\]

A fórmula é obtida aplicando-se o método de completar o quadrado à forma geral, e constitui um dos resultados centrais da álgebra. Ela é universalmente aplicável a qualquer equação do 2º grau com coeficientes reais ou complexos, desde que \(a \neq 0\).

+ \(a, b, c\) são os coeficientes da equação, com \(a \neq 0\).
+ O símbolo de mais ou menos reflete o fato de que a fórmula fornece dois valores, correspondentes às duas raízes do polinômio.
+ Pelo Teorema Fundamental da Álgebra, um polinômio de grau 2 tem exatamente duas raízes em \(\mathbb{C}\), contadas com multiplicidade. Estas podem ser dois números reais distintos, uma raiz real repetida, ou um par de conjugados complexos, dependendo do sinal do discriminante.

A fórmula de Bhaskara é válida apenas quando raízes quadradas podem ser calculadas. Quando os coeficientes são reais, a fórmula sempre fornece soluções em \(\mathbb{C}\), pois todo número complexo tem raiz quadrada em \(\mathbb{C}\). Isso garante que nenhuma equação do 2º grau fique sem soluções, desde que se trabalhe no contexto adequado.

> A fórmula de Bhaskara também fornece um arcabouço natural para estudar como as raízes variam quando os coeficientes dependem de um parâmetro. Nesse contexto, o discriminante torna-se uma função do próprio parâmetro, e seu sinal determina como a natureza das raízes muda à medida que o parâmetro varia. Essa análise é desenvolvida em detalhe no verbete dedicado às equações do 2º grau com parâmetros.

## Discriminante

O termo dentro da raiz quadrada, \(\Delta = b^2 - 4ac\), é conhecido como discriminante, e é crucial para determinar a natureza e o número de soluções de uma equação do 2º grau.

Se \( \Delta > 0\), a equação do 2º grau tem duas soluções reais distintas. \[S = \\{x_1, x_2\\} \quad x_1, x_2 \in \mathbb{R} \quad x_1 \neq x_2 \] \[ x_{1,2} = \frac{-b \pm \sqrt{b^2-4ac}}{2a}\]


Se \( \Delta = 0\), a equação do 2º grau tem duas soluções reais coincidentes. \[S = \\{x\\} \quad x \in \mathbb{R} \quad x = x_1 = x_2 \] \[x= -\frac{b}{2a}\]


Se \( \Delta < 0\), a equação do 2º grau não tem soluções reais. Em vez disso, ela dá origem a um par de soluções conjugadas complexas com parte imaginária não nula. \[\nexists \hspace{10px} x \in \mathbb{R}\] \[x_{1,2} = \frac{-b \pm i\sqrt{4ac - b^2}}{2a}\]
Um tratamento detalhado deste caso é apresentado no verbete sobre equações do 2º grau com soluções complexas.


O discriminante \(\Delta = b^2 - 4ac\) também determina como o gráfico da função quadrática \(f(x) = ax^2 + bx + c\) se comporta em relação ao eixo x. Geometricamente, uma equação do 2º grau representa uma parábola. Considere, por exemplo, a seguinte equação \( y = x^2 + 4x + 4 \).

Em geral temos:

+ Se \(\Delta \gt 0\), o gráfico da parábola intersecta o eixo x em dois pontos distintos.  

+ se \(\Delta = 0\), o gráfico da parábola é tangente ao eixo x em um único ponto (o vértice).  

+ se \(\Delta \lt 0\), o gráfico da parábola não intersecta o eixo \(x\) em nenhum ponto.
## Relações de Girard

Para uma equação do 2º grau \( ax^2 + bx + c = 0 \) com raízes \( x_1 \) e \( x_2 \), a soma e o produto das raízes são dados por:

\[x_1 + x_2 = -\frac{b}{a} \qquad x_1 \cdot x_2 = \frac{c}{a}\]

Essas relações valem em \( \mathbb{C} \) para qualquer valor do discriminante, e decorrem diretamente da expansão da forma fatorada \( a(x - x_1)(x - x_2) \) e da comparação dos coeficientes. Sua dedução e aplicações, incluindo o papel que desempenham na fatoração de polinômios de grau superior, são discutidas em detalhe no verbete sobre equações trinomiais.

## Exemplo 1

Resolva a equação \( x^2 - 4x + 2 = 0 \) usando a fórmula de Bhaskara. A equação já está na forma geral, com \( a = 1 \), \( b = -4 \) e \( c = 2 \). Substituindo na fórmula:

\[
\begin{align*}
x_{1,2} &= \frac{-(-4) \pm \sqrt{(-4)^2 - 4(1)(2)}}{2(1)} \\\\[0.8em]
&= \frac{4 \pm \sqrt{16 - 8}}{2} \\\\[0.8em]
&= \frac{4 \pm \sqrt{8}}{2}
\end{align*}
\]

Como \( \Delta = 8 > 0 \), a equação tem duas soluções reais distintas. Simplificando \( \sqrt{8} = 2\sqrt{2} \) obtemos:

\[x_{1,2} = \frac{4 \pm 2\sqrt{2}}{2} = 2 \pm \sqrt{2}\]

As soluções são, portanto:
\[ x_1 = 2 - \sqrt{2}\]
\[ x_2 = 2 + \sqrt{2} \]
