# O Laplaciano

O Laplaciano de um campo escalar é a soma de suas derivadas parciais segundas puras.

## A soma das derivadas parciais segundas

O Laplaciano bidimensional é \(f_{xx}+f_{yy}\), escrito \(\Delta f\), com um terceiro termo \(f_{zz}\) em três dimensões.

Cada termo deriva em uma variável e mantém as outras fixas. Um valor acima da média ao seu redor tem Laplaciano negativo.

Para \(f(x,y)=x^{3}y^{2}\) as derivadas segundas são \(6xy^{2}\) e \(2x^{3}\), então em \((1,2)\) a soma é 24 mais 2, que é 26.

## O Laplaciano em coordenadas polares

Em coordenadas polares a soma se torna \(f_{rr}+\frac{1}{r}f_{r}+\frac{1}{r^{2}}f_{\theta\theta}\).

O termo do meio carrega a curvatura das linhas coordenadas, então uma função radial ainda tem Laplaciano não nulo. Para \(f=r^{2}\) a fórmula dá 2 mais 2, que é 4, coincidindo com \(\Delta(x^{2}+y^{2})\).

Para \(f=\ln r\) os termos se cancelam e o Laplaciano é zero em todo raio.

## Um cálculo resolvido

Tome a tigela voltada para cima \(f(x,y)=x^{2}+3y^{2}\), cujas derivadas segundas são 2 e 6.

O Laplaciano é a soma delas, então é 8 em todo ponto. Em \((2,1)\) o valor ainda é 8. A função \(x^{2}-y^{2}\) é harmônica, em vez disso, já que 2 e -2 se cancelam.

O Laplaciano é o divergente do gradiente, e é por isso que ele governa toda grandeza que se espalha.
