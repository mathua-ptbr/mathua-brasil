# Matrizes


## Introdução

Uma matriz é um arranjo retangular de números reais dispostos em linhas e colunas. Uma matriz com \( m \) linhas e \( n \) colunas tem dimensões \( m \times n \) e é chamada de matriz \( m \times n \). Por exemplo, uma matriz \( 3 \times 2 \) tem 3 linhas e 2 colunas. Cada número que aparece em uma matriz é chamado de elemento. Os elementos são identificados por dois índices subscritos: o primeiro indica a linha e o segundo, a coluna. Assim, \( a_{2,3} \) denota o elemento da segunda linha e terceira coluna. Uma matriz \( A \) de dimensões \( m \times n \) é escrita da seguinte forma:

\[
A = \begin{pmatrix}
a_{11} & a_{12} & \cdots & a_{1n} \\[6pt]
a_{21} & a_{22} & \cdots & a_{2n} \\[6pt]
\vdots & \vdots & \ddots & \vdots \\[6pt]
a_{m1} & a_{m2} & \cdots & a_{mn}
\end{pmatrix}
\]

Isso também é escrito na forma compacta como \( A = (a_{ij}) \), em que \( a_{ij} \) denota o elemento da \( i \)-ésima linha e \( j \)-ésima coluna, com \( 1 \leq i \leq m \) e \( 1 \leq j \leq n \).

> O conjunto de todas as matrizes \( m \times n \) com entradas reais forma um grupo abeliano em relação à adição. Quando restrito a matrizes quadradas de ordem \( n \), a estrutura adicional da multiplicação de matrizes faz de \( M_{n\times n}(\mathbb{R}) \) um anel. O subconjunto das matrizes invertíveis de ordem \( n \) forma um grupo em relação à multiplicação, conhecido como grupo linear geral \( GL(n, \mathbb{R}) \).

## Vetores e a matriz nula

Uma matriz formada por uma única linha é chamada de vetor linha, e uma matriz formada por uma única coluna é chamada de vetor coluna. A seguir, temos um vetor linha \( A \) com 3 colunas e um vetor coluna \( B \) com 3 linhas:

\[
A = \begin{pmatrix} a_1 & a_2 & a_3 \end{pmatrix}
\qquad
B = \begin{pmatrix} b_1 \\[6pt] b_2 \\[6pt] b_3 \end{pmatrix}
\]

Uma matriz em que todos os elementos são iguais a zero é chamada de matriz nula, denotada por \( O \). A matriz nula desempenha o papel de elemento neutro da adição de matrizes, como discutido a seguir.

> Vetores linha e vetores coluna são matrizes no sentido usual e obedecem a todas as mesmas regras algébricas. Eles são tratados aqui como casos especiais por clareza, mas são estudados mais amplamente no contexto de combinações lineares e espaços vetoriais.

## Matrizes quadradas e tipos especiais

Uma matriz é chamada de quadrada quando seu número de linhas é igual ao seu número de colunas, ou seja, quando tem dimensões \( n \times n \). O número inteiro \( n \) é chamado de ordem da matriz. Em uma matriz quadrada, os elementos \( a_{ij} \) para os quais \( i = j \) formam a diagonal principal. Os elementos para os quais \( i + j = n+1 \) formam a diagonal secundária:

\[
A = \begin{pmatrix}
\boldsymbol{a_{11}} & a_{12} & a_{13} \\[6pt]
a_{21} & \boldsymbol{a_{22}} & a_{23} \\[6pt]
a_{31} & a_{32} & \boldsymbol{a_{33}}
\end{pmatrix}
\]

Uma matriz quadrada em que todos os elementos fora da diagonal principal são zero é chamada de matriz diagonal. A seguir, temos um exemplo de matriz diagonal \( 3 \times 3 \):

\[
D = \begin{pmatrix}
4 & 0 & 0 \\[6pt]
0 & 5 & 0 \\[6pt]
0 & 0 & 6
\end{pmatrix}
\]

Uma matriz quadrada é chamada de triangular superior se todos os elementos abaixo da diagonal principal forem zero, e de triangular inferior se todos os elementos acima da diagonal principal forem zero:

\[
U = \begin{pmatrix}
2 & -1 & 3 \\[6pt]
0 & 5 & 4 \\[6pt]
0 & 0 & 7
\end{pmatrix}
\qquad
L = \begin{pmatrix}
3 & 0 & 0 \\[6pt]
-2 & 6 & 0 \\[6pt]
5 & 1 & 4
\end{pmatrix}
\]

Uma matriz quadrada \( A \) é chamada de simétrica se for igual à sua própria transposta, ou seja, se \( A = A^{\mathrm{T}} \). Isso significa que \( a_{ij} = a_{ji} \) para todos os \( i \) e \( j \): o elemento da linha \( i \) e coluna \( j \) é igual ao elemento da linha \( j \) e coluna \( i \). A seguir, temos uma matriz simétrica \( 3 \times 3 \):

\[
S = \begin{pmatrix}
1 & 3 & -2 \\[6pt]
3 & 0 & 5 \\[6pt]
-2 & 5 & 4
\end{pmatrix}
\]

