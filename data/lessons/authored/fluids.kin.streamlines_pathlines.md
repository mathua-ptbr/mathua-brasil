# Linhas de corrente, trajetórias e linhas de emissão

Três famílias de curvas revelam aspectos diferentes de um campo de velocidades. Uma linha de corrente é tangente à velocidade instantânea em todos os pontos, uma trajetória é o caminho de uma partícula material ao longo do tempo e uma linha de emissão é o lugar geométrico das partículas liberadas continuamente a partir de um ponto. Elas coincidem em escoamento permanente, mas diferem quando o campo varia no tempo, e cada uma é definida por sua própria equação diferencial.

## Linhas de corrente de um escoamento plano permanente

Uma linha de corrente satisfaz $d\mathbf{x}/ds \parallel \mathbf{u}$, de modo que, em duas dimensões, $dy/dx = v/u$. Para o campo permanente $u = U = 2\text{ m/s}$ e $v = ax + b$ com $a = 0.4\text{ s}^{-1}$ e $b = 0.2\text{ m/s}$, a integração fornece $y = y_0 + ax^2/(2U) + bx/U$. Partindo de $y_0 = 0.1\text{ m}$ em $x = 0$, a linha de corrente em $x = 2\text{ m}$ tem altura $y = 0.1 + 0.4 + 0.2 = 0.70\text{ m}$. As linhas de corrente são instantâneas: em escoamento não permanente, o padrão é redesenhado a cada instante.

## Trajetórias em escoamento não permanente

Uma trajetória resolve $d\mathbf{x}/dt = \mathbf{u}(\mathbf{x},t)$ com a posição inicial de uma partícula. Para $u = U = 4\text{ m/s}$ e $v = V\cos(\omega t)$ com $V = 3\text{ m/s}$, $\omega = 2\text{ rad/s}$ e a partícula partindo da origem, a integração fornece $x = Ut = 4\text{ m}$ e $y = (V/\omega)\sin(\omega t) = 1.5\sin(2) = 1.36\text{ m}$ em $t = 1\text{ s}$. A distância até a origem é $4.226\text{ m}$. A trajetória cruza o mesmo ponto espacial apenas uma vez, a menos que o movimento se inverta.

## Linhas de emissão e instante de liberação

Uma linha de emissão une todas as partículas que passaram por um ponto fixo de injeção. Em um escoamento permanente com $u = 3\text{ m/s}$ e $v = 4\text{ m/s}$, uma partícula liberada no instante $\tau$ percorreu por $t - \tau$ no instante de observação $t$. Se $\tau = 2\text{ s}$ e $t = 5\text{ s}$, o tempo decorrido é $3\text{ s}$ e a partícula está a uma distância $\sqrt{3^2+4^2}\times 3 = 15.00\text{ m}$ do injetor. Fixar um traçador no ponto de liberação marcaria, em vez disso, uma única partícula lagrangiana, e não toda a linha de emissão.

## Definições e equações governantes

Seja $\mathbf{u}(\mathbf{x},t)$ um campo de velocidades euleriano diferenciável. Uma linha de corrente é uma curva cuja tangente é paralela a $\mathbf{u}$ em um instante fixo, de modo que $d\mathbf{x}/ds \times \mathbf{u} = \mathbf{0}$. Uma trajetória de uma partícula material satisfaz $d\mathbf{x}/dt = \mathbf{u}(\mathbf{x}(t),t)$ com condição inicial $\mathbf{x}(0) = \mathbf{x}_0$. Uma linha de emissão é o conjunto $\mathbf{x}(\tau; t)$ quando o instante de liberação $\tau$ varia para $0 \le \tau \le t$ em um instante de observação fixo $t$. Em escoamento permanente, $u$ não tem dependência temporal explícita, de modo que a EDO da linha de corrente e a EDO da trajetória coincidem a menos de parametrização, e a linha de emissão também está sobre a mesma curva que passa pelo injetor. Em escoamento não permanente, o campo instantâneo muda enquanto uma partícula se desloca, de modo que as três curvas geralmente diferem.

## Dedução

Para um campo plano permanente $u = U$ e $v = ax + b$, a inclinação da linha de corrente é $dy/dx = (ax+b)/U$. Separando as variáveis e integrando de $x = 0$, $y = y_0$, obtém-se $y = y_0 + ax^2/(2U) + bx/U$. Para $v = V\cos(\omega t)$ não permanente, a integração no tempo de 0 a $t$ fornece $y = (V/\omega)\sin(\omega t)$ enquanto $x = Ut$; eliminando o tempo, obtém-se uma trajetória ondulada, e não a linha de corrente instantânea $v/u = (V/U)\cos(\omega t)$. Para um escoamento permanente com instante de liberação $\tau$, a posição da partícula é $\mathbf{u}(t-\tau)$, de modo que a linha de emissão é o raio de comprimento $|\mathbf{u}|t$ e uma partícula liberada em $\tau$ situa-se a $|\mathbf{u}|(t-\tau)$ do injetor.

## Exemplo resolvido

Um escoamento plano permanente tem componentes de velocidade $u = 2\text{ m/s}$ e $v = 0.4x + 0.2\text{ m/s}$. Encontre a linha de corrente que passa por $(0, 0.1\text{ m})$ em $x = 2\text{ m}$ e a trajetória de uma partícula liberada sobre essa linha de corrente.
1. EDO da linha de corrente: $dy/dx = (0.4x + 0.2)/2 = 0.2x + 0.1$.
2. Integre: $y = 0.1 + 0.1x^2 + 0.1x$, de modo que em $x = 2\text{ m}$, $y = 0.1 + 0.4 + 0.2 = 0.7\text{ m}$.
3. Como o escoamento é permanente, a trajetória de uma partícula liberada sobre a linha de corrente $y(0) = 0.1\text{ m}$ é a mesma curva; em $x = 2\text{ m}$ a partícula atinge $y = 0.7\text{ m}$ após $t = x/U = 1\text{ s}$.
As unidades de $dy/dx = v/u$ são adimensionais, e ambas as componentes de velocidade são calculadas no mesmo ponto ao longo da linha de corrente.

## Contraexemplo

Considere o campo não permanente $u = 0$ e $v = V\cos(\omega t)$ com ponto inicial sobre o eixo x. As linhas de corrente instantâneas em todos os instantes são retas horizontais porque $u = 0$, mas a partícula se move verticalmente ao longo do eixo y. Um estudante que desenha uma linha de corrente horizontal e a chama de trajetória da partícula produziu um contraexemplo: a trajetória segue $y = (V/\omega)\sin(\omega t)$ e é perpendicular às linhas de corrente instantâneas.

## Erro comum

Misturar linhas de corrente e trajetórias é o erro padrão. Em um escoamento não permanente, $dy/dx = v/u$ fornece uma curva instantânea em um único instante, e não a trajetória de uma partícula. Outro deslize frequente é esquecer que uma linha de emissão é observada em um único instante e contém partículas de idades diferentes, de modo que sua forma não é o caminho de uma única partícula, a menos que o escoamento seja permanente.

## Conceitos relacionados

Esta aula se apoia nas descrições lagrangiana e euleriana do escoamento e em equações diferenciais separáveis de primeira ordem. Ela fornece a base para a função corrente e para a circulação e a vorticidade em escoamentos planos.
