# Amostragem de Gibbs

A amostragem de Gibbs atualiza uma coordenada por vez a partir de sua distribuição condicional completa. Toda proposta é aceita, portanto nenhuma razão de aceitação é necessária.

## A varredura

Uma varredura substitui cada coordenada, por sua vez, por um sorteio de sua condicional dadas as demais. A distribuição estacionária da cadeia é a distribuição conjunta alvo.

## Relação com Metropolis

Um sorteio da condicional completa é um passo de Metropolis com probabilidade de aceitação igual a um. A amostragem de Gibbs é, portanto, um caso especial com uma proposta particular.

## Limitações

Uma forte dependência entre as coordenadas faz a cadeia se mover lentamente. A reparametrização ou o bloqueio restaura a mistura.

Para verificar seu entendimento, sorteie cada coordenada, defina a aceitação como um e identifique as coordenadas dependentes.

A amostragem de Gibbs é Metropolis em que a proposta é a condicional exata.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo se recusar a se estabilizar, refaça-o com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
