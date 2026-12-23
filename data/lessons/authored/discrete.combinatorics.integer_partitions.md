# Partições de inteiros

## A ordem não importa

Uma partição de \(n\) é uma forma de escrevê-lo como uma soma de números inteiros positivos em que a ordem é ignorada, então \(1+2\) e \(2+1\) são a mesma partição de 3. Os números de partições começam com \(1, 2, 3, 5, 7, 11, 15, 22, 30, 42\) para \(n = 1\) até 10.

A diferença em relação a uma composição é apenas a ordenação, e é grande: 5 tem 7 partições e 16 composições.

## Não há forma fechada

Diferentemente das composições, não existe uma fórmula elementar, e os valores são tabelados ou gerados por uma recorrência sobre os números pentagonais. Há uma fórmula assintótica em vez de uma igualdade, então o conteúdo prático é que as partições são genuinamente mais difíceis de contar do que as composições.

## Contagem pela maior parte

Muitas questões sobre partições são respondidas reescrevendo-as em termos de uma maior parte fixa. O número de partições de \(n\) em no máximo \(k\) partes é igual ao número em partes de tamanho no máximo \(k\), porque o diagrama de uma pode ser transposto no da outra -- uma bijeção, e não uma coincidência.
