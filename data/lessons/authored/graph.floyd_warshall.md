# Caminhos mais curtos entre todos os pares

O algoritmo de Floyd-Warshall calcula a menor distância entre todos os pares de vértices. Ele adiciona um vértice intermediário por vez.

## A matriz de distâncias

Inicialize a diagonal com 0 e cada aresta direta com o seu peso. Para cada vértice intermediário k, atualize todos os pares i e j passando por k. Depois de todos os k, a matriz contém as menores distâncias entre todos os pares.

## Diâmetro

O diâmetro é a maior distância finita de caminho mais curto entre vértices distintos. Ele é lido da matriz de distâncias após o término do algoritmo. Um par inalcançável é ignorado, pois sua distância é infinita.

## Pares finitos

Um par é alcançável quando a sua entrada na matriz de distâncias é finita. Contar as entradas finitas fora da diagonal fornece o número de pares alcançáveis ordenados. A diagonal é excluída porque é sempre zero.

As três seções formam uma cadeia. A primeira nomeia o objeto, a segunda realiza o cálculo e a terceira lê o resultado em contexto. A prática pede uma família de cada seção, de modo que os três movimentos permaneçam conectados.
