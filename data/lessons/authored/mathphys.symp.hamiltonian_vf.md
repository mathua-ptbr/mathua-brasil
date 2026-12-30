# Campos vetoriais hamiltonianos e volume de Liouville

Na mecânica hamiltoniana, todo observável suave $H$ no espaço de fase gera uma evolução dinâmica determinística por meio de seu campo vetorial hamiltoniano $X_H$. Geometricamente, $X_H$ é obtido dualizando a diferencial $dH$ através da forma simplética de dois, e não através de uma métrica riemanniana. Essa dualização antissimétrica produz duas leis de conservação universais para todo sistema hamiltoniano autônomo: o próprio hamiltoniano permanece constante ao longo das trajetórias e o fluxo preserva tanto a forma simplética quanto o volume de Liouville do espaço de fase.

## Dualidade musical e as equações de Hamilton

Como $\omega$ é não degenerada, a aplicação de contração $X \mapsto \iota_X \omega$ é um isomorfismo de campos vetoriais para formas de um. Definir $X_H$ por $\iota_{X_H}\omega = dH$ produz uma formulação intrínseca, livre de coordenadas, das equações de Hamilton. Em coordenadas de Darboux, onde $\omega = \sum_{i=1}^n dq^i \wedge dp_i$, escrevendo $X_H = \sum_{i=1}^n (\dot{q}^i \partial_{q^i} + \dot{p}_i \partial_{p_i})$ obtém-se $\iota_{X_H}\omega = \sum_{i=1}^n (\dot{q}^i dp_i - \dot{p}_i dq^i)$. Igualando os coeficientes com $dH = \sum_{i=1}^n ((\partial H/\partial q^i)\,dq^i + (\partial H/\partial p_i)\,dp_i)$ obtém-se $\dot{q}^i = \partial H/\partial p_i$ e $\dot{p}_i = -\partial H/\partial q^i$.

## Conservação de energia e preservação da forma simplética

Ao longo de qualquer curva integral $\gamma(t)$ de $X_H$, a taxa de variação de $H$ é $dH(X_H) = \omega(X_H, X_H) = 0$ diretamente pela antissimetria de $\omega$. De forma ainda mais forte, a fórmula mágica de Cartan mostra que a derivada de Lie de $\omega$ ao longo de $X_H$ se anula identicamente: $\mathcal{L}_{X_H}\omega = d(\iota_{X_H}\omega) + \iota_{X_H}d\omega = d(dH) + 0 = 0$. Portanto, o fluxo hamiltoniano no tempo $t$, $\phi_t$, satisfaz $\phi_t^{*}\omega = \omega$ onde quer que esteja definido, tornando todo fluxo hamiltoniano uma família a um parâmetro de simplectomorfismos.

## O teorema de Liouville sobre o volume do espaço de fase

Como $\phi_t^{*}\omega = \omega$ e o pullback se distribui sobre produtos exteriores, a forma de volume de Liouville $\Omega = \omega^n/n!$ é preservada pelo fluxo: $\phi_t^{*}\Omega = \Omega$. Equivalentemente, o divergente de $X_H$ em relação a $\Omega$ é zero ($\operatorname{div}_\Omega(X_H) = 0$). Na mecânica estatística, o teorema de Liouville garante que uma nuvem de microestados iniciais pode se filamentar e se esticar drasticamente no espaço de fase, mas mantém seu volume $2n$-dimensional exato para todo tempo.

## Definição

Seja $(M, \omega)$ uma variedade simplética $2n$-dimensional e seja $H \in C^{\infty}(M)$ uma função suave (o **hamiltoniano**, com unidades de energia em mecânica). O **campo vetorial hamiltoniano** $X_H \in \mathfrak{X}(M)$ é o único campo vetorial suave que satisfaz
$$\iota_{X_H}\omega = dH$$
(convenção de sinal: $\omega(X_H, Y) = dH(Y)$ para todo $Y \in \mathfrak{X}(M)$). A **forma de volume de Liouville** é a $2n$-forma que não se anula em nenhum ponto
$$\Omega = \frac{1}{n!}\omega^{n} = (-1)^{n(n-1)/2}\,dq^1 \wedge \dots \wedge dq^n \wedge dp_1 \wedge \dots \wedge dp_n.$$

## Teorema

**Teorema de Liouville.** Seja $(M, \omega)$ uma variedade simplética $2n$-dimensional, $H \in C^{\infty}(M)$ e $\phi_t$ o fluxo local de $X_H$. Então, para todo $t$ em que $\phi_t$ está definido:
1. $H \circ \phi_t = H$ (conservação de energia),
2. $\phi_t^{*}\omega = \omega$ (simplecticidade do fluxo),
3. $\phi_t^{*}\Omega = \Omega$ e, para qualquer região mensurável $D$ do espaço de fase com $\phi_t(D)$ definida, $\operatorname{Vol}_\Omega(\phi_t(D)) = \operatorname{Vol}_\Omega(D)$.

