# Método de Runge-Kutta de 4ª Ordem

**RK4:** para $y' = f(x, y)$ com passo $h$, amostre quatro inclinações $k_1 = f(x_n, y_n)$, $k_2 = f(x_n + h/2, y_n + hk_1/2)$, $k_3 = f(x_n + h/2, y_n + hk_2/2)$, $k_4 = f(x_n + h, y_n + hk_3)$, então $y_{n+1} = y_n + h(k_1 + 2k_2 + 2k_3 + k_4)/6$. Uma média ponderada de inclinações em vez da única tangente de Euler.

## Resolvido: um passo de RK4 para y' = y

Tome $y(0) = 1$, $h = 0,1$:
1. $k_1 = 1$; $k_2 = 1 + 0,05 \cdot 1 = 1,05$; $k_3 = 1 + 0,05 \cdot 1,05 = 1,0525$; $k_4 = 1 + 0,1 \cdot 1,0525 = 1,10525$.
2. Média: $(1 + 2,1 + 2,105 + 1,10525)/6 \approx 1,0517$.
3. Passo: $y_1 = 1 + 0,1 \cdot 1,0517 \approx 1,10517$.

Assim, as quatro sondagens captam a curvatura que Euler ignora.

## Resolvido: RK4 contra Euler

Compare em $x = 0,1$ (exato $e^{0,1} \approx 1,10517$):
1. RK4 fornece 1,10517: erro em torno de $10^{-7}$.
2. Euler forneceu 1,1: erro em torno de 0,0052.
3. Mesmo tamanho de passo, cinco ordens de magnitude de diferença, as sondagens extras compensam.

Assim, RK4 domina Euler sempre que as avaliações da função são acessíveis.

## Ordem custa avaliações

RK4 precisa de quatro avaliações por passo para erro local $O(h^5)$ e erro global $O(h^4)$; reduzir $h$ pela metade diminui o erro global por um fator de dezesseis, contra o fator dois de Euler. Ordem mais alta por passo supera passos menores por ordem.
