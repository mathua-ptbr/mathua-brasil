# Algoritmos de Caminho Mínimo

## Caminhos Ponderados

Um grafo ponderado atribui um custo a cada aresta, e o comprimento de um caminho é a soma dos pesos de suas arestas. Um caminho mínimo minimiza essa soma entre todos os caminhos entre dois vértices. Quando todos os pesos são iguais a um, o caminho mínimo é simplesmente o caminho com o menor número de arestas.

Os caminhos mínimos nem sempre são únicos, então um problema pode pedir a distância ou o número de rotas que a atingem. Distinguir as duas perguntas evita contar um único caminho várias vezes.

## Algoritmo de Dijkstra

O algoritmo de Dijkstra faz crescer um conjunto de vértices cuja distância mínima já está determinada. A cada passo, ele seleciona o vértice ainda não determinado com a menor distância provisória e relaxa suas arestas de saída. O algoritmo exige pesos não negativos.

Em uma grade com passos unitários, a distância de um canto a outro é a soma das separações horizontal e vertical. Em um grafo de caminho com pesos listados, a distância é a soma de todos os pesos entre os extremos.

## Contagem de Rotas Mínimas

Caminhos monótonos em reticulado de (0,0) até (a,b) usam apenas passos para a direita e para cima, então toda rota tem a+b passos, sendo a de um tipo. O número de rotas é o coeficiente binomial C(a+b,a). Essa contagem é uma contagem de caminhos mínimos porque toda rota monótona tem o mesmo comprimento.

Contar rotas é diferente de encontrar uma distância: a distância é a+b, enquanto o número de rotas cresce combinatorialmente. Ambas as perguntas são comuns em aplicações como movimento de robôs e roteamento de redes.
