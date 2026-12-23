# Colisões de hashing

O hashing mapeia chaves para baldes. As colisões são inevitáveis, e seu número é um problema de ocupação disfarçado.

## Colisões esperadas

Com \(m\) chaves e \(n\) baldes, o número esperado de pares em colisão é \(\binom{m}{2}/n\).

## Fator de carga

A razão \(m/n\) controla o comprimento médio dos baldes e, portanto, o custo de uma busca.

## Hashing universal

Uma família é universal quando todo par distinto colide com probabilidade no máximo \(1/n\), o que limita o número esperado de colisões.

Para verificar seu entendimento, conte os pares de chaves, divida as chaves pelos baldes e limite a colisão de um par.

O hashing é o problema de bolas em caixas com um modelo de custo.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo não se resolver, refaça-o com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência indica um sinal ou uma ordem de operações, não uma aproximação.
