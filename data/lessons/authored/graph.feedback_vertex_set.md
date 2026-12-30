# Conjuntos mínimos de retroalimentação de vértices

## Quebrando todos os ciclos

Um conjunto de retroalimentação de vértices é um conjunto de vértices cuja remoção deixa uma floresta. Um conjunto mínimo de retroalimentação de vértices tem o menor tamanho possível. Todo ciclo deve perder pelo menos um vértice. Em uma união disjunta de ciclos, um vértice de cada ciclo é necessário e suficiente. Três ciclos disjuntos, portanto, precisam de três vértices.

## Testando um conjunto proposto

Remova todos os vértices do conjunto proposto e inspecione o grafo restante. Um ciclo que não contém nenhum dos vértices removidos ainda permanece. Conte esses ciclos em vez de adivinhar pelo tamanho do conjunto. Um conjunto grande ainda pode deixar passar um ciclo, enquanto um conjunto pequeno pode atingir todos os ciclos. A lista de arestas é a fonte confiável para esse teste.

## Contando a floresta restante

Um ciclo de comprimento L se torna um caminho com L - 2 arestas após a remoção de um vértice. Somar L - 2 sobre todos os ciclos dá o número de arestas na floresta resultante. Essa contagem é uma verificação útil de que a remoção realmente quebrou todos os ciclos. Uma floresta com n vértices tem no máximo n - 1 arestas, o que é outra verificação.
