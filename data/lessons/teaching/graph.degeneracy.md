# Degenerescência de Grafos

## O Número de Degenerescência

Um grafo é k-degenerado se todo subgrafo tem um vértice de grau no máximo k. A degenerescência é o menor k com essa propriedade. De forma equivalente, remova repetidamente um vértice de grau mínimo; o maior grau mínimo observado é a degenerescência.

A degenerescência mede quão esparso um grafo é localmente. Árvores são 1-degeneradas, ciclos são 2-degenerados, e grafos completos têm a maior degenerescência possível para a sua ordem.

## Famílias Pequenas

O grafo completo K_n tem degenerescência n-1, porque todo vértice tem grau n-1 e todo subgrafo é completo. Uma árvore com pelo menos dois vértices tem degenerescência 1, porque sempre possui uma folha. Um ciclo tem degenerescência 2, porque remover um vértice deixa um caminho.

Esses valores fornecem verificações rápidas de consistência. Se uma degenerescência proposta for menor que o grau mínimo do grafo inteiro, a proposta está imediatamente errada.

## Coloração por Degenerescência

Um grafo k-degenerado pode ser colorido com k+1 cores removendo vértices na ordem de degenerescência e colorindo-os de volta na ordem inversa. Esta é uma prova construtiva, não apenas uma afirmação de existência. Também explica por que grafos planares, que são 5-degenerados, são 6-coloríveis por esse método antes que o teorema das quatro cores, mais preciso, seja aplicado.

A degenerescência, portanto, conecta esparsidade, ordenação e coloração. A mesma ordem de remoção aparece em algoritmos para coloração de listas e para computação com largura de árvore limitada.
