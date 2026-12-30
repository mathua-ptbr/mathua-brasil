# Conjuntos Independentes

**Conjunto independente:** Um conjunto de vértices no qual dois quaisquer não são adjacentes. Um conjunto independente máximo tem o maior tamanho possível, denotado por $\alpha(G)$. Seu complemento é uma cobertura por vértices, de modo que $\alpha(G) + \tau(G) = |V(G)|$.

## Vértices sem arestas entre si

Um conjunto independente é um conjunto de vértices que podem compartilhar uma cor, e é por isso que conjuntos independentes e colorações estão relacionados. Em um grafo bipartido, cada lado é independente. Em um grafo completo, apenas um único vértice é independente. Encontrar um conjunto independente máximo é NP-difícil em geral, mas é polinomial em grafos bipartidos por meio do teorema de König.

## Resolvido: caminhos e bipartido completo

1. $P_4$ tem conjunto independente máximo 2, por exemplo os vértices 1 e 3.
2. $C_6$ tem tamanho 3, os vértices alternados.
3. A estrela $K_{1,5}$ tem tamanho 5, todas as folhas.
4. $K_{2,3}$ tem tamanho 3, o lado maior.

## Complemento de uma cobertura

Se $C$ é uma cobertura por vértices, então $V \setminus C$ é independente: uma aresta com ambas as extremidades fora de $C$ não estaria coberta. Reciprocamente, o complemento de um conjunto independente cobre todas as arestas. Assim, maximizar um conjunto independente é o mesmo que minimizar uma cobertura e, em grafos bipartidos, o teorema de König transforma ambos em emparelhamento máximo.
