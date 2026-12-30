# Transfer-matrix solution of the one-dimensional Ising model

Evaluating an $N$-spin partition function directly requires summing $2^N$ terms — infeasible even for $N = 100$. In one dimension, however, each spin interacts only with its immediate neighbors, so the sum over spin configurations factorizes into the $N$-th power of a tiny $2 \times 2$ positive **transfer matrix** $T$. Diagonalizing $T$ gives the exact partition function $Z_N = \lambda_+^N + \lambda_-^N$ in closed form for every $N$, computes the exact correlation length $\xi = 1/\ln(\lambda_+/\lambda_-)$ and delivers an immediate mathematical proof that the 1D finite-range Ising model has **no phase transition** at any positive temperature!

## Construction of the 2x2 transfer matrix

Consider $N$ Ising spins $\sigma_1, \dots, \sigma_N \in \{-1, +1\}$ on a periodic ring ($\sigma_{N+1} \equiv \sigma_1$) with Hamiltonian $H_N(\sigma) = -J\sum_{i=1}^N \sigma_i\sigma_{i+1} - h\sum_{i=1}^N \sigma_i$. Symmetrizing the magnetic field across each bond writes $e^{-\beta H_N(\sigma)} = \prod_{i=1}^N T_{\sigma_i, \sigma_{i+1}}$, where the symmetric $2 \times 2$ **transfer matrix** (indexed by $+1, -1$) is
$$T = \begin{pmatrix} e^{\beta(J + h)} & e^{-\beta J} \\ e^{-\beta J} & e^{\beta(J - h)} \end{pmatrix}.$$
Summing over $\sigma_1, \dots, \sigma_N$ performs $N$ matrix multiplications and closes the loop via the trace:
$$Z_N^{\mathrm{per}}(\beta, h) = \operatorname{Tr}(T^N) = \lambda_+^N + \lambda_-^N.$$

## Exact eigenvalues and analyticity of the free energy

Because $T$ is a real symmetric matrix with strictly positive entries, the **Perron-Frobenius theorem** guarantees a strictly dominant largest eigenvalue $\lambda_+ > |\lambda_-| \ge 0$ for all finite $\beta > 0$ and $h \in \mathbb{R}$! Explicitly solving $\det(T - \lambda I) = 0$ gives
$$\lambda_{\pm} = e^{\beta J}\cosh(\beta h) \pm \sqrt{e^{2\beta J}\sinh^2(\beta h) + e^{-2\beta J}}.$$
In the thermodynamic limit $N \to \infty$, the subleading term $(\lambda_-/\lambda_+)^N \to 0$ exponentially fast, yielding the exact pressure $\psi(\beta, h) = \lim_{N \to \infty}\frac{1}{N}\ln(\lambda_+^N + \lambda_-^N) = \ln\lambda_+$. At zero field $h = 0$, $\lambda_+ = 2\cosh(\beta J)$ and $\lambda_- = 2\sinh(\beta J)$. Because the expression inside the square root $e^{2\beta J}\sinh^2(\beta h) + e^{-2\beta J} \ge e^{-2\beta J} > 0$ never vanishes for any finite $\beta > 0$, $\lambda_+(\beta, h)$ is **real-analytic everywhere**, proving the absence of phase transitions at $T > 0$!

## Spin correlations and exponential correlation length

Using the eigenbasis of $T$, the two-point correlation function at zero field $h = 0$ on the periodic ring evaluates exactly to $\langle \sigma_1 \sigma_{1+r} \rangle_N = \frac{\lambda_+^{N-r}\lambda_-^r + \lambda_-^{N-r}\lambda_+^r}{\lambda_+^N + \lambda_-^N}$. Letting $N \to \infty$ gives the pure exponential decay
$$\langle \sigma_0 \sigma_r \rangle = \left(\frac{\lambda_-}{\lambda_+}\right)^{|r|} = \bigl(\tanh(\beta J)\bigr)^{|r|} = e^{-|r|/\xi}, \qquad \xi(\beta) = \frac{1}{\ln(\lambda_+/\lambda_-)} = -\frac{1}{\ln\tanh(\beta J)}.$$
As $\beta \to \infty$ ($T \to 0$), $\xi(\beta) \sim \frac{1}{2}e^{2\beta J}$ diverges — showing that $T = 0$ is the zero-temperature critical point of the 1D Ising chain.

