> Conteúdo adaptado de [Algebrica](https://algebrica.org/analyzing-the-graphs-of-functions/), CC BY-NC 4.0

## Introdução

Analisar o gráfico de uma [função](<../functions>) \(y=f(x)\) permite analisar seu comportamento e suas características principais, fornecendo informações valiosas sobre suas propriedades matemáticas. Trata-se de um processo estruturado que pode ser realizado de forma eficiente seguindo um roteiro analítico preciso, composto pelas seguintes etapas.

  * Determinar o [domínio](<../determining-the-domain-of-a-function/>) identificando o conjunto dos números reais em que a função está definida.
  * Verificar a simetria para saber se a função é [par ou ímpar](<../even-and-odd-functions/>).
  * Encontrar as interseções localizando os pontos em que o gráfico cruza o eixo \(x\) e o eixo \(y\).
  * Analisar o sinal da função para determinar onde ela é positiva ou negativa.
  * Identificar [assíntotas](<../asymptotes>), incluindo fronteiras horizontais, verticais ou oblíquas.
  * Usar a primeira derivada para encontrar os intervalos de crescimento e decrescimento.
  * Aplicar a segunda derivada para estudar a concavidade e detectar [pontos de inflexão](<../https://algebrica.org/maximum-minimum-and-inflection-points/>).
  * Fornecer uma representação qualitativa do gráfico da função.


## Domínio

O primeiro passo na análise de uma função é determinar seu [domínio](<../determining-the-domain-of-a-function/>), o conjunto de todos os números reais para os quais a função está bem definida. O domínio depende do tipo de função analisada. Identificar o domínio é fundamental porque estabelece os valores de entrada para os quais a função pode ser calculada e representada graficamente. Para encontrar o domínio, examinamos a expressão da função e identificamos quaisquer restrições matemáticas que possam limitar certos valores de \( x \).

Consideremos a função \( y = x^3 - 2x \) como exemplo. Trata-se de uma função polinomial da forma: \[y = a_n x^n + a_{n-1} x^{n-1} + \dots + a_1 x + a_0\] em que \( a_n, a_{n-1}, \dots, a_0 \) são coeficientes reais e \( n \) é o grau do [polinômio](<../polynomials>).

Como as funções polinomiais estão definidas para todos os números reais, o domínio dessa função é \( \mathbb{R} \).

## Simetria

O passo seguinte é determinar se a função apresenta [simetria](<../even-and-odd-functions/>) em relação ao eixo \( y \) ou à origem.

  * Uma função \(y=f(x)\) é classificada como [par](<../even-and-odd-functions/>) se satisfaz a condição \(f(-x) = f(x) \quad \forall x \in D.\) Isso implica que o gráfico é simétrico em relação ao eixo \( y \).

  * Uma função \(y=f(x)\) é classificada como [ímpar](<../even-and-odd-functions/>) se satisfaz a condição \(f(-x) = -f(x) \quad \forall x \in D.\) Isso implica que o gráfico é simétrico em relação à origem.


Para determinar se a função \(f(x) = x^3 - 2x\) é par ou ímpar, calculamos \( f(-x) \). Substituindo ( -x ) no lugar de ( x ), temos: \[\begin{align} f(-x) &= (-x)^3 - 2(-x) \\\\[0.5em] &= -x^3 + 2x \end{align} \]


Calculando \( -f(x) \), obtemos:  
\[\begin{align} -f(x) &= -(x^3 - 2x) \\\\[0.5em] &= -x^3 + 2x \end{align} \]

Como \( f(-x) = -f(x) \), a função é ímpar, ou seja, é simétrica em relação à origem.

## Interseções com os eixos cartesianos

Uma vez estudada a simetria, o próximo passo é determinar os pontos em que a função intersecta os eixos cartesianos. Estes incluem:

  * As interseções com o eixo \( x \), obtidas resolvendo \( f(x) = 0 \).
  * A interseção com o eixo \( y \), dada por \( f(0) \) quando a função está definida em \( x = 0 \).


Para determinar os pontos de interseção com o eixo \( y \), fazemos \( x = 0 \) na função \( f(x) \). Temos: \[f(0) = 0^3 - 2(0) = 0\]

Assim, a função intersecta o eixo \( y \) no ponto: \[(0, 0)\]


Em seguida, para encontrar os pontos de interseção com o eixo \( x \), fazemos \( f(x) = 0 \):

\[x^3 - 2x = 0\] \[x(x^2 - 2) = 0\]

Resolvendo para \( x \), temos: \[x = 0 \quad \text{ou} \quad x^2 - 2 = 0\]

De \( x^2 - 2 = 0 \), obtemos:  
\[x = \pm \sqrt{2}\]

Assim, a função intersecta o eixo \( x \) nos pontos:

\[(0,0), \quad (\sqrt{2},0), \quad (-\sqrt{2},0)\]

Portanto, as interseções com os eixos cartesianos são:

Eixo \( y \): \( (0,0)\)  
Eixo \( x \): \( (0,0) \), \( (\sqrt{2},0) \), \( (-\sqrt{2},0) \)

## Análise de sinais

Em seguida, analisamos o sinal da função, identificando os intervalos em que ela é positiva e negativa. Isso é feito resolvendo a inequação \(f(x) > 0\), que determina onde a função assume valores positivos. Os intervalos complementares em que \( f(x) < 0 \) indicam onde a função é negativa.

##### Nesse contexto, como lidaremos com inequações, é útil recordar como realizar a [análise de sinais](<../sign-analysis-in-inequalities/>) em inequações.

Para analisar o sinal da função, determinamos onde \( f(x) \) é positiva, negativa ou nula resolvendo a inequação:  
\[x^3 - 2x \gt 0\]


Fatorando a expressão, temos: \[x(x^2 - 2) \gt 0\]

Do primeiro fator obtemos: \[x \gt 0\]

Do segundo fator obtemos: \[x^2-2 \gt 0 \Rightarrow x \gt \sqrt{2} \quad x \lt -\sqrt{2}\]


Multiplicando os sinais do primeiro e do segundo fator, obtemos (em preto) os intervalos em que a função é positiva.

| \[-\sqrt{2}\]| \[0\]| \[+\sqrt{2}\]|   
---|---|---|---|---  
| | | |   
| | | |   
| | | |   
| | | |   
  
Portanto, a função \( x(x^2 - 2) \) é positiva para:

\[x \in (-\sqrt{2},0) \cup (+\sqrt{2},+\infty)\]

##### Para completude, lembramos que a análise de sinais de uma função, como no exemplo dado, exige examinar os sinais de seus fatores individuais e determinar o sinal global de cada intervalo calculando o produto desses sinais.


Representamos então no plano cartesiano os intervalos em que a função deve estar localizada, excluindo aqueles em cinza.

![](/diagrams/algebrica/graph-functions-1-2.png)

## Assíntotas

Outro passo importante na análise de uma função é examinar seu comportamento nos limites do domínio. Isso envolve calcular [limites](<../limits/>) para determinar como a função se comporta quando \( x \) se aproxima dos extremos de seu domínio ou tende ao infinito. Avaliando esses limites, podemos identificar a presença de assíntotas.

  * Uma função \( f(x) \) tem uma assíntota horizontal se: \[\lim\limits_{x \to \pm\infty} f(x) = L\] em que \( L \) é um número real finito. Nesse caso, a reta \( y = L \) representa a assíntota, descrevendo o comportamento da função no infinito.

  * Uma função \( f(x) \) tem uma assíntota vertical em \( x = x_0 \) se  
\[\lim\limits_{x \to x_0^\pm} f(x) = \pm\infty\] Nesse caso, a reta \( x = a \) representa a assíntota, indicando que a função cresce ilimitadamente perto de \( x = a \).

  * Uma função \( f(x) \) tem uma assíntota oblíqua da forma \( y = mx + q \) se os seguintes limites existem e são finitos:  
\[m = \lim\limits_{x \to \pm\infty} \frac{f(x)}{x}\] \[q = \lim\limits_{x \to \pm\infty} \left[ f(x) - mx \right]\]


Para determinar se existem assíntotas horizontais, verificamos se o seguinte limite existe e é finito: \[\lim\limits_{x \to \pm\infty} f(x)\]

Temos:  
\[\lim\limits_{x \to \pm\infty} (x^3 - 2x) = \pm\infty\]

A função tende ao infinito em ambas as direções; portanto, não há assíntotas horizontais.


Assíntotas verticais ocorrem em pontos em que uma função não está definida e seus valores crescem ilimitadamente. A função dada, \(y = x^3 - 2x\), é um polinômio, que está definido para todo \( x \in \mathbb{R} \). Como os polinômios não têm pontos de descontinuidade nem limites infinitos em valores finitos de \( x \), concluímos que não existem assíntotas verticais.


Para determinar a existência de assíntotas oblíquas, calculamos o coeficiente angular \(m\) usando o seguinte limite:

\[m = \lim\limits_{x \to \pm\infty} \frac{x^3 - 2x}{x} = +\infty\]

Como o limite não é finito, não existem assíntotas oblíquas.

Portanto, não há assíntotas horizontais, verticais ou oblíquas.

## Pontos de máximo e mínimo

Agora, analisando a primeira derivada, identificamos inicialmente seu domínio e seus zeros, determinando onde \( f^{\prime}(x) = 0 \). Estudando seu sinal, estabelecemos os intervalos em que a função é crescente \( f^{\prime}(x) > 0 \) e, consequentemente, aqueles em que ela é decrescente \( f^{\prime}(x) < 0 \).

Em seguida, identificamos possíveis [máximos e mínimos locais](<../maximum-minimum-and-inflection-points/>) avaliando os pontos críticos de \( f(x) \). Além disso, examinamos a função em busca de pontos de inflexão, onde a concavidade muda, e de pontos em que \( f(x) \) [não é diferenciável](<../points-of-non-differentiability/>).

Calculamos a primeira derivada de \( f(x) \) e analisamos seu sinal. \[f^{\prime}(x) = 3x^2 - 2\]

Para \[3x^2 - 2 > 0 \Rightarrow x < -\sqrt{\frac{2}{3}} \quad x > \sqrt{\frac{2}{3}} \]


Disso segue que \(f(x)\) é crescente para:

\[x < -\sqrt{\frac{2}{3}} \quad \text{ou} \quad x > \sqrt{\frac{2}{3}}\]

e decrescente para:

\[-\sqrt{\frac{2}{3}} < x < \sqrt{\frac{2}{3}}\]


Da análise de sinais, segue que há um mínimo local em \( \sqrt{\frac{2}{3}} \). Calculamos agora o valor da função nesse ponto:

\[\begin{align} f\left(\sqrt{\frac{2}{3}}\right) &= \left(\sqrt{\frac{2}{3}}\right)^3 - 2\left(\sqrt{\frac{2}{3}}\right) \\\\[0.5em] &= \frac{2\sqrt{2}}{3\sqrt{3}} - 2\sqrt{\frac{2}{3}} \\\\[0.5em] &= \frac{2\sqrt{6}}{9} - \frac{6\sqrt{6}}{9} \\\\[0.5em] &= \frac{-4\sqrt{6}}{9} \end{align} \]


Da análise de sinais, também segue que há um máximo local em \( -\sqrt{\\frac{2}{3}} \). Calculamos agora o valor da função nesse ponto:

\[\begin{align} f\left(-\sqrt{\frac{2}{3}}\right) &= \left(-\sqrt{\frac{2}{3}}\right)^3 - 2\left(-\sqrt{\frac{2}{3}}\right) \\\\[0.5em] &= -\frac{2\sqrt{2}}{3\sqrt{3}} + 2\sqrt{\frac{2}{3}} \\\\[0.5em] &= -\frac{2\sqrt{6}}{9} + \frac{6\sqrt{6}}{9} \\\\[0.5em] &= \frac{4\sqrt{6}}{9} \end{align} \]

A função tem:

  * Um máximo local em:  
\[x = -\sqrt{\frac{2}{3}}, \quad y = \frac{4\sqrt{6}}{9}\]

  * Um mínimo local em:  
\[x = \sqrt{\frac{2}{3}}, \quad y = \frac{-4\sqrt{6}}{9} \]


## Pontos de inflexão

Por fim, analisando a segunda derivada \( f^{\prime\prime}(x) \), determinamos os intervalos em que o gráfico tem concavidade para cima \( f^{\prime\prime}(x) > 0 \) ou concavidade para baixo \( f^{\prime\prime}(x) < 0 \).

Agora, identificamos os [pontos de inflexão](<../maximum-minimum-and-inflection-points/>) analisando o sinal da segunda derivada. A segunda derivada de f(x) é:

\[f^{\prime\prime}(x) = 6x\]

Fazendo \( f''(x) = 0 \), encontramos o ponto de inflexão em \(x = 0\). Calculando \( f(0) \), obtemos \( y = 0 \).

Assim, o ponto de inflexão é: \[(0,0)\]

## O gráfico final

Neste ponto, temos todas as informações necessárias para construir um gráfico quali-quantitativo de nossa função, considerando seu comportamento, possíveis assíntotas, máximos e mínimos locais e pontos de inflexão.

No exemplo dado, obtemos o seguinte gráfico:

![](/diagrams/algebrica/graph-functions-2.png)

Em conclusão, estudar o gráfico de uma função exige uma abordagem estruturada que envolve identificar propriedades principais como domínio, simetria, interseções, análise de sinais, assíntotas, monotonicidade, concavidade e pontos críticos. Seguir essas etapas sistematicamente garante uma compreensão precisa e completa do comportamento da função.
