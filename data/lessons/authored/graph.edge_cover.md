# Coberturas de arestas

## Cobrindo todos os vértices

Uma cobertura de arestas é um conjunto de arestas que toca todos os vértices de um grafo. A cobertura de arestas mínima é o menor conjunto com essa propriedade. Um grafo com um vértice isolado não tem cobertura de arestas, então o conceito se aplica a grafos nos quais todo vértice tem pelo menos uma aresta incidente. Para uma estrela com um centro e k folhas, cada folha precisa de sua própria aresta, então a mínima tem k arestas.

## Testando uma cobertura proposta

Marque as extremidades de cada aresta do conjunto proposto. Qualquer vértice não marcado está descoberto. O número de vértices descobertos é um teste direto, e zero significa que o conjunto proposto é uma cobertura de arestas. Esse teste é independente de o conjunto ser mínimo. Um conjunto proposto pode ser uma cobertura de arestas e ainda assim ser maior do que o necessário.

## Coberturas de arestas e emparelhamentos

Para um grafo sem vértices isolados, o tamanho da cobertura de arestas mínima mais o tamanho do emparelhamento máximo é igual ao número de vértices. Se um grafo tem 7 vértices e um emparelhamento máximo de tamanho 3, a cobertura de arestas mínima tem tamanho 4. A relação converte um problema no outro e fornece uma verificação rápida.
