# O Método da Secante

**Método da secante:** substitui a derivada no passo de Newton pelo coeficiente angular da reta secante que passa pelas duas estimativas mais recentes, de modo que nenhuma derivada é necessária.

## Um Newton sem derivada

Newton precisa da derivada, que pode ser cara ou indisponível. O método da secante a estima pelo coeficiente angular da reta que passa pelos dois pontos anteriores. A atualização é a mesma de Newton com esse coeficiente angular estimado, de modo que mantém a maior parte da velocidade usando apenas valores da função. Ele precisa de duas estimativas iniciais em vez de uma.

## Resolvido: um passo da secante

Para a função cujo quadrado é c, duas estimativas fornecem dois valores da função, e o coeficiente angular da secante substitui a derivada verdadeira. Com c igual a dois e estimativas de um e dois, o próximo ponto é aproximadamente um e um terço, já muito mais próximo da raiz do que qualquer uma das estimativas. O método troca o coeficiente angular exato por uma aproximação que melhora à medida que os pontos convergem.

## Ordem e robustez

O método da secante converge com ordem de aproximadamente um e seis décimos, mais rápido que a bissecção e mais lento que Newton, sem nunca precisar de uma derivada. Ele não mantém um intervalo que contenha a raiz, de modo que pode se desviar ou divergir quando as estimativas são ruins. Uma vez que esteja próximo de uma raiz simples, é confiável e barato, razão pela qual é um recurso alternativo comum.
