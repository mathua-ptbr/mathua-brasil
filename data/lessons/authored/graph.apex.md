# Grafos apex

Um grafo apex torna-se planar após a remoção de um vértice, de modo que um único vértice carrega toda a obstrução à planaridade.

## A um vértice de ser planar

Um grafo é apex quando algum vértice \(v\) tem \(G-v\) planar. Todo grafo planar é apex porque remover qualquer vértice o mantém planar, e \(K_5\) é apex porque remover um vértice deixa \(K_4\), que é planar.

## O orçamento de arestas

Remover um vértice elimina suas arestas incidentes e deixa no máximo \(3(n-1)-6\) arestas pela cota planar. O vértice removido contribui com no máximo \(n-1\) arestas, então um grafo apex com \(n\) vértices tem no máximo \(4n-9\) arestas.

## Obstruções

A propriedade apex é fechada por menores, e os menores proibidos são exatamente os grafos que permanecem não planares após qualquer remoção de um único vértice. Um grafo com um vértice apex é planar mais um cone, e é por isso que os grafos apex ficam entre os grafos planares e os toroidais na ordem de menores.

Para verificar seu entendimento, remova um vértice e teste a planaridade, aplique a cota planar após a remoção e feche a classe sob menores.

Um único vértice pode absorver toda a obstrução, e é isso que a cota apex mede.
