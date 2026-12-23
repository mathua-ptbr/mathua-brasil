# Matriz inversa


## Definição

Dada uma matriz quadrada de ordem \( n \), a inversa de \( A \), denotada por \( A^{-1} \), é a matriz tal que:

\[
A \\cdot A^{-1} = A^{-1} \\cdot A = I
\]

em que \( I \) é a matriz identidade de ordem \( n \). Quando tal matriz existe, ela é única. Uma matriz quadrada que admite inversa é chamada de invertível ou não singular. Uma matriz que não admite inversa é chamada de singular.

A matriz inversa representa a transformação linear que reverte o efeito da transformação original. Se \( A \) leva um vetor \( \\mathbf{x} \) em \( \\mathbf{b} \), isto é, \( A\\mathbf{x} = \\mathbf{b} \), então \( A^{-1} \) leva \( \\mathbf{b} \) de volta em \( \\mathbf{x} \):

\[
A\\mathbf{x} = \\mathbf{b} \\implies \\mathbf{x} = A^{-1}\\mathbf{b}
\]

Esse é precisamente o princípio que fundamenta a resolução de sistemas de equações lineares por meio da matriz inversa.

Uma matriz quadrada \( A \) é invertível se e somente se seu determinante é diferente de zero:

\[
A \\text{ é invertível} \\iff \\det(A) \\neq 0
\]

> A condição \( \\det(A) \\neq 0 \) é necessária e suficiente para a invertibilidade. Ela equivale a exigir que as linhas (ou colunas) de \( A \) sejam linearmente independentes e que o posto de \( A \) seja igual a \( n \). O conjunto de todas as matrizes invertíveis de ordem \( n \) forma um grupo sob a multiplicação de matrizes, conhecido como grupo linear geral \( GL(n, \\mathbb{R}) \), discutido no verbete sobre grupos.

## Propriedades da inversa

A matriz inversa satisfaz as seguintes propriedades, para matrizes quadradas \( A \) e \( B \) de ordem \( n \):

- \( (A^{-1})^{-1} = A \). A inversa da inversa é a matriz original.
- \( (AB)^{-1} = B^{-1} A^{-1} \). A inversa de um produto inverte a ordem dos fatores.
- \( (A^{\\mathrm{T}})^{-1} = (A^{-1})^{\\mathrm{T}} \). A inversa da transposta é igual à transposta da inversa.
- \( \\det(A^{-1}) = \\dfrac{1}{\\det(A)} \). O determinante da inversa é o inverso do determinante de \( A \).

> A inversão da ordem em \( (AB)^{-1} = B^{-1}A^{-1} \) é necessária pela mesma razão que na transposta: a multiplicação de matrizes não é comutativa, de modo que inverter um produto exige inverter cada fator e inverter a ordem entre eles.

## Cálculo da inversa: o método dos cofatores

A inversa de uma matriz quadrada \( A \) de ordem \( n \), quando existe, pode ser calculada pelo método dos cofatores. Dada uma matriz quadrada \( A = (a_{ij}) \), o menor \( M_{ij} \) é o determinante da submatriz \( (n-1) \\times (n-1) \) obtida ao se eliminar a \( i \)-ésima linha e a \( j \)-ésima coluna de \( A \). O cofator \( C_{ij} \) é definido por:

\[
C_{ij} = (-1)^{i+j} \\cdot M_{ij}
\]

A matriz dos cofatores \( C \) é a matriz cuja entrada na posição \( (i,j) \) é o cofator \( C_{ij} \). A transposta da matriz dos cofatores, denotada por \( C^{\\mathrm{T}} \), é chamada de adjunta de \( A \) e escrita como \( \\mathrm{adj}(A) \). A inversa é então dada por:

\[
A^{-1} = \\frac{1}{\\det(A)}\\, C^{\\mathrm{T}} = \\frac{1}{\\det(A)}\\, \\mathrm{adj}(A)
\]

O cálculo procede da seguinte forma: calcula-se o cofator \( C_{ij} \) para cada entrada de \( A \), monta-se a matriz dos cofatores \( C \), toma-se sua transposta para obter \( \\mathrm{adj}(A) \) e divide-se cada entrada por \( \\det(A) \).


## Exemplo

Considere a seguinte matriz:

\[
A = \\begin{pmatrix}
3 & 0 & 0 \\\\[6pt]
2 & 1 & 0 \\\\[6pt]
-1 & 4 & 2
\\end{pmatrix}
\]

