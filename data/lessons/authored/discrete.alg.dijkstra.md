# Algoritmo de Dijkstra

O algoritmo de Dijkstra faz crescer um conjunto de vértices fixados, sempre fixando o vértice não fixado com a menor distância provisória. Pesos de aresta não negativos são o que torna a escolha gulosa segura.

## Relaxamento

Fixar um vértice relaxa cada aresta que sai dele: se a distância provisória mais o peso da aresta for menor, a distância do vizinho é substituída.

## A fila de prioridade

Um heap mínimo devolve o vértice não fixado mais próximo em tempo logarítmico. Com um heap binário, o algoritmo inteiro custa \(O((V+E)\log V)\).

## Por que os pesos devem ser não negativos

Uma aresta negativa poderia tornar um caminho posterior mais curto do que uma distância já fixada, o que quebraria o invariante guloso de que as distâncias fixadas são definitivas.

Para verificar sua compreensão, fixe o vértice mais próximo, extraia o mínimo e encontre a aresta que falha.

O Dijkstra é um algoritmo guloso com uma obrigação de prova: cada distância fixada é a verdadeira distância mais curta porque nenhuma aresta não negativa pode melhorá-la depois.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de seguir adiante. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo se recusar a fixar, redesenhe-o com coeficientes menores e verifique o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem das operações, não uma aproximação.
