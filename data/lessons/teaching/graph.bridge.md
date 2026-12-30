# Pontes

**Ponte:** Uma aresta $e$ é uma ponte de um grafo conexo quando a remoção de $e$ desconecta o grafo. De forma equivalente, $e$ não pertence a nenhum ciclo, pois uma aresta em um ciclo tem uma rota alternativa entre seus extremos.

## Arestas cuja remoção desconecta

As pontes são o análogo, para arestas, dos vértices de corte. Toda aresta de uma árvore é uma ponte; um ciclo não tem nenhuma. Um grafo conexo sem pontes é 2-aresta-conexo, e suas peças maximais 2-aresta-conexas são suas componentes 2-aresta-conexas, unidas por pontes.

## Resolvido: árvores e ciclos

1. O caminho $P_4$ tem três arestas e todas elas são pontes.
2. O ciclo $C_5$ tem cinco arestas e nenhuma delas é uma ponte.
3. A estrela $K_{1,4}$ tem quatro pontes, uma em cada folha.
4. Uma árvore com seis vértices tem cinco arestas e todas as cinco são pontes.

Um quadrado com uma diagonal não tem ponte: toda aresta pertence a um triângulo ou ao quadrado.

## Pontes e vértices de corte

Os extremos de uma ponte não precisam ser vértices de corte: em um caminho de duas arestas, o vértice do meio é um vértice de corte e ambas as arestas são pontes, mas em uma única aresta ambos os extremos têm grau 1 e a aresta é uma ponte sem que nenhum dos extremos seja vértice de corte de um grafo maior. Uma ponte sempre produz uma separação do grafo em dois lados, e é por isso que as pontes aparecem em condições de emparelhamento, como o teorema de Tutte.
