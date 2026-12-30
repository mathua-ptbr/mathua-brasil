# Ordenação Topológica

**Ordem topológica:** Uma ordem topológica de um grafo direcionado é uma ordenação linear de seus vértices tal que toda aresta aponta de um vértice anterior para um posterior. Tal ordem existe exatamente quando o grafo é um DAG.

## Ordenando um DAG

Um ciclo direcionado não tem primeiro vértice, pois todo vértice do ciclo tem um antecessor no ciclo, de modo que um dígrafo cíclico não pode ser ordenado. Reciprocamente, todo dígrafo acíclico tem uma fonte, um vértice de grau de entrada zero, e removê-la deixa um dígrafo acíclico, logo uma ordem topológica existe por indução. As ordens topológicas são a versão formal de uma ordem de dependência, como a ordem na qual um sistema de compilação deve compilar arquivos.

## Resolvido: algoritmo de Kahn

O algoritmo de Kahn torna a indução construtiva. Comece com o conjunto de vértices de grau de entrada zero e produza um deles, depois remova-o e suas arestas de saída, atualizando os graus de entrada de seus vizinhos. Qualquer vizinho cujo grau de entrada caia a zero entra no conjunto de prontos, e o processo se repete até que o grafo esteja vazio. Se restarem vértices mas nenhum tiver grau de entrada zero, esses vértices contêm um ciclo direcionado, o que certifica que nenhuma ordem topológica existe. O algoritmo executa em tempo linear no número de vértices e arestas.

## Unicidade e escolha

Uma ordem topológica não é única em geral, e qualquer membro do conjunto de prontos pode ser tomado em seguida, razão pela qual execuções diferentes do algoritmo de Kahn podem produzir ordens válidas diferentes. A ordem é única exatamente quando o DAG tem um caminho direcionado hamiltoniano, de modo que, a cada passo, exatamente um vértice tem grau de entrada zero. Em uma aplicação, essa liberdade é útil: um escalonador pode desempatar por prioridade sem nunca violar as arestas de dependência.
