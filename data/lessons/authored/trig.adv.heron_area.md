# Área a partir de três lados

## Uma área sem altura

A fórmula usual de área, \(\tfrac{1}{2} \cdot \text{base} \cdot \text{altura}\), precisa de uma altura, e
três lados não fornecem uma. Ainda assim, um triângulo é completamente determinado por seus três lados,
de modo que sua área deve ser recuperável apenas a partir deles.

A ponte entre os dois fatos é a lei dos cossenos. Ela transforma os lados em um ângulo, e o
ângulo transforma um dos lados em uma altura.

## O semiperímetro

A fórmula de Heron vai direto à resposta por meio do semiperímetro, \(s = (a+b+c)/2\), o
perímetro dividido pela metade. Então

\(A = \sqrt{s(s-a)(s-b)(s-c)}\).

Os três lados entram de forma simétrica, o que combina com a geometria: nenhum lado é a base e nenhum vértice
é especial. Para um triângulo 13-14-15, o semiperímetro é 21, e o produto dentro
da raiz é \(21 \cdot 8 \cdot 7 \cdot 6 = 7056\), cuja raiz quadrada é 84.

## De onde vem a fórmula

Cada fator \(s-a\) é o excesso do semiperímetro sobre um lado, e o produto dos quatro
fatores mede quanto espaço o triângulo tem. Quando um lado cresce até o comprimento dos outros dois
somados, o triângulo se achata, um fator vai a zero, e a área também.

Vale a pena ler a fórmula como uma distância entre um triângulo e um triângulo degenerado. Um triângulo que
não está nem perto de ser achatado tem um produto grande; um triângulo muito fino tem um produto próximo de zero.
