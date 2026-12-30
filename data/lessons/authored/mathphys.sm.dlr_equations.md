# Infinite-volume Gibbs states and DLR equations

In any finite box $\Lambda \Subset \mathbb{Z}^d$, the partition function $Z_\Lambda^\eta$ is a finite sum of analytic exponentials, so phase transitions and spontaneous symmetry breaking are mathematically impossible. Yet on the infinite lattice $\mathbb{Z}^d$, the total Hamiltonian $H(\sigma) = -J\sum_{\langle x, y\rangle}\sigma_x\sigma_y$ diverges and the Boltzmann formula $Z^{-1}e^{-\beta H(\sigma)}$ is meaningless! Dobrushin, Lanford and Ruelle (DLR) solved this foundational crisis by characterizing infinite-volume equilibrium states **conditionally**: a probability measure $\mu$ on $\Omega = \{-1, +1\}^{\mathbb{Z}^d}$ is a Gibbs state if its conditional distribution inside every finite subvolume $\Lambda$, given the spins outside $\Lambda$, matches the exact finite-volume Gibbs kernel $\gamma_\Lambda$.

## Consistency of Gibbs specifications and the DLR condition

For every finite $\Lambda \Subset \mathbb{Z}^d$, the finite-volume Gibbs measure $\gamma_\Lambda(\cdot \mid \eta)$ is a probability kernel from $\Omega$ (with the $\sigma$-algebra $\mathcal{F}_{\Lambda^c}$ outside $\Lambda$) to $\Omega$. Because energies are additive across disjoint regions, these kernels satisfy the **consistency tower property**: whenever $\Delta \subset \Lambda \Subset \mathbb{Z}^d$, integrating $\gamma_\Delta$ against $\gamma_\Lambda$ recovers $\gamma_\Lambda$ ($\gamma_\Lambda \gamma_\Delta = \gamma_\Lambda$). An infinite-volume probability measure $\mu \in \mathcal{M}_1(\Omega)$ satisfies the **DLR equations** if $\mu \gamma_\Lambda = \mu$ for every finite $\Lambda \Subset \mathbb{Z}^d$, i.e., for every bounded local observable $f$,
$$\int_\Omega f(\omega)\,d\mu(\omega) = \int_\Omega \left(\sum_{\sigma_\Lambda \in \Omega_\Lambda} f(\sigma_\Lambda \eta_{\Lambda^c})\,\gamma_\Lambda(\sigma_\Lambda \mid \eta)\right) d\mu(\eta).$$

## Existence by compactness and convex structure of G(gamma)

Because the single-spin space $\{-1, +1\}$ is finite, Tychonoff's theorem makes the infinite product space $\Omega = \{-1, +1\}^{\mathbb{Z}^d}$ compact in the product topology; by Prokhorov's theorem (Banach-Alaoglu), the space of probability measures $\mathcal{M}_1(\Omega)$ is weakly compact. Extracting a weak limit point of finite-volume measures $\gamma_{\Lambda_n}(\cdot \mid \eta)$ as $\Lambda_n \uparrow \mathbb{Z}^d$ proves that the set $\mathcal{G}(\gamma)$ of DLR Gibbs states is **always nonempty** for finite-range interactions. Moreover, $\mathcal{G}(\gamma)$ is a convex Choquet simplex: its extreme points are the pure thermodynamic phases (characterized by trivial tail $\sigma$-algebra $\mathcal{F}_\infty$).

## Phase coexistence as non-uniqueness of DLR states

A **first-order phase transition** is rigorously defined as $|\mathcal{G}(\gamma)| > 1$: multiple distinct infinite-volume probability measures satisfy the exact same local DLR conditional equations! For the 2D ferromagnetic Ising model at $h = 0$ and low temperature ($\beta > \beta_c$), taking $\Lambda_n \uparrow \mathbb{Z}^2$ with all-plus boundary conditions yields a pure state $\mu^+$ with $\langle \sigma_0 \rangle_{\mu^+} = m^{*}(\beta) > 0$, whereas all-minus boundary conditions yield $\mu^-$ with $\langle \sigma_0 \rangle_{\mu^-} = -m^{*}(\beta) < 0$. Any convex combination $\alpha\mu^+ + (1-\alpha)\mu^-$ ($\alpha \in [0, 1]$) is also a DLR Gibbs state.