## Definition

For the 1D nearest-neighbor Ising ring of length $N$ at inverse temperature $\beta > 0$, coupling $J$ and field $h$, the **transfer matrix** is the symmetric $2 \times 2$ positive matrix
$$T = \begin{pmatrix} e^{\beta(J + h)} & e^{-\beta J} \\ e^{-\beta J} & e^{\beta(J - h)} \end{pmatrix},$$
with eigenvalues $\lambda_+ > |\lambda_-|$. The **correlation length** (for $J > 0$) is $\xi = 1/\ln(\lambda_+ / |\lambda_-|)$.

## Theorem

**Exact Solution and Absence of 1D Phase Transitions.** For the 1D nearest-neighbor Ising model at any $\beta > 0$ and $h \in \mathbb{R}$:
1. $Z_N^{\mathrm{per}}(\beta, h) = \operatorname{Tr}(T^N) = \lambda_+^N + \lambda_-^N$;
2. The limiting pressure $\psi(\beta, h) = \ln\lambda_+(\beta, h)$ is real-analytic on $(0, \infty) \times \mathbb{R}$;
3. At $h = 0$, the infinite-volume magnetization vanishes ($\langle \sigma_0 \rangle = 0$) and $\langle \sigma_0 \sigma_r \rangle = (\tanh(\beta J))^{|r|} \to 0$ exponentially as $|r| \to \infty$.

## Proof

For (1), expand $\operatorname{Tr}(T^N) = \sum_{\sigma_1, \dots, \sigma_N \in \{\pm 1\}} T_{\sigma_1\sigma_2} T_{\sigma_2\sigma_3}\cdots T_{\sigma_N\sigma_1}$. Since $T_{\sigma\tau} = \exp(\beta J \sigma\tau + \frac{\beta h}{2}(\sigma + \tau))$, the product equals $\exp\bigl(\beta J\sum_{i=1}^N \sigma_i\sigma_{i+1} + \beta h\sum_{i=1}^N \sigma_i\bigr) = e^{-\beta H_N^{\mathrm{per}}(\sigma)}$. Because $T$ is real symmetric, it diagonalizes as $T = O\operatorname{diag}(\lambda_+, \lambda_-)O^T$, so $\operatorname{Tr}(T^N) = \lambda_+^N + \lambda_-^N$.

For (2), compute the characteristic polynomial $\lambda^2 - \operatorname{Tr}(T)\lambda + \det(T) = 0$ with $\operatorname{Tr}(T) = 2e^{\beta J}\cosh(\beta h)$ and $\det(T) = e^{2\beta J} - e^{-2\beta J} = 2\sinh(2\beta J)$. The quadratic formula gives
$$\lambda_{\pm} = e^{\beta J}\cosh(\beta h) \pm \sqrt{e^{2\beta J}\cosh^2(\beta h) - e^{2\beta J} + e^{-2\beta J}} = e^{\beta J}\cosh(\beta h) \pm \sqrt{e^{2\beta J}\sinh^2(\beta h) + e^{-2\beta J}}.$$
Because $e^{-2\beta J} > 0$ for all finite $\beta > 0$, the discriminant is strictly positive, so $\lambda_+ > |\lambda_-|$ strictly and $\lambda_+$ is a real-analytic function of $(\beta, h)$. Dividing $\ln Z_N = N\ln\lambda_+ + \ln(1 + (\lambda_-/\lambda_+)^N)$ by $N$ and letting $N \to \infty$ gives $\psi(\beta, h) = \ln\lambda_+$, which is real-analytic everywhere on $(0, \infty) \times \mathbb{R}$.

