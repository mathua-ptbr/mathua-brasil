# Existence of the thermodynamic limit for free energy

Macroscopic thermodynamics treats free energy as an extensive quantity: doubling a crystal's volume doubles its Helmholtz free energy, independent of the shape of the container or the spins frozen along its walls. For a finite lattice box $\Lambda \Subset \mathbb{Z}^d$, however, boundary terms perturb the finite-volume free energy density $f_\Lambda^\eta = -\frac{1}{\beta|\Lambda|}\ln Z_\Lambda^\eta$. Proving the **existence of the thermodynamic limit** establishes that as $\Lambda$ grows in the sense of van Hove (so its surface-to-volume ratio $|\partial\Lambda|/|\Lambda| \to 0$), $f_\Lambda^\eta$ converges to a single convex, boundary-independent limit $f(\beta, h)$ — guaranteeing well-defined specific heat and isothermal compressibility.

## Surface-to-volume control and van Hove convergence

For a finite box $\Lambda \Subset \mathbb{Z}^d$, define its **boundary** $\partial\Lambda = \{x \in \Lambda : \exists\,y \in \Lambda^c,\; \|x - y\|_1 = 1\}$. A sequence of finite volumes $\Lambda_n \Subset \mathbb{Z}^d$ converges to $\mathbb{Z}^d$ **in the sense of van Hove** if $|\Lambda_n| \to \infty$ and $|\partial\Lambda_n|/|\Lambda_n| \to 0$. For a $d$-dimensional cube $B_L = \{1, \dots, L\}^d$, the volume is $L^d$ while the boundary size is $O(2d L^{d-1})$, so $|\partial B_L|/|B_L| \le 2d/L \to 0$. Because every site on $\partial\Lambda$ has at most $2d$ neighbors outside $\Lambda$, changing the boundary condition $\eta$ to $\eta'$ shifts the nearest-neighbor Ising Hamiltonian by at most $|H_\Lambda^\eta(\sigma) - H_\Lambda^{\eta'}(\sigma)| \le 2d|J|\,|\partial\Lambda|$.

## Subadditivity along cubes and Fekete's lemma

To prove convergence of the **pressure** $\psi_\Lambda = \frac{1}{|\Lambda|}\ln Z_\Lambda^{\mathrm{free}}$ (related to free energy density by $f_\Lambda = -\beta^{-1}\psi_\Lambda$), tile a large cube $B_{mL}$ by $m^d$ disjoint translates of $B_L$. Deleting the interaction bonds crossing the interior interfaces between sub-cubes changes the Hamiltonian by at most $O(m^d \cdot d L^{d-1})$, decoupling $Z_{B_{mL}}$ into $(Z_{B_L})^{m^d}$ up to a surface factor $\exp(O(m^d L^{d-1}))$. Taking logarithms and dividing by $(mL)^d$ yields approximate superadditivity (or exact subadditivity after shifting by a surface term), forcing convergence via Fekete's lemma.

## Convexity, boundary independence and thermodynamic stability

