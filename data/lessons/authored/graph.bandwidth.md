# Largura de banda de um grafo

A largura de banda é a menor extensão de qualquer aresta sob um arranjo linear dos vértices.

## A definição

A largura de banda é o mínimo, sobre todas as ordenações dos vértices, da maior diferença entre as posições dos extremos de uma aresta. De forma equivalente, toda janela de \(b+1\) posições consecutivas é um separador de vértices do grafo.

## Valores

Um caminho tem largura de banda um, um ciclo tem largura de banda dois e o grafo completo \(K_n\) tem largura de banda \(n-1\). Uma estrela com \(n\) folhas tem largura de banda \(\lceil n/2\rceil\).

## Relação com a largura de caminho

A largura de banda é pelo menos a largura de caminho e no máximo uma constante vezes ela. Ambas medem o quão próximo o grafo está de um caminho, mas a largura de banda fixa a ordem dos vértices de forma mais rígida.

Para verificar sua compreensão, ordene os vértices, disponha um caminho e compare os dois parâmetros.

A largura de banda mede a aresta mais longa no melhor arranjo linear, e esse único número controla muitos custos de arranjo.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo não se resolver, redesenhe-o com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência indica um sinal ou uma ordem de operações, não uma aproximação.
