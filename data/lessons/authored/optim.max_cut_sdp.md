# A relaxação do corte máximo

O corte máximo é escrito como uma forma quadrática sobre sinais, e sua relaxação semidefinida substitui os sinais por vetores unitários. A relaxação fornece um limite superior que uma etapa de arredondamento transforma em um corte.

## O corte como forma quadrática

Atribuindo um sinal a cada vértice, o peso do corte é um quarto da soma, sobre as arestas, do quadrado da diferença dos sinais. Expandindo-a, obtém-se uma forma quadrática no vetor de sinais.

## A relaxação

O vetor de sinais torna-se uma matriz restrita a ser semidefinida positiva com diagonal unitária. A relaxação maximiza o mesmo objetivo linear sobre esse conjunto maior.

## O limite do arredondamento

Um hiperplano aleatório passando pelos vetores unitários corta uma aresta com probabilidade determinada pelo ângulo entre suas extremidades. Esse argumento fornece a garantia de aproximação.

Para verificar seu entendimento, some os pesos das arestas que cruzam o corte, calcule o objetivo quadrático e subtraia o valor do corte do limite.

A relaxação limita o corte por cima. Comparar esse limite com um corte arredondado mede quanto a relaxação deixa de aproveitar.
