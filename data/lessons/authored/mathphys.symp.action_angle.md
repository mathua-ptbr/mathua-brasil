# Action-angle coordinates and adiabatic invariants

Once Liouville-Arnold integrability guarantees that phase space foliates locally into invariant $n$-tori, action-angle coordinates turn that geometric foliation into a canonical Darboux chart adapted to the dynamics. The action variables $I_k$ measure the symplectic areas enclosed by fundamental loops on each torus and stay strictly constant under autonomous flow, while the conjugate angle variables $\theta^k$ advance linearly at frequencies $\omega_k(I) = \partial H/\partial I_k$. Even more remarkably, when a system parameter varies slowly in time compared to the orbital period, the action variables remain nearly constant as adiabatic invariants, forming the classical bridge to Bohr-Sommerfeld quantization.

## Action integrals as symplectic loop invariants

On a regular invariant torus $M_c \cong T^n$ inside $T^{*}Q$ with canonical one-form $\theta_{\mathrm{can}} = \sum_{j=1}^n p_j\,dq^j$, choose a basis of fundamental homology cycles $\gamma_1(c), \dots, \gamma_n(c) \in H_1(M_c; \mathbb{Z})$. The $k$-th **action variable** is the loop integral
$$I_k(c) = \frac{1}{2\pi}\oint_{\gamma_k(c)} \sum_{j=1}^{n} p_j\,dq^j.$$
Because $M_c$ is Lagrangian, $\omega|_{M_c} = -d(\theta_{\mathrm{can}}|_{M_c}) = 0$, so $\theta_{\mathrm{can}}|_{M_c}$ is a closed one-form on $M_c$. By Stokes' theorem, $I_k(c)$ depends only on the homology class of $\gamma_k(c)$ and not on the specific representative curve on the torus. For a one-degree-of-freedom periodic orbit enclosing phase-space area $A(E)$, $I(E) = A(E)/(2\pi)$ and its derivative gives the oscillation period $T(E) = 2\pi\,dI/dE$.

## Canonical conjugacy and Arnold-Mineur angle construction

