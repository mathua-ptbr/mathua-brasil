# Matrizes de Gram

Uma matriz de Gram reúne todos os valores de kernel dois a dois em um conjunto de dados. Ela é quadrada e simétrica, e é positiva semidefinida para todo kernel válido.

## Tamanho e simetria

Para \(n\) pontos, a matriz tem \(n^2\) entradas. A simetria deixa \(n(n+1)/2\) entradas para armazenar.

## Positiva semidefinida

Todo autovalor de uma matriz de Gram é não negativo. Essa propriedade é exatamente o que o truque do kernel exige.

## Posto

O posto é no máximo o número de vetores de características distintos. Um kernel linear sobre \(n\) pontos em \(d\) dimensões tem posto no máximo \(d\).

Para verificar seu entendimento, conte as entradas, verifique os autovalores e limite o posto.

A matriz de Gram é o kernel visto como uma forma quadrática finita.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva uma instância numérica de cada uma antes de prosseguir. Escreva o primeiro passo de cada instância antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se uma instância não se resolver, refaça-a com números menores e verifique o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
