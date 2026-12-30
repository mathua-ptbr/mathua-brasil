# Matroides

## Independência e Posto

Um matroide é um conjunto com uma noção de independência que satisfaz os axiomas hereditário e de troca. O posto de um subconjunto é o tamanho do maior subconjunto independente que ele contém. Matroides gráficos tomam as arestas de um grafo como conjunto base e as florestas como conjuntos independentes.

Os matroides abstraem as partes da álgebra linear e da teoria dos grafos que se comportam de maneira semelhante. A mesma linguagem de posto descreve vetores linearmente independentes e conjuntos de arestas acíclicos, e é por isso que a teoria aparece em ambas as áreas.

## Bases e Circuitos

Uma base é um conjunto independente maximal, e toda base de um matroide tem o mesmo tamanho, chamado de posto. Um circuito é um conjunto dependente minimal. Em um matroide gráfico, as bases são florestas geradoras e os circuitos são ciclos simples.

O matroide uniforme U_{r,n} declara todo conjunto de no máximo r elementos como independente. Suas bases são os subconjuntos de r elementos de um conjunto base de n elementos, de modo que seu número é o coeficiente binomial C(n,r). Seus circuitos têm todos tamanho r+1.

## O Matroide Gráfico

Para um grafo conexo com n vértices, o matroide gráfico tem posto n-1, o número de arestas em uma árvore geradora. Toda árvore geradora é uma base, e todo ciclo é um circuito. Grafos desconexos têm posto n menos o número de componentes.

Esse dicionário permite que algoritmos de grafos sejam lidos como algoritmos de matroides. O algoritmo de Kruskal, por exemplo, constrói um conjunto independente máximo adicionando arestas que não criam um circuito.
