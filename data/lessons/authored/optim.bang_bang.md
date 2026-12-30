# Controle bang-bang

Quando o hamiltoniano é linear no controle, o mínimo pontual fica em um extremo, a menos que o coeficiente se anule. O controle ótimo então alterna entre os extremos, o que é o comportamento bang-bang.

## A função de comutação

O coeficiente do controle no hamiltoniano é a função de comutação. Seu sinal seleciona o limite inferior ou o superior, e seus zeros são os candidatos a instantes de comutação.

## Arcos singulares

Se a função de comutação se anula em um intervalo, o controle não é determinado pela condição de primeira ordem. Um arco singular exige a análise de derivadas de ordem superior da função de comutação, e pode ser ótimo ou não.

## Por que isso importa

Controles bang-bang são a regra em problemas de tempo ótimo e em sistemas com atuadores limitados. Eles também produzem chattering quando implementados em um atuador real, de modo que a solução teórica costuma ser suavizada antes do uso.

Para verificar sua compreensão, leia o coeficiente do controle, detecte um intervalo de anulação e resolva problemas de tempo ótimo.

O controle bang-bang é o que um hamiltoniano linear implica, e o arco singular é o caso em que a condição de primeira ordem se cala.
