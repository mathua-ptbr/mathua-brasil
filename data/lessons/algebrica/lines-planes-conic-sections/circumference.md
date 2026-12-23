> Conteúdo adaptado de [Algebrica](https://algebrica.org/circumference/), CC BY-NC 4.0

## Introdução às cônicas

Ao introduzir a [parábola](<../parabola>), observamos que a interseção de um plano com um cone produz, uma vez projetada sobre o plano, uma entre quatro curvas possíveis: uma circunferência, uma parábola, uma [elipse](<../ellipse>) ou uma [hipérbole](<../hyperbola>). Essas quatro curvas são coletivamente conhecidas como cônicas e compartilham uma natureza algébrica comum que nos permite tratá-las dentro de um único quadro unificado. De um ponto de vista mais formal, uma cônica é uma curva algébrica de segundo grau no plano, definida como o conjunto de pontos \((x, y) \in \mathbb{R}^2\) cujas coordenadas satisfazem uma equação quadrática geral nas variáveis \(x\) e \(y\). Essa [equação](<../equations/>) assume a seguinte forma:

\[f(x, y) = a_{11}x^2 + 2a_{12}xy + a_{22}y^2 + 2a_{13}x + 2a_{23}y + a_{33} = 0 \]

  * Os coeficientes \(a_{ij}\) são números reais.
  * O fator 2 que aparece na frente dos termos mistos e lineares é uma escolha convencional que simplifica a representação matricial da cônica.


Para que a equação descreva uma curva quadrática, pelo menos um entre \(a_{11}\), \(a_{12}\) e \(a_{22}\) deve ser diferente de zero; caso contrário, a expressão se reduz a uma [equação linear](<../linear-equations/>) e o lugar geométrico degenera em uma reta.


O tipo específico de cônica obtido depende dos valores relativos desses coeficientes e, em particular, do sinal do [discriminante](<../quadratic-formula/>) associado à parte quadrática. A circunferência corresponde ao caso mais simples e mais simétrico, no qual os coeficientes de \(x^2\) e \(y^2\) são iguais e o termo misto \(a_{12}xy\) se anula.

![](/diagrams/algebrica/conic-circle-1.png)

De um ponto de vista geométrico, essa simetria algébrica reflete a maneira como o plano intersecta o cone. Quando o plano de corte é perpendicular ao eixo do cone, a seção resultante é uma circunferência, cujos pontos são todos equidistantes do próprio eixo. Qualquer desvio dessa perpendicularidade quebra a simetria entre os dois coeficientes quadráticos e produz uma das outras seções cônicas.

## O que é uma circunferência

Dado um ponto \(C\) no plano, chamado de centro, a circunferência é definida como o conjunto de todos os pontos do plano que são equidistantes de \(C\). Considere uma circunferência \(\Gamma\) com centro \(C\) e raio \(r\). Para todo ponto \(P\) pertencente a \(\Gamma\), vale a seguinte relação:

\[d(P, C) = r \qquad r \in \mathbb{R} \quad \ r > 0 \]

![](/diagrams/algebrica/circumference-5.png)

Seja \(C = (x_0, y_0)\) as coordenadas do centro e \(P = (x, y)\) um ponto genérico da circunferência. Usando a fórmula da distância entre dois pontos no plano, a condição \(d(P,C) = r\) torna-se:

\[\sqrt{(x - x_0)^2 + (y - y_0)^2} = r \]

Como ambos os lados são não negativos, elevar ao quadrado não introduz soluções espúrias e obtemos a forma padrão da equação de uma circunferência:

\[(x - x_0)^2 + (y - y_0)^2 = r^2 \]

Expandindo os quadrados dos dois binômios, obtemos:

\[x^2 - 2x\,x_0 + x_0^2 + y^2 - 2y\,y_0 + y_0^2 = r^2 \]

Agora movemos todos os termos para o lado esquerdo e introduzimos as seguintes substituições:

\[\begin{aligned} a &= -2x_0 \\\\[6pt] b &= -2y_0 \\\\[6pt] c &= x_0^2 + y_0^2 - r^2 \end{aligned} \]

Com essa escolha de coeficientes, a equação assume a forma compacta conhecida como forma geral da equação de uma circunferência:

\[x^2 + y^2 + ax + by + c = 0 \]

## Centro e raio a partir da forma geral

A forma geral \(x^2 + y^2 + ax + by + c = 0\) é algebricamente compacta, mas não expõe as grandezas geométricas da circunferência de maneira tão transparente quanto a forma padrão. Dados os coeficientes \(a\), \(b\) e \(c\), é natural perguntar se o centro e o raio podem ser recuperados diretamente a partir deles e sob quais condições a equação realmente descreve uma circunferência. Comparando a forma geral com as expressões dos coeficientes obtidas anteriormente:

\[\begin{aligned} a &= -2x_0 \\\\[6pt] b &= -2y_0 \\\\[6pt] c &= x_0^2 + y_0^2 - r^2 \end{aligned} \]

As duas primeiras relações fornecem imediatamente as coordenadas do centro:

\[x_0 = -\frac{a}{2} \qquad y_0 = -\frac{b}{2} \]

Substituindo esses valores na terceira relação e resolvendo para \(r^2\), encontramos:

\[r^2 = \frac{a^2}{4} + \frac{b^2}{4} - c \]

Como \(r\) é um comprimento, deve ser um número real não negativo e, portanto, o lado direito da equação anterior não pode ser negativo. Para tornar a discussão mais compacta, denotemos por \(\rho\) a quantidade do lado direito:

\[\rho = \frac{a^2}{4} + \frac{b^2}{4} - c \]

A natureza do lugar geométrico descrito pela equação \(x^2 + y^2 + ax + by + c = 0\) depende inteiramente do sinal de \(\rho\), e surgem três situações distintas.

  * Quando \(\rho > 0\), a equação representa uma circunferência propriamente dita. Seu centro tem coordenadas \(\left(-a/2,\, -b/2\right)\) e seu raio é \(r = \sqrt{\rho}\). Este é o único caso em que a equação descreve uma curva real no plano.

  * Quando \(\rho = 0\), o raio se reduz a zero e a equação é satisfeita apenas pelo ponto \(\left(-a/2,\, -b/2\right)\). O lugar geométrico degenera em um único ponto, às vezes chamado de circunferência degenerada de raio zero.

  * Quando \(\rho < 0\), nenhum par real \((x, y)\) pode satisfazer a equação, pois a soma de dois quadrados nunca pode ser igual a uma quantidade negativa. O lugar geométrico é, portanto, vazio: a equação ainda tem forma algébrica de segundo grau, mas não representa nenhuma curva real no plano.


A condição \(\rho > 0\) é, assim, a condição de existência de uma circunferência real expressa na forma geral. Sempre que ela é satisfeita, a equação \(x^2 + y^2 + ax + by + c = 0\) pode ser convertida de volta à forma padrão completando o quadrado, e o centro e o raio podem ser lidos diretamente das fórmulas acima.

## Círculo e circunferência

Os termos círculo e circunferência são frequentemente usados de forma intercambiável, mas se referem a dois objetos distintos. Os pontos a seguir resumem a terminologia e as fórmulas associadas a cada um deles.

  * A circunferência é a curva formada por todos os pontos do plano equidistantes de um ponto fixo chamado centro. É um objeto unidimensional, uma curva fechada sem interior.
  * O círculo é a região do plano delimitada por uma circunferência, incluindo todos os pontos em seu interior. É um objeto bidimensional, uma superfície.
  * O comprimento de uma circunferência de raio \(r\) é dado pela fórmula \(L = 2\pi r\). A constante \(\pi\) expressa a razão fixa entre o comprimento de qualquer circunferência e seu diâmetro, uma razão que não depende do tamanho da própria circunferência.
  * A área de um círculo de raio \(r\) é dada pela fórmula \(A = \pi r^2\). Seria incorreto referir-se à área de uma circunferência, pois a circunferência é uma curva e, como tal, não tem área.


## Raio, corda, diâmetro e círculo

Uma vez definida a circunferência, é útil introduzir os elementos geométricos básicos associados a ela: o raio, a corda, o diâmetro e o próprio círculo. Esses elementos aparecem no estudo das cônicas e em aplicações trigonométricas, e cada um deles identifica uma relação específica entre pontos, segmentos e regiões do plano.

![](/diagrams/algebrica/circumference-2.png)

  * Um raio é qualquer segmento de [reta](<../lines>) que conecta o centro da circunferência a um ponto da própria circunferência.
  * Uma corda é qualquer segmento cujas extremidades estão ambas sobre a circunferência.
  * Um diâmetro é qualquer corda que passa pelo centro da circunferência; é, portanto, a corda mais longa possível, e seu comprimento é exatamente o dobro do raio.
  * Um círculo é o conjunto que contém todos os pontos da circunferência juntamente com todos os pontos em seu interior.


Entre esses elementos, a corda desempenha um papel particularmente importante, pois seu comprimento pode ser expresso diretamente em termos do raio e do ângulo que ela subtende no centro. Se \(\theta\) denota o ângulo central subtendido pela corda, medido em radianos, o comprimento \(c\) da corda é dado pela seguinte fórmula, que envolve a [função seno](<../sine-function/>):

\[c = 2r \cdot \sin\\!\left(\frac{\theta}{2}\right) \]

![](/diagrams/algebrica/circumference-10.png)

A fórmula tem uma interpretação geométrica: a corda, juntamente com os dois raios que unem suas extremidades ao centro, forma um triângulo isósceles cujo ângulo do vértice é \(\theta\), e a expressão \(2r\sin(\theta/2)\) é precisamente o comprimento da base desse triângulo.

## Arcos e setores circulares

Um arco é uma porção de uma circunferência delimitada por dois de seus pontos. As extremidades de uma corda dividem a circunferência em dois arcos, e dizemos que a corda subtende os dois arcos, ou equivalentemente que cada arco é subtendido pela corda.

![](/diagrams/algebrica/circumference-3-1.png)

Se \(\theta\) denota o ângulo central correspondente ao arco, medido em radianos, e \(r\) o raio da circunferência, o comprimento do arco é dado pela fórmula:

\[\text{Comprimento do arco} = r \cdot \theta \]


Um setor circular é a porção de um círculo compreendida entre um arco e os dois raios que conectam o centro às extremidades do arco. Usando a mesma notação acima, a área \(A\) de um setor circular é dada pela fórmula:

\[A = \frac{1}{2} r^2 \theta \]

![](/diagrams/algebrica/circumference-6.png)

Os arcos representam porções mensuráveis de uma circunferência e estão diretamente ligados aos ângulos centrais. Os setores, definidos por um arco e dois raios, permitem calcular áreas e relacionar medidas angulares a distâncias lineares. Esses conceitos são essenciais para deduzir fórmulas de comprimento de arco e resolver problemas de trigonometria.

## Exemplo 1

Considere a circunferência centrada na origem com raio \(r = 1\). Substituindo \(x_0 = 0\), \(y_0 = 0\) e \(r = 1\) na forma padrão \((x - x_0)^2 + (y - y_0)^2 = r^2\), obtemos:

\[x^2 + y^2 = 1 \]

Para expressar a mesma circunferência na forma geral, comparamos essa equação com:

\[x^2 + y^2 + ax + by + c = 0 \]

Por inspeção direta, os coeficientes são:

\[a = 0 \qquad b = 0 \qquad c = -1 \]

A equação da circunferência unitária na forma geral é, portanto:

\[x^2 + y^2 - 1 = 0 \]

Este é o exemplo não trivial mais simples da forma geral, e coincide com a equação do [círculo unitário](<../unit-circle>), uma configuração de referência amplamente usada em trigonometria para definir o seno e o cosseno de um ângulo.

## Circunferências e retas

A posição de uma reta em relação a uma circunferência depende da distância entre a reta e o centro. Uma [reta](<../lines/>) pode ser classificada como secante, tangente ou externa à circunferência e, denotando por \(D\) a distância do centro à reta e por \(r\) o raio, os três casos são mutuamente exclusivos e cobrem todas as possibilidades.

![](/diagrams/algebrica/circumference-4.png)

  * Uma reta é secante quando intersecta a circunferência em dois pontos distintos, e isso acontece quando \(D < r\).
  * Uma reta é tangente quando toca a circunferência em exatamente um ponto, e isso acontece quando \(D = r\).
  * Uma reta é externa quando não encontra a circunferência em nenhum ponto, e isso acontece quando \(D > r\).


Essa classificação geométrica admite uma contrapartida puramente algébrica. Os pontos de interseção entre uma reta e uma circunferência são as soluções do sistema formado por suas equações:

\[\begin{cases} x^2 + y^2 + ax + by + c = 0 \\\\[6pt] y = mx + q \end{cases} \]

Substituindo a expressão de \(y\) da segunda equação na primeira, chega-se a uma equação do 2º grau na incógnita \(x\), cujo número de soluções reais coincide com o número de pontos de interseção. Denotando por \(\Delta\) o discriminante dessa equação do 2º grau, os três casos discutidos acima correspondem, respectivamente, a \(\Delta > 0\), \(\Delta = 0\) e \(\Delta < 0\).

  * Quando \(\Delta > 0\), a equação do 2º grau admite duas soluções reais e distintas, e a reta é secante à circunferência.
  * Quando \(\Delta = 0\), a equação do 2º grau admite uma única solução real, contada com multiplicidade dois, e a reta é tangente à circunferência.
  * Quando \(\Delta < 0\), a equação do 2º grau não tem soluções reais, e a reta é externa à circunferência.


## Exemplo 2

Considere a circunferência de equação \(x^2 + y^2 - 2x - 2y - 3 = 0\) e a reta de equação \(y = -x + 3\). Queremos determinar se a reta é secante, tangente ou externa à circunferência e, nos dois primeiros casos, encontrar as coordenadas dos pontos de interseção.

Os pontos de interseção são as soluções do sistema formado pelas duas equações:

\[\begin{cases} x^2 + y^2 - 2x - 2y - 3 = 0 \\\\[6pt] y = -x + 3 \end{cases} \]

Para simplificar os cálculos e revelar o conteúdo geométrico da primeira equação, reescrevemo-la usando o método de [completar o quadrado](<completing-the-square/>), que transforma cada expressão quadrática em \(x\) e \(y\) em um quadrado perfeito mais uma constante:

\[(x - 1)^2 - 1 + (y - 1)^2 - 1 - 3 = 0 \]

> O método de completar o quadrado reescreve uma expressão quadrática em uma forma mais estruturada e manejável, facilitando sua análise e resolução. O objetivo é transformar um [polinômio](<../polynomials>) ou equação quadrática em uma forma equivalente na qual um [trinômio](<../trinomials>) quadrado perfeito apareça isolado em um dos lados da equação.


Movendo as constantes para o lado direito, o sistema torna-se:

\[\begin{cases} (x - 1)^2 + (y - 1)^2 = 5 \\\\[6pt] y = -x + 3 \end{cases} \]

A primeira equação agora revela que a curva dada é uma circunferência com centro \((1, 1)\) e raio \(r = \sqrt{5}\). Substituindo a expressão de \(y\) da segunda equação na primeira, obtemos:

\[(x - 1)^2 + (-x + 2)^2 = 5 \]

Expandindo ambos os quadrados:

\[x^2 - 2x + 1 + x^2 - 4x + 4 = 5 \]

Combinando termos semelhantes e movendo todos os termos para o lado esquerdo, a equação se reduz a:

\[2x^2 - 6x = 0 \]

Colocando \(2x\) em evidência, obtemos a [equação do 2º grau](<../quadratic-equation>) equivalente:

\[2x(x - 3) = 0 \]

Essa equação admite duas soluções reais distintas:

\[x = 0 \qquad \text{ou} \qquad x = 3 \]

Os valores correspondentes de \(y\) são obtidos substituindo na equação da reta \(y = -x + 3\). Para \(x = 0\) obtemos \(y = 3\), e para \(x = 3\) obtemos \(y = 0\).

Portanto, os pontos de interseção são:

\[P_1 = (0,\ 3) \quad \text{e} \quad P_2 = (3,\ 0) \]

Como há duas soluções distintas, a reta é secante ao círculo.

Conceito

A estrutura do verbete é mostrada no mapa conceitual, em que cada ramo representa um componente central e os subnós destacam as noções específicas discutidas.

Fácil

1

Requer

1

Habilita

Os seguintes conceitos, [Equações do 2º Grau](https://algebrica.org/quadratic-equations/), são exigidos como pré-requisitos para este verbete.
