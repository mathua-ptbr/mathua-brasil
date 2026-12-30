# O algoritmo de Thomas

O algoritmo de Thomas resolve um sistema tridiagonal em tempo linear, eliminando a diagonal inferior e depois substituindo de trás para frente.

## Estrutura tridiagonal

Cada equação envolve apenas sua própria variável e suas vizinhas imediatas. A matriz tem uma diagonal principal e duas diagonais secundárias.

Armazenar apenas essas três diagonais evita o custo de uma matriz completa.

A primeira e a última equações têm apenas um vizinho, então suas entradas fora da diagonal são nulas.

## Eliminação progressiva

Elimine a diagonal inferior de cima para baixo. Cada passo atualiza a diagonal principal e o lado direito.

Os coeficientes atualizados são às vezes chamados de pivôs modificados. Eles devem permanecer não nulos para que o algoritmo continue.

O trabalho por linha é constante, então a varredura é linear no número de incógnitas.

## Substituição regressiva

Após a varredura progressiva, o sistema é bidiagonal superior. Resolva da última equação para cima.

O trabalho total é linear no número de incógnitas, e é por isso que o algoritmo é preferido em relação à eliminação geral para sistemas tridiagonais.

Um pivô da diagonal pode ser pequeno mesmo quando a matriz é não singular, então o pivoteamento ainda pode ser necessário para a estabilidade.
