> Conteúdo adaptado de [Algebrica](https://algebrica.org/derivatives/), CC BY-NC 4.0

## Introdução às derivadas

Considere uma função \( y = f(x) \) definida em um intervalo \( [a,b] \). A derivada de \( f \) em um ponto \( c \in (a,b) \), denotada por \( f'(c) \), é definida, se o limite existir e for finito, como o limite do [quociente de diferenças](<../difference-quotient/>) quando \( h \to 0 \):

\[f'(c) = \lim_{h \to 0} \frac{f(c+h) - f(c)}{h} \]

Se esse limite existir para todo \( x \) em um intervalo, então a derivada define uma nova função \( f'(x) \), chamada de derivada de \( f \). O valor \( f'(x) \) representa o coeficiente angular da reta tangente ao gráfico de \( f \) no ponto \( x \).


Quando \( h \to 0 \), o ponto \( B \) se aproxima do ponto \( A \), e a [reta](<../lines/>) \( AB \) se torna a reta tangente à curva no ponto \( A \). O coeficiente angular da reta tangente em \( A \) é chamado de derivada da função no ponto \( c \).

![](/diagrams/algebrica/derivatives-1.png)

Com referência à tangente no ponto \(A\) da função \( y = mx + q \), a derivada \( f'(x) \) representa o valor do coeficiente angular \( m \).


Uma função é diferenciável em um ponto \(c\) se a derivada \(f' \left(c \right)\) existe. Se uma função é diferenciável:

  * A função está definida em uma vizinhança do ponto \(c\).
  * O limite do [quociente de diferenças](<../difference-quotient>), em relação a \(c\), existe e é finito quando \( h \to 0 \).
  * Os limites laterais à direita e à esquerda do quociente de diferenças existem e são iguais.


A operação inversa da diferenciação é a [integração](<../indefinite-integrals/>). Essa conexão profunda entre derivadas e integrais é formalizada pelo [Teorema Fundamental do Cálculo](<../fundamental-theorem-of-calculus/>), que estabelece que a diferenciação e a integração são processos inversos.

##### As derivadas desempenham um papel fundamental também na física. Um exemplo clássico é a [velocidade](<../velocity>), que é definida como a derivada da posição em relação ao tempo. Esse conceito simples forma a base para a compreensão do movimento e da mudança no mundo físico.

Se uma função \( f(x) \) é diferenciável em um ponto \( c \), então a função também é [contínua](<../continuous-functions/>) nesse ponto. No entanto, nem todas as funções que são contínuas em um ponto \( c \) são diferenciáveis. Em outras palavras, as funções diferenciáveis formam um subconjunto das funções contínuas.

## Exemplo 1

Vamos calcular a derivada da função \( f(x) = 2x^2-3x \) em \( c = 2 \) usando a definição de derivada.

\[f'(2) = \lim_{h \to 0} \frac{f(2+h) - f(2)}{h} \]


Vamos calcular o valor de \( f(2+h) \):

\[\begin{aligned} f(2+h) &= 2(2+h)^2 - 3(2+h) \\\\[0.5em] &= 2(4 + 4h + h^2)-3(2 + h) \\\\[0.5em] &= 8 + 8h + 2h^2-6-3h \\\\[0.5em] &= 2 + 5h + 2h^2 \end{aligned} \]


Agora, calcule o valor de \( f(2) \):

\[f(2) = 2(2^2)-3(2) = 8-6 = 2 \]


Em seguida, calcule a diferença \( f(2+h)-f(2) \):

\[f(2+h)-f(2) = (2 + 5h + 2h^2)-2 = 5h + 2h^2 \]

Agora, calcule o quociente de diferenças:

\[\frac{f(2+h)-f(2)}{h} = \frac{5h + 2h^2}{h} = 5 + 2h \]


Por fim, calcule o limite:

\[\lim_{h \to 0} (5 + 2h) = 5\]

Assim, a derivada de \( f(x) = 2x^2 - 3x \) em \( c = 2 \) é: \[f'(2) = 5 \]

## Derivadas à direita e à esquerda

Como a derivada é o limite do quociente de diferenças, assim como no caso dos limites, é possível definir as **derivadas à direita** e **à esquerda** de uma função \(y=f(x)\).

A derivada à direita é: \[f_{+}^{\prime} \left(c \right) = \lim_{h \to 0^+} \frac{f(c+h)-f \left(c \right)}{h} \]

A derivada à esquerda é: \[f_{-}^{\prime} \left(c \right) = \lim_{h \to 0^-} \frac{f(c+h)-f \left(c \right)}{h} \]

Uma função é diferenciável em um ponto \(c\) se a derivada à direita e a derivada à esquerda no ponto existem e são iguais entre si. De modo mais geral, uma função \( y = f(x) \) é diferenciável em um intervalo \([A, B]\) se for diferenciável em todos os pontos interiores do intervalo e se a derivada à direita no ponto \(A\) e a derivada à esquerda no ponto \(B\) existem e são finitas.

## Derivadas fundamentais

  * \[f(x) = c \quad f'(x) = 0 \]

  * \[f(x) = x \quad f'(x) = 1 \]

  * \[f(x) = x^a \quad a \in \mathbb{R}, x > 0 \quad f'(x) = ax^{a-1} \]

  * \[f(x) = \sqrt{x} \quad x > 0 \quad f'(x) = \frac{1}{2\sqrt{x}} \]

  * \[f(x) = a^x \quad f'(x) = a^x \ln(a) \]

  * \[f(x) = \log_a(x) \quad f'(x) = \frac{1}{x \log(a)} \]

  * \[f(x) = \ln(x) \quad f'(x) = \frac{1}{x} \]

  * \[f(x) = e^x \quad f'(x) = e^x \]

  * \[f(x) = \sin(x) \quad f'(x) = \cos(x) \]

  * \[f(x) = \cos(x) \quad f'(x) = -\sin(x) \]

  * \[f(x) = \tan(x) \quad f'(x) = 1 + \tan^2(x) \]

  * \[f(x) = \cot(x) \quad f'(x) = -(1 + \cot^2(x)) \]

  * \[f(x) = \arcsin(x) \quad f'(x) = \frac{1}{\sqrt{1 - x^2}} \]

  * \[f(x) = \arccos(x) \quad f'(x) = \frac{-1}{\sqrt{1 - x^2}} \]

  * \[f(x) = \arctan(x) \quad f'(x) = \frac{1}{1 + x^2} \]

  * \[f(x) = \text{arccot}(x) \quad f'(x) = \frac{-1}{1 + x^2} \]


##### \( f(x) = c \); Derivada: \( f'(x) = 0 \), como a reta \( y = c \) é paralela ao eixo x, seu coeficiente angular \( m \) é igual a 0.

##### \( f(x) = x \); Derivada: \( f'(x) = 1 \). A função \( y = x \) é a bissetriz do primeiro e do terceiro quadrantes, e seu coeficiente angular \( m \) é igual a 1.

##### \( f(x) = x^a \), \( a \in \mathbb{R}, x > 0 \); Derivada: \( f'(x) = ax^{a-1} \)

## Operações com derivadas

A derivada do produto de uma constante \( c \) por uma função diferenciável \( f(x) \) é igual ao produto da constante pela derivada da função. Isso é expresso como:

\[D[c \cdot f(x)] = c \cdot f'(x) \]

Por exemplo, se \( c = 3 \) e \( f(x) = x^2 \), então:

\[D[3 \cdot x^2] = 3 \cdot f'[x^2] = 3 \cdot 2x = 6x \]


A derivada da soma de duas funções \( f(x) \) e \( g(x) \) é igual à soma de suas derivadas. Isso é expresso como:

\[D[f(x) + g(x)] = f'(x) + g'(x) \]

Por exemplo, se \( f(x) = x^2 \) e \( g(x) = 3x \), então:

\[D[x^2 + 3x] = f'(x^2) + g'(3x) = 2x + 3 \]


A derivada do produto de duas funções \( f(x) \) e \( g(x) \) é dada pela regra do produto. Isso é expresso como:

\[D[f(x) \cdot g(x)] = f'(x) \cdot g(x) + f(x) \cdot g'(x) \]

Por exemplo, se \( f(x) = x^2 \) e \( g(x) = 3x \), então:

\[\begin{aligned} D[x^2 \cdot 3x] &= f'(x^2) \cdot g(3x) + f(x^2) \cdot g'(3x)\\\\[0.5em] & = 2x \cdot 3x + x^2 \cdot 3 \\\\[0.5em] & = 6x^2 + 3x^2 = 9x^2\\\ \end{aligned} \]


A derivada do quociente de duas funções \( f(x) \) e \( g(x) \), em que \( g(x) \neq 0 \), é dada pela regra do quociente. Isso é expresso como:

\[D\left[\frac{f(x)}{g(x)}\right] = \frac{f'(x) \cdot g(x)-f(x) \cdot g'(x)}{g^2(x)} \]

Por exemplo, se \( f(x) = x^2 \) e \( g(x) = 3x + 1 \), então:

\[\begin{aligned} D\left[\frac{x^2}{3x + 1}\right] &= \frac{2x \cdot (3x + 1)-x^2 \cdot 3}{(3x + 1)^2}\\\\[0.5em] &= \frac{6x^2 + 2x-3x^2}{(3x + 1)^2} \\\\[0.5em] &= \frac{3x^2 + 2x}{(3x + 1)^2}\\\\[0.5em] \end{aligned} \]


A derivada do inverso de uma função \( f(x) \), em que \( f(x) \neq 0 \), é dada por:

\[D\left[\frac{1}{f(x)}\right] = -\frac{f'(x)}{f^2(x)} \]

Por exemplo, se \( f(x) = 3x + 1 \), então:

\[D\left[\frac{1}{3x + 1}\right] = -\frac{3}{(3x + 1)^2} \]


Ao diferenciar uma composição de duas funções, essas regras não são suficientes. Nesse caso, é necessário aplicar a [derivada de uma função composta](<../the-derivative-of-a-composite-function/>), também conhecida como regra da cadeia.

## Derivadas de ordem superior

Em geral, as derivadas que discutimos até agora são as derivadas primeiras de uma função \( y = f(x) \). O processo de diferenciação pode ser iterado para calcular as derivadas de ordem superior de uma derivada primeira, como a derivada segunda e a derivada terceira.

Por exemplo, seja a função \( y = f(x) = 3x^3 - 2x^2 + 1 \).

  * A derivada primeira da função é: \[f'(x) = 9x^2 - 4x \]

  * A derivada segunda é: \[f''(x) = 18x - 4 \]

  * A derivada terceira \[f^{\prime \prime \prime}(x) = 18 \]


As derivadas primeira e segunda desempenham um papel fundamental na análise do comportamento local das funções, particularmente na identificação de [pontos de mínimo e máximo](<../maximum-minimum-and-inflection-points/>), bem como de pontos de inflexão.

## Teoremas fundamentais do cálculo diferencial

As derivadas também estão na base de alguns dos teoremas mais importantes do cálculo diferencial.

  * O [Teorema de Weierstrass](<../weierstrass-theorem/>) garante que uma função contínua em um intervalo fechado e limitado atinge tanto seu valor máximo quanto seu valor mínimo.
  * O [Teorema de Fermat](<../fermats-theorem/>) estabelece uma condição necessária para extremos locais.
  * O [Teorema de Rolle](<../rolles-theorem/>) e o [Teorema de Lagrange](<../lagranges-theorem/>), também conhecido como Teorema do Valor Médio, descrevem propriedades fundamentais de funções diferenciáveis em um intervalo fechado.
  * Generalizações adicionais são fornecidas pelo [Teorema de Cauchy](<../cauchy-theorem//>) e pela [Regra de L'Hôpital](<../hopital-rule//>), que estende o uso das derivadas à avaliação de [formas indeterminadas](<../indeterminate-forms/>) de limites.


## Equação da reta tangente

O coeficiente angular da reta tangente ao gráfico de uma função \( f(x) \) em um ponto \( x_0 \) é dado pela derivada \( f'(x_0) \). Esse valor representa a taxa de variação instantânea da função nesse ponto e coincide com o limite dos coeficientes angulares das retas secantes que se aproximam de \( x_0 \).

Mais precisamente, se considerarmos um segundo ponto \( x_0 + h \), o coeficiente angular da reta secante que passa pelos pontos \( (x_0, f(x_0)) \) e \( (x_0 + h, f(x_0 + h)) \) é:

\[\frac{f(x_0 + h) - f(x_0)}{h} \]

Se o limite dessa expressão existir quando \( h \to 0 \), a função é diferenciável em \( x_0 \), e esse limite é igual a \( f'(x_0) \). A reta tangente é, portanto, entendida como a posição limite das retas secantes.

Se a derivada existe e é finita, a reta tangente não é vertical. Nesse caso, sua equação pode ser escrita na forma ponto-inclinação. Como a reta passa pelo ponto \( (x_0, f(x_0)) \) e tem coeficiente angular \( f'(x_0) \), sua equação é:

\[y - f(x_0) = f'(x_0)(x - x_0) \]

Essa função linear fornece a melhor aproximação linear de \( f \) nas proximidades de \( x_0 \). De fato, para valores de \( x \) próximos de \( x_0 \), o incremento da função satisfaz:

\[f(x) \approx f(x_0) + f'(x_0)(x - x_0) \]

o que expressa a ideia de que, em escalas suficientemente pequenas, uma função diferenciável se comporta aproximadamente como sua reta tangente.

## Exemplo 2

Consideremos a [parábola](<../parabola>) definida pela equação \( y = 2x^2 + 3x \), e determinemos a reta tangente no ponto \( P(1, 5) \).


Primeiro, calculamos a derivada \( f'(x) \), e obtemos:

\[2x+3\]

Calculamos o coeficiente angular da reta tangente em \( x = 1 \):

\[f'(1) = 2(1) + 3 = 5 \]

Portanto, o coeficiente angular da reta tangente é \( m = 5 \). Temos:

\[y - f(1) = f{\prime}(1)(x - 1) \rightarrow y - 5 = 5(x - 1)\]

Completando os cálculos, obtemos a equação da reta tangente:

\[y = 5x \]

## Derivadas parciais

As derivadas são fundamentais no cálculo de várias variáveis. Quando uma função depende de múltiplas variáveis, a taxa de variação em relação a uma única variável, mantendo todas as outras variáveis constantes, é descrita pela derivada parcial:

\[\frac{\partial f}{\partial x_i}(x_0) \;=\; \lim_{h \to 0} \frac{f(x_1^0, \ldots, x_i^0 + h, \ldots, x_n^0) - f(x_0)}{h} \]

O [vetor](<../vectors/>) de todas as derivadas parciais forma o gradiente \( \nabla f \), que indica a direção de maior crescimento de \( f \). Para uma discussão abrangente, incluindo derivadas de ordem superior, o teorema de Schwarz, a matriz jacobiana e a regra da cadeia para funções de várias variáveis, consulte o verbete sobre [derivadas parciais](<../partial-derivatives>).

## Referências selecionadas

  * **MIT OpenCourseWare**. [Single Variable Calculus – Lecture Notes (Derivatives)](https://ocw.mit.edu/courses/18-01-single-variable-calculus-fall-2006/pages/lecture-notes/)

  * **University of British Columbia**. [Differentiation – Lecture Notes](https://www.math.ubc.ca/~feldman/m101/clp/clp_notes_100.pdf)

  * **University College London (UCL)**. [On Differentiation I](https://www.ucl.ac.uk/~uczlcfe/my%20website%20notes/_maths%20-%20diff%201%20-%2000%20-%20complete.pdf)

  * **Simon Fraser University**. [Calculus III – Partial Derivatives](https://www.sfu.ca/~vjungic/Calculus%203/Calculus3.pdf)

  * **Portland State University**. [Calculus Problems and Exercises](https://web.pdx.edu/~erdman/CALCULUS/CALCULUS_pdf.pdf)

  * **Northwestern University**. [Real Analysis – Lecture Notes](https://sites.math.northwestern.edu/scg479/courses/notes/lecture-notes-320-3.pdf)

  * **Penn State University**. [Calculus – Derivatives and Applications](https://www.math.psu.edu/lamy/misc/Calc_Notes.pdf)
