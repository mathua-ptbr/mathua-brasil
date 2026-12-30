# Separadores planares

Todo grafo planar tem um pequeno conjunto de vértices cuja remoção o divide em duas partes de tamanho comparável.

## O teorema do separador

Um grafo planar com \(n\) vértices tem um separador de no máximo \(2\sqrt{2n}\) vértices cuja remoção deixa componentes de no máximo \(2n/3\) vértices cada. O limite é o teorema de Lipton-Tarjan.

## Consequências

O teorema do separador fornece algoritmos de divisão e conquista para grafos planares com custo \(O(\sqrt n)\) por nível. Também implica que grafos planares têm largura de árvore \(O(\sqrt n)\).

## Grades

A grade quadrada tem um separador de tamanho aproximadamente \(\sqrt n\), então a ordem da raiz quadrada é justa. Um caminho longo tem um separador de tamanho um, o que mostra que o limite nem sempre é atingido.

Para verificar seu entendimento, indique o tamanho do separador, divida e recorra e separe uma grade.

A planaridade limita o quanto um grafo pode resistir a ser cortado ao meio.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva uma instância numérica de cada uma antes de prosseguir. Escreva o primeiro passo de cada instância antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se uma instância não se resolver, redesenhe-a com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
