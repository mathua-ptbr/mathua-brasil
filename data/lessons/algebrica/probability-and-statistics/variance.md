> Conteúdo adaptado de [Algebrica](https://algebrica.org/variance/), CC BY-NC 4.0

## Introdução aos desvios médios

Um dos princípios fundamentais da estatística é que a [média](<../introduction-to-the-mean>) sozinha não consegue descrever completamente um conjunto de dados. O que realmente importa é entender como as observações individuais se distribuem em torno da média, ou seja, o quanto cada valor se afasta da tendência central. Por esse motivo, é essencial introduzir o conceito de **desvios médios**, expresso pela seguinte fórmula geral:

\[^sS_{\bar{x}} = \left[ \frac{ \sum_{i=1}^{n} \left| x_i - \bar{x} \right|^s }{n} \right]^{1/s} \]

  * O símbolo \(\bar{x}\) representa o valor médio de referência em torno do qual os desvios são medidos.
  * O expoente \(s\) indica a ordem da média potenciada considerada.


Dentro da família dos desvios médios, o **desvio médio quadrático** (ou desvio padrão) mede a magnitude média dos desvios em relação à média. Ele é definido como a raiz quadrada da razão entre a soma dos desvios ao quadrado (também conhecida como desvio quadrático) e o número total de observações:

\[^2S = \sqrt{ \frac{\sum_{i=1}^{n}(x_i - M)^2}{n} } \]

Aqui, \(x_i\) representa a \(i\)-ésima observação do conjunto de dados, enquanto \(M\) denota o valor médio de referência, tipicamente a [média aritmética](<../arithmetic-mean>).

## Exemplo 1

Para ilustrar como o desvio médio quadrático é calculado, consideremos um conjunto de dados simples composto por cinco valores observados. Essa medida nos permitirá entender o quanto, em média, cada observação se afasta da média quando desvios maiores recebem peso proporcionalmente maior. O conjunto de dados é o seguinte:

\(X_i\)| Observação  
---|---  
\(x_{1}\)| 3  
\(x_{2}\)| 5  
\(x_{3}\)| 7  
\(x_{4}\)| 10  
\(x_{5}\)| 15  
  
A [média aritmética](<../arithmetic-mean>) das observações é:

\[\bar{x} = \frac{3 + 5 + 7 + 10 + 15}{5} = \frac{40}{5} = 8 \]


Em seguida, calculamos os desvios ao quadrado de cada observação em relação à média:

\(x_i\)| \(x_i - \bar{x}\)| \((x_i - \bar{x})^2\)  
---|---|---  
3| -5| 25  
5| -3| 9  
7| -1| 1  
10| 2| 4  
15| 7| 49  
  
A soma dos desvios ao quadrado é:

\[\sum (x_i - \bar{x})^2 = 25 + 9 + 1 + 4 + 49 = 88 \]


Dividindo esse valor pelo número total de observações e extraindo a raiz quadrada, obtemos:

\[^2S = \sqrt{ \frac{ \sum (x_i - \bar{x})^2 }{n} } = \sqrt{ \frac{88}{5} } = \sqrt{17,6} \approx 4,195 \]

O desvio médio quadrático do conjunto de dados é, portanto, \(^2S \approx 4,20\). Isso significa que, em média, as observações diferem da média em cerca de 4,2 unidades.

## Variância

O quadrado do desvio médio quadrático é chamado de **variância**. Ela representa a média das diferenças ao quadrado entre cada observação e um valor de referência \(M\), fornecendo uma medida de quão amplamente os dados estão dispersos em torno desse ponto. Diferentemente do desvio médio quadrático, que mantém a mesma unidade de medida dos dados, a variância é expressa em unidades ao quadrado. Sua expressão é:

\[\sigma^2 = \frac{\sum_{i=1}^{n}(x_i - M)^2}{n} \]

  * Quando \(\sigma^2 = 0\), todos os valores observados coincidem com o valor de referência \(M\). Nesse caso, não há dispersão alguma, pois todas as observações são idênticas e perfeitamente alinhadas com a média.
  * Quando \(\sigma^2 = 1\), o desvio quadrático médio das observações em relação ao valor de referência (M) é exatamente uma unidade. Isso significa que, em média, cada observação difere de (M) em uma unidade em termos quadráticos. Em termos práticos, indica um nível moderado de dispersão: os dados não são idênticos, mas seus desvios em relação à média são relativamente pequenos e equilibrados.
  * Se um valor constante for adicionado a todas as observações, a variância permanece inalterada.
  * Se cada observação for multiplicada por uma constante \(a\), a variância é multiplicada por \(a^2\).
  * Quanto maior a variância, maior a dispersão dos dados em torno de \(M\), indicando maior heterogeneidade dentro do conjunto de dados.


A variância também pode ser expressa de uma forma alternativa e mais compacta, expandindo o termo ao quadrado em sua definição. Partimos da fórmula geral:

\[\sigma^2 = \frac{\sum_{i=1}^{n}(x_i - M)^2}{n} \]

[Expandindo o quadrado](<../notable-products/>), obtemos:

\[(x_i - M)^2 = x_i^2 - 2Mx_i + M^2 \]

Substituindo essa expressão na fórmula original, obtemos:

\[\sigma^2 = \frac{\sum_{i=1}^{n}x_i^2 - 2M\sum_{i=1}^{n}x_i + nM^2}{n} \]

Neste ponto, lembramos que a média \(M\) é definida como \(M = \frac{\sum_{i=1}^{n}x_i}{n}\). Substituindo essa relação na equação, podemos simplificar a expressão passo a passo:

\[\sigma^2 = \frac{\sum_{i=1}^{n}x_i^2}{n} - 2M^2 + M^2 \]

Simplificando ainda mais, os dois termos em \(M^2\) se combinam da seguinte forma:

\[\sigma^2 = \frac{\sum_{i=1}^{n}x_i^2}{n} - M^2 \]

Podemos, portanto, expressar a variância de uma forma mais compacta e elegante:

\[\sigma^2 = M(x^2) - M^2 \]

Aqui, \(M(x^2)\) representa a média das observações ao quadrado, enquanto \(M\) denota a média dos dados originais. Essa identidade mostra que a variância pode ser calculada simplesmente como a média dos quadrados menos o quadrado da média.

## Exemplo 2

Vamos agora calcular a variância para o seguinte conjunto de dados, que consiste em cinco valores observados:

\(X_i\)| Observação  
---|---  
\(x_{(1)}\)| 5  
\(x_{(2)}\)| 7  
\(x_{(3)}\)| 9  
\(x_{(4)}\)| 12  
\(x_{(5)}\)| 17  
  
O primeiro passo é determinar a média das observações. Somando todos os valores e dividindo pelo número de casos, obtemos:

\[M = \frac{5 + 7 + 9 + 12 + 17}{5} = \frac{50}{5} = 10 \]


Cada observação pode agora ser comparada com a média para descobrir o quanto ela se afasta dela.  
Em seguida, elevamos esses desvios ao quadrado para evitar o cancelamento de sinais e dar maior peso às diferenças maiores:

\(x_i\)| \(x_i - M\)| \((x_i - M)^2\)  
---|---|---  
5| -5| 25  
7| -3| 9  
9| -1| 1  
12| 2| 4  
17| 7| 49  
  
Somando todos os desvios ao quadrado, obtemos:

\[\sum (x_i - M)^2 = 25 + 9 + 1 + 4 + 49 = 88 \]


Para obter a variância, dividimos esse total pelo número de observações:

\[\sigma^2 = \frac{88}{5} = 17,6 \]

A variância desse conjunto de dados é, portanto, igual a:

\[\sigma^2 = 17,6 \]

##### Esse resultado significa que, em média, a distância ao quadrado das observações em relação à média é de 17,6 unidades. Se extrairmos a raiz quadrada desse valor, encontramos o desvio médio quadrático correspondente \(\sigma = \sqrt{17,6} \approx 4,20\). Em outras palavras, os valores dos dados diferem da média em cerca de 4,2 unidades em média, indicando um nível moderado de dispersão em torno do valor central.

## Exemplo 3

Em alguns casos, a variância pode ser calculada de forma mais eficiente usando uma expressão alternativa que envolve a média dos valores ao quadrado e o quadrado da média. Essa formulação fornece o mesmo resultado que a definição padrão, mas simplifica o cálculo, especialmente quando as somas necessárias já são conhecidas. Vejamos como funciona por meio de um exemplo simples. Considere o seguinte conjunto de dados:

\(i\)| \(x_i\)  
---|---  
1| 3  
2| 9  
3| 11  
4| 14  
  
Primeiro, calculamos a média das observações:

\[M = \frac{3 + 9 + 11 + 14}{4} = \frac{37}{4} = 9,25 \]


Em seguida, encontramos a média dos valores ao quadrado:

\[\begin{align} M(x^2) &= \frac{3^2 + 9^2 + 11^2 + 14^2}{4} \\\\[3pt] &= \frac{9 + 81 + 121 + 196}{4} \\\\[3pt] &= \frac{407}{4} = 101,75 \end{align} \]


Agora aplicamos a fórmula simplificada para a variância:

\[\sigma^2 = M(x^2) - M^2 \]

Substituindo os valores, obtemos:

\[\sigma^2 = 101,75 - (9,25)^2 = 101,75 - 85,56 = 16,19 \]

Portanto, a variância do conjunto de dados é \(\sigma^2 = 16,19\).

##### Essa abordagem mostra que a variância pode ser obtida diretamente a partir da média dos valores ao quadrado e do quadrado da média, oferecendo uma maneira mais simplificada de medir a dispersão dos dados quando se trabalha com informações agregadas.

## Variância de variáveis aleatórias discretas e contínuas

No caso de [variáveis aleatórias discretas](<../discrete-random-variables>), a [variância](<../variance-and-covariance-of-a-random-variable/>) é definida como:

\[\sigma^2 = E[(X - \mu)^2] = \sum_x (x - \mu)^2 f(x) \]

onde \( x \) denota cada valor possível que a variável aleatória \( X\) pode assumir, \( \mu = E[X] \) representa o [valor esperado](<../mean-or-expected-value-of-a-random-variable/>) ou média teórica da variável e \( f(x) \) é a função de probabilidade (PMF), que atribui uma probabilidade a cada resultado possível de \( X \).


No caso de [variáveis aleatórias contínuas](<../continuous-random-variables>), a variância é definida como:

\[\sigma^2 = E[(X - \mu)^2] = \int_{-\infty}^{+\infty} (x - \mu)^2 f(x),dx \]

Aqui, \( f(x) \) é a função densidade de probabilidade, que descreve como a probabilidade está distribuída sobre os valores possíveis de \( X \).

## Variância de uma distribuição amostral

A [variância amostral](<../sampling-distributions/>) descreve como os dados de uma amostra se distribuem em torno da média amostral. Uma variância maior significa que as observações estão mais amplamente dispersas, enquanto uma variância menor indica que elas estão mais próximas da média. Formalmente, dadas \( X_1, X_2, \ldots, X_n \) variáveis aleatórias, a variância amostral é definida como:

\[S^2 = \frac{1}{n - 1} \sum_{i=1}^{n} (X_i - \overline{X})^2 \]

onde \( S^2 \) é a variância amostral, \( \overline{X} \) é a média amostral e \( n \) é o tamanho da amostra.
