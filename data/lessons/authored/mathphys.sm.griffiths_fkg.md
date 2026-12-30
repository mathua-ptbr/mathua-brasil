# Correlation inequalities: Griffiths and FKG

Exact solutions of lattice spin models exist only in special cases such as 1D chains and the 2D zero-field Ising model; in three dimensions or nonzero magnetic field, no closed-form partition function is known. Correlation inequalities bypass exact solvability by establishing rigorous monotonicity laws directly from the **sign** of ferromagnetic couplings $J_{xy} \ge 0$. Griffiths' inequalities (GKS) prove that spin products have nonnegative expectations and that raising any ferromagnetic coupling or magnetic field can only increase every spin correlation, while the Fortuin-Kasteleyn-Ginibre (FKG) inequality generalizes positive association to arbitrary increasing observables on distributive lattices!

## Griffiths first and second inequalities (GKS)

Consider a general ferromagnetic Ising Hamiltonian on a finite set $\Lambda$: $H(\sigma) = -\sum_{A \subset \Lambda} J_A \sigma_A$, where $\sigma_A = \prod_{x \in A} \sigma_x$ and **every** coupling satisfies $J_A \ge 0$ (including pair couplings $J_{\{x,y\}} \ge 0$ and positive fields $J_{\{x\}} = h_x \ge 0$). Griffiths (1967), extended by Kelly and Sherman (GKS), proved two fundamental inequalities for all subsets $A, B \subset \Lambda$:
1. **GKS-I**: $\langle \sigma_A \rangle \ge 0$;
2. **GKS-II**: $\langle \sigma_A \sigma_B \rangle - \langle \sigma_A \rangle\langle \sigma_B \rangle \ge 0$.

Because $\frac{\partial \langle \sigma_A \rangle}{\partial (\beta J_B)} = \langle \sigma_A \sigma_B \rangle - \langle \sigma_A \rangle\langle \sigma_B \rangle$, GKS-II says immediately that **every spin correlation $\langle \sigma_A \rangle$ is a nondecreasing function of every ferromagnetic coupling $J_B$**! Consequently, the critical inverse temperature $\beta_c(d)$ decreases monotonically with dimension $d$ ($\beta_c(\mathbb{Z}^3) \le \beta_c(\mathbb{Z}^2)$); the thermodynamic limit $\lim_{\Lambda \uparrow \mathbb{Z}^d} \langle \sigma_A \rangle_\Lambda^{\mathrm{free}}$ exists monotonically!

## FKG lattice condition and positive association

While GKS applies to monomials $\sigma_A$ at $h \ge 0$, the **FKG inequality** holds for *all* pairs of coordinate-wise **increasing** functions $f, g \colon \{-1, +1\}^\Lambda \to \mathbb{R}$ ($f(\sigma) \le f(\sigma')$ whenever $\sigma_x \le \sigma'_x$ for all $x$), for **arbitrary** real magnetic fields $h_x \in \mathbb{R}$ (even negative or spatially varying!). A strictly positive probability measure $\mu$ on $\Omega_\Lambda$ satisfies the **FKG lattice condition** if for all $\sigma, \tau \in \Omega_\Lambda$,
$$\mu(\sigma \vee \tau)\,\mu(\sigma \wedge \tau) \ge \mu(\sigma)\,\mu(\tau),$$
where $(\sigma \vee \tau)_x = \max(\sigma_x, \tau_x)$ and $(\sigma \wedge \tau)_x = \min(\sigma_x, \tau_x)$. Whenever $\mu$ satisfies the FKG lattice condition, every pair of increasing observables is positively correlated: $\langle fg \rangle_\mu \ge \langle f \rangle_\mu \langle g \rangle_\mu$.

## Stochastic dominance and monotonicity in boundary conditions

A direct consequence of FKG is **stochastic ordering** of boundary conditions: for ferromagnetic Ising models ($J_{xy} \ge 0$), $\eta \le \eta'$ implies $\langle f \rangle_\Lambda^\eta \le \langle f \rangle_\Lambda^{\eta'}$ for every increasing observable $f$. In particular, the all-plus Gibbs state $\mu^+$ and all-minus Gibbs state $\mu^-$ sandwich **every** infinite-volume DLR Gibbs state $\mu \in \mathcal{G}(\gamma)$: $\langle f \rangle_{\mu^-} \le \langle f \rangle_\mu \le \langle f \rangle_{\mu^+}$! Therefore $\mathcal{G}(\gamma)$ is a singleton (no phase transition) if and only if $\langle \sigma_0 \rangle_{\mu^+} = \langle \sigma_0 \rangle_{\mu^-}$!

