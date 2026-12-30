# Teorema de Dirac

O teorema de Dirac transforma uma condição de grau mínimo em um ciclo hamiltoniano. Metade dos vértices é suficiente, e a cota é justa.

## O limiar

Se um grafo com \(n\ge 3\) vértices tem grau mínimo pelo menos \(n/2\), então ele possui um ciclo hamiltoniano. A forma com teto \(\lceil n/2\rceil\) é o enunciado inteiro útil.

## A contagem de arestas

O grau mínimo \(\lceil n/2\rceil\) força pelo menos \(n\lceil n/2\rceil/2\) arestas. Para \(n\) par, isso é \(n^2/4\), a mesma ordem da cota de Turán para triângulos.

## Justeza

Dois cliques disjuntos de tamanho \(n/2\) têm grau mínimo \(n/2-1\) e nenhum ciclo hamiltoniano. A cota de Dirac não pode ser reduzida, e um grafo completo a satisfaz com folga.

Para verificar sua compreensão, indique o grau mínimo, multiplique o grau pela ordem e construa o exemplo dos dois cliques.

Um grafo suficientemente denso não pode evitar um ciclo que passa por todos os vértices, e dois cliques mostram que essa densidade é necessária.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva uma instância numérica de cada uma antes de prosseguir. Escreva o primeiro passo de cada instância antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se uma instância não se resolver, redesenhe-a com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência indica um sinal ou uma ordem de operações, não uma aproximação.
