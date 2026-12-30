# Dirac equation, spinors and antiparticles

The Klein-Gordon equation $(\Box + m^2)\phi = 0$ is second-order in time, which allows its conserved charge density to take negative values and fails to account for electron spin-$1/2$. Dirac factored the relativistic wave operator into a first-order matrix PDE $(i\gamma^\mu\partial_\mu - m)\psi = 0$ acting on four-component bispinor fields $\psi \colon \mathbb{R}^{1,3} \to \mathbb{C}^4$. This single equation simultaneously yields a strictly positive conserved probability density $\rho = \psi^{\dagger}\psi$, derives the exact electron magnetic moment $g = 2$ and forces four plane-wave solutions at every momentum — two positive-energy spin states and two negative-energy states reinterpreted as spin-$1/2$ **antiparticles**.

## Covariant Dirac equation and positive probability current

In natural units ($\hbar = c = 1$) with metric $\eta = \operatorname{diag}(+1, -1, -1, -1)$ and gamma matrices satisfying $(\gamma^0)^{\dagger} = \gamma^0$, $(\gamma^i)^{\dagger} = -\gamma^i$ (equivalently $\gamma^0 (\gamma^\mu)^{\dagger} \gamma^0 = \gamma^\mu$), the free **Dirac equation** is $(i\gamma^\mu \partial_\mu - m)\psi = 0$. Defining the **Dirac adjoint** $\bar{\psi} = \psi^{\dagger}\gamma^0$ (necessary because $\psi^{\dagger}\psi$ is the time component of a four-vector, not a Lorentz scalar!), the adjoint equation is $i(\partial_\mu\bar{\psi})\gamma^\mu + m\bar{\psi} = 0$. The resulting **Dirac four-current** $j^\mu = \bar{\psi}\gamma^\mu\psi$ satisfies $\partial_\mu j^\mu = 0$ with strictly nonnegative density $j^0 = \psi^{\dagger}\psi \ge 0$.

## Plane-wave eigenspaces and positive/negative energy projectors

Inserting $\psi(x) = u(p)e^{-ip\cdot x}$ gives $(\not{p} - m)u(p) = 0$, while $\psi(x) = v(p)e^{+ip\cdot x}$ gives $(\not{p} + m)v(p) = 0$. Multiplying by $\not{p} + m$ yields $(p^2 - m^2)u(p) = 0$, imposing the relativistic dispersion relation $E(\mathbf{p}) = \pm\sqrt{|\mathbf{p}|^2 + m^2}$. In the Dirac Hamiltonian form $i\partial_t\psi = H_D\psi$ with $H_D = -i\boldsymbol{\alpha}\cdot\nabla + m\beta$ ($\beta = \gamma^0$, $\alpha^i = \gamma^0\gamma^i$), the $4 \times 4$ matrix $H_D(\mathbf{p}) = \boldsymbol{\alpha}\cdot\mathbf{p} + m\beta$ satisfies $H_D(\mathbf{p})^2 = (|\mathbf{p}|^2 + m^2)I_4$ and $\operatorname{Tr}(H_D(\mathbf{p})) = 0$, forcing two eigenvalues $+E_{\mathbf{p}}$ (particle spin up/down) and two eigenvalues $-E_{\mathbf{p}}$ (antiparticle spin up/down).

## Spin completeness sums and chirality decomposition

Using covariant normalization $\bar{u}_s(p)u_{s'}(p) = 2m\delta_{ss'}$ and $\bar{v}_s(p)v_{s'}(p) = -2m\delta_{ss'}$, the spin polarization sums evaluate cleanly to $\sum_{s=1}^2 u_s(p)\bar{u}_s(p) = \not{p} + mI_4$ and $\sum_{s=1}^2 v_s(p)\bar{v}_s(p) = \not{p} - mI_4$. Furthermore, the chiral projectors $P_{L, R} = \frac{1}{2}(I \mp \gamma_5)$ decompose every Dirac bispinor into left- and right-handed Weyl components $\psi = \psi_L + \psi_R$, which decouple completely in the massless limit $m = 0$ and couple exclusively through the mass term $m(\bar{\psi}_L\psi_R + \bar{\psi}_R\psi_L)$.

