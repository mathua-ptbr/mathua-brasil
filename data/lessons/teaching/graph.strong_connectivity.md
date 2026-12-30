# Conectividade forte

**Fortemente conexo:** Um grafo direcionado é fortemente conexo quando todo vértice pode alcançar qualquer outro vértice por um caminho direcionado.

## Alcançabilidade nos dois sentidos

A conectividade forte exige alcançabilidade nos dois sentidos para todo par ordenado de vértices. Ela é mais forte que a conectividade do grafo não direcionado subjacente: um caminho direcionado cujas arestas apontam todas em um único sentido é conexo, mas não fortemente conexo. Uma componente fortemente conexa é um conjunto maximal de vértices mutuamente alcançáveis, e as componentes particionam os vértices do dígrafo.

## Resolvido: a condensação

Contraia cada componente fortemente conexa em um único vértice e mantenha as arestas que ligam as componentes entre si. O resultado é a condensação do dígrafo, e ela é sempre acíclica: um ciclo direcionado entre componentes tornaria essas componentes mutuamente alcançáveis e as fundiria. Por exemplo, dois ciclos direcionados unidos por uma única aresta de mão única dão uma condensação que é um caminho de dois vértices. A condensação é, portanto, um DAG cujos vértices resumem a estrutura de alcançabilidade.

## Testando a conectividade forte

Algoritmos de tempo linear encontram as componentes: o algoritmo de Tarjan usa uma única busca em profundidade e uma pilha, e o algoritmo de Kosaraju executa uma busca em profundidade e, em seguida, outra no grafo invertido. Inverter todas as arestas preserva a conectividade forte, de modo que uma única busca a partir de qualquer vértice, mais uma busca a partir desse vértice no grafo invertido, decide a conectividade forte em duas passagens. A condensação também fornece uma condição necessária para que um grafo direcionado tenha uma ordenação topológica sobre suas componentes.
