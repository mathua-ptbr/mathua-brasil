# Gradientes de mini-lote

A média de um mini-lote reduz a variância do gradiente pelo tamanho do lote, ao mesmo tempo que multiplica o custo pelo mesmo fator.

## A média

O gradiente de lote é a média dos gradientes por amostra. Sua esperança permanece inalterada e sua variância cai como um sobre o tamanho do lote.

## O custo

Um passo de lote custa o tamanho do lote vezes um passo de amostra. A troca é entre variância e aritmética, e o melhor tamanho de lote depende do hardware.

## Escolhendo um lote

A partir de certo ponto, dobrar o lote deixa de reduzir pela metade o tempo de relógio, porque a computação deixa de ser o gargalo. Esse ponto é o limite prático.

Para verificar seu entendimento, calcule a média de dois gradientes, conte a aritmética e meça o ganho de velocidade.

Um mini-lote é redução de variância paga com aritmética.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo se recusar a se resolver, refaça-o com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
