# O lema de mistura de expanders

O lema de mistura de expanders diz que um pequeno segundo autovalor força todo par de conjuntos de vértices a se encontrar em um número de arestas próximo do esperado.

## A estimativa

Para um grafo \(d\)-regular com segundo autovalor da matriz de adjacência \(\lambda\), quaisquer dois conjuntos \(S,T\) satisfazem \(\left|e(S,T)-\frac{d|S||T|}{n}\right|\le\lambda\sqrt{|S||T|}\). O primeiro termo é a contagem de arestas que um grafo \(d\)-regular aleatório forneceria.

## Consequências

Quando \(\lambda\) é muito menor que \(d\), o grafo se comporta como um grafo aleatório quanto à contagem de arestas. Todo conjunto de tamanho razoável tem muitos vizinhos, de modo que o grafo expande.

## Os parâmetros

O número esperado de arestas entre \(S\) e \(T\) é \(d|S||T|/n\). O desvio é controlado por \(\lambda\), que é no máximo \(d\) e é zero apenas para uma união de grafos completos.

Para verificar seu entendimento, calcule as arestas esperadas, tome conjuntos grandes e divida pela ordem.

Uma lacuna espectral se transforma em uma afirmação uniforme sobre quão uniformemente as arestas se distribuem entre os conjuntos.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo se recusar a se resolver, refaça-o com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
