# Diagonalização de Matrizes


## A condição de diagonalização

Diz-se que uma matriz quadrada é diagonalizável quando é possível encontrar uma base do espaço vetorial subjacente constituída inteiramente por autovetores dessa matriz. Quando tal base existe, a matriz pode ser expressa em uma forma particularmente simples: uma matriz diagonal cujas entradas são precisamente os autovalores. Essa representação não é apenas uma conveniência de notação; ela revela a estrutura geométrica intrínseca da transformação linear associada à matriz e simplifica substancialmente o cálculo de potências, exponenciais e soluções de equações diferenciais lineares.

Seja \(A\) uma matriz quadrada de ordem \(n\) com entradas em \(\mathbb{R}\) ou \(\mathbb{C}\). A matriz \(A\) é diagonalizável se e somente se existem uma matriz invertível \(P\) e uma matriz diagonal \(D\) tais que a seguinte relação seja válida:

\[
A = P D P^{-1}
\]

As colunas de \(P\) são autovetores de \(A\), e as entradas diagonais de \(D\) são os autovalores correspondentes. De modo equivalente, a relação acima pode ser reescrita da seguinte forma:

\[
P^{-1} A P = D
\]

Essa formulação deixa claro que \(P\) é uma matriz de mudança de base: ela transforma a representação padrão de \(A\) na representação diagonal \(D\) expressa na base de autovetores.

> A matriz \(D\) é única a menos da ordenação dos autovalores ao longo da diagonal, enquanto \(P\) não é única, pois cada autovetor pode ser substituído por qualquer múltiplo escalar não nulo.

## Autovalores e autovetores

A construção da diagonalização baseia-se inteiramente na autoestrutura de \(A\). Recorde que um escalar \(\lambda\) é um autovalor de \(A\) se existe um vetor não nulo \(\mathbf{v}\) que satisfaz a seguinte equação:

\[
A \mathbf{v} = \lambda \mathbf{v}
\]

Tal vetor \(\mathbf{v}\) é chamado de autovetor de \(A\) associado a \(\lambda\). Os autovalores são determinados resolvendo-se a equação característica, obtida ao se exigir que a matriz \(A - \lambda I\) seja singular:

\[
\det(A - \lambda I) = 0
\]

O lado esquerdo dessa equação é um polinômio de grau \(n\) em \(\lambda\), chamado de polinômio característico de \(A\). Suas raízes, contadas com multiplicidade, são os autovalores de \(A\). Uma vez determinado um autovalor \(\lambda_k\), os autovetores associados são as soluções não nulas do sistema linear homogêneo:

\[
(A - \lambda_k I)\\,\mathbf{v} = \mathbf{0}
\]

O conjunto de todas as soluções, incluindo o vetor nulo, constitui um subespaço de \(\mathbb{R}^n\) (ou \(\mathbb{C}^n\)), chamado de autoespaço associado a \(\lambda_k\).

## Multiplicidade algébrica e geométrica

Cada autovalor \(\lambda_k\) carrega duas noções distintas de multiplicidade que desempenham um papel central na determinação de se \(A\) é diagonalizável. A multiplicidade algébrica de \(\lambda_k\), denotada por \(m_a(\lambda_k)\), é a multiplicidade de \(\lambda_k\) como raiz do polinômio característico. A multiplicidade geométrica de \(\lambda_k\), denotada por \(m_g(\lambda_k)\), é a dimensão do autoespaço correspondente, isto é:

\[
m_g(\lambda_k) = \dim \ker(A - \lambda_k I)
\]

Pode-se mostrar que, para todo autovalor, a multiplicidade geométrica não excede a multiplicidade algébrica:

\[
1 \leq m_g(\lambda_k) \leq m_a(\lambda_k)
\]

A matriz \(A\) é diagonalizável se e somente se, para todo autovalor \(\lambda_k\), a multiplicidade geométrica for igual à multiplicidade algébrica. Em particular, uma matriz com \(n\) autovalores distintos é sempre diagonalizável, pois nesse caso ambas as multiplicidades são iguais a um para todo autovalor.

## O procedimento de diagonalização

A construção prática das matrizes \(P\) e \(D\) segue uma sequência bem definida de passos.

+ O primeiro passo consiste em calcular o polinômio característico \(\det(A - \lambda I)\) e encontrar todas as suas raízes. Essas raízes são os autovalores \(\lambda_1, \lambda_2, \ldots, \lambda_k\) de \(A\).

+ O segundo passo consiste em determinar, para cada autovalor, uma base do autoespaço correspondente, resolvendo o sistema homogêneo \((A - \lambda_j I)\\,\mathbf{v} = \mathbf{0}\). A união de todas essas bases deve conter exatamente \(n\) vetores linearmente independentes para que a matriz seja diagonalizável.

