# A Segunda Derivada de uma Curva Paramétrica

**Segunda derivada paramétrica:** Para uma curva $x = x(t)$, $y = y(t)$, o coeficiente angular é $dy/dx = y'/x'$ e a concavidade é
$$ \frac{d^2y}{dx^2} = \frac{x'y'' - y'x''}{(x')^3}. $$
O denominador é $(x')^3$, e não $x'$, porque o coeficiente angular é derivado em relação a $t$ e depois dividido por $dx/dt$ mais uma vez.

## Derive o coeficiente angular, não as coordenadas

É tentador escrever $y''/x''$, o que está errado: a segunda derivada é a taxa de variação do coeficiente angular em relação a $x$. Partindo de $dy/dx = y'/x'$, derive em relação a $t$ pela regra do quociente para obter $(x'y'' - y'x'')/(x')^2$, depois divida por $x'$ para converter a derivada em $t$ numa derivada em $x$.

## Resolvido: uma parábola paramétrica

1. Tome $x = t$, $y = t^2$, de modo que $x' = 1$, $y' = 2t$, $x'' = 0$ e $y'' = 2$.
2. A fórmula dá $(1 \cdot 2 - 2t \cdot 0)/1^3 = 2$.
3. Como aqui $y = x^2$, o resultado coincide com a segunda derivada comum, como deve ser.

Num ponto com $x' = 2$, $y' = 3$, $x'' = 2$ e $y'' = 6$, o valor é $(12 - 6)/8 = 0,75$.

## Concavidade a partir da segunda derivada

Uma segunda derivada positiva significa que a curva tem concavidade para cima em relação a $x$, e uma negativa, concavidade para baixo, desde que $x'$ seja diferente de zero. Onde $x' = 0$ a curva tem reta tangente vertical e a fórmula não se aplica; a concavidade deve ser lida pela geometria. O sinal do denominador também importa, porque $(x')^3$ conserva o sinal de $x'$.
