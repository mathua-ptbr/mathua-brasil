# Funções de Green

**Função de Green:** para $Ly = f$ linear com condições de contorno, a resposta ao impulso $G(x, \xi)$ satisfazendo $LG = \delta(x - \xi)$, de modo que $y(x) = \int G(x, \xi) f(\xi) d\xi$. É a inversa do operador diferencial $L$.

## Resolvido: o salto através do pico

Integre $G_{xx} = \delta(x - \xi)$ de $\xi^-$ a $\xi^+$:
1. O próprio $G$ permanece contínuo: não há salto no valor.
2. A inclinação sofre uma quebra: $|G_x(\xi^+) - G_x(\xi^-)| = 1$, o pico dobra $G$ em uma unidade de inclinação.
3. Longe de $\xi$, $G_{xx} = 0$, então $G$ é formada por dois segmentos de reta unidos nessa quebra.

Assim, um pico delta dobra $G$ em exatamente uma unidade de inclinação e nada mais.

## Resolvido: G por partes no intervalo unitário

Para $y'' = f$ com $y(0) = y(1) = 0$:
1. Segmentos de reta que se anulam nas extremidades dão $G(x, \xi) = x(1-\xi)$ para $x < \xi$ e $\xi(1-x)$ para $x > \xi$.
2. Verifique a quebra: a inclinação pela direita menos a inclinação pela esquerda é $-\xi - (1-\xi) = -1$, com magnitude 1, como exigido.
3. Teste com $f = -1$: $y(x) = -\int_0^1 G \, d\xi = x(x-1)/2$, e de fato $y'' = 1$ com $y(0) = y(1) = 0$.

Assim, $G$ espalha cada carga pontual $f(\xi)$ na forma de tenda que as fronteiras permitem.

## Simetria e espectros

$L$ autoadjunto dá a reciprocidade $G(x, \xi) = G(\xi, x)$, e as autofunções o expandem como $G = \sum \phi_n(x)\phi_n(\xi)/\lambda_n$, o operador inverso escrito modo a modo.
