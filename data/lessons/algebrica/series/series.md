> Conteúdo adaptado de [Algebrica](https://algebrica.org/series/), CC BY-NC 4.0

## O que é uma série

O conceito de **série** está intimamente ligado ao de [sequências](<../sequences>) infinitas de [números reais](<../types-of-numbers>), tendo como objetivo principal estudar o comportamento de sua soma infinita. Isso envolve determinar se a soma se aproxima de um [limite](<../limits>) finito (convergência) ou cresce sem limite (divergência). Do ponto de vista formal, seja \(\lbrace a_n \rbrace_{n \in \mathbb{N}}\) uma sequência de números reais. Definimos as somas parciais da sequência da seguinte forma:

\[\begin{align} s_1 &= a_1\\\\[0.5em] s_2 &= a_1 + a_2 \\\\[0.5em] s_3 &= a_1 + a_2 + a_3 \\\\[0.5em] \vdots \\\\[0.5em] s_n &= a_1 + a_2 + \cdots + a_n \end{align} \]

A sequência \({s_n}\), com \(n \geq 1 \), é chamada de sequência das somas parciais, e cada termo é dado por:

\[s_n = \sum_{k=1}^{n} a_k \]

Uma série de termo geral \(a_k\) é definida como a expressão formal:

\[\sum_{k=1}^{\infty} a_k \]

## Natureza de uma série

A natureza de uma série é determinada analisando o limite de sua sequência de somas parciais:

\[\lim_{n \to \infty} s_n = \lim_{n \to \infty} \sum_{k=1}^{n} a_k \]

  * Se o limite existe e é finito, diz-se que a série \(\sum a_n\) converge. Nesse caso, o valor do limite é chamado de soma da série.
  * Se o limite é \(+\infty\) ou \(-\infty\), diz-se que a série \(\sum a_n\) diverge.
  * Em todos os outros casos, como quando o limite não existe ou oscila, a série \(\sum a_n\) é considerada indeterminada.


Diz-se que uma série \(\sum a_k\) **converge absolutamente** se a série de [valores absolutos](<../absolute-value>) \(\sum |a_k|\) também converge. Ou seja, a convergência não é afetada pelos sinais dos termos.

##### A expressão “soma de uma série” é um termo convencional: como estão envolvidos infinitos termos, não se trata de uma soma finita no sentido tradicional, mas do limite da sequência das somas parciais.

Alterar um número finito de termos da série não afeta sua convergência ou divergência. Ou seja, duas séries que diferem apenas por um número finito de termos têm a mesma natureza de convergência. No entanto, elas não têm necessariamente a mesma soma.

## Condição necessária para a convergência

Suponha que a série \(\sum_{n=1}^{\infty} a_n\) seja convergente. Como discutido acima, isso significa que a sequência das somas parciais converge para um limite finito. Uma condição necessária para a convergência é:

\[\lim_{n \to \infty} a_n = 0 \]

Em outras palavras, o termo geral da série deve tender a zero. No entanto, essa condição não é suficiente: o fato de \(a_n \to 0\) não garante que a série converge.


Essa propriedade pode ser demonstrada analisando a sequência das somas parciais \({s_n}\), em que:

\[s_n = \sum_{k=1}^{n} a_k \]

Por definição, se a série converge, essa sequência deve tender a um limite finito. Seja \(S\) a soma da série; então:

\[S = \lim_{n \to \infty} s_n = \lim_{n \to \infty} s_{n-1} \]

Como tanto \(s_n\) quanto \(s_{n-1}\) convergem para o mesmo limite \(S\), a diferença entre somas parciais consecutivas deve tender a zero:

\[\lim_{n \to \infty} (s_n - s_{n-1}) = \lim_{n \to \infty} a_n = S - S = 0 \]

## Propriedades lineares das séries

Seja \(\sum_{k=1}^{\infty} a_k\) uma série convergente, e seja \(\lambda \in \mathbb{R}\), \(\lambda \ne 0\). Então a série \(\sum_{k=1}^{\infty} \lambda a_k\) também converge, e sua soma é:

\[\sum_{k=1}^{\infty} \lambda a_k = \lambda \sum_{k=0}^{\infty} a_k \]


Se ambas as séries \(\sum_{k=1}^{\infty} a_k\) e \(\sum_{k=1}^{\infty} b_k\) convergem, então sua soma termo a termo também define uma série convergente:

\[\sum_{k=1}^{\infty} (a_k + b_k) \]

Além disso, a soma da série resultante é igual à soma das séries individuais:

\[\sum_{k=1}^{\infty} (a_k + b_k) = \sum_{k=1}^{\infty} a_k + \sum_{k=1}^{\infty} b_k \]

## Séries conhecidas

Considere a seguinte série:

\[\sum_{n=1}^{\infty} \frac{1}{n} = 1 + \frac{1}{2} + \frac{1}{3} + \cdots + \frac{1}{n} + \cdots \]

A série é chamada de série harmônica, e é divergente.


A série a seguir é chamada de [série harmônica generalizada](<../harmonic-series>):

\[\sum_{n=1}^{\infty} \frac{1}{n^p} = 1 + \frac{1}{2^p} + \frac{1}{3^p} + \cdots + \frac{1}{n^p} + \cdots, \quad p \in \mathbb{R} \]

A convergência da série depende do valor de \(p\):

  * Se \(p > 1\) a série converge.
  * Se \(p \leq 1\) a série diverge.


Considere a [série geométrica](<../geometric-series/>) de razão \(q\):

\[\sum_{n=0}^{\infty} q^n = 1 + q + q^2 + q^3 + \cdots + q^n + \cdots \]

A convergência da série depende do valor de \(q\):

  * Se \(-1 < q < 1\), a série converge.
  * Se \(q \geq 1\), a série diverge.
  * Se \(q \leq -1\), a série é irregular (diverge ou oscila).


Considere a seguinte série, conhecida como série telescópica:

\[\sum_{n=1}^{\infty} \frac{1}{n(n+1)} = \frac{1}{2} + \frac{1}{6} + \cdots + \frac{1}{n(n+1)} + \cdots = 1 \]

Essa série é convergente.

## Glossário

  * Série: o limite da soma dos termos de uma sequência.

  * Sequência: uma lista ordenada de números.

  * Somas parciais \( s_n \): a soma dos primeiros \( n \) termos de uma sequência.

  * Convergência: uma série converge se o limite de sua sequência de somas parciais é um número finito.

  * Convergir absolutamente: uma série \( \sum a_k \) converge absolutamente se a série de valores absolutos \( \sum |a_k| \) converge.

  * Divergência: uma série diverge se o limite de sua sequência de somas parciais é \( +\infty \) ou \( -\infty \).

  * Indeterminada: uma série é indeterminada se o limite de sua sequência de somas parciais não existe ou oscila.

  * Soma da série: o limite finito da sequência de somas parciais de uma série convergente.

  * Termo geral \( a_n \) ou \( a_k \): a fórmula ou expressão que define cada termo de uma sequência ou série.
