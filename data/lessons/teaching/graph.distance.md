# Distância e Diâmetro

**Distância:** A distância $d(u,v)$ entre dois vértices é o comprimento de um caminho mais curto que os une, ou infinito quando eles estão em componentes diferentes. O diâmetro de um grafo conexo é a maior distância entre todos os pares, e o raio é a menor excentricidade.

## Caminhos mais curtos entre vértices

A distância conta arestas, não comprimentos ponderados. Em um grafo não ponderado, ela é calculada por busca em largura a partir de uma origem, que visita os vértices em ordem não decrescente de distância. A excentricidade de um vértice é a sua maior distância a qualquer outro vértice; o diâmetro é a maior excentricidade, e o raio é a menor.

## Resolvido: caminhos, ciclos e grades

1. No caminho $P_5$ os extremos estão a quatro arestas de distância, então o diâmetro é 4.
2. No ciclo $C_6$ o par mais distante está a três passos de distância, então o diâmetro é 3.
3. No grafo completo $K_5$ todo par é adjacente, então o diâmetro é 1.

Para uma grade $r \times c$, os cantos opostos estão a $(r-1) + (c-1)$ passos de distância, que é o diâmetro.

## Diâmetro e raio

Todo grafo conexo satisfaz $\mathrm{rad}(G) \le \mathrm{diam}(G) \le 2\,\mathrm{rad}(G)$. Um grafo com diâmetro 1 é completo; um grafo com diâmetro 2 é comum em redes, onde um diâmetro pequeno significa roteamento curto. Remover um vértice pode aumentar o diâmetro, o que é uma das razões pelas quais conectividade e distância são estudadas em conjunto.
