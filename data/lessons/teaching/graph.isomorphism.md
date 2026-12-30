# Isomorfismo de Grafos

**Isomorfismo:** Dois grafos $G$ e $H$ são isomorfos quando existe uma bijeção $\varphi: V(G) \to V(H)$ que preserva adjacência e não adjacência: $uv$ é uma aresta de $G$ exatamente quando $\varphi(u)\varphi(v)$ é uma aresta de $H$. A aplicação é um isomorfismo, e o isomorfismo é uma relação de equivalência sobre grafos.

## Mesma estrutura, rótulos diferentes

Um isomorfismo é uma reetiquetagem. O desenho, os nomes dos vértices e a ordem da lista de arestas são irrelevantes; apenas o padrão de incidência importa. Todo grafo é isomorfo a si mesmo, a inversa de um isomorfismo é um isomorfismo, e a composição de isomorfismos é um isomorfismo, e é por isso que "ser isomorfo" é uma relação de equivalência.

## Resolvido: sequências de graus

1. O caminho $P_4$ tem sequência de graus $(1,1,2,2)$.
2. O ciclo $C_4$ tem sequência de graus $(2,2,2,2)$.
3. As sequências diferem, logo os grafos não são isomorfos.

A sequência de graus é necessária, mas não suficiente: dois grafos podem compartilhá-la e ainda assim diferir em estrutura. O complemento, o número de triângulos e o espectro são outros invariantes que podem separá-los.

## Invariantes e não invariantes

Uma grandeza preservada por todo isomorfismo é um invariante. O número de vértices, o número de arestas, o multiconjunto de graus, o número de componentes conexas e o diâmetro são invariantes. O desenho, os rótulos e a ordenação das arestas não são. Para provar que dois grafos são isomorfos, exiba a bijeção; para provar que não são isomorfos, encontre um invariante em que eles discordem.