## Definition

On Minkowski spacetime $(\mathbb{R}^{1,3}, \eta)$ with $\eta = \operatorname{diag}(+1, -1, -1, -1)$ and natural units $\hbar = c = 1$, the **free Dirac equation** for a four-component spinor field $\psi \colon \mathbb{R}^{1,3} \to \mathbb{C}^4$ of mass $m \ge 0$ is
$$(i\gamma^\mu \partial_\mu - m)\psi = 0.$$
Its **Dirac adjoint** is $\bar{\psi} = \psi^{\dagger}\gamma^0$ and its **conserved four-current** is $j^\mu = \bar{\psi}\gamma^\mu\psi$.

## Theorem

**Klein-Gordon Factorization, Current Conservation and Spectral Symmetry.** Let $\psi \in C^2(\mathbb{R}^{1,3}; \mathbb{C}^4)$ solve $(i\gamma^\mu\partial_\mu - m)\psi = 0$ with $\gamma^0(\gamma^\mu)^{\dagger}\gamma^0 = \gamma^\mu$. Then:
1. Every component of $\psi$ solves the Klein-Gordon equation $(\Box + m^2)\psi = 0$;
2. The current $j^\mu = \bar{\psi}\gamma^\mu\psi$ obeys $\partial_\mu j^\mu = 0$ with $j^0 = \psi^{\dagger}\psi \ge 0$;
3. For every $\mathbf{p} \in \mathbb{R}^3$, the momentum-space Dirac Hamiltonian $H_D(\mathbf{p}) = \boldsymbol{\alpha}\cdot\mathbf{p} + m\beta$ has eigenvalues $+E_{\mathbf{p}}$ (multiplicity 2) and $-E_{\mathbf{p}}$ (multiplicity 2), where $E_{\mathbf{p}} = \sqrt{|\mathbf{p}|^2 + m^2}$.

## Proof

For (1), apply the operator $(-i\gamma^\nu\partial_\nu - m)$ to $(i\gamma^\mu\partial_\mu - m)\psi = 0$:
$$0 = (-i\gamma^\nu\partial_\nu - m)(i\gamma^\mu\partial_\mu - m)\psi = (\gamma^\nu\gamma^\mu\partial_\nu\partial_\mu + m^2)\psi.$$
Because $\partial_\nu\partial_\mu$ is symmetric in $(\mu, \nu)$, replace $\gamma^\nu\gamma^\mu$ by $\frac{1}{2}\{\gamma^\nu, \gamma^\mu\} = \eta^{\nu\mu}I_4$, yielding $(\eta^{\mu\nu}\partial_\mu\partial_\nu + m^2)\psi = (\Box + m^2)\psi = 0$.

For (2), take the Hermitian conjugate of $i\gamma^\mu\partial_\mu\psi = m\psi$ to get $-i(\partial_\mu\psi^{\dagger})(\gamma^\mu)^{\dagger} = m\psi^{\dagger}$. Multiply on the right by $\gamma^0$ and use $(\gamma^\mu)^{\dagger}\gamma^0 = \gamma^0\gamma^\mu$:
$$-i(\partial_\mu\bar{\psi})\gamma^\mu = m\bar{\psi}.$$
Now compute the four-divergence of $j^\mu = \bar{\psi}\gamma^\mu\psi$:
$$\partial_\mu(\bar{\psi}\gamma^\mu\psi) = (\partial_\mu\bar{\psi})\gamma^\mu\psi + \bar{\psi}\gamma^\mu(\partial_\mu\psi) = (im\bar{\psi})\psi + \bar{\psi}(-im\psi) = 0,$$
while $j^0 = \psi^{\dagger}(\gamma^0)^2\psi = \psi^{\dagger}\psi \ge 0$.

