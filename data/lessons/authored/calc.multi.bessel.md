# Funções de Bessel de primeira espécie

As funções de Bessel resolvem a parte radial do laplaciano em coordenadas polares.

## A equação de Bessel

A equação é \(x^{2}y''+xy'+(x^{2}-n^{2})y=0\) para uma ordem inteira não negativa \(n\).

A equação é linear de segunda ordem. O coeficiente de \(y'\) é singular na origem. Nenhuma função elementar resolve a equação. Apenas um membro da família de dois parâmetros permanece finito ali. Para ordem 0 a equação torna-se \(xy''+y'+xy=0\).

Em \(x=1\) essa equação fica \(y''+y'+y=0\), cujas soluções oscilam com período \(4\pi/\sqrt{3}\), aproximadamente 7,26.

## A solução em série

A solução finita na origem é \(J_{n}(x)=\sum_{k}(-1)^{k}\frac{1}{k!(k+n)!}(x/2)^{2k+n}\).

Os fatoriais no denominador fazem a série convergir em toda parte. Igualar as potências de \(x\) fornece uma recorrência de dois termos para os coeficientes, que é de onde vêm esses fatoriais.

Para ordem 0 o coeficiente de \(x^{2}\) é \(-1/4\) e o de \(x^{4}\) é \(1/64\).

## Um valor calculado

Em \(x=2\) a razão \(x/2\) é 1, então \(J_{0}(2)\) é a soma alternada \(1-1+1/4-1/36+1/576\) e assim por diante.

As somas parciais são 0; 0,25; 0,2222 e 0,22396, estabilizando-se perto de 0,2239. Alguns poucos termos já fornecem quatro dígitos corretos. O primeiro zero positivo está em 2,4048.

A série fornece valores próximos da origem. Os zeros fornecem as frequências de um tambor.
