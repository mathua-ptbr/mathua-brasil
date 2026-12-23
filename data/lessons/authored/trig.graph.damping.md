# Gráficos senoidais amortecidos

Uma senoide amortecida multiplica uma onda por um fator decrescente, de modo que sua amplitude diminui enquanto seu período permanece fixo.

## A envoltória decrescente

O fator é uma exponencial que limita a onda por cima e por baixo. Para
\(y = 5e^{-0,2t}\cos t\) a envoltória é \(y = \pm 5e^{-0,2t}\). Em \(t = 0\) a amplitude é 5
e em \(t = 10\) é \(5e^{-2} \approx 0,677\), então a onda perdeu a maior parte de sua altura em dez
unidades de tempo. O cosseno ainda corre a um radiano por unidade de tempo, então a onda mantém seu ritmo
enquanto perde tamanho.

## Meias-vidas da amplitude

A amplitude cai pela metade quando a exponencial atinge um meio, em \(t = \ln 2/0,2 \approx 3,466\),
onde \(5e^{-0,693} = 2,5\). Uma segunda meia-vida leva a amplitude a 1,25 em cerca de
\(t = 6,931\). Uma terceira a leva a 0,625 em cerca de \(t = 10,397\). Passos de tempo iguais dividem a
amplitude por fatores iguais, que é o que uma meia-vida significa.

## Lendo um gráfico amortecido

O período ainda é \(2\pi \approx 6,283\), então os picos ficam em \(t = 0\), \(t = 6,283\) e
\(t = 12,566\). Suas alturas são 5, depois \(5e^{-1,257} \approx 1,423\), depois
\(5e^{-2,513} \approx 0,405\). Cada pico é 0,285 da altura do anterior, porque
\(e^{-0,2(2\pi)} \approx 0,2846\). Um gráfico cujos picos sucessivos diminuem por uma razão constante é
amortecido; a razão fornece a taxa de decaimento.

Meça a razão entre picos sucessivos, não a diferença.
