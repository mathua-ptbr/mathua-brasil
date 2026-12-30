# Comprimento de arco em coordenadas polares

**Comprimento de arco em coordenadas polares:** Para uma curva polar $r = f(\theta)$ traçada de $\theta = a$ até $\theta = b$, o comprimento de arco é
$$ L = \int_a^b \sqrt{r^2 + \left(\frac{dr}{d\theta}\right)^2}\, d\theta. $$
O termo $r^2$ substitui o 1 da fórmula cartesiana porque a própria direção radial se move conforme o ângulo varia.

## O elemento de arco em coordenadas polares

Uma pequena variação $d\theta$ desloca o ponto ao longo de uma direção com componente radial $dr$ e componente angular $r\,d\theta$, que são perpendiculares. Pitágoras fornece $ds = \sqrt{dr^2 + r^2 d\theta^2}$, e colocando $d\theta$ em evidência obtém-se o integrando acima.

## Resolvido: uma curva secante e uma cardioide

1. Para $r = \sec\theta$, $r' = \sec\theta\tan\theta$, logo $r^2 + (r')^2 = \sec^2\theta(1 + \tan^2\theta) = \sec^4\theta$. O integrando é $\sec^2\theta$, e o comprimento de 0 a $\pi/4$ é $\tan(\pi/4) = 1$.
2. Para $r = 1 + \cos\theta$, o integrando se simplifica para $2\cos(\theta/2)$ na primeira meia-volta, então a meia-cardioide tem comprimento 4 e a cardioide completa tem comprimento 8.

## Quando a integral é elementar

O integrando em coordenadas polares costuma ser uma raiz quadrada que só se simplifica após uma identidade trigonométrica, como nos dois exemplos acima. Quando ele não se simplifica, o comprimento é deixado como uma integral ou calculado numericamente. A simetria pode reduzir o trabalho pela metade ou a um quarto: a cardioide completa é o dobro de sua metade superior, e uma circunferência centrada na origem tem comprimento elementar $r(\theta_2 - \theta_1)$.