+ O terceiro passo consiste em formar a matriz \(P\) colocando os autovetores como colunas, em uma ordem que corresponda à disposição dos autovalores em \(D\). A matriz diagonal \(D\) é então construída colocando-se o autovalor \(\lambda_j\) na posição \((j,j)\).

Uma vez montada \(P\), verifica-se que ela é invertível e calcula-se \(P^{-1}\), completando assim a fatoração \(A = P D P^{-1}\).

## Exemplo 1

Considere a seguinte matriz:

\[
A = \begin{pmatrix} 3 & 1 \\\\ 0 & 2 \end{pmatrix}
\]

Para encontrar os autovalores, calcula-se o determinante de \(A - \lambda I\):

\[
\det(A - \lambda I) = \det \begin{pmatrix} 3 - \lambda & 1 \\\\ 0 & 2 - \lambda \end{pmatrix} = (3 - \lambda)(2 - \lambda)
\]

A equação característica é, portanto, a seguinte:

\[
(3 - \lambda)(2 - \lambda) = 0
\]

As duas raízes são \(\lambda_1 = 2\) e \(\lambda_2 = 3\), ambas simples, de modo que a matriz é diagonalizável. Para \(\lambda_1 = 2\), resolve-se o sistema \((A - 2I)\\,\mathbf{v} = \mathbf{0}\):

\[
\begin{pmatrix} 1 & 1 \\\\ 0 & 0 \end{pmatrix} \begin{pmatrix} v_1 \\\\ v_2 \end{pmatrix} = \begin{pmatrix} 0 \\\\ 0 \end{pmatrix}
\]

A primeira linha fornece \(v_1 + v_2 = 0\), de modo que \(v_1 = -v_2\). Escolhendo \(v_2 = 1\), obtém-se o autovetor \(\mathbf{v}_1 = (-1,\\, 1)^T\). Para \(\lambda_2 = 3\), resolve-se \((A - 3I)\\,\mathbf{v} = \mathbf{0}\):

\[
\begin{pmatrix} 0 & 1 \\\\ 0 & -1 \end{pmatrix} \begin{pmatrix} v_1 \\\\ v_2 \end{pmatrix} = \begin{pmatrix} 0 \\\\ 0 \end{pmatrix}
\]

Ambas as linhas fornecem \(v_2 = 0\), deixando \(v_1\) livre. Escolhendo \(v_1 = 1\), obtém-se o autovetor \(\mathbf{v}_2 = (1,\\, 0)^T\). A matriz \(P\) é formada colocando-se esses autovetores como colunas:

\[
P = \begin{pmatrix} -1 & 1 \\\\ 1 & 0 \end{pmatrix}
\]

Sua inversa é calculada diretamente:

\[
P^{-1} = \begin{pmatrix} 0 & 1 \\\\ 1 & 1 \end{pmatrix}
\]

A matriz diagonal reúne os autovalores na ordem correspondente:

\[
D = \begin{pmatrix} 2 & 0 \\\\ 0 & 3 \end{pmatrix}
\]

Pode-se verificar que \(A = P D P^{-1}\) é válida por multiplicação direta. A matriz \(A\) é, portanto, diagonalizável, e sua diagonalização é dada pela fatoração acima, com \(P\) e \(D\) conforme construídas.


## Exemplo 2

Considere uma matriz com um autovalor repetido. Seja \(A\) a seguinte matriz \(3 \times 3\):

\[
A = \begin{pmatrix} 4 & 1 & 0 \\\\ 0 & 4 & 0 \\\\ 0 & 0 & 2 \end{pmatrix}
\]

O polinômio característico é obtido expandindo-se o determinante de \(A - \lambda I\):

\[
\det(A - \lambda I) = \det \begin{pmatrix} 4 - \lambda & 1 & 0 \\\\ 0 & 4 - \lambda & 0 \\\\ 0 & 0 & 2 - \lambda \end{pmatrix} = (4 - \lambda)^2 (2 - \lambda)
\]

Os autovalores são, portanto, \(\lambda_1 = 4\), com multiplicidade algébrica dois, e \(\lambda_2 = 2\), com multiplicidade algébrica um. O autovalor simples \(\lambda_2 = 2\) não apresenta dificuldade. Resolvendo \((A - 2I)\\,\mathbf{v} = \mathbf{0}\), obtém-se o sistema:

