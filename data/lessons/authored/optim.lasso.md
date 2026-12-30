# O lasso

O lasso usa uma penalidade de valor absoluto em vez de uma quadrática. A penalidade leva alguns coeficientes exatamente a zero.

## O objetivo

O objetivo é o resíduo quadrático mais um múltiplo positivo da soma dos valores absolutos dos coeficientes. O valor absoluto não é diferenciável em zero, e é daí que vem a esparsidade.

## Esparsidade

A solução zera coeficientes quando os dados não os justificam. O número de coeficientes não nulos não é fixado de antemão, de modo que o método seleciona variáveis.

## Uma forma fechada

Em uma dimensão, a solução é um limiar suave (soft threshold) da estimativa sem penalização. Valores dentro do limiar tornam-se zero.

Para verificar seu entendimento, calcule a penalidade, conte os não nulos e aplique um limiar suave.

O lasso é mínimos quadrados com uma penalidade que pode se dar ao luxo de descartar variáveis.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo se recusar a se resolver, redesenhe-o com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
