> Conteúdo adaptado de [Algebrica](https://algebrica.org/cramers-rule/), CC BY-NC 4.0

## O que é a regra de Cramer?

A regra de Cramer fornece um método para resolver [sistemas](<../systems-of-linear-equations>) de \( n \) [equações lineares](<../linear-equations>) em \( n \) incógnitas, utilizando o determinante da [matriz](<../matrices>) de coeficientes do sistema. Essa regra se aplica apenas quando a matriz de coeficientes é quadrada e seu determinante é diferente de zero, garantindo que o sistema tenha solução única.

## Aplicando a regra de Cramer

Consideremos um sistema geral de \( n \) equações em \( n \) incógnitas:

\[\begin{cases} a_{11}x_1 + a_{12}x_2 + \dots + a_{1n}x_n = b_1 \\\\[0.5em] a_{21}x_1 + a_{22}x_2 + \dots + a_{2n}x_n = b_2 \\\\[0.5em] \quad\vdots \\\\[0.5em] a_{n1}x_1 + a_{n2}x_2 + \dots + a_{nn}x_n = b_n \end{cases} \]

Podemos reescrever o sistema usando notação matricial como \( A \cdot \mathbf{X} = \mathbf{B} \). O sistema se torna:

\[A = \begin{bmatrix} a_{11} & a_{12} & \cdots & a_{1n} \\\ a_{21} & a_{22} & \cdots & a_{2n} \\\ \vdots & \vdots & \ddots & \vdots \\\ a_{m1} & a_{n2} & \cdots & a_{nn} \end{bmatrix} \]

Os termos constantes e as variáveis podem ser organizados em dois [vetores](<../vectors/>) coluna:

\[X = \begin{bmatrix} x_1 \\\ x_2 \\\ \vdots \\\ x_n \end{bmatrix} \quad\quad B = \begin{bmatrix} b_1 \\\ b_2 \\\ \vdots \\\ b_m \end{bmatrix} \]


Suponha que a matriz de coeficientes \( A \) seja invertível, o que significa que seu determinante é diferente de zero (\(\det(A) \ne 0\)). Sob essa condição, o sistema tem solução única, e ela pode ser expressa usando a inversa de \( A \) como:

\[\begin{bmatrix} x_1 \\\ x_2 \\\ \vdots \\\ x_n \end{bmatrix} = \frac{1}{\det(A)} \begin{bmatrix} A_{11} & A_{21} & \cdots & A_{n1} \\\ A_{12} & A_{22} & \cdots & A_{n2} \\\ \vdots & \vdots & \ddots & \vdots \\\ A_{1n} & A_{2n} & \cdots & A_{nn} \\\ \end{bmatrix} \begin{bmatrix} b_1 \\\ b_2 \\\ \vdots \\\ b_n \end{bmatrix} \]

Esta é a forma geral da regra de Cramer, em que cada \( A_{ij} \) é o cofator do elemento \( a_{ji} \) na matriz original \( A \).

##### Neste contexto, \( A_{ij} \) refere-se ao cofator do elemento \( a_{ji} \) da matriz original \( A \), e não à entrada da própria matriz. A matriz usada aqui é a adjunta de \( A \), denotada por \( \text{adj}(A) \).


O valor da incógnita na posição \( k \) é dado por uma fração. Seu denominador é \( \det(A) \) e seu numerador é o determinante da matriz obtida substituindo a \( k \)-ésima coluna de \( A \) pela coluna dos termos constantes:

\[x_k = \frac{\det(A_k)}{\det(A)} \]

##### Para uma compreensão mais clara deste passo, veja a explicação detalhada no Exemplo 2.

## Soluções de sistemas homogêneos

Um [sistema homogêneo](<../systems-of-linear-equations>) é um sistema de equações lineares em que todos os termos constantes são zero. Esses sistemas sempre têm pelo menos uma solução: a solução trivial, em que todas as variáveis são zero. Mas algo interessante acontece quando observamos o determinante da matriz de coeficientes:

  * Se \( \det(A) \ne 0 \), o sistema tem apenas a solução trivial.
  * Se \( \det(A) = 0 \), o sistema admite infinitas soluções, incluindo soluções não triviais, em que pelo menos uma variável não é zero.


##### Sistemas homogêneos nunca ficam sem solução. Eles são sempre consistentes, mas o número de soluções depende inteiramente do determinante.

## Exemplo 1

Consideremos o seguinte sistema homogêneo de três equações em três incógnitas:

\[\begin{cases} x + y + z = 0 \\\\[0.5em] 2x - y + z = 0 \\\\[0.5em] 3x + y + 2z = 0 \end{cases} \]


Esse sistema pode ser escrito na forma matricial como \( A \cdot \mathbf{x} = \mathbf{0} \), em que a matriz de coeficientes é:

\[A = \begin{bmatrix} 1 & 1 & 1 \\\\[0.5em] 2 & -1 & 1 \\\\[0.5em] 3 & 1 & 2 \end{bmatrix} \]


Para entender a natureza das soluções, calculamos o determinante da matriz \( A \):

\[\begin{align*} \det(A) &= 1 \cdot (-1 \cdot 2 - 1 \cdot 1) -1 \cdot (2 \cdot 2 - 1 \cdot 3) +1 \cdot (2 \cdot 1 - (-1) \cdot 3) \\\\[0.5em] &= 1(-2 - 1) - 1(4 - 3) + 1(2 + 3) \\\\[0.5em] &= -3 - 1 + 5 \\\\[0.5em] & = 1 \end{align*} \]

Como o determinante é diferente de zero, o sistema admite apenas a solução trivial:

\[x = 0 \quad y = 0 \quad z = 0\]

##### Esse resultado está de acordo com a regra de Cramer: quando \( \det(A) \ne 0 \), a única solução possível para um sistema homogêneo é a trivial, pois todos os determinantes nos numeradores da fórmula de Cramer se tornam zero.

## Exemplo 2

Vamos resolver o seguinte sistema de duas equações lineares em duas incógnitas:

\[\begin{cases} 2x + 3y = 8 \\\\[0.5em] 4x - y = 2 \end{cases} \]


Identificamos a matriz de coeficientes \( A \), o vetor de incógnitas \( \mathbf{x} \) e o vetor de constantes \( \mathbf{b} \):

\[A = \begin{bmatrix} 2 & 3 \\\ 4 & -1 \end{bmatrix} \quad\quad \mathbf{x} = \begin{bmatrix} x \\\ y \end{bmatrix} \quad\quad \mathbf{b} = \begin{bmatrix} 8 \\\ 2 \end{bmatrix} \]


Calculamos o determinante da matriz de coeficientes \( A \):

\[\det(A) = 2 \cdot (-1) - 3 \cdot 4 = -2 - 12 = -14 \]

Como o determinante é diferente de zero, o sistema tem exatamente uma solução, e podemos aplicar a regra de Cramer.


Construímos a matriz \( A_1 \) substituindo a primeira coluna de \( A \) pelos termos constantes:

\[A_1 = \begin{bmatrix} 8 & 3 \\\ 2 & -1 \end{bmatrix} \quad \rightarrow \quad \det(A_1) = 8 \cdot (-1) - 3 \cdot 2 = -8 - 6 = -14 \]


Agora construímos \( A_2 \) substituindo a segunda coluna de \( A \) pelos termos constantes:

\[A_2 = \begin{bmatrix} 2 & 8 \\\ 4 & 2 \end{bmatrix} \quad \rightarrow \quad \det(A_2) = 2 \cdot 2 - 8 \cdot 4 = 4 - 32 = -28 \]


Agora calculamos os valores das incógnitas usando a fórmula:

\begin{align*} x &= \frac{\det(A_1)}{\det(A)} = \frac{-14}{-14} = 1 \\\\[0.5em] y &= \frac{\det(A_2)}{\det(A)} = \frac{-28}{-14} = 2 \end{align*}

A solução do sistema é:

\[x = 1 \quad\quad y = 2 \]

##### Lembre-se de que a solução de um sistema de equações lineares refere-se à \(n\)-upla de valores que satisfaz todas as equações do sistema simultaneamente. Neste caso, o par \( (x, y) = (1, 2) \) é a única combinação de valores que torna ambas as equações verdadeiras ao mesmo tempo.
