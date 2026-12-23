> Conteúdo adaptado de [Algebrica](https://algebrica.org/sequences/), CC BY-NC 4.0

## O que é uma sequência

Uma sequência é uma coleção ordenada de elementos, cada um associado a uma posição específica indexada por um [número natural](<../natural-numbers/>). Consideremos o conjunto dos números reais \(\mathbb{R}\). Uma sequência com valores em \(\mathbb{R}\) é uma função da forma \(\mathbb{N} \rightarrow \mathbb{R}\), que associa a cada \( n \in \mathbb{N} \) um único número real \( a(n) \in \mathbb{R} \).

  * Uma sequência \( a : \mathbb{N} \rightarrow \mathbb{R} \) é denotada por \(\lbrace a_n \rbrace_{n \in \mathbb{N}}.\)
  * Cada elemento produzido pela sequência é chamado de termo.
  * A expressão de \( a_n \) define a regra que determina cada termo da sequência.


Muitas vezes é útil considerar sequências definidas apenas em um subconjunto dos números naturais, como aquelas que começam a partir de um valor [inteiro](<../integers/>) específico. São sequências da forma:

\[a : {n \in \mathbb{N} : n \geq n_0} \to \mathbb{R}. \]

Isso significa que a sequência está definida para todos os números naturais maiores ou iguais a um índice inicial \( n_0 \).


Considere, por exemplo, a [função](<../functions>) \( a: \mathbb{N}^+ \to \mathbb{R} \) definida por \( a(n) := \dfrac{1}{n} \). Esta é uma sequência de valores reais definida para todo \( n \in \mathbb{N}^+ \), e seus termos são:

\[a_1 = 1, \quad a_2 = \frac{1}{2}, \quad \dots, \quad a_n = \frac{1}{n} \quad \forall n \in \mathbb{N}^+. \]


Outro exemplo de sequência é \( a_n = n! \), o [fatorial](<../factorial>) de \( n \), que é definido como o produto de todos os inteiros positivos de 1 até \( n \). Os primeiros termos da sequência são:

\[a_1 = 1, \quad a_2 = 2, \quad a_3 = 6, \quad a_4 = 24, \quad a_5 = 120, \quad \dots \]

## Exemplo

Considere, por exemplo, a fórmula:

\[a_n := \frac{1}{n - 2} \]

que define uma sequência de valores reais \( a : {3, 4, 5, \dots} \to \mathbb{R} \), em que os valores \( 3, 4, 5, \dots \) representam os índices da sequência. De fato, como o denominador se anula para \( n = 2 \), o termo \( a_2 \) é indefinido. Para evitar essa singularidade, restringimos o [domínio](<../determining-the-domain-of-a-function/>) a \( n \geq 3 \). Nesse caso, escrevemos a sequência como:

\[(a_n)_{n \geq 3} = \left( \frac{1}{n - 2} \right)_{n \geq 3} \]

Os primeiros termos da sequência são:

\[a_3 = 1, \quad a_4 = \frac{1}{2}, \quad a_5 = \frac{1}{3}, \quad a_6 = \frac{1}{4}, \quad a_7 = \frac{1}{5}, \ \dots \]

Como podemos ver, essa sequência é decrescente e converge para zero quando \( n \to \infty \) (veremos mais adiante o que isso significa).

## Sequências definidas recursivamente

Uma sequência recursiva é uma sequência em que cada termo é definido em função de um ou mais dos termos anteriores. Para definir uma sequência desse tipo, são necessários dois componentes:

  * Um valor inicial.
  * Uma relação de recorrência, que determina como calcular cada novo termo.


Uma das sequências recursivas mais famosas é a sequência de Fibonacci, definida como:

\[\begin{cases} a_0 = 0, \\\\[0.5em] a_1 = 1, \\\\[0.5em] a_n = a_{n-1} + a_{n-2} \quad \text{para todo } n \geq 2 \end{cases} \]

Isso significa que cada termo é a soma dos dois anteriores. Os primeiros termos da sequência são:

\[\begin{aligned} a_0 &= 0 \\\\[0.5em] a_1 &= 1 \\\\[0.5em] a_2 &= 1 \\\\[0.5em] a_3 &= 2 \\\\[0.5em] a_4 &= 3 \\\\[0.5em] a_5 &= 5 \\\\[0.5em] a_6 &= 8 \\\\[0.5em] &\vdots \end{aligned} \]

##### A recursão é uma estratégia comum em programação que permite resolver tarefas complexas aplicando repetidamente a mesma regra até atingir um caso base. É especialmente eficaz para gerar sequências e resolver problemas com estrutura autorrepetitiva.

## Sequências monótonas

Uma sequência pode ser classificada de acordo com a forma como seus termos evoluem. Em geral, uma sequência que satisfaz qualquer uma destas condições é chamada de [sequência monótona](<../monotone-sequences/>):

  * Constante: se cada termo é igual ao anterior: \(a_n = a_{n+1} \quad \forall n \in \mathbb{N}\).

  * Crescente: se cada termo é maior que o anterior: \(a_n < a_{n+1} \quad \forall n \in \mathbb{N}\).

  * Decrescente: se cada termo é menor que o anterior: \(a_n > a_{n+1} \quad \forall n \in \mathbb{N}\).

  * Não decrescente: \(a_n \leq a_{n+1} \quad \forall n \in \mathbb{N}\).

  * Não crescente: \(a_n \geq a_{n+1} \quad \forall n \in \mathbb{N}\).


Se uma sequência \( (a_n)_{n \in \mathbb{N}} \) é monótona e limitada, então ela admite um limite (finito). Além disso, vale o seguinte:

\[\lim_{n \to +\infty} a_n = \begin{cases} \sup { a_n : n \in \mathbb{N} } & \text{se } (a_n)_{n \in \mathbb{N}} \text{ é crescente} \\\\[0.5em] \inf { a_n : n \in \mathbb{N} } & \text{se } (a_n)_{n \in \mathbb{N}} \text{ é decrescente} \end{cases} \]

Esse resultado garante que sequências monótonas limitadas sempre convergem, e seu limite corresponde ao supremo ou ao ínfimo, dependendo do sentido da monotonicidade.

## Glossário

  * Sequência: uma coleção ordenada de elementos, cada um associado a uma posição específica indexada por um número natural.

  * Termo: cada elemento individual produzido por uma sequência.

  * Índice: um número natural que indica a posição de um termo dentro de uma sequência.

  * Sequência monótona: uma sequência que é constante, crescente, decrescente, não decrescente ou não crescente.

  * Limite: o valor para o qual os termos de uma sequência se aproximam quando o índice \( n \) tende ao infinito.

  * Supremo: a menor cota superior de um conjunto de números.

  * Ínfimo: a maior cota inferior de um conjunto de números.
