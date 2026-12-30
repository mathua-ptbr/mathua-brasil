# Ações de grupo hamiltonianas e aplicações momento equivariantes

O teorema de Noether na geometria simplética assume uma forma geométrica notavelmente limpa: um grupo de simetria contínua $G$ agindo por simplectomorfismos gera um observável conservado com valores vetoriais $\mu \colon M \to \mathfrak{g}^{*}$ chamado de aplicação momento. O momento linear surge das translações, o momento angular das rotações de $\mathrm{SO}(3)$ e a carga elétrica das rotações de fase de $\mathrm{U}(1)$. Exigir que a aplicação momento seja equivariante em relação à ação coadjunta garante que suas componentes realizem a álgebra de Lie $\mathfrak{g}$ fielmente dentro da álgebra de Poisson dos observáveis do espaço de fase, sem termos centrais anômalos.

## Ações simpléticas e geradores infinitesimais

Seja um grupo de Lie $G$ com álgebra de Lie $\mathfrak{g}$ agindo suavemente sobre $(M, \omega)$ por difeomorfismos $\Psi_g \colon M \to M$. A ação é **simplética** se $\Psi_g^{*}\omega = \omega$ para todo $g \in G$. Cada elemento da álgebra de Lie $\xi \in \mathfrak{g}$ gera um campo vetorial fundamental $\xi_M \in \mathfrak{X}(M)$ definido por $\xi_M(x) = \left.\frac{d}{dt}\right|_{t=0} \Psi_{\exp(t\xi)}(x)$. Como $\Psi_{\exp(t\xi)}$ preserva $\omega$, temos $\mathcal{L}_{\xi_M}\omega = 0$, de modo que a 1-forma $\iota_{\xi_M}\omega$ é fechada; a ação é **hamiltoniana** quando $\iota_{\xi_M}\omega$ é globalmente exata e igual a $d\langle \mu, \xi \rangle$ para uma aplicação suave $\mu \colon M \to \mathfrak{g}^{*}$ que entrelaça as ações de $G$.

## Equivariância e homomorfismos de álgebra de Lie do comomento

Uma aplicação momento $\mu \colon M \to \mathfrak{g}^{*}$ é **$\mathrm{Ad}^{*}$-equivariante** se $\mu(\Psi_g(x)) = \mathrm{Ad}^{*}_g(\mu(x))$ para todo $g \in G$ e $x \in M$, onde $\langle \mathrm{Ad}^{*}_g \nu, \xi \rangle = \langle \nu, \mathrm{Ad}_{g^{-1}}\xi \rangle$. Equivalentemente, para $G$ conexo, a aplicação comomento $\mu^{*} \colon \mathfrak{g} \to C^{\infty}(M)$ dada por $\mu^{*}(\xi)(x) = \langle \mu(x), \xi \rangle$ é um homomorfismo de álgebra de Lie: $\{\mu^{*}(\xi), \mu^{*}(\eta)\} = \mu^{*}([\xi, \eta])$ (sob nossa convenção de sinal em que $\xi_M = X_{\mu^{*}(\xi)}$ satisfaz $[\xi_M, \eta_M] = -[\xi, \eta]_M$). Para $\mathrm{SO}(3)$ agindo sobre $T^{*}\mathbb{R}^3$, isso recupera o colchete do momento angular $\{L_i, L_j\} = \varepsilon_{ijk} L_k$.

## Teorema de Noether simplético e levantamentos cotangentes

Se um hamiltoniano $H \in C^{\infty}(M)$ é $G$-invariante ($H \circ \Psi_g = H$), então cada componente $\mu^{*}(\xi)$ é conservada ao longo do fluxo de $X_H$. Além disso, toda ação suave de $G$ sobre uma variedade de configuração $Q$ se levanta canonicamente para uma ação hamiltoniana sobre $T^{*}Q$ com aplicação momento equivariante explícita $\langle \mu(q, p), \xi \rangle = \langle p, \xi_Q(q) \rangle$, reproduzindo instantaneamente tanto as fórmulas do momento linear quanto as do momento angular a partir de uma única identidade.

## Definição

Uma ação simplética $\Psi \colon G \times M \to M$ sobre $(M, \omega)$ é **hamiltoniana** se existe uma **aplicação momento** suave $\mu \colon M \to \mathfrak{g}^{*}$ tal que:
1. Para todo $\xi \in \mathfrak{g}$, a componente $\mu^{\xi}(x) = \langle \mu(x), \xi \rangle$ satisfaz $\iota_{\xi_M}\omega = d\mu^{\xi}$ (isto é, $X_{\mu^\xi} = \xi_M$);
2. $\mu$ é **equivariante**: $\mu(\Psi_g(x)) = \mathrm{Ad}^{*}_g(\mu(x))$ para todo $g \in G$ e $x \in M$.

## Teorema

**Teorema de Noether simplético.** Seja $\Psi \colon G \times M \to M$ uma ação hamiltoniana sobre $(M, \omega)$ com aplicação momento $\mu \colon M \to \mathfrak{g}^{*}$. Se $H \in C^{\infty}(M)$ é $G$-invariante ($H \circ \Psi_g = H$ para todo $g \in G$), então $\mu$ é constante ao longo de toda curva integral de $X_H$.

