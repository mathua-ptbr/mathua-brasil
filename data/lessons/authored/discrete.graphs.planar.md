# Grafos planares e a fórmula de Euler

Um grafo é **planar** quando pode ser desenhado no plano sem que as arestas se cruzem. Para um grafo planar conexo, o número de vértices, arestas e faces satisfaz a **fórmula de Euler** \(V - E + F = 2\), em que a região externa conta como uma face.

## A fórmula de Euler

A fórmula é provada construindo o grafo uma aresta por vez. Uma árvore tem \(F = 1\), e \(V - E = 1\) para uma árvore, então a fórmula vale; acrescentar uma aresta que fecha um ciclo adiciona exatamente uma face e altera \(V - E\) em menos um, e as duas mudanças se cancelam.

Ler a fórmula como uma expressão para as faces é o uso habitual: \(F = E - V + 2\). Um grafo planar conexo com oito vértices e doze arestas tem \(12 - 8 + 2 = 6\) faces, contando a externa.

## O limite de arestas

Um grafo planar simples com \(V \ge 3\) tem no máximo \(3V - 6\) arestas. A razão é uma contagem: cada face é limitada por pelo menos três arestas, e cada aresta faz fronteira com duas faces, logo \(2E \ge 3F\); substituindo a fórmula de Euler, obtém-se o limite.

O limite é justo: o tetraedro tem \(V = 4\) e \(6 = 3 \cdot 4 - 6\) arestas. Estar acima do limite descarta a planaridade imediatamente, o que é a refutação mais rápida para um grafo denso.

## Quando a planaridade falha

\(K_5\) tem cinco vértices e dez arestas, mas \(3 \cdot 5 - 6 = 9\), então não é planar. \(K_{3,3}\) tem seis vértices e nove arestas, o que está abaixo do limite, então a contagem de arestas não resolve o caso; ele falha porque cada face precisaria ter pelo menos quatro arestas, dando \(2E \ge 4F\) e, portanto, \(E \le 2V - 4 = 8 < 9\).

O **teorema de Kuratowski** completa o quadro: um grafo é planar exatamente quando não contém uma subdivisão de \(K_5\) ou de \(K_{3,3}\). Os dois grafos proibidos são toda a obstrução, e os limites de arestas são os testes baratos que resolvem a maioria dos casos primeiro.
