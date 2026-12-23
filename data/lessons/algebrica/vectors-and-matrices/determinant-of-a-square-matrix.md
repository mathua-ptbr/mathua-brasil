# Determinante de uma Matriz Quadrada


## Definição

A toda matriz quadrada de ordem \( n \) pode-se associar um número real chamado de determinante da matriz, denotado por \( \det(A) \) ou \( |A| \). O determinante é uma função com valores escalares que codifica tanto propriedades algébricas quanto geométricas da transformação linear associada:

\[
\det : M_n(\mathbb{R}) \to \mathbb{R}
\]

Ele determina se a matriz é invertível e mede o fator pelo qual a transformação escala volumes. Aparece na solução explícita de sistemas de equações lineares por meio da regra de Cramer e desempenha um papel central no estudo de autovalores e transformações lineares.

O determinante de uma matriz de ordem 1 é o próprio elemento:

\[
A = \begin{pmatrix} a_{11} \end{pmatrix} \implies \det(A) = a_{11}
\]

Para uma matriz quadrada de ordem 2, o determinante é a diferença entre o produto dos elementos da diagonal principal e o produto dos elementos da diagonal secundária:

\[
A = \begin{pmatrix} a_{11} & a_{12} \\[6pt] a_{21} & a_{22} \end{pmatrix}
\implies
\det(A) = a_{11} \cdot a_{22}-a_{21} \cdot a_{12}
\]

Por exemplo:

\[
A = \begin{pmatrix} 3 & 2 \\[6pt] 1 & 4 \end{pmatrix}
\implies
\det(A) = 3 \cdot 4-1 \cdot 2 = 10
\]

## Matrizes diagonais e triangulares

Para uma matriz diagonal, isto é, uma matriz quadrada em que todos os elementos fora da diagonal são nulos, o determinante é igual ao produto dos elementos da diagonal principal:

\[
A = \begin{pmatrix}
a_{11} & 0 & \cdots & 0 \\[6pt]
0 & a_{22} & \cdots & 0 \\[6pt]
\vdots & \vdots & \ddots & \vdots \\[6pt]
0 & 0 & \cdots & a_{nn}
\end{pmatrix}
\implies
\det(A) = a_{11} \cdot a_{22} \cdot \ldots \cdot a_{nn}
\]

O mesmo resultado vale para matrizes triangulares superiores e inferiores. Em ambos os casos, o determinante é o produto das entradas da diagonal, pois todos os termos adicionais da expansão se anulam.

## Expansão de Laplace

O determinante de uma matriz quadrada de ordem \( n \geq 3 \) pode ser calculado recursivamente usando a expansão por cofatores, também conhecida como expansão de Laplace. Dada uma matriz quadrada \( A = (a_{ij}) \) de ordem \( n \), o menor complementar \( M_{ij} \) é o determinante da submatriz \( (n-1) \times (n-1) \) obtida ao se eliminar a \( i \)-ésima linha e a \( j \)-ésima coluna de \( A \). O cofator \( C_{ij} \) é definido como:

\[
C_{ij} = (-1)^{i+j} \cdot M_{ij}
\]

O fator de sinal \( (-1)^{i+j} \) é positivo quando \( i+j \) é par e negativo quando \( i+j \) é ímpar. O determinante de \( A \) é então obtido expandindo ao longo de qualquer linha \( i \):

\[
\det(A) = \sum_{k=1}^{n} a_{ik} \cdot C_{ik} = \sum_{k=1}^{n} a_{ik} \cdot (-1)^{i+k} \cdot M_{ik}
\]

O mesmo resultado é obtido expandindo ao longo de qualquer coluna \( j \):

\[
\det(A) = \sum_{k=1}^{n} a_{kj} \cdot C_{kj}
\]

O exemplo a seguir ilustra o cálculo para uma matriz de ordem 3. Considere:

\[
A = \begin{pmatrix}
2 & 0 & -1 \\[6pt]
3 & -2 & 0 \\[6pt]
1 & 4 & 1
\end{pmatrix}
\]

Expandindo ao longo da primeira linha, calculamos a contribuição do cofator de cada elemento.


Para \( a_{11} = 2 \), o menor complementar é o determinante da submatriz obtida ao se eliminar a linha 1 e a coluna 1:

\[
C_{11} = (-1)^{1+1} \cdot \det\begin{pmatrix} -2 & 0 \\[6pt] 4 & 1 \end{pmatrix} = (+1) \cdot (-2-0) = -2
\]

A contribuição é \( a_{11} \cdot C_{11} = 2 \cdot (-2) = -4 \).


Para \( a_{12} = 0 \), o menor complementar é:

