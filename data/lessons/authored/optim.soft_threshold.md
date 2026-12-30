# Limiarização suave

A limiarização suave encolhe um valor em direção a zero e zera valores pequenos. É o operador proximal do valor absoluto.

## A regra

Subtraia o limiar da magnitude, conserve o sinal e trunque em zero. Um valor dentro do limiar torna-se exatamente zero.

## O limiar

O limiar é a penalidade vezes o passo. Uma penalidade maior remove mais valores e deixa menos entradas não nulas.

## Dois lados

A regra é aplicada tanto a entradas positivas quanto negativas. Seu gráfico é plano perto de zero e desloca a diagonal fora da região plana.

Para verificar seu entendimento, aplique a regra, calcule um limiar e trate uma entrada negativa.

A limiarização suave é a aritmética que torna o lasso esparso.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva uma instância numérica de cada uma antes de prosseguir. Escreva o primeiro passo de cada instância antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se uma instância não se resolver, refaça-a com coeficientes menores e verifique o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência indica um sinal ou uma ordem de operações, não uma aproximação.
