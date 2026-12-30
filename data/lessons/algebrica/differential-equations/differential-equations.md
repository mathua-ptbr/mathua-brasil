> Conteúdo adaptado de [Algebrica](https://algebrica.org/differential-equations/), CC BY-NC 4.0

## O que são equações diferenciais?

Uma equação diferencial ordinária é uma relação que envolve uma função \( f(x) \), definida em um intervalo \( I \subset \mathbb{R} \), juntamente com um número finito de suas [derivadas](<../derivatives>). A equação deve ser satisfeita para todo \( x \) no intervalo \( I \). A forma geral de uma equação diferencial ordinária de ordem \( n \) é:

\[F\left(x, f(x), f'(x), f''(x), \dots, f^{(n)}(x)\right) = 0 \]

onde \( F \) é uma função dada que depende da variável independente \( x \), da função incógnita \(y = f(x) \) e de suas derivadas até a ordem \( n \). Um exemplo de equação diferencial é:

\[f'(x) + x f(x) = 0 \quad \text{ou} \quad y' + x y = 0 \]

## Ordem de uma equação diferencial

A ordem de uma equação diferencial é definida como a ordem da derivada mais alta que aparece na equação. Por exemplo, a seguinte equação diferencial é de terceira ordem, pois a terceira derivada de \( y \) é a derivada de ordem mais alta que aparece na equação:

\[y'’ - 3y' + 2y = 0 \]

As equações diferenciais costumam ser consideradas desafiadoras. Por esse motivo, vamos introduzir os conceitos gradualmente, com o objetivo de construir uma compreensão sólida dos métodos usados para resolvê-las.

## Soluções de uma equação diferencial

Em geral, uma equação diferencial pode admitir infinitas soluções. Uma solução geral é uma família de funções que depende de \( n \) constantes arbitrárias, onde \( n \) corresponde à ordem da equação. Essa família inclui todas as soluções possíveis da equação diferencial.

  * Qualquer função que satisfaça a equação diferencial é chamada de solução, ou integral da equação.

  * Uma solução particular de uma equação diferencial é uma função específica obtida ao atribuir valores concretos às constantes arbitrárias da solução geral.

  * As condições iniciais são restrições que nos permitem selecionar uma solução particular dentro da família geral.


## Formas e tipos de equações diferenciais

Diz-se que uma equação diferencial está na forma normal quando pode ser escrita como:

\[y^{(n)} = F(x, y, \dots, y^{(n-1)}) \]

Ou seja, a equação está explicitamente resolvida em relação à derivada de ordem mais alta.


Diz-se que uma equação diferencial é autônoma se a variável independente não aparece explicitamente em sua expressão. A equação \(y' = y^2 - 1\) é autônoma, pois o lado direito depende apenas de \( y \), e não da variável independente \( x \).


Dada uma equação diferencial juntamente com um conjunto de condições iniciais, o problema de encontrar uma solução que satisfaça tanto a equação quanto as condições especificadas é chamado de problema de Cauchy. Um problema de Cauchy para uma equação diferencial de primeira ordem é tipicamente escrito como:

\[\begin{cases} y'(x) = f(x, y(x)) \\\\[0.5em] y(x_0) = y_0 \end{cases} \]

onde \( y'(x) = f(x, y(x)) \) é a equação diferencial, e \( y(x_0) = y_0 \) é a condição inicial, que especifica o valor da solução em \( x = x_0 \).

## Como resolver equações diferenciais simples

Vamos começar resolvendo equações diferenciais bem simples, especificamente equações de primeira ordem da forma \( y' = f(x) \). Nesse caso, a solução é obtida [integrando](<../indefinite-integrals/>) ambos os lados da equação, o que resulta em:

\[\int y' \, dx = \int f(x) \, dx \]

Para esse tipo de equação, a solução geral é dada por:

\[y(x) = \int f(x) \,dx + c \]

onde \( c \in \mathbb{R} \) é uma constante arbitrária.

## Exemplo 1

Vamos resolver a equação diferencial:

\[y' - 3x = 0 \]


Vamos reescrevê-la na forma padrão e integrar ambos os lados:

\[y' = 3x \]

\[\int y' \,dx = \int 3x \, dx \rightarrow y(x) = \frac{3}{2}x^2 + c \]


As soluções são representadas pelas curvas integrais dadas pela equação:

\[y(x) = \frac{3}{2}x^2 + c\]

![](/diagrams/algebrica/differential-equations-1-1.png)


##### Cada curva representa uma solução particular da forma geral. O valor de \( C \) determina a posição vertical (uma translação vertical) da curva. Todas as curvas compartilham a mesma forma [parabólica](<../parabola>) com concavidade para cima, mas são deslocadas verticalmente dependendo do valor de \( C \). Juntas, essa família de curvas representa o conjunto completo de soluções da equação diferencial.

A solução é:

\[y(x) = \frac{3}{2}x^2 + c\]

## Equações diferenciais separáveis

Diz-se que uma equação diferencial de primeira ordem é separável se pode ser reescrita na forma:

\[y' = a(x) b(y) \]

Para encontrar a integral geral desse tipo de equação, começamos dividindo ambos os lados da equação por \( b(y) \). Obtemos:

\[\frac{y'}{b(y)} = a(x) \]

Em seguida, integramos ambos os lados em relação a \( x \), obtendo:

\[\int \frac{y(x)'}{b(y(x))}\, dx = \int a(x) \, dx + c \]

Substituindo \( y = y(x) \), obtemos:

\[\int \frac{dy}{b(y)}\, dx = \int a(x) \, dx + c \]

## Exemplo 2

Vamos resolver a equação diferencial:

\[y' = xy\]


Temos uma equação diferencial separável. Reescrevemos todos os termos que envolvem \( y \) de um lado e os que envolvem \( x \) do outro:

\[\frac{1}{y} \, dy = x \, dx \]


Integramos ambos os lados e obtemos:

\[\int \frac{1}{y} \, dy = \int x \, dx \]

\[\ln |y| = \frac{x^2}{2} + c \]

##### Para uma visão completa das regras de integração e das integrais mais comuns, consulte a [entrada dedicada](<../indefinite-integral>) ao tema.


Para isolar \( y \), eliminamos o logaritmo exponenciando ambos os lados:

\[|y| = e^{\frac{x^2}{2} + c} = e^c \cdot e^{\frac{x^2}{2}} = c e^{\frac{x^2}{2}} \]

onde \( c \) é uma constante que representa \( e^c \).

Como \( c \) é uma constante arbitrária em \( \mathbb{R} \), que pode ser positiva ou negativa, podemos escrever a solução geral da equação como:

\[y(x) = c e^{\frac{x^2}{2}}, \quad c \in \mathbb{R} \]


As soluções são representadas pelas seguintes curvas integrais:

![](/diagrams/algebrica/differential-equations-2.png)

Portanto, a solução geral é:

\[y(x) = c e^{\frac{x^2}{2}}, \quad c \in \mathbb{R} \]

## Glossário

  * Equação diferencial ordinária: uma relação que envolve uma função definida em um intervalo e um número finito de suas derivadas, válida em todos os pontos do intervalo.

  * Ordem de uma equação diferencial: a ordem da derivada mais alta presente na equação.

  * Solução geral: uma família de funções que satisfaz a equação diferencial e contém constantes arbitrárias em número igual à ordem da equação.

  * Solução particular: uma função específica obtida a partir da solução geral ao atribuir valores concretos às constantes arbitrárias.

  * Condições iniciais: condições que especificam o valor da solução e, possivelmente, de suas derivadas em um ponto particular, usadas para determinar uma solução particular única.

  * Problema de Cauchy: a tarefa de encontrar uma solução de uma equação diferencial que satisfaça condições iniciais dadas, tipicamente expressas como: \[y(x_0) = y_0,\quad y'(x_0) = y_1, \ldots \]

  * Curvas integrais: os gráficos das soluções de uma equação diferencial, que representam como a função evolui no plano.
