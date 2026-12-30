# O número de filas

Um layout de filas coloca os vértices sobre uma reta e distribui as arestas em filas, de modo que duas arestas de uma mesma fila não se aninhem.

## A definição

Os vértices ficam sobre uma reta e cada aresta é atribuída a uma fila. Duas arestas na mesma fila não podem se aninhar, ou seja, suas extremidades não podem se alternar ao longo da reta. O número de filas é a menor quantidade de filas.

## Aninhamento versus cruzamento

Um mergulho em livro proíbe cruzamentos dentro de uma página, enquanto um layout de filas proíbe o aninhamento dentro de uma fila. Os dois parâmetros são duais, e um grafo pode ter número de páginas pequeno e número de filas grande, ou o contrário.

## Valores

Um caminho tem número de filas um, uma árvore tem número de filas um e um ciclo tem número de filas dois. O grafo completo \(K_n\) tem número de filas \(\lceil n/2\rceil\).

Para verificar sua compreensão, ordene os vértices, compare os dois padrões e faça o layout de um caminho.

As filas empilham as arestas em vez de desenhá-las em páginas, e o padrão proibido é o aninhamento, não o cruzamento.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo não se resolver, redesenhe-o com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência indica um sinal ou uma ordem de operações, não uma aproximação.