> Matrizes simétricas surgem naturalmente em muitas áreas da matemática, incluindo formas quadráticas, espaços com produto interno e teoria espectral. Toda matriz simétrica real tem autovalores reais e uma base ortogonal de autovetores, resultado conhecido como teorema espectral.

## Transposta

A transposta de uma matriz \( A \) de dimensões \( m \times n \), denotada por \( A^{\mathrm{T}} \), é a matriz de dimensões \( n \times m \) obtida pela troca das linhas e colunas de \( A \). Formalmente, o elemento na posição \( (i,j) \) de \( A^{\mathrm{T}} \) é o elemento na posição \( (j,i) \) de \( A \). Por exemplo:

\[
A = \begin{pmatrix}
2 & -1 & 3 \\[6pt]
7 & 5 & 4 \\[6pt]
9 & 6 & 8
\end{pmatrix}
\qquad
A^{\mathrm{T}} = \begin{pmatrix}
2 & 7 & 9 \\[6pt]
-1 & 5 & 6 \\[6pt]
3 & 4 & 8
\end{pmatrix}
\]

A transposta satisfaz as seguintes propriedades, para matrizes \( A \) e \( B \) de dimensões compatíveis e qualquer escalar \( k \):

- \( (A^{\mathrm{T}})^{\mathrm{T}} = A \)
- \( (A + B)^{\mathrm{T}} = A^{\mathrm{T}} + B^{\mathrm{T}} \)
- \( (kA)^{\mathrm{T}} = k A^{\mathrm{T}} \)
- \( (AB)^{\mathrm{T}} = B^{\mathrm{T}} A^{\mathrm{T}} \)

> A identidade \( (AB)^{\mathrm{T}} = B^{\mathrm{T}} A^{\mathrm{T}} \) inverte a ordem dos fatores. Essa inversão é necessária porque a multiplicação de matrizes não é comutativa, e ela reaparece em vários outros contextos, incluindo o da inversa de um produto.

## Matriz oposta

A matriz oposta de uma matriz \( A \), denotada por \( -A \), é a matriz obtida ao trocar o sinal de cada elemento de \( A \): cada entrada \( a_{ij} \) torna-se \( -a_{ij} \). As matrizes \( A \) e \( -A \) têm as mesmas dimensões, e sua soma é a matriz nula:

\[
A + (-A) = O
\]

Por exemplo:

\[
A = \begin{pmatrix}
2 & -1 & 3 \\[6pt]
7 & 5 & 4 \\[6pt]
9 & 6 & 8
\end{pmatrix}
\qquad
-A = \begin{pmatrix}
-2 & 1 & -3 \\[6pt]
-7 & -5 & -4 \\[6pt]
-9 & -6 & -8
\end{pmatrix}
\]

## Adição e subtração de matrizes

Duas matrizes só podem ser somadas ou subtraídas se tiverem as mesmas dimensões. Dadas duas matrizes \( m \times n \), \( A = (a_{ij}) \) e \( B = (b_{ij}) \), sua soma \( C = A + B \) é a matriz \( m \times n \) definida por:

\[
c_{ij} = a_{ij}+b_{ij}
\]

Ou seja, cada elemento de \( C \) é a soma dos elementos correspondentes de \( A \) e \( B \). O exemplo a seguir ilustra o cálculo para duas matrizes \( 2 \times 3 \):

\[
A = \begin{pmatrix}
2 & -1 & 3 \\[6pt]
7 & 5 & 4
\end{pmatrix}
\qquad
B = \begin{pmatrix}
4 & 0 & -2 \\[6pt]
1 & 3 & 6
\end{pmatrix}
\]

A soma é:

\[
\begin{aligned}
A+B &= \begin{pmatrix}
2+4 & -1+0 & 3+(-2) \\[6pt]
7+1 & 5+3 & 4+6
\end{pmatrix} \\[12pt]
&= \begin{pmatrix}
6 & -1 & 1 \\[6pt]
8 & 8 & 10
\end{pmatrix}
\end{aligned}\\[20pt]
\]

A diferença \( A-B \) é definida como \( A+(-B) \), ou seja, a soma de \( A \) com a matriz oposta de \( B \). A adição de matrizes satisfaz as seguintes propriedades, para quaisquer matrizes \( A \), \( B \), \( C \) de dimensões \( m \times n \):

- Comutatividade: \( A+B = B+A \). A ordem em que duas matrizes são somadas não afeta o resultado.
- Associatividade: \( (A+B)+C = A+(B+C) \). Somas de três ou mais matrizes podem ser calculadas em qualquer agrupamento.
- Elemento neutro: \( A+O = A \), em que \( O \) é a matriz nula de mesmas dimensões. Somar a matriz nula deixa \( A \) inalterada.
- Elemento oposto: \( A+(-A) = O \). Toda matriz tem uma única matriz oposta.
## Multiplicação por escalar