For (3), at $h = 0$, $T$ has orthonormal eigenvectors $v_+ = \frac{1}{\sqrt{2}}(1, 1)^T$ and $v_- = \frac{1}{\sqrt{2}}(1, -1)^T$; the Pauli operator $\Sigma = \operatorname{diag}(1, -1)$ swaps them ($\Sigma v_+ = v_-$). Hence
$$\langle \sigma_1 \sigma_{1+r} \rangle_N = \frac{\operatorname{Tr}(\Sigma T^r \Sigma T^{N-r})}{\operatorname{Tr}(T^N)} = \frac{\lambda_-^r \lambda_+^{N-r} + \lambda_+^r \lambda_-^{N-r}}{\lambda_+^N + \lambda_-^N} \xrightarrow{N \to \infty} \left(\frac{\lambda_-}{\lambda_+}\right)^r = \bigl(\tanh(\beta J)\bigr)^r.$$
Also $\frac{\partial \psi}{\partial (\beta h)}\big|_{h=0} = \frac{e^{\beta J}\sinh(0)}{\lambda_+(\beta, 0)} = 0$, so there is zero spontaneous magnetization at every $T > 0$.

## Worked example

Consider a periodic 1D Ising chain of $N = 4$ spins at $h = 0$ with $\beta J = \ln 2$ (so $e^{\beta J} = 2$ and $e^{-\beta J} = 1/2$). The transfer matrix is
$$T = \begin{pmatrix} 2 & 1/2 \\ 1/2 & 2 \end{pmatrix}.$$
Its eigenvalues are $\lambda_+ = 2 + 1/2 = 2.5$ and $\lambda_- = 2 - 1/2 = 1.5$. The exact periodic partition function is
$$Z_4^{\mathrm{per}} = \lambda_+^4 + \lambda_-^4 = (2.5)^4 + (1.5)^4 = 39.0625 + 5.0625 = 44.125.$$
The ratio is $\tanh(\ln 2) = \frac{\lambda_-}{\lambda_+} = \frac{1.5}{2.5} = 0.6$, so in the infinite chain the distance-3 correlation is $\langle \sigma_0 \sigma_3 \rangle = (0.6)^3 = 0.216$.

## Counterexample

The **absence of phase transition** in 1D relies critically on **finite-range** interactions (which keep the transfer matrix finite-dimensional and strictly positive). If one adds a **long-range** ferromagnetic pair interaction $J(r) = r^{-\alpha}$ with $1 < \alpha \le 2$ (Dyson's 1D long-range Ising model, 1969), the interaction cannot be encoded in any finite-dimensional transfer matrix; Dyson proved that the 1D chain **does undergo a genuine ferromagnetic phase transition** with spontaneous magnetization $m^*(\beta) > 0$ at low temperature! Conversely, at $T = 0$ ($\beta = \infty$), the off-diagonal entry $e^{-\beta J} \to 0$ loses strict positivity, $\lambda_-/\lambda_+ \to 1$ and Perron-Frobenius uniqueness breaks down.

### Common mistake

Students often confuse the periodic partition function $Z_N^{\mathrm{per}} = \lambda_+^N + \lambda_-^N$ with the open-chain (free boundary) partition function $Z_N^{\mathrm{free}} = 2(2\cosh(\beta J))^{N-1}$ at $h = 0$. On an open chain there are only $N - 1$ bonds (not $N$), so $Z_N^{\mathrm{free}} = \langle \mathbf{1}, T^{N-1}\mathbf{1} \rangle$ has no $\lambda_-^{N-1}$ term at $h = 0$ because $\mathbf{1} = (1, 1)^T$ is purely along the eigenvector $v_+$; both still yield the exact same thermodynamic limit $\psi = \ln\lambda_+$.

## Related concepts

This lesson builds on Lattice spin models and finite-volume Gibbs measures and Matrix diagonalization. It provides the foundation for Peierls contour argument for 2D Ising phase transition and Real-space renormalization group and coarse graining.
