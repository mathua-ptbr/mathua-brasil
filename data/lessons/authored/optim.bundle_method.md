# Métodos de feixes

Um método de feixes mantém uma coleção de subgradientes e constrói um modelo de planos de corte. Uma região de confiança mantém o modelo honesto.

## O modelo de corte

Cada ponto avaliado contribui com uma peça linear abaixo da função. O máximo dessas peças é uma cota inferior que melhora à medida que o feixe cresce.

## A região de confiança

O modelo só é confiável perto do ponto atual. Um raio limita o passo, e a razão entre o decréscimo real e o previsto o atualiza.

## O mestre

O mestre minimiza o modelo sobre a região de confiança. Sua solução propõe o próximo ponto de avaliação.

Para verificar seu entendimento, calcule o valor de cada peça linear, conte os subgradientes armazenados e minimize o modelo com o raio.

O método de feixes é um método de planos de corte com um termo de estabilidade. O termo evita os passos exagerados que um plano de corte puro pode dar.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva uma instância numérica de cada uma antes de prosseguir. Escreva o primeiro passo de cada instância antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se uma instância se recusar a se resolver, refaça-a com coeficientes menores e verifique o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência indica um sinal ou uma ordem de operações, não uma aproximação.
