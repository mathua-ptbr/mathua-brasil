# Decomposição de Cholesky

A decomposição de Cholesky escreve uma matriz positiva definida como L vezes L transposta, com L triangular inferior. É a raiz quadrada matricial usada em mínimos quadrados e simulação.

## O fator de Cholesky

Para uma matriz positiva definida 2x2, o fator L tem a forma p, 0, q, r. A entrada (1,1) de A é p ao quadrado. A entrada (2,1) é p vezes q, e a entrada (2,2) é q ao quadrado mais r ao quadrado.

## Lendo o fator

As entradas da diagonal de L são positivas. A primeira entrada da diagonal é a raiz quadrada da entrada (1,1) de A. A entrada inferior é a entrada (2,1) dividida pela primeira entrada da diagonal.

## Determinante

O determinante de A é o quadrado do determinante de L. Para o fator 2x2, isso é p ao quadrado vezes r ao quadrado. O determinante é positivo porque A é positiva definida.

As três seções formam uma cadeia. A primeira nomeia o objeto, a segunda realiza o cálculo e a terceira lê o resultado em contexto. A prática pede uma família de cada seção, de modo que os três movimentos permaneçam conectados.
