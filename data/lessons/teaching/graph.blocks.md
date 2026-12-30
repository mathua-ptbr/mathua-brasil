# Blocos e Componentes Biconexos

## Vértices de Corte e Blocos

Um vértice de corte é um vértice cuja remoção desconecta o grafo. Blocos são os subgrafos conexos maximais que não contêm nenhum vértice de corte do próprio subgrafo. Toda aresta pertence a exatamente um bloco, e os blocos se encontram apenas nos vértices de corte.

A estrutura de blocos transforma um grafo em uma árvore de peças, o que é útil porque muitos problemas podem ser resolvidos dentro de cada bloco e depois combinados. Pontes são blocos com dois vértices, enquanto um ciclo é um único bloco sem vértice de corte.

## Estrutura de Blocos de uma Árvore

Toda aresta de uma árvore é uma ponte, então cada aresta é seu próprio bloco. Uma árvore com n vértices, portanto, tem exatamente n-1 blocos. Remover qualquer vértice interno desconecta a árvore, então todo vértice interno é um vértice de corte.

Um caminho com n vértices tem n-2 vértices de corte, porque os dois extremos são os únicos vértices cuja remoção deixa um caminho conexo. Isso fornece uma maneira clara de testar as definições em uma família familiar.

## Componentes Biconexos

Um grafo é biconexo quando permanece conexo após a remoção de qualquer vértice único. Um ciclo é o grafo biconexo mais simples, e um grafo completo é biconexo para três ou mais vértices. Uma única aresta não é biconexa no sentido estrito, mas ainda é um bloco.

Encontrar blocos é uma tarefa padrão de busca em profundidade: os valores de low-link identificam as arestas que não podem ser contornadas. A decomposição resultante dá suporte a questões de confiabilidade de redes e separa ciclos independentes de pontes de conexão.