For (3), note that $\alpha^i = \gamma^0\gamma^i$ and $\beta = \gamma^0$ are Hermitian, traceless and satisfy $\{\alpha^i, \alpha^j\} = 2\delta^{ij}I_4$, $\{\alpha^i, \beta\} = 0$ and $\beta^2 = I_4$. Squaring $H_D(\mathbf{p})$ gives
$$H_D(\mathbf{p})^2 = \sum_{i, j} \frac{1}{2}\{\alpha^i, \alpha^j\}p_i p_j + m\sum_i \{\alpha^i, \beta\}p_i + m^2\beta^2 = (|\mathbf{p}|^2 + m^2)I_4 = E_{\mathbf{p}}^2 I_4.$$
Thus every eigenvalue of the Hermitian $4 \times 4$ matrix $H_D(\mathbf{p})$ is $+E_{\mathbf{p}}$ or $-E_{\mathbf{p}}$. Because $\operatorname{Tr}(H_D(\mathbf{p})) = \sum p_i\operatorname{Tr}(\alpha^i) + m\operatorname{Tr}(\beta) = 0$, the sum of the four eigenvalues vanishes, forcing exact multiplicities 2 for $+E_{\mathbf{p}}$ and 2 for $-E_{\mathbf{p}}$.

## Worked example

Consider a Dirac particle of mass $m = 3$ moving with three-momentum $\mathbf{p} = (0, 0, 4)$ (natural units $\hbar = c = 1$). Its relativistic energy is $E = \sqrt{4^2 + 3^2} = 5$. Using the spin completeness identity $\sum_s u_s(p)\bar{u}_s(p) = \not{p} + mI_4$ and $\sum_{s'} u_{s'}(q)\bar{u}_{s'}(q) = \not{q} + mI_4$ for a second on-shell momentum $q = (5, 0, 0, -4)$ (head-on scattering, $p\cdot q = 25 - (-16) = 41$), compute the spin-summed squared amplitude $\operatorname{Tr}\bigl((\not{p} + m)(\not{q} + m)\bigr)$:
$$\operatorname{Tr}\bigl((\not{p} + m)(\not{q} + m)\bigr) = \operatorname{Tr}(\not{p}\not{q}) + m\operatorname{Tr}(\not{p} + \not{q}) + m^2\operatorname{Tr}(I_4) = 4(p\cdot q) + 0 + 4m^2 = 4(41) + 4(9) = 200.$$
Notice that the trace depends only on Lorentz invariants $p\cdot q$ and $m^2$.

## Counterexample

If one replaces the Dirac adjoint $\bar{\psi} = \psi^{\dagger}\gamma^0$ with the naive Euclidean inner product $\psi^{\dagger}\psi$ to build a "Lorentz scalar" mass term $m\psi^{\dagger}\psi$, Lorentz invariance breaks! Under a pure Lorentz boost $S(\Lambda) = \exp(\frac{\eta}{2}\gamma^0\gamma^3)$, $S(\Lambda)$ is Hermitian (not unitary!), so $S(\Lambda)^{\dagger} S(\Lambda) = \exp(\eta\gamma^0\gamma^3) \neq I_4$. By contrast, $\gamma^0 S(\Lambda)^{\dagger} \gamma^0 = S(\Lambda)^{-1}$, proving $\bar{\psi}\psi$ is Lorentz-invariant while $\psi^{\dagger}\psi$ transforms as the zero-th component $j^0$ of a four-vector.

### Common mistake

Students often interpret the Dirac equation solely as a single-particle relativistic Schrodinger equation and attempt to confine a particle inside a potential step $V_0 > 2m$ while conserving single-particle number. In that regime the Klein paradox mixes positive- and negative-energy spinors (pair creation), showing that a consistent interacting theory requires second quantization (quantum electrodynamics) where the negative-energy modes become antiparticle creation operators.

## Related concepts

This lesson builds on Clifford algebras and gamma-matrix representations and Time-dependent Schrodinger equation. It provides the foundation for Parity, charge conjugation and time-reversal symmetries.
