# Courant-Fischer min-max principle for eigenvalues

Exact diagonalization of a Schrodinger operator $H = -\Delta + V$ is possible only for a handful of solvable potentials. For every other quantum system — helium atoms, molecules, quantum dots — the Courant-Fischer min-max principle turns eigenvalue estimation into an exact variational problem over finite-dimensional subspaces of the operator domain. Beyond giving rigorous upper bounds on ground-state energies through trial wavefunctions, the min-max characterization controls excited-state energies, proves eigenvalue monotonicity when potentials or domains change and establishes how many bound states a potential well supports.

## Rayleigh quotients and the ground-state variational bound

For a self-adjoint operator $H$ bounded from below on $\mathcal{H}$, the **Rayleigh quotient** of a nonzero vector $\psi \in \mathcal{D}(H)$ (or more generally in the form domain $\mathcal{Q}(H)$) is $R_H(\psi) = \frac{\langle \psi, H\psi \rangle}{\|\psi\|^2}$. By the spectral theorem, the bottom of the spectrum satisfies $E_0 = \inf \sigma(H) = \inf_{0 \neq \psi \in \mathcal{D}(H)} R_H(\psi)$. Consequently every normalized trial state $\psi$ yields a strict upper bound $\langle \psi, H\psi \rangle \ge E_0$, with equality if and only if $\psi$ is a ground-state eigenfunction.

## Min-max characterization of excited states

To access the $n$-th eigenvalue $\mu_n(H)$ below the essential spectrum threshold $\Sigma = \inf \sigma_{\mathrm{ess}}(H)$ without already knowing the first $n-1$ exact eigenvectors, Courant and Fischer minimize the worst-case Rayleigh quotient over all $n$-dimensional subspaces $W \subset \mathcal{D}(H)$:
$$\mu_n(H) = \inf_{\substack{W \subset \mathcal{D}(H) \\ \dim W = n}} \;\sup_{\substack{\psi \in W \\ \|\psi\| = 1}} \langle \psi, H\psi \rangle = \sup_{\phi_1, \dots, \phi_{n-1} \in \mathcal{H}} \;\inf_{\substack{\psi \in \mathcal{D}(H),\, \|\psi\| = 1 \\ \psi \perp \phi_1, \dots, \phi_{n-1}}} \langle \psi, H\psi \rangle.$$
If $\mu_n(H) < \Sigma$, then $\mu_n(H)$ is the $n$-th discrete eigenvalue counted with multiplicity; if $\mu_n(H) = \Sigma$, then $H$ has fewer than $n$ eigenvalues strictly below $\Sigma$.

## Domain monotonicity and eigenvalue comparison

Min-max immediately implies two powerful comparison laws. First, if $H_1 \le H_2$ in the quadratic-form sense ($\langle \psi, H_1\psi \rangle \le \langle \psi, H_2\psi \rangle$ on a common domain), then $\mu_n(H_1) \le \mu_n(H_2)$ for every $n \ge 1$. Second, for Dirichlet Laplacians on nested open domains $\Omega_1 \subset \Omega_2$, extending functions by zero embeds $H_0^1(\Omega_1) \subset H_0^1(\Omega_2)$, enlarging the pool of $n$-dimensional subspaces $W$ and forcing $\lambda_n^{\mathrm{Dir}}(\Omega_2) \le \lambda_n^{\mathrm{Dir}}(\Omega_1)$: shrinking a box pushes every energy level upward.

## Definition

Let $H$ be a semibounded self-adjoint operator on an infinite-dimensional Hilbert space $\mathcal{H}$ with form domain $\mathcal{Q}(H)$ and essential spectrum bottom $\Sigma = \inf \sigma_{\mathrm{ess}}(H)$ (setting $\Sigma = +\infty$ if $\sigma_{\mathrm{ess}}(H) = \emptyset$). For each integer $n \ge 1$, the **$n$-th min-max value** is
$$\mu_n(H) = \inf_{\substack{W \subset \mathcal{D}(H) \\ \dim W = n}} \;\sup_{\substack{\psi \in W \\ \|\psi\| = 1}} \langle \psi, H\psi \rangle.$$

## Theorem

**Courant-Fischer Min-Max Theorem (Reed-Simon).** For every $n \ge 1$, either:
1. $H$ has at least $n$ eigenvalues (counted with multiplicity) below $\Sigma$, in which case $\mu_n(H) = \lambda_n(H)$ is the $n$-th lowest eigenvalue; or
2. $H$ has fewer than $n$ eigenvalues below $\Sigma$, in which case $\mu_n(H) = \Sigma$ and $\mu_k(H) = \Sigma$ for all $k \ge n$.

## Proof

We prove the finite-multiplicity discrete case where $\lambda_1 \le \lambda_2 \le \dots \le \lambda_n < \Sigma$ with orthonormal eigenvectors $e_1, \dots, e_n$ (the general case splits $\mathcal{H}$ via the spectral projection $E_H((-\infty, \Sigma))$).

