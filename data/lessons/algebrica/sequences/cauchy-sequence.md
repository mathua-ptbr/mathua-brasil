> Conteúdo adaptado de [Algebrica](https://algebrica.org/cauchy-sequence/), CC BY-NC 4.0

## O que é uma sequência de Cauchy

Uma **sequência de Cauchy** é um tipo especial de [sequência](<../sequences>) em que, à medida que se avança, os termos ficam cada vez mais próximos uns dos outros. Não importa qual é o [limite](<../limits>) nem mesmo se você o conhece: o que importa é que a diferença entre os termos se torna cada vez menor. Essa ideia é importante porque nos ajuda a entender se uma sequência está se comportando de maneira estável, mesmo antes de saber exatamente para onde ela está tendendo. Em termos formais:


Seja \( {a_n} \) uma sequência. Então \( {a_n} \) é uma sequência de Cauchy se, e somente se, for convergente. Em outras palavras, vale a seguinte condição:

\[\forall \varepsilon > 0 \quad \exists \nu \in \mathbb{N} : \quad |a_n - a_m| < \varepsilon \quad \forall n, m > \nu \]

##### Esse critério também se aplica a [séries](<../series>) e nos permite provar a [convergência](<../cauchy-convergence-criterion-series/>) sem conhecer o valor exato da soma. Em vez de calcular um limite, verificamos se os termos da sequência de somas parciais ficam arbitrariamente próximos uns dos outros.


Uma sequência da forma \( a_n = \frac{1}{n} \) é uma sequência de Cauchy, em que os valores ficam cada vez mais próximos uns dos outros à medida que ( n ) aumenta. Quando representada em um gráfico, ela mostra:

  * uma curva que parte de \( a_1 = 1 \) e decresce rapidamente,
  * pontos que se tornam cada vez mais densos próximos de zero,
  * a distância entre quaisquer dois termos \( a_n \) e \( a_m \), para \( n \) e \( m \) grandes, torna-se cada vez menor.


![Sequência convergente.](/diagrams/algebrica/sequences-conv-1.png)

À medida que \( n \) aumenta, os termos ficam cada vez menores, aproximando-se de zero. Este é um exemplo clássico de sequência que converge para 0.


Outro exemplo de sequência de Cauchy é dado pela sequência definida como:

\[a_n = 1 + \frac{1}{2} + \frac{1}{4} + \dots + \frac{1}{2^n} \]

Esta é a soma dos primeiros \( n \) termos de uma progressão geométrica de razão \( \frac{1}{2} \). Essa sequência é uma sequência de Cauchy porque:

  * Os termos ficam cada vez mais próximos uns dos outros.
  * Cada novo termo acrescenta cada vez menos à soma total.
  * A distância entre \( a_n \) e \( a_m \) (para \( m > n \)) torna-se extremamente pequena, já que você está apenas somando valores como:  
\( \begin{align}\\\\[0.5em]\dfrac{1}{2^{n+1}}, \dfrac{1}{2^{n+2}}, \dots \end{align}\)


![](/diagrams/algebrica/cauchy-sequence-1.png)

No limite, essa sequência converge para 2, reforçando que ela é tanto uma sequência de Cauchy quanto convergente.

##### Em geral, uma sequência numérica é chamada de [progressão geométrica](<../sequences>) quando a razão entre cada termo e o anterior é constante

## Teorema

Toda sequência convergente \( (x_n)_n \) é uma sequência de Cauchy.

##### Uma sequência de Cauchy nos permite detectar a convergência apenas com base em quão próximos os termos ficam uns dos outros, sem precisar conhecer o limite real. Em espaços completos como os números reais, essa consistência interna é suficiente para garantir que a sequência converge.


De fato, seja \( (x_n) \) uma sequência convergente em \( \mathbb{R} \), e seja \( L \in \mathbb{R} \) seu limite. Pela definição de convergência, temos:

\[\forall \varepsilon > 0, \ \exists N \in \mathbb{N} \ \text{tal que} \ |x_n - L| < \frac{\varepsilon}{2} \quad \forall \, n \geq N \]

Agora, para quaisquer \( n, m \geq N \), aplicamos a desigualdade triangular:

\[|x_n - x_m| = |x_n - L + L - x_m| \leq |x_n - L| + |x_m - L| < \frac{\varepsilon}{2} + \frac{\varepsilon}{2} = \varepsilon \]

Assim, temos:

\[\forall \varepsilon > 0, \ \exists N \in \mathbb{N} \ \text{tal que} \ |x_n - x_m| < \varepsilon \quad \forall \, n, m \geq N \]

Esta é exatamente a definição de sequência de Cauchy. Portanto, toda sequência convergente é uma sequência de Cauchy.

## Teorema

Toda sequência de Cauchy \( (x_n) \) também é uma [sequência limitada](<../convergent-and-divergent-sequences/>). De fato, por definição, se \( (x_n) \) é uma sequência de Cauchy, então:

\[\forall \varepsilon > 0, \ \exists N \in \mathbb{N} \ \text{tal que} \ |x_n - x_m| < \varepsilon \quad \forall n, m \geq N \]

Vamos escolher \( \varepsilon = 1 \). Então existe \( N \in \mathbb{N} \) tal que:

\[|x_n - x_m| < 1 \quad \forall n, m \geq N \]

Fixemos \( m = N \), assim obtemos:

\[|x_n - x_N| < 1 \Rightarrow |x_n| \leq |x_N| + 1 \quad \forall n \geq N \]

Agora definimos:

\[M_1 := \max{|x_0|, |x_1|, \dots, |x_{N-1}|}, \quad M_2 := |x_N| + 1 \]

Seja:

\[M := \max{M_1, M_2} \Rightarrow |x_n| \leq M \quad \forall n \in \mathbb{N} \]

Portanto, a sequência \( (x_n) \) permanece inteiramente dentro de um intervalo finito e, assim, é limitada.