Esta é uma matriz triangular inferior. Seu determinante é o produto das entradas da diagonal:

\[
\\begin{aligned}
C_{11} &= (+1) \qquad \\det\\begin{pmatrix} 1 & 0 \\\\[6pt] 4 & 2 \\end{pmatrix} & 2 \\\\[12pt]
C_{12} &= (-1) \qquad \\det\\begin{pmatrix} 2 & 0 \\\\[6pt] -1 & 2 \\end{pmatrix} & -4 \\\\[12pt]
C_{13} &= (+1) \qquad\\det\\begin{pmatrix} 2 & 1 \\\\[6pt] -1 & 4 \\end{pmatrix} & 9 \\\\[12pt]
C_{21} &= (-1) \qquad \\det\\begin{pmatrix} 0 & 0 \\\\[6pt] 4 & 2 \\end{pmatrix} & 0 \\\\[12pt]
C_{22} &= (+1) \qquad \\det\\begin{pmatrix} 3 & 0 \\\\[6pt] -1 & 2 \\end{pmatrix} & 6 \\\\[12pt]
C_{23} &= (-1) \qquad \\det\\begin{pmatrix} 3 & 0 \\\\[6pt] -1 & 4 \\end{pmatrix} & -12 \\\\[12pt]
C_{31} &= (+1) \qquad \\det\\begin{pmatrix} 0 & 0 \\\\[6pt] 1 & 0 \\end{pmatrix} & 0 \\\\[12pt]
C_{32} &= (-1) \qquad \\det\\begin{pmatrix} 3 & 0 \\\\[6pt] 2 & 0 \\end{pmatrix} & 0 \\\\[12pt]
C_{33} &= (+1) \qquad \\det\\begin{pmatrix} 3 & 0 \\\\[6pt] 2 & 1 \\end{pmatrix} & 3
\\end{aligned}
\]

A matriz dos cofatores \( C \) é montada a partir dos nove cofatores calculados acima:

\[
C = \\begin{pmatrix}
\\phantom{-}2 & -4 & \\phantom{-}9 \\\\[6pt]
\\phantom{-}0 & \\phantom{-}6 & -12 \\\\[6pt]
\\phantom{-}0 & \\phantom{-}0 & \\phantom{-}3
\\end{pmatrix}
\]

Tomando a transposta de \( C \), obtém-se a adjunta de \( A \):

\[
\\mathrm{adj}(A) = C^{\\mathrm{T}} = \\begin{pmatrix}
\\phantom{-}2 & \\phantom{-}0 & \\phantom{-}0 \\\\[6pt]
-4 & \\phantom{-}6 & \\phantom{-}0 \\\\[6pt]
\\phantom{-}9 & -12 & \\phantom{-}3
\\end{pmatrix}
\]

Dividindo por \( \\det(A) = 6 \):

\[
A^{-1} = \\frac{1}{6}
\\begin{pmatrix}
\\phantom{-}2 & \\phantom{-}0 & \\phantom{-}0 \\\\[6pt]
-4 & \\phantom{-}6 & \\phantom{-}0 \\\\[6pt]
\\phantom{-}9 & -12 & \\phantom{-}3
\\end{pmatrix}
=
\\begin{pmatrix}
\\dfrac{1}{3} & 0 & 0 \\\\[10pt]
-\\dfrac{2}{3} & 1 & 0 \\\\[10pt]
\\dfrac{3}{2} & -2 & \\dfrac{1}{2}
\\end{pmatrix}
\]

> O método dos cofatores é exato, mas computacionalmente caro para matrizes grandes, com complexidade \( O(n!) \) devido às avaliações de determinantes envolvidas. Na prática numérica, a inversa é tipicamente calculada por meio da eliminação de Gauss ou da decomposição LU, que atingem complexidade \( O(n^3) \).

## Inversão por eliminação de Gauss-Jordan

O método dos cofatores é conceitualmente transparente, mas seu custo computacional torna-se proibitivo à medida que a ordem da matriz cresce, pois herda o custo fatorial da avaliação de determinantes por expansão de Laplace. Na prática, a inversa de uma matriz é calculada de forma mais eficiente pela eliminação de Gauss-Jordan, que reduz o custo a \( O(n^3) \).

O procedimento começa pela construção da matriz aumentada obtida ao se colocar a matriz identidade \( I \) de mesma ordem à direita de \( A \):

