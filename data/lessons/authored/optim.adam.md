# Adam

O Adam combina o momento com uma estimativa do segundo momento por coordenada e correção de viés.

## As duas médias

O primeiro momento calcula a média dos gradientes e o segundo calcula a média dos seus quadrados. Ambos usam pesos exponenciais, de modo que os valores recentes dominam.

## Correção de viés

Ambas as médias começam em zero, o que as enviesa para baixo. Dividir por um menos o decaimento elevado ao número de passos remove o viés nos primeiros passos.

## A atualização

O passo é o passo base multiplicado pelo primeiro momento corrigido dividido pela raiz quadrada do segundo momento corrigido. A razão é livre da escala do gradiente.

Para verificar seu entendimento, atualize um momento, calcule a correção e forme a razão.

O Adam é o momento com um normalizador, e o normalizador é o que permite que um único tamanho de passo funcione em todas as coordenadas.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo se recusar a se resolver, refaça-o com coeficientes menores e verifique o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
