> Conteúdo adaptado de [Algebrica](https://algebrica.org/solving-linear-systems-using-gaussian-elimination/), CC BY-NC 4.0

## O que é a eliminação de Gauss

O método de Gauss, ou **eliminação de Gauss**, é uma técnica usada para resolver [sistemas](<../systems-of-linear-equations/>) de \( n \) equações lineares em \( n \) incógnitas. O processo consiste em aplicar uma sequência de operações de forma iterativa para eliminar uma variável de cada vez, transformando o sistema em uma forma fácil de resolver. Consideremos o seguinte sistema de equações:

\[\begin{cases} a_{11}x_1 + a_{12}x_2 + a_{13}x_3 = b_1 \\\\[0.5em] a_{21}x_1 + a_{22}x_2 + a_{23}x_3 = b_2 \\\\[0.5em] a_{31}x_1 + a_{32}x_2 + a_{33}x_3 = b_3 \end{cases} \]

##### Para aplicar o método, é essencial que o sistema seja quadrado, ou seja, que tenha o mesmo número de equações e de incógnitas, como o sistema \( 3 \times 3 \) mostrado acima.

## O processo envolve as seguintes etapas:

  * Eliminar a variável \( x_1 \) de todas as equações, exceto da primeira.
  * Eliminar a variável \( x_2 \) da terceira equação.
  * Resolver a terceira equação para encontrar o valor de \( x_3 \).
  * Fazer o caminho inverso para encontrar os valores das variáveis restantes.


##### Quando o algoritmo produz uma equação inconsistente ou indeterminada, o sistema não pode prosseguir: isso indica ou nenhuma solução ou um conjunto infinito de soluções.

## Conexão com matrizes

O método de eliminação de Gauss transforma uma [matriz](<../matrices>) em sua forma escalonada. O objetivo é reescrever a matriz de modo que cada posição de pivô (na diagonal principal) contenha um 1, e todas as entradas abaixo de cada pivô sejam 0. Por exemplo, partindo de uma matriz genérica:

\[A = \begin{bmatrix} a_{11} & a_{12} & a_{13} \\\ a_{21} & a_{22} & a_{23} \\\ a_{31} & a_{32} & a_{33} \end{bmatrix} \quad \xrightarrow{\text{para}} \quad \begin{bmatrix} 1 & b_{12} & b_{13} \\\ 0 & 1 & b_{23} \\\ 0 & 0 & 1 \end{bmatrix} \]

## Vamos começar eliminando a variável \( x_1 \) de todas as equações, exceto da primeira.

Para eliminar \( x_1 \) da segunda equação, multiplicamos a primeira equação por \( a_{21} \) e a segunda por \( a_{11} \). Em seguida, subtraímos as duas equações resultantes e substituímos a segunda equação pelo resultado. Obtemos:

\[\begin{cases} a_{11}x_1 + a_{12}x_2 + a_{13}x_3 = b_1 \\\\[0.5em] \left(a_{11}a_{22} - a_{21}a_{12}\right)x_2 + \left(a_{11}a_{23} - a_{21}a_{13}\right)x_3 = a_{11}b_2 - a_{21}b_1 \\\\[0.5em] a_{31}x_1 + a_{32}x_2 + a_{33}x_3 = b_3 \end{cases} \]

Para simplificar os cálculos, reescrevemos a segunda equação como:

\[a^\prime_{22} x_2 + a^\prime_{23} x_3 = b^\prime_2 \]

O sistema se torna:

\[\begin{cases} a_{11}x_1 + a_{12}x_2 + a_{13}x_3 = b_1 \\\\[0.5em] a^\prime_{22} x_2 + a^\prime_{23} x_3 = b^\prime_2\\\\[0.5em] a_{31}x_1 + a_{32}x_2 + a_{33}x_3 = b_3 \end{cases} \]


Agora, multiplicamos a primeira equação por \( a_{31} \) e a terceira equação por \( a_{11} \). Em seguida, subtraímos as duas equações resultantes e substituímos a terceira equação pelo resultado.

\[\begin{cases} a_{11}x_1 + a_{12}x_2 + a_{13}x_3 = b_1 \\\\[0.5em] a^\prime_{22} x_2 + a^\prime_{23} x_3 = b^\prime_2\\\\[0.5em] \left(a_{11}a_{32} - a_{31}a_{12}\right)x_2 + \left(a_{11}a_{33} - a_{31}a_{13}\right)x_3 = a_{11}b_3 - a_{31}b_1 \end{cases} \]

Reescrevemos a terceira equação como:

\[a^\prime_{32}x_2 + a^\prime_{33}x_3 = b'_3 \]

Obtemos:

\[\begin{cases} a_{11}x_1 + a_{12}x_2 + a_{13}x_3 = b_1 \\\\[0.5em] a^\prime_{22} x_2 + a^\prime_{23} x_3 = b^\prime_2\\\\[0.5em] a^\prime_{32}x_2 + a^\prime_{33}x_3 = b'_3\end{cases} \]

## Prosseguimos com a segunda etapa e eliminamos a variável \( x_2 \) da terceira equação.

Multiplicamos a segunda equação por \( a^\prime_{32} \) e a terceira equação por \( a^\prime_{22} \). Em seguida, subtraímos as duas equações resultantes e substituímos a terceira equação pelo resultado. Completando os cálculos como na primeira etapa, o sistema se reduz ao seguinte:

\[\begin{cases} a_{11}x_1 + a_{12} x_2 + a_{13} x_3 = b_1 \\\\[0.5em] a^\prime_{22} x_2 + a^\prime_{23} x_3 = b^\prime_2 \\\\[0.5em] a^{\prime\prime}_{33} x_3 = b^{\prime\prime}_3 \end{cases} \]

Obtivemos um sistema triangular. Nesse ponto, podemos resolver \( x_3 \) a partir da terceira equação, obtendo: \[x_3 = \frac{b^{\prime\prime_3}}{a^{\prime\prime_{33}}} \]

Agora podemos determinar cada variável, partindo do valor conhecido de \(x_3\).

## Exemplo

Vamos acompanhar um exemplo concreto de eliminação de Gauss aplicada a um sistema 3×3. Considere o seguinte sistema de equações lineares:

\[\begin{cases} x + y + z = 6 \\\\[0.5em] 2x + 3y + z = 14 \\\\[0.5em] x + 2y + 3z = 14 \end{cases} \]

Para eliminar \( x \) da segunda equação, subtraia \( 2 \times \) a equação 1 da equação 2:

\[(2x + 3y + z) - 2(x + y + z) = 0x + y - z = 2 \]


Agora elimine \( x \) da terceira equação subtraindo a equação 1 da equação 3:

\[(x + 2y + 3z) - (x + y + z) = 0x + y + 2z = 8 \]

O sistema se torna:

\[\begin{cases} x + y + z = 6 \\\\[0.5em] y - z = 2 \\\\[0.5em] y + 2z = 8 \end{cases} \]


Agora use a segunda equação como o novo pivô. Para eliminar \( y \) da terceira equação, subtraia a equação 2 da equação 3:

\[(y + 2z) - (y - z) = 3z = 6 \Rightarrow z = 2 \]

Substituindo de volta para encontrar as variáveis restantes. Da equação 2: \[y - z = 2 \rightarrow y = 2 + z = 2 + 2 = 4 \]

Da equação 1: \[x + y + z = 6 \Rightarrow x = 6 - y - z = 6 - 4 - 2 = 0 \]

A solução é

\[x = 0 \quad y = 4 \quad z = 2 \]
