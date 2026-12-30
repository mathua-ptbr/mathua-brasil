# Homomorfismos de Grafos

**Homomorfismo:** Um homomorfismo de grafos $f: G \to H$ mapeia cada vértice de $G$ para um vértice de $H$ de modo que cada aresta $uv$ de $G$ seja mapeada para uma aresta $f(u)f(v)$ de $H$. Ele não precisa ser injetor nem sobrejetor, e vértices não adjacentes podem ser mapeados para vértices adjacentes.

## Aplicações que preservam arestas

A condição é unidirecional: a adjacência em $G$ força a adjacência em $H$, mas a adjacência em $H$ não impõe nada sobre as pré-imagens. É exatamente isso que uma coloração faz: ela colapsa cada classe de cor independente em um único vértice do alvo, mantendo cada aresta visível no alvo.

## Resolvido: colorações como homomorfismos

1. Uma $k$-coloração própria de $G$ atribui uma entre $k$ cores de modo que vértices adjacentes tenham cores diferentes.
2. Considere as cores como os vértices de $K_k$.
3. A coloração é um homomorfismo $G \to K_k$, pois cada aresta de $G$ une duas cores diferentes, logo uma aresta de $K_k$.

Um grafo é $k$-colorível exatamente quando possui um homomorfismo para $K_k$.

## Isomorfismo como o caso bijetor

Um isomorfismo é um homomorfismo que é bijetor e cuja inversa também é um homomorfismo. Exigir apenas um homomorfismo bijetor não é suficiente em geral, pois ele pode identificar uma não aresta com uma aresta. O ponto de vista dos homomorfismos também dá ao número de clique uma leitura dual: um clique em $G$ é um homomorfismo de $K_r$ em $G$.
