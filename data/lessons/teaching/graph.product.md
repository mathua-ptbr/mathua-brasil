# Produtos de Grafos

**Produto cartesiano:** O produto cartesiano $G \square H$ tem conjunto de vértices $V(G) \times V(H)$, com $(u,v)$ adjacente a $(u',v')$ quando $u = u'$ e $vv'$ é uma aresta de $H$, ou $v = v'$ e $uu'$ é uma aresta de $G$. Sua contagem de arestas é $|E(G)|\,|V(H)| + |V(G)|\,|E(H)|$.

## Dois grafos ao mesmo tempo

Um vértice do produto é um par, com uma coordenada de cada fator. Uma aresta altera exatamente uma coordenada ao longo de uma aresta desse fator. O produto, portanto, combina os dois grafos mantendo as coordenadas independentes, e sua contagem de arestas é a soma das arestas contribuídas pela alteração da primeira coordenada e pela alteração da segunda.

## Resolvido: a contagem de arestas do produto cartesiano

1. Tome $G = P_3$ com 3 vértices e 2 arestas, e $H = P_3$ com o mesmo.
2. Arestas provenientes da alteração da primeira coordenada: $|E(G)|\,|V(H)| = 2 \cdot 3 = 6$.
3. Arestas provenientes da alteração da segunda: $|V(G)|\,|E(H)| = 3 \cdot 2 = 6$.

O produto tem 12 arestas e 9 vértices, que é o grafo em grade $3 \times 3$.

## Grades e hipercubos

O produto de dois caminhos é uma grade; o produto de $n$ cópias de $K_2$ é o hipercubo $n$-dimensional $Q_n$, com $2^n$ vértices e $n2^{n-1}$ arestas. Os produtos são uma forma padrão de construir grafos maiores com estrutura controlada, e suas distâncias se somam: $d_{G \square H}((u,v),(u',v')) = d_G(u,u') + d_H(v,v')$.
