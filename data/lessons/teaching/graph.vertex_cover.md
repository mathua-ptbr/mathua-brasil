# Coberturas de Vértices

**Cobertura de vértices:** Um conjunto de vértices que intersecta todas as arestas. Uma cobertura de vértices mínima tem o menor tamanho possível, denotado por $\tau(G)$. O complemento de uma cobertura de vértices é um conjunto independente, logo $\tau(G) + \alpha(G) = |V(G)|$.

## Vértices que intersectam todas as arestas

Uma cobertura escolhe vértices e paga por eles; toda aresta deve ter pelo menos uma extremidade escolhida. Em um caminho, escolher vértices internos alternados cobre todas as arestas. Em uma estrela, apenas o centro cobre tudo. Cobertura e emparelhamento são duais: toda aresta de um emparelhamento precisa de um vértice distinto da cobertura, logo $\nu(G) \le \tau(G)$.

## Resolvido: caminhos e estrelas

1. $P_4$ tem cobertura de vértices mínima 2, os dois vértices internos.
2. $K_{1,5}$ tem cobertura de vértices mínima 1, o centro.
3. $K_{2,3}$ tem cobertura de vértices mínima 2, o lado menor.
4. $C_6$ tem cobertura de vértices mínima 3, vértices alternados.

## Teorema de König

Em um grafo bipartido, o tamanho do emparelhamento máximo é igual ao tamanho da cobertura de vértices mínima: $\nu(G) = \tau(G)$. Este é o teorema de König, e ele fornece um algoritmo polinomial para ambos os problemas em grafos bipartidos. Para grafos gerais a igualdade falha; o ciclo ímpar $C_5$ tem número de emparelhamento 2 e número de cobertura 3.
