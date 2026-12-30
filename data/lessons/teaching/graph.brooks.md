# Teorema de Brooks

**Teorema de Brooks:** Se um grafo conexo $G$ tem grau máximo $\Delta$, então seu número cromático é no máximo $\Delta$, a menos que $G$ seja um grafo completo ou um ciclo ímpar, casos em que ele é $\Delta + 1$.

## Uma cor abaixo do guloso

O algoritmo guloso colore um grafo com no máximo $\Delta + 1$ cores: ordena-se os vértices e atribui-se a cada um a menor cor não usada por seus vizinhos anteriores. Brooks afirma que a cor extra quase nunca é necessária. As duas famílias excepcionais são exatamente os grafos em que todo vértice tem $\Delta$ vizinhos que já usam todas as $\Delta$ cores.

## Resolvido: as exceções

1. O grafo completo $K_4$ tem $\Delta = 3$, mas precisa de 4 cores, então é uma exceção.
2. O ciclo ímpar $C_5$ tem $\Delta = 2$, mas precisa de 3 cores, então é uma exceção.
3. Um grafo conexo com $\Delta = 3$ que não seja $K_4$ é 3-colorível.

Ciclos pares não são exceções: $C_4$ tem $\Delta = 2$ e é 2-colorível.

## Por que grafos completos e ciclos ímpares

Em um grafo completo, todo vértice enxerga todos os outros, então nenhuma cor pode ser compartilhada. Em um ciclo ímpar, a alternância de duas cores se fecha com um conflito. A prova de Brooks remove um vértice, colore o restante de forma gulosa e usa um argumento de cadeia de Kempe para liberar uma cor para o vértice removido, a menos que o grafo tenha uma dessas duas estruturas.
