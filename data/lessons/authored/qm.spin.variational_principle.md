# Rayleigh-Ritz variational principle

Perturbation theory requires a solvable nearby reference $\hat{H}_0$ plus a small coupling parameter. When no small parameter exists—such as the two-electron helium atom or polyatomic molecules—the Rayleigh-Ritz variational principle provides a rigorous upper bound: for ANY normalizable trial state $|\psi\rangle$, the Rayleigh quotient $\langle\psi|\hat{H}|\psi\rangle/\langle\psi|\psi\rangle$ is always greater than or equal to the exact ground-state energy $E_0$. Minimizing over trial parameters delivers remarkably accurate energies and underpins Hartree-Fock theory, density functional theory and variational quantum eigensolvers.

## Variational upper bound on ground-state energy

Expanding normalized $|\psi\rangle = \sum_n c_n|E_n\rangle$ ($E_0 \le E_1 \le \dots$) yields $\langle\hat{H}\rangle = \sum_n |c_n|^2 E_n \ge E_0$, with equality iff $|\psi\rangle$ is an exact ground state. Because $E[\psi]$ is stationary at $|E_0\rangle$, an $\mathcal{O}(\epsilon)$ state error causes only an $\mathcal{O}(\epsilon^2)$ energy overestimate.

## Parametric optimization of trial wavefunctions

Choosing a smooth trial family $\psi(x; \alpha)$ satisfying boundary conditions, compute $E(\alpha) = \langle T\rangle(\alpha) + \langle V\rangle(\alpha)$ and minimize via $\mathrm{d}E/\mathrm{d}\alpha = 0$. For helium with screened nuclear charge $Z_{\text{eff}}^* = Z - \frac{5}{16} = \frac{27}{16}$, this yields $E_0 \le -77.5\,\mathrm{eV}$ (within $1.9\%$ of experiment).

## Excited-state bounds and subspace Rayleigh-Ritz matrices

Any trial state strictly orthogonal to $|E_0\rangle$ (such as an odd-parity state in a symmetric well) obeys $E[\psi] \ge E_1$. Minimizing over linear combinations $\sum_{i=1}^M c_i|\phi_i\rangle$ solves the generalized eigenvalue problem $\mathbf{H}\mathbf{c} = E\mathbf{S}\mathbf{c}$, whose $k$-th root bounds $E_k$ from above.

## Definition

For a Hermitian Hamiltonian $\hat{H}$ bounded below with ground energy $E_0$ ($\mathrm{J}$ or $\mathrm{eV}$) and nonzero trial state $|\psi\rangle$ in its domain:
$$E[\psi] = \frac{\langle\psi|\hat{H}|\psi\rangle}{\langle\psi|\psi\rangle} \ge E_0, \qquad \left.\frac{\partial E(\alpha)}{\partial\alpha_j}\right|_{\alpha = \alpha^*} = 0 \implies E_0 \le E(\alpha^*).$$

## Derivation

Expanding normalized $|\psi\rangle = \sum c_n|n\rangle$ in exact eigenstates ($E_0 \le E_1 \le \dots$) yields $\langle\psi|\hat{H}|\psi\rangle - E_0 = \sum_{n\ge 1} |c_n|^2(E_n - E_0) \ge 0$. For $|\psi\rangle = (|0\rangle + \epsilon|\delta\rangle)/\sqrt{1 + \epsilon^2}$ ($\langle 0|\delta\rangle = 0$),
$$E[\psi] = E_0 + \epsilon^2(\langle\delta|\hat{H}|\delta\rangle - E_0) + \mathcal{O}(\epsilon^4),$$
proving $\mathcal{O}(\epsilon^2)$ energy error from an $\mathcal{O}(\epsilon)$ trial state.

## Worked example

Estimate $E_0$ of $V(x) = \lambda x^4$ via Gaussian $\psi(x;\alpha) = (2\alpha/\pi)^{1/4}e^{-\alpha x^2}$ ($\langle T\rangle = \frac{\hbar^2}{2m}\alpha$, $\langle x^4\rangle = \frac{3}{16\alpha^2}$) for $\hbar^2/(2m) = 2.0\,\mathrm{eV\cdot nm^2}$ and $\lambda = \frac{16}{3}\,\mathrm{eV/nm^4}$.

1. $E(\alpha) = 2.0\alpha + 1.0\alpha^{-2}\,\mathrm{eV}$; setting $\mathrm{d}E/\mathrm{d}\alpha = 2 - 2\alpha^{-3} = 0$ gives $\alpha^* = 1.0\,\mathrm{nm^{-2}}$ ($E''(1) = 6 > 0$).
2. Upper bound: $E(\alpha^*) = 3.0\,\mathrm{eV} \ge E_0$ (satisfying quartic virial $\langle T\rangle = 2\langle V\rangle$).

## Limiting cases and validity

When the trial family includes the true ground state (Gaussian for QHO or $e^{-\alpha r}$ for hydrogen), $E(\alpha^*) = E_0$ is exact. Trial functions violating boundary conditions or containing uncompensated slope discontinuities lie outside $\hat{H}$'s domain and can produce invalid estimates below $E_0$. The method provides an upper bound only, not a lower bound.

### Common mistake

Students frequently omit the normalization denominator $\langle\psi|\psi\rangle$ or apply the method to excited states without enforcing orthogonality to all lower eigenstates. Always divide by $\langle\psi|\psi\rangle$ and verify boundary continuity.

## Related concepts

This lesson builds on Hermitian operators and spectral measurement and Optimization problems. It connects directly to Courant-Fischer min-max principle for eigenvalues.
