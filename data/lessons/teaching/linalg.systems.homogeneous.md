# Sistemas Lineares Homogêneos

Um sistema homogêneo tem a forma \(A\mathbf{x}=\mathbf{0}\). O vetor nulo sempre o resolve, então a questão interessante é se existem outras soluções.

## Soluções Trivial e Não Trivial

A solução \(\mathbf{x}=\mathbf{0}\) é chamada de solução trivial. Uma solução não trivial existe exatamente quando as colunas de \(A\) são linearmente dependentes. Para uma matriz quadrada, isso acontece precisamente quando \(\det A=0\).

Por exemplo, o sistema

\[
x+2y=0,\qquad 3x+6y=0
\]

tem determinante \(1\cdot 6-2\cdot 3=0\), então ele tem infinitas soluções. Fazendo \(y=t\), obtemos \(x=-2t\).

## Variáveis Livres e o Núcleo

O conjunto de todas as soluções de \(A\mathbf{x}=\mathbf{0}\) é o núcleo de \(A\). Sua dimensão é a nulidade,

\[
\operatorname{nullity}(A)=n-\operatorname{rank}(A),
\]

em que \(n\) é o número de colunas. Cada variável livre contribui com um parâmetro para o conjunto solução.

Se o posto é igual ao número de colunas, o núcleo contém apenas o vetor nulo. Se o posto é menor, o núcleo contém uma reta, um plano ou um subespaço de dimensão maior.

## Resolvendo com Escalonamento

Para resolver um sistema homogêneo, reduza sua matriz aumentada à forma escalonada. A coluna dos termos independentes permanece nula o tempo todo, então basta escalonar a própria matriz \(A\).

As colunas pivô correspondem às variáveis básicas. As colunas não pivô correspondem às variáveis livres. Expresse cada variável básica em termos das variáveis livres e, em seguida, escreva a solução como uma combinação linear de vetores.

Para o sistema acima, a matriz reduzida tem um pivô e uma variável livre. O núcleo é a reta gerada por \((-2,1)\).
