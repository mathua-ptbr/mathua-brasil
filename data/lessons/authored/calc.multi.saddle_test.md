# O teste da segunda derivada em duas variáveis

## O discriminante

Em um ponto crítico de \(f(x,y)\) em duas variáveis, o teste usa

\[D = f_{xx}f_{yy} - \left(f_{xy}\right)^2.\]

A derivada mista é elevada ao quadrado e subtraída, e é isso que torna o teste diferente do caso de uma variável: um \(f_{xy}\) grande pode levar um ponto de um mínimo para uma sela.

## Mínimos, máximos e selas

Com \(D > 0\), o ponto é um mínimo quando \(f_{xx} > 0\) e um máximo quando \(f_{xx} < 0\). Com \(D < 0\), é uma sela, e com \(D = 0\) o teste nada diz.

Para \(f = 3x^2 + 4y^2\) na origem, \(f_{xx} = 6\), \(f_{yy} = 8\) e \(f_{xy} = 0\), logo \(D = 48\) e o ponto é um mínimo. Mudando o segundo coeficiente para \(-4y^2\), obtém-se \(D = -48\) e a mesma origem passa a ser uma sela.

## Por que o teste falha quando D é zero

A fórmula é o determinante da matriz das segundas derivadas, então \(D = 0\) diz que essa matriz é singular e que a aproximação quadrática tem uma direção plana. Os termos de ordem superior passam então a decidir a forma, e nenhum teste construído apenas com segundas derivadas consegue enxergá-los.
