> Conteúdo adaptado de [Algebrica](https://algebrica.org/partial-derivatives/), CC BY-NC 4.0

## Definição

As derivadas parciais generalizam o conceito de [derivada](<../derivatives>) para funções de várias variáveis reais. Para uma [função](<../functions/>) de uma única variável, a derivada quantifica a taxa de variação do valor da função ao longo da única direção disponível. No contexto de múltiplas variáveis, é necessário especificar a variável em relação à qual a taxa de variação é calculada, mantendo todas as outras variáveis constantes. Formalmente:

  * Seja \( f : A \subseteq \mathbb{R}^n \to \mathbb{R} \) uma função definida em um conjunto aberto \( A \).

  * Seja \( x_0 = (x_1^0, \ldots, x_n^0) \in A \) um ponto fixado.


A derivada parcial de \( f \) em relação à variável \( x_i \) em \( x_0 \) é definida como o seguinte limite:

\[\frac{\partial f}{\partial x_i}(x_0) \;=\; \lim_{h \to 0} \frac{f(x_1^0, \ldots, x_i^0 + h, \ldots, x_n^0) - f(x_0)}{h} \]

Essa definição se aplica sempre que o [limite](<../limits/>) existe e é finito. Nesses casos, diz-se que \( f \) é parcialmente diferenciável em relação a \( x_i \) em \( x_0 \).


A notação é análoga à da derivada ordinária:

\[f'(c) = \lim_{h \to 0} \frac{f(c+h) - f(c)}{h} \]

Para a derivada parcial, o símbolo \( \partial \) indica que apenas uma coordenada é variada. Notações alternativas comuns incluem \( \partial_{x_i} f(x_0) \) e \( f_{x_i}(x_0) \). Do ponto de vista computacional, calcular \( \partial f/\partial x_i \) envolve derivar \( f \) em relação a \( x_i \) usando as regras usuais do cálculo, tratando todas as outras variáveis como constantes.


Considere o contexto: \( f : A \subseteq \mathbb{R}^2 \to \mathbb{R} \), em que \( A \) é aberto e \( (x_0, y_0) \in A \). As duas derivadas parciais são definidas como:

\[\frac{\partial f}{\partial x}(x_0, y_0) = \lim_{h \to 0} \frac{f(x_0 + h, y_0) - f(x_0, y_0)}{h} \]

\[\frac{\partial f}{\partial y}(x_0, y_0) = \lim_{h \to 0} \frac{f(x_0, y_0 + h) - f(x_0, y_0)}{h} \]

Geometricamente, \( \frac{\partial f}{\partial x}(x_0, y_0) \) representa a inclinação da curva formada pela interseção do gráfico de \( f \) com o plano \( y = y_0 \), enquanto \( \frac{\partial f}{\partial y}(x_0, y_0) \) corresponde à inclinação da interseção com o plano \( x = x_0 \). Ao longo de cada uma dessas curvas, \( f \) torna-se uma função de uma única variável real.

![Derivadas parciais.](/diagrams/algebrica/partial-derivatives-1.png)

Por exemplo, considere a função de duas variáveis:

\[f(x, y) = x^3 y^2 - \sin(xy) \]

Tratando \( y \) e \( x \) como constantes, alternadamente, obtém-se:

\[\begin{align} \frac{\partial f}{\partial x} &= 3x^2 y^2 - y\cos(xy) \\\\[6pt] \frac{\partial f}{\partial y} &= 2x^3 y - x\cos(xy) \end{align} \]

###### A primeira expressão resulta da derivação de \( f \) em relação a \( x \), mantendo \( y \) constante. A segunda expressão é obtida derivando em relação a \( y \), mantendo \( x \) constante. Em ambos os casos, aplicam-se as regras usuais de derivação, como a regra da potência e a [regra da cadeia](<../the-derivative-of-a-composite-function/>), tal como no contexto de uma única variável.

## Exemplo 1

Para ilustrar o processo de derivação parcial, considere uma função de três variáveis em vez de duas. A inclusão de uma variável adicional não introduz complexidade conceitual e o procedimento permanece inalterado. Este exemplo esclarece como cada variável é tratada de forma independente, com as variáveis restantes consideradas constantes. Por exemplo, calculemos as derivadas parciais da seguinte função:

\[f(x, y, z) = e^{x^2 z} \ln(1 + y^2 z) \]

A derivação em relação a \( x \) é direta. Aqui, \( y \) e \( z \) são tratados como constantes, de modo que \( \ln(1 + y^2 z) \) é colocado em evidência, e a regra da cadeia é aplicada a \( e^{x^2 z} \) com a função interna \( x^2 z \):

\[\frac{\partial f}{\partial x} = 2xz\, e^{x^2 z} \ln(1 + y^2 z) \]

A derivada em relação a \( y \) segue uma estrutura semelhante, mas opera sobre o outro fator. Neste caso, \( e^{x^2 z} \) atua como o multiplicador constante, e a regra da cadeia é aplicada a \( \ln(1 + y^2 z) \) com a função interna \( 1 + y^2 z \):

\[\frac{\partial f}{\partial y} = \frac{2yz\, e^{x^2 z}}{1 + y^2 z} \]

A derivada em relação a \( z \) é a mais complexa dos três casos. Como nenhum dos fatores é constante em \( z \), a regra do produto deve ser aplicada. O termo exponencial \( e^{x^2 z} \) fornece \( x^2 e^{x^2 z} \) como sua derivada, enquanto \( \ln(1 + y^2 z) \) fornece \( \frac{y^2}{1 + y^2 z} \):

\[\frac{\partial f}{\partial z} = x^2 e^{x^2 z} \ln(1 + y^2 z) + \frac{y^2\, e^{x^2 z}}{1 + y^2 z} \]

## Derivadas parciais de ordem superior

Se as derivadas parciais são funções diferenciáveis em \( A \), elas podem ser derivadas novamente em relação a qualquer variável \( x_j \), resultando em derivadas parciais de segunda ordem. Para uma função de duas variáveis \( f(x, y) \), há quatro derivadas parciais de segunda ordem possíveis:

\[\frac{\partial^2 f}{\partial x^2} \qquad \frac{\partial^2 f}{\partial y^2} \qquad \frac{\partial^2 f}{\partial y \,\partial x} \qquad \frac{\partial^2 f}{\partial x \,\partial y} \]

As duas últimas são chamadas de derivadas parciais mistas. Elas diferem na sequência de derivação:

  * Em \( \dfrac{\partial^2 f}{\partial y \,\partial x} \), a derivação é realizada primeiro em relação a \( x \), seguida da derivação em relação a \( y \).

  * Em \( \dfrac{\partial^2 f}{\partial x \,\partial y} \), a ordem de derivação é invertida: a derivação é realizada primeiro em relação a \( y \), depois em relação a \( x \).


Considere a função \( f(x, y) = x^3 \sin(xy) \) para calcular todas as quatro derivadas parciais de segunda ordem. Comece determinando as derivadas parciais de primeira ordem:

\[\begin{align} \frac{\partial f}{\partial x} &= 3x^2 \sin(xy) + x^3 y \cos(xy) \\\\[6pt] \frac{\partial f}{\partial y} &= x^4 \cos(xy) \end{align} \]

As quatro derivadas de segunda ordem são obtidas derivando cada derivada de primeira ordem em relação à variável relevante. Derivar \( \frac{\partial f}{\partial x} \) em relação a \( x \) exige a aplicação da regra do produto duas vezes:

\[\begin{align} \frac{\partial^2 f}{\partial x^2} &= 6x \sin(xy) + 3x^2 y \cos(xy) + 3x^2 y \cos(xy) - x^3 y^2 \sin(xy) \\\\[6pt] &= 6x \sin(xy) + 6x^2 y \cos(xy) - x^3 y^2 \sin(xy) \end{align} \]

Derivar \( \frac{\partial f}{\partial y} \) em relação a \( y \) é mais direto devido à estrutura mais simples:

\[\frac{\partial^2 f}{\partial y^2} = -x^5 \sin(xy) \]

Para as derivadas mistas, derivar \( \frac{\partial f}{\partial x} \) em relação a \( y \) fornece:

\[\begin{align} \frac{\partial^2 f}{\partial y \,\partial x} &= 3x^2 \cdot x\cos(xy) + x^3 \cos(xy) - x^3 y \cdot x \sin(xy) \\\\[6pt] &= 4x^3 \cos(xy) - x^4 y \sin(xy) \end{align} \]

De modo semelhante, derivar \( \frac{\partial f}{\partial y} \) em relação a \( x \) fornece:

\[\frac{\partial^2 f}{\partial x \,\partial y} = 4x^3 \cos(xy) - x^4 y \sin(xy) \]

## Teorema de Schwarz

O teorema de Schwarz trata da questão de saber se a ordem de derivação afeta o cálculo das derivadas parciais mistas. Um resultado fundamental da análise estabelece que, sob condições de regularidade adequadas, a ordem não importa. Especificamente, o teorema de Schwarz afirma o seguinte.

Seja \( f : A \subseteq \mathbb{R}^2 \to \mathbb{R} \) uma função para a qual as derivadas parciais mistas existem em \( A \) e são [contínuas](<../continuous-functions/>) em um ponto \( (x_0, y_0) \in A \). Então essas derivadas mistas são iguais nesse ponto: \[\frac{\partial^2 f}{\partial y \,\partial x}(x_0, y_0) \;=\; \frac{\partial^2 f}{\partial x \,\partial y}(x_0, y_0) \]


A continuidade das derivadas parciais mistas é a hipótese essencial no teorema de Schwarz. Existem funções para as quais ambas as derivadas mistas existem, mas são [descontínuas](<../discontinuities-of-real-functions/>), resultando em valores diferentes em certos pontos. Um contraexemplo clássico é apresentado a seguir.

\[f(x,y) = \begin{cases} xy \,\dfrac{x^2 - y^2}{x^2 + y^2} & (x,y) \neq (0,0) \\\\[8pt] 0 & (x,y) = (0,0) \end{cases} \]

Ambas as derivadas parciais mistas existem na origem e podem ser calculadas diretamente a partir de suas definições. Para calcular \( \frac{\partial^2 f}{\partial y \,\partial x}(0,0) \), primeiro calcule

\[\begin{align} \frac{\partial f}{\partial x}(0,y) &= \lim_{h \to 0} \frac{f(h,y) - f(0,y)}{h} \\\\[8pt] &= \lim_{h \to 0} \frac{hy\,\dfrac{h^2 - y^2}{h^2 + y^2}}{h} \\\\[10pt] &= \lim_{h \to 0} y\,\frac{h^2 - y^2}{h^2 + y^2} \\\\[8pt] &= -y \end{align} \]

Em seguida, derivando em relação a \( y \) na origem:

\[\frac{\partial^2 f}{\partial y \,\partial x}(0,0) = \frac{\partial}{\partial y}(-y)\bigg|_{y=0} = -1 \]

Um cálculo semelhante na ordem inversa fornece:

\[\frac{\partial f}{\partial y}(x,0) = x \qquad \frac{\partial^2 f}{\partial x \,\partial y}(0,0) = \frac{\partial}{\partial x}(x)\bigg|_{x=0} = +1 \]

Portanto, as duas derivadas mistas assumem valores opostos na origem, confirmando que a conclusão do teorema de Schwarz não se verifica quando a hipótese de continuidade não é satisfeita:

\[\frac{\partial^2 f}{\partial y \,\partial x}(0,0) = -1 \neq +1 = \frac{\partial^2 f}{\partial x \,\partial y}(0,0) \]

## Gradiente

Se \( f : A \subseteq \mathbb{R}^n \to \mathbb{R} \) é parcialmente diferenciável em relação a cada variável em um ponto \( x_0 \in A \), a coleção de todas as derivadas parciais forma um [vetor](<../vectors/>) conhecido como gradiente de \( f \) em \( x_0 \). Esse gradiente é denotado por \( \nabla f(x_0) \) ou \( \operatorname{grad} f(x_0) \):

\[\nabla f(x_0) \;=\; \left( \frac{\partial f}{\partial x_1}(x_0),\; \frac{\partial f}{\partial x_2}(x_0),\; \ldots,\; \frac{\partial f}{\partial x_n}(x_0) \right) \in \mathbb{R}^n \]

O gradiente é fundamental na análise de várias variáveis, fornecendo a melhor aproximação linear para a variação de \( f \) nas proximidades de \( x_0 \), e sua direção indica a direção de subida mais íngreme. O significado preciso dessa aproximação linear é esclarecido na definição de diferenciabilidade a seguir.

###### Essa propriedade geométrica também é a base do gradiente descendente, o algoritmo iterativo de otimização amplamente utilizado em aprendizado de máquina para minimizar funções de perda, movendo-se na direção oposta à do gradiente.

## Diferenciabilidade e diferencial total

A existência de derivadas parciais em um ponto não garante, em geral, a diferenciabilidade. A diferenciabilidade é uma condição mais forte, que exige que a função admita uma aproximação linear no ponto dado. Uma função \( f : A \subseteq \mathbb{R}^n \to \mathbb{R} \) é diferenciável em \( x_0 \in A \) se existe uma aplicação linear \( L : \mathbb{R}^n \to \mathbb{R} \) tal que:

\[\lim_{h \to 0} \frac{f(x_0 + h) - f(x_0) - L(h)}{|h|} = 0 \]

A aplicação linear \( L \) é determinada de forma única e tem a forma:

\[L(h) = \nabla f(x_0) \cdot h \]

A diferenciabilidade implica que, em uma vizinhança de \( x_0 \), a função admite a seguinte expansão:

\[f(x_0 + h) = f(x_0) + \nabla f(x_0) \cdot h + o(|h|) \]

Nessa fórmula, \( o(|h|) \) denota um termo que tende a zero mais rapidamente que \( |h| \) quando \( h \to 0 \). A aplicação linear \( h \mapsto \nabla f(x_0) \cdot h \) é chamada de diferencial total de \( f \) em \( x_0 \).

## Matriz jacobiana

Considere uma função que assume valores vetoriais, especificamente \( f : A \subseteq \mathbb{R}^n \to \mathbb{R}^m \) com \( f = (f_1, \ldots, f_m) \). A derivada parcial de cada componente \( f_k \) em relação a cada variável \( x_j \) pode ser calculada. A matriz jacobiana de \( f \) em \( x_0 \) organiza essa informação e é definida como a [matriz](<../matrices/>) \( m \times n \):

\[J_{f}(x_0) \;=\; \begin{pmatrix} \dfrac{\partial f_1}{\partial x_1}(x_0) & \cdots & \dfrac{\partial f_1}{\partial x_n}(x_0) \\\\[10pt] \vdots & \ddots & \vdots \\\\[4pt] \dfrac{\partial f_m}{\partial x_1}(x_0) & \cdots & \dfrac{\partial f_m}{\partial x_n}(x_0) \end{pmatrix} \]

A \( k \)-ésima linha de \( J_{f}(x_0) \) corresponde ao gradiente \( \nabla f_k(x_0) \). Quando \( m = 1 \), a matriz jacobiana se reduz a um vetor linha, que é equivalente ao gradiente de \( f \).

## Derivadas direcionais

A derivada parcial em relação a \( x_i \) representa um caso particular do conceito mais amplo de derivada direcional, tomada na direção do \( i \)-ésimo vetor da base canônica \( e_i \). Para qualquer vetor unitário \( v \in \mathbb{R}^n \) com \( |v| = 1 \), a derivada direcional de \( f \) em \( x_0 \) na direção de \( v \) é definida como segue:

\[D_{v} f(x_0) \;=\; \lim_{t \to 0} \frac{f(x_0 + tv) - f(x_0)}{t} \]

Quando \( f \) é diferenciável em \( x_0 \), vale a seguinte fórmula:

\[D_{v} f(x_0) \;=\; \nabla f(x_0) \cdot v \;=\; \sum_{i=1}^n \frac{\partial f}{\partial x_i}(x_0)\, v_i \]

O ponto representa o produto interno euclidiano em \( \mathbb{R}^n \). Escolhendo \( v = e_i \), obtém-se \( \frac{\partial f}{\partial x_i}(x_0) \), o que está de acordo com a definição original da derivada parcial. Essa fórmula é válida apenas quando \( f \) é diferenciável em \( x_0 \), e não quando apenas as derivadas parciais existem.

## A regra da cadeia no cálculo de várias variáveis

A regra da cadeia para funções compostas é fundamental na análise de várias variáveis. Suponha que \( g : U \subseteq \mathbb{R}^k \to \mathbb{R}^n \) é diferenciável em \( t_0 \in U \), e \( f : A \subseteq \mathbb{R}^n \to \mathbb{R} \) é diferenciável em \( x_0 = g(t_0) \in A \). A função composta \( h = f \circ g \) é, então, diferenciável em \( t_0 \), e sua derivada parcial em relação a \( t_j \) é dada por.

\[\frac{\partial h}{\partial t_j}(t_0) \;=\; \sum_{i=1}^n \frac{\partial f}{\partial x_i}(x_0)\, \frac{\partial g_i}{\partial t_j}(t_0) \]

Em notação matricial, essa relação pode ser expressa como:

\[J_h(t_0) \;=\; J_f(x_0)\, J_g(t_0) \]

Essa fórmula representa o produto das matrizes jacobianas na ordem correta. No caso particular em que \( k = 1 \) e \( g(t) \) define uma curva, a fórmula se reduz à derivada usual de \( h(t) = f(g(t)) \):

\[\frac{d}{dt} f(g(t))\bigg|_{t=t_0} \;=\; \nabla f(g(t_0)) \cdot g'(t_0) \]

## Classes de regularidade

Diz-se que uma função \( f \) é de classe \( C^1 \) em um conjunto aberto \( A \), denotado \( f \in C^1(A) \), se todas as derivadas parciais de primeira ordem existem e são contínuas em \( A \). De modo mais geral, \( f \in C^k(A) \) se todas as derivadas parciais até a ordem \( k \) existem e são contínuas em \( A \). A notação \( f \in C^\infty(A) \) indica que \( f \in C^k(A) \) para todo \( k \geq 1 \).

  * Funções de classe \( C^1 \) possuem uma propriedade significativa: a continuidade das derivadas parciais garante a diferenciabilidade. Especificamente, se \( f \in C^1(A) \), então \( f \) é diferenciável em todo ponto de \( A \). No entanto, essa condição é suficiente, mas não necessária, pois existem funções diferenciáveis cujas derivadas parciais não são contínuas.

  * Para funções de classe \( C^2 \), o teorema de Schwarz se aplica automaticamente, pois a continuidade exigida é assumida. Consequentemente, a igualdade das derivadas parciais mistas vale em todo o \( A \).


## A matriz hessiana

Dada uma função \( f : A \subseteq \mathbb{R}^n \to \mathbb{R} \) de classe \( C^2 \) definida em um conjunto aberto \( A \), as derivadas parciais de segunda ordem podem ser organizadas em uma única matriz quadrada. A matriz hessiana de \( f \) em um ponto \( x_0 \in A \) é a matriz simétrica \( n \times n \) definida como segue:

\[H_f(x_0) \;=\; \begin{pmatrix} \dfrac{\partial^2 f}{\partial x_1^2}(x_0) & \cdots & \dfrac{\partial^2 f}{\partial x_1 \,\partial x_n}(x_0) \\\\[10pt] \vdots & \ddots & \vdots \\\\[4pt] \dfrac{\partial^2 f}{\partial x_n \,\partial x_1}(x_0) & \cdots & \dfrac{\partial^2 f}{\partial x_n^2}(x_0) \end{pmatrix} \]

A entrada na posição \( (j, k) \) é dada por:

\[\frac{\partial^2 f}{\partial x_j \,\partial x_k}(x_0) \]

Como \( f \in C^2(A) \), o teorema de Schwarz garante que todas as derivadas parciais mistas são iguais, de modo que a matriz hessiana é simétrica:

\[H_f(x_0) = H_f(x_0)^T \]

A matriz hessiana é fundamental na análise de segunda ordem de \( f \). Em um ponto crítico \( x_0 \) em que \( \nabla f(x_0) = 0 \), a definição de sinal de \( H_f(x_0) \) determina a natureza do ponto: se \( H_f(x_0) \) é definida positiva, então \( x_0 \) é um mínimo local; se definida negativa, um máximo local; se indefinida, um ponto de sela. Esse resultado generaliza o teste da segunda derivada para funções de várias variáveis, como discutido no verbete sobre [pontos de máximo, mínimo e inflexão](<../maximum-minimum-and-inflection-points/>).

## Referências selecionadas

  * **MIT OCW, A. Mattuck**. [Partial Derivatives and Multivariable Calculus](https://ocw.mit.edu/courses/18-02sc-multivariable-calculus-fall-2010/3299372c0b77500ada4ea558fea4db80_MIT18_02SC_MNotes_ta1.pdf)

  * **Harvard University, O. Knill**. [Partial Derivatives](https://people.math.harvard.edu/~knill/teaching/summer2012/handouts/week3.pdf)

  * **UC Berkeley, N. Srivastava**. [The Multivariable Chain Rule](https://math.berkeley.edu/~nikhil/courses/121a/chain.pdf)

  * **UC Berkeley**. [Multivariable Calculus Worksheets](https://math.berkeley.edu/sites/default/files/bulk_6/Math53.Berkeley.pdf)

  * **City University of New York, A. Máté**. [On the Equality of Mixed Partial Derivatives](http://www.sci.brooklyn.cuny.edu/~mate/misc/mixedpartial.pdf)
