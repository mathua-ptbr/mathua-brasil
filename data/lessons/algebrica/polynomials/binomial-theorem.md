## Teorema Binomial

![Triângulo de Pascal](svg/pascals-triangle.svg)

## Enunciado

O teorema binomial afirma que, para qualquer inteiro positivo \(n\), a expressão \((a+b)^n\) pode ser expandida como uma soma finita de \(n+1\) termos. Cada termo consiste em um coeficiente binomial multiplicado por uma potência de \(a\) e uma potência de \(b\):

\[
(a + b)^n = \binom{n}{0} a^n b^0 + \binom{n}{1} a^{n-1} b^1 + \ldots + \binom{n}{n-1} a^1 b^{n-1} + \binom{n}{n} a^0 b^n
\]

+ O expoente \(n\) é um inteiro positivo, ou seja, \(n \in \mathbb{N}^+\).
+ A base \(a\) é elevada a uma potência decrescente, de \(n\) até 0
+ A base \(b\) é elevada a uma potência crescente, de 0 até \(n\).
+ O fator \(\dbinom{n}{k}\) é o coeficiente binomial, em que o índice \(k\) assume valores inteiros entre 0 e \(n\).

> Os coeficientes \(\binom{n}{k}\) que aparecem na expansão correspondem exatamente às entradas da \(n\)-ésima linha do triângulo de Pascal. A simetria \(\binom{n}{k} = \binom{n}{n-k}\) reflete o fato de que escolher \(k\) elementos de um conjunto de \(n\) é equivalente a deixar de fora os \(n-k\) restantes.

Em sua forma compacta, o teorema binomial pode ser expresso como um somatório de \(n+1\) termos:

\[
(a + b)^n = \sum_{k=0}^{n} \binom{n}{k} a^{n-k} b^k
\]

## Coeficiente binomial

O coeficiente binomial representa o número de maneiras de escolher \(k\) itens de um conjunto de \(n\) elementos, sem levar em conta a ordem da seleção. Em combinatória, costuma-se lê-lo como "n escolhe k" e é denotado por:

\[
\binom{n}{k} = \begin{cases}
\displaystyle \frac{n!}{k!\,(n-k)!} & 0 \leq k \leq n \\\\[6pt]
0 & n < k
\end{cases}
\]

- \(n, k \in \mathbb{N}\).
- \(n\) é o número total de elementos do conjunto.
- \(k\) é o número de itens a serem selecionados.
- \(n!\) e \((n-k)!\) são os fatoriais dos números naturais \(n\) e \(n-k\), respectivamente.

## Demonstração

Há duas demonstrações padrão do teorema. A primeira baseia-se em um argumento combinatório. A expansão de \((a+b)^n\) pode ser vista como o produto de \(n\) fatores idênticos:

\[
(a+b)^n = \underbrace{(a+b)(a+b)\cdots(a+b)}_{n \text{ fatores}}
\]

Cada termo do produto expandido resulta de escolher \(a\) ou \(b\) em cada fator. Um termo da forma \(a^{n-k} b^k\) ocorre quando \(b\) é escolhido em exatamente \(k\) dos \(n\) fatores, e \(a\) nos \(n-k\) restantes. O número de tais escolhas é \(\binom{n}{k}\), que enumera os subconjuntos de \(k\) elementos dos \(n\) fatores. Somando sobre todos os valores possíveis de \(k\) de 0 a \(n\), estabelece-se o teorema.

A segunda demonstração usa indução matemática sobre \(n\). Para \(n = 1\), a identidade torna-se \((a+b)^1 = a + b\), que é claramente válida. Suponha que o teorema seja válido para algum inteiro \(n \geq 1\). Multiplicando ambos os lados da hipótese indutiva por \((a+b)\), obtém-se:

\[
\begin{align}
(a+b)^{n+1} &= (a+b) \sum_{k=0}^{n} \binom{n}{k} a^{n-k} b^k \\\\[6pt]
&= \sum_{k=0}^{n} \binom{n}{k} a^{n-k+1} b^k + \sum_{k=0}^{n} \binom{n}{k} a^{n-k} b^{k+1}
\end{align}
\]

Reindexando o segundo somatório com \(j = k+1\) e isolando os termos das extremidades, obtém-se:

\[
(a+b)^{n+1} = a^{n+1} + \sum_{k=1}^{n} \left[\binom{n}{k} + \binom{n}{k-1}\right] a^{n+1-k} b^{k} + b^{n+1}
\]

Aplicando a identidade de Pascal \(\binom{n}{k} + \binom{n}{k-1} = \binom{n+1}{k}\) aos coeficientes internos, obtém-se:

\[
(a+b)^{n+1} = \sum_{k=0}^{n+1} \binom{n+1}{k} a^{n+1-k} b^k
\]

Este é o enunciado do teorema binomial para \(n+1\), o que completa a indução.

## Propriedades da expansão binomial

O teorema binomial dá origem a várias identidades que decorrem diretamente de escolhas específicas de \(a\) e \(b\), ou de características estruturais dos próprios coeficientes.

A soma de todos os coeficientes binomiais de ordem \(n\) é obtida fazendo \(a = b = 1\) na expansão. O lado esquerdo torna-se \(2^n\), logo:

\[
\sum_{k=0}^{n} \binom{n}{k} = 2^n
\]

Essa identidade admite uma interpretação combinatória: o número total de subconjuntos de um conjunto com \(n\) elementos é igual a \(2^n\), e cada subconjunto corresponde a escolher alguns \(k\) elementos entre os \(n\), para um valor de \(k\) entre 0 e \(n\). Fazendo \(a = 1\) e \(b = -1\), obtém-se a identidade da soma alternada:

