> Conteúdo adaptado de [Algebrica](https://algebrica.org/ellipse/), CC BY-NC 4.0

## Introdução às cônicas

Ao apresentar a [parábola](<../parabola>), vimos que, quando um plano intersecta um cone, a figura resultante, ao ser projetada sobre o plano, pode ser uma [circunferência](<../circumference>), uma parábola, uma elipse ou uma [hipérbole](<../hyperbola>). Essas curvas são coletivamente chamadas de cônicas. De forma mais formal, uma cônica é uma curva algébrica de segundo grau no plano. Ela é definida como o conjunto dos pontos \( (x, y) \in \mathbb{R}^2 \) que satisfazem uma equação quadrática geral nas variáveis \( x \) e \( y \):

\[f(x, y) = a_{11}x^2 + 2a_{12}xy + a_{22}y^2 + 2a_{13}x + 2a_{23}y + a_{33} = 0 \]

Aqui, os coeficientes \( a_{ij} \in \mathbb{R} \) e, para garantir que a curva seja realmente quadrática, exigimos que tanto \( a_{11} \) quanto \( a_{22} \) sejam diferentes de zero.

## O que é uma elipse

Dados dois pontos fixos no plano, \( F_1 \) e \( F_2 \), uma elipse é definida como o conjunto de todos os pontos \( P \) do plano tais que a soma das distâncias de \( P \) a cada foco é constante.

\[\overline{PF_1} + \overline{PF_2} = \text{constante} \]

![](/diagrams/algebrica/ellipse-1.png)

\( F_1 \) e \( F_2 \) são os focos da elipse. Supondo que o foco \( F_1 \) tenha coordenadas \( (-c, 0) \) e o foco \( F_2 \) tenha coordenadas \( (c, 0) \), a distância entre \( F_1 \) e \( F_2 \) é chamada de distância focal e é igual a \( 2c \). O ponto médio do segmento \( \overline{F_1F_2} \) é o centro da elipse.


Definimos o eixo maior e o eixo menor da elipse, respectivamente, como os diâmetros mais longo e mais curto que passam pelo seu centro. O eixo maior está na direção de máxima extensão da elipse e passa pelos dois focos. Seu comprimento total é \( 2a \), em que \( a \) é o semieixo maior. O eixo menor é perpendicular ao eixo maior e também passa pelo centro da elipse. Seu comprimento total é \( 2b \), em que \( b \) é o semieixo menor.


Escolhendo um ponto \( P = (a, 0) \), localizado na extremidade direita do eixo maior, consideramos o caso em que a elipse intersecta o eixo \( x \) em sua maior extensão horizontal. Nessa configuração, a distância do foco esquerdo \( F_1 = (-c, 0) \) ao ponto \( P \) é \(\overline{F_1P} = a + c\). De modo análogo, temos \(\overline{F_2P} = a + c\).

![](/diagrams/algebrica/ellipse-2.png)

A partir disso, concluímos que a soma constante das distâncias de qualquer ponto da elipse aos dois focos é:

\[\overline{F_1P} + \overline{F_2P} = (a + c) + (a - c) = 2a \]

Na forma padrão, uma elipse centrada na origem com eixo maior horizontal é descrita pela equação:

\[\frac{x^2}{a^2} + \frac{y^2}{b^2} = 1 \]

em que \( b^2 = a^2 - c^2 \), com \( b > 0 \) e \( a > b \), do que segue que:

\[c = \sqrt{a^2 - b^2} \]

## Por que a soma das distâncias aos focos é sempre constante em uma elipse?

Porque é isso que a define. Uma elipse é o conjunto de todos os pontos para os quais a soma das distâncias aos dois focos é exatamente \( 2a \). Qualquer ponto que não satisfaça essa condição está fora ou dentro da curva.

## Vértices

Uma elipse intersecta os eixos coordenados em quatro pontos principais, seus vértices. Os dois sobre o eixo maior representam a maior extensão horizontal.

![](/diagrams/algebrica/ellipse-3.png)

Os dois sobre o eixo menor definem a extensão vertical. Todos são simétricos em relação ao centro e capturam toda a extensão geométrica da elipse.

## Excentricidade

A razão entre a distância focal e o comprimento do eixo maior de uma elipse é chamada de excentricidade. Ela é denotada por \( e \) e satisfaz a condição:

\[0 \leq e < 1 \]

![](/diagrams/algebrica/ellipse-4.png)

Quanto mais próximo \( e \) estiver de 0, mais circular a elipse parece. À medida que \( e \) se aproxima de 1, a elipse se torna cada vez mais alongada. O valor da excentricidade \( e \) é dado por:

\[e = \frac{c}{a} = \frac{\sqrt{a^2 - b^2}}{a} \]

##### A excentricidade descreve o quanto uma elipse é “esticada”. Quando \( e = 0 \), a elipse é indistinguível de uma circunferência e seus focos coincidem no centro. À medida que \( e \) aumenta, os focos se afastam e a forma se alonga ao longo do eixo maior. O que importa não é o tamanho, mas a razão: a excentricidade é uma medida pura da forma.

## Exemplo

Vamos determinar a equação da elipse com focos \( F_1 = (1, 0) \) e \( F_2 = (-1, 0) \), tal que a soma das distâncias de qualquer ponto da elipse aos dois focos seja igual a 6.


Um ponto \( P(x, y) \) pertence à elipse se satisfizer a condição:

\[\sqrt{(x - 1)^2 + y^2} + \sqrt{(x + 1)^2 + y^2} = 6 \]

Cada raiz quadrada representa a distância euclidiana entre \( P(x, y) \) e um dos dois focos. Essa equação expressa a definição geométrica da elipse: o conjunto de todos os pontos do plano tais que a soma de suas distâncias aos dois focos é constante. Assim, determinar a equação da elipse exige apenas realizar os cálculos necessários. Temos:

\[\begin{align} &(x - 1)^2 + y^2 = 36 + (x + 1)^2 + y^2 - 12\sqrt{(x + 1)^2 + y^2}\\\\[0.5em] &x^2 - 2x + 1 + y^2 = 36 + x^2 +2x +1 +y^2 - 12\sqrt{(x + 1)^2 + y^2}\\\\[0.5em] &-4x -36 = - 12\sqrt{(x + 1)^2 + y^2}\\\\[0.5em] &x + 9 = 3\sqrt{(x + 1)^2 + y^2}\\\\[0.5em] \end{align} \]


Elevando ambos os lados da equação ao quadrado, obtemos:

\[\begin{align} &(x + 9)^2 = (3\sqrt{(x + 1)^2 + y^2})^2\\\\[0.5em] &x^2 + 18x +81 = 9x^2 +18x +9 + 9y^2\\\\[0.5em] &8x^2 + 9y^2 = 72\\\\[0.5em] \end{align} \]


Dividindo ambos os lados da equação por 72, obtemos:

\[\frac{8x^2}{72} + \frac{9y^2}{72} = 1 \]

Portanto, a equação da elipse que passa pelos pontos mencionados acima e tal que a soma das distâncias de qualquer ponto \( P \) da curva aos dois focos é igual a 6 é:

\[\frac{x^2}{9} + \frac{y^2}{8} = 1 \]

## Glossário

  * Elipse: o conjunto de todos os pontos de um plano em que a soma das distâncias a dois pontos fixos (focos) é constante.

  * Focos: os dois pontos fixos no plano usados para definir uma elipse.

  * Cônica: uma curva formada pela interseção de um plano e um cone; inclui circunferências, parábolas, elipses e hipérboles.

  * Eixo maior: o diâmetro mais longo de uma elipse, que passa pelos focos e pelo centro. Seu comprimento é \( 2a \).

  * Semieixo maior: metade do comprimento do eixo maior, denotado por \( a \).

  * Eixo menor: o diâmetro mais curto de uma elipse, perpendicular ao eixo maior e que passa pelo centro. Seu comprimento é \( 2b \).

  * Semieixo menor: metade do comprimento do eixo menor, denotado por \( b \).

  * Centro: o ponto médio do segmento que une os dois focos.

  * Distância focal: a distância entre os dois focos, igual a \( 2c \).

  * Vértices: os quatro pontos em que uma elipse intersecta os eixos coordenados.

  * Excentricidade \(e\): a razão entre a distância focal \( 2c \) e o comprimento do eixo maior \( 2a \), \( e = c/a \). É uma medida de quanto a elipse é alongada, com \( 0 \leq e < 1 \).
