# A transformada discreta de Fourier

A transformada discreta de Fourier escreve um sinal finito como uma soma de exponenciais complexas. Cada coeficiente mede uma frequência.

## A transformada

Para um sinal de comprimento \(N\), \(X_k=\sum_{n=0}^{N-1}x_n e^{-2\pi i kn/N}\). O índice \(k\) rotula a frequência.

O coeficiente de frequência zero \(X_0\) é a soma das amostras. Ele mede o nível médio ou DC.

A transformada é linear, então a DFT de uma soma é a soma das DFTs.

## Coeficientes especiais

Em \(k=N/2\), a exponencial alterna de sinal. O coeficiente é a soma alternada das amostras.

Para um sinal real, os coeficientes restantes vêm em pares conjugados. A transformada ainda tem \(N\) saídas complexas.

O coeficiente de Nyquist é real para um sinal real, e é por isso que ele pode ser lido como uma soma alternada.

## Custo computacional

Uma avaliação direta de todas as \(N\) saídas custa \(N^2\) multiplicações complexas. A FFT reduz isso para a ordem de \(N\log N\).

A DFT é o objeto matemático. A FFT é um algoritmo para calculá-la rapidamente.

A economia é mais importante quando \(N\) é grande, e é por isso que o processamento de sinais em tempo real depende da FFT.