Because $Z_\Lambda^\eta$ satisfies $e^{-\beta \Delta H_{\max}} Z_\Lambda^{\eta'} \le Z_\Lambda^\eta \le e^{+\beta \Delta H_{\max}} Z_\Lambda^{\eta'}$, the difference $|f_\Lambda^\eta - f_\Lambda^{\eta'}| \le 2d|J|\frac{|\partial\Lambda|}{|\Lambda|} \to 0$ vanishes in the van Hove limit: **every** boundary condition yields the exact same limiting free energy density $f(\beta, h)$! Moreover, Holder's inequality proves that $\psi_\Lambda(\beta, h)$ is convex in $(\beta, h)$, so its pointwise limit $\psi(\beta, h)$ is convex (hence continuous and differentiable almost everywhere) — ensuring nonnegative specific heat and susceptibility everywhere they exist.

## Definition

Let $\Lambda \Subset \mathbb{Z}^d$ be finite with nearest-neighbor Ising partition function $Z_\Lambda^\eta(\beta, h)$. The **finite-volume pressure** and **free-energy density** are
$$\psi_\Lambda^{\eta}(\beta, h) = \frac{1}{|\Lambda|}\ln Z_\Lambda^{\eta}(\beta, h), \qquad f_\Lambda^{\eta}(\beta, h) = -\frac{1}{\beta}\psi_\Lambda^{\eta}(\beta, h).$$
A sequence $\{\Lambda_n\}$ converges in the **van Hove sense** if $|\Lambda_n| \to \infty$ and $|\partial\Lambda_n|/|\Lambda_n| \to 0$.

## Theorem

**Existence and Boundary Independence of the Thermodynamic Limit.** For the nearest-neighbor Ising model on $\mathbb{Z}^d$ with coupling $J \in \mathbb{R}$, field $h \in \mathbb{R}$ and $\beta > 0$:
1. The limit $\psi(\beta, h) = \lim_{L \to \infty} \psi_{B_L}^{\mathrm{free}}(\beta, h)$ exists and is finite, convex in $(\beta, h)$ and continuous.
2. For any van Hove sequence $\Lambda_n$ and any sequence of boundary conditions $\eta_n \in \Omega$, $\lim_{n \to \infty} \psi_{\Lambda_n}^{\eta_n}(\beta, h) = \psi(\beta, h)$.

## Proof

First establish boundary independence on any finite $\Lambda$. Between two boundary conditions $\eta$ and $\eta'$, the boundary coupling difference satisfies $|H_\Lambda^{\eta}(\sigma) - H_\Lambda^{\eta'}(\sigma)| \le 2|J|\,|\partial_{\mathrm{edge}}\Lambda| \le 4d|J|\,|\partial\Lambda|$, where $\partial_{\mathrm{edge}}\Lambda$ counts edges between $\Lambda$ and $\Lambda^c$. Summing $e^{-\beta H_\Lambda^\eta}$ over $\sigma \in \Omega_\Lambda$ gives
$$e^{-4\beta d|J|\,|\partial\Lambda|} Z_\Lambda^{\eta'} \le Z_\Lambda^{\eta} \le e^{+4\beta d|J|\,|\partial\Lambda|} Z_\Lambda^{\eta'}.$$
Taking $\frac{1}{|\Lambda|}\ln$ yields $|\psi_\Lambda^{\eta} - \psi_\Lambda^{\eta'}| \le 4\beta d|J|\frac{|\partial\Lambda|}{|\Lambda|} \to 0$ along any van Hove sequence.

Next prove convergence of $\psi_{B_L}^{\mathrm{free}}$ for cubes $B_L = \{1, \dots, L\}^d$. Fix $L$ and let $N \gg L$; write $N = qL + r$ with $0 \le r < L$. Pack $q^d$ disjoint translates $B_L^{(1)}, \dots, B_L^{(q^d)}$ inside $B_N$, leaving a remainder set $R$ of size $|R| = N^d - (qL)^d \le d L N^{d-1}$. The number of edges connecting distinct sub-cubes or touching $R$ is bounded by $E_{\mathrm{cut}} \le d q^d L^{d-1} + 2d|R|$. Deleting these edges from $H_{B_N}^{\mathrm{free}}$ decouples $Z_{B_N}^{\mathrm{free}}$ into $(Z_{B_L}^{\mathrm{free}})^{q^d} \cdot 2^{|R|}$ (up to $\pm \beta|h|\,|R|$ from the magnetic field on $R$), yielding
$$\ln Z_{B_N}^{\mathrm{free}} \ge q^d \ln Z_{B_L}^{\mathrm{free}} - \beta|J|\,E_{\mathrm{cut}} - \beta|h|\,|R|.$$
Dividing by $N^d$ and letting $N \to \infty$ (where $(qL)^d/N^d \to 1$, $|R|/N^d \to 0$ and $E_{\mathrm{cut}}/N^d \to d/L$) gives
$$\liminf_{N \to \infty} \psi_{B_N}^{\mathrm{free}} \ge \psi_{B_L}^{\mathrm{free}} - \frac{\beta d|J|}{L}.$$
Taking $\limsup_{L \to \infty}$ on the right-hand side yields $\liminf_{N \to \infty} \psi_{B_N}^{\mathrm{free}} \ge \limsup_{L \to \infty} \psi_{B_L}^{\mathrm{free}}$, proving the limit $\psi(\beta, h)$ exists! Convexity follows from Holder's inequality applied to $Z_\Lambda(\lambda x_1 + (1-\lambda)x_2) \le Z_\Lambda(x_1)^\lambda Z_\Lambda(x_2)^{1-\lambda}$ in the parameter vector $x = (\beta J, \beta h)$; extending to arbitrary van Hove $\Lambda_n$ uses the same tiling bound with $B_L$-cubes covering the interior of $\Lambda_n$.

## Worked example

Consider a $d = 2$ square box $B_L = \{1, \dots, L\}^2$ with $L = 20$, $J = 1$ and $\beta = 0.5$. The box has $|B_L| = 20^2 = 400$ sites and exact edge boundary count $|\partial_{\mathrm{edge}} B_L| = 4L = 80$ edges leaving $B_L$ into $B_L^c$. Switching from all-plus ($\eta \equiv +1$) to free boundary conditions changes the Hamiltonian by at most $|J|\,|\partial_{\mathrm{edge}} B_L| = 80$, so the pressure difference is rigorously bounded by
$$\bigl|\psi_{B_{20}}^{+} - \psi_{B_{20}}^{\mathrm{free}}\bigr| \le \frac{\beta |J|\cdot 4L}{L^2} = \frac{0.5 \cdot 80}{400} = 0.10.$$
Doubling the box side to $L = 200$ reduces this rigorous boundary error bound tenfold to 0.01, and as $L \to \infty$ the error vanishes as $O(1/L)$.

## Counterexample

The **van Hove condition** $|\partial\Lambda_n|/|\Lambda_n| \to 0$ is crucial — and fails on non-amenable graphs such as the **Cayley tree (Bethe lattice)** of degree $z \ge 3$! On a binary Cayley tree ($z = 3$) of depth $n$, the number of sites is $|\Lambda_n| = 1 + 3(2^n - 1) \sim 3\cdot 2^n$, while the number of boundary leaves is $|\partial\Lambda_n| = 3\cdot 2^{n-1}$. Thus the surface-to-volume ratio stays strictly bounded away from zero: $|\partial\Lambda_n|/|\Lambda_n| \to 1/2 \neq 0$! Consequently, on the Bethe lattice, free boundary conditions and all-plus boundary conditions yield **strictly different** limiting free energies per site! Likewise, long-range interactions decaying slower than $r^{-d}$ (such as unscreened $1/r$ gravity in 3D) violate extensivity ($H \sim N^{5/3}$) so $f_\Lambda$ diverges as $|\Lambda| \to \infty$.

### Common mistake

Students sometimes confuse **boundary independence of the free energy density** $f(\beta, h)$ with **uniqueness of the Gibbs state** $\mu$. At low temperature ($T < T_c, h = 0$) in 2D, the plus-boundary and minus-boundary free energies converge to the exact same limit $f(\beta, 0)$, even though their Gibbs states $\mu^+ \neq \mu^-$ have opposite magnetizations $\pm m^*$: the phase transition appears as a *cusp* (discontinuity in $\partial f/\partial h$) at $h = 0$, not a jump in $f$ itself!

## Related concepts

This lesson builds on Lattice spin models and finite-volume Gibbs measures and Canonical partition function and free energy. It provides the foundation for Lee-Yang circle theorem and analyticity of free energy.
