# Conectividade de Vértices e de Arestas

**Números de conectividade:** A conectividade de vértices $\kappa(G)$ é o número mínimo de vértices cuja remoção desconecta $G$ ou deixa um único vértice. A conectividade de arestas $\lambda(G)$ é o número mínimo de arestas cuja remoção desconecta $G$. Um grafo desconexo tem ambos os números iguais a 0.

## Quão difícil é desconectar um grafo

Esses números medem a redundância. Um $\kappa$ grande significa muitos caminhos disjuntos em vértices entre quaisquer dois vértices; um $\lambda$ grande significa muitos caminhos disjuntos em arestas. Para um grafo completo $K_n$, $\kappa = \lambda = n-1$, pois é necessário remover todos os vértices menos um para desconectá-lo.

## Resolvido: completo, ciclo e bipartido

1. $\kappa(K_5) = 4$, pois quatro remoções deixam um único vértice.
2. $\kappa(C_6) = 2$, pois uma remoção deixa um caminho conexo e duas podem dividi-lo.
3. $\kappa(P_5) = 1$, pois qualquer vértice interno é um vértice de corte.
4. $\kappa(K_{3,3}) = 3$, porque remover um dos lados desconecta o grafo e nenhum conjunto menor o faz.

## A cadeia de desigualdades

O teorema de Menger fornece $\kappa(G) \le \lambda(G) \le \delta(G)$, onde $\delta$ é o grau mínimo. Um corte de vértices pode ser construído a partir das arestas incidentes a um vértice, e um corte de arestas a partir das arestas incidentes a um vértice de grau mínimo. A cadeia frequentemente é estrita: um grafo pode ter grau mínimo 4, mas conectividade de vértices 2.
