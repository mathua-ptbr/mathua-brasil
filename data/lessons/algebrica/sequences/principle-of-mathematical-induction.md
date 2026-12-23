> Conteúdo adaptado de [Algebrica](https://algebrica.org/principle-of-mathematical-induction/), CC BY-NC 4.0

## Conjunto indutivo

A indução matemática é um princípio fundamental usado para provar rigorosamente afirmações sobre [números naturais](<../natural-numbers>). Um subconjunto \( A \subseteq \mathbb{R} \) é dito indutivo se satisfaz as duas condições a seguir:

  * \( 0 \in A \).
  * \( \forall \, x \in A\) segue que \(x + 1 \in A \).


Em outras palavras, um conjunto indutivo contém o elemento 0 e é fechado em relação à operação de adicionar 1.


Sejam \( A, B \subseteq \mathbb{R} \) dois conjuntos indutivos. Então, sua interseção \( A \cap B \) também é um conjunto indutivo. Como \( A \) e \( B \) são indutivos, temos:

  * \( 0 \in A \) e \( 0 \in B \), logo \( 0 \in A \cap B \).
  * Se \( x \in A \cap B \), então \( x \in A \) e \( x \in B \). Pela propriedade indutiva, \( x + 1 \in A \) e \( x + 1 \in B \), portanto \( x + 1 \in A \cap B \).


Portanto, \( A \cap B \) satisfaz as condições para ser um conjunto indutivo. Em particular, o conjunto dos números naturais \( \mathbb{N} \subseteq \mathbb{R} \) é ele próprio um conjunto indutivo e, mais precisamente, é o menor conjunto indutivo, sendo a interseção de todos os subconjuntos indutivos de \( \mathbb{R} \).

## Indução matemática

Partindo da definição formal de conjunto indutivo, consideremos um conjunto \( A \subseteq \mathbb{N} \) definido por uma propriedade \( p(n) \), tal que \(A = \lbrace n \in \mathbb{N} \mid p(n) \rbrace\). Suponhamos que valham as seguintes condições:

  * \( p(0) \) é verdadeira, isto é, \( 0 \in A. \)
  * \( p(n) \rightarrow p(n+1) \, \forall \ n \in \mathbb{N}, \) isto é, se \( n \in A \), então \( n+1 \in A.\)


Assim, \( p(n) \) é verdadeira para todo \( n \in \mathbb{N}.\)


Essas duas condições correspondem precisamente à estrutura de uma prova por indução matemática:

  * O caso base consiste em verificar que \( p(0) \) vale, ou seja, que 0 pertence a \( A \).
  * O passo indutivo consiste em provar que, sempre que \( p(n) \) é verdadeira para algum \( n \in \mathbb{N} \), segue que \( p(n+1) \) também é verdadeira, garantindo assim que \( n+1 \in A \).

![Os dois passos de uma indução: o caso base, verdadeiro para todo $n$ nos números naturais, e o passo indutivo, $p(n)$ implica $p(n+1)$.](/diagrams/algebrica/principle-of-mathematical-induction-1.svg)


## Exemplo 1

Vejamos uma aplicação prática do princípio da indução matemática, provando a seguinte afirmação (a soma dos primeiros \( n \) números naturais):

\[\sum_{i=1}^{n} i = \frac{n(n+1)}{2} \quad \forall \, n \in \mathbb{N} \]

Consideramos primeiro o caso base. Para \( n = 0 \), o lado esquerdo é uma soma vazia, que é igual a 0 por convenção. O lado direito resulta em:

\[\frac{0(0+1)}{2} = 0 \]

Assim, a fórmula vale quando \( n = 0 \).


Passamos agora ao passo indutivo. Supomos que a fórmula é verdadeira para algum \( k \in \mathbb{N} \) arbitrário; isto é, supomos:

\[\sum_{i=1}^{k} i = \frac{k(k+1)}{2}. \]

Sob essa hipótese, devemos provar que a fórmula também vale para \( k+1 \). Partindo do lado esquerdo:

\[\sum_{i=1}^{k+1} i = \frac{k(k+1)}{2} + (k+1). \]

Simplificando, obtemos:

\[\frac{k(k+1) + 2(k+1)}{2} = \frac{(k+1)(k+2)}{2}. \]

Esse é exatamente o lado direito da fórmula com \( n = k+1 \). Como a afirmação vale para \( n = 0 \) e sua validade para \( n = k \) implica sua validade para \( n = k+1 \), pelo princípio da indução matemática, a fórmula é verdadeira para todo número natural \( n \).

Segue que a fórmula vale para todo \( n \in \mathbb{N} \).

## Aplicações: divisibilidade

Mostramos que a expressão \( n^3 - n \) é divisível por 3 para todo \( n \in \mathbb{N} \). Começamos pelo caso base. Para \( n = 0 \), temos \( 0^3 - 0 = 0 \), e \( 3 \mid 0 \) vale trivialmente, pois \( 0 = 3 \cdot 0. \)

Passamos agora ao passo indutivo. Suponhamos que \( 3 \mid k^3 - k \) para algum \( k \in \mathbb{N} \), isto é, \( k^3 - k = 3m \) para algum inteiro \( m \). Sob essa hipótese, queremos mostrar que a divisibilidade por 3 se estende ao termo seguinte, ou seja, que \( 3 \mid (k+1)^3 - (k+1) \). Expandindo a expressão, obtemos:

\[\begin{align} (k+1)^3 - (k+1) &= k^3 + 3k^2 + 3k + 1 - k - 1 \\\\[6pt] &= (k^3 - k) + 3k^2 + 3k \end{align} \]

Pela hipótese indutiva, \( k^3 - k = 3m \), então a expressão se torna:

\[\begin{align} (k+1)^3 - (k+1) &= 3m + 3k^2 + 3k \\\\[6pt] &= 3(m + k^2 + k) \end{align} \]

Como \( m + k^2 + k \in \mathbb{Z} \), segue que \( 3 \mid (k+1)^3 - (k+1) \). Pelo princípio da indução, a afirmação vale para todo \( n \in \mathbb{N} \).

## Aplicações: inequação

Mostramos que \( 2^n > n \) para todo \( n \in \mathbb{N} \). Essa inequação expressa o fato de que o crescimento exponencial acaba por dominar de forma permanente o crescimento linear, um padrão que a indução captura com precisão: uma vez que a inequação vale em um dado passo, a natureza multiplicativa do lado esquerdo garante que ela continue valendo no passo seguinte.

Começamos pelo caso base. Para \( n = 0 \), temos \( 2^0 = 1 > 0 \), logo a inequação vale.

O passo indutivo prossegue da seguinte forma. Suponhamos que \( 2^k > k \) para algum \( k \in \mathbb{N} \). O objetivo é demonstrar que \( 2^{k+1} > k+1 \). Consideremos o lado esquerdo:

\[\begin{align} 2^{k+1} &= 2 \cdot 2^k \\\ &> 2k \\\ &= k + k \end{align} \]

Como \( k \geq 0 \), temos \( k + k \geq k + 1 \) para todo \( k \geq 1 \), e o caso \( k = 0 \) já está coberto pelo caso base. Portanto \( 2^{k+1} > k + 1 \), e pelo princípio da indução, a inequação vale para todo \( n \in \mathbb{N} \).

## Aplicações: progressão geométrica

Mostramos que, para qualquer número real \( r \neq 1 \) e todo \( n \in \mathbb{N} \):

\[\sum_{i=0}^{n} r^i = \frac{r^{n+1} - 1}{r - 1} \]

Essa identidade é a forma fechada da soma parcial de uma [progressão geométrica](<../geometric-sequence/>), e a indução oferece um caminho claro para sua verificação. Começamos pelo caso base. Para \( n = 0 \), o lado esquerdo resulta em \( r^0 = 1 \), e o lado direito resulta em:

\[\frac{r^1 - 1}{r - 1} = 1 \]

A fórmula vale para \( n = 0 \).


O passo indutivo prossegue da seguinte forma. Suponhamos que a fórmula vale para algum \( k \in \mathbb{N} \), isto é:

\[\sum_{i=0}^{k} r^i = \frac{r^{k+1} - 1}{r - 1} \]

Queremos mostrar que ela vale para \( k + 1 \). Partindo do lado esquerdo:

\[\begin{align} \sum_{i=0}^{k+1} r^i &= \sum_{i=0}^{k} r^i + r^{k+1} \\\\[6pt] &= \frac{r^{k+1} - 1}{r - 1} + r^{k+1} \end{align} \]

Combinando os dois termos sobre um denominador comum:

\[\begin{align} \frac{r^{k+1} - 1}{r - 1} + r^{k+1} &= \frac{r^{k+1} - 1 + r^{k+1}(r-1)}{r - 1} \\\\[6pt] &= \frac{r^{k+2} - 1}{r - 1} \end{align} \]

Esse é exatamente o lado direito da fórmula com \( n = k+1 \). Pelo princípio da indução, a identidade vale para todo \( n \in \mathbb{N} \).

## Referências selecionadas

  * **MIT, F. Gotti**. [Mathematical Induction](https://math.mit.edu/~fgotti/docs/Courses/C.%20Combinatorial%20Analysis/2.%20Mathematical%20Induction/Mathematical%20Induction.pdf)

  * **University of California, Berkeley, P. Vojta**. [Three Types of Induction](https://math.berkeley.edu/~vojta/115/ho2.pdf)

  * **McGill University, J. Labute**. [Axioms for Set Theory](https://www.math.mcgill.ca/labute/courses/240f05/Sets.pdf)
