> Conteúdo adaptado de [Algebrica](https://algebrica.org/continuous-random-variables/), CC BY-NC 4.0

## Definição de uma variável aleatória contínua

Uma **variável aleatória contínua** é uma função que associa um número real a cada elemento de um espaço amostral contínuo. Diferentemente das [variáveis aleatórias discretas](<../discrete-random-variables>), ela pode assumir infinitos valores dentro de um dado intervalo. Formalmente, uma variável aleatória contínua é uma função:

\[X : \Omega \to \mathbb{R} \]

em que \( \Omega \) é um espaço amostral contínuo composto por infinitos resultados que podem variar de forma suave. Nesse caso, as probabilidades não são atribuídas a valores individuais, mas a intervalos de valores, e são determinadas por meio de uma função densidade de probabilidade.


Uma variável aleatória contínua tem a propriedade especial de que a probabilidade de ela assumir qualquer valor preciso é zero.

\[P(X = x_0) = 0 \]

O que importa, em vez disso, é a probabilidade de a variável estar dentro de um determinado intervalo de valores. Em geral, portanto, quando \( X \) é uma variável aleatória contínua, a probabilidade de ela assumir qualquer valor específico é zero, e temos:

\[P(a < X \le b) = P(a < X < b) + P(X = b) \]

Como \(P(X = b) = 0\), temos:

\[P(a < X \le b) = P(a < X < b) \]

##### Isso significa que, para variáveis aleatórias contínuas, os extremos exatos do intervalo são insignificantes. A probabilidade permanece a mesma, quer os limites sejam incluídos ou não.

## Probabilidade a partir da função densidade

Para determinar a distribuição de probabilidade de uma variável aleatória contínua \( X \) dentro de um intervalo geral \((a, b)\), é necessário calcular a seguinte [integral definida](<../definite-integrals/>):

\[P(a < X < b) = \int_a^b f(x)\,dx \]

A probabilidade resultante corresponde à área sob a curva da função densidade de probabilidade \( f(x) \) entre os limites \( a \) e \( b \).

![](/diagrams/algebrica/continuous-random-vars-1.png)


Para descrever uma distribuição de probabilidade contínua, usamos uma **função densidade de probabilidade** \( f(x) \). Essa função define como a probabilidade está distribuída ao longo dos possíveis valores da variável aleatória \( X \). Uma função \( f(x) \) é uma função densidade de probabilidade válida se satisfizer as seguintes condições:

\[\begin{align} & f(x) \ge 0, \quad \text{para todo } x \in \mathbb{R} \\\\[12pt] & \int_{-\infty}^{+\infty} f(x),dx = 1 \\\\[6pt] & P(a < X < b) = \int_a^b f(x)\,dx \end{align} \]

Essas condições garantem que a função densidade é sempre não negativa, que a probabilidade total ao longo de toda a reta real é igual a um e que as probabilidades para qualquer intervalo podem ser obtidas por integração.

Diferentemente das [variáveis aleatórias discretas](<../discrete-random-variables>), que atribuem probabilidades a resultados individuais por meio de uma função de probabilidade (PMF), as variáveis aleatórias contínuas são descritas por uma função densidade de probabilidade (PDF). Nesse caso, as probabilidades não estão ligadas a pontos específicos, mas a áreas sob a curva, representando a probabilidade de a variável estar dentro de um dado intervalo.

## Função de distribuição acumulada

Assim como no caso das variáveis aleatórias discretas, também é possível definir uma função de distribuição acumulada \( F(x) \) para uma variável aleatória contínua \( X \) com função densidade de probabilidade \( f(x) \). A função de distribuição acumulada representa a probabilidade de a variável \( X \) assumir um valor menor ou igual a \( x \). Formalmente, para uma variável \( X \), a função de distribuição acumulada é definida como:

\[F(x) = P(X \le x) = \int_{-\infty}^{x} f(t)\,dt \]

Ela descreve como a probabilidade se acumula desde a cauda esquerda da distribuição até o ponto \( x \). Considerando um intervalo geral \((a, b)\) como o mostrado na figura anterior, a probabilidade de a variável \( X \) assumir um valor dentro desse intervalo é dada por:

\[P(a < X < b) = F(b) - F(a) \]

em que \( F(b) \) e \( F(a) \) representam os valores da função de distribuição acumulada, que é a [primitiva](<../definite-integrals/>) da função densidade, calculados nos limites superior e inferior do intervalo.

## Função densidade de probabilidade conjunta

No caso de duas variáveis aleatórias contínuas \( X \) e \( Y \), podemos descrever como suas probabilidades estão distribuídas conjuntamente por meio de uma função densidade de probabilidade conjunta \( f(x, y) \). O termo conjunta indica que a função representa o comportamento combinado de ambas as variáveis, isto é, como a probabilidade é compartilhada entre diferentes pares de valores \((x, y)\) no plano bidimensional. Ela nos permite estudar a relação entre \( X \) e \( Y \), incluindo se elas são independentes ou correlacionadas.

Uma função \( f(x, y) \) é uma função densidade de probabilidade conjunta válida se satisfizer as seguintes condições:

\[\begin{align} & f(x, y) \ge 0, \forall \, (x, y) \\\\[12pt] & \int_{-\infty}^{+\infty} \int_{-\infty}^{+\infty} f(x, y)\,dx\,dy = 1 \\\\[6pt] & P\big[(X, Y) \in A\big] = \int \int_A f(x, y)\,dx\,dy \end{align} \]


A partir da função densidade de probabilidade conjunta \( f_{X,Y}(x, y) \), é possível definir as distribuições marginais de \( X \) e \( Y \). No caso contínuo, essas funções descrevem o comportamento probabilístico de cada variável individualmente, independentemente da outra. Em outras palavras, elas representam a probabilidade total obtida ao integrar a outra variável. As funções densidade marginais são dadas por:

\[\begin{align} f_X(x) &= \int_{-\infty}^{+\infty} f_{X,Y}(x, y)\,dy \\\\[12pt] f_Y(y) &= \int_{-\infty}^{+\infty} f_{X,Y}(x, y)\,dx \end{align} \]

em que \( f_X(x) \) é a densidade marginal de \( X \), e \( f_Y(y) \) é a densidade marginal de \( Y \).

## Exemplo 1

Considere uma variável aleatória contínua \( X \) que representa o tempo de vida, em anos, de uma lâmpada. Suponha que sua função densidade de probabilidade seja dada por:

\[f(x) = \begin{cases} \lambda e^{-\lambda x} & x \ge 0 \\\\[6pt] 0 & x < 0 \end{cases} \]

em que \( \lambda > 0 \) é uma constante que determina a rapidez com que a probabilidade diminui. Essa é a chamada distribuição exponencial, comumente usada para modelar tempos de espera ou tempos de vida de componentes.

##### A constante \( e \approx 2,71828 \) aparece naturalmente nesse contexto por meio da [função exponencial](<../exponential-function>). Sua origem pode ser rastreada até a ideia de um [limite de uma sequência](<../euler-number-limit-sequence/>), em que ela surge pela primeira vez como uma constante matemática fundamental.


A probabilidade de a lâmpada durar entre \( a = 1 \) e \( b = 3 \) anos é obtida integrando a função densidade:

\[P(1 < X < 3) = \int_1^3 \lambda e^{-\lambda x}\,dx = e^{-\lambda} - e^{-3\lambda} \]

Graficamente, essa probabilidade corresponde à área sob a curva de \( f(x) \) entre \( x = 1 \) e \( x = 3 \).

Se, por exemplo, \( \lambda = 0,5 \), então:

\[P(1 < X < 3) = e^{-0,5} - e^{-1,5} \approx 0,383 \]

ou seja, há cerca de 38% de chance de a lâmpada durar entre um e três anos.

## Média de uma variável aleatória contínua

Também para variáveis aleatórias contínuas é possível definir o conceito de média ou [valor esperado](<../mean-or-expected-value-of-a-random-variable/>). Ela representa o valor médio de longo prazo que a variável assumiria se o experimento fosse repetido infinitas vezes. Para uma variável aleatória contínua \( X \) com função densidade de probabilidade \( f(x) \), a média é dada por:

\[\mu = E(X) = \int_{-\infty}^{+\infty} x f(x)\,dx \]
