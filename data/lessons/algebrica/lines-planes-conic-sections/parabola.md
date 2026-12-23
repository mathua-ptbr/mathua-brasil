> Conteúdo adaptado de [Algebrica](https://algebrica.org/parabola/), CC BY-NC 4.0

## Introdução às cônicas

Quando um plano intersecta um cone, a figura formada na interseção, ao ser projetada sobre o plano, pode ser uma [circunferência](<../circumference>), uma parábola, uma [elipse](<../ellipse>) ou uma [hipérbole](<../hyperbola>). Essas curvas são coletivamente conhecidas como cônicas, ou simplesmente seções cônicas. Em termos mais formais, uma cônica é uma curva algébrica plana de segundo grau, definida como o conjunto de pontos \( (x, y) \in \mathbb{R}^2 \) que satisfazem uma equação quadrática nas variáveis \( x \) e \( y \):

\[f(x, y) = a_{11}x^2 + 2a_{12}xy + a_{22}y^2 + 2a_{13}x + 2a_{23}y + a_{33} = 0 \]

em que os coeficientes \( a_{ij} \in \mathbb{R} \), com \( a_{11} \) e \( a_{22} \) ambos não nulos, para garantir que a equação seja genuinamente quadrática.

## Cada coeficiente carrega informações geométricas específicas sobre a cônica.

  * \( a_{11} \), \( a_{22} \) determinam a curvatura ao longo do eixo x e do eixo y, respectivamente. Eles influenciam a forma (elipse, hipérbole, parábola) e a orientação da cônica.
  * \( a_{12} \) controla a rotação da cônica. Se \( a_{12} = 0 \), a cônica está alinhada com os eixos coordenados.
  * \( a_{13} \), \( a_{23} \) afetam a posição da cônica no plano. Eles atuam como termos de translação ao longo do eixo x e do eixo y.
  * \( a_{33} 1\)determina a posição geral da curva em relação à origem; pode ser visto como um termo constante que desloca o gráfico para cima/baixo ou para a esquerda/direita, dependendo do contexto.


## Cônica degenerada

Se o polinômio \( f(x, y)\ \) puder ser fatorado como o produto de dois polinômios lineares:

\[f(x, y) = (ax + by + c)(a'x + b'y + c') = 0 \]

em que \(a, b, c, a', b', c' \in \mathbb{C}\), então a cônica é dita degenerada.


##### Uma cônica degenerada não representa uma figura curva própria, como uma parábola, elipse ou hipérbole. Em vez disso, ela corresponde a objetos geométricos mais simples, como um par de retas, uma única reta ou, em alguns casos, o conjunto vazio.

## A parábola

A **parábola** é uma curva plana definida como o conjunto de todos os pontos que são equidistantes de um ponto fixo \(F \), chamado foco, e de uma reta fixa \( d \), chamada diretriz.

![Parábola](/diagrams/algebrica/parabola-1.png)

O comprimento do segmento \( \overline{FP} \) é o mesmo do segmento \( \overline{PD} \). A parábola é uma das chamadas seções cônicas, que incluem a circunferência, a elipse e a hipérbole. Essas curvas podem ser obtidas pela interseção de uma superfície cônica com um plano. A curva específica formada depende do ângulo com que o plano intersecta o cone.


A reta que passa pelo foco e é perpendicular à diretriz é chamada de eixo da parábola. O ponto \( V \) em que a parábola intersecta esse eixo é conhecido como vértice.

![](/diagrams/algebrica/parabola-2.png)

A equação de uma parábola com vértice na origem e eixo coincidente com o eixo y do plano cartesiano é dada por:

\[y = ax^2, \quad a \neq 0\]

Toda parábola que satisfaz essa equação é simétrica em relação ao eixo y. No caso em que o coeficiente \( a = 0 \), a parábola é dita degenerada, e a equação se torna \( y = 0 \). As coordenadas do foco são:

\[F = \left( 0, \frac{1}{4a} \right)\]

A equação da diretriz é:

\[y = - \frac{1}{4a} \]


Quando o coeficiente \( a > 0 \), a parábola abre para cima. Portanto, \( y \geq 0 \) para todo valor de \( x \). O foco também está localizado na metade positiva do eixo y.

![](/diagrams/algebrica/parabola-3.png)


O coeficiente \( a \) determina outra característica da parábola, a saber, sua largura ou abertura. Se \( a > 0 \), à medida que o valor de \( a \) aumenta, a abertura se torna mais estreita. De modo semelhante, se \( a < 0 \), à medida que o [valor absoluto](<../absolute-value>) de \( a \) aumenta, a abertura também se torna mais estreita.

![](/diagrams/algebrica/parabola-4.png)

## A parábola na forma quadrática padrão

Consideremos agora o caso geral da equação de uma parábola com eixo paralelo ao eixo y. A equação é dada por:

\[y = ax^2 + bx + c \quad \text{com} \quad a \neq 0\]

A equação que descreve uma parábola é uma [equação do segundo grau](<../quadratic-equation>).


A equação do eixo é dada por:

\[x = -\frac{b}{2a}\]


As coordenadas do vértice são dadas por:

\[V \left( -\frac{b}{2a}, \, -\frac{\Delta}{4a} \right)\]

em que \( \Delta = b^2 - 4ac \) é o [discriminante](<../quadratic-formula>) da equação do segundo grau.


As coordenadas do foco são:

\[F \left( -\frac{b}{2a}, \, \frac{1 - \Delta}{4a} \right)\]


A equação da diretriz é:

\[y = -\frac{1 + \Delta}{4a}\]

Graficamente, uma parábola genérica \(y = ax^2 + bx + c\) com eixo paralelo ao eixo y tem o seguinte aspecto:

![](/diagrams/algebrica/parabola-5-1.png)

  * Quando \( b = 0 \) e \( c \neq 0 \), a equação se torna \(y = ax^2 + c\). A parábola tem vértice em \( V(0, c) \), e seu eixo de simetria é o eixo y.

  * Quando Caso: \( c = 0 \) e \( b \neq 0 \), a equação se torna \(y = ax^2 + bx\). A parábola tem vértice em: \[V \left( -\frac{b}{2a}, -\frac{b^2}{4a} \right) \] A parábola sempre passa pela origem ( 0, 0 ).


Vejamos agora como determinar os pontos de interseção, se existirem, entre uma parábola e uma reta genérica de equação \( y = mx + q \). Para isso, precisamos resolver o sistema entre a equação da reta e a da parábola. Obtemos:

\[\begin{cases} y = ax^2 + bx + c \\[0.5 em] y = mx + q \end{cases} \]

Efetuando os cálculos, obtemos:

\[\begin{align} &ax^2 + bx + c = mx + q\\[0.5 em] &ax^2 + bx + c - mx - q = 0\\[0.5 em] &ax^2 + x(b- m) +c - q = 0 \end{align} \]

As soluções da equação \((5)\) representam as coordenadas \( x \) dos pontos de interseção entre a parábola e a reta. Como estamos lidando com uma equação do segundo grau, pode haver no máximo duas soluções distintas. Mais precisamente, o número de soluções depende do valor do discriminante \( \Delta \), da seguinte forma:

  * Se \( \Delta > 0 \), as soluções são reais e distintas, e a reta intersecta a parábola em dois pontos. Nesse caso, a reta é chamada de secante.
  * Se \( \Delta = 0 \), as soluções são reais e coincidentes, e a reta é tangente à parábola em um único ponto.
  * Se \( \Delta < 0 \), não há soluções, e a reta é externa à parábola.


A seguir está a representação de uma reta secante que intersecta a parábola em dois pontos.

![](/diagrams/algebrica/parabola-6-2.png)


Agora, consideremos um ponto \( P \) no plano e determinemos as retas que passam por esse ponto e são tangentes à parábola. Há três casos possíveis:

  * Ambas as retas são tangentes à parábola: nesse caso, o ponto \(P\) é externo à parábola.
  * Apenas uma reta é tangente à parábola: nesse caso, o ponto \(P\) está sobre a parábola.
  * Não há reta tangente à parábola: nesse caso, o ponto \(P\) é interno à parábola.


![](/diagrams/algebrica/parabola-7.png)

Para encontrar as equações das retas que passam por um ponto dado \( P(x_0, y_0) \) e são tangentes à parábola descrita pela equação \( y = ax^2 + bx + c \), precisamos formular e resolver o sistema composto pela equação da parábola e pela equação do feixe de retas que passam por \( P \). Temos:

\[\begin{cases} y - y_0 = m(x - x_0) \\\\[0.5em] y = ax^2 + bx + c \end{cases} \]

Para impor a condição de tangência, precisamos igualar a zero o discriminante \( \Delta \) da equação obtida a partir do sistema. Em seguida, resolvemos em relação a \( m \) e substituímos os valores resultantes na equação do feixe de retas.

## Exemplo

Determine as equações de quaisquer retas que passam por \( P(3, -6) \) e são tangentes à parábola descrita pela equação \( y = x^2 - 4 \).


A equação geral do feixe de retas é:

\[y - y_0 = m(x - x_0)\]

Substituindo os valores \( x_0 = 3 \) e \( y_0 = -6 \) do ponto \( P(3, -6) \), obtemos:

\[y + 6 = m(x - 3)\]


O sistema se torna:

\[\begin{cases} y = x^2 - 4 \\\\[0.5em] y + 6 = m(x - 3) \end{cases} \]

Obtemos: \[x^2 - 4 = m(x-3) - 6 \rightarrow x^2 -mx +3m -2 = 0 \]


Determinemos agora o valor de \( \Delta \), considerando que \( a = 1 \), \( b = -m \) e \( c = 3m - 2 \). Temos:

\[\Delta = m^2 -12m - 8\]


Aplicamos a condição de tangência igualando \( \Delta = 0 \) e resolvendo a equação do segundo grau.

\[m^2 -12m - 8 = 0 \rightarrow m_1, m_2 = \frac{12 \pm \sqrt{144+32}}{2}\]

Simplificando a expressão, obtemos:

\[m_1 = 6 - 2\sqrt{11}, \quad m_2 = 6 + 2\sqrt{11} \]


Substituindo esses valores na equação do feixe de retas, obtemos:

\[y = \left(6 - 2\sqrt{11}\right)\left(x - 3\right) -6 \] \[y = \left(6 + 2\sqrt{11}\right)\left(x - 3\right) - 6\]

Portanto, as equações das duas retas tangentes são dadas por:

\[\begin{align*} y &= \left(6 - 2\sqrt{11}\right)x + 6\sqrt{11} - 24 \\\\[0.5em] y &= \left(6 + 2\sqrt{11}\right)x - 6\sqrt{11} - 24 \end{align*} \]
