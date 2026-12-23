> Conteúdo adaptado de [Algebrica](https://algebrica.org/geometric-series/), CC BY-NC 4.0

## O que é uma série geométrica

A **série geométrica** é definida como a soma infinita:

\[\sum_{n=0}^{\infty} r^n \]

\( r \) é a razão comum, que define como cada termo é obtido multiplicando o anterior por \( r \). Se \( r = 0 \), a série geométrica converge e sua soma é 1, pois todos os termos após o primeiro são zero: \[\sum_{n=0}^{\infty} 0^n = 1 + 0 + 0 + \dots = 1 \]

Se \( r = 1 \), a série diverge, porque a sequência das somas parciais cresce sem limite: \[s_n = 1 + 1 + \dots + 1 = n + 1 \quad \rightarrow \quad \lim_{n \to \infty} s_n = \infty \]

##### Enquanto uma série geométrica se concentra na soma dos termos, ela é construída sobre a estrutura subjacente de uma [progressão geométrica](<../geometric-sequance>), uma lista ordenada em que cada termo é obtido multiplicando o anterior por uma razão constante.

A série geométrica é fundamental porque seu comportamento é bem compreendido e precisamente caracterizado. Como resultado, ela serve como modelo de referência para analisar séries mais complexas. Em particular, para [séries de termos positivos](<../series-with-positive-terms/>), a série geométrica pode ser usada em testes de comparação para determinar convergência ou divergência.

##### Se uma dada série puder ser limitada superior ou inferiormente por uma série geométrica, muitas vezes podemos deduzir a natureza da série por analogia.


A \( n \)-ésima soma parcial de uma [série](<../series>) geométrica com \( r \ne 0 \) e \( r \ne 1 \) é dada por:

\[S_n = \sum_{k=0}^{n} r^k = \frac{1 - r^{n+1}}{1 - r} \]

Esse resultado é obtido a partir de:

\[s_n = 1 + r + r^2 + r^3 + \dots + r^n \]

Multiplicando ambos os lados por \( r \), obtemos:

\[\begin{align} r \cdot s_n &= r(1 + r + r^2 + \dots + r^n) \\\\[0.5em] &= r + r^2 + r^3 + \dots + r^n + r^{n+1} \\\ &= 1+ r + r^2 + r^3 + \dots + r^n + r^{n+1} -1 \\\ \end{align} \]

No último termo da equação, somamos e subtraímos \( +1 \). Dessa forma, a expressão de \( 1 + \dots + r^n \) se torna \( s_n \). Substituindo os valores, obtemos:

\[\begin{align} r \cdot s_n &= s_n + r^{n+1} - 1 \\\\[0.5em] s_n (1 - r) &= 1 - r^{n+1} \end{align} \]

e, finalmente:

\[s_n = \frac{1 - r^{n+1}}{1 - r} \quad \text{para } r \ne 1 \]

##### A condição \( r \ne 1 \) é essencial; caso contrário, o denominador se anula e a fórmula fica indefinida.


Consideremos agora o caso em que \( |r| < 1 \). Nesse caso, a série geométrica converge, porque os termos ficam cada vez menores em valor absoluto. A soma infinita pode ser calculada usando a fórmula:

\[\sum_{n=0}^{\infty} r^n = \frac{1}{1 - r} \]

Esse resultado vale porque \( \lim_{n \to \infty} r^{n+1} = 0 \) quando \( |r| < 1 \), o que simplifica a fórmula da soma parcial:

\[s_n = \frac{1 - r^{n+1}}{1 - r} \quad \rightarrow \quad \lim_{n \to \infty} s_n = \frac{1}{1 - r} \]

Em geral, quando o índice começa em um valor \( n > 0 \), por exemplo \( \alpha \), a fórmula da soma da série geométrica se torna:

\[\sum_{n=\alpha}^{\infty} r^n = \frac{r^{\alpha}}{1 - r} \]


No caso em que \( r > 1 \), a série geométrica diverge. Isso acontece porque os termos \( r^n \) crescem cada vez mais à medida que \( n \to \infty \), e o mesmo ocorre com a sequência das somas parciais:

\[\lim_{n \to \infty} s_n = \lim_{n \to \infty} \sum_{k=0}^{n} r^k = \infty \]

Como os termos não tendem a zero e sua soma cresce sem limite, a série não tem limite finito e, portanto, diverge.


Finalmente, no caso em que \( r \leq -1 \), o limite de \( s_n \) não existe, e a série é indeterminada. Isso acontece porque os termos \( r^n \) alternam de sinal e crescem em magnitude, fazendo com que as somas parciais \( s_n \) oscilem sem se aproximar de nenhum valor finito. Como resultado, a série não converge nem diverge para o infinito, mas simplesmente não tem limite algum. Por exemplo, se \( r = -2 \), os termos se tornam:

\[1 - 2 + 4 - 8 + 16 - \dots \]

e a sequência das somas parciais flutua cada vez mais sem se estabilizar, tornando a série divergente de forma oscilatória e ilimitada.


Portanto, podemos concluir que a série:

  * converge se \( |r| < 1 \) e sua soma é \( \dfrac{1}{1 - r} \) quando o índice começa em um valor \(n = 0\), ou \( \dfrac{r^\alpha}{1 - r}\) quando o índice começa em um valor \(n > 0\);
  * diverge para \( +\infty \) se \( r \geq 1 \);
  * é indeterminada se \( r \leq -1 \).


## Exemplo

Vamos estudar o comportamento da seguinte série geométrica e calcular sua soma.

\[\sum_{n=0}^{\infty} \frac{3^n + 4^n}{5^n}\]


Pela linearidade do somatório, podemos reescrever a série como a soma de duas séries geométricas:

\[\sum_{n=0}^{\infty} \left( \frac{3}{5} \right)^n + \sum_{n=0}^{\infty} \left( \frac{4}{5} \right)^n\]

Observamos que a razão comum de ambas as séries é \(< 1\), portanto, pelas propriedades das séries geométricas, ambas as séries convergem. Vamos agora calcular a soma. Lembremos que a soma de uma série geométrica é dada por:

\[\sum_{n=0}^{\infty} r^n = \frac{1}{1 - r} \]

Temos:

\[\sum_{n=0}^{\infty} \left( \frac{3}{5} \right)^n = \frac{1}{1 - \frac{3}{5}} = \frac{1}{\frac{2}{5}} = \frac{5}{2}\]

\[\sum_{n=0}^{\infty} \left( \frac{4}{5} \right)^n = \frac{1}{1 - \frac{4}{5}} = \frac{1}{\frac{1}{5}} = 5\]

Somando os dois valores, obtemos:

\[\frac{5}{2} + 5 = \frac{15}{2}\]

Portanto, a série converge e sua soma é: \[\frac{15}{2} \]

##### As séries geométricas estão entre as mais fáceis de trabalhar, pois sua convergência é simples de determinar e sua soma pode ser calculada quando elas convergem.

## Determine a natureza das seguintes séries e calcule sua soma.

  * \[\text{1. } \quad \sum_{n=1}^{\infty} \left( \sqrt{3} \right)^n\] [solução](<../tests/geometric-series/#s1>)

  * \[\text{2. } \quad \sum_{n=1}^{\infty} \left( 3k + 2 \right)^n \] [solução](<../tests/geometric-series/#s2>)

  * \[\text{3. } \quad \sum_{n=1}^{\infty} \left( 1 - 2 \cos x \right)^n \] [solução](<../tests/geometric-series/#s3>)


##### As séries propostas foram cuidadosamente elaboradas para ajudá-lo a consolidar sua compreensão das séries infinitas. Tente analisar seu comportamento e calcular suas somas por conta própria antes de verificar as soluções fornecidas.

## Glossário

  * Série geométrica: uma soma de termos em que cada termo é obtido multiplicando o anterior por uma razão constante.

  * Progressão geométrica: uma lista ordenada de números em que cada termo após o primeiro é encontrado multiplicando o anterior por um número fixo e não nulo chamado de razão comum.

  * Razão comum \( r \): o valor constante pelo qual cada termo de uma série ou progressão geométrica é multiplicado para obter o próximo termo.

  * Testes de comparação: métodos usados para determinar a convergência ou divergência de uma série comparando-a com uma série conhecida como convergente ou divergente, como uma série geométrica.

  * Oscilação: o comportamento de uma sequência de somas parciais que flutua sem se estabilizar em um valor específico.
