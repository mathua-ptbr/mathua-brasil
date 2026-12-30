> Conteúdo adaptado de [Algebrica](https://algebrica.org/velocity/), CC BY-NC 4.0

## Introdução

A cinemática é o estudo do movimento dos objetos, descrevendo sua posição, velocidade e [aceleração](<../acceleration>) ao longo do tempo. Antes de aprofundar uma explicação detalhada desses fenômenos, é essencial introduzir alguns conceitos-chave.

  * Um ponto material é um objeto idealizado cujo tamanho é considerado desprezível em relação às distâncias envolvidas em seu movimento.
  * A trajetória é o caminho percorrido por um ponto material ao se mover pelo espaço.
  * Um movimento é dito retilíneo se sua trajetória estiver ao longo de uma reta.


Se um ponto material se move ao longo de uma trajetória retilínea com velocidade constante, ou seja, as distâncias percorridas são proporcionais aos intervalos de tempo decorridos, o movimento é chamado de **movimento retilíneo uniforme.**

## Velocidade

Consideremos dois pontos, \( x_1 \) e \( x_2 \), representando a posição \( P \) de um ponto em dois momentos sucessivos no tempo, \( t_1 \) e \( t_2 \), respectivamente.

![](/diagrams/algebrica/velocity-1-1.png)

Podemos expressar a seguinte relação:

\[\frac{x_2 - x_1}{t_2 - t_1} = v \]

Essa relação mostra que a distância percorrida é proporcional ao tempo decorrido, e a razão permanece constante, igual à magnitude \( v \). A **velocidade escalar instantânea** é definida como o limite da razão quando o [intervalo](<../intervals/>) de tempo tende a zero:

\[v_s = \lim_{\Delta t \to 0} \frac{\Delta x}{\Delta t} = \lim_{\Delta t \to 0} \frac{x(t + \Delta t) - x(t)}{\Delta t} \]

onde \( v \) representa a velocidade instantânea, \( \Delta x \) é o deslocamento e \( \Delta t \) é o intervalo de tempo. Portanto, a velocidade escalar instantânea é dada pela [derivada](<../derivatives>) de \(x = x(t)\) em relação ao tempo.


Imaginemos agora que a posição \( P \) do ponto no instante \( t \) é identificada pelo [vetor](<../vectors/>) de deslocamento \( \vec{r} \). O deslocamento de \( P \) até \( P' \) ocorre ao longo de um intervalo de tempo \( \Delta t \) e é representado pelo vetor \( \Delta \vec{r} \). Temos:

\[\lim_{\Delta t \to 0} \frac{\Delta \mathbf{r}}{\Delta t} = \frac{d\mathbf{r}}{dt} = \mathbf{v} \]

![](/diagrams/algebrica/velocity-2.png)

Assim, podemos definir o **vetor velocidade** como:

\[\mathbf{v} = \frac{dx}{dt} = \mathbf{i} \frac{dx(t)}{dt} \]

onde \(\mathbf{i}\) representa um vetor direcionado e orientado. O vetor velocidade é tangente à trajetória em cada ponto, orientado de acordo com a direção do movimento, e tem magnitude igual à velocidade escalar.

  * No movimento retilíneo uniforme, o vetor velocidade permanece constante.
  * No movimento retilíneo uniforme, a equação posição-tempo da trajetória é uma [reta](<../lines>), ou seja, a posição varia linearmente com o tempo.


A velocidade é medida em unidades de comprimento multiplicadas por tempo elevado à potência de \(-1\), e sua unidade padrão é o metro por segundo \((\text{ms}^{-1})\).

## Exemplo

Imagine um carro percorrendo uma estrada reta a uma velocidade constante de \( v = 20\ \mathrm{m/s} \). Como a velocidade é constante, a distância percorrida pelo carro é diretamente proporcional ao tempo decorrido. A posição \( x(t) \) do carro em qualquer instante \( t \) pode ser expressa como:

\[x(t) = x_0 + v t \]

onde:

  * \( x_0 \) é a posição inicial (em \( t = 0 \)).
  * \( v \) é a velocidade constante.
  * \( t \) é o tempo decorrido.


Isso significa que, a cada segundo que passa, o carro se desloca exatamente 20 metros para frente, sem acelerar nem desacelerar. Vamos resumir os dados em uma tabela:

\[\begin{array}{c|c} \text{Tempo } (\mathrm{s}) & \text{Posição } (\mathrm{m}) \\\ \hline 0 & 0 \\\ 1 & 20 \\\ 2 & 40 \\\ 3 & 60 \\\ 4 & 80 \\\ \vdots & \vdots \end{array} \]

## Glossário

  * Cinemática: o estudo do movimento dos objetos, descrevendo sua posição, velocidade e aceleração ao longo do tempo.

  * Ponto material: um objeto idealizado cujo tamanho é considerado desprezível em relação às distâncias envolvidas em seu movimento.

  * Trajetória: o caminho percorrido por um ponto material ao se mover pelo espaço.

  * Movimento retilíneo: movimento cuja trajetória está ao longo de uma reta.

  * Movimento retilíneo uniforme: movimento ao longo de uma reta com velocidade constante, em que as distâncias percorridas são proporcionais aos intervalos de tempo.

  * Velocidade escalar: o limite da razão entre o deslocamento e o intervalo de tempo quando o intervalo de tempo tende a zero; a magnitude do vetor velocidade.

  * Vetor velocidade: a taxa de variação do vetor deslocamento em relação ao tempo; um vetor tangente à trajetória, orientado na direção do movimento, com magnitude igual à velocidade escalar.


## O que é velocidade

  * A velocidade descreve quão rápido e em que direção um objeto se move.
  * A velocidade escalar refere-se ao valor absoluto da velocidade, representando apenas a rapidez do objeto sem considerar a direção.
  * A velocidade vetorial é a taxa de variação da posição em relação ao tempo, expressa como um vetor tangente à trajetória e orientado na direção do movimento.
