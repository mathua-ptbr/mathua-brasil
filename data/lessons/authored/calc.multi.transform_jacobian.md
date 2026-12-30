# O jacobiano de uma mudança de variáveis linear

## O determinante

Uma mudança de variáveis linear \(x = au + bv\), \(y = cu + dv\) tem uma matriz de derivadas parciais constante, e seu determinante

\[\frac{\partial(x,y)}{\partial(u,v)} = ad - bc\]

é o fator pelo qual a transformação multiplica cada área. Para \(x = 2u + 3v\), \(y = u + 4v\), o determinante é \(8 - 3 = 5\).

## Escala de área

Um quadrado unitário no plano \((u,v)\) é levado a um paralelogramo cuja área é o valor absoluto do determinante. É por isso que uma integral muda exatamente por esse fator: \(dx\,dy = \left|ad - bc\right| du\,dv\).

Um determinante nulo colapsa o plano sobre uma reta, e a mudança de variáveis deixa de ser invertível, o que é a afirmação algébrica de que toda uma dimensão de informação foi perdida.

## Composição

Compor duas mudanças de variáveis multiplica seus jacobianos, porque as matrizes se multiplicam e o determinante é multiplicativo. Essa propriedade é o que permite decompor uma mudança em duas mais simples, que é como as coordenadas polares costumam ser aplicadas após uma translação.
