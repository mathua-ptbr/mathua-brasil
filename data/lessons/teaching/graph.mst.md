# Árvores Geradoras Mínimas

## Árvores Geradoras e Peso

Uma árvore geradora de um grafo conexo é uma árvore que usa todos os vértices. Seu peso é a soma dos pesos de suas arestas, e uma árvore geradora mínima tem o menor peso possível. Todo grafo conexo tem pelo menos uma árvore geradora.

Uma árvore geradora com n vértices sempre tem exatamente n-1 arestas. É por isso que a contagem de arestas de uma AGM depende apenas do número de vértices, enquanto o peso total depende das arestas escolhidas.

## Algoritmo de Kruskal

O algoritmo de Kruskal ordena as arestas por peso e adiciona cada aresta que não cria um ciclo. O processo para quando n-1 arestas tiverem sido adicionadas. A escolha gulosa é segura por causa da propriedade do corte das árvores geradoras mínimas.

O algoritmo é fácil de simular em grafos pequenos. Ordenar os pesos primeiro e depois verificar a conectividade com uma estrutura de união e busca (Union-Find) fornece uma implementação eficiente.

## Exemplos de Peso Mínimo

Em uma estrela com pesos unitários, toda árvore geradora deve usar todas as n-1 arestas, então o peso mínimo é n-1. Em um caminho com pesos listados, o grafo já é uma árvore, então a única árvore geradora é o próprio caminho e seu peso é a soma dos pesos listados.

Esses exemplos separam as duas grandezas que os alunos frequentemente confundem: o número de arestas em uma AGM e o peso total de uma AGM. O primeiro é sempre n-1, enquanto o segundo varia com os pesos.
