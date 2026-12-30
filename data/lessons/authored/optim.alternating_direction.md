# O passo de direção alternada

O método de direção alternada divide uma variável em duas cópias e atualiza uma de cada vez. Cada atualização é um problema mais simples do que o problema conjunto.

## A variável dividida

A variável original é substituída por duas cópias ligadas por uma igualdade. O objetivo mantém uma cópia e a restrição mantém a outra.

## As duas atualizações

A primeira cópia minimiza o objetivo mais a penalidade, e a segunda impõe a restrição mais a penalidade. Alterná-las custa uma resolução cada.

## Critério de parada

O resíduo primal mede a discordância entre as cópias e o resíduo dual mede a variação no multiplicador. Ambos devem ser pequenos.

Para verificar seu entendimento, fixe a segunda cópia, fixe a primeira cópia e subtraia as cópias.

Cada subproblema costuma ter forma fechada. É por isso que o método escala mesmo quando o problema conjunto não escala.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva uma instância numérica de cada antes de prosseguir. Escreva o primeiro passo de cada instância antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se uma instância se recusa a convergir, refaça-a com coeficientes menores e verifique o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
