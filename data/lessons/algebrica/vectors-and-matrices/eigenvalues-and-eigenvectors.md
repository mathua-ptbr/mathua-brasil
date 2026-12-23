# Autovalores e Autovetores


## Definição

Uma transformação linear, representada por uma matriz quadrada \(A\), age sobre vetores movendo-os no espaço. Ela pode esticá-los, comprimi-los, girá-los ou refleti-los e, em geral, a imagem de um vetor aponta em uma direção diferente da original. Entre todos os vetores, porém, existem aqueles para os quais a ação de \(A\) é particularmente simples. A transformação os escala por um fator constante, mantendo sua direção inalterada. Tais vetores são chamados de autovetores de \(A\), e os fatores de escala correspondentes são chamados de autovalores.

> Os autovetores revelam a geometria intrínseca de uma transformação linear, e o conjunto de autovalores codifica informações sobre a matriz que são invariantes sob uma ampla classe de mudanças de coordenadas.


Seja \(A\) uma matriz quadrada de ordem \(n\) com entradas em \(\mathbb{R}\) ou \(\mathbb{C}\). Um vetor não nulo \(\mathbf{v}\) é chamado de autovetor de \(A\) se existe um escalar \(\lambda\) tal que a seguinte equação é satisfeita:

\[
A\mathbf{v} = \lambda\mathbf{v}
\]

O escalar \(\lambda\) é chamado de autovalor de \(A\) associado a \(\mathbf{v}\). A condição exige que \(A\) leve \(\mathbf{v}\) a um múltiplo escalar de si mesmo: o vetor \(\mathbf{v}\) pode ser esticado ou comprimido, e sua orientação pode ser invertida se \(\lambda\) for negativo, mas ele permanece sobre a mesma reta que passa pela origem. Os autovetores são as direções invariantes da transformação, e os autovalores são os fatores de escala ao longo dessas direções.

> O vetor nulo é excluído por convenção. A equação \(A\mathbf{0} = \lambda\mathbf{0}\) é satisfeita para todo \(\lambda\) e não carrega nenhuma informação sobre a matriz.


O diagrama a seguir ilustra essa ideia para a matriz quadrada:

\[
A = \begin{pmatrix} 2 & 1 \\\\ 1 & 2 \end{pmatrix}
\]

A circunferência unitária é levada a uma elipse: a maioria dos vetores muda de direção sob a transformação. Os dois autovetores \(\mathbf{v}\_1\) e \(\mathbf{v}\_2\) são a exceção. Eles permanecem sobre a mesma reta que passa pela origem, escalados por \(\lambda_1 = 3\) e \(\lambda_2 = 1\), respectivamente.


![Os autovetores mantêm sua direção após a transformação 𝐴. Seu comprimento é escalado pelo autovalor 𝜆.](/diagrams/algebrica/eigenvalues-and-eigenvectors-1.svg)

## A equação característica

Reescrevendo a equação de autovalores como \((A - \lambda I)\mathbf{v} = \mathbf{0}\), em que \(I\) é a matriz identidade de ordem \(n\), fica claro que uma solução não nula \(\mathbf{v}\) existe precisamente quando a matriz \(A - \lambda I\) é singular. A condição para a singularidade é que seu determinante se anule. A equação

\[
\det(A - \lambda I) = 0
\]

é chamada de equação característica de \(A\). Desenvolvendo o determinante, obtém-se um polinômio de grau \(n\) em \(\lambda\), conhecido como polinômio característico de \(A\). Os autovalores de \(A\) são as raízes desse polinômio e, pelo teorema fundamental da álgebra, existem exatamente \(n\) delas, contadas com multiplicidade, em \(\mathbb{C}\).

> Uma matriz com entradas reais tem polinômio característico com coeficientes reais, mas isso não impede raízes complexas. Autovalores complexos de uma matriz real sempre aparecem em pares conjugados.

## Autoespaços

