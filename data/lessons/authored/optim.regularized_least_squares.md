# Mínimos quadrados regularizados

Um regularizador adiciona uma penalidade sobre os coeficientes a um objetivo de mínimos quadrados. A penalidade troca ajuste por tamanho.

## A penalidade

Uma penalidade quadrática adiciona um múltiplo positivo da norma ao quadrado dos coeficientes. O objetivo permanece suave e a solução é um sistema linear com uma diagonal deslocada.

## O efeito

A penalidade encolhe os coeficientes em direção a zero. Uma penalidade maior dá uma norma menor e um resíduo maior nos dados de treino.

## Escolhendo a penalidade

A penalidade é escolhida por validação cruzada ou por uma divisão de validação. Muito pequena causa sobreajuste e muito grande causa subajuste.

Para verificar seu entendimento, escreva o objetivo penalizado, compare duas penalidades e tente uma grade.

Um regularizador é uma priori escrita como penalidade, e a força da penalidade é a decisão.

Cada seção acima fornece o raciocínio para uma família de práticas, então resolva uma instância numérica de cada uma antes de seguir adiante. Escreva o primeiro passo de cada instância antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se uma instância se recusa a se resolver, refaça-a com coeficientes menores e verifique o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
