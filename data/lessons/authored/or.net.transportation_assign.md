# Problemas de transporte e designação

Problemas de transporte movem mercadorias de fontes de oferta para destinos de demanda com custo mínimo, enquanto problemas de designação associam trabalhadores a tarefas com restrições um a um. Ambos são modelos especiais de fluxo em redes de custo mínimo com matrizes de restrições totalmente unimodulares, de modo que suas relaxações de programação linear têm soluções ótimas inteiras. Seus quadros e algoritmos especializados exploram a estrutura bipartida para evitar a sobrecarga do simplex genérico.

## Definição e notação

Um problema de transporte balanceado tem $m$ fontes de oferta com ofertas $s_i \ge 0$ e $n$ destinos com demandas $d_j \ge 0$ satisfazendo $\sum_i s_i = \sum_j d_j$. Os custos unitários de envio são $c_{ij}$. As variáveis de decisão $x_{ij} \ge 0$ fornecem a quantidade enviada da fonte $i$ ao destino $j$ e o modelo é
$$\min \sum_{i=1}^m \sum_{j=1}^n c_{ij} x_{ij} \quad \text{sujeito a} \quad \sum_j x_{ij} = s_i, \quad \sum_i x_{ij} = d_j.$$
Um problema de designação tem $n$ trabalhadores e $n$ tarefas com matriz de custos $C = (c_{ij})$ e variáveis binárias $x_{ij} \in \{0,1\}$ tais que cada trabalhador e cada tarefa é associado uma única vez. A relaxação de PL substitui $x_{ij} \in \{0,1\}$ por $x_{ij} \ge 0$ e permanece inteira.

## Hipóteses e dedução

O transporte balanceado pressupõe que a oferta total é igual à demanda total; quando um lado é maior, um destino fictício ou uma fonte fictícia com custo zero restaura o equilíbrio. Os custos não precisam ser não negativos, mas todas as ofertas e demandas devem ser não negativas. Uma solução básica viável não degenerada do quadro de transporte $m \times n$ tem exatamente $m + n - 1$ células básicas, uma a menos que o número total de equações de linhas e colunas, porque a soma de todas as equações de linhas é igual à soma de todas as equações de colunas, criando uma dependência linear.

O limite superior para as células básicas decorre do posto. A matriz de restrições tem $m+n$ linhas, mas a combinação linear de todos os uns das linhas de oferta é igual à combinação de todos os uns das linhas de destino, de modo que o posto é $m+n-1$. Uma solução básica anula todas as variáveis exceto $m+n-1$, desde que a base seja não singular. A degenerescência ocorre quando uma ou mais células básicas carregam valor zero, de modo que menos de $m+n-1$ entradas são positivas mesmo que a base tenha $m+n-1$ células.

A integralidade decorre da unimodularidade total da matriz de incidência bipartida: cada coluna de variável tem um $+1$ em uma linha de oferta e um $+1$ em uma linha de destino após uma troca de sinal, e a matriz é uma matriz de incidência de rede com uma linha removida. Ofertas e demandas inteiras produzem então vértices inteiros.

O modelo de designação admite o mesmo argumento e o teorema do casamento de Hall caracteriza quando existe um emparelhamento perfeito. O algoritmo húngaro mantém rótulos duais $u_i$ e $v_j$ com $u_i + v_j \le c_{ij}$ e constrói um grafo de igualdade até que um emparelhamento aumentante sature todos os trabalhadores.

## Algoritmo e exemplo resolvido

Para o transporte, o método de stepping-stone ou MODI começa com uma solução básica viável obtida pela regra do canto noroeste ou do custo mínimo, calcula os potenciais duais a partir das células básicas, avalia os custos reduzidos $c_{ij} - u_i - v_j$ nas células não básicas e pivota ao longo do único ciclo fechado de uma célula de custo reduzido negativo.

Exemplo resolvido. Um quadro de transporte balanceado tem $m = 3$ fontes e $n = 4$ destinos. Sua solução básica tem, portanto, $3 + 4 - 1 = 6$ células básicas. Se o quadro for não degenerado, todas as seis carregam fluxo estritamente positivo.

Para um modelo de designação que coloca $k = 4$ inspetores distintos em $n = 20$ locais distintos com no máximo um inspetor por local, o número de designações injetivas é
$$20 \times 19 \times 18 \times 17 = 116{,}280.$$
O primeiro inspetor tem 20 escolhas e o segundo tem 19. Continuando por quatro fatores, conta-se cada designação ordenada sem repetição.

## Contraexemplo

Uma designação gulosa que processa os trabalhadores em ordem e dá a cada um a tarefa restante mais barata pode falhar. Com dois trabalhadores e duas tarefas, seja a matriz de custos
$$C = \begin{pmatrix} 1 & 2 \\ 2 & 100 \end{pmatrix}.$$
O guloso dá ao trabalhador 1 a tarefa 1 com custo 1 e força o trabalhador 2 à tarefa 2 com custo 100, totalizando 101. A designação ótima dá ao trabalhador 1 a tarefa 2 com custo 2 e ao trabalhador 2 a tarefa 1 com custo 2, totalizando 4. O contraexemplo mostra que escolhas locais mais baratas não resolvem um problema de designação sem preços duais ou caminhos aumentantes.

Para o transporte, ignorar o equilíbrio e resolver diretamente um quadro desbalanceado quebra a contagem de posto $m+n-1$. Sem uma linha ou coluna fictícia, as equações de linhas e colunas são inconsistentes e não existe solução básica viável.

## Erros comuns

Um erro frequente é exigir $m+n$ células básicas porque há $m+n$ restrições. Uma restrição é redundante, de modo que uma base tem $m+n-1$ células. Um erro relacionado declara um quadro degenerado como inviável porque algumas células básicas são zero; células básicas com valor zero são legais e sinalizam degenerescência, não inviabilidade.

Em problemas de designação, os estudantes às vezes permitem que um trabalhador assuma duas tarefas ou esquecem de subtrair os mínimos completos de linhas e colunas no método húngaro. Também confundem o custo de um emparelhamento com a soma das arestas independentemente mais baratas, o que o contraexemplo dois por dois refuta.

## Conceitos relacionados

Transporte e designação são problemas de fluxo de custo mínimo inteiros em redes bipartidas. Eles conectam o fluxo de custo mínimo e a unimodularidade total à localização de instalações e ao roteamento de veículos, onde as decisões de designação reaparecem dentro de formulações de localização e roteamento com capacidade.
