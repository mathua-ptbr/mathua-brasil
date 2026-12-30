# Lattice spin models and finite-volume Gibbs measures

Rigorous statistical mechanics studies how macroscopic thermodynamic behavior — magnetization, free energy, sharp phase transitions — emerges from local microscopic interactions among vast numbers of discrete degrees of freedom. In a lattice spin model, each site of a finite box $\Lambda \Subset \mathbb{Z}^d$ holds a spin $\sigma_x \in S$ (such as $\{-1, +1\}$ for Ising or $\{1, \dots, q\}$ for Potts), interacting with its neighbors and a fixed boundary configuration $\eta$ outside $\Lambda$. The finite-volume Gibbs measure weights every configuration by its Boltzmann factor $e^{-\beta H_\Lambda^\eta(\sigma)}$ and satisfies a strict variational principle: it is the unique probability distribution minimizing the Helmholtz free-energy functional.

## Configuration spaces, Hamiltonians and boundary conditions

Let $\Lambda \Subset \mathbb{Z}^d$ be a finite subset of the $d$-dimensional hypercubic lattice and let $\Omega_\Lambda = \{-1, +1\}^\Lambda$ be the finite configuration space of size $|\Omega_\Lambda| = 2^{|\Lambda|}$. For a fixed external boundary configuration $\eta \in \Omega = \{-1, +1\}^{\mathbb{Z}^d}$, the nearest-neighbor **Ising Hamiltonian** with coupling $J \in \mathbb{R}$ ($J > 0$ ferromagnetic, $J < 0$ antiferromagnetic) and magnetic field $h \in \mathbb{R}$ is
$$H_\Lambda^{\eta}(\sigma) = -J \sum_{\substack{\{x, y\} \subset \Lambda \\ \|x-y\|_1 = 1}} \sigma_x \sigma_y - J \sum_{\substack{x \in \Lambda,\, y \in \Lambda^c \\ \|x-y\|_1 = 1}} \sigma_x \eta_y - h \sum_{x \in \Lambda} \sigma_x.$$
Common boundary choices include free (dropping the second sum), all-plus ($\eta \equiv +1$), all-minus ($\eta \equiv -1$) and periodic (identifying opposite faces of a box into a torus).

## Finite-volume Gibbs distributions and partition functions

At inverse temperature $\beta = 1/(k_B T) > 0$, the **finite-volume Gibbs specification** is the probability measure on $\Omega_\Lambda$ given by
$$\mu_\Lambda^{\eta}(\sigma) = \frac{1}{Z_\Lambda^{\eta}(\beta, h)}\exp\!\bigl(-\beta H_\Lambda^{\eta}(\sigma)\bigr), \qquad Z_\Lambda^{\eta}(\beta, h) = \sum_{\sigma \in \Omega_\Lambda} \exp\!\bigl(-\beta H_\Lambda^{\eta}(\sigma)\bigr).$$
Because $Z_\Lambda^\eta$ is a finite sum of strictly positive analytic exponentials, every finite-volume expectation $\langle f \rangle_\Lambda^\eta = \sum_\sigma f(\sigma)\mu_\Lambda^\eta(\sigma)$ is real-analytic in $(\beta, h)$ — meaning genuine non-analytic phase transitions can NEVER occur in finite volume! Derivatives of $\ln Z_\Lambda^\eta$ directly generate cumulants: $\frac{\partial \ln Z}{\partial (\beta h)} = \langle M_\Lambda \rangle$ (magnetization) and $\frac{\partial^2 \ln Z}{\partial (\beta h)^2} = \operatorname{Var}(M_\Lambda) \ge 0$ (susceptibility).

## Gibbs variational principle and relative entropy

For any probability distribution $\nu$ on $\Omega_\Lambda$, define its **free-energy functional** $\mathcal{F}_\Lambda(\nu) = \mathbb{E}_\nu[H_\Lambda^\eta] - \beta^{-1} S(\nu)$, where $S(\nu) = -\sum_\sigma \nu(\sigma)\ln\nu(\sigma)$ is the Shannon entropy (in units $k_B = 1$). The Gibbs measure $\mu_\Lambda^\eta$ uniquely minimizes $\mathcal{F}_\Lambda(\nu)$, achieving the minimum value $-\beta^{-1}\ln Z_\Lambda^\eta$.

## Definition

Let $\Lambda \Subset \mathbb{Z}^d$ be finite, $\Omega_\Lambda = S^\Lambda$ be a finite spin configuration space, $H_\Lambda^\eta \colon \Omega_\Lambda \to \mathbb{R}$ be a Hamiltonian with boundary condition $\eta$ and $\beta > 0$. The **finite-volume Gibbs measure** is
$$\mu_\Lambda^{\eta}(\sigma) = \frac{e^{-\beta H_\Lambda^{\eta}(\sigma)}}{Z_\Lambda^{\eta}}, \qquad Z_\Lambda^{\eta} = \sum_{\omega \in \Omega_\Lambda} e^{-\beta H_\Lambda^{\eta}(\omega)}.$$
The **Kullback-Leibler divergence** (relative entropy) of $\nu$ with respect to $\mu$ is $D_{\mathrm{KL}}(\nu \| \mu) = \sum_{\sigma} \nu(\sigma)\ln\frac{\nu(\sigma)}{\mu(\sigma)}$.

## Theorem

**Finite-Volume Gibbs Variational Principle.** For every probability measure $\nu$ on $\Omega_\Lambda$,
$$\mathcal{F}_\Lambda(\nu) \equiv \sum_{\sigma \in \Omega_\Lambda} \nu(\sigma) H_\Lambda^{\eta}(\sigma) + \frac{1}{\beta}\sum_{\sigma \in \Omega_\Lambda} \nu(\sigma)\ln\nu(\sigma) \ge -\frac{1}{\beta}\ln Z_\Lambda^{\eta},$$
with equality if and only if $\nu = \mu_\Lambda^{\eta}$.