\[
C_{12} = (-1)^{1+2} \cdot \det\begin{pmatrix} 3 & 0 \\[6pt] 1 & 1 \end{pmatrix} = (-1) \cdot (3-0) = -3
\]

A contribuição é \( a_{12} \cdot C_{12} = 0 \cdot (-3) = 0 \).


Para \( a_{13} = -1 \), o menor complementar é:

\[
C_{13} = (-1)^{1+3} \cdot \det\begin{pmatrix} 3 & -2 \\[6pt] 1 & 4 \end{pmatrix} = (+1) \cdot (12+2) = 14
\]

A contribuição é \( a_{13} \cdot C_{13} = (-1) \cdot 14 = -14 \).


Somando as três contribuições, obtemos:

\[
\det(A) = -4 + 0 + (-14) = -18
\]

> O custo computacional da expansão de Laplace cresce fatorialmente com a ordem da matriz, resultando em uma complexidade de tempo de \( O(n!) \). Por esse motivo, o método é impraticável para matrizes grandes em aplicações numéricas, nas quais algoritmos mais eficientes, como a decomposição LU, são preferidos.

## Regra de Sarrus

Para matrizes de ordem 3, o determinante pode ser calculado usando a regra de Sarrus, um método mnemônico direto equivalente à expansão de Laplace. Dada a matriz:

\[
A = \begin{pmatrix}
a_{11} & a_{12} & a_{13} \\[6pt]
a_{21} & a_{22} & a_{23} \\[6pt]
a_{31} & a_{32} & a_{33}
\end{pmatrix}
\]

o determinante é:

\[
\begin{aligned}
\det(A) &= a_{11} a_{22} a_{33} + a_{12} a_{23} a_{31} + a_{13} a_{21} a_{32} \\[6pt]
&\quad - a_{13} a_{22} a_{31} - a_{11} a_{23} a_{32} - a_{12} a_{21} a_{33}
\end{aligned}
\]

Os três termos positivos correspondem aos produtos ao longo das três diagonais principais (do canto superior esquerdo ao inferior direito), e os três termos negativos correspondem aos produtos ao longo das três diagonais secundárias (do canto superior direito ao inferior esquerdo). Uma maneira conveniente de visualizar isso é acrescentar as duas primeiras colunas de \( A \) à sua direita:

\[
\begin{pmatrix}
a_{11} & a_{12} & a_{13} & \color{gray}{a_{11}} & \color{gray}{a_{12}} \\[6pt]
a_{21} & a_{22} & a_{23} & \color{gray}{a_{21}} & \color{gray}{a_{22}} \\[6pt]
a_{31} & a_{32} & a_{33} & \color{gray}{a_{31}} & \color{gray}{a_{32}}
\end{pmatrix}
\]

O exemplo a seguir aplica a regra de Sarrus a uma matriz concreta. Considere:

\[
A = \begin{pmatrix}
1 & -2 & 3 \\[6pt]
0 & 4 & -1 \\[6pt]
2 & 1 & 0
\end{pmatrix}
\]

Obtemos:

\[
\begin{aligned}
\det(A) &= (1)(4)(0) + (-2)(-1)(2) + (3)(0)(1) \\[6pt]
&\quad - (3)(4)(2) - (1)(-1)(1) - (-2)(0)(0) \\[6pt]
&= 0 + 4 + 0 - 24 + 1 + 0 \\[6pt]
&= -19
\end{aligned}
\]

> A regra de Sarrus se aplica exclusivamente a matrizes de ordem 3. Ela não se generaliza para ordens superiores.

## Propriedades do determinante

A seguir estão as propriedades fundamentais do determinante.

- Se \( A \) tem uma linha ou coluna inteira de zeros, então \( \det(A) = 0 \).
- Se duas linhas ou duas colunas de \( A \) são proporcionais, então \( \det(A) = 0 \). De modo mais geral, se uma linha ou coluna é combinação linear das outras, então \( \det(A) = 0 \).
- Se todos os elementos de uma linha ou coluna são multiplicados por um escalar \( k \), o determinante é multiplicado por \( k \). Equivalentemente, um fator escalar pode ser extraído de qualquer linha ou coluna: \( \det(kA) = k^n \det(A) \) para uma matriz de ordem \( n \).
- O determinante de um produto é igual ao produto dos determinantes: \( \det(AB) = \det(A) \cdot \det(B) \).
- O determinante da transposta é igual ao determinante da matriz original: \( \det(A^{\mathrm{T}}) = \det(A) \).
- Uma matriz quadrada \( A \) é invertível se e somente se \( \det(A) \neq 0 \). Quando \( \det(A) = 0 \), a matriz é chamada de singular, como discutido no verbete sobre a matriz inversa.
