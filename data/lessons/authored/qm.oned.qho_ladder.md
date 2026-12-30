# Creation and annihilation ladder operators

Paul Dirac discovered an algebraic solution to the quantum harmonic oscillator that bypasses differential equations altogether. Factoring $\hat{H} = \frac{1}{2m}(\hat{p}^2 + m^2\omega^2\hat{x}^2)$ into adjoint lowering and raising operators $\hat{a}$ and $\hat{a}^\dagger$ derives every energy eigenvalue, matrix element and dipole selection rule from one commutator $[\hat{a}, \hat{a}^\dagger] = 1$. This ladder algebra forms the backbone of second quantization for photons, phonons and relativistic quantum fields.

## Ladder operator definitions and commutation algebra

Define $\hat{a} = \frac{1}{\sqrt{2}}(\hat{x}/x_0 + i\hat{p}/p_0)$ and $\hat{a}^\dagger = \frac{1}{\sqrt{2}}(\hat{x}/x_0 - i\hat{p}/p_0)$ with $x_0 = \sqrt{\hbar/(m\omega)}$ and $p_0 = \sqrt{m\hbar\omega}$. From $[\hat{x}, \hat{p}] = i\hbar$ follow $[\hat{a}, \hat{a}^\dagger] = 1$ and $\hat{H} = \hbar\omega(\hat{N} + \frac{1}{2})$, where $\hat{N} = \hat{a}^\dagger\hat{a}$ has eigenvalues $n = 0, 1, 2, \dots$.

## Action on Fock number states

On normalized Fock states $|n\rangle$, $\hat{a}|n\rangle = \sqrt{n}\,|n - 1\rangle$ ($\hat{a}|0\rangle = 0$) and $\hat{a}^\dagger|n\rangle = \sqrt{n + 1}\,|n + 1\rangle$. Every excited eigenstate builds algebraically from the vacuum as $|n\rangle = [(\hat{a}^\dagger)^n/\sqrt{n!}]|0\rangle$.

## Matrix elements, uncertainty products and selection rules

Inverting gives $\hat{x} = (x_0/\sqrt{2})(\hat{a} + \hat{a}^\dagger)$ and $\hat{p} = (i p_0/\sqrt{2})(\hat{a}^\dagger - \hat{a})$. Hence $\langle m|\hat{x}|n\rangle \neq 0$ only for $\Delta n = \pm 1$ while $\langle n|\hat{x}^2|n\rangle = (n + \frac{1}{2})x_0^2$ and $\langle n|\hat{p}^2|n\rangle = (n + \frac{1}{2})p_0^2$ give exact uncertainty $\sigma_x\sigma_p = (n + \frac{1}{2})\hbar$.

## Definition

With $x_0 = \sqrt{\hbar/(m\omega)}$ ($\mathrm{m}$) and $p_0 = \sqrt{m\hbar\omega}$ ($\mathrm{kg\cdot m/s}$), dimensionless $\hat{a}, \hat{a}^\dagger$ obey $[\hat{a}, \hat{a}^\dagger] = 1$, $\hat{H} = \hbar\omega(\hat{a}^\dagger\hat{a} + \frac{1}{2})$, $\hat{a}|n\rangle = \sqrt{n}|n-1\rangle$, $\hat{a}^\dagger|n\rangle = \sqrt{n+1}|n+1\rangle$, $\hat{x} = \frac{x_0}{\sqrt{2}}(\hat{a} + \hat{a}^\dagger)$ and $\hat{p} = \frac{ip_0}{\sqrt{2}}(\hat{a}^\dagger - \hat{a})$.

## Derivation

From $[\hat{x}, \hat{p}] = i\hbar$ and $x_0 p_0 = \hbar$, direct expansion yields $[\hat{a}, \hat{a}^\dagger] = 1$ and $\hat{a}^\dagger\hat{a} = \hat{H}/(\hbar\omega) - \frac{1}{2}$. Because $[\hat{H}, \hat{a}^\dagger] = \hbar\omega\hat{a}^\dagger$ and $[\hat{H}, \hat{a}] = -\hbar\omega\hat{a}$, ladder operators shift energy by $\pm\hbar\omega$. Nonnegativity $\|\hat{a}|\psi\rangle\|^2 = \langle\hat{N}\rangle \ge 0$ forces $\hat{a}|0\rangle = 0$ at $E_0 = \frac{1}{2}\hbar\omega$, fixing $E_n = (n + \frac{1}{2})\hbar\omega$ and $\|\hat{a}|n\rangle\|^2 = n$.

## Worked example

For Fock state $|4\rangle$, compute $\langle 5|\hat{x}|4\rangle/x_0$, $\langle 4|\hat{x}^2|4\rangle/x_0^2$, $\sigma_x\sigma_p/\hbar$ and $\langle 6|\hat{x}^2|4\rangle/x_0^2$.

1. Dipole: $\langle 5|\hat{a}^\dagger|4\rangle/\sqrt{2} = \sqrt{5/2} \approx 1.581$.
2. Variance: $\langle 4|\frac{1}{2}(2\hat{N} + 1)|4\rangle = 4.5$; by symmetry $\langle 4|\hat{p}^2|4\rangle/p_0^2 = 4.5 \implies \sigma_x\sigma_p = 4.5\hbar$.
3. Two-step: $\frac{1}{2}\langle 6|(\hat{a}^\dagger)^2|4\rangle = \sqrt{30}/2 \approx 2.739$.

## Limiting cases and validity

At $n = 0$, $\sigma_x\sigma_p = \frac{1}{2}\hbar$ saturates Heisenberg uncertainty. As $n \to \infty$, $\sqrt{n + 1} \approx \sqrt{n}$ makes $\hat{a}, \hat{a}^\dagger$ commute asymptotically like classical amplitudes. Exact ladder decoupling holds only for purely quadratic Hamiltonians; anharmonic $\lambda\hat{x}^4$ terms mix states by $\Delta n = \pm 2, \pm 4$.

### Common mistake

A frequent algebra mistake is expanding $(\hat{a} + \hat{a}^\dagger)^2$ as $\hat{a}^2 + (\hat{a}^\dagger)^2 + 2\hat{a}^\dagger\hat{a}$ while forgetting $\hat{a}\hat{a}^\dagger = \hat{a}^\dagger\hat{a} + 1$. Dropping that $+1$ falsely yields $\langle 0|\hat{x}^2|0\rangle = 0$.

## Related concepts

This lesson builds on Quantum harmonic oscillator analytic eigenfunctions. It leads directly to Coherent states of the harmonic oscillator and Charged particle in a magnetic field and Landau levels.