The map $c \mapsto I(c)$ is a local diffeomorphism near any regular torus, allowing us to express $H = H(I_1, \dots, I_n)$ purely in terms of the actions. Defining a generating function $S(q, I) = \int_{q_0}^{q} \sum p_j(q', I)\,dq'^j$ along paths on the torus produces conjugate angles $\theta^k = \partial S/\partial I_k \pmod{2\pi}$. Around the cycle $\gamma_m$, $\Delta_{\gamma_m} S = 2\pi I_m$, so $\Delta_{\gamma_m} \theta^k = \partial(2\pi I_m)/\partial I_k = 2\pi \delta^k_m$. Consequently $\omega = \sum_{k=1}^n dI_k \wedge d\theta^k$ (or $\sum d\theta^k \wedge dI_k$ depending on ordering) and Hamilton's equations collapse to $\dot{I}_k = 0$ and $\dot{\theta}^k = \partial H/\partial I_k = \omega_k(I)$.

## Adiabatic invariance under slow parameter drift

Suppose $H = H(q, p; \lambda(\varepsilon t))$ depends on a slowly varying external parameter $\lambda$ with rate $\varepsilon \ll 1$. While energy $E(t)$ is no longer conserved because $\partial H/\partial t \neq 0$, transforming to instantaneous action-angle variables $(I, \theta)$ yields $\dot{I} = -\varepsilon \dot{\lambda}\,\partial \tilde{S}/\partial \theta$, whose average over the fast angle $\theta$ vanishes identically because $\tilde{S}$ is periodic in $\theta$. Thus $|I(t) - I(0)| = O(\varepsilon)$ over long timescales $t \sim O(1/\varepsilon)$, explaining why a pendulum whose string is shortened slowly keeps $E/\omega$ constant.

## Definition

Let $(M^{2n}, \omega = -d\theta_{\mathrm{can}}, H)$ be a Liouville-integrable system with a neighborhood $U \cong B \times T^n$ foliated by compact invariant Lagrangian tori $M_c$. Choosing a smoothly varying basis of cycles $\gamma_1(c), \dots, \gamma_n(c)$ for $H_1(M_c; \mathbb{Z})$, the **action variables** are
$$I_k(c) = \frac{1}{2\pi}\oint_{\gamma_k(c)} \theta_{\mathrm{can}}, \qquad k = 1, \dots, n,$$
with units of action ($\text{J}\cdot\text{s}$). Coordinates $(\theta^1, \dots, \theta^n, I_1, \dots, I_n)$ on $U$ are **action-angle coordinates** if $\theta^k \in \mathbb{R}/2\pi\mathbb{Z}$, $\omega = \sum_{k=1}^n d\theta^k \wedge dI_k$ and $H$ depends only on $(I_1, \dots, I_n)$.

## Theorem

**Action-Angle Theorem (Arnold-Mineur).** Under the hypotheses above, the action map $c \mapsto I(c)$ is a local diffeomorphism and there exist smooth angle coordinates $\theta \colon U \to T^n$ such that $(\theta, I)$ form Darboux coordinates with $\omega = \sum_{k=1}^n d\theta^k \wedge dI_k$ and Hamilton's equations take the form
$$\dot{I}_k = 0, \qquad \dot{\theta}^k = \frac{\partial H}{\partial I_k}(I) = \omega_k(I).$$
For $n = 1$, the period $T(E)$ of the closed orbit at energy $E$ satisfies $T(E) = 2\pi \frac{dI}{dE}$.

## Proof

Because each torus $M_c$ is Lagrangian, $\theta_{\mathrm{can}}|_{M_c}$ is closed; therefore $I_k(c) = \frac{1}{2\pi}\oint_{\gamma_k(c)} \theta_{\mathrm{can}}$ depends only on the torus $M_c$ and the homology class $[\gamma_k]$. Choose a local Lagrangian section $\Sigma \subset U$ transverse to the tori; for each $x \in M_c$ integrate $\theta_{\mathrm{can}}$ along a path on $M_c$ from $\Sigma \cap M_c$ to $x$, setting $S(x) = \int_{x_0(c)}^x \theta_{\mathrm{can}}$. This function is multi-valued on $M_c$ with periods $\Delta_{\gamma_k} S = 2\pi I_k(c)$, so its differential along the torus is well-defined.

In coordinates where $I_1, \dots, I_n$ parameterize the tori, the one-form $\theta_{\mathrm{can}} - dS$ vanishes on every tangent vector to $M_c$ and therefore equals $\sum_{k=1}^n \theta^k\,dI_k$ for smooth functions $\theta^k$ defined modulo $2\pi$ (since shifting $S$ by $2\pi I_m$ shifts $\theta^k$ by $2\pi \delta^k_m$). Taking the exterior derivative gives
$$\omega = -d\theta_{\mathrm{can}} = -d\!\left(dS + \sum_{k=1}^n \theta^k\,dI_k\right) = \sum_{k=1}^n dI_k \wedge d\theta^k = -\sum_{k=1}^n d\theta^k \wedge dI_k$$
(fixing sign so $\omega = \sum d\theta^k \wedge dI_k$ by reversing the sign of $\theta^k$). Since $\omega^n \neq 0$, the differentials $d\theta^k$ and $dI_k$ are linearly independent, confirming that $c \mapsto I(c)$ is a local diffeomorphism. Because $H$ is constant on each torus $M_c$, $H = H(I)$ depends only on $I$, giving $\dot{I}_k = -\partial H/\partial \theta^k = 0$ and $\dot{\theta}^k = \partial H/\partial I_k$. For $n = 1$, $\omega_1 = dH/dI = 2\pi/T(E)$ yields $T(E) = 2\pi\,dI/dE$.

## Worked example

For a one-dimensional harmonic oscillator $H(q, p) = \frac{p^2}{2m} + \frac{1}{2}m\omega_0^2 q^2$ at energy $E$, the level curve is an ellipse with semi-axes $a = \sqrt{2E/(m\omega_0^2)}$ and $b = \sqrt{2mE}$. Its enclosed phase-space area is $\pi a b = \frac{2\pi E}{\omega_0}$, so the action variable is
$$I = \frac{1}{2\pi}\oint p\,dq = \frac{E}{\omega_0}, \qquad H(I) = \omega_0 I.$$
Check the frequency: $\dot{\theta} = dH/dI = \omega_0$. Now suppose $\omega_0$ is increased adiabatically from $\omega_i = 4\,\text{rad/s}$ to $\omega_f = 10\,\text{rad/s}$ starting from initial energy $E_i = 24\,\text{J}$. Since $I = E/\omega_0 = 24/4 = 6\,\text{J}\cdot\text{s}$ is adiabatically conserved, the final energy is $E_f = I\omega_f = 6 \times 10 = 60\,\text{J}$.

## Counterexample

Adiabatic invariance fails across a **separatrix** where the orbital period diverges ($T(E) \to \infty$). For a simple pendulum $H = \frac{p^2}{2m\ell^2} - mg\ell\cos\phi$, as the slowly changing parameter pushes the trajectory across the separatrix $E = mg\ell$ separating libration from rotation, the frequency $\omega(I) \to 0$ so no parameter drift rate $\varepsilon > 0$ remains slow compared to the local period $T(E)$. The action jumps discontinuously by an $O(1)$ factor (specifically doubling or halving across the homoclinic orbit) even as $\varepsilon \to 0$.

### Common mistake

Students often confuse adiabatic invariance with exact conservation and assume $I(t)$ is strictly constant whenever $\lambda(t)$ varies smoothly. In reality $I(t)$ is only approximately constant to $O(\varepsilon)$ (and exponentially close for analytic drifts away from separatrices); if $\lambda(t)$ oscillates near a harmonic of the natural frequency $2\omega_0$, parametric resonance destroys adiabatic invariance and causes exponential energy growth.

## Related concepts

This lesson builds on Liouville-Arnold integrability and invariant tori. It connects classical integrable dynamics directly to semiclassical Bohr-Sommerfeld quantization and KAM perturbation theory.
