# Gradiente proximal

O gradiente proximal dá um passo de gradiente na parte suave e aplica o operador proximal da parte não suave.

## A iteração

O passo primeiro avança ao longo do negativo do gradiente do termo suave. O operador proximal então trata a penalidade.

## O tamanho do passo

Um passo menor que o inverso da constante de Lipschitz garante decrescimento. Um passo maior pode divergir mesmo quando a parte proximal é exata.

## Convergência

Com um passo adequado, o objetivo decresce a cada iteração e as iteradas convergem para um minimizador. A taxa depende da convexidade forte da parte suave.

Para verificar seu entendimento, dê o passo de gradiente, limite o passo e confira o decrescimento.

O gradiente proximal é a descida do gradiente que deixa o mundo diferenciável apenas uma vez por passo.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo se recusar a se estabilizar, refaça-o com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência indica um sinal ou uma ordem de operações, não uma aproximação.
