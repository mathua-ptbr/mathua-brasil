# A Integral de Riemann

**Integral de Riemann:** o limite de somas da forma valor vezes comprimento do subintervalo à medida que a partição é refinada, definida quando as somas superior e inferior coincidem em um único número.

## Partições e somas

Uma partição divide um intervalo em finitamente muitos subintervalos. Em cada subintervalo escolhe-se um ponto amostral e multiplica-se o valor da função nesse ponto pelo comprimento do subintervalo; a soma desses produtos é uma soma de Riemann. A integral é o limite dessas somas à medida que a partição é refinada e o subintervalo mais longo tende a zero, desde que se chegue ao mesmo limite independentemente de como os pontos amostrais são escolhidos. A condição diz respeito a toda a família de somas, não a uma única sequência delas.

## Somas superior e inferior

A soma superior usa o supremo da função em cada subintervalo e a soma inferior usa o ínfimo, de modo que a soma inferior nunca excede a soma superior para a mesma partição. Refinar uma partição eleva as somas inferiores e abaixa as somas superiores, de modo que ambas as sequências se tornam mais justas. A função é integrável à Riemann exatamente quando as somas superior e inferior podem ser aproximadas arbitrariamente, o que acontece exatamente quando o conjunto de descontinuidades tem medida nula. Funções contínuas e funções monótonas passam ambas nesse teste.

## Resolvido: uma soma com extremos direitos

Para a função que reporta sua entrada, a soma com extremos direitos sobre subintervalos iguais soma os valores amostrais vezes o comprimento comum. A aritmética se reduz ao quadrado do comprimento do intervalo vezes a soma triangular dos primeiros n inteiros dividida por n, o que se reduz ao comprimento do intervalo ao quadrado vezes n mais um sobre dois n. À medida que n cresce, isso tende à metade do quadrado do comprimento do intervalo, que é a integral, e o erro é exatamente o comprimento do intervalo ao quadrado sobre dois n.