*Upper bound ($\mu_n \le \lambda_n$)*: Choose the $n$-dimensional subspace $W_0 = \operatorname{span}\{e_1, \dots, e_n\} \subset \mathcal{D}(H)$. Any unit vector $\psi = \sum_{k=1}^n c_k e_k \in W_0$ satisfies $\sum_{k=1}^n |c_k|^2 = 1$ and
$$\langle \psi, H\psi \rangle = \sum_{k=1}^{n} \lambda_k |c_k|^2 \le \lambda_n \sum_{k=1}^{n} |c_k|^2 = \lambda_n.$$
Hence $\sup_{\psi \in W_0, \|\psi\|=1} \langle \psi, H\psi \rangle \le \lambda_n$, giving $\mu_n(H) \le \lambda_n$.

*Lower bound ($\mu_n \ge \lambda_n$)*: Let $W \subset \mathcal{D}(H)$ be any $n$-dimensional subspace, and consider the $(n-1)$-dimensional subspace $V_{n-1} = \operatorname{span}\{e_1, \dots, e_{n-1}\}$. The linear projection $P_{n-1} \colon W \to V_{n-1}$ maps an $n$-dimensional space into an $(n-1)$-dimensional space, so by rank-nullity $\ker(P_{n-1}) = W \cap V_{n-1}^{\perp}$ has dimension at least 1. Pick a unit vector $\psi \in W \cap V_{n-1}^{\perp}$. Because $E_H((-\infty, \lambda_n)) \psi = 0$ on $V_{n-1}^{\perp}$ (all spectrum on $V_{n-1}^{\perp}$ lies in $[\lambda_n, \infty)$), the spectral theorem yields
$$\langle \psi, H\psi \rangle = \int_{[\lambda_n, \infty)} \lambda\,d\langle \psi, E_H(\lambda)\psi \rangle \ge \lambda_n \int_{[\lambda_n, \infty)} d\langle \psi, E_H(\lambda)\psi \rangle = \lambda_n.$$
Therefore $\sup_{\psi \in W, \|\psi\|=1} \langle \psi, H\psi \rangle \ge \lambda_n$ for every $n$-dimensional $W$, proving $\mu_n(H) \ge \lambda_n$. Combining both inequalities gives $\mu_n(H) = \lambda_n$.

## Worked example

Consider the symmetric $3 \times 3$ matrix Hamiltonian
$$H = \begin{pmatrix} 5 & 2 & 0 \\ 2 & 5 & 0 \\ 0 & 0 & 9 \end{pmatrix},$$
whose exact eigenvalues are $\lambda_1 = 3$, $\lambda_2 = 7$ and $\lambda_3 = 9$. Test a normalized trial vector $\psi = (3/5, -4/5, 0)^{T}$ for $\lambda_1$:
$$H\psi = \begin{pmatrix} 15/5 - 8/5 \\ 6/5 - 20/5 \\ 0 \end{pmatrix} = \begin{pmatrix} 7/5 \\ -14/5 \\ 0 \end{pmatrix}, \qquad R_H(\psi) = \frac{21 + 56}{25} = \frac{77}{25} = 3.08 \ge 3 = \lambda_1.$$
For $\lambda_2$, restrict $H$ to the 2D trial subspace $W = \operatorname{span}\{(1, 0, 0)^T, (0, 0, 1)^T\}$: the restricted matrix is $\operatorname{diag}(5, 9)$ with largest eigenvalue $9 \ge 7 = \lambda_2$, confirming the Courant-Fischer upper bound.

## Counterexample

The theorem requires $H$ to be **bounded from below**. For the free Dirac operator $H_D = -i\boldsymbol{\alpha}\cdot\nabla + m\beta$ on $L^2(\mathbb{R}^3; \mathbb{C}^4)$, the spectrum is $(-\infty, -m] \cup [m, +\infty)$, unbounded both above and below. Taking any $n$-dimensional subspace $W$ inside the negative-energy spectral subspace yields $\sup_{\psi \in W, \|\psi\|=1} \langle \psi, H_D\psi \rangle$ arbitrarily negative, so $\mu_n(H_D) = -\infty$ for every $n$ (variational collapse) and naive Rayleigh-Ritz minimization fails to locate positive-energy bound states.

### Common mistake

Students frequently apply the ground-state variational bound to an excited state $\lambda_2$ using a trial state $\psi$ that is only orthogonal to an *approximate* ground state $\tilde{e}_1$ rather than the exact ground state $e_1$. Because $\psi$ can retain a small component along $e_1$, $R_H(\psi)$ may dip *below* $\lambda_2$; to guarantee an upper bound on $\lambda_2$, one must diagonalize $H$ on a full two-dimensional trial subspace $W$ and take its larger eigenvalue (Hylleraas-Undheim-MacDonald interlacing).

## Related concepts

This lesson builds on Discrete and essential spectrum of Schrodinger operators and Rayleigh-Ritz variational principle. It underlies variational quantum chemistry and spectral geometry bounds.
