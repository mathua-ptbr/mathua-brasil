# Grafos críticos para coloração

Um grafo é \(k\)-crítico quando seu número cromático é \(k\), mas todo subgrafo próprio é \((k-1)\)-colorável. Grafos críticos são as obstruções mínimas à coloração.

## O grau mínimo

Um grafo \(k\)-crítico tem grau mínimo pelo menos \(k-1\). Um vértice de grau menor poderia ser removido, o restante colorido com \(k-1\) cores, e o vértice recolocado com uma cor disponível.

## A cota inferior para o número de arestas

Combinando o grau mínimo com o lema do aperto de mãos, obtém-se pelo menos \(n(k-1)/2\) arestas em um grafo \(k\)-crítico com \(n\) vértices. Os ciclos ímpares são o caso 3-crítico e atingem a cota com exatamente \(n\) arestas.

## Exemplos críticos

O grafo completo \(K_k\) é \(k\)-crítico com \(\binom{k}{2}\) arestas. Um ciclo ímpar é 3-crítico. Todo grafo \(k\)-crítico é conexo e não tem vértice de corte, pois uma separação permitiria colorir as partes independentemente.

Para verificar seu entendimento, remova um vértice de grau baixo, aplique o lema do aperto de mãos e conte as arestas de um grafo completo.

A minimalidade em relação à coloração força um grau mínimo, e esse grau força uma contagem de arestas.
