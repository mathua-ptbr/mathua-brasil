# Momento

O momento acumula passos anteriores em uma velocidade, o que amortece a oscilação ao longo de um vale estreito e acelera ao longo dele.

## A recursão

A velocidade é o fator de decaimento vezes a velocidade antiga menos o passo vezes o gradiente, e o ponto se desloca pela velocidade. O fator de decaimento define por quanto tempo a memória dura.

## O passo efetivo

Ao longo de uma direção consistente, a velocidade se estabiliza no passo vezes o gradiente dividido por um menos o decaimento. Um decaimento próximo de um multiplica o passo por um fator grande.

## Oscilação

Ao longo de uma direção em que o gradiente alterna, os termos acumulados se cancelam. Esse cancelamento é o motivo pelo qual o momento tolera passos maiores.

Para verificar seu entendimento, atualize a velocidade, calcule o fator de estabilização e cancele os termos alternados.

O momento é uma média exponencial dos gradientes, usada como direção do passo.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo se recusar a se estabilizar, refaça-o com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência indica um sinal ou uma ordem de operações, não uma aproximação.