## Definition

A **Gibbs specification** for a finite-range (or absolutely summable) interaction on $\Omega = S^{\mathbb{Z}^d}$ ($S$ finite) is the family of finite-volume Boltzmann probability kernels $\{\gamma_\Lambda(\cdot \mid \eta)\}_{\Lambda \Subset \mathbb{Z}^d}$ satisfying consistency $\gamma_\Lambda\gamma_\Delta = \gamma_\Lambda$ whenever $\Delta \subset \Lambda$. A probability measure $\mu \in \mathcal{M}_1(\Omega)$ is an **infinite-volume Gibbs state** ($\mu \in \mathcal{G}(\gamma)$) if it satisfies the **DLR equations**:
$$\mu(\cdot \mid \mathcal{F}_{\Lambda^c})(\eta) = \gamma_\Lambda(\cdot \mid \eta) \quad \mu\text{-a.s.}, \qquad \text{equivalently } \mu\gamma_\Lambda = \mu \text{ for all }\Lambda \Subset \mathbb{Z}^d.$$

## Theorem

**Existence and Convexity of DLR Gibbs States.** Let $\gamma = \{\gamma_\Lambda\}_{\Lambda \Subset \mathbb{Z}^d}$ be the Gibbs specification of a finite-range interaction on $\Omega = S^{\mathbb{Z}^d}$ with finite spin space $S$. Then:
1. For any boundary condition $\eta \in \Omega$ and any exhausting sequence $\Lambda_n \uparrow \mathbb{Z}^d$, every weak limit point $\mu$ of $\{\gamma_{\Lambda_n}(\cdot \mid \eta)\}_{n \ge 1}$ belongs to $\mathcal{G}(\gamma)$; in particular, $\mathcal{G}(\gamma) \neq \emptyset$.
2. $\mathcal{G}(\gamma)$ is a nonempty weakly compact convex subset of $\mathcal{M}_1(\Omega)$.

## Proof

Because $S$ is finite and discrete, $\Omega = S^{\mathbb{Z}^d}$ is compact and metrizable in the product topology; hence $\mathcal{M}_1(\Omega)$ is sequentially compact in the weak topology (convergence on every continuous function $f \in C(\Omega)$). Thus the sequence $\mu_n = \gamma_{\Lambda_n}(\cdot \mid \eta)$ has at least one weakly convergent subsequence $\mu_{n_k} \to \mu \in \mathcal{M}_1(\Omega)$.

Fix an arbitrary finite volume $\Delta \Subset \mathbb{Z}^d$ and any continuous function $f \in C(\Omega)$. Because the interaction has finite range $R$, the conditional Hamiltonian $H_\Delta^\zeta(\sigma_\Delta)$ depends only on spins $\zeta_y$ within distance $R$ of $\Delta$, a finite set! Therefore the function $(\gamma_\Delta f)(\zeta) = \sum_{\sigma_\Delta} f(\sigma_\Delta \zeta_{\Delta^c})\,\gamma_\Delta(\sigma_\Delta \mid \zeta)$ is itself a continuous function in $C(\Omega)$ (quasilocality of $\gamma$). Since $\Lambda_{n_k} \uparrow \mathbb{Z}^d$, for all sufficiently large $k$ we have $\Delta \subset \Lambda_{n_k}$. By specification consistency $\gamma_{\Lambda_{n_k}}\gamma_\Delta = \gamma_{\Lambda_{n_k}}$,
$$\int_\Omega (\gamma_\Delta f)\,d\mu_{n_k} = (\gamma_{\Lambda_{n_k}}\gamma_\Delta f)(\eta) = (\gamma_{\Lambda_{n_k}} f)(\eta) = \int_\Omega f\,d\mu_{n_k}.$$
Passing to the limit $k \to \infty$ using weak convergence $\mu_{n_k} \to \mu$ and continuity of both $f$ and $\gamma_\Delta f$ yields $\int_\Omega (\gamma_\Delta f)\,d\mu = \int_\Omega f\,d\mu$, proving $\mu\gamma_\Delta = \mu$. Hence $\mu \in \mathcal{G}(\gamma)$. Linearity of $\mu \mapsto \mu\gamma_\Delta - \mu$ immediately implies $\mathcal{G}(\gamma)$ is convex and weakly closed inside compact $\mathcal{M}_1(\Omega)$, hence compact.