## Demonstração

Seja $\phi_t$ o fluxo de $X_H$ e fixe um $\xi \in \mathfrak{g}$ arbitrário. Como $H$ é $G$-invariante, derivar $H(\Psi_{\exp(s\xi)}(x)) = H(x)$ em $s = 0$ fornece $dH(\xi_M) = 0$. Agora derive a componente $\mu^{\xi}(\phi_t(x))$ em relação a $t$:
$$\frac{d}{dt}\mu^{\xi}(\phi_t(x)) = d\mu^{\xi}(X_H) = \omega(X_{\mu^\xi}, X_H) = \omega(\xi_M, X_H) = -\omega(X_H, \xi_M) = -dH(\xi_M) = 0,$$
onde usamos $\iota_{\xi_M}\omega = d\mu^{\xi}$, a antissimetria de $\omega$ e $\iota_{X_H}\omega = dH$. Como $\frac{d}{dt}\langle \mu(\phi_t(x)), \xi \rangle = 0$ para todo $\xi \in \mathfrak{g}$, a aplicação completa com valores em $\mathfrak{g}^{*}$ $\mu(\phi_t(x)) = \mu(x)$ é invariante ao longo do fluxo.

## Exemplo resolvido

Considere o grupo de rotações $G = \mathrm{SO}(3)$ agindo sobre $Q = \mathbb{R}^3$ e levantado para $T^{*}\mathbb{R}^3 \cong \mathbb{R}^6$. Identificando $\mathfrak{so}(3) \cong \mathbb{R}^3$ via $\xi \mapsto \boldsymbol{\omega} \times (\cdot)$, o campo vetorial fundamental sobre $Q$ é $\xi_Q(\mathbf{q}) = \boldsymbol{\omega} \times \mathbf{q}$. A aplicação momento do levantamento cotangente resulta em
$$\langle \mu(\mathbf{q}, \mathbf{p}), \boldsymbol{\omega} \rangle = \mathbf{p} \cdot (\boldsymbol{\omega} \times \mathbf{q}) = \boldsymbol{\omega} \cdot (\mathbf{q} \times \mathbf{p}),$$
de modo que $\mu(\mathbf{q}, \mathbf{p}) = \mathbf{L} = \mathbf{q} \times \mathbf{p}$. Em $\mathbf{q} = (2, -1, 3)$ e $\mathbf{p} = (4, 1, -2)$, o valor da aplicação momento é
$$\mathbf{L} = ((-1)(-2) - 3(1),\; 3(4) - 2(-2),\; 2(1) - (-1)(4)) = (-1, 16, 6).$$
Para qualquer hamiltoniano de força central $H(\mathbf{q}, \mathbf{p}) = \frac{|\mathbf{p}|^2}{2m} + V(|\mathbf{q}|)$, a invariância sob $\mathrm{SO}(3)$ garante que todas as três componentes $(-1, 16, 6)$ permaneçam constantes.

## Contraexemplo

Nem toda ação simplética admite uma aplicação momento, e nem toda aplicação momento é equivariante. Primeiro, seja $G = S^1$ agindo sobre o toro simplético $(T^2, d\theta^1 \wedge d\theta^2)$ por translações $\Psi_\alpha(\theta^1, \theta^2) = (\theta^1 + \alpha, \theta^2)$. A ação é simplética com gerador $\xi_M = \partial_{\theta^1}$ e $\iota_{\xi_M}\omega = d\theta^2$, que é fechada mas não exata sobre $T^2$ (já que $\oint d\theta^2 = 2\pi \neq 0$), de modo que não existe aplicação momento global. Segundo, seja $G = \mathbb{R}^2$ agindo sobre $(\mathbb{R}^2, dq \wedge dp)$ por translações no espaço de fase $\Psi_{(a, b)}(q, p) = (q + a, p + b)$. A aplicação momento $\mu(q, p) = (p, -q)$ satisfaz $\iota_{\xi_M}\omega = d\mu^\xi$, mas $\{\mu^{(1,0)}, \mu^{(0,1)}\} = \{p, -q\} = 1 \neq 0 = \mu^{[(1,0),(0,1)]}$; essa não equivariância é medida por um 2-cociclo não trivial da álgebra de Lie $c \in H^2(\mathbb{R}^2, \mathbb{R})$.

### Erro comum

Os estudantes frequentemente supõem que uma ação simplética de um grupo de Lie conexo tem automaticamente uma aplicação momento conservada. Existem duas obstruções distintas: a primeira cohomologia $H^1_{\mathrm{dR}}(M)$ pode bloquear a existência de $\mu$ (como em $T^2$), e a segunda cohomologia da álgebra de Lie $H^2(\mathfrak{g}, \mathbb{R})$ pode bloquear a equivariância de $\mu$ (como no caso das translações no espaço de fase sobre $\mathbb{R}^2$).

## Conceitos relacionados

Esta aula se baseia em colchetes de Poisson e variedades de Poisson e em representações adjunta e coadjunta. Ela fornece a base para a redução simplética de Marsden-Weinstein.
