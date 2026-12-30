# Teste de Gauss

O teste de Gauss lê o coeficiente de \(1/n\) na razão entre termos consecutivos. É uma forma sistemática de lidar com termos construídos a partir de funções gama e fatores racionais.

## A expansão de Gauss

Suponha que os termos sejam positivos e que a razão tenha a forma
\[
\frac{a_n}{a_{n+1}}=1+\frac{h}{n}+\frac{B(n)}{n^r},
\]
em que \(r>1\) e \(B(n)\) permanece limitada. Se \(h>1\), a série converge. Se \(h\le1\), ela diverge. O resto é pequeno o suficiente para que o único número \(h\) decida a questão.

O teste é um teste da razão refinado. Uma razão que tende a 1 lentamente demais para o teste da razão ainda é descrita pelo tamanho de sua primeira correção.

## Razões de funções gama

Para \(a_n=\Gamma(n+\alpha)/\Gamma(n+\beta)\),
\[
\frac{a_n}{a_{n+1}}=\frac{n+\beta}{n+\alpha}=1+\frac{\beta-\alpha}{n+\alpha}.
\]
Expandindo o denominador, obtém-se \(1+(\beta-\alpha)/n+O(1/n^2)\). Logo, \(h=\beta-\alpha\).

Não é necessário calcular as funções gama. Apenas seus parâmetros de deslocamento importam, e a diferença desses parâmetros é o coeficiente que o teste pede.

## Termos racionais

Uma expressão racional com grau do denominador maior que o grau do numerador também se encaixa na expansão. Para
\[
a_n=\frac{n+\alpha}{(n+1)^d},
\]
o numerador contribui com \(-1/n\) para o logaritmo da razão e o denominador contribui com \(d/n\). O coeficiente de \(1/n\) é, portanto, \(d-1\).

Essa família mostra por que o teste é enunciado com um resto geral. O resto é menor que \(1/n\), de modo que não pode alterar \(h\) mesmo quando a expressão racional tem vários fatores.
