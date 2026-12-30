# Time-independent nondegenerate perturbation theory

Only a few Hamiltonians—the infinite well, harmonic oscillator and hydrogen atom—solve in closed form. Real systems nearly always include small extra terms such as external electric fields (Stark shift), anharmonic bond terms ($\beta x^4$) or potential floor defects. Time-independent Rayleigh-Schrodinger perturbation theory expands eigenvalues and eigenstates of $\hat{H} = \hat{H}_0 + \lambda\hat{H}'$ in powers of $\lambda$, delivering accurate energy shifts directly from matrix elements of $\hat{H}'$ in the known unperturbed basis.

## First-order energy shift ($E_n^{(1)} = \langle n^{(0)}|\hat{H}'|n^{(0)}\rangle$)

To leading order, a nondegenerate level shifts by the perturbation's expectation value in the unperturbed state: $E_n^{(1)} = \langle n^{(0)}|\hat{H}'|n^{(0)}\rangle$. Any odd perturbation (like $-q\mathcal{E}x$) gives $E_n^{(1)} = 0$ in every parity eigenstate, requiring second-order theory.

## Second-order energy correction and level repulsion

Second-order shifts sum virtual couplings to all $m \neq n$: $E_n^{(2)} = \sum_{m\neq n} |\langle m^{(0)}|\hat{H}'|n^{(0)}\rangle|^2 / (E_n^{(0)} - E_m^{(0)})$. Higher levels push $E_n$ down while lower levels push $E_n$ up (level repulsion); consequently the ground state always obeys $E_0^{(2)} \le 0$.

## First-order wavefunction mixing and validity criterion

The perturbed state mixes in other levels as $|n^{(1)}\rangle = \sum_{m\neq n} [H'_{mn}/(E_n^{(0)} - E_m^{(0)})]|m^{(0)}\rangle$. Perturbation theory requires small mixing: $|H'_{mn}| \ll |E_n^{(0)} - E_m^{(0)}|$ for all $m \neq n$.

## Definition

For $\hat{H} = \hat{H}_0 + \hat{H}'$ ($\mathrm{J}$ or $\mathrm{eV}$) with nondegenerate $\hat{H}_0|n^{(0)}\rangle = E_n^{(0)}|n^{(0)}\rangle$ and $H'_{mn} = \langle m^{(0)}|\hat{H}'|n^{(0)}\rangle$:
$$E_n^{(1)} = H'_{nn}, \qquad E_n^{(2)} = \sum_{m \neq n}\frac{|H'_{mn}|^2}{E_n^{(0)} - E_m^{(0)}}, \qquad |n^{(1)}\rangle = \sum_{m \neq n}\frac{H'_{mn}}{E_n^{(0)} - E_m^{(0)}}|m^{(0)}\rangle.$$

## Derivation

Expand $E_n = E_n^{(0)} + \lambda E_n^{(1)} + \lambda^2 E_n^{(2)} + \dots$ and $|n\rangle = |n^{(0)}\rangle + \lambda|n^{(1)}\rangle + \dots$ with $\langle n^{(0)}|n^{(k)}\rangle = 0$ ($k \ge 1$) inside $(\hat{H}_0 + \lambda\hat{H}')|n\rangle = E_n|n\rangle$. At $\mathcal{O}(\lambda^1)$, $(\hat{H}_0 - E_n^{(0)})|n^{(1)}\rangle = (E_n^{(1)} - \hat{H}')|n^{(0)}\rangle$. Projecting onto $\langle n^{(0)}|$ gives $E_n^{(1)} = H'_{nn}$; projecting onto $\langle m^{(0)}|$ ($m \neq n$) yields $\langle m^{(0)}|n^{(1)}\rangle = H'_{mn}/(E_n^{(0)} - E_m^{(0)})$. Projecting $\mathcal{O}(\lambda^2)$ onto $\langle n^{(0)}|$ gives $E_n^{(2)} = \langle n^{(0)}|\hat{H}'|n^{(1)}\rangle = \sum_{m\neq n} |H'_{mn}|^2/(E_n^{(0)} - E_m^{(0)})$.

## Worked example

Unperturbed levels $E_1^{(0)} = 0$, $E_2^{(0)} = 4.0\,\mathrm{eV}$ and $E_3^{(0)} = 10.0\,\mathrm{eV}$ experience $H'_{11} = 0.20\,\mathrm{eV}$, $H'_{21} = 0.40\,\mathrm{eV}$ and $H'_{31} = 0.50\,\mathrm{eV}$. Find $E_1$ through second order.

1. First order: $E_1^{(1)} = +0.20\,\mathrm{eV}$.
2. Second order:
$$E_1^{(2)} = \frac{0.40^2}{0 - 4.0} + \frac{0.50^2}{0 - 10.0} = -0.040 - 0.025 = -0.065\,\mathrm{eV} < 0.$$
Unit check: $\mathrm{eV^2}/\mathrm{eV} = \mathrm{eV}$. Total: $E_1 \approx 0.135\,\mathrm{eV}$.

## Limiting cases and validity

As $\lambda \to 0$, $E_n^{(1)} \propto \lambda \to 0$ and $E_n^{(2)} \propto \lambda^2 \to 0$. For a QHO in a uniform electric field $-q\mathcal{E}\hat{x}$, $E_n^{(2)} = -q^2\mathcal{E}^2/(2 m\omega^2)$ is exact to all orders. When coupled states become degenerate ($E_m^{(0)} = E_n^{(0)}$ with $H'_{mn} \neq 0$), denominators diverge and degenerate perturbation theory is required.

### Common mistake

A classic sign error is writing $E_m^{(0)} - E_n^{(0)}$ in the denominator instead of $E_n^{(0)} - E_m^{(0)}$, falsely pushing the ground state upward. Always check that $E_0^{(2)} \le 0$.

## Related concepts

This lesson builds on Hermitian operators and spectral measurement and Power series. It leads directly to Degenerate perturbation theory and fine structure.
