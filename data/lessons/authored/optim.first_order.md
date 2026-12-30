# Otimalidade de primeira ordem

Em um mínimo local interior de uma função diferenciável, o gradiente é zero. A condição é necessária, não suficiente, portanto produz candidatos em vez de respostas. Em várias variáveis, é um sistema de equações, uma por derivada parcial, e resolver esse sistema é o método de primeira ordem em sua forma mais pura.

## Testando um ponto estacionário

Calcule cada derivada parcial no ponto e verifique que todas são zero, dentro da tolerância indicada pelo problema. Uma componente não nula significa que o ponto não é estacionário, e o negativo dessa componente é uma direção de descida. O teste é local e barato, e não diz nada sobre se o ponto é um mínimo, um máximo ou uma sela.

## Resolvendo a condição do gradiente

Para um objetivo quadrático, o gradiente é um sistema linear, então o ponto estacionário é encontrado resolvendo-o. Para um objetivo separável, as equações se desacoplam em uma equação por variável. Para um objetivo suave geral, o sistema é não linear e é resolvido iterativamente. Escrever o sistema explicitamente é o que permite uma verificação por substituição depois.

## Usando uma direção de descida

Uma direção é uma direção de descida em um ponto quando seu produto interno com o gradiente é negativo. O negativo do gradiente é sempre uma, e também o é qualquer direção dentro de noventa graus dele. Um passo ao longo de uma direção de descida diminui o objetivo para um passo suficientemente pequeno, o que é o fato no qual toda busca linear se apoia. Uma direção com produto interno nulo é ortogonal ao gradiente e exige um argumento de segunda ordem.

A condição de primeira ordem é o ponto de entrada para todo método suave. Ela identifica candidatos, fornece a direção de descida e é a condição que os algoritmos monitoram quando param.
