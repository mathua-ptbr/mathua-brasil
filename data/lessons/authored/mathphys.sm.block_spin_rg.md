# Real-space renormalization group and coarse graining

Near a continuous phase transition, the correlation length $\xi$ diverges to infinity, meaning fluctuations look statistically self-similar across all length scales between the lattice spacing $a$ and $\xi$. Kadanoff's block-spin idea and Wilson's renormalization group (RG) exploit this self-similarity by systematically integrating out short-wavelength spins inside blocks of linear size $b > 1$ to produce an effective Hamiltonian on a coarser lattice of spacing $ba$ with renormalized couplings $K' = \mathcal{R}_b(K)$. Tracing the flow of couplings under iterated coarse graining explains how macroscopic physics forgets microscopic lattice details and flows toward universal fixed points.

## Decimation and block-spin coarse graining

Let $K = \beta J$ denote the dimensionless coupling of an Ising model on a lattice $\Lambda$. A **real-space RG transformation** $\mathcal{R}_b$ partitions $\Lambda$ into disjoint blocks $B_I$ of linear scale $b > 1$ (each containing $b^d$ spins) and assigns a single block spin $\sigma'_I \in \{-1, +1\}$ via a rule such as **decimation** (summing out intermediate spins while keeping every $b$-th spin) or **majority rule** (setting $\sigma'_I = \operatorname{sgn}(\sum_{x \in B_I} \sigma_x)$ for odd block size). Summing the Boltzmann weights over all internal spin degrees of freedom subject to fixed block spins yields the effective renormalized Hamiltonian $H'(\sigma')$ and a nonsingular bulk additive constant $g(K)$:
$$e^{-H'(\sigma') + N' g(K)} = \sum_{\sigma} P(\sigma' \mid \sigma)\,e^{-H(\sigma)}, \qquad N' = N / b^d.$$
Because $\sum_{\sigma'} P(\sigma' \mid \sigma) = 1$, the exact partition function is strictly preserved: $Z_{N}(K) = e^{N' g(K)} Z_{N/b^d}(K')$!

## Exact 1D decimation recursion and free-energy scaling