\[
\sum_{k=0}^{n} (-1)^k \binom{n}{k} = 0 \qquad \text{para } n \geq 1
\]

A relação afirma que, para qualquer inteiro positivo \(n\), o número de subconjuntos de cardinalidade par é igual ao número de subconjuntos de cardinalidade ímpar. Os coeficientes da expansão satisfazem a relação de simetria:

\[
\binom{n}{k} = \binom{n}{n-k}
\]

Como consequência, a expansão de \((a+b)^n\) é simétrica: o coeficiente de \(a^{n-k} b^k\) coincide com o coeficiente de \(a^k b^{n-k}\). Quando os dois são listados em ordem, a sequência de coeficientes lê-se de forma idêntica da esquerda para a direita e da direita para a esquerda.

O termo geral da expansão, frequentemente denotado \(T_{k+1}\), é:

\[
T_{k+1} = \binom{n}{k} a^{n-k} b^k
\]

O índice \(k+1\) reflete a posição do termo na expansão, já que \(k\) varia de 0 a \(n\) e o primeiro termo corresponde a \(k = 0\). Essa formulação é útil quando se deseja um termo específico da expansão sem calcular a soma completa.

## Casos particulares

Várias identidades clássicas surgem como casos particulares do teorema binomial e merecem ser enunciadas explicitamente por seu uso frequente na manipulação algébrica.

O caso \(n = 2\) reproduz a conhecida identidade do quadrado de um binômio:

\[
(a + b)^2 = a^2 + 2ab + b^2
\]

Os três coeficientes \(1, 2, 1\) correspondem à segunda linha do triângulo de Pascal, e a expansão contém o termo cruzado \(2ab\), que surge das duas maneiras de selecionar um fator de \(a\) e um fator de \(b\).

O caso \(n = 3\) fornece o cubo de um binômio:

\[
(a + b)^3 = a^3 + 3a^2 b + 3a b^2 + b^3
\]

Os coeficientes \(1, 3, 3, 1\) formam a terceira linha do triângulo de Pascal. Os dois coeficientes internos são iguais, em concordância com a relação de simetria \(\binom{3}{1} = \binom{3}{2}\). Quando um dos dois termos é igual a 1, o teorema reduz-se à expansão de \((1 + x)^n\):

\[
(1 + x)^n = \sum_{k=0}^{n} \binom{n}{k} x^k
\]

Essa forma é particularmente importante, pois expressa \((1+x)^n\) como um polinômio em \(x\) cujos coeficientes são precisamente os coeficientes binomiais de ordem \(n\). Ela também serve como ponto de partida para a generalização a expoentes reais e complexos, conhecida como série binomial.

Fazendo \(x = 1\) na identidade anterior, recupera-se a soma dos coeficientes binomiais já discutida, enquanto fazendo \(x = -1\) obtém-se a soma alternada. Essas duas avaliações mostram como o caso particular \((1+x)^n\) codifica, em uma única expressão, as identidades estruturais satisfeitas pelos coeficientes binomiais.

## Exemplo 1

Considere a expansão de \((x + 2)^4\) usando o teorema binomial, com \(a = x\), \(b = 2\) e \(n = 4\). Aplicando a fórmula:

\[
(x + 2)^4 = \sum_{k=0}^{4} \binom{4}{k} x^{4-k} \cdot 2^k
\]

Calculando cada termo do somatório:

\[
\begin{align}
k = 0 &\quad \binom{4}{0} x^4 \cdot 2^0 = x^4 \\\\[6pt]
k = 1 &\quad \binom{4}{1} x^3 \cdot 2^1 = 8x^3 \\\\[6pt]
k = 2 &\quad \binom{4}{2} x^2 \cdot 2^2 = 24x^2 \\\\[6pt]
k = 3 &\quad \binom{4}{3} x^1 \cdot 2^3 = 32x \\\\[6pt]
k = 4 &\quad \binom{4}{4} x^0 \cdot 2^4 = 16
\end{align}
\]

Somando todos os termos, a expansão é:

\[(x+2)^4 = x^4 + 8x^3 + 24x^2 + 32x + 16\]

## Exemplo 2

Para um binômio que envolve subtração, o teorema binomial aplica-se com \(b\) substituído por um valor negativo. Os sinais alternam-se na expansão porque \((-1)^k\) resulta em um valor positivo para \(k\) par e um valor negativo para \(k\) ímpar. Considere a expansão de \((x - 1)^5\), em que \(a = x\), \(b = -1\) e \(n = 5\):

\[
(x - 1)^5 = \sum_{k=0}^{5} \binom{5}{k} x^{5-k} \cdot (-1)^k
\]

Cada termo do somatório é calculado da seguinte forma:

\[
\begin{align}
k = 0 &\quad \binom{5}{0} x^5 \cdot (-1)^0 = x^5 \\\\[6pt]
k = 1 &\quad \binom{5}{1} x^4 \cdot (-1)^1 = -5x^4 \\\\[6pt]
k = 2 &\quad \binom{5}{2} x^3 \cdot (-1)^2 = 10x^3 \\\\[6pt]
k = 3 &\quad \binom{5}{3} x^2 \cdot (-1)^3 = -10x^2 \\\\[6pt]
k = 4 &\quad \binom{5}{4} x^1 \cdot (-1)^4 = 5x \\\\[6pt]
k = 5 &\quad \binom{5}{5} x^0 \cdot (-1)^5 = -1
\end{align}
\]

Somando todos os termos, a expansão é:

\[
(x - 1)^5 = x^5 - 5x^4 + 10x^3 - 10x^2 + 5x - 1
\]
