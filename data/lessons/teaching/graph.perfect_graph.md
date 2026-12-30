# Grafos Perfeitos

**Grafo perfeito:** Um grafo $G$ é perfeito quando $\omega(H) = \chi(H)$ para todo subgrafo induzido $H$, em que $\omega$ é o número de clique e $\chi$ o número cromático. A clique é um limitante inferior óbvio para o número cromático; a perfeição diz que esse limitante é sempre justo.

## Número de clique igual ao número cromático

Em um grafo perfeito, a maior clique explica exatamente quantas cores são necessárias, tanto no grafo quanto em todo subgrafo induzido. Grafos completos, grafos bipartidos, grafos de intervalo e grafos cordais são perfeitos. Ciclos ímpares de comprimento pelo menos 5 são as menores imperfeições: seu número de clique é 2, mas eles precisam de 3 cores.

## Resolvido: grafos bipartidos e ciclos ímpares

1. Um grafo bipartido tem número de clique no máximo 2 e número cromático no máximo 2, e todo subgrafo induzido é bipartido.
2. O ciclo $C_5$ tem $\omega = 2$ e $\chi = 3$, logo não é perfeito.
3. O complemento de $C_5$ também é $C_5$, então ele falha da mesma forma.

## O teorema forte dos grafos perfeitos

O teorema forte dos grafos perfeitos (Chudnovsky, Robertson, Seymour e Thomas) caracteriza os grafos perfeitos: um grafo é perfeito exatamente quando nem ele nem seu complemento contêm um ciclo ímpar induzido de comprimento pelo menos 5. Tal ciclo é um buraco ímpar, e seu complemento é um antiburaco ímpar. O teorema resolveu uma conjectura de 1960.
