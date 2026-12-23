> Conteúdo adaptado de [Algebrica](https://algebrica.org/systems-of-linear-equations/), CC BY-NC 4.0

## O que é um sistema linear?

Sistemas lineares modelam problemas em que múltiplas condições devem ser satisfeitas ao mesmo tempo. Eles formam a base de muitos métodos de resolução em álgebra e matemática aplicada. Dadas \( n \) variáveis \( x_1, x_2, \dots, x_n \), um sistema é chamado de linear se todas as equações forem [equações lineares](<../linear-equations>), ou seja, cada variável aparece elevada à primeira potência, sem produtos entre variáveis. A forma padrão de um sistema linear com \( m \) equações e \( n \) incógnitas é escrita como:

\[\begin{cases} a_{11}x_1 + a_{12}x_2 + \dots + a_{1n}x_n = b_1 \\\\[0.5em] a_{21}x_1 + a_{22}x_2 + \dots + a_{2n}x_n = b_2 \\\\[0.5em] \quad\vdots \\\\[0.5em] a_{m1}x_1 + a_{m2}x_2 + \dots + a_{mn}x_n = b_m \end{cases} \]

Em um sistema linear escrito na forma padrão, os coeficientes \( a_{ij} \) representam o valor que multiplica a variável \( x_j \) na \( i \)-ésima equação.

## Sistemas homogêneos

Cada \( b_i \) denota o termo constante (também chamado de termo conhecido) no lado direito da \( i \)-ésima equação. Se todos os termos constantes forem zero, isto é, \( \forall i,\ b_i = 0 \), o sistema é chamado de **homogêneo**.

\[\begin{cases} a_{11}x_1 + a_{12}x_2 + \dots + a_{1n}x_n = 0 \\\\[0.5em] a_{21}x_1 + a_{22}x_2 + \dots + a_{2n}x_n = 0 \\\\[0.5em] \quad\vdots \\\\[0.5em] a_{m1}x_1 + a_{m2}x_2 + \dots + a_{mn}x_n = 0 \end{cases} \]

## Soluções

Resolver um sistema linear significa encontrar uma \( n \)-upla ordenada de valores denotada por \( (s_1, s_2, \dots, s_n) \), que satisfaça todas as equações do sistema.

  * Um sistema é dito **consistente** (ou possível) se existir pelo menos uma solução, e suas equações são compatíveis.
  * Se não existir solução, o sistema é chamado de **inconsistente** (ou impossível), e suas equações são incompatíveis.
  * Se houver apenas uma solução, o sistema é chamado de **determinado**.
  * Se houver infinitas soluções, ele é chamado de **indeterminado**.


Sistemas lineares são definidos por seus coeficientes e constantes, que podem ser naturalmente organizados em [matrizes](<../matrices>). Essa conexão nos permite representar o sistema de forma compacta e aplicar métodos matriciais para analisá-lo e resolvê-lo.

Qualquer sistema linear na forma padrão pode ser representado por uma matriz \( m \times n \), em que \( m \) é o número de equações e \( n \) é o número de variáveis. A matriz formada pelos coeficientes das variáveis é chamada de **matriz dos coeficientes**:

\[A = \begin{bmatrix} a_{11} & a_{12} & \cdots & a_{1n} \\\\[0.5em] a_{21} & a_{22} & \cdots & a_{2n} \\\\[0.5em] \vdots & \vdots & \ddots & \vdots \\\\[0.5em] a_{m1} & a_{m2} & \cdots & a_{mn} \end{bmatrix} \]

Os termos constantes e as variáveis podem ser organizados em dois [vetores](<../vectors/>) coluna:

\[X = \begin{bmatrix} x_1 \\\ x_2 \\\ \vdots \\\ x_n \end{bmatrix} \quad\quad B = \begin{bmatrix} b_1 \\\ b_2 \\\ \vdots \\\ b_m \end{bmatrix} \]

Portanto, o sistema pode ser reescrito na forma matricial como:

\[A \cdot X = B \]

##### Essa forma compacta resume todo o sistema, em que \( A \) é a matriz dos coeficientes, \( X \) é o vetor das variáveis e \( B \) é o vetor das constantes.

## Por que a forma matricial é importante?

Resolver sistemas de equações lineares pode se tornar desafiador, especialmente à medida que o número de equações e variáveis aumenta. Embora exploremos vários métodos de resolução, vale notar que reescrever um sistema na forma matricial é particularmente útil. Ela fornece uma representação mais compacta e frequentemente simplifica o processo de encontrar soluções.

## Como resolver um sistema linear com o mesmo número de equações e incógnitas (\( n = m \))

Um sistema linear com \( n \) equações e \( n \) incógnitas pode ser resolvido pelo método da [matriz inversa](<../inverse-matrix/>). Se a matriz dos coeficientes \( A \) for não singular, isto é, se seu determinante for diferente de zero, o sistema \(A \cdot X = B\) tem solução única, dada por:

\[X = A^{-1}B \]

## Exemplo

Vamos resolver um exemplo relativamente simples: um sistema linear com 3 equações e 3 incógnitas, em que \( n = m \).

\[\begin{cases} x_1 + x_2 + x_3 = 3 \\\\[0.5em] 2x_1 + x_2 + x_3 = 4 \\\\[0.5em] 2x_1 + x_2 + 3x_3 = 8 \end{cases} \]


Primeiro, vamos determinar a matriz dos coeficientes \( A \) e calcular o determinante:

\[A = \begin{bmatrix} 1 & 1 & 1 \\\ 2 & 1 & 1 \\\ 2 & 1 & 3 \end{bmatrix} \quad \det(A) = -2 \]

##### Consulte a seção sobre [cálculo do determinante](<../determinant/>) de uma matriz quadrada para compreender melhor o método.


Como o determinante da matriz é diferente de zero, a matriz é não singular e sua inversa pode ser calculada.

\[A^{-1} = \begin{bmatrix} -\dfrac{1}{2} & -\dfrac{1}{2} & \dfrac{1}{2} \\\ 0 & -\dfrac{1}{2} & \dfrac{1}{2} \\\ \dfrac{1}{2} & 1 & -\dfrac{1}{2} \end{bmatrix} \]

##### Consulte a seção sobre o cálculo da [matriz inversa](<../inverse-matrix>) para ver todos os passos.


Agora expressamos o sistema como \( X = A^{-1}B \) para determinar as incógnitas:

\[\begin{bmatrix} x_1 \\\ x_2 \\\ x_3 \end{bmatrix} = \begin{bmatrix} -\dfrac{1}{2} & -\dfrac{1}{2} & \dfrac{1}{2} \\\ 0 & -\dfrac{1}{2} & \dfrac{1}{2} \\\ \dfrac{1}{2} & 1 & -\dfrac{1}{2} \end{bmatrix} \cdot \begin{bmatrix} 3 \\\ 4 \\\ 8 \end{bmatrix} \]


Agora calculamos os valores de \( x_1 \), \( x_2 \) e \( x_3 \) a partir da equação matricial.

\[\begin{aligned} x_1 &= -\dfrac{1}{2} \cdot 3 - \dfrac{1}{2} \cdot 4 + \dfrac{1}{2} \cdot 8 = \dfrac{1}{2} \\\\[0.5em] x_2 &= 0 \cdot 3 - \dfrac{1}{2} \cdot 4 + \dfrac{1}{2} \cdot 8 = 2 \\\\[0.5em] x_3 &= \dfrac{1}{2} \cdot 3 + 1 \cdot 4 - \dfrac{1}{2} \cdot 8 = \dfrac{3}{2} \end{aligned} \]

Portanto, as soluções do sistema são:

\[x_1 = \dfrac{1}{2} \quad\quad x_2 = 2 \quad\quad x_3 = \dfrac{3}{2} \]
