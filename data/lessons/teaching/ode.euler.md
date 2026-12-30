# Método de Euler

**Método de Euler:** para $y' = f(x, y)$ com $y(x_0) = y_0$ e passo $h$, avance por $y_{n+1} = y_n + h f(x_n, y_n)$ com $x_{n+1} = x_n + h$. Ele caminha sobre a reta tangente a cada passo para traçar a curva solução.

## Resolvido: um passo para y' = y

Estime $y(0,1)$ para $y' = y$, $y(0) = 1$, com $h = 0,1$:
1. Coeficiente angular no início: $f(0, 1) = 1$.
2. Passo: $y_1 = 1 + 0,1 \cdot 1 = 1,1$.
3. Compare: exato $y(0,1) = e^{0,1} \approx 1,1052$, então o erro é cerca de 0,0052.

Assim, um passo de Euler substitui a curva verdadeira pela sua reta tangente ao longo de um trecho curto.

## Resolvido: um segundo passo e seu erro

Continue o mesmo problema até $x = 0,2$:
1. Coeficiente angular em $(0,1; 1,1)$: $f = 1,1$.
2. Passo: $y_2 = 1,1 + 0,1 \cdot 1,1 = 1,21$.
3. Compare: exato $e^{0,2} \approx 1,2214$, então o erro cresceu para cerca de 0,0114.

Assim, os erros se acumulam: cada passo herda o erro do passo anterior e acrescenta um novo erro de tangente.

## O erro diminui linearmente com h

O erro local de cada passo é $O(h^2)$, mas um trecho de comprimento 1 exige $1/h$ passos, deixando um erro global $O(h)$. Reduzir $h$ pela metade reduz o erro pela metade ao dobro do custo, o preço de um método de primeira ordem.
