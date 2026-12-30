# Teorema de Taylor

**Teorema de Taylor:** uma função suficientemente diferenciável é igual ao seu polinômio de Taylor mais um resto, de modo que o polinômio aproxima a função com um erro quantificado.

## O polinômio e o resto

O teorema de Taylor escreve uma função como seu polinômio de Taylor de grau n em um ponto mais um resto. O polinômio coincide com o valor e as primeiras n derivadas no ponto, de modo que se ajusta à função ali. O resto mede o erro longe do ponto, e a forma de Lagrange do resto é a próxima derivada calculada em algum ponto intermediário, dividida pelo fatorial de n mais um, multiplicada pela distância elevada a n mais um. O teorema é, portanto, uma identidade exata, e não apenas uma expansão.

## A série de Taylor e sua convergência

Quando o resto tende a zero à medida que o grau cresce, os polinômios de Taylor convergem para a função e a série de Taylor é válida. Para a exponencial, o seno e o cosseno o resto tende a zero em toda parte, de modo que as séries representam as funções em toda a reta. Para outras funções o resto pode não tender a zero, e então a série de Taylor converge para algo diferente da função, ou deixa de convergir longe do ponto. A convergência da série deve sempre ser justificada pelo resto.

## Resolvido: um coeficiente

O coeficiente da n-ésima potência na série de Taylor de uma função em um ponto é a n-ésima derivada ali dividida por n fatorial. Para a exponencial com um fator de escala, a n-ésima derivada em zero é a escala elevada a n, de modo que o coeficiente do cubo é o cubo da escala dividido por seis. Ler um coeficiente é, portanto, uma questão de calcular uma única derivada e dividir por um fatorial, que é exatamente o que a definição do polinômio de Taylor prescreve.
