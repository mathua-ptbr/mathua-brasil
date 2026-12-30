# Largura de árvore

**Largura de árvore:** A largura de árvore de um grafo $G$ é a menor largura de uma decomposição em árvore de $G$, em que a largura é uma unidade a menos que o maior saco. Ela mede o quão próximo $G$ está de ser uma árvore.

## Decomposições em árvore

Uma decomposição em árvore é uma árvore cujos nós são sacos, cada um um conjunto de vértices de $G$. Todo vértice de $G$ está contido em uma subárvore conexa de sacos, e toda aresta de $G$ está contida em algum saco. A largura é o tamanho do maior saco menos um, e a largura de árvore é a menor largura entre todas as decomposições. Uma árvore tem uma decomposição cujos sacos são suas arestas, de largura um, e todo grafo com pelo menos uma aresta tem largura de árvore pelo menos um.

## Resolvido: o ciclo C_6

Tome as seis arestas de $C_6$ como os seis sacos e una sacos consecutivos em um caminho. Cada saco contém dois vértices adjacentes, então o maior saco tem tamanho dois e a largura é um. Esta é uma decomposição válida, mas a largura ainda não é ótima: nenhuma decomposição de um ciclo tem largura um, porque um grafo de largura de árvore um é uma floresta e $C_6$ não é uma floresta. Portanto, a largura de árvore de $C_6$ é dois. Em geral, $C_n$ tem largura de árvore dois para $n \ge 3$.

## Largura de árvore limitada e algoritmos

Muitos problemas que são difíceis em um grafo arbitrário tornam-se fáceis em um grafo de largura de árvore limitada por meio de programação dinâmica sobre a decomposição: coloração de grafos, conjunto independente e caminho hamiltoniano são todos decidíveis em tempo linear em $n$ para largura fixa. Os grafos completos são o outro extremo, pois $K_n$ precisa de um saco contendo todos os $n$ vértices e tem largura de árvore $n - 1$. Uma grade $r$ por $c$ tem largura de árvore $\min(r,c)$, então grades grandes têm largura de árvore grande mesmo que todo vértice tenha grau no máximo quatro.