Para cada autovalor \(\lambda_0\), o conjunto de todos os vetores que satisfazem \(A\mathbf{v} = \lambda_0\mathbf{v}\) é um subespaço de \(\mathbb{R}^n\) ou \(\mathbb{C}^n\). Ele coincide com o núcleo de \(A - \lambda_0 I\) e é chamado de autoespaço de \(A\) associado a \(\lambda_0\):

\[
E_{\lambda_0} = \ker(A - \lambda_0 I) = \\{\\, \mathbf{v} : (A - \lambda_0 I)\mathbf{v} = \mathbf{0} \\,\\}
\]

A dimensão de \(E_{\lambda_0}\) é chamada de multiplicidade geométrica de \(\lambda_0\). Separadamente, a multiplicidade de \(\lambda_0\) como raiz do polinômio característico é chamada de multiplicidade algébrica de \(\lambda_0\). Pode-se mostrar que a multiplicidade geométrica nunca excede a algébrica, e as duas coincidem nos casos mais bem comportados.

## Exemplo 1

Considere a seguinte matriz:

\[
A = \begin{pmatrix} 3 & 1 \\\\ 0 & 2 \end{pmatrix}
\]

Calculamos o polinômio característico formando a matriz \(A - \lambda I\) e calculando seu determinante. Como \(A - \lambda I\) é triangular superior, seu determinante é o produto das entradas da diagonal:

\[
\det(A - \lambda I) = (3 - \lambda)(2 - \lambda)
\]

Igualando essa expressão a zero, obtemos \(\lambda_1 = 2\) e \(\lambda_2 = 3\). Para \(\lambda_1 = 2\), resolvemos \((A - 2I)\mathbf{v} = \mathbf{0}\). A matriz \(A - 2I\) se reduz a:

\[
A - 2I = \begin{pmatrix} 1 & 1 \\\\ 0 & 0 \end{pmatrix}
\]

O sistema fornece a única condição \(v_1 + v_2 = 0\), logo \(v_1 = -v_2\). Tomando \(v_2 = 1\), o autoespaço \(E_2\) é gerado por:

\[
\mathbf{v}_1 = \begin{pmatrix} -1 \\\\ 1 \end{pmatrix}
\]

Para \(\lambda_2 = 3\), a matriz \(A - 3I\) é:

\[
A - 3I = \begin{pmatrix} 0 & 1 \\\\ 0 & -1 \end{pmatrix}
\]

Ambas as linhas fornecem a condição \(v_2 = 0\), deixando \(v_1\) livre. Tomando \(v_1 = 1\), o autoespaço \(E_3\) é gerado por:

\[
\mathbf{v}\_2 = \begin{pmatrix} 1 \\\\ 0 \end{pmatrix}
\]

A matriz \(A\) tem, portanto, autovalor \(\lambda_1 = 2\) com autovetor \((-1, 1)^T\), e autovalor \(\lambda_2 = 3\) com autovetor \((1, 0)^T\).

## Exemplo 2

Considere a matriz

\[
A = \begin{pmatrix} 2 & 1 & 0 \\\\ 0 & 2 & 0 \\\\ 0 & 0 & 3 \end{pmatrix}
\]

A matriz \(A - \lambda I\) é triangular superior em blocos, então seu determinante é novamente o produto das entradas da diagonal. O polinômio característico é o seguinte:

\[
p(\lambda) = (2 - \lambda)^2(3 - \lambda)
\]

Igualando \(p(\lambda) = 0\), obtemos dois autovalores: \(\lambda_1 = 2\), com multiplicidade algébrica dois, e \(\lambda_2 = 3\), com multiplicidade algébrica um.

Para \(\lambda_2 = 3\), resolvemos \((A - 3I)\mathbf{v} = \mathbf{0}\). A matriz \(A - 3I\) é:

\[
A - 3I = \begin{pmatrix} -1 & 1 & 0 \\\\ 0 & -1 & 0 \\\\ 0 & 0 & 0 \end{pmatrix}
\]

A segunda linha fornece \(v_2 = 0\), e a primeira linha fornece então \(v_1 = 0\), deixando \(v_3\) livre. Tomando \(v_3 = 1\), o autoespaço \(E_3\) é gerado por:

