# Campos de direções e curvas-solução

Uma equação diferencial de primeira ordem pode ser lida como um campo de direções. Em todo ponto onde o lado direito está definido, a equação fornece o coeficiente angular da curva-solução que passa por esse ponto.

## Leitura de um campo de direções

Para uma equação escrita como $y' = f(x,y)$, calcule $f$ em um ponto $(x_0,y_0)$. O número $f(x_0,y_0)$ é o coeficiente angular do pequeno segmento traçado nesse ponto. Uma curva-solução acompanha esses segmentos, de modo que um campo de direções nos permite prever a forma de uma solução antes de resolver a equação. Por exemplo, $y' = x + y$ tem coeficiente angular 5 em $(2,3)$, pois $2 + 3 = 5$.

## Soluções de equilíbrio

Uma solução de equilíbrio é constante. Se $y = c$ é constante, então $y' = 0$, logo todo valor de equilíbrio deve satisfazer $f(x,c) = 0$ para o intervalo relevante de $x$. Para a equação autônoma $y' = y(4-y)$, os equilíbrios são $y = 0$ e $y = 4$. Entre eles o coeficiente angular é positivo, e fora deles é negativo, de modo que o campo mostra soluções se afastando de 0 e se aproximando de 4.

## Concavidade a partir da equação diferencial

Derive $y' = f(x,y)$ em relação a $x$:

$$y'' = f_x(x,y) + f_y(x,y)y' = f_x(x,y) + f_y(x,y)f(x,y).$$

O sinal de $y''$ nos diz se uma curva-solução tem concavidade para cima ou para baixo. Em $(2,3)$ para $y' = x + y$, obtemos $f_x = 1$ e $f_y = 1$, logo $y'' = 1 + 5 = 6$. A curva-solução tem concavidade para cima nesse ponto.
