# Torção de uma Curva Espacial

**Torção:** Para uma curva espacial regular, a torção é
$$ \tau = \frac{(r' \times r'') \cdot r'''}{\lVert r' \times r''\rVert^2}. $$
Ela mede a rapidez com que a curva se torce para fora de seu plano osculador, e é definida apenas onde $r' \times r''$ é não nulo.

## Como uma curva deixa seu plano osculador

Em cada ponto, as duas primeiras derivadas geram o plano osculador, e a binormal $B = (r' \times r'')/\lVert r' \times r''\rVert$ é normal a ele. A torção registra como $B$ gira à medida que o ponto se move. Uma curva plana tem binormal constante, logo sua torção é zero; uma hélice tem torção constante não nula.

## Resolvido: a cúbica torcida e a hélice

1. Para $r(t) = (t, t^2, t^3)$ em $t = 0$: $r' = (1,0,0)$, $r'' = (0,2,0)$, $r''' = (0,0,6)$.
2. Então $r' \times r'' = (0,0,2)$, seu comprimento ao quadrado é 4, e o produto escalar com $r'''$ é 12, logo $\tau = 3$.
3. Para a hélice $r(t) = (\cos t, \sin t, t)$ em $t = 0$, o mesmo cálculo fornece $\tau = 1/2$.

## Torção versus curvatura

A curvatura mede a rapidez com que a tangente gira e é sempre não negativa; a torção mede a rapidez com que a curva deixa seu plano e tem sinal. Uma circunferência tem curvatura positiva constante e torção zero, uma hélice tem ambas constantes, e uma reta tem ambas nulas. O par $(\kappa, \tau)$ determina uma curva espacial a menos de um movimento rígido, o que constitui o teorema fundamental das curvas espaciais.