\[
\begin{pmatrix} 2 & 1 & 0 \\\\ 0 & 2 & 0 \\\\ 0 & 0 & 0 \end{pmatrix} \begin{pmatrix} v_1 \\\\ v_2 \\\\ v_3 \end{pmatrix} = \begin{pmatrix} 0 \\\\ 0 \\\\ 0 \end{pmatrix}
\]

A segunda linha fornece \(v_2 = 0\), e substituindo na primeira linha obtém-se \(v_1 = 0\), enquanto \(v_3\) permanece livre. O autoespaço é, portanto, unidimensional, gerado pelo vetor \(\mathbf{v}_3 = (0,\\, 0,\\, 1)^T\). \O autovalor repetido \(\lambda_1 = 4\) é o caso crítico. Resolvendo \((A - 4I)\\,\mathbf{v} = \mathbf{0}\), obtém-se o sistema:

\[
\begin{pmatrix} 0 & 1 & 0 \\\\ 0 & 0 & 0 \\\\ 0 & 0 & -2 \end{pmatrix} \begin{pmatrix} v_1 \\\\ v_2 \\\\ v_3 \end{pmatrix} = \begin{pmatrix} 0 \\\\ 0 \\\\ 0 \end{pmatrix}
\]

A primeira linha fornece \(v_2 = 0\), e a terceira linha fornece \(v_3 = 0\), enquanto \(v_1\) permanece livre. O autoespaço associado a \(\lambda_1 = 4\) é, portanto, unidimensional, gerado por \(\mathbf{v}_1 = (1,\\, 0,\\, 0)^T\). Como a multiplicidade geométrica de \(\lambda_1 = 4\) é um, estritamente menor que sua multiplicidade algébrica dois, os três autovetores encontrados não são suficientes para formar uma base de \(\mathbb{R}^3\), e a matriz \(A\) não é diagonalizável.

> Este exemplo ilustra que a presença de um autovalor repetido não impede, por si só, a diagonalização: o que importa é se o autoespaço correspondente tem dimensão igual à multiplicidade algébrica. Uma matriz com um autovalor repetido pode ou não ser diagonalizável, dependendo do posto de \(A - \lambda I\).

## Quando a diagonalização falha

Nem toda matriz quadrada é diagonalizável. Uma matriz deixa de ser diagonalizável precisamente quando, para pelo menos um autovalor, a multiplicidade geométrica é estritamente menor que a multiplicidade algébrica. Nesses casos, o autoespaço associado a esse autovalor é pequeno demais para fornecer um número suficiente de autovetores linearmente independentes. Um exemplo padrão é a matriz:

\[
B = \begin{pmatrix} 2 & 1 \\\\ 0 & 2 \end{pmatrix}
\]

Seu polinômio característico é \((2 - \lambda)^2\), de modo que \(\lambda = 2\) é o único autovalor, com multiplicidade algébrica dois. Resolvendo \((B - 2I)\\,\mathbf{v} = \mathbf{0}\), obtém-se:

\[
\begin{pmatrix} 0 & 1 \\\\ 0 & 0 \end{pmatrix} \begin{pmatrix} v_1 \\\\ v_2 \end{pmatrix} = \begin{pmatrix} 0 \\\\ 0 \end{pmatrix}
\]

A única condição é \(v_2 = 0\), de modo que o autoespaço é unidimensional, gerado por \((1,\, 0)^T\). Como a multiplicidade geométrica é um, enquanto a multiplicidade algébrica é dois, não é possível montar uma base de autovetores para \(\mathbb{R}^2\), e a matriz \(B\) não é diagonalizável.

> Matrizes desse tipo são estudadas no âmbito da forma normal de Jordan, que fornece a representação canônica para matrizes não diagonalizáveis por meio da introdução dos blocos de Jordan.

## Potências de uma matriz diagonalizável

Uma das aplicações mais imediatas da diagonalização diz respeito ao cálculo de potências inteiras de uma matriz. Para uma matriz diagonalizável \(A = P D P^{-1}\), a \(k\)-ésima potência admite a seguinte expressão compacta:

\[
A^k = P D^k P^{-1}
\]

Essa identidade decorre da observação de que \(A^2 = (PDP^{-1})(PDP^{-1}) = PD^2P^{-1}\), e por indução o padrão se estende a qualquer inteiro positivo \(k\). Como \(D\) é diagonal, sua \(k\)-ésima potência é obtida simplesmente elevando-se cada entrada diagonal à \(k\)-ésima potência:

\[
D^k = \begin{pmatrix} \lambda_1^k & & \\ & \ddots & \\ & & \lambda_n^k \end{pmatrix}
\]

Essa observação transforma uma multiplicação de matrizes, de outro modo laboriosa, em um cálculo escalar direto.
