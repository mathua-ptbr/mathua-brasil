# O sistema massa-mola

**Equação massa-mola:** Uma massa sem amortecimento em uma mola satisfaz $m y'' + k y = 0$, ou $y'' + \omega^2 y = 0$ com $\omega = \sqrt{k/m}$. A solução é $y = A\cos(\omega t) + B\sin(\omega t)$, com $A = y(0)$ e $B = y'(0)/\omega$.

## Frequência a partir da equação

O coeficiente $\omega^2$ é o quadrado da frequência natural: uma mola mais rígida ou uma massa mais leve aumenta $\omega$ e acelera a oscilação. A amplitude e a fase são determinadas pelo deslocamento e pela velocidade iniciais, e não apenas pela equação.

## Resolvido: uma oscilação sem amortecimento

1. Para $y'' + 4y = 0$ com $y(0)=0$ e $y'(0)=2$, $\omega = 2$ e $y = \sin(2t)$.
2. Então $y(\pi/4) = \sin(\pi/2) = 1$.
3. Para $y'' + 9y = 0$ com $y(0)=1$ e $y'(0)=0$, $y = \cos(3t)$, logo $y(\pi/6) = 0$.

## Amortecimento e forçamento

Adicionar um termo de amortecimento dá $y'' + 2\zeta\omega y' + \omega^2 y = 0$: subamortecido para $\zeta < 1$, criticamente amortecido em $\zeta = 1$, superamortecido acima disso. Um termo de forçamento adiciona uma solução particular e, quando a frequência do forçamento coincide com $\omega$, a amplitude cresce linearmente, o que é a ressonância.
