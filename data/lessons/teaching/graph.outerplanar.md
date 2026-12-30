# Grafos Outerplanares

**Outerplanar:** Um grafo é outerplanar quando pode ser desenhado no plano de modo que todo vértice esteja na face externa. Todo grafo outerplanar é planar, mas o desenho é mais restritivo.

## Desenho na face externa

Coloque os vértices sobre uma circunferência em ordem e desenhe as arestas no interior sem cruzamentos. Os grafos outerplanares maximais são exatamente as triangulações de um polígono: toda face limitada é um triângulo e a face externa contém todos os vértices. As árvores são outerplanares com o desenho trivial, e o mesmo vale para todo ciclo. Um grafo que precise de um vértice interior, como $K_4$, não é outerplanar.

## Resolvido: o limite de arestas

Um grafo outerplanar maximal com $n$ vértices é uma triangulação de um $n$-ágono. O polígono tem $n$ lados, e uma triangulação de um $n$-ágono usa $n - 3$ diagonais que não se cruzam, totalizando $n + (n-3) = 2n - 3$ arestas. Nenhum grafo outerplanar tem mais do que isso, pois acrescentar uma aresta dentro de um grafo maximal cruzaria uma aresta existente ou deixaria a face externa. Para $n = 5$ o limite é $2 \cdot 5 - 3 = 7$ arestas.

## Menores proibidos e largura de árvore

Os grafos outerplanares são caracterizados por menores proibidos: um grafo é outerplanar exatamente quando não tem menor $K_4$ nem menor $K_{2,3}$. Como os grafos outerplanares são uma subclasse dos grafos planares com uma única face externa, eles têm largura de árvore no máximo dois. Os grafos outerplanares maximais são os grafos de largura de árvore dois que são planares e têm um desenho com todos os vértices do lado de fora, razão pela qual também são chamados de polígonos triangulados.
