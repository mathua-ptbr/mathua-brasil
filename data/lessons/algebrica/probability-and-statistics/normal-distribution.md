> Conteúdo adaptado de [Algebrica](https://algebrica.org/normal-distribution/), CC BY-NC 4.0

## Definição da distribuição normal

A **distribuição normal**, também conhecida como distribuição gaussiana, é uma das distribuições de probabilidade contínuas mais importantes tanto na probabilidade quanto na estatística. Ela desempenha um papel central na modelagem de fenômenos do mundo real em que os valores tendem a se concentrar em torno de uma média, seguindo uma característica curva em forma de sino. Matematicamente, a distribuição normal é definida por dois parâmetros: a [média](<../introduction-to-the-mean/>) \( \mu \), que determina o centro da distribuição, e o [desvio padrão](<../variance/>) \( \sigma \), que controla sua dispersão. Costuma ser denotada como:

\[\mathcal{N}(x; \mu, \sigma) \]

Como apresentado anteriormente, a distribuição normal tem uma forma distinta em sino e segue um conjunto de propriedades matemáticas bem definidas que a tornam única entre as distribuições de probabilidade contínuas.

![](/diagrams/algebrica/normal-distribution-1.png)

  * A área total sob a curva é igual a 1. Isso significa que a integral de sua função densidade de probabilidade sobre toda a reta real, de \( -\infty \) a \( +\infty \), é igual a 1.
  * A curva é simétrica em relação à média \( \mu \). Em outras palavras, ela é igual nos dois lados da média, com metade da probabilidade total à esquerda e a outra metade à direita.
  * A curva tem dois [pontos de inflexão](<../maximum-minimum-and-inflection-points/>), localizados em \( x = \mu + \sigma \) e \( x = \mu - \sigma \). Nesses pontos, a curvatura do gráfico [muda de sinal](<../sign-analysis-in-inequalities/>), marcando a transição entre as regiões côncava e convexa da distribuição.
  * A curva é assintótica ao eixo x para valores de \( x \) que se afastam cada vez mais da média.


## Características principais

  * \[\text{1. } \quad \mathcal{N}(x; \mu, \sigma) = \frac{1}{\sigma \sqrt{2\pi}} \exp\\!\left( -\,\frac{(x - \mu)^{2}}{2\sigma^{2}} \right) \]

  * \[\text{2. } \quad \mu = E(X) = \mu \]

  * \[\text{3. } \quad \sigma^{2} = \mathrm{Var}(X) = \sigma^{2} \]

  * \[\text{4. } \quad \sigma = \sigma \]


##### Cada expressão destaca uma propriedade fundamental da distribuição normal, mostrando como sua forma em sino é totalmente determinada pela média \(\mu\) e pelo desvio padrão \(\sigma\), que controlam seu centro e sua dispersão.

## Função densidade de probabilidade da distribuição normal

A variável aleatória \( X \) que segue uma distribuição normal é conhecida como variável aleatória normal. Ela representa uma [variável aleatória contínua](<../continuous-random-variables/>) cujas probabilidades são descritas pela [função](<../functions>) densidade de probabilidade normal, definida como:

\[\mathcal{N}(x; \mu, \sigma) = \frac{1}{\sqrt{2\pi} \,\sigma} \, e^{-\frac{1}{2\sigma^2}(x - \mu)^2} \]

\[-\infty < x < +\infty\]

Essa função descreve como a probabilidade se distribui sobre os possíveis valores da variável aleatória contínua \( X \), dependendo da média \( \mu \) e do desvio padrão \( \sigma \). Para explorar com maior profundidade os conceitos de média (ou valor esperado), variância e desvio padrão de uma variável aleatória ([discreta](<../discrete-random-variables/>) ou [contínua](<continuous-random-variables/>)), consulte os tópicos relacionados a seguir:

  * 1,3k [Média ou valor esperado de uma variável aleatória](https://algebrica.org/mean-or-expected-value-of-a-random-variable/)
  * 1,1k [Variância e covariância de uma variável aleatória](https://algebrica.org/variance-and-covariance-of-a-random-variable/)


Como discutido acima, a integral da função densidade normal sobre toda a reta real, de \( -\infty \) a \( +\infty \), é igual a 1:

\[\frac{1}{\sqrt{2\pi}\,\sigma} \, \int_{-\infty}^{+\infty} e^{-\frac{1}{2\sigma^2}(x - \mu)^2} \, dx = 1 \]

Da integral segue que, se quisermos calcular a área sob a curva entre dois pontos \( x_0 \) e \( x_1 \), devemos calcular a [integral definida](<../definite-integrals/>) da função densidade normal dentro desse [intervalo](<../intervals/>).

![](/diagrams/algebrica/normal-distribution-2.png)

Segue intuitivamente que a área sombreada sob a curva representa a probabilidade de a variável aleatória \( X \) assumir um valor dentro do intervalo \([x_0, x_1]\). Em outras palavras, a integral da função densidade normal nesse intervalo quantifica a probabilidade de observar \( X \) entre esses dois limites. Formalmente, a probabilidade de a variável aleatória \( X \) assumir um valor entre \( x_0 \) e \( x_1 \) é dada por:

\[\begin{align} P(x_0 < X < x_1) &= \int_{x_0}^{x_1} n(x; \mu, \sigma)\,dx \\\\[6pt] &= \frac{1}{\sqrt{2\pi}\,\sigma} \int_{x_0}^{x_1} e^{-\frac{1}{2\sigma^2}(x - \mu)^2}\,dx \end{align} \]

## Distribuição normal padrão

Para tornar os cálculos de probabilidade mais fáceis e mais gerais, a distribuição normal é frequentemente reescrita em uma forma padronizada. Nesse processo, a variável original \( X \) é transformada em uma nova variável \( Z \), definida como:

\[Z = \frac{X - \mu}{\sigma} \]

Essa nova variável \( Z \) segue o que se chama de **distribuição normal padrão**, um caso especial em que a média é 0 e o desvio padrão é 1. Ao padronizar, podemos trabalhar com uma única curva universal e usar [a tabela Z da normal padrão](<../standard-normal-z-table/>) para encontrar probabilidades, em vez de calcular a integral para cada distribuição específica. Na prática, toda distribuição normal pode ser convertida na padrão, tornando as comparações e os cálculos muito mais simples.

##### Os valores apresentados nas tabelas Z representam a área acumulada sob a curva normal padrão à esquerda de um dado valor \( Z \).


Vamos reconsiderar o caso da probabilidade definida sobre um intervalo genérico \([x_0, x_1]\). Ela pode ser expressa como:

\[\begin{align} P(x_0 < X < x_1) &= \frac{1}{\sqrt{2\pi}\,\sigma} \int_{x_0}^{x_1} e^{-\frac{1}{2\sigma^2}(x - \mu)^2}\,dx \end{align} \]

Se transformarmos a variável \( X \) em sua forma padronizada, o intervalo \( P(x_0 < X < x_1) \) pode ser reescrito em termos da variável padrão \( Z \) como:

\[P(x_0 < X < x_1) = P\left( \frac{x_0 - \mu}{\sigma} < Z < \frac{x_1 - \mu}{\sigma} \right) \]

em que a variável \( X \) foi substituída por sua forma padronizada \( Z \), e os limites \( x_0 \) e \( x_1 \) foram substituídos por seus valores padronizados correspondentes. Essa transformação nos permite expressar a probabilidade no contexto da normal padrão, em que \( Z \) segue uma distribuição com média 0 e desvio padrão 1. Partindo da forma geral da probabilidade sobre um intervalo \([x_0, x_1]\), temos:

\[\begin{align} P(x_0 < X < x_1) &= \frac{1}{\sqrt{2\pi}\,\sigma} \int_{x_0}^{x_1} e^{-\frac{1}{2\sigma^2}(x - \mu)^2}\,dx\\\\[6pt] &=\frac{1}{\sqrt{2\pi}\,\sigma} \int_{z_0}^{z_1} e^{-\frac{1}{2}(z)^2}\,dx = P(z_0 < Z < z_1) \end{align} \]

Essa formulação destaca como o processo de padronização fornece uma ligação direta entre qualquer distribuição normal e a curva normal padrão, permitindo que as probabilidades sejam determinadas por meio de valores de referência universais de \( Z \).

## Regra dos três sigmas

Em uma distribuição normal, as probabilidades estão dispostas simetricamente em torno da média.  
Existe uma relação fundamental entre essas probabilidades e sua distância da média, conhecida como regra 68–95–99,7 ou regra dos três sigmas, que descreve como a maior parte da massa de probabilidade se concentra próxima ao centro da distribuição.

![](/diagrams/algebrica/normal-distribution-3.png)

  * Aproximadamente 68% de todos os valores ficam dentro de um desvio padrão da média, com cerca de 34,1% de cada lado.
  * Ampliando o intervalo para dois desvios padrão, incluem-se aproximadamente 95% dos dados
  * Ampliando o intervalo para três desvios padrão, cobrem-se cerca de 99,7% de todos os valores possíveis.


## Teorema central do limite

Sejam \( X_1, X_2, \dots, X_n \) uma sequência de variáveis aleatórias independentes e identicamente distribuídas, cada uma com valor esperado \( E[X_i] = \mu \) e variância finita \( \mathrm{Var}(X_i) = \sigma^2 > 0 \). Definimos sua média amostral como:

\[\bar{X}_{n} = \frac{1}{n} \sum_{i=1}^{n} X_i \]

À medida que o número de observações \( n \) cresce, a distribuição da variável padronizada \(Z\)

\[Z = \frac{\bar{X}_n - \mu}{\sigma / \sqrt{n}} \]

aproxima-se gradualmente da distribuição normal padrão em lei, de acordo com a relação:

\[\frac{\bar{X}_n - \mu}{\sigma / \sqrt{n}} \xrightarrow{d} \mathcal{N}(x; 0,1) \quad \text{as } n \to \infty \]

Em outras palavras, independentemente da distribuição original das variáveis aleatórias, a distribuição de sua média tende a se tornar aproximadamente normal à medida que o tamanho da amostra aumenta. Esse resultado explica por que a distribuição normal aparece com tanta frequência na estatística: ela atua como um modelo limite para o comportamento das médias quando o número de observações é suficientemente grande.

##### A notação \( \xrightarrow{d} \) denota “convergência em distribuição”, significando que a distribuição de probabilidade da variável padronizada se aproxima gradualmente da distribuição normal padrão à medida que \( n \) aumenta.

## Referências selecionadas

  * **L. Wasserman**. [All of Statistics (free PDF draft)](https://www.stat.cmu.edu/~larry/all-of-statistics/)

  * **J. Blitzstein, J. Hwang**. [Introduction to Probability](https://projects.iq.harvard.edu/stat110/home)

  * **MIT OpenCourseWare**. [Introduction to Probability and Statistics](https://ocw.mit.edu/courses/18-05-introduction-to-probability-and-statistics-spring-2014/)

  * **OpenStax**. [Introductory Statistics 2e](https://openstax.org/details/books/introductory-statistics-2e)

  * **Penn State (STAT 414)**. [Probability Theory – Normal Distribution](https://online.stat.psu.edu/stat414/)

  * **University of Berkeley**. [Statistics](https://www.stat.berkeley.edu/~stark/SticiGui/)

  * **University of Oxford**. [Statistics Lecture Notes – Normal Distribution](https://www.stats.ox.ac.uk/~reinert/time/notesht10short.pdf)

  * **NIST/SEMATECH**. [Engineering Statistics Handbook – Normal Distribution](https://www.itl.nist.gov/div898/handbook/eda/section3/eda3661.htm)
