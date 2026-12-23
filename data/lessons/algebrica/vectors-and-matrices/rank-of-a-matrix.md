# Posto de uma Matriz


## Definição

O posto de uma matriz \( A \), denotado por \( r(A) \) ou \( \mathrm{rank}(A) \), é o número máximo de linhas (ou, equivalentemente, colunas) linearmente independentes de \( A \). Para uma matriz \( A \) de ordem \( m \times n \), o posto satisfaz:

\[
0 \leq r(A) \leq \min(m,n)
\]

O posto de uma matriz \( A \) é igual à dimensão da imagem da transformação linear associada \( T_A : \mathbb{R}^n \to \mathbb{R}^m \), definida por \( T_A(\mathbf{x}) = A\mathbf{x} \). A quantidade complementar \( n - r(A) \) é a dimensão do núcleo de \( T_A \), o subespaço dos vetores levados em zero. Essas duas quantidades estão relacionadas pelo teorema do posto e da nulidade: para qualquer \( A \in M_{m,n}(\mathbb{R}) \) temos:

\[
\mathrm{rank}(A) + \mathrm{nullity}(A) = n
\]

> O posto é um dos invariantes mais fundamentais de uma matriz. Ele determina a compatibilidade de sistemas de equações lineares por meio do teorema de Rouché-Capelli e coincide com a condição \( r(A) = n \) para que uma matriz quadrada seja invertível

## Submatrizes e menores

Uma submatriz de uma matriz \( A \in M_{m,n}(\mathbb{R}) \) é qualquer matriz obtida selecionando \( k \) linhas e \( h \) colunas de \( A \), preservando a ordem original dos elementos, com \( k \leq m \) e \( h \leq n \). Por exemplo, selecionando as linhas 1 e 3 e as colunas 1, 2 e 4 de uma matriz \( A \) de ordem \( 3 \times 4 \), obtém-se a submatriz \( 2 \times 3 \):

\[
B = \begin{pmatrix}
a_{11} & a_{12} & a_{14} \\[6pt]
a_{31} & a_{32} & a_{34}
\end{pmatrix}
\]

Um menor de ordem \( p \) de uma matriz \( A \) é o determinante de uma submatriz quadrada de tamanho \( p \times p \) extraída de \( A \). Como o determinante é definido apenas para matrizes quadradas, somente submatrizes quadradas dão origem a menores.

## Definição por meio de menores

O posto de uma matriz \( A \) é o maior inteiro \( r \) tal que pelo menos um menor de ordem \( r \) seja não nulo. Equivalentemente, todos os menores de ordem \( r+1 \) são nulos.

O exemplo a seguir calcula o posto de uma matriz \( 3 \times 4 \). Considere:

\[
A = \begin{pmatrix}
1 & 2 & 3 & 4 \\[6pt]
2 & 4 & 6 & 8 \\[6pt]
1 & 0 & 1 & 2
\end{pmatrix}
\]

A segunda linha é exatamente o dobro da primeira, então qualquer menor de ordem \( 3 \times 3 \) que envolva ambas as linhas terá duas linhas proporcionais e, portanto, será nulo. Pode-se verificar que todos os menores de ordem 3 são nulos. No entanto, a submatriz \( 2 \times 2 \) extraída das linhas 1 e 3 e das colunas 1 e 2 fornece:

\[
\det\begin{pmatrix} 1 & 2 \\[6pt] 1 & 0 \end{pmatrix} = 0-2 = -2 \neq 0
\]

Como existe um menor não nulo de ordem 2 e todos os menores de ordem 3 são nulos, o posto de \( A \) é:

\[
r(A) = 2
\]

## Cálculo do posto por eliminação de Gauss

Para matrizes de ordem elevada, calcular todos os menores é impraticável. O método computacional padrão é a eliminação de Gauss: reduzir \( A \) à forma escalonada aplicando operações elementares sobre as linhas, que não alteram o posto. O posto é igual ao número de linhas não nulas da matriz reduzida. Considere a matriz do exemplo anterior:

\[
A = \begin{pmatrix}
1 & 2 & 3 & 4 \\[6pt]
2 & 4 & 6 & 8 \\[6pt]
1 & 0 & 1 & 2
\end{pmatrix}
\]

Subtraindo duas vezes a primeira linha da segunda, e a primeira linha da terceira:

\[
\begin{pmatrix}
1 & 2 & 3 & 4 \\[6pt]
0 & 0 & 0 & 0 \\[6pt]
0 & -2 & -2 & -2
\end{pmatrix}
\]

Trocando a segunda e a terceira linhas:

\[
\begin{pmatrix}
1 & 2 & 3 & 4 \\[6pt]
0 & -2 & -2 & -2 \\[6pt]
0 & 0 & 0 & 0
\end{pmatrix}
\]

A forma escalonada tem 2 linhas não nulas, confirmando \( r(A) = 2 \).

## Propriedades do posto

- \( r(A) = 0 \) se e somente se \( A \) é a matriz nula.
- Para uma matriz quadrada \( A \) de ordem \( n \), \( r(A) = n \) se e somente se \( A \) é não singular, isto é, \( \det(A) \neq 0 \).
- \( r(A) = r(A^{\mathrm{T}}) \). O posto não se altera por transposição.
- \( r(A+B) \leq r(A) + r(B) \).
- \( r(AB) \leq \min(r(A),\, r(B)) \).

> O posto aparece no teorema de Rouché-Capelli, que caracteriza a compatibilidade de um sistema de equações lineares \( A\mathbf{x} = \mathbf{b} \): o sistema é compatível se e somente se \( r(A) = r(A|\mathbf{b}) \), em que \( A|\mathbf{b} \) denota a matriz ampliada. Quando compatível, o espaço solução tem dimensão \( n - r(A) \).