On the 1D zero-field Ising chain, **decimation** by scale factor $b = 2$ (summing out all even-indexed spins $\sigma_{2k}$) is completely exact! For each consecutive pair $(\sigma_{2k-1}, \sigma_{2k+1})$, summing over $\sigma_{2k} = \pm 1$ gives
$$\sum_{\sigma_{2k} = \pm 1} e^{K\sigma_{2k}(\sigma_{2k-1} + \sigma_{2k+1})} = 2\cosh\!\bigl(K(\sigma_{2k-1} + \sigma_{2k+1})\bigr) = e^{g(K) + K'\sigma_{2k-1}\sigma_{2k+1}}.$$
Matching the two cases $\sigma_{2k-1}\sigma_{2k+1} = \pm 1$ yields the exact closed-form recursion
$$\tanh(K') = \tanh^2(K), \qquad \text{or for general scale }b:\;\; \tanh(K') = \bigl(\tanh K\bigr)^b,$$
with $e^{2g(K)} = 4\cosh(2K)$. Dividing $\ln Z_N(K) = \frac{N}{b}\ln e^{g(K)} + \ln Z_{N/b}(K')$ by $N$ gives the fundamental **RG free-energy scaling equation** $\psi(K) = b^{-d} g(K) + b^{-d} \psi(\mathcal{R}_b(K))$!

## Scaling of correlation length and proliferation of couplings

Because coarse graining shrinks every physical distance by the scale factor $b$, the dimensionless correlation length transforms strictly as $\xi(\mathcal{R}_b(K)) = \xi(K) / b$. Consequently, any fixed point $K^* = \mathcal{R}_b(K^*)$ must have either $\xi(K^*) = 0$ (trivial high-temperature $K^* = 0$ or zero-temperature $K^* = \infty$ fixed points) or $\xi(K^*) = \infty$ (a nontrivial **critical** fixed point!). In dimensions $d \ge 2$, exact decimation generates next-nearest-neighbor and four-spin couplings, turning $\mathcal{R}_b$ into a map on an infinite-dimensional space of Hamiltonians.

## Definition

A **real-space renormalization group (RG) transformation** of linear scale factor $b > 1$ on $\mathbb{Z}^d$ is a Markov probability kernel $P(\sigma' \mid \sigma) \ge 0$ ($\sum_{\sigma'} P(\sigma' \mid \sigma) = 1$) mapping spins on $\Lambda$ to block spins on $\Lambda'$ ($|\Lambda'| = |\Lambda|/b^d$), inducing a map $K' = \mathcal{R}_b(K)$ on coupling vectors $K$ and a regular bulk constant $g(K)$ via
$$e^{|\Lambda'|g(K) - H_{K'}(\sigma')} = \sum_{\sigma} P(\sigma' \mid \sigma)\,e^{-H_K(\sigma)}.$$

## Theorem

**Exact 1D Decimation and Correlation-Length Scaling.** For the 1D nearest-neighbor zero-field Ising chain with coupling $K = \beta J \ge 0$ under exact $b$-site decimation ($b \ge 2$):
1. The renormalized coupling satisfies $\tanh(K') = (\tanh K)^b$, with exact fixed points ONLY at $K^* = 0$ (stable) and $K^* = \infty$ (unstable).
2. The dimensionless correlation length obeys $\xi(K') = \xi(K) / b$ identically.
3. The limiting pressure satisfies $\psi(K) = \frac{1}{b}g_b(K) + \frac{1}{b}\psi(K')$ where for $b = 2$, $g_2(K) = \frac{1}{2}\ln(4\cosh 2K)$.

## Proof

Consider $b = 2$ decimation (general $b$ follows immediately from $T^b$). Using the $2 \times 2$ zero-field transfer matrix $T(K) = \begin{pmatrix} e^K & e^{-K} \\ e^{-K} & e^K \end{pmatrix}$, summing over every even spin replaces $T(K)$ by $T(K)^2$:
$$T(K)^2 = \begin{pmatrix} e^{2K} + e^{-2K} & 2 \\ 2 & e^{2K} + e^{-2K} \end{pmatrix} = \begin{pmatrix} 2\cosh(2K) & 2 \\ 2 & 2\cosh(2K) \end{pmatrix}.$$
Equate $T(K)^2 = e^{g_2(K)} T(K') = e^{g_2(K)}\begin{pmatrix} e^{K'} & e^{-K'} \\ e^{-K'} & e^{K'} \end{pmatrix}$. Multiplying the diagonal and off-diagonal entries gives $e^{2g_2(K)} = 4\cosh(2K)$, so $g_2(K) = \frac{1}{2}\ln(4\cosh 2K)$. Dividing the off-diagonal entry by the diagonal entry yields
$$e^{-2K'} = \frac{1}{\cosh(2K)} \implies \tanh(K') = \frac{1 - e^{-2K'}}{1 + e^{-2K'}} = \frac{\cosh(2K) - 1}{\cosh(2K) + 1} = \tanh^2(K).$$
Similarly, for general integer $b \ge 2$, the eigenvalues of $T(K)^b$ are $(2\cosh K)^b$ and $(2\sinh K)^b$, whose ratio equals $(\tanh K)^b = \tanh(K')$.

For fixed points, $\tanh(K^*) = (\tanh K^*)^b$ on $[0, 1]$ has ONLY the solutions $\tanh K^* = 0$ ($K^* = 0$) and $\tanh K^* = 1$ ($K^* = \infty$); for every $0 < K < \infty$, $0 < \tanh K < 1$, so iterated decimation drives $\tanh(K^{(n)}) = (\tanh K)^{b^n} \to 0$, proving $K^* = 0$ is globally attracting on $[0, \infty)$ (confirming no $T > 0$ phase transition in 1D!). Finally, from $\xi(K) = -1/\ln\tanh(K)$, we check directly:
$$\xi(K') = -\frac{1}{\ln(\tanh K)^b} = -\frac{1}{b\ln\tanh(K)} = \frac{\xi(K)}{b},$$
and taking $\frac{1}{N}\ln\operatorname{Tr}(T(K)^N) = \frac{1}{N}\ln\bigl(e^{(N/b)g_b(K)}\operatorname{Tr}(T(K')^{N/b})\bigr)$ yields $\psi(K) = b^{-1}g_b(K) + b^{-1}\psi(K')$.

## Worked example

Apply $b = 2$ decimation on the 1D Ising chain starting from $t_0 = \tanh(K_0) = 0.8$ (so $K_0 = \operatorname{artanh}(0.8) = \frac{1}{2}\ln 9 = \ln 3 \approx 1.0986$).
- After 1 RG step: $t_1 = t_0^2 = (0.8)^2 = 0.64$.
- After 2 RG steps: $t_2 = t_1^2 = (0.64)^2 = 0.4096$.
- Check correlation lengths: $\xi_0 = -1/\ln(0.8) \approx 4.4814$, $\xi_1 = -1/\ln(0.64) = \xi_0/2 \approx 2.2407$ and $\xi_2 = \xi_0/4 \approx 1.1204$.
For a 2D triangular-lattice majority-rule block ($b = \sqrt{3}$, 3 spins per block) at high-temperature approximation $K' \approx 2K^2$, the nontrivial fixed point occurs at $K^* = 1/2$, illustrating how $d \ge 2$ develops an unstable critical fixed point $0 < K^* < \infty$!

## Counterexample

Real-space majority-rule RG does NOT always map a Gibbs state to a **Gibbs** state (the Griffiths-Pearce / van Enter-Fernandez-Sokal **RG pathology**, 1993)! On $\mathbb{Z}^2$ at very low temperature ($\beta \gg \beta_c$) with $2 \times 2$ or $3 \times 3$ majority-rule blocks, conditioning all exterior block spins to form an alternating checkerboard pattern can induce a phase transition inside the constrained internal micro-spins, breaking quasilocality of the renormalized measure $\mu'$. Thus the renormalized block-spin measure can fail to admit ANY absolutely summable effective Hamiltonian $H'$ at low temperature, showing that rigorous RG requires careful restriction to high-temperature or small-perturbation neighborhoods.

### Common mistake

Students frequently assume that the RG map $\mathcal{R}_b(K)$ itself becomes singular or non-analytic at the critical point $K_c$. On the contrary, $\mathcal{R}_b$ integrates out only a **finite** number of spins per block, so $\mathcal{R}_b(K)$ and $g(K)$ are completely smooth and analytic even right at $K = K_c$! The non-analyticity of the free energy $\psi(K)$ arises exclusively from iterating $\mathcal{R}_b$ infinitely many times near an unstable fixed point $K^*$.

## Related concepts

This lesson builds on Transfer-matrix solution of the one-dimensional Ising model. It provides the foundation for RG fixed points, scaling dimensions and universality.