\[
\mathbf{v}_1 = \begin{pmatrix} 0 \\\\ 0 \\\\ 1 \end{pmatrix}
\]

Para \(\lambda_1 = 2\), resolvemos \((A - 2I)\mathbf{v} = \mathbf{0}\). A matriz \(A - 2I\) é:

\[
A - 2I = \begin{pmatrix} 0 & 1 & 0 \\\\ 0 & 0 & 0 \\\\ 0 & 0 & 1 \end{pmatrix}
\]

A primeira linha fornece \(v_2 = 0\) e a terceira linha fornece \(v_3 = 0\), enquanto \(v_1\) permanece livre. Tomando \(v_1 = 1\), o autoespaço \(E_2\) é unidimensional, gerado por:

\[
\mathbf{v}\_2 = \begin{pmatrix} 1 \\\\ 0 \\\\ 0 \end{pmatrix}
\]

A multiplicidade geométrica de \(\lambda_1 = 2\) é, portanto, um, enquanto sua multiplicidade algébrica é dois. Como esses dois valores diferem, a matriz \(A\) não é diagonalizável. Ela possui apenas dois autovetores linearmente independentes, o que é insuficiente para formar uma base de \(\mathbb{R}^3\).

## Independência linear dos autovetores

Autovetores correspondentes a autovalores distintos são sempre linearmente independentes. Mais precisamente, se \(\lambda_1, \ldots, \lambda_k\) são autovalores de \(A\) dois a dois distintos, com autovetores associados \(\mathbf{v}\_1, \ldots, \mathbf{v}\_k\), então \(\mathbf{v}\_1, \ldots, \mathbf{v}\_k\) são linearmente independentes. A demonstração procede por indução sobre \(k\) e usa o fato de que cada autovalor é distinto para derivar uma contradição a partir de qualquer suposta relação de dependência linear.

Como consequência, uma matriz quadrada de ordem \(n\) com \(n\) autovalores distintos sempre possui \(n\) autovetores linearmente independentes e, portanto, admite uma base de autovetores.

## Diagonalização

Uma matriz \(A\) de ordem \(n\) é chamada de diagonalizável se pode ser escrita na forma

\[
A = PDP^{-1}
\]

em que \(P\) é uma matriz invertível e \(D\) é diagonal. As colunas de \(P\) são autovetores de \(A\), e as entradas correspondentes da diagonal de \(D\) são os autovalores associados. Essa decomposição, quando existe, simplifica substancialmente muitos cálculos. Em particular, a \(k\)-ésima potência de \(A\) assume a forma:

\[
A^k = PD^kP^{-1}
\]

Como elevar uma matriz diagonal a uma potência equivale a elevar cada entrada da diagonal a essa potência, isso evita a necessidade de realizar \(k\) multiplicações sucessivas de matrizes.

Uma matriz é diagonalizável se, e somente se, para cada autovalor, sua multiplicidade geométrica é igual à sua multiplicidade algébrica. Quando essa condição falha, a matriz não pode ser diagonalizada, mas pode ser reduzida à forma canônica de Jordan, que é a estrutura mais próxima de uma forma diagonal disponível no caso geral.

## Traço, determinante e autovalores

Sejam \(\lambda_1, \lambda_2, \ldots, \lambda_n\) os autovalores de \(A\) contados com multiplicidade algébrica. Duas identidades clássicas os relacionam diretamente a entradas da matriz. O traço de \(A\), definido como a soma de suas entradas da diagonal, satisfaz:

\[
\text{tr}(A) = \lambda_1 + \lambda_2 + \cdots + \lambda_n
\]

O determinante de \(A\) satisfaz:

\[
\det(A) = \lambda_1 \cdot \lambda_2 \cdots \lambda_n
\]

Ambas as identidades decorrem da estrutura do polinômio característico. A segunda tem a seguinte consequência: uma matriz é singular se, e somente se, zero é um de seus autovalores. Juntas, essas duas relações oferecem uma verificação rápida de consistência quando os autovalores são calculados à mão, sem exigir nenhuma verificação adicional.