## Proof

Because $\mu_\Lambda^{\eta}(\sigma) = Z_\Lambda^{-1}e^{-\beta H_\Lambda^{\eta}(\sigma)} > 0$ for every $\sigma \in \Omega_\Lambda$, rewrite $\beta H_\Lambda^{\eta}(\sigma) = -\ln\mu_\Lambda^{\eta}(\sigma) - \ln Z_\Lambda^{\eta}$. Substitute this identity into $\beta\mathcal{F}_\Lambda(\nu)$:
$$\beta\mathcal{F}_\Lambda(\nu) = \sum_{\sigma \in \Omega_\Lambda} \nu(\sigma)\bigl(-\ln\mu_\Lambda^{\eta}(\sigma) - \ln Z_\Lambda^{\eta} + \ln\nu(\sigma)\bigr) = -\ln Z_\Lambda^{\eta} + \sum_{\sigma \in \Omega_\Lambda} \nu(\sigma)\ln\frac{\nu(\sigma)}{\mu_\Lambda^{\eta}(\sigma)},$$
where $0\ln 0 = 0$. Using the elementary strict inequality $\ln x \le x - 1$ for $x > 0$ (with equality if and only if $x = 1$) applied to $x = \mu_\Lambda^{\eta}(\sigma)/\nu(\sigma)$ on the support $A = \{\sigma : \nu(\sigma) > 0\}$, we get
$$-D_{\mathrm{KL}}(\nu \| \mu_\Lambda^{\eta}) = \sum_{\sigma \in A} \nu(\sigma)\ln\frac{\mu_\Lambda^{\eta}(\sigma)}{\nu(\sigma)} \le \sum_{\sigma \in A} \nu(\sigma)\left(\frac{\mu_\Lambda^{\eta}(\sigma)}{\nu(\sigma)} - 1\right) = \sum_{\sigma \in A}\mu_\Lambda^{\eta}(\sigma) - 1 \le 1 - 1 = 0.$$
Hence $D_{\mathrm{KL}}(\nu \| \mu_\Lambda^\eta) \ge 0$, giving $\mathcal{F}_\Lambda(\nu) \ge -\beta^{-1}\ln Z_\Lambda^\eta$. Equality requires both $\mu_\Lambda^\eta(\sigma)/\nu(\sigma) = 1$ on $A$ and $\sum_{\sigma \in A}\mu_\Lambda^\eta(\sigma) = 1$, forcing $\nu(\sigma) = \mu_\Lambda^\eta(\sigma)$ for all $\sigma \in \Omega_\Lambda$.

## Worked example

Consider a two-spin ferromagnetic Ising system ($\Lambda = \{1, 2\}$) with free boundary conditions, $J = 2$, $h = 0$ and $\beta = 0.5$. The four configurations $(\sigma_1, \sigma_2) \in \{-1, +1\}^2$ have energies $H(+,+) = H(-,-) = -2$ and $H(+,-) = H(-,+) = +2$. At $\beta = 0.5$, $\beta J = 1$, so the Boltzmann weights are $e^{+1}$ for each aligned pair and $e^{-1}$ for each anti-aligned pair. The partition function is
$$Z = 2e^{1} + 2e^{-1} = 4\cosh(1) \approx 6.1723.$$
The Gibbs probabilities are $\mu(+,+) = \mu(-,-) = \frac{e}{4\cosh 1} \approx 0.4404$ and $\mu(+,-) = \mu(-,+) = \frac{e^{-1}}{4\cosh 1} \approx 0.0596$. The spin-spin correlation is $\langle \sigma_1 \sigma_2 \rangle = \frac{2e^1 - 2e^{-1}}{2e^1 + 2e^{-1}} = \tanh(1) \approx 0.7616$.

## Counterexample

If the interaction is non-summable or we drop finite-volume normalization (allowing $Z = \infty$), the Gibbs measure fails to exist as a probability distribution. Even on a **single site** with an unbounded continuous spin $\phi \in \mathbb{R}$ and inverted potential $H(\phi) = -\phi^2$ at any $\beta > 0$, $\int_{\mathbb{R}} e^{+\beta\phi^2}\,d\phi = +\infty$, so no Gibbs measure exists and $\mathcal{F}(\nu)$ is unbounded below ($\inf_\nu \mathcal{F}(\nu) = -\infty$). Likewise, for a finite system at $h = 0$, $\langle \sigma_x \rangle_\Lambda^{\mathrm{free}} = 0$ identically by spin-flip symmetry $\sigma \mapsto -\sigma$, demonstrating why spontaneous magnetization cannot appear in finite volume without symmetry-breaking boundary conditions and the infinite-volume limit.

### Common mistake

Students often compute the energy of a finite Ising lattice by summing $\sum_{x \in \Lambda} \sum_{y \sim x} (-J\sigma_x\sigma_y)$ without a factor of $1/2$, double-counting every interior bond while counting boundary bonds only once. Always index sums over **unordered edges** $\{x, y\}$ (or include $\frac{1}{2}$ strictly on interior pairs $(x, y) \in \Lambda \times \Lambda$ and NOT on boundary pairs $(x, y) \in \Lambda \times \Lambda^c$).

## Related concepts

This lesson builds on Ising model and mean-field phase transitions and Conditional probability of an event. It provides the foundation for Infinite-volume Gibbs states and DLR equations, Existence of the thermodynamic limit for free energy, Transfer-matrix solution of the one-dimensional Ising model and Correlation inequalities: Griffiths and FKG.
