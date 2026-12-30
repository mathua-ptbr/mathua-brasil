# Cintura de um Grafo

## O Ciclo Mais Curto

A cintura de um grafo é o comprimento do seu ciclo mais curto. Uma árvore não tem ciclos, então sua cintura é infinita por convenção. Em um grafo com ciclos, a cintura mede o quão distante o grafo está de ser uma árvore.

Todo ciclo contém um ciclo mais curto, então um grafo finito com pelo menos um ciclo tem uma cintura bem definida. O valor é sempre pelo menos três, porque grafos simples não têm ciclos de comprimento um ou dois.

## Cintura de Famílias Comuns

Um grafo de ciclo C_n tem cintura n, já que seu único ciclo é o grafo inteiro. Um grafo completo K_n com n pelo menos três tem cintura três, porque quaisquer três vértices formam um triângulo. Um grafo bipartido completo K_{m,n} com ambas as partes de tamanho pelo menos dois tem cintura quatro.

Esses exemplos mostram que adicionar arestas geralmente diminui a cintura até que triângulos ou quadriláteros apareçam. Grafos com cintura grande e muitas arestas são importantes na teoria extremal dos grafos e no projeto de expansores.

## Grafos Bipartidos

Um grafo é bipartido exatamente quando não tem ciclo ímpar. Sua cintura é, portanto, par sempre que o grafo contém um ciclo. O menor valor possível em um grafo bipartido com um ciclo é quatro.

Verificar a bipartição com uma duas-coloração também detecta ciclos ímpares, então pode certificar que a cintura não é três. Para grafos pequenos, uma busca em largura encontra o ciclo mais curto diretamente.