## Definition

Equip $\Omega_\Lambda = \{-1, +1\}^\Lambda$ with the componentwise partial order $\sigma \le \tau \iff \sigma_x \le \tau_x$ for all $x \in \Lambda$, join $(\sigma \vee \tau)_x = \max(\sigma_x, \tau_x)$ and meet $(\sigma \wedge \tau)_x = \min(\sigma_x, \tau_x)$. A function $f \colon \Omega_\Lambda \to \mathbb{R}$ is **increasing** if $\sigma \le \tau \implies f(\sigma) \le f(\tau)$. A strictly positive probability measure $\mu$ on $\Omega_\Lambda$ satisfies the **FKG lattice condition** (log-supermodularity) if $\mu(\sigma \vee \tau)\mu(\sigma \wedge \tau) \ge \mu(\sigma)\mu(\tau)$ for all $\sigma, \tau \in \Omega_\Lambda$.

## Theorem

**Griffiths-Kelly-Sherman (GKS) and FKG Theorems.**
1. (**GKS**) For any finite ferromagnetic spin system $H(\sigma) = -\sum_{B \subset \Lambda} J_B \sigma_B$ with $J_B \ge 0$ for all $B$ and $\beta \ge 0$, every pair $A, B \subset \Lambda$ satisfies $\langle \sigma_A \rangle \ge 0$ and $\langle \sigma_A \sigma_B \rangle \ge \langle \sigma_A \rangle\langle \sigma_B \rangle$.
2. (**FKG**) If $\mu$ satisfies the FKG lattice condition on $\Omega_\Lambda$ (which holds for every nearest-neighbor ferromagnetic Ising measure with $J_{xy} \ge 0$ and arbitrary $h_x \in \mathbb{R}$), then $\langle fg \rangle_\mu \ge \langle f \rangle_\mu \langle g \rangle_\mu$ for all increasing functions $f, g \colon \Omega_\Lambda \to \mathbb{R}$.

## Proof

We prove GKS-I and GKS-II via Ginibre's duplicate-variable expansion (completely elementary and exact!).

For **GKS-I**, expand $e^{-\beta H(\sigma)} = \prod_B \sum_{n_B = 0}^{\infty} \frac{(\beta J_B)^{n_B}}{n_B!}(\sigma_B)^{n_B}$ into a sum of nonnegative coefficients times products $\sigma_C$. Because $\sum_{\sigma \in \{\pm 1\}^\Lambda} \sigma_C = 2^{|\Lambda|}$ if $C = \emptyset$ and 0 otherwise, every term in $Z\langle \sigma_A \rangle = \sum_\sigma \sigma_A e^{-\beta H(\sigma)}$ is nonnegative! Dividing by $Z > 0$ gives $\langle \sigma_A \rangle \ge 0$.

For **GKS-II**, introduce an independent copy $\tau \in \{\pm 1\}^\Lambda$ of the spins and symmetrize over $\sigma \leftrightarrow \tau$:
$$Z^2\bigl(\langle \sigma_A \sigma_B \rangle - \langle \sigma_A \rangle\langle \sigma_B \rangle\bigr) = \frac{1}{2}\sum_{\sigma, \tau} (\sigma_A - \tau_A)(\sigma_B - \tau_B)\exp\!\left(\sum_C \beta J_C(\sigma_C + \tau_C)\right).$$
Change variables to $\tau_x$ and $\rho_x = \sigma_x\tau_x \in \{-1, +1\}$, so $\sigma_C = \rho_C\tau_C$, $(\sigma_A - \tau_A)(\sigma_B - \tau_B) = (\rho_A - 1)(\rho_B - 1)\tau_{A \triangle B}$ and $\sigma_C + \tau_C = (\rho_C + 1)\tau_C$. Expanding the exponential in powers of $\beta J_C \ge 0$, every factor $(\rho_A - 1)(\rho_B - 1) \ge 0$ (both factors are nonpositive), every $(\rho_C + 1) \ge 0$ and every $\sum_\tau \tau_D \in \{0, 2^{|\Lambda|}\}$ is nonnegative! Hence every single summand is nonnegative, proving $\langle \sigma_A \sigma_B \rangle - \langle \sigma_A \rangle\langle \sigma_B \rangle \ge 0$.

