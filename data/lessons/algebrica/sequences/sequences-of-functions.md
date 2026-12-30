> Conteúdo adaptado de [Algebrica](https://algebrica.org/sequences-of-functions/), CC BY-NC 4.0

## Introdução

Imagine que você tem uma lista de diferentes [funções](<../functions>), em que cada função da lista está associada a um número \(n = 1, 2, 3… \in \mathbb{N} \). Assim, para cada \(n\), você obtém uma função diferente, e essa lista ordenada de funções é essencialmente o que chamamos de [sequência](<../sequences>) de funções. Em termos formais, seja \( A \subseteq \mathbb{R} \) um subconjunto não vazio e suponha que, para cada \( n \in \mathbb{N} \), tenhamos uma função \( f_n: A \rightarrow \mathbb{R} \). Dizemos então que \( (f_n) = (f_1, f_2, f_3, \dots) \) é uma **sequência de funções** em \( A. \)


Vamos considerar um exemplo prático simples. Seja \( (f_n) \) uma sequência de funções, com \(n \in \mathbb{N}_0\) e \( x \in \mathbb{R} \), definida por:

\[f_n(x) = \frac{x}{n+1} \]

Trata-se de uma família de funções em que cada função é linear, e o coeficiente angular diminui à medida que \(n\) aumenta. Para \(n = 0, 1, 2, 3, …\), temos:

\[\begin{aligned} f_0(x) &= \frac{x}{0+1} = x \\\\[0.5em] f_1(x) &= \frac{x}{1+1} = \frac{x}{2} \\\\[0.5em] f_2(x) &= \frac{x}{2+1} = \frac{x}{3} \\\\[0.5em] f_3(x) &= \frac{x}{3+1} = \frac{x}{4} \\\\[0.5em] \vdots \end{aligned} \]

Assim, a sequência de funções é:

\[(f_n) = \left( x, \frac{x}{2}, \frac{x}{3}, \frac{x}{4}, \dots \right) \]

Graficamente, essa situação pode ser observada da seguinte forma:

![](/diagrams/algebrica/sequence-functions-1.png)

O gráfico mostra como, à medida que o índice \(n\) aumenta, o coeficiente angular da reta \(f_n(x)\) diminui progressivamente. Isso reflete o fato de que a função se achata em direção à função nula \(f(x) = 0\) para todo \(x\). Em outras palavras, a sequência de funções \(f_n(x)\) converge pontualmente para a função nula quando \(n\) tende ao infinito.

## Convergência pontual

Seja \( \lbrace f_n(x) \rbrace \) uma sequência de funções definida em um [domínio](<../determining-the-domain-of-a-function/>) comum \( A \subseteq \mathbb{R} \), com \( n \in \mathbb{N} \). Dizemos que a sequência \( \lbrace f_n(x) \rbrace \) converge pontualmente em um conjunto \( C \subseteq A \) se, para todo \( x \in C \), a sequência numérica \( \lbrace f_n(x) \rbrace \) converge. Nesse caso, a função [limite](<../limits>) \( f(x) \) é definida por:

\[f(x) = \lim_{n \to +\infty} f_n(x) \quad \forall \, x \in C \]

O conjunto \( C \) é chamado de conjunto de **convergência pontual** da sequência \( {f_n(x)} \).


A convergência pontual também pode ser expressa da seguinte forma. Seja \((f_n)\) uma sequência de funções definida em um conjunto \(A\). Então \((f_n)\) converge pontualmente para \(f : A \to \mathbb{R}\) se e somente se \(\forall \, x \in A\) e \(\forall \varepsilon > 0\) existe \(K \in \mathbb{N} \) tal que:

\[|f_n(x) - f(x)| < \varepsilon \quad \forall \; n \geq K\]

##### Em outras palavras, para cada ponto fixado \( x \), podemos tornar \( f_n(x) \) tão próximo quanto quisermos de \( f(x) \) escolhendo \( n \) suficientemente grande. O índice \( K \) necessário para atingir a precisão desejada pode variar dependendo de \( x \) e \( \varepsilon \).


Consideremos a sequência de funções discutida anteriormente:

\[f_n(x) = \frac{x}{n+1}, \quad x \in \mathbb{R}, \quad n \in \mathbb{N}_0 \]

Vamos examinar o que acontece para cada \(x\) quando \(n \to \infty\). Se fixarmos um \(x\) genérico, por exemplo \(x = 2\), a sequência associada é:

\[\begin{aligned} f_0(2) &= 2 \\\\[0.5em] f_1(2) &= 1 \\\\[0.5em] f_2(2) &= \frac{2}{3} \\\\[0.5em] f_3(2) &= \frac{2}{4} \\\\[0.5em] &\vdots \end{aligned} \]

Essa sequência de números tende a zero quando \(n \to \infty\). Em geral, para todo \(x \in \mathbb{R}\):

\[\lim_{n \to \infty} f_n(x) = \lim_{n \to \infty} \frac{x}{n+1} = 0 \]

Portanto, a função limite é:

\[f(x) = 0 \quad \forall \, x \in \mathbb{R} \]

Pela unicidade dos limites de sequências de números reais, o limite pontual de uma sequência de funções \( (f_n) \) é único.

## Exemplo

Vamos estudar o comportamento da seguinte sequência de funções no intervalo \(-1 < x < 1\):

\[f_n(x) = x^n \]

Para um valor fixado de \(x\) nesse intervalo, sabemos que o [valor absoluto](<../absolute-value>) de \(x\) é menor que 1, ou seja, \(|x| < 1\). Isso significa que estamos considerando [potências](<../powers>) de um número menor que 1 em valor absoluto. Pelas propriedades dos [expoentes](<../exponential-function>), quando a base tem valor absoluto menor que 1, a sequência \(x^n\) tende a zero quando \(n\) tende ao infinito:

\[\lim_{n \to \infty} x^n = 0 \]

A sequência de potências de um número real \(x\) com \(|x| < 1\) converge para zero.

Portanto, para todo \(x\) no intervalo \(-1 < x < 1\), a sequência de funções \(f_n(x) = x^n\) converge pontualmente para a função nula.

\[f(x) = 0 \quad \forall \, x \in (-1,1) \]

## Consequências da convergência pontual

Seja \( {f_n} \) uma sequência de funções \( f_n : A \to \mathbb{R} \) que converge pontualmente para uma função \( f : A \to \mathbb{R} \). Valem as seguintes propriedades:

  * Se cada \( f_n(x) \geq 0 \) para todo \( x \in A \), então \( f(x) \geq 0 \) para todo \( x \in A \). Na prática, se cada função \(f_n(x)\) é não negativa em \(A\), então a função limite \(f(x)\) também será não negativa em \(A\). Isso reflete o fato de que o limite de uma sequência de números reais não negativos não pode ser negativo.

  * Se cada \( f_n \) é não decrescente em \( A \), então \( f \) é não decrescente em \( A \). Consequentemente, se cada função \(f_n\) é não decrescente em \(A\), então a função limite \(f\) também será não decrescente em \(A\). Em outras palavras, a propriedade de monotonicidade é preservada sob convergência pontual.


## Convergência uniforme

Seja \( (f_n) \) uma sequência de funções definida em um conjunto \( A \subseteq \mathbb{R} \). Dizemos que \( (f_n) \) **converge uniformemente** em \( A \) para a função \( f : A \to \mathbb{R} \) se, para qualquer \( \varepsilon > 0 \), existe um [número natural](<../natural-numbers/>) \( K \) tal que, para todo \( n \geq K \) e todo \( x \in A \), vale a seguinte desigualdade:

\[|f_n(x) - f(x)| < \varepsilon \]

Se \( (f_n) \) converge uniformemente para \( f \), então \( (f_n) \) também converge pontualmente para \( f. \)


Consideremos a sequência de funções:

\[f_n(x) = \frac{x}{n}, \quad x \in [0,1], \quad n \in \mathbb{N}. \]

Para cada \(x\) fixado no intervalo \([0,1]\), temos:

\[\lim_{n \to \infty} f_n(x) = 0 \]

Isso significa que a sequência \(f_n(x)\) converge pontualmente para a função (f(x) = 0). Vamos agora verificar se a convergência é uniforme em \([0,1]\). Calculamos a diferença entre \(f_n(x)\) e a função limite \(f(x)\):

\[|f_n(x) - f(x)| = \left| \frac{x}{n} - 0 \right| = \frac{x}{n} \]

O valor máximo dessa diferença no intervalo \([0,1]\) é:

\[\sup_{x \in [0,1]} |f_n(x) - f(x)| = \frac{1}{n} \]

Dado qualquer \(\varepsilon > 0\), podemos escolher \(N\) tal que:

\[\frac{1}{N} < \varepsilon \]

Portanto, para todo \(n \geq N\) e para todo \(x \in [0,1]\), temos:

\[|f_n(x) - f(x)| < \varepsilon \]

Isso confirma que a sequência de funções \(f_n(x) = \frac{x}{n}\) converge uniformemente para a função limite \(f(x) = 0\) no intervalo \([0,1]\).
