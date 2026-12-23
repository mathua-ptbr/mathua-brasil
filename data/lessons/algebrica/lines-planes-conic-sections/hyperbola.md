> Conteúdo adaptado de [Algebrica](https://algebrica.org/hyperbola/), CC BY-NC 4.0

## Introdução às cônicas

Ao introduzir a [parábola](<../parabola>), vimos que, quando um plano intersecta um cone, a figura resultante, ao ser projetada sobre o plano, pode ser uma [circunferência](<../circumference>), uma [parábola](<../parabola>), uma [elipse](<../ellipse>) ou uma hipérbole. Essas curvas são coletivamente chamadas de cônicas. De forma mais formal, uma cônica é uma curva algébrica de segundo grau no plano. Ela é definida como o conjunto de pontos \( (x, y) \in \mathbb{R}^2 \) que satisfazem uma equação quadrática geral nas variáveis \( x \) e \( y \):

\[f(x, y) = a_{11}x^2 + 2a_{12}xy + a_{22}y^2 + 2a_{13}x + 2a_{23}y + a_{33} = 0 \]

Aqui, os coeficientes \( a_{ij} \in \mathbb{R} \) e, para garantir que a curva seja realmente quadrática, exigimos que tanto \( a_{11} \) quanto \( a_{22} \) sejam diferentes de zero.

## O que é uma hipérbole

Dados dois pontos fixos no plano, \( F_1 \) e \( F_2 \), uma hipérbole é definida como o conjunto de todos os pontos \( P \) tais que o [valor absoluto](<../absolute-value/>) da diferença entre as distâncias de \( P \) a cada foco é constante. Em outras palavras:

\[\left| PF_1 - PF_2 \right| = \text{constante} \]

![Gráfico padrão de uma hipérbole.](/diagrams/algebrica/hyperbola-1.png)

\(F_1\) e \(F_2\) são os focos da hipérbole. O ponto médio do segmento \( \overline{F_1F_2} \) é chamado de centro (que, na figura, coincide com a origem dos eixos cartesianos). O ponto médio do segmento \( \overline{F_1F_2} \) é chamado de centro.


Apenas o eixo x (também chamado de eixo focal ou transverso) intersecta a hipérbole em dois pontos reais: \( A(a, 0) \) e \( A'(-a, 0) \), conhecidos como vértices. O eixo y não intersecta a hipérbole e é chamado de eixo não transverso.

![Assíntotas de uma hipérbole.](/diagrams/algebrica/hyperbola-2.png)

As [assíntotas](<../asymptotes/>) de uma hipérbole são retas das quais a curva se aproxima, mas nunca intersecta. Elas representam as direções ao longo das quais os ramos da hipérbole se estendem infinitamente. No caso de uma hipérbole padrão centrada na origem, as assíntotas são dadas pelas equações:

\[y = \pm \frac{b}{a}x \]

À medida que \(|x|\) aumenta, \(|y|\) também aumenta, e a curva se aproxima infinitamente das assíntotas.


Quando \( P \) está sobre um dos dois vértices, por exemplo, \( (a, 0) \), a diferença entre as distâncias a \( F_1 \) e \( F_2 \) é exatamente \( 2a \), e esse valor permanece constante para todos os pontos da hipérbole. Portanto, temos:

\[\left| \overline{PF_1} - \overline{PF_2} \right| = 2a \]

Na forma padrão, uma hipérbole centrada na origem com eixo transverso horizontal é descrita pela equação:

\[\frac{x^2}{a^2} - \frac{y^2}{b^2} = 1 \]

onde \(b^2 = c^2 - a^2\), com \(b > 0\) e \(c > a\), do que se segue que:

\[c = \sqrt{a^2 + b^2} \]

## Por que a diferença das distâncias aos focos é sempre constante em uma hipérbole?

Porque é isso que a define. Uma hipérbole é o conjunto de todos os pontos para os quais a diferença absoluta das distâncias aos dois focos é exatamente \( 2a \). Qualquer ponto que não satisfaça essa condição está fora da curva e não pertence à hipérbole.

## Hipérbole equilátera

Se na equação canônica de uma hipérbole tivermos \( a = b \), a hipérbole é chamada de hipérbole equilátera. Essa condição faz com que as assíntotas sejam perpendiculares, formando ângulos retos. Quando os focos estão sobre o eixo \( x \), a equação da hipérbole equilátera torna-se:

\[\frac{x^2}{a^2} - \frac{y^2}{a^2} = 1 \quad \rightarrow \quad x^2 - y^2 = a^2 \]

![Gráfico de uma hipérbole equilátera.](/diagrams/algebrica/hyperbola-4.png)

##### No plano cartesiano, as bissetrizes dos quadrantes são as duas retas \( y = x \) e \( y = -x \), que dividem o espaço simetricamente em relação aos eixos.

## Excentricidade

Em uma hipérbole, a excentricidade é definida como a razão entre a distância focal \( c \) e o semieixo transverso \( a \). Esse valor caracteriza a abertura da hipérbole e é sempre maior que 1, ou seja, \( e > 1 \). Isto é:

\[e = \frac{c}{a} = \frac{\sqrt {a^2 + b^2}}{a} \]

![Excentricidade de uma hipérbole.
](/diagrams/algebrica/hyperbola-3.png)

##### A excentricidade descreve o quão aberta é uma hipérbole. Quando \( e = 1 \), os ramos da hipérbole são relativamente estreitos. À medida que \( e \) aumenta, os focos se afastam do centro e os ramos se abrem mais. A excentricidade não depende do tamanho da hipérbole, mas da razão entre distâncias: é uma medida pura de forma.

## Uma ponte entre a trigonometria circular e a hiperbólica

A hipérbole equilátera desempenha um papel central na trigonometria hiperbólica. Assim como o [seno e o cosseno](<../sine-and-cosine/>) circulares são definidos usando o círculo unitário, o [seno e o cosseno hiperbólicos](<../hyperbolic-sine-and-cosine/>) surgem da geometria da hipérbole: \[x^{2} - y^{2} = 1 \] Aqui, um setor hiperbólico determina um parâmetro \(x\), e o ponto \(P\) na hipérbole associado a esse setor tem coordenadas: \[P_{x} = \cosh(x) = \frac{e^{x} + e^{-x}}{2} \] \[P_{y} = \sinh(x) = \frac{e^{x} - e^{-x}}{2} \] Esse paralelo entre o círculo e a hipérbole deixa claro que cada curva dá origem ao seu próprio tipo de comportamento trigonométrico. As funções circulares familiares têm suas correspondentes hiperbólicas, e os dois contextos se encaixam de modo a evidenciar a ideia geométrica compartilhada por ambas as construções.
