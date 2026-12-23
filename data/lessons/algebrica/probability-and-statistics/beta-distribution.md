> Conteúdo adaptado de [Algebrica](https://algebrica.org/beta-distribution/), CC BY-NC 4.0

## Introdução à distribuição beta

A **distribuição beta** é uma distribuição de probabilidade contínua definida sobre o [intervalo](<../intervals/>) aberto \( (0, 1) \). Ela depende de dois números positivos, \( \alpha \) e \( \beta \), que determinam como a curva se inclina e como sua massa se distribui ao longo do intervalo. Como assume apenas valores entre 0 e 1, é frequentemente usada para descrever grandezas aleatórias que representam proporções, razões ou probabilidades, situações em que os resultados são naturalmente limitados a esses extremos. Em termos formais, a distribuição beta é definida pela seguinte função densidade de probabilidade:

\[B(x; \alpha, \beta) = \frac{x^{\alpha - 1}(1 - x)^{\beta - 1}}{B(\alpha, \beta)} \quad 0 < x < 1 \]

onde \( B(\alpha, \beta) \) é a função beta, relacionada à função gama por:

\[B(\alpha, \beta) = \frac{\Gamma(\alpha)\Gamma(\beta)}{\Gamma(\alpha + \beta)} \]

Portanto, a função densidade de probabilidade também pode ser escrita explicitamente em termos da função gama como:

\[B(x; \alpha, \beta) = \frac{\Gamma(\alpha + \beta)}{\Gamma(\alpha)\Gamma(\beta)} \, x^{\alpha - 1}(1 - x)^{\beta - 1} \]

com \( B(x; \alpha, \beta) = 0 \) para \( x \notin (0, 1) \). A própria função gama \( \Gamma(c) \) é definida, para todo \( c \in \mathbb{R}^+, \) pela seguinte representação [integral](<../definite-integrals/>):

\[\Gamma(c) = \int_{0}^{+\infty} x^{c - 1} e^{-x} \, dx \]

A função gama pode ser considerada uma extensão contínua do [fatorial](<../factorial/>), que é definido apenas para [números naturais](<../natural-numbers>), a todos os valores reais positivos.

## A forma da distribuição beta

A forma da distribuição beta depende dos valores de seus parâmetros \( \alpha \) e \( \beta \). Dependendo de sua magnitude, a distribuição pode assumir diversas formas: unimodal, em forma de U ou [monotônica](<../increasing-and-decreasing-functions/>). A distribuição atinge sua moda no ponto

\[x_0 = \frac{\alpha - 1}{\alpha + \beta - 2} \]

  * Se \( \alpha > 1 \) e \( \beta > 1 \), a distribuição tem uma moda em \( x_0 \), correspondente a um ponto de máximo da função densidade.
  * Se \( \alpha < 1 \) e \( \beta < 1 \), a função tem um [mínimo](<../maximum-minimum-and-inflection-points/>) no mesmo ponto.
  * Em todas as outras combinações de parâmetros, a distribuição é monotônica.
  * Quando \( \alpha = \beta \), a distribuição é [simétrica](<../even-and-odd-functions/>) em relação à reta vertical \( x = x_0 = \tfrac{1}{2} \).


A figura ilustra uma das possíveis formas da distribuição beta quando ambos os parâmetros \( \alpha \) e \( \beta \) são menores que 1 e iguais entre si. Nessa configuração, a distribuição assume uma forma característica em U, com a densidade tendendo ao infinito próximo às extremidades do intervalo \( (0, 1) \). É possível observar um ponto de mínimo localizado em \( x = x_0 \), correspondente ao menor valor da densidade de probabilidade dentro do [domínio](<../determining-the-domain-of-a-function/>).

![Forma típica em U da distribuição Beta com α < 1, β < 1 e α = β.
](/diagrams/algebrica/beta-distribution-1.png)

Um caso interessante ocorre quando os dois parâmetros são iguais, isto é, \( \alpha = \beta \), e ambos são maiores que 1. Nessa situação, a distribuição beta torna-se simétrica em relação à reta vertical \( x = \tfrac{1}{2} \) e assume uma forma unimodal (ou seja, uma curva com um único pico), em forma de sino, com um único pico central. À medida que os valores de \( \alpha \) e \( \beta \) aumentam, a curva torna-se progressivamente mais estreita e cada vez mais semelhante a uma [distribuição normal](<../normal-distribution>) centrada em torno de \( x = 0,5 \).

![À medida que α e β aumentam, a distribuição Beta se aproxima de uma curva normal centrada em 0,5.](/diagrams/algebrica/beta-distribution-2.png)

Para ser mais preciso, trata-se de uma aproximação [assintótica](<../asymptotes/>) que vale para valores grandes de \( \alpha \) e \( \beta \). Para parâmetros suficientemente grandes, a distribuição Beta pode ser aproximada por uma distribuição normal com:

\[\mu = \frac{\alpha}{\alpha + \beta} \] \[\sigma^2 = \frac{\alpha \beta}{(\alpha + \beta)^2 (\alpha + \beta + 1)} \]

No caso simétrico, em que \( \alpha = \beta = k \), temos:

\[\mu = \tfrac{1}{2} \quad \sigma^2 = \frac{1}{8(2k + 1)} \approx \frac{1}{16k} \]

Portanto, quando \( k \to \infty \):

\[\mathrm{B}(x; k, k) \approx \mathcal{N}\!\left(\tfrac{1}{2}, \tfrac{1}{8(k + 1)}\right) \]

## Características principais

  * \[\text{1. } \quad f(x) = \frac{x^{\alpha - 1}(1 - x)^{\beta - 1}}{B(\alpha, \beta)} \quad 0 \le x \le 1 \]

  * \[\text{2. } \quad \mu = E(X) = \frac{\alpha}{\alpha + \beta} \]

  * \[\text{3. } \quad \sigma^{2} = \mathrm{Var}(X) = \frac{\alpha \beta}{(\alpha + \beta)^{2}(\alpha + \beta + 1)} \]

  * \[\text{4. } \quad \sigma = \sqrt{\frac{\alpha \beta}{(\alpha + \beta)^{2}(\alpha + \beta + 1)}} \]


##### Cada expressão destaca uma propriedade fundamental da distribuição Beta, mostrando como sua forma depende dos parâmetros \(\alpha\) e \(\beta\), e como sua média e variabilidade refletem o equilíbrio entre esses dois parâmetros de forma.

## Média da distribuição beta

A [média](<../introduction-to-the-mean/>), ou [valor esperado](<../mean-or-expected-value-of-a-random-variable/>), de uma distribuição beta representa o valor médio de uma variável aleatória definida no intervalo \( (0, 1) \), dependendo dos parâmetros de forma \( \alpha \) e \( \beta \). Formalmente, a média é obtida a partir da definição geral do valor esperado:

\[\mu = E(X) = \int_{0}^{1} x \, B(x; \alpha, \beta) \, dx \]

Substituindo a função densidade de probabilidade da distribuição Beta, temos:

\[E(X) = \int_{0}^{1} x \, \frac{x^{\alpha - 1} (1 - x)^{\beta - 1}}{B(\alpha, \beta)} \, dx \]

que se simplifica para:

\[E(X) = \frac{1}{B(\alpha, \beta)} \int_{0}^{1} x^{\alpha} (1 - x)^{\beta - 1} \, dx \]

Reconhecendo que a integral do lado direito é ela própria a função Beta \( B(\alpha + 1, \beta) \), obtemos:

\[E(X) = \frac{B(\alpha + 1, \beta)}{B(\alpha, \beta)} \]

Usando a identidade que relaciona as funções Beta e Gama, obtemos:

\[B(\alpha, \beta) = \frac{\Gamma(\alpha)\Gamma(\beta)}{\Gamma(\alpha + \beta)} \]

Portanto, a média pode ser expressa como:

\[E(X) = \frac{\alpha}{\alpha + \beta} \]

##### Assim, a média da distribuição Beta depende apenas dos dois parâmetros de forma e expressa o equilíbrio entre eles.

## Variância da distribuição beta

A [variância](<../variance-and-covariance-of-a-random-variable/>) da distribuição beta mede o quanto se espera que a variável aleatória varie em torno de seu valor médio. Enquanto a média descreve a tendência central da distribuição, a variância quantifica sua dispersão, isto é, o quão concentrados ou dispersos estão os possíveis resultados dentro do intervalo \( (0, 1) \). Formalmente, a variância é definida como:

\[\sigma^2 = \mathrm{Var}(X) = E(X^2) - [E(X)]^2 \]

Partindo da função densidade de probabilidade da distribuição beta:

\[B(x; \alpha, \beta) = \frac{x^{\alpha - 1} (1 - x)^{\beta - 1}}{B(\alpha, \beta)} \]

a expressão pode ser reescrita como:

\[\begin{align} E(X^2) &= \int_{0}^{1} x^2 f(x; \alpha, \beta) \, dx \\\\ &= \frac{1}{B(\alpha, \beta)} \int_{0}^{1} x^{\alpha + 1} (1 - x)^{\beta - 1} \, dx \\\\[12 pt] &= \frac{B(\alpha + 2, \beta)}{B(\alpha, \beta)} \end{align} \]

Substituindo essa expressão e a média na fórmula, obtemos:

\[\sigma^2 = \frac{B(\alpha + 2, \beta)}{B(\alpha, \beta)} - \left(\frac{\alpha}{\alpha + \beta}\right)^2 \]

Usando a relação entre as funções beta e gama:

\[B(\alpha, \beta) = \frac{\Gamma(\alpha)\Gamma(\beta)}{\Gamma(\alpha + \beta)} \]

obtemos a expressão simplificada para a variância:

\[\sigma^2 = \frac{\alpha \beta} {(\alpha + \beta)^2 (\alpha + \beta + 1)} \]

##### Quando \( \alpha \) e \( \beta \) aumentam juntos, a variância diminui, fazendo com que a distribuição se torne mais concentrada em torno de sua média.

## Relação entre a distribuição beta e a distribuição uniforme

A [distribuição uniforme](<../uniform-distribution/>) pode ser considerada um caso especial da distribuição beta. Quando ambos os parâmetros são iguais a um, isto é, \( \alpha = \beta = 1 \), a função densidade de probabilidade da distribuição beta torna-se constante ao longo do intervalo \( (0, 1) \). No caso geral, a distribuição uniforme contínua definida sobre um intervalo \( (a, b) \) é dada por:

\[f(x) = \begin{cases} \dfrac{1}{b - a} & a < x < b \\\\[10pt] 0 & \text{otherwise} \end{cases} \]

Para \( a = 0 \) e \( b = 1 \), essa expressão se reduz a \( f(x) = 1 \), o que corresponde exatamente à distribuição \(B(1, 1)\). Nesse caso, os dois parâmetros da distribuição beta assumem os valores \( \alpha = 1 \) e \( \beta = 1 \), produzindo uma densidade de probabilidade constante ao longo do intervalo \(0, 1\).
