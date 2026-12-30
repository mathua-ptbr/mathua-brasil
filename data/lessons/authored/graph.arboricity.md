# Arboricidade

## Florestas

Uma floresta é um grafo acíclico. A arboricidade de um grafo é o menor número de florestas necessárias para cobrir todas as suas arestas. Todo grafo tem uma arboricidade.

Uma floresta com n vértices tem no máximo n - 1 arestas. Esse limite de arestas é a chave para estimar a arboricidade.

## O limite de arestas

Para qualquer subgrafo com n vértices e m arestas, a arboricidade é pelo menos o teto de m dividido por n - 1. O máximo desse limite sobre todos os subgrafos é a arboricidade exata, pelo teorema de Nash-Williams.

Use o grafo inteiro como um subgrafo para obter um limite inferior rápido. Subgrafos densos podem elevar o limite.

## Grafos completos

O grafo completo K_n tem arboricidade igual ao teto de n/2. Isso decorre da sua contagem de arestas e do limite de arestas de uma floresta, e o limite é atingível.

Uma decomposição em florestas particiona as arestas, não os vértices. O mesmo vértice pode aparecer em várias florestas.

Uma verificação final é reescrever a resposta nas unidades e no contexto da pergunta original. Se o resultado for plausível e as unidades coincidirem, o cálculo está pronto.
