# Travessia em largura e em profundidade

Objetivo: percorrer um grafo sem omitir nem repetir vértices, usar a ordem de travessia como evidência sobre a conectividade e declarar o custo em cada representação do grafo. A travessia é a operação base para caminhos mínimos e árvores geradoras.

## Busca em largura

A BFS começa em uma fonte, marca-a como descoberta e usa uma fila. Ela visita todos os vizinhos do vértice atual antes de qualquer vértice do próximo nível. O invariante é que, quando um vértice é desenfileirado, sua distância até a fonte é a menor distância em um grafo não ponderado. A BFS, portanto, calcula distâncias e uma árvore de caminhos mínimos, não apenas uma ordem de visita. A ordem depende da ordem em que os vizinhos são listados, então uma questão que pede uma ordem deve declarar essa ordem.

## Busca em profundidade

A DFS segue um vizinho o mais longe possível antes de retroceder. Ela registra um tempo de descoberta quando um vértice é alcançado pela primeira vez e um tempo de término quando sua última aresta é explorada. O intervalo entre esses tempos contém os intervalos de todos os descendentes na floresta DFS. As arestas de árvore descobrem novos vértices; arestas de retorno, arestas de avanço e arestas cruzadas conectam vértices já vistos. A DFS é a base para a ordenação topológica de um grafo direcionado acíclico e para encontrar componentes fortemente conexas.

## Custo em listas de adjacência

Com listas de adjacência, a BFS e a DFS examinam cada entrada de adjacência uma vez. Para um grafo não direcionado com \(V\) vértices e \(E\) arestas, as listas contêm \(2E\) entradas, então o custo é \(\Theta(V+E)\). Com uma matriz de adjacência, verificar os vizinhos de um vértice custa \(\Theta(V)\), então uma travessia completa custa \(\Theta(V^2)\), independentemente de quão poucas arestas existam. A representação faz parte da afirmação de complexidade, e omiti-la torna a afirmação incompleta.

O estudante deve ser capaz de executar ambas as travessias em um grafo pequeno, declarar o invariante da fila ou da recursão e escolher a representação que corresponde a um limite declarado.

## Definição

Uma travessia de grafo visita todos os vértices alcançáveis a partir de uma fonte. A busca em largura usa uma fila e visita os vértices na ordem de sua distância até a fonte; a busca em profundidade usa uma pilha ou recursão e segue um caminho o mais longe possível antes de retroceder.

## Exemplo resolvido

Tome os vértices de 1 a 6 com as arestas \(1-2\), \(1-3\), \(2-4\), \(3-4\), \(3-5\), \(4-6\), \(5-6\). A busca em largura a partir de 1 enfileira 2 e 3 à distância 1, depois, a partir de 2, enfileira 4 à distância 2, a partir de 3 encontra 4 já visto e enfileira 5 à distância 2, e então, a partir de 4 e 5, enfileira 6 à distância 3. Os conjuntos de níveis são \(\{1\}\), \(\{2,3\}\), \(\{4,5\}\), \(\{6\}\). A busca em profundidade a partir de 1 poderia seguir \(1 \to 2 \to 4 \to 3 \to 5 \to 6\), que visita os mesmos vértices em uma ordem diferente.

## Dedução

A busca em largura descobre todos os vértices à distância \(d\) antes de qualquer vértice à distância \(d+1\), porque um vértice à distância \(d+1\) tem um vizinho à distância \(d\) que deve ser desenfileirado primeiro. A indução sobre \(d\) fornece os conjuntos de níveis, e os ponteiros para o pai formam uma árvore de caminhos mínimos em um grafo não ponderado.

O custo é \(O(V + E)\) em uma lista de adjacência. Cada vértice entra na fila uma vez, então a sobrecarga fora do laço interno é \(O(V)\). O laço interno percorre a lista de adjacência de cada vértice desenfileirado exatamente uma vez, e a soma de todos os comprimentos das listas é \(2E\) para um grafo não direcionado, então a varredura é \(O(E)\). Uma matriz de adjacência tornaria cada varredura \(O(V)\) e o total \(O(V^2)\), e é por isso que a representação faz parte da afirmação de custo.

### Erro comum

Marcar um vértice como visto quando ele é desenfileirado, em vez de quando é enfileirado, permite que o mesmo vértice entre na fila várias vezes a partir de vizinhos diferentes. A verificação de visitado pertence ao momento da inserção, e a diferença é visível em um grafo denso em que muitos vizinhos compartilham um mesmo alvo.

## Conceitos relacionados

Esta aula se baseia em Modelos de custo e notação assintótica, Vetores, laços e invariantes de laço, Busca em largura e Busca em profundidade e fornece a base para o algoritmo de Dijkstra e caminhos mínimos e as árvores geradoras mínimas de Kruskal e Prim.
