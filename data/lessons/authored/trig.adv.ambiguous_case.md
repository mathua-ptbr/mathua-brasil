# O caso ambíguo

## Por que lado-lado-ângulo não é suficiente

Dois lados e um ângulo determinam um triângulo quando o ângulo está entre os lados. Quando não está, os
mesmos três números podem descrever dois triângulos diferentes, e isso não é uma falha da aritmética:
o seno de um ângulo e o seno do seu suplemento são iguais, então um ângulo obtido a partir de um seno tem
dois candidatos.

Um terno lado-lado-ângulo é, portanto, genuinamente aberto.

## A altura decide

O par formado pelo ângulo não compreendido \(A\) e o lado \(b\) oposto ao outro ângulo fixa uma altura.
Traçando uma perpendicular a partir da extremidade de \(b\) obtém-se \(h = b\sin A\), e o lado restante
\(a\), que é oposto a \(A\), tem de ir do terceiro vértice até a reta dessa perpendicular.

Comparar \(a\) com \(h\) e com \(b\) é todo o teste. Um lado menor que a altura nunca
alcança a semirreta oposta. Um lado entre a altura e \(b\) a alcança duas vezes, uma de cada lado da
perpendicular, e esses são os dois triângulos. Um lado pelo menos tão longo quanto \(b\) a alcança
uma vez, porque o único ângulo candidato restante é o agudo.

## Contando os triângulos

Um lado exatamente igual à altura é o limite: ele encontra a semirreta uma vez, em um ângulo reto, então
dá um triângulo. Esse caso é fácil de deixar passar, porque é o único valor em que as duas
possibilidades se fundem em vez de desaparecerem.

Vale a pena fazer o teste antes de calcular qualquer ângulo, já que a resposta a uma pergunta de
lado-lado-ângulo às vezes é apenas essa contagem.
