> Conteúdo adaptado de [Algebrica](https://algebrica.org/convergent-and-divergent-sequences/), CC BY-NC 4.0

## Comportamento de uma sequência

Introduzimos as [sequências](<../sequences>) como uma coleção ordenada de elementos, cada um associado a uma posição específica indexada por um [número natural](<../types-of-numbers>). A cada sequência \( (a_n)_{n \in \mathbb{N}} \), associa-se um comportamento de seus termos \( a_n \) que descreve como eles evoluem à medida que o índice \( n \) aumenta. Analisar esse comportamento ajuda a determinar se a sequência converge para um [limite](<../limits>) finito, diverge para o infinito ou exibe um padrão oscilante.

## Sequência convergente

Diz-se que uma sequência \( (a_n)_{n \in \mathbb{N}} \) é **convergente para o limite** \( \ell \in \mathbb{R} \) se, para todo \( \varepsilon > 0 \), existe \( n_0 \in \mathbb{N} \) tal que:

\[|a_n - \ell| < \varepsilon \quad \text{para todo } n \geq n_0. \]

Nesse caso, escrevemos:

\[\lim_{n \to +\infty} a_n = \ell \quad \text{ou} \quad a_n \to \ell \quad \text{quando } n \to +\infty. \]

Em outras palavras, isso significa que os termos da sequência se aproximam cada vez mais do número \( \ell \) à medida que \( n \) cresce. Por mais estreita que seja a margem \( \varepsilon \), a partir de um certo índice todos os termos permanecerão dentro dessa distância de \( \ell \). Por exemplo, considere a seguinte sequência: \[a_n = \left( \frac{1}{n}\right)_{n\geq} = \left(1, \frac{1}{2}, \frac{1}{3}, \ldots \right) \]

![Sequência convergente.](/diagrams/algebrica/sequences-conv-1.png)

À medida que \( n \) aumenta, os termos tornam-se cada vez menores, aproximando-se de zero. Este é um exemplo clássico de uma sequência que converge para 0. Diz-se que uma sequência é **infinitesimal** quando seus termos se aproximam arbitrariamente de zero à medida que o índice cresce e:

\[\lim_{n \to +\infty} a_n = 0. \]

O limite de uma sequência \( (a_n)_{n \in \mathbb{N}} \), se existir, é único.

## Exemplo

Vamos considerar a sequência definida por:

\[a_n = \frac{n}{n + 2} \]

Nosso objetivo é demonstrar que essa sequência converge para 1 quando \( n \to +\infty \), usando a definição formal de convergência.


Para provar isso, devemos mostrar que, para todo \( \varepsilon > 0 \), existe um número natural \( n_0 \) tal que, para todo \( n \geq n_0 \):

\[\left| \frac{n}{n + 2} - 1 \right| < \varepsilon \]

Vamos simplificar a expressão do valor absoluto:

\[\left| \frac{n}{n + 2} - 1 \right| = \left| \frac{-2}{n + 2} \right| = \frac{2}{n + 2}. \]

Agora, queremos:

\[\frac{2}{n + 2} < \varepsilon \]

Resolvendo a inequação:

\[n + 2 > \frac{2}{\varepsilon} \quad \Rightarrow \quad n > \frac{2}{\varepsilon} - 2 \]

Assim, podemos definir:

\[n_0 = \left\lceil \frac{2}{\varepsilon} - 2 \right\rceil \]

A partir desse ponto, todo termo da sequência permanece a uma distância \( \varepsilon \) do limite 1. Portanto, por definição:

\[\lim_{n \to +\infty} \frac{n}{n + 2} = 1. \]

## Sequência divergente

Diz-se que uma sequência \( (a_n)_{n \in \mathbb{N}} \) é **divergente** se não converge para um limite finito. Isso pode ocorrer das seguintes maneiras.

Uma sequência diverge para \( +\infty \) se, para todo \( M > 0 \), existe um índice \( n_0 \in \mathbb{N} \) tal que  
\[a_n > M \quad \text{para todo } n \geq n_0 \] Nesse caso, escrevemos: \[\lim_{n \to +\infty} a_n = +\infty \quad \text{ou} \quad a_n \to +\infty \text{ quando } n \to +\infty \]


Uma sequência diverge para \( -\infty \) se, para todo \( M < 0 \), existe um índice \( n_0 \in \mathbb{N} \) tal que  
\[a_n < M \quad \text{para todo } n \geq n_0 \] Nesse caso, escrevemos: \[\lim_{n \to +\infty} a_n = -\infty \quad \text{ou} \quad a_n \to -\infty \text{ quando } n \to +\infty \]

## Sequência limitada

Uma sequência limitada é uma sequência de números cujos termos permanecem sempre dentro de um intervalo fixo e finito, por maior que o índice se torne. Em termos formais, seja \( {a_n} \) uma sequência. Dizemos que a sequência é limitada se existe uma constante \( M > 0 \) tal que:

\[|a_n| \leq M \quad \forall n \in \mathbb{N} \]

Dizemos que uma sequência \( {a_n} \) é limitada superiormente se existe uma constante \( M \in \mathbb{R} \) tal que:

\[a_n \leq M \quad \forall n \in \mathbb{N} \]

Dizemos que a sequência é limitada inferiormente se existe uma constante \( M \in \mathbb{R} \) tal que:

\[a_n \geq M \quad \forall n \in \mathbb{N} \]

## Sequência oscilante

As sequências oscilantes são um tipo especial de sequência limitada. Consideremos a sequência:

\[(a_n)_{n \in \mathbb{N}} = ((-1)^n)_{n \in \mathbb{N}} = (+1, -1, +1, -1, +1, -1, \dots) \]

À medida que o índice \(n\) aumenta, os termos da sequência alternam consistentemente entre \(+1\) e \(-1\). Esse tipo de sequência não se aproxima de nenhum valor finito e é chamada de **sequência oscilante**. Ela não converge para um limite finito, nem diverge para \( +\infty \) ou \( -\infty \), e seus termos continuam a flutuar entre valores diferentes

![Sequência oscilante.](/diagrams/algebrica/sequences-conv-2.png)

## Sequência geométrica

Consideremos um exemplo de sequência, chamada [sequência geométrica](<../geometric-sequence/>), que pode exibir comportamentos diferentes dependendo do número real fixo \( q \). Em geral, uma sequência numérica é chamada de progressão geométrica quando a razão entre cada termo e o anterior é constante. Mais precisamente, uma sequência geométrica é definida da seguinte forma:

\[a_n := q^n \]

Ela exibe o seguinte comportamento:

  * Diverge para \( +\infty \) se \( q > 1 \).
  * É constante (isto é, \( a_n = a_0 \) para todo \( n \in \mathbb{N} \)) se \( q = 1 \), e portanto \(\lim_{n \to +\infty} a_n = a_0 = 1.\)
  * É infinitesimal se \( |q| < 1 \), ou seja, os termos se aproximam de zero.
  * É oscilante (irregular) se \( q \leq -1 \), devido à alternância de sinais e ao crescimento ilimitado.


![](/diagrams/algebrica/sequences-conv-3.png)

Como mostra o gráfico, quando \( q = 2 \), os valores da sequência geométrica \( a_n = q^n \) crescem [exponencialmente](<../exponential-function>). À medida que \( n \) aumenta, cada termo dobra o anterior, levando a um rápido aumento de magnitude.

##### Observe mais de perto a diferença entre uma [progressão aritmética](<../arithmetic-sequence>) e uma progressão geométrica para entender melhor como suas estruturas e padrões de crescimento diferem.
