# Soluções fracas de problemas elípticos

Uma solução fraca satisfaz a equação após multiplicação por uma função teste e integração por partes.

## A formulação fraca

Para \(-\Delta u=f\) com valores de fronteira nulos, a forma fraca exige que a integral de \(\nabla u\cdot\nabla v\) seja igual à integral de \(fv\), para toda função teste \(v\) que se anula na fronteira.

As derivadas recaem sobre a função teste, de modo que menos regularidade é necessária. Toda solução clássica satisfaz a identidade, então no intervalo unitário com \(f=1\) a solução \(x(1-x)/2\) também a satisfaz.

No ponto médio, essa solução é igual a 0,125.

## Existência por Lax-Milgram

A forma é limitada e coerciva no espaço de Sobolev com valores de fronteira nulos.

A coercividade decorre da desigualdade de Poincaré, que limita a função pelo seu gradiente. Lax-Milgram então fornece uma solução única para cada \(f\), como uma minimização abstrata de energia.

Para o intervalo unitário, a energia de \(x(1-x)/2\) é a integral de \((1/2-x)^{2}\), que é \(1/12\).

## Um exemplo unidimensional

Tome \(-u''=1\) no intervalo de 0 a 1 com extremidades nulas, cuja solução é \(x(1-x)/2\).

Verifique a forma fraca com \(v=x(1-x)\). A integral de \(u'v'\) é a integral de \((1/2-x)(1-2x)\), que é \(1/6\).

A integral de \(fv\) também é \(1/6\), então os dois lados coincidem.
