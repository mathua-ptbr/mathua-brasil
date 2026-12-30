# Conectividade Algébrica

**Conectividade algébrica:** A conectividade algébrica de um grafo conexo é o segundo menor autovalor $\lambda_2$ de sua laplaciana. O menor autovalor é sempre zero.

## O segundo menor autovalor

Como a laplaciana é semidefinida positiva, seus autovalores podem ser ordenados $0 = \lambda_1 \le \lambda_2 \le \cdots \le \lambda_n$. O grafo é conexo exatamente quando $\lambda_2 > 0$, e o valor de $\lambda_2$ mede o quão difícil é cortar o grafo em duas partes grandes. Um $\lambda_2$ pequeno significa um gargalo: duas regiões densas unidas por poucas arestas.

## Exemplo resolvido: o ciclo C_6

Para o ciclo $C_n$, os autovalores da laplaciana são $2 - 2\cos(2\pi k/n)$ para $k = 0, \dots, n-1$. O segundo deles, em $k = 1$, é $2 - 2\cos(2\pi/n)$. Em $n = 6$, isso é $2 - 2\cos(\pi/3) = 2 - 1 = 1$, e em $n = 4$ é $2 - 2\cos(\pi/2) = 2$. Um ciclo longo tem conectividade algébrica pequena, pois pode ser cortado ao meio removendo duas arestas.

## Conectividade e expansão

Várias famílias têm valores conhecidos: o grafo completo $K_n$ tem $\lambda_2 = n$, o grafo bipartido completo $K_{a,b}$ tem $\lambda_2 = \min(a,b)$, e uma estrela com pelo menos dois vértices tem $\lambda_2 = 1$. O vetor associado a $\lambda_2$, chamado de vetor de Fiedler, fornece uma partição quase ótima dos vértices em duas partes com poucas arestas de cruzamento, o que é a base do agrupamento espectral.
