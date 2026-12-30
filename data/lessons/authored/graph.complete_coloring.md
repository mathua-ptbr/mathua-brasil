# Coloração completa

Uma coloração completa é própria e todo par de classes de cores é ligado por uma aresta.

## A definição

Uma coloração própria é completa quando cada par de classes de cores tem pelo menos uma aresta entre elas. As colorações completas são as colorações contadas pelo número acromático.

## Exigência de arestas

Com \(k\) classes, a coloração precisa de pelo menos \(\binom{k}{2}\) arestas, uma para cada par. Um grafo com \(m\) arestas, portanto, satisfaz \(\binom{\psi(G)}{2}\le m\).

## Refinamento

Toda coloração pode ser refinada para uma completa, dividindo classes que não têm aresta entre si. O refinamento nunca diminui o número de cores, então uma coloração completa máxima também é uma coloração própria maximal.

Para verificar seu entendimento, colora de forma própria, conte os pares de classes e divida um par desconexo.

A completude é uma condição sobre pares de classes, e ela limita o número de cores pela contagem de arestas.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de seguir adiante. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo se recusar a se resolver, redesenhe-o com coeficientes menores e verifique o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
