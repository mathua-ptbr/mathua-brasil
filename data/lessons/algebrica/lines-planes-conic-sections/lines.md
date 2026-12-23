> Conteúdo adaptado de [Algebrica](https://algebrica.org/lines/), CC BY-NC 4.0

## O que são retas

Uma reta é um objeto geométrico fundamental formado por infinitos pontos alinhados em um caminho perfeitamente reto. Ela não tem espessura, não tem extremidades e se estende indefinidamente em ambas as direções. Uma reta é completamente determinada por quaisquer dois de seus pontos e representa a conexão mais básica e invariável no espaço.


A **forma implícita** de uma reta é escrita como:

\[ax + by + c = 0\]

em que \(a\), \(b\) e \(c\) são números reais, e pelo menos um entre \(a\) ou \(b\) é diferente de zero. Essa equação é chamada de implícita porque ambas as variáveis aparecem no mesmo lado da equação, e a relação entre \(x\) e \(y\) não está isolada.

## Retas paralelas e perpendiculares

Uma reta é **paralela** ao eixo y quando é vertical e todos os seus pontos têm a mesma coordenada x. Esse tipo de reta não se desloca para a esquerda nem para a direita conforme se sobe ou se desce. Ela permanece perfeitamente vertical. Sua equação é:

\[x = k\]

![](/diagrams/algebrica/line-1.png)

Uma reta é paralela ao eixo x quando é horizontal e todos os seus pontos têm a mesma coordenada y. Esse tipo de reta não se desloca para cima nem para baixo conforme se vai para a esquerda ou para a direita. Ela permanece perfeitamente horizontal. Sua equação é:

\[y = k \]

![](/diagrams/algebrica/line-3.png)

##### Retas horizontais têm coeficiente angular zero e se estendem infinitamente em ambas as direções.

## Equação geral de uma reta

Em termos gerais, a **equação de uma reta** pode ser escrita na forma explícita como:

\[y = mx + q \]

![](/diagrams/algebrica/lines-4.png)

\(m\) é o coeficiente angular da reta e \(q\) é a interseção com o eixo y. A interseção com o eixo x de uma reta é o valor de x para o qual y = 0 (em outras palavras, é a raiz da equação da reta).


Um ponto pertence a uma reta se, e somente se, suas coordenadas satisfazem a equação da reta. Isso significa que, ao substituir os valores de x e y do ponto na equação, ambos os lados da equação permanecem iguais. Por exemplo, o ponto \((2, 5)\) pertence à reta \( y = 2x + 1 \) porque:

\[y = 2(2) + 1 = 5 \]

Assim, a equação é satisfeita e o ponto pertence à reta.


Duas retas \( r \) e \( s \) são **paralelas** se têm o mesmo coeficiente angular \( m_r = m_s \). Elas são **perpendiculares** se seus coeficientes angulares são inversos com sinal trocado \( m_r = -\dfrac{1}{m_s} \)

##### O coeficiente angular ( m ) é indefinido para retas paralelas ao eixo y e igual a 0 para retas paralelas ao eixo x.

Uma [equação linear](<../linear-equation>) em duas variáveis, escrita como \( y = mx + q \), expressa uma relação direta entre \( x \) e \( y \). Essa equação corresponde a uma reta no plano cartesiano, e sua estrutura determina a posição e a inclinação da reta.

## Distância de um ponto a uma reta

A distância de um ponto \( P(x_P, y_P) \) a uma reta \( r \) dada pela equação \(ax + by + c = 0 \) é o comprimento do segmento que liga o ponto \( P \) ao pé da perpendicular baixada de \( P \) sobre a reta.

![](/diagrams/algebrica/lines-6.png)

Essa distância é calculada pela fórmula:

\[d = \frac{\left| ax_P + by_P + c \right|}{\sqrt{a^2 + b^2}} \]

##### Essa expressão fornece a menor distância do ponto à reta, ou seja, a distância perpendicular, e não o comprimento de um segmento qualquer.

## Reta que passa por dois pontos

Considere a reta que passa por dois pontos \( P(x_P, y_P) \) e \( Q(x_Q, y_Q) \). Se \( x_P = x_Q \), a reta é paralela ao eixo y e sua equação é: \[x = x_P \]


Se \( x_P \ne x_Q \), a reta tem coeficiente angular \( m \) dado por: \[m = \frac{y_Q - y_P}{x_Q - x_P} \] Sua equação é:

\[y - y_P = m(x - x_P) \]

Isso também pode ser escrito na forma simétrica:

\[\frac{y - y_P}{y_Q - y_P} = \frac{x - x_P}{x_Q - x_P} \]

## Exemplo 1

Vamos encontrar a equação da reta que passa pelos pontos:

\[P(1, 2) \quad \text{e} \quad Q(3, 6) \]

Para começar, calculamos o coeficiente angular da reta. O coeficiente angular \( m \) é a razão entre a diferença dos valores de y e a diferença dos valores de x dos dois pontos:

\[m = \frac{y_Q - y_P}{x_Q - x_P} = \frac{6 - 2}{3 - 1} = \frac{4}{2} = 2 \]

Agora que sabemos que o coeficiente angular é 2, podemos escrever a equação da reta usando a forma ponto-inclinação. Escolhemos o ponto \( P(1, 2) \) e substituímos os valores na fórmula:

\[y - 2 = 2(x - 1) \]

Podemos deixar a equação nessa forma ou expandi-la para a forma reduzida:

\[y = 2x - 2 + 2 = 2x \]

Portanto, a reta que passa por \( P(1, 2) \) e \( Q(3, 6) \) tem equação:

\(y = 2x\)

## Interseção de duas retas

Se as retas são paralelas, elas nunca se intersectam, porque têm o mesmo coeficiente angular e nunca se cruzam. Duas retas que não são paralelas se intersectam em um único ponto. As coordenadas do **ponto de interseção** são as soluções do [sistema](<../systems-of-linear-equations/>) formado pelas equações das duas retas.

## Exemplo 2

Por exemplo, consideremos a seguinte reta na forma reduzida:

\[y = 2x + 1 \]

Agora tomemos outra reta com coeficiente angular diferente, de modo que não sejam paralelas e se intersectem: \[y = -x + 4 \]


Para encontrar o ponto de interseção, resolvemos o sistema formado pelas duas equações:

\[\begin{cases} y = 2x + 1 \\\\[0.5em] y = -x + 4 \end{cases} \]

Igualando os lados direitos entre si, obtemos:

\[\begin{align} &2x + 1 = -x + 4 \\\\[0.5em] &3x = 3 \\\\[0.5em] &x = 1 \end{align} \]


Substituindo \( x = 1 \) em uma das equações originais, encontramos:

\[y = 2(1) + 1 = 3 \]

![](/diagrams/algebrica/lines-5.png)

Assim, as duas retas se intersectam no ponto:

\((x=1, y=3)\)
