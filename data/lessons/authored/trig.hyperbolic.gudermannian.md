# O ângulo de Gudermann

A função de Gudermann converte um ângulo hiperbólico em um ângulo comum por meio de \(gd(u) = 2\arctan(e^{u}) - \pi/2\).

## Definindo o ângulo

A definição é equivalente a duas outras mais fáceis de usar: \(\sin(gd\,u) = \tanh u\) e
\(\tan(gd\,u) = \sinh u\). Em \(u = 0\) ambas dão 0, pois a tangente e o seno hiperbólicos são 0
nesse ponto, então a função de Gudermann fixa a origem. A função é ímpar e cresce de \(-\pi/2\) até
\(\pi/2\) conforme \(u\) percorre toda a reta. A distância hiperbólica e o ângulo circular são a mesma
grandeza vista por meio de duas medidas diferentes.

## Graus a partir de uma entrada hiperbólica

Cada valor hiperbólico produz um ângulo entre -90 e 90 graus. Para \(u = 1\),
\(\tanh 1 \approx 0,7616\), então o ângulo com esse seno é cerca de 49,60 graus. Para \(u = 2\),
\(\tanh 2 \approx 0,9640\), então o ângulo é cerca de 74,59 graus. Entradas pequenas se comportam quase
linearmente: \(u = 0,1\) dá cerca de 5,72 graus, próximo dos 5,73 graus de 0,1 radiano, porque
ângulos hiperbólicos e circulares pequenos coincidem de perto.

## A relação da tangente

A forma com a tangente é a verificação mais rápida. Em \(u = 1\), \(\sinh 1 \approx 1,1752\), então
\(\arctan 1,1752 \approx 49,60\) graus, coincidindo com a forma do seno. Em \(u = 2\),
\(\sinh 2 \approx 3,6269\), então \(\arctan 3,6269 \approx 74,59\) graus. Os dois caminhos concordam
porque \(\tan(gd\,u) = \sinh u\) é uma identidade, não uma aproximação.

Use a forma com a tangente quando a calculadora não tiver tecla de função hiperbólica inversa.
