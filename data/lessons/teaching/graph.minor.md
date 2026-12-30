# Menores de grafos

**Menor:** Um grafo $H$ é um menor de $G$ quando $H$ pode ser obtido a partir de $G$ por meio da exclusão de vértices, exclusão de arestas e contração de arestas. A contração identifica as duas extremidades de uma aresta e remove o laço que ela cria.

## As três operações

Um menor é construído com apenas três movimentos: excluir um vértice, excluir uma aresta ou contrair uma aresta. Cada movimento só pode encolher o grafo, de modo que um menor de um menor é um menor, e a relação é uma ordem parcial a menos de isomorfismo. A subdivisão é a operação oposta e não é permitida: um grafo geralmente não é um menor de sua própria subdivisão, porque a contração pode desfazer uma subdivisão, mas a exclusão não pode criar os vértices que faltam.

## Resolvido: um menor $K_5$ a partir de um clique maior

O grafo completo $K_6$ contém $K_5$ como subgrafo: exclua um vértice e todas as arestas incidentes a ele, e restam cinco vértices mutuamente adjacentes. Excluir um vértice é uma operação de menor, logo $K_5$ é um menor de $K_6$. Na direção oposta, $K_5$ pode aparecer sem aparecer como subgrafo: qualquer grafo que contenha uma subdivisão de $K_5$ também tem $K_5$ como menor, porque contrair as arestas de cada caminho subdividido identifica suas extremidades. Os menores detectam a não planaridade que nenhum subgrafo pode testemunhar.

## Famílias fechadas sob menores

Uma classe de grafos é fechada sob menores quando todo menor de um membro é também um membro. Os grafos planares são fechados sob menores: excluir e contrair arestas dentro de um desenho planar não pode criar um cruzamento. O teorema de Robertson-Seymour afirma que toda classe fechada sob menores é caracterizada por um conjunto finito de menores proibidos, e é por isso que a planaridade tem os dois menores proibidos $K_5$ e $K_{3,3}$. A conjectura de Hadwiger relaciona o número cromático a menores de cliques: conjectura-se que um grafo com número cromático $k$ tem um menor $K_k$.
