# Deslocamento de distribuição

O deslocamento de distribuição é uma mudança entre a distribuição de treino e a distribuição de implantação. Um modelo que se ajusta à lei de treino pode falhar quando essa lei se desloca.

## Deslocamento de covariáveis

A distribuição condicional do rótulo dado a entrada permanece fixa enquanto a distribuição da entrada muda. A reponderação pela razão de densidades corrige isso.

## Deslocamento de rótulos

A probabilidade a priori das classes muda enquanto a distribuição condicional da entrada dada a classe permanece fixa. A correção ajusta as probabilidades a priori previstas.

## A medida

A distância de variação total limita o quanto a probabilidade de qualquer evento pode mudar. Uma distância igual a zero significa que as distribuições coincidem.

Para verificar seu entendimento, fixe a condicional, fixe as condicionais de classe e calcule a distância.

O deslocamento nomeia qual parte da distribuição conjunta se moveu.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo se recusar a se resolver, refaça-o com números menores e verifique o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
