> Conteúdo adaptado de [Algebrica](https://algebrica.org/absolute-value-equations/), CC BY-NC 4.0

## Introdução

As equações com valor absoluto são uma classe particular de [equações](<../equations>) nas quais a variável \( x \) aparece dentro de uma [expressão com valor absoluto](<../absolute-value>). O valor absoluto representa a distância de um [número](<../types-of-numbers>) até o zero na reta numérica, independentemente do seu sinal. Ele transforma qualquer número real em seu correspondente não negativo de acordo com a seguinte regra:

\[|x| = \begin{cases} +x & \text{se } x \geq 0 \quad \forall \, x \in \mathbb{R} \\\\[0.6em] -x & \text{se } x < 0 \quad \forall \, x \in \mathbb{R} \end{cases} \]

Ao resolver uma equação que envolve um valor absoluto, é essencial considerar os dois casos possíveis (positivo e negativo), pois o sinal da expressão dentro das barras determina qual definição deve ser aplicada. Esse processo frequentemente leva a duas equações lineares separadas que precisam ser examinadas individualmente.

## Propriedades

A [função valor absoluto](<../absolute-value-function>) \( |x| \) obedece a várias propriedades algébricas essenciais que descrevem como ela interage com as operações aritméticas básicas e com comparações. Compreender essas regras é fundamental ao simplificar expressões ou resolver equações que incluem valores absolutos. A lista a seguir resume as principais propriedades que caracterizam o comportamento dos valores absolutos nos números reais:

\[|x| = |-x| \quad \forall x \in \mathbb{R} \]


\[|x \cdot y| = |x| \cdot |y| \quad \forall x, y \in \mathbb{R} \]


\[|x| = |y| \iff x = \pm y \quad \forall x, y \in \mathbb{R} \]


\[|x| \leq |y| \iff x^2 \leq y^2 \quad \forall x, y \in \mathbb{R} \]


\[\left| \frac{x}{y} \right| = \frac{|x|}{|y|} \quad \forall x, y \in \mathbb{R},\ y \ne 0 \]


\[\sqrt{x^2} = |x| \quad \forall x \in \mathbb{R} \]

##### Essas propriedades são úteis para manipular expressões que envolvem valores absolutos e para simplificar cálculos ao resolver equações relacionadas.

## Resolução de equações com valor absoluto

Para resolver equações que envolvem valores absolutos, é necessário analisar a expressão dentro das barras e considerar os possíveis sinais que ela pode assumir. A abordagem geral depende do tipo de equação: se o valor absoluto é igual a uma constante ou a outra expressão. Em cada caso, o processo de resolução envolve separar a equação em casos distintos, refletindo a definição da função valor absoluto.

Vamos considerar o caso básico: \[|A(x)| = a \]

Em geral, se \( a \geq 0 \), a equação é equivalente a \( A(x) = a \) ou \( A(x) = -a \). Se \( a < 0 \), a equação não tem solução. Por exemplo, a equação \( |3 + 2x| = -2 \) não tem solução porque o valor absoluto de uma expressão nunca pode ser negativo.


Vamos agora considerar o caso:

\[|A(x)| = B(x) \]

e resolvê-lo exige levar em conta o sinal do valor absoluto ao realizar os cálculos.

## Exemplo 1

Vamos resolver a equação: \[|2x - 4| = x + 1 \]


Primeiro, analisamos o sinal da expressão dentro do valor absoluto. Temos \( 2x - 4 \geq 0 \), o que leva a \( x \geq 2 \).

De acordo com (1), a equação se torna:

\[|2x - 4| = \begin{cases} 2x-4 & \text{se } x \geq 2\\\\[0.5em] -2x+4 & \text{se } x < 2 \end{cases} \]


Vamos agora resolver o primeiro sistema dado por:

\[\begin{cases} x \geq 2 \\\\[0.5em] 2x - 4 = x + 1 \end{cases} \]

\[\begin{cases} x \geq 2 \\\\[0.5em] 2x - x = + 1 + 4 \rightarrow x = 5 \end{cases} \]

Essa solução é aceitável porque satisfaz a condição \( x \geq 2 \).

##### O que acabamos de ver é um [sistema de inequações](<../systems-of-inequalities>) com uma variável e duas inequações. Explore o verbete relacionado para saber mais sobre o processo de resolução e como lidar com casos mais complexos.


Vamos agora resolver o segundo sistema dado por:

\[\begin{cases} x < 2 \\\\[0.5em] -2x + 4 = x + 1 \end{cases} \]

\[\begin{cases} x < 2 \\\\[0.5em] -2x -x =+ 1 - 4\rightarrow -3x = -3 \rightarrow x = 1 \end{cases} \]

Essa solução é aceitável porque satisfaz a condição \( x < 2 \).

A solução da equação é:

\[x= 1 \quad x=5\]

## Exemplo 2

Vamos resolver a equação: \[\frac{|3x|}{|x+1|} = |x|\]

Estamos lidando com uma equação racional para a qual é necessário determinar as condições de existência, que neste caso correspondem aos valores de \( x \) que anulam o denominador. O denominador se anula quando \( x = -1 \), então esse valor deve ser excluído do conjunto de soluções.


Usando as propriedades do valor absoluto, podemos reescrever a equação como:

\[3 \left| \frac{x}{x+1} \right| = |x|\]


Devemos, portanto, analisar os sinais das expressões. Vamos começar considerando o seguinte caso:

\[\frac{3x}{x+1} = x \rightarrow 3x = x^2 + x \rightarrow x^2 -2x \rightarrow x(x - 2)\]

Obtivemos uma [equação do 2º grau](<quadratic-equations>) simples cujas soluções são:

\[x=0 \quad x= 2\]

Ambas as soluções são aceitáveis porque são diferentes de \( -1 \).

##### Resolvemos a equação do 2º grau sem usar a [fórmula de Bhaskara](<quadratic-formula>), por meio da [fatoração](<../factoring-quadratic-equations/>) do [polinômio](<../polynomials>) correspondente e encontrando os valores de \( x \) que anulam cada fator linear.


Vamos agora considerar o caso:

\[\frac{3x}{x+1} = -x \rightarrow 3x = -x^2 - x \rightarrow x^2 + 4x \rightarrow x(x +4)\]

Procedendo como acima, obtivemos uma equação do 2º grau simples cujas soluções são:

\[x=0 \quad x= -4\]

Ambas as soluções são aceitáveis porque são diferentes de \( -1 \).

A solução da equação é:

\[x=-4 \quad x=0 \quad x= 2 \]