Dada uma matriz \( A = (a_{ij}) \) de dimensões \( m \times n \) e um número real \( k \), o múltiplo escalar \( kA \) é a matriz \( m \times n \) cujo elemento na posição \( (i,j) \) é \( k \cdot a_{ij} \). Cada entrada da matriz é multiplicada por \( k \). Por exemplo, com \( k = 2 \):

\[
A = \begin{pmatrix}
1 & -2 & 4 \\[6pt]
0 & 3 & -1
\end{pmatrix}
\qquad
2A = \begin{pmatrix}
2 & -4 & 8 \\[6pt]
0 & 6 & -2
\end{pmatrix}
\]

A multiplicação por escalar satisfaz as seguintes propriedades, para matrizes \( A \) e \( B \) de mesmas dimensões e números reais \( k \) e \( h :\)

- Associatividade: \( k(hA) = (kh)A \). Multiplicações sucessivas por escalares podem ser combinadas em uma só.
- Distributividade em relação à adição de matrizes: \( k(A+B) = kA+kB \). Um escalar se distribui sobre uma soma de matrizes.
- Distributividade em relação à adição de escalares: \( (k+h)A = kA+hA \). Uma soma de escalares se distribui sobre uma única matriz.

## Multiplicação de matrizes

A multiplicação de matrizes é definida sob uma condição de compatibilidade: o produto \( AB \) só é definido quando o número de colunas de \( A \) é igual ao número de linhas de \( B \). Se \( A \) tem dimensões \( m \times n \) e \( B \) tem dimensões \( n \times p \), o produto \( C = AB \) é uma matriz de dimensões \( m \times p \), cujo elemento na posição \( (i,j) \) é definido por:

\[
c_{ij} = \sum_{k=1}^{n} a_{ik}\,b_{kj}
\]

Cada entrada \( c_{ij} \) é calculada tomando o produto escalar da \( i \)-ésima linha de \( A \) com a \( j \)-ésima coluna de \( B \): multiplicam-se as entradas correspondentes duas a duas e somam-se os resultados. O exemplo a seguir calcula o produto de uma matriz \( 2 \times 3 \), \( A \), por uma matriz \( 3 \times 2 \), \( B \):

\[
A = \begin{pmatrix}
1 & -2 & 3 \\[6pt]
0 & 4 & -1
\end{pmatrix}
\qquad
B = \begin{pmatrix}
2 & 0 \\[6pt]
-1 & 5 \\[6pt]
4 & -3
\end{pmatrix}
\]

As entradas \( c_{ij} \) da matriz produto \( AB \) são obtidas multiplicando cada linha de \( A \) por cada coluna de \( B \):

\[
\begin{aligned}
c_{11} &= (1)(2)+(-2)(-1)+(3)(4) = 16 \\[6pt]
c_{12} &= (1)(0)+(-2)(5)+(3)(-3) = -19 \\[6pt]
c_{21} &= (0)(2)+(4)(-1)+(-1)(4) = -8 \\[6pt]
c_{22} &= (0)(0)+(4)(5)+(-1)(-3) = 23
\end{aligned}
\]

O resultado é uma matriz \( 2 \times 2 \), consistente com as dimensões \( m \times p = 2 \times 2 \).

\[
C = AB = \begin{pmatrix}
16 & -19 \\[6pt]
-8 & 23
\end{pmatrix}
\]

> A multiplicação de matrizes não é comutativa em geral: mesmo quando \( AB \) e \( BA \) estão ambos definidos, tipicamente ocorre que \( AB \neq BA \). Isso distingue a multiplicação de matrizes da multiplicação de números reais e é uma de suas propriedades mais consequentes.


A matriz identidade de ordem \( n \), denotada por \( I_n \), é a matriz quadrada \( n \times n \) com uns na diagonal principal e zeros nas demais posições. Ela atua como elemento neutro multiplicativo: para qualquer matriz \( A \) de dimensões compatíveis,

\[
A \cdot I = I \cdot A = A
\]

Por exemplo:

\[
\begin{pmatrix}
3 & 5 \\[6pt]
1 & -2
\end{pmatrix}
\cdot
\begin{pmatrix}
1 & 0 \\[6pt]
0 & 1
\end{pmatrix}
=
\begin{pmatrix}
3 & 5 \\[6pt]
1 & -2
\end{pmatrix}
\]

A multiplicação de matrizes satisfaz as seguintes propriedades, para matrizes de dimensões compatíveis:

- Associatividade: \( (AB)C = A(BC) \). A ordem em que produtos sucessivos são calculados não afeta o resultado.
- Distributividade à esquerda: \( A(B+C) = AB+AC \). A multiplicação se distribui sobre a adição pela esquerda.
- Distributividade à direita: \( (B+C)A = BA+CA \). A multiplicação se distribui sobre a adição pela direita.
- Não comutatividade: em geral, \( AB \neq BA \), mesmo quando ambos os produtos estão definidos.


A toda matriz quadrada de ordem \( n \) associa-se um número real chamado de determinante da matriz, denotado por \( \det(A) \). O determinante codifica informações fundamentais sobre a matriz, incluindo se ela é invertível, como discutido no verbete sobre a matriz inversa.
