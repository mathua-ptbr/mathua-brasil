> Conteúdo adaptado de [Algebrica](https://algebrica.org/exponential-equations/), CC BY-NC 4.0

## Introdução

Equações exponenciais são [equações](<../equations>) nas quais a incógnita aparece no expoente de uma [potência](<../powers>). Em geral, elas assumem a forma:

\[a^{f(x)} = b^{g(x)} \]

ou, mais comumente, nos casos mais simples:

\[a^{x} = b \]

Supomos que \( a \) e \( b \) sejam [números reais](<../types-of-numbers>) positivos e que \( a \ne 1 \). Como \( a^x > 0 \) para todo \( x \in \mathbb{R} \) quando \( a > 0 \), uma equação exponencial é impossível se \( b \le 0 \), enquanto tem solução única se \( b > 0 \).


Recordamos o comportamento geral da [função exponencial](<../exponential-function>), por exemplo, quando \( a > 1 \).

![](/diagrams/algebrica/exponential-function-1.png)

Nesse caso, o gráfico da função \( y = a^x \) fica inteiramente acima do eixo x, nunca o toca, sempre passa pelo ponto \( (0, 1) \) no eixo y e é crescente da esquerda para a direita.

O princípio fundamental de \(1^x\)

A equação

\[1^x = 1 \]

é satisfeita para todo número real \( x \). Isso significa que, quando \( a = 1 \) e \( b = 1 \), a equação exponencial tem infinitas soluções e, portanto, é considerada indeterminada. \(1^x = 1\) é considerado um princípio fundamental da matemática. Isso porque, independentemente do valor de \(x\), a expressão \(1^x\) é sempre igual a 1.

## Como resolver equações quadráticas da forma \( a^{f(x)} = b \)

Equações da forma \( a^{f(x)} = b \) podem ser resolvidas reescrevendo \( b \) como uma potência de \( a \). Nesse caso, temos:

\[a^{f(x)} = a^{k} \]

Como a base é a mesma nos dois lados da equação, prosseguimos igualando os expoentes entre si:

\[f(x) = k \]

## Exemplo 1

Vamos resolver, por exemplo, a seguinte equação exponencial:

\[3^{x^2-2x}-27 = 0\]


Vamos reescrever a equação para trazê-la à forma \( a^{f(x)} = b \). Temos:

\[\begin{align} &3^{x^2-2x} - 27 = 0\\\\[0.5em] &3^{x^2-2x} = 27\\\\[0.5em] &3^{x^2-2x} = 3^3 \end{align} \]


Nesse ponto, como os dois lados da equação têm a mesma base, podemos igualar os expoentes:

\[\begin{align} &x^2-2x = 3\\\\[0.5em] &x^2-2x - 3 = 0 \end{align} \]

Obtivemos uma [equação do 2º grau](<../quadratic-equations>) que pode ser resolvida imediatamente por [fatoração do polinômio](<../factoring-ac-method/>). Obtemos:

\[(x + 1)(x - 3) = 0\]

As soluções que satisfazem a equação são:

\[x_1 = -1 \quad \text{e} \quad x_2 = 3 \]

## Quando as bases são diferentes: resolução com logaritmos

No exemplo acima, consideramos uma equação que podia ser reduzida a uma igualdade entre potências de mesma base. Mas e se isso não for possível, quando os dois lados da equação têm bases diferentes? Como podemos proceder nesses casos? Vamos considerar a equação exponencial:

\[3^{x^2} = 4 \]

Como as expressões dos lados esquerdo e direito da equação não podem ser reescritas com a mesma base, usamos [logaritmos](<../logarithms>) para reescrevê-las de modo que possamos tirar \( x \) do expoente. Temos:

\[\log_{3} 3^{x^2} = \log_{3} 4\]

Pelas propriedades dos logaritmos, podemos reescrever o lado esquerdo como:

\[\begin{align} &x^2 \log_{3} 3 = \log_{3} 4\\\\[0.5em] &x^2 = \log_{3} 4\\\\[0.5em] &x= \pm \sqrt{\log_{3} 4} \end{align} \]

Em equações da forma \( a^{f(x)} = b^{f(x)} \), se \( f(x) \ne 0 \), podemos reduzir a equação expressando \( b \) como uma potência de \( a \), de modo que ambos os lados compartilhem a mesma base. Isso nos permite comparar os expoentes diretamente, como no exemplo 1. Vamos considerar a equação:

\[3^{x + 3} = 9^{\frac{1 - x}{2}} \]

Pelas propriedades das [potências](<../powers>), temos:

\[\begin{align} &3^{x + 3} = (3^{2})^{\frac{1 - x}{2}}\\\\[0.5em] &3^{x + 3} = 3^{1 - x}\\\\[0.5em] \end{align} \]

Nesse ponto, reescrevemos ambos os lados como potências de mesma base, então podemos igualar os expoentes:

\[\begin{align} &x + 3 = 1 - x\\\\[0.5em] &2x = 1 - 3\\\\[0.5em] &x = -1 \end{align} \]
