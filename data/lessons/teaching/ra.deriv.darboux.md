# Teorema de Darboux

**Teorema de Darboux:** uma derivada tem a propriedade do valor intermediário mesmo que não precise ser contínua, de modo que ela não pode saltar de um valor para outro.

## Derivadas não podem saltar

O teorema de Darboux diz que, se uma função é diferenciável, então sua derivada assume todo valor entre quaisquer dois de seus valores. A derivada não precisa ser contínua, mas a propriedade do valor intermediário sobrevive: diferentemente de uma função geral, uma derivada não pode ter uma descontinuidade de salto. A propriedade que a continuidade implica, a de assumir valores intermediários, é, portanto, estritamente mais fraca que a continuidade, e a derivada é o exemplo padrão que as separa. O teorema de Darboux é a razão pela qual a derivada nunca é descontínua no sentido de saltos em degraus.

## Ideia da demonstração

A demonstração fixa dois pontos e um valor entre os dois valores da derivada, e então estuda uma função auxiliar que subtrai a função linear com esse coeficiente angular. A função auxiliar tem derivada igual ao valor desejado exatamente onde a derivada original é igual ao valor-alvo, de modo que basta mostrar que a função auxiliar tem um ponto crítico. Como a derivada da função auxiliar tem um sinal em cada extremidade, a função auxiliar não pode ser monótona ao longo do intervalo, e uma função diferenciável que não é monótona tem um ponto crítico no interior, que é o ponto desejado.

## O exemplo da oscilação

A função igual ao quadrado da entrada multiplicado pelo seno de um sobre a entrada, com valor zero em zero, é diferenciável em zero e sua derivada oscila sem limite quando a entrada tende a zero. A derivada é, portanto, descontínua em zero, o que seria proibido pela continuidade, mas é permitido pelo teorema de Darboux porque as oscilações não saltam: entre quaisquer dois valores a derivada assume todos os valores intermediários. O exemplo é a testemunha precisa de que a propriedade do valor intermediário não implica continuidade.