\[
[\\, A \\mid I \\,]
\]

Aplicam-se então operações elementares sobre as linhas dessa matriz aumentada, com o objetivo de transformar o bloco da esquerda na identidade. As operações admitidas são as mesmas usadas na resolução de sistemas lineares: trocar duas linhas entre si, multiplicar uma linha por um escalar não nulo e somar a uma linha um múltiplo escalar de outra linha. Cada operação é aplicada simultaneamente aos dois blocos da matriz aumentada.

Quando o procedimento termina e o bloco da esquerda foi reduzido a \( I \), o bloco da direita contém a inversa:

\[
[\\, A \\mid I \\,] \\;\\longrightarrow\\; [\\, I \\mid A^{-1} \\,]
\]

O mesmo procedimento fornece um teste imediato de invertibilidade. Se, durante a redução, uma linha do bloco da esquerda se tornar inteiramente nula, a matriz \( A \) é singular e a inversa não existe.

> O método de Gauss-Jordan é o método de escolha sempre que a ordem da matriz ultrapassa três. O método dos cofatores conserva seu valor como definição e como ferramenta de raciocínio teórico, mas, para o cálculo explícito, Gauss-Jordan é consistentemente preferível.


### Exemplo

Considere, por exemplo, a seguinte matriz:

\[
A = \\begin{pmatrix}
1 & 2 & 3 \\\\[6pt]
0 & 1 & 4 \\\\[6pt]
5 & 6 & 0
\\end{pmatrix}
\]

Construímos a matriz aumentada colocando a identidade à direita de \( A \):

\[
[\\, A \\mid I \\,] =
\\left(
\\begin{array}{ccc|ccc}
1 & 2 & 3 & 1 & 0 & 0 \\\\[6pt]
0 & 1 & 4 & 0 & 1 & 0 \\\\[6pt]
5 & 6 & 0 & 0 & 0 & 1
\\end{array}
\\right)
\]

Começamos eliminando a entrada da terceira linha da primeira coluna. Substituindo a terceira linha por ela mesma menos cinco vezes a primeira linha, obtemos:

\[
\\left(
\\begin{array}{ccc|ccc}
1 & 2 & 3 & 1 & 0 & 0 \\\\[6pt]
0 & 1 & 4 & 0 & 1 & 0 \\\\[6pt]
0 & -4 & -15 & -5 & 0 & 1
\\end{array}
\\right)
\]

Eliminamos agora a entrada da terceira linha da segunda coluna. Substituindo a terceira linha por ela mesma mais quatro vezes a segunda linha, obtemos:

\[
\\left(
\\begin{array}{ccc|ccc}
1 & 2 & 3 & 1 & 0 & 0 \\\\[6pt]
0 & 1 & 4 & 0 & 1 & 0 \\\\[6pt]
0 & 0 & 1 & -5 & 4 & 1
\\end{array}
\\right)
\]

O bloco da esquerda está agora na forma triangular superior, com uns na diagonal principal. Prosseguimos a redução para cima, eliminando as entradas acima da diagonal. Substituindo a segunda linha por ela mesma menos quatro vezes a terceira linha, e a primeira linha por ela mesma menos três vezes a terceira linha, obtemos:

\[
\\left(
\\begin{array}{ccc|ccc}
1 & 2 & 0 & 16 & -12 & -3 \\\\[6pt]
0 & 1 & 0 & 20 & -15 & -4 \\\\[6pt]
0 & 0 & 1 & -5 & 4 & 1
\\end{array}
\\right)
\]

Por fim, substituindo a primeira linha por ela mesma menos duas vezes a segunda linha, obtemos a identidade à esquerda e a inversa à direita:

\[
\\left(
\\begin{array}{ccc|ccc}
1 & 0 & 0 & -24 & 18 & 5 \\\\[6pt]
0 & 1 & 0 & 20 & -15 & -4 \\\\[6pt]
0 & 0 & 1 & -5 & 4 & 1
\\end{array}
\\right)
\]

A inversa de \( A \) é, portanto:

\[
A^{-1} = \\begin{pmatrix}
-24 & 18 & 5 \\\\[6pt]
20 & -15 & -4 \\\\[6pt]
-5 & 4 & 1
\\end{pmatrix}
\]

Uma verificação direta confirma o resultado, pois \( A \\cdot A^{-1} = I \).
