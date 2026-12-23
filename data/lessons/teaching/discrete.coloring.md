# Coloração de Grafos e Número Cromático

**Número cromático:** Para um grafo $G$, $\chi(G)$ é a menor quantidade de cores necessária para que vértices adjacentes recebam cores diferentes. Os grafos completos são os que mais precisam: $\chi(K_n)=n$, pois todo par é adjacente. Grafos bipartidos precisam de apenas 2, e ciclos ímpares precisam de 3.

## Coloração de grafos completos

Tome $K_3$, o triângulo: cada vértice toca os outros dois, então dois vértices não podem compartilhar uma cor e $\chi(K_3)=3$. Em $K_n$ todo vértice é adjacente aos outros $n-1$, o que força $n$ cores distintas. No outro extremo, um grafo bipartido se divide em dois lados independentes, então 2 cores sempre bastam e $\chi=2$ para qualquer grafo bipartido com pelo menos uma aresta.

## Resolvido: C_5 precisa de 3 cores

Tente colorir com 2 cores o ciclo de 5 vértices $C_5$ com vértices $v_1,\dots,v_5$ em ordem:
1. Alterne as cores: $v_1,v_3$ vermelho e $v_2,v_4$ azul satisfaz todas as arestas entre os quatro primeiros.
2. $v_5$ é adjacente tanto a $v_4$ (azul) quanto a $v_1$ (vermelho), então nenhuma das cores serve para $v_5$.
3. Uma terceira cor para $v_5$ completa uma coloração válida, então $\chi(C_5)=3$.

Assim, um ciclo par precisa de apenas 2 cores, mas um ciclo ímpar $C_{2k+1}$ sempre precisa de 3: a alternância falha exatamente na aresta de fechamento.

## Resolvido: o limite do algoritmo guloso

Ordene os vértices arbitrariamente e colora cada um com a primeira cor disponível:
1. Quando um vértice $v$ é colorido, no máximo $\Delta$ de seus vizinhos já estão coloridos, onde $\Delta$ é o grau máximo.
2. Esses vizinhos bloqueiam no máximo $\Delta$ cores, então entre as cores $1,\dots,\Delta+1$ pelo menos uma está livre.
3. Dar a $v$ a primeira cor livre mantém a coloração válida em cada passo.

Assim, a coloração gulosa nunca precisa de mais de $\Delta+1$ cores, e $\chi(G)\le\Delta+1$ para todo grafo $G$.
