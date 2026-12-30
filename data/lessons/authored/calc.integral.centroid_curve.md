# Centroide de uma curva

O centroide de uma curva é o seu ponto de equilíbrio. É um par de médias ponderadas pelo comprimento de arco, de modo que a resposta depende da geometria da curva e não apenas de seus extremos.

## A coordenada x

Para uma curva \(y=f(x)\) de \(x=a\) a \(x=b\), o elemento de comprimento de arco é
\[
ds=\sqrt{1+(f'(x))^2}\,dx.
\]
As coordenadas do centroide são
\[
\bar x=\frac{1}{L}\int_a^b x\,ds,\qquad \bar y=\frac{1}{L}\int_a^b f(x)\,ds,
\]
onde \(L\) é o comprimento de arco.

Cada coordenada é uma média ao longo da curva. O denominador \(L\) é o peso total, e o numerador soma a coordenada multiplicada pelo peso.

Para um segmento de reta, o elemento de comprimento de arco é constante a menos de um fator. O fator se cancela na média, de modo que o centroide é o ponto médio dos extremos.

## A coordenada y

A coordenada \(y\) usa a mesma média ponderada com \(f(x)\) no lugar de \(x\). Para um segmento de reta de \((x_1,y_1)\) a \((x_2,y_2)\),
\[
\bar y=\frac{y_1+y_2}{2}.
\]
O resultado não depende da inclinação, porque a ponderação pelo comprimento é uniforme ao longo de uma reta.

Para um gráfico curvo, a média deixa de ser o ponto médio. Uma curva que passa mais de seu comprimento próximo a um dos extremos puxa o centroide em direção a esse extremo.

## Comprimento de arco

O peso em ambas as médias é o comprimento de arco. Para um segmento de reta, o comprimento é a distância entre os extremos:
\[
L=\sqrt{(x_2-x_1)^2+(y_2-y_1)^2}.
\]
Quando o deslocamento é um terno pitagórico, o comprimento é um número inteiro e as coordenadas do centroide permanecem racionais.

Calcular o comprimento primeiro é a ordem usual de trabalho. O centroide fica então a uma integral de distância e, para um segmento de reta, a integral é apenas a média das coordenadas dos extremos.
