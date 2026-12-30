# Vértices de corte

**Vértice de corte:** Um vértice $v$ é um vértice de corte de um grafo conexo quando a remoção de $v$ desconecta o grafo restante. De forma equivalente, algum par de vértices diferente de $v$ tem todos os caminhos entre eles passando por $v$.

## Vértices cuja remoção desconecta

Os vértices de corte são os gargalos de um grafo conexo. Um grafo sem vértice de corte é 2-conexo, e todo grafo conexo se decompõe em peças maximais 2-conexas, seus blocos, unidas nos vértices de corte. Encontrar vértices de corte é uma busca em profundidade que acompanha os valores de descoberta e low.

## Resolvido: caminhos e estrelas

1. O caminho $P_4$ tem dois vértices internos, e remover qualquer um deles divide o caminho, então ele tem 2 vértices de corte.
2. O caminho $P_5$ tem três vértices internos, portanto 3 vértices de corte.
3. A estrela $K_{1,4}$ tem exatamente um vértice de corte, seu centro; remover uma folha deixa o restante conexo.

Um ciclo não tem vértice de corte, pois remover um vértice deixa um caminho, que ainda é conexo.

## Blocos e 2-conexidade

Um bloco é um subgrafo maximal sem vértice de corte; toda aresta pertence a exatamente um bloco. Um grafo conexo é 2-conexo exatamente quando não tem vértice de corte, o que, por Menger, é o mesmo que todo par de vértices ter dois caminhos internamente disjuntos. A árvore de blocos e cortes registra como os blocos se encontram nos vértices de corte.
