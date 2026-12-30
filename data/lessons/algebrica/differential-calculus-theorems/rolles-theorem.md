> Conteúdo adaptado de [Algebrica](https://algebrica.org/rolles-theorem/), CC BY-NC 4.0

## Enunciado

Dada uma função \(f(x)\) definida em um intervalo fechado e limitado \([a, b]\), tal que as seguintes condições sejam satisfeitas:

  * \(f(x)\) é [contínua](<../continuous-functions/>) no intervalo fechado \([a, b]\).
  * \(f(x)\) é [diferenciável](<../derivatives>) no intervalo aberto \((a, b)\).
  * \(f(a) = f(b)\).


Então, existe pelo menos um ponto \(c \in (a, b)\) tal que \(f' \left(c \right) = 0 \)

###### O Teorema de Rolle é um caso particular do [Teorema do Valor Médio](<../lagrange-theorem/>) (Lagrange). Sob as mesmas hipóteses de continuidade em \([a,b]\) e diferenciabilidade em \((a,b)\), se \( f(a) = f(b) \), então o coeficiente angular da secante é zero e existe \( c \in (a,b) \) tal que \( f'(c) = 0 \).

## Uma visão geométrica do teorema de Rolle

Do ponto de vista geométrico, o teorema de Rolle afirma que sempre existe pelo menos um ponto \(c\) onde a reta tangente ao gráfico é paralela à reta \(AB\) que passa pelos pontos \(A\) e \(B\) e, portanto, paralela ao eixo \(x\).

![](/diagrams/algebrica/rolle-theorem-1-1.png)

##### O Teorema de Rolle ajuda a ilustrar a ideia de que uma função que atinge o mesmo valor em dois pontos deve ter uma reta tangente horizontal em algum ponto intermediário. Esse conceito está na base de muitas aplicações do mundo real, como encontrar o vértice de uma trajetória parabólica.

## Demonstração

Pelo [Teorema de Weierstrass](<../weierstrass-theorem/>), como \(f(x)\) é contínua em \([a, b]\), ela atinge um máximo e um mínimo em \([a, b]\). Seja:

\[M = f(x_M), \quad m = f(x_m)\]

onde \(x_M, x_m \in [a, b]\) são pontos onde \(f(x)\) atinge seu máximo \(M\) e seu mínimo \(m\), respectivamente. Se \(M = m\), a função \(f(x)\) é constante e, portanto, para todo \(x \in (a, b)\), \(f'(x) = 0\). Nesse caso, o teorema é trivialmente verdadeiro.


Suponha agora que \(M > m\). Como \(f(a) = f(b)\), se tanto o máximo quanto o mínimo fossem atingidos apenas nos extremos, teríamos \(f(a) = f(b) = M = m\), contradizendo \(M > m\). Portanto, pelo menos um entre \(M\) ou \(m\) é atingido em algum ponto interior \(c \in (a, b)\).

  * \(f(x)\) atinge um máximo local em \(c \in (a, b)\): como \(f\) é diferenciável em \(c\) e \(c\) é um extremo interior, pelo [Teorema de Fermat](<../fermat-theorem/>) a derivada satisfaz \(f' \left(c \right) = 0.\)
  * \(f(x)\) atinge um mínimo local em \(c \in (a, b)\): de modo análogo, pelo [Teorema de Fermat](<../fermat-theorem/>), a derivada satisfaz: \(f' \left(c \right) = 0.\)


Assim, em ambos os casos, existe pelo menos um \(c \in (a, b)\) tal que \(f' \left(c \right) = 0.\)

## Falha das hipóteses no Teorema de Rolle

O Teorema de Rolle é uma proposição condicional, e sua conclusão é válida apenas se as três hipóteses forem satisfeitas simultaneamente. Para demonstrar a necessidade de cada condição, é instrutivo analisar casos em que uma hipótese é omitida.


A primeira hipótese exige continuidade no intervalo fechado \([a, b]\), então considere a seguinte função:

\[f(x) = \begin{cases} x & \text{if } x \in [0, 1) \\\\[0.5em] 0 & \text{if } x = 1 \end{cases} \]

Essa função satisfaz \(f(0) = f(1) = 0\) e é diferenciável em \((0, 1)\) com derivada \(f'(x) = 1\) em todo o intervalo aberto. No entanto, não existe ponto \(c \in (0, 1)\) onde \(f'(c) = 0\). A falha decorre de uma descontinuidade de salto em \(x = 1\), violando a hipótese de continuidade. A derivada permanece não nula porque a função cresce estritamente até a descontinuidade.


A segunda hipótese exige diferenciabilidade no intervalo aberto \((a, b)\). A função valor absoluto \(f(x) = |x|\) em \([-1, 1]\) é contínua no intervalo fechado e satisfaz \(f(-1) = f(1) = 1\), de modo que a primeira e a terceira hipóteses são satisfeitas. No entanto, em \(x = 0\), a função apresenta um bico e a derivada não existe.

As derivadas à esquerda e à direita nesse ponto são \(-1\) e 1, respectivamente, indicando não diferenciabilidade em todo o intervalo \((-1, 1)\). Consequentemente, não existe reta tangente horizontal no interior, demonstrando que a diferenciabilidade é essencial.


A terceira hipótese exige que os valores da função nos extremos sejam iguais. Uma função estritamente monótona pode ser contínua e diferenciável em todos os pontos, mas ainda assim pode não ter um ponto estacionário interior. Por exemplo, \(f(x) = x\) em \([0, 1]\) satisfaz \(f(0) \neq f(1)\).

Como \(f'(x) = 1\) para todo \(x \in (0, 1)\), a derivada nunca se anula. Isso demonstra que valores iguais nos extremos são necessários para garantir um ponto estacionário interior, independentemente de outras propriedades.

## Exemplo

Vamos considerar a função:

\[f(x) = x^2 - 4x + 3 \]

no intervalo fechado \( [1, 3] \). Queremos verificar se o Teorema de Rolle se aplica e, em caso afirmativo, encontrar o valor de \( c \) tal que \( f^\prime ( c ) = 0 \).


Primeiro, verificamos as três condições exigidas pelo Teorema de Rolle:

  * Continuidade: a função é um [polinômio](<../polynomials>), portanto é contínua em toda a [reta](<../lines>) real, incluindo o intervalo \( [1, 3] \).

  * Diferenciabilidade: como \( f(x) \) é um polinômio, ela é diferenciável em \( (1, 3) \).

  * Vamos agora verificar que o valor da função nos extremos é o mesmo:


\[f(1) = 1^2 - 4(1) + 3 = 0 \\\\[0.5em] f(3) = 3^2 - 4(3) + 3 = 0 \]

Como as três condições são satisfeitas, o Teorema de Rolle garante que existe pelo menos um valor \( c \in (1, 3) \) tal que \( f^\prime ( c ) = 0 \). Vamos encontrá-lo.


Calculamos a derivada: \[f'(x) = 2x - 4 \]

Agora resolvemos: \[f^\prime ( c ) = 0 \rightarrow 2c - 4 = 0 \rightarrow c = 2 \]

Assim, o ponto \( c = 2 \) está dentro do intervalo \( (1, 3) \) e, nesse ponto, a derivada é zero. Isso significa que a função tem uma reta tangente horizontal em \( x = 2 \), como previsto pelo Teorema de Rolle.

## Exercícios: verifique se o Teorema de Rolle é aplicável às seguintes funções e, em caso afirmativo, encontre o ponto \( c \) onde \( f^\prime ( c ) = 0. \)

  * \[\text{1. } \quad f(x) = \sqrt{4 - x^2} \] [solução](<#e1>)

  * \[\text{2. } \quad f(x) = |x - 1| \] [solução](<#e2>)


## Exercício 1

Vamos considerar a seguinte função no intervalo fechado \( [-2, 2] \):

\[f(x) = \sqrt{4 - x^2} \]

Esta não é um polinômio, mas ainda podemos verificar se o Teorema de Rolle se aplica. A função é uma [raiz](<../radicals>) quadrada de uma [expressão quadrática](<../quadratic-equations>), e está definida e é contínua para todo \( x \) tal que \( 4 - x^2 \geq 0 \). Essa [inequação](<../linear-inequalities>) vale exatamente no intervalo \( [-2, 2] \), então a função é contínua em todo o intervalo.


A função é diferenciável no intervalo aberto \( (-2, 2) \) porque não há bicos nem cúspides, e a raiz quadrada é suave onde está definida. A derivada da função é dada por:

\[f'(x) = \frac{-x}{\sqrt{4 - x^2}}\]

A derivada diverge quando \(x \to \pm 2\), indicando que a função não é diferenciável nos extremos. No entanto, isso não viola o Teorema de Rolle, que exige diferenciabilidade apenas no intervalo aberto \((-2, 2)\).


Vamos verificar os valores da função em \( x = -2 \) e \( x = 2 \):

\[\begin{aligned} &f(-2) = \sqrt{4 - (-2)^2} = \sqrt{0} = 0 \\\\[0.5em] &f(2) = \sqrt{4 - 2^2} = \sqrt{0} = 0 \end{aligned} \]

Como os valores da função nos extremos são iguais, todas as condições do Teorema de Rolle são satisfeitas.


Agora aplicamos o teorema. Ele nos diz que deve existir pelo menos um valor \( c \in (-2, 2) \) tal que \(f'( c ) = 0\). Primeiro calculamos a derivada:

\[f^\prime(x) = \frac{-x}{\sqrt{4 - x^2}} \]

Agora resolvemos:

\[f^\prime ( c ) = 0 \Rightarrow \frac{-c}{\sqrt{4 - c^2}} = 0 \rightarrow c = 0 \]

A função satisfaz todas as condições do Teorema de Rolle, e o ponto \( c = 0 \) é o valor onde a derivada é zero. Assim, a função tem uma reta tangente horizontal em \( x = 0. \)

## Exercício 2

Agora vamos considerar a seguinte função no intervalo fechado \( [0, 2] \):

\[f(x) = |x - 1| \]


A função \( f(x) = |x - 1| \) é uma [função valor absoluto](<../absolute-value-function>). Ela é contínua em toda a reta real, incluindo o intervalo \( [0, 2] \).


Para analisar \( f(x) = |x - 1| \), observe o seguinte: \[f(x) = \begin{cases} 1 - x & \text{if } x < 1 \\\\[0.5em] x - 1 & \text{if } x \geq 1 \end{cases} \]

As derivadas à esquerda e à direita em \( x = 1 \) são calculadas como segue. A derivada à esquerda é:

\[\lim_{h \to 0^-} \frac{f(1+h) - f(1)}{h} = \lim_{h \to 0^-} \frac{|h|}{h} = -1 \]

A derivada à direita é: \[\lim_{h \to 0^+} \frac{f(1+h) - f(1)}{h} = \lim_{h \to 0^+} \frac{|h|}{h} = 1 \]

Como as derivadas à esquerda e à direita não são iguais, a derivada não existe em \( x = 1 \).

Para aplicar o Teorema de Rolle, a função deve ser diferenciável no intervalo aberto \( (0, 2) \). Mas aqui está o problema: em \( x = 1 \), a função tem um [bico](<../points-of-non-differentiability/>), o que significa que a derivada não existe nesse ponto. Portanto, a segunda condição do Teorema de Rolle falha.

## Referências selecionadas

  * **Harvard University O. Knill**. [The Mean Value Theorem](https://people.math.harvard.edu/~knill/teaching/math1a_2014/handouts/26-rolle.pdf)

  * **UC Davis J. Hunter**. [Differentiable Functions](https://www.math.ucdavis.edu/~hunter/m125a/intro_analysis_ch4.pdf)

  * **University of Washington J. Burke**. [Weierstrass Extreme Value Theorem](https://sites.math.washington.edu/~burke/crs/408/lectures/L3-Multivariable-Calc-Review.pdf)

  * **University of Chicago J. Murphy**. [Topological Proofs of the Extreme and