## Demonstração

Para (1), derive $H(\phi_t(x))$ em relação a $t$:
$$\frac{d}{dt} H(\phi_t(x)) = dH_{\phi_t(x)}(X_H(\phi_t(x))) = \omega_{\phi_t(x)}(X_H, X_H) = 0$$
porque $\omega$ é antissimétrica.

Para (2), calcule a derivada temporal do pullback $\phi_t^{*}\omega$ usando a fórmula mágica de Cartan:
$$\frac{d}{dt}(\phi_t^{*}\omega) = \phi_t^{*}(\mathcal{L}_{X_H}\omega) = \phi_t^{*}\!\left(d(\iota_{X_H}\omega) + \iota_{X_H}d\omega\right).$$
Substituindo $\iota_{X_H}\omega = dH$ e $d\omega = 0$ obtém-se $d(dH) + 0 = 0$, pois $d^2 = 0$. Assim, $\phi_t^{*}\omega$ é constante em $t$, e avaliando em $t = 0$ obtém-se $\phi_t^{*}\omega = \phi_0^{*}\omega = \omega$.

Para (3), o pullback comuta com o produto exterior, logo
$$\phi_t^{*}\Omega = \frac{1}{n!}(\phi_t^{*}\omega)^n = \frac{1}{n!}\omega^n = \Omega.$$
Pela fórmula de mudança de variáveis para formas diferenciais em variedades orientadas, $\int_{\phi_t(D)} \Omega = \int_D \phi_t^{*}\Omega = \int_D \Omega$.

## Exemplo resolvido

Seja $M = \mathbb{R}^2$ com $\omega = dq \wedge dp$ e um hamiltoniano de oscilador anarmônico $H(q, p) = \frac{p^2}{2m} + \frac{1}{2}kq^2 + \frac{1}{4}\lambda q^4$ com $m = 2$, $k = 6$ e $\lambda = 4$. A diferencial é $dH = (6q + 4q^3)\,dq + \frac{p}{2}\,dp$. Resolvendo $\iota_{X_H}\omega = \dot{q}\,dp - \dot{p}\,dq = dH$ obtém-se
$$X_H(q, p) = \left(\frac{p}{2},\; -(6q + 4q^3)\right).$$
Em $(q, p) = (2, 8)$, o vetor velocidade é $X_H(2, 8) = (4, -(12 + 32)) = (4, -44)$. Verificando explicitamente a conservação de energia: $dH(X_H) = (44)(4) + (4)(-44) = 0$. Verificando o divergente no espaço de fase: $\partial_q(p/2) + \partial_p(-6q - 4q^3) = 0 + 0 = 0$, confirmando a conservação do volume de Liouville.

## Contraexemplo

Nem todo campo vetorial que preserva volume é hamiltoniano, e nem todo campo vetorial localmente simplético é globalmente hamiltoniano. Primeiro, em $\mathbb{R}^4$ com $\omega_0 = dq^1 \wedge dp_1 + dq^2 \wedge dp_2$, o campo vetorial linear $V = (q^1, -q^2, p_1, -p_2)$ tem divergente $1 - 1 + 1 - 1 = 0$, de modo que seu fluxo preserva o volume de Liouville quadridimensional $\Omega$; no entanto, $\mathcal{L}_V\omega_0 = 2\,dq^1 \wedge dp_1 - 2\,dq^2 \wedge dp_2 \neq 0$, logo $V$ não é simplético e não pode ser hamiltoniano. Segundo, no toro plano $T^2 = \mathbb{R}^2/\mathbb{Z}^2$ com $\omega = d\theta^1 \wedge d\theta^2$, o campo vetorial constante $X = \partial_{\theta^1}$ satisfaz $\mathcal{L}_X\omega = 0$ porque $\iota_X\omega = d\theta^2$ é fechada, mas $d\theta^2$ não é exata em $T^2$, então $X$ não tem hamiltoniano global $H \in C^{\infty}(T^2)$.

### Erro comum

Uma concepção equivocada comum é igualar a preservação do volume de Liouville ($\operatorname{div} X = 0$) ao fato de ser um fluxo hamiltoniano. Em duas dimensões ($n = 1$), $\Omega = \omega$, então a preservação de volume coincide com a simplecticidade local; para $n \ge 2$ ($2n \ge 4$), preservar a $2n$-forma $\omega^n$ é estritamente mais fraco do que preservar a forma de dois $\omega$, e é por isso que capacidades simpléticas como o teorema de não esmagamento de Gromov restringem os fluxos hamiltonianos de forma muito mais rígida do que a mera preservação de volume.

## Conceitos relacionados

Esta aula se baseia em Variedades simpléticas e formas de dois não degeneradas. Ela fornece a base para colchetes de Poisson e variedades de Poisson.