## Worked example

Check the single-site DLR equation ($\Lambda = \{0\}$) for the nearest-neighbor Ising model on $\mathbb{Z}^d$ with coordination number $z = 2d$, coupling $J > 0$ and external field $h = 0$. Given the $z$ nearest neighbors $\eta_y$ ($y \sim 0$) with sum $S_0(\eta) = \sum_{y \sim 0} \eta_y$, the single-site conditional expectation of $\sigma_0$ is
$$\gamma_{\{0\}}(\sigma_0 \mid \eta) = \frac{e^{\beta J S_0(\eta)} - e^{-\beta J S_0(\eta)}}{e^{\beta J S_0(\eta)} + e^{-\beta J S_0(\eta)}} = \tanh\!\bigl(\beta J S_0(\eta)\bigr).$$
On the square lattice ($d = 2, z = 4$), if three neighbors are $+1$ and one is $-1$, then $S_0(\eta) = 2$ and $\gamma_{\{0\}}(\sigma_0 = +1 \mid \eta) = \frac{e^{2\beta J}}{e^{2\beta J} + e^{-2\beta J}} = \frac{1}{1 + e^{-4\beta J}}$. At $\beta J = 0.5$, $\mathbb{P}(\sigma_0 = +1 \mid S_0 = 2) = \frac{1}{1 + e^{-2}} \approx 0.8808$ and $\mathbb{E}[\sigma_0 \mid S_0 = 2] = \tanh(1) \approx 0.7616$. Integrating over $\eta$ yields the exact DLR identity $\langle \sigma_0 \rangle_\mu = \langle \tanh(\beta J \sum_{y \sim 0} \sigma_y) \rangle_\mu$.

## Counterexample

If **quasilocality** fails (for example, an infinite-range interaction that is NOT absolutely summable or a non-compact spin space $S = \mathbb{R}$ without a confining potential), DLR existence fails. Consider massless harmonic spins $\phi_x \in \mathbb{R}$ on $\mathbb{Z}^2$ with interaction $\frac{1}{2}\sum_{x \sim y}(\phi_x - \phi_y)^2$ (the 2D Gaussian free field). Because random walk in $d = 2$ is recurrent, the single-site variance diverges logarithmically as $\Lambda_n \uparrow \mathbb{Z}^2$ ($\operatorname{Var}_{\Lambda_n}(\phi_0) \sim \frac{1}{2\pi}\ln|\Lambda_n| \to \infty$), so the sequence $\gamma_{\Lambda_n}(\cdot \mid 0)$ is NOT tight and **no infinite-volume Gibbs state exists** on $\mathbb{R}^{\mathbb{Z}^2}$!

### Common mistake

Students sometimes think that because the symmetric mixture $\mu = \frac{1}{2}\mu^+ + \frac{1}{2}\mu^-$ satisfies $\langle \sigma_0 \rangle_\mu = 0$ at low temperature in 2D, it represents a physically disordered paramagnetic phase. In fact $\mu$ is a **non-extremal** convex mixture whose long-range correlation $\lim_{|x| \to \infty}\langle \sigma_0 \sigma_x \rangle_\mu = (m^{*})^2 > 0$ fails cluster decomposition; any actual macroscopic sample realizes a single pure extremal phase $\mu^+$ or $\mu^-$.

## Related concepts

This lesson builds on Lattice spin models and finite-volume Gibbs measures. It provides the foundation for Peierls contour argument for 2D Ising phase transition and High-temperature and cluster expansions.
