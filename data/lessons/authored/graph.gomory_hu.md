# Árvores de Gomory-Hu

Uma árvore de Gomory-Hu comprime todos os cortes mínimos entre pares de vértices de um grafo não direcionado em uma única árvore ponderada.

## A árvore

Uma árvore de Gomory-Hu tem os mesmos vértices do grafo e \(n-1\) arestas ponderadas. O corte mínimo entre quaisquer dois vértices é igual ao menor peso de aresta no caminho da árvore que os une.

## Custo de construção

Construir a árvore exige \(n-1\) cálculos de fluxo máximo, um para cada aresta adicionada à árvore. Cada cálculo divide uma componente atual, de modo que o total é polinomial e independente do número de pares de vértices.

## Cortes na árvore

Remover uma aresta da árvore divide os vértices nos dois lados do corte mínimo correspondente. As \(n-1\) arestas da árvore codificam, portanto, \(n-1\) cortes distintos que respondem a todas as \(\binom{n}{2}\) consultas entre pares.

Para verificar seu entendimento, conte as arestas da árvore, conte os cálculos de fluxo e remova uma aresta da árvore.

Uma única árvore ponderada responde a toda pergunta de corte mínimo entre pares no grafo original.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas é o método que o próximo conceito pressupõe. Se um exemplo não se resolver, redesenhe-o com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência indica um sinal ou uma ordem de operações, não uma aproximação.
