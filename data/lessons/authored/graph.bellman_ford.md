# Caminhos mais curtos de Bellman-Ford

O Bellman-Ford relaxa cada aresta repetidamente e tolera pesos de aresta negativos. Uma verificação adicional após n menos 1 passagens revela um ciclo negativo.

## Relaxamento

Inicie a fonte com distância 0 e todos os outros vértices com infinito. Para cada aresta, substitua a distância até sua extremidade final quando o caminho que passa por sua extremidade inicial for mais curto. Repita a passagem completa n menos 1 vezes.

## Ciclos negativos

Se uma distância ainda melhora na passagem n, o grafo tem um ciclo negativo alcançável a partir da fonte. O ciclo pode ser percorrido repetidamente para tornar o caminho arbitrariamente curto. O Bellman-Ford reporta isso em vez de uma distância finita.

## Comprimento do caminho

O ponteiro de predecessor registra a última aresta usada para melhorar uma distância. Seguir os ponteiros do destino de volta até a fonte fornece um caminho mais curto. O número de ponteiros é o número de arestas nesse caminho.

As três seções formam uma cadeia. A primeira nomeia o objeto, a segunda realiza o cálculo e a terceira lê o resultado no contexto. A prática pede uma família de cada seção, de modo que os três movimentos permaneçam conectados.
