# Algoritmo de Dijkstra e caminhos mínimos

Objetivo: provar o invariante guloso que torna o algoritmo de Dijkstra correto, identificar a hipótese que ele exige e comparar seu custo com algoritmos que toleram arestas negativas. Este conceito combina a fila de prioridades, a travessia de grafos e o argumento de correção dos conceitos anteriores.

## O invariante guloso

Mantenha uma distância provisória para cada vértice, inicialmente zero na origem e infinito nos demais. Repetidamente, extraia o vértice não fixado com a menor distância provisória e relaxe suas arestas de saída. O invariante é que todo vértice fixado tem sua distância mínima definitiva. A prova usa a hipótese de que todos os pesos das arestas são não negativos: se existisse um caminho mais curto até um vértice fixado, ele teria que sair do conjunto fixado por um vértice não fixado cuja distância provisória já é pelo menos a distância fixada, e um peso restante não negativo não pode melhorá-la.

## Hipóteses de correção

O argumento exige pesos de arestas não negativos. Não exige que o grafo seja conexo, pois vértices inalcançáveis mantêm distância infinita. Não exige pesos distintos, grafo não direcionado nem inteiros positivos. Um item estruturado de hipóteses pede ao estudante que identifique quais hipóteses são necessárias, quais são mais fortes do que o necessário e quais são irrelevantes. A distinção importa porque um estudante que acredita que a conexidade é necessária rejeitará entradas válidas, enquanto um estudante que acredita que a não negatividade é opcional aceitará um grafo no qual o algoritmo retorna uma resposta errada.

## Filas de prioridades e arestas negativas

Com um heap binário, o algoritmo custa \(O((V+E)\log V)\): cada vértice é extraído uma vez e cada aresta pode causar uma diminuição de chave ou uma inserção extra no heap. Com um vetor que busca o mínimo por varredura, custa \(O(V^2)\), o que é melhor em grafos densos. Se houver arestas negativas, a ordem de fixação deixa de provar a definitividade. O algoritmo de Bellman-Ford relaxa cada aresta \(V-1\) vezes e custa \(O(VE)\), e também consegue detectar um ciclo negativo. A escolha entre os dois algoritmos é uma afirmação sobre a entrada, não sobre qual implementação é mais rápida em geral.

O estudante deve ser capaz de executar o algoritmo de Dijkstra em um grafo ponderado, enunciar o invariante guloso e explicar exatamente onde a hipótese de não negatividade entra na prova.

## Definição

Um algoritmo de caminho mínimo de origem única calcula, para cada vértice, o peso total mínimo de um caminho a partir de uma origem fixa. O algoritmo de Dijkstra faz crescer um conjunto \(S\) de vértices cuja distância é definitiva, extraindo repetidamente o vértice não fixado de menor distância provisória e relaxando suas arestas de saída.

## Exemplo resolvido

Seja \(A\) a origem com arestas \(A \to B = 1\), \(A \to C = 4\), \(B \to C = 2\), \(B \to D = 5\), \(C \to D = 1\). Comece com \(d(A) = 0\) e todos os demais infinitos. Extraia \(A\) e relaxe: \(d(B) = 1\), \(d(C) = 4\). Extraia \(B\), o menor não fixado: relaxe \(C\) para \(1 + 2 = 3\) e \(D\) para \(1 + 5 = 6\). Extraia \(C\) em 3: relaxe \(D\) para \(3 + 1 = 4\). Extraia \(D\) em 4. As distâncias finais são \(A = 0\), \(B = 1\), \(C = 3\), \(D = 4\), e o caminho mínimo até \(D\) é \(A \to B \to C \to D\).

## Dedução

Quando um vértice \(u\) é extraído, todo caminho da origem até \(u\) que sai de \(S\) deve passar por alguma aresta de \(S\) para fora. O algoritmo já relaxou todas as arestas de saída de cada vértice extraído, então a distância provisória do primeiro vértice fora de \(S\) nesse caminho é no máximo o comprimento do caminho. Como \(u\) tem a menor distância provisória, \(d(u)\) é no máximo o comprimento de qualquer caminho até \(u\), e é pelo menos o comprimento de algum caminho, logo é exato.

Os pesos não negativos são o que faz o argumento funcionar. Se uma aresta pudesse ter peso negativo, um caminho que sai de \(S\) mais tarde poderia ficar mais barato do que a distância já fixada.

### Erro comum

Com uma aresta negativa o invariante falha. Em \(A \to B = 2\), \(A \to C = 5\), \(C \to B = -4\), o algoritmo de Dijkstra extrai \(B\) em 2 e o fixa, mas o caminho \(A \to C \to B\) tem comprimento 1. O algoritmo de Bellman-Ford, que relaxa cada aresta repetidamente, trata esse caso e também detecta ciclos negativos.

## Conceitos relacionados

Esta aula se apoia em Travessia em largura e em profundidade, Heaps, heapsort e filas de prioridades e Algoritmos de caminho mínimo e os aplica ao algoritmo de Dijkstra e caminhos mínimos.
