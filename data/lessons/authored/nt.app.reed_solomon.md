# Correção de erros de Reed-Solomon

Os códigos de Reed-Solomon avaliam polinômios em muitos pontos. A redundância permite que o receptor corrija erros em vez de apenas detectá-los.

## O código

Uma mensagem de k símbolos torna-se um polinômio de grau menor que k. A palavra-código o avalia em n elementos distintos do corpo, portanto n não pode exceder o tamanho do corpo.

## A redundância

A diferença entre n e k é o número de símbolos de paridade. Mais redundância significa que mais erros podem ser corrigidos ou mais apagamentos podem ser recuperados.

## Correção de erros

Um código com n menos k símbolos de paridade corrige metade dessa quantidade de erros. O limite vem da necessidade de dois erros para mover uma palavra até outra palavra-código.

Para verificar seu entendimento, escolha o tamanho do corpo, subtraia a dimensão e divida a redundância pela metade.

A codificação de Reed-Solomon é interpolação com folga, e a folga é exatamente a distância entre palavras-código.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo não se resolver, refaça-o com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência indica um sinal ou uma ordem de operações, não uma aproximação.
