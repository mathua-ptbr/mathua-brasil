# Árvores geradoras mínimas

Objetivo: provar as propriedades do corte e do ciclo, executar os algoritmos de Kruskal e Prim e usar um argumento de troca para mostrar que uma aresta localmente segura pertence a alguma árvore geradora mínima. Este conceito encerra a sequência combinando escolha gulosa, união e busca (Union-Find) e travessia de grafos.

## Cortes e a escolha gulosa

Um corte particiona os vértices em dois conjuntos não vazios. Uma aresta cruza o corte quando suas extremidades estão em lados diferentes. A propriedade do corte diz que uma aresta de peso mínimo que cruza um corte é segura: existe uma árvore geradora mínima que a contém. A prova é um argumento de troca. Tome uma árvore geradora mínima que não contém a aresta, adicione a aresta formando um ciclo e remova outra aresta desse ciclo que cruza o mesmo corte. O resultado ainda é uma árvore geradora e seu peso total não aumenta, logo existe uma árvore geradora mínima que contém a aresta escolhida.

## Kruskal e Prim

Kruskal ordena todas as arestas por peso e adiciona uma aresta quando suas extremidades estão em componentes diferentes, usando união e busca (Union-Find) para testar essa condição. Ele examina as arestas em ordem crescente e para quando a árvore tem \(V-1\) arestas. Prim cresce uma única árvore a partir de um vértice inicial e adiciona repetidamente a aresta mais leve que sai da árvore, usando uma fila de prioridades. Ambos são gulosos; diferem em se a fronteira é um conjunto de arestas ou um conjunto de vértices. Em um grafo conexo, toda árvore geradora tem exatamente \(V-1\) arestas.

## O argumento de troca

A propriedade do ciclo é o enunciado dual: a aresta mais pesada de um ciclo não é necessária a nenhuma árvore geradora mínima, desde que os pesos sejam distintos. Juntas, as duas propriedades justificam toda escolha gulosa e explicam por que os algoritmos podem se comprometer com uma aresta sem olhar adiante. Se houver empates de peso, podem existir várias árvores geradoras mínimas e "a" árvore não é única, mas o peso total é. O argumento de correção é sobre o peso, não sobre uma árvore em particular.

O estudante deve ser capaz de identificar uma aresta segura, traçar a ordem de arestas de Kruskal, calcular um peso total e apresentar o argumento de troca que justifica a escolha gulosa.

## Definição

Uma árvore geradora mínima de um grafo ponderado conexo é uma árvore geradora cujo peso total das arestas é o menor possível. Para um corte, o conjunto de arestas com uma extremidade em cada lado, a propriedade do corte afirma que uma aresta de peso mínimo que cruza o corte pertence a alguma árvore geradora mínima.

## Exemplo resolvido

Tome quatro vértices \(A, B, C, D\) com arestas \(AB = 1\), \(BC = 2\), \(CD = 3\), \(AC = 4\) e \(BD = 5\). Kruskal ordena as arestas e adiciona cada uma que não fecha um ciclo: \(AB\) une \(A\) e \(B\), \(BC\) une \(C\) a essa componente, \(CD\) une \(D\). A próxima aresta \(AC\) fecharia o ciclo \(A-B-C-A\) e é rejeitada, e \(BD\) fecharia \(B-C-D-B\) e é rejeitada. A árvore tem peso \(1 + 2 + 3 = 6\) e três arestas, o que está correto para quatro vértices.

## Dedução

A propriedade do corte é provada por um argumento de troca. Seja \(e = \{u, v\}\) uma aresta de peso mínimo que cruza um corte \((S, V \setminus S)\), e seja \(T\) uma árvore geradora mínima que não contém \(e\). Adicionar \(e\) a \(T\) cria exatamente um ciclo, e esse ciclo cruza o corte um número par de vezes, logo contém outra aresta de cruzamento \(e'\). A árvore \(T' = T - e' + e\) é geradora, e seu peso é no máximo o de \(T\) porque \(e\) é mínima no corte. Como \(T\) era mínima, \(T'\) também é mínima e contém \(e\).

Kruskal aplica a propriedade ao corte entre os vértices já unidos e o restante. Prim aplica-a ao corte entre a árvore em crescimento e os vértices ainda não tocados. Ambos estão corretos pelo mesmo motivo, e nenhum precisa comparar árvores diretamente.

### Erro comum

O argumento de troca exige que \(e'\) exista no ciclo e cruze o mesmo corte. Se o corte for escolhido depois da árvore, ou se \(e\) for apenas uma aresta leve em algum lugar do grafo, a troca pode aumentar o peso, e a escolha gulosa deixa de ser justificada.

## Conceitos relacionados

Esta aula se apoia em União e busca com ranking e compressão de caminhos, Travessia em largura e em profundidade, Árvores geradoras mínimas e Heaps, heapsort e filas de prioridades e os aplica às árvores geradoras mínimas de Kruskal e Prim.
