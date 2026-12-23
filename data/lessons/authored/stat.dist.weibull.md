# Distribuições de tempo de vida de Weibull

Uma distribuição de Weibull modela um tempo de vida positivo com um parâmetro de escala e um parâmetro de forma, fornecendo uma função de sobrevivência que decai como uma potência do tempo.

## A função de sobrevivência

A função de sobrevivência é \(S(t) = \exp(-(t/\lambda)^k)\), a probabilidade de uma unidade sobreviver além do tempo t, com escala \(\lambda\) e forma k. Em \(t=\lambda\) a sobrevivência é \(e^{-1}\), cerca de 0,368, qualquer que seja a forma. Com \(\lambda=1000\) horas e \(k=2\), a sobrevivência em 500 horas é \(\exp(-(0,5)^2) = \exp(-0,25)\), cerca de 0,779, então mais de três quartos das unidades ainda estão funcionando na metade da escala.

## O parâmetro de forma

A forma decide qual fase da vida a taxa de falha descreve. Para \(k=1\) a taxa de falha é constante e a distribuição é exponencial. Para \(k<1\) a taxa de falha cai, o que descreve falhas precoces que removem as unidades fracas. Para \(k>2\) a taxa de falha sobe, o regime de desgaste. Em \(k=2\) a taxa de falha cresce em proporção ao tempo, então em 2000 horas com \(\lambda=1000\) ela é o dobro do seu valor em 1000 horas.

## Lendo uma razão

Dividir a sobrevivência em dois tempos elimina a escala. A razão \(S(2t)/S(t)\) é igual a \(\exp(-(2^k - 1)(t/\lambda)^k)\), então com \(k=2\) e \(t=\lambda\) a razão é \(\exp(-3)\), cerca de 0,0498. A sobrevivência, portanto, desmorona ao longo de um único intervalo de escala assim que t ultrapassa a escala, e é por isso que uma forma ajustada bem acima de 3 geralmente aponta para um mecanismo de desgaste em vez de falha aleatória.

Os dois parâmetros respondem a perguntas diferentes; uma forma ajustada costuma ser o mais informativo dos dois porque nomeia o regime de falha.