For **FKG**, verify the lattice condition for ferromagnetic Ising $H(\sigma) = -\sum_{\{x,y\}} J_{xy}\sigma_x\sigma_y - \sum_x h_x \sigma_x$: $\ln\mu(\sigma\vee\tau) + \ln\mu(\sigma\wedge\tau) - \ln\mu(\sigma) - \ln\mu(\tau) = \beta\sum_{\{x,y\}} J_{xy}\bigl((\sigma_x\vee\tau_x)(\sigma_y\vee\tau_y) + (\sigma_x\wedge\tau_x)(\sigma_y\wedge\tau_y) - \sigma_x\sigma_y - \tau_x\tau_y\bigr)$. The field terms cancel identically since $(\sigma_x \vee \tau_x) + (\sigma_x \wedge \tau_x) = \sigma_x + \tau_x$, while on each edge the bracket equals 0 unless $\sigma_x \neq \tau_x$ and $\sigma_y \neq \tau_y$ with opposite alignments, in which case it equals $+4 \ge 0$. Because $J_{xy} \ge 0$, the FKG lattice condition holds!

## Worked example

Consider a two-spin ferromagnetic Ising system with $J > 0$ and $h = 0$ (where $\langle \sigma_1 \rangle = \langle \sigma_2 \rangle = 0$ and $\langle \sigma_1 \sigma_2 \rangle = \tanh(\beta J)$). Check GKS-II for $A = \{1\}$ and $B = \{2\}$:
$$\langle \sigma_1 \sigma_2 \rangle - \langle \sigma_1 \rangle\langle \sigma_2 \rangle = \tanh(\beta J) - 0 = \tanh(\beta J) > 0.$$
Now check the FKG inequality for the two increasing indicators $f(\sigma) = \mathbf{1}_{\{\sigma_1 = +1\}}$ and $g(\sigma) = \mathbf{1}_{\{\sigma_2 = +1\}}$ at $\beta J = \ln 2$ (where $\tanh(\beta J) = 0.6$): $\langle f \rangle = \langle g \rangle = 0.5$, while $\langle fg \rangle = \mu(+, +) = \frac{1 + \tanh(\beta J)}{4} = \frac{1.6}{4} = 0.40$. Indeed $\langle fg \rangle - \langle f \rangle\langle g \rangle = 0.40 - 0.25 = 0.15 > 0$.

## Counterexample

Both **ferromagnetism** ($J_{xy} \ge 0$) and **monotonicity of observables** are strictly required! First, take an **antiferromagnetic** two-spin pair with $J = -1 < 0$, $h = 0$ and $\beta = 1$: then $\langle \sigma_1 \sigma_2 \rangle = \tanh(-1) \approx -0.7616 < 0$, violating BOTH GKS-I and GKS-II (and violating the FKG lattice condition because $\sigma = (+,-)$, $\tau = (-,+)$ gives $\mu(+,+)\mu(-,-) < \mu(+,-)\mu(-,+)$!). Second, even for a ferromagnetic model ($J > 0$), if $h < 0$ then $\langle \sigma_1 \rangle < 0$ violates GKS-I (though FKG still holds for increasing observables!).

### Common mistake

Students sometimes confuse GKS-II with FKG and assume that $\langle \sigma_1 \sigma_2 \rangle \ge \langle \sigma_1 \rangle\langle \sigma_2 \rangle$ requires $h \ge 0$. Actually, because $f(\sigma) = \sigma_1$ and $g(\sigma) = \sigma_2$ are both increasing functions of the spins, the FKG inequality proves $\operatorname{Cov}(\sigma_1, \sigma_2) \ge 0$ for **all** real fields $h \in \mathbb{R}$ (positive OR negative); only GKS-I ($\langle \sigma_A \rangle \ge 0$) and higher-order GKS-II monomials (like $\sigma_1\sigma_2$, which is NOT increasing!) require $h \ge 0$.

## Related concepts

This lesson builds on Lattice spin models and finite-volume Gibbs measures. It is a central tool for proving monotonicity of critical temperatures, existence of infinite-volume limits and uniqueness criteria in statistical mechanics.
