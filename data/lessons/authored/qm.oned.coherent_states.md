# Coherent states of the harmonic oscillator

Stationary Fock eigenstates $|n\rangle$ of a harmonic oscillator have fixed energy and permanently zero mean displacement $\langle x\rangle = 0$, looking nothing like a swinging classical pendulum. Erwin Schrodinger and Roy Glauber constructed the most classical-like quantum states of an oscillator or laser mode: coherent states $|\alpha\rangle$, defined as eigenstates of the annihilation operator $\hat{a}|\alpha\rangle = \alpha|\alpha\rangle$ for any complex number $\alpha$. A coherent state preserves minimum uncertainty $\sigma_x\sigma_p = \hbar/2$ forever without spreading while its centroid executes exact classical sinusoidal motion.

## Annihilation eigenstates and Poisson Fock statistics

Solving $\hat{a}|\alpha\rangle = \alpha|\alpha\rangle$ in the Fock basis gives $|\alpha\rangle = e^{-|\alpha|^2/2}\sum_{n=0}^\infty (\alpha^n/\sqrt{n!})|n\rangle$. Photon or phonon counts follow a Poisson distribution $P(n) = e^{-\bar{n}}\bar{n}^n/n!$ with mean $\bar{n} = |\alpha|^2$ and standard deviation $\Delta N = |\alpha|$.

## Minimum uncertainty and non-spreading time evolution

Under $\hat{H} = \hbar\omega(\hat{N} + \frac{1}{2})$, each Fock component gains $e^{-i(n+1/2)\omega t}$, rotating the eigenvalue to $|\alpha(t)\rangle = e^{-i\omega t/2}|\alpha e^{-i\omega t}\rangle$. Centroids oscillate classically as $\langle x\rangle(t) = \sqrt{2}\,x_0|\alpha|\cos(\omega t - \phi)$ while $\sigma_x = x_0/\sqrt{2}$ and $\sigma_p = p_0/\sqrt{2}$ remain frozen.

## Overcompleteness and coherent-state overlap

Because $\hat{a}$ is non-Hermitian, distinct coherent states are NOT orthogonal: $|\langle\beta|\alpha\rangle|^2 = \exp(-|\alpha - \beta|^2)$. Two coherent states approach orthogonality only when phase-space separation $|\alpha - \beta| \gg 1$.

## Definition

For complex $\alpha \in \mathbb{C}$, the normalized coherent state $\hat{a}|\alpha\rangle = \alpha|\alpha\rangle$ satisfies
$$|\alpha\rangle = e^{-|\alpha|^2/2}\sum_{n=0}^\infty \frac{\alpha^n}{\sqrt{n!}}|n\rangle, \qquad P(n) = e^{-|\alpha|^2}\frac{|\alpha|^{2n}}{n!}, \qquad |\langle\beta|\alpha\rangle|^2 = e^{-|\alpha - \beta|^2},$$
with $\langle\hat{N}\rangle = |\alpha|^2$, $\Delta N = |\alpha|$, $\langle\hat{H}\rangle = \hbar\omega(|\alpha|^2 + \frac{1}{2})$ and $\Delta H = \hbar\omega|\alpha|$.

## Derivation

Putting $|\alpha\rangle = \sum c_n|n\rangle$ into $\hat{a}|\alpha\rangle = \alpha|\alpha\rangle$ gives $c_{n+1}\sqrt{n+1} = \alpha c_n \implies c_n = (\alpha^n/\sqrt{n!})c_0$; normalization $|c_0|^2 e^{|\alpha|^2} = 1$ sets $c_0 = e^{-|\alpha|^2/2}$. Normal-ordering $\hat{N}^2 = (\hat{a}^\dagger)^2\hat{a}^2 + \hat{a}^\dagger\hat{a}$ gives $\langle\hat{N}^2\rangle = |\alpha|^4 + |\alpha|^2 \implies \Delta N = |\alpha|$. Summing $\langle\beta|\alpha\rangle = e^{-(|\alpha|^2+|\beta|^2)/2}e^{\beta^*\alpha}$ yields $|\langle\beta|\alpha\rangle|^2 = e^{-|\alpha - \beta|^2}$.

## Worked example

An optical cavity mode ($\hbar\omega = 2.0\,\mathrm{eV}$) is in coherent state $|\alpha = 3.0\rangle$. Find $\bar{n}$, $\Delta N$, $\langle H\rangle$, $\Delta H$ and $|\langle 2.0|3.0\rangle|^2$.

1. Number statistics: $\bar{n} = |\alpha|^2 = 9.0$ and $\Delta N = |\alpha| = 3.0$.
2. Energy statistics: $\langle H\rangle = 2.0(9.0 + 0.5) = 19.0\,\mathrm{eV}$ and $\Delta H = 2.0(3.0) = 6.0\,\mathrm{eV}$. Unit check: $\mathrm{eV}$.
3. Overlap: $|\langle 2.0|3.0\rangle|^2 = e^{-|3.0 - 2.0|^2} = e^{-1} \approx 0.3679$.

## Limiting cases and validity

As $|\alpha| \to 0$, $|\alpha\rangle \to |0\rangle$ recovers the vacuum ground state. As $|\alpha| \to \infty$ (classical laser), relative fluctuation $\Delta N/\bar{n} = 1/|\alpha| \to 0$ vanishes. Non-spreading evolution requires strictly harmonic $\hat{H}$; Kerr nonlinearities distort coherent states into nonclassical squeezed states.

### Common mistake

Students often assume distinct coherent states are orthogonal or confuse $|\alpha = 2\rangle$ with Fock state $|n = 2\rangle$. Coherent states always overlap with $|\langle\beta|\alpha\rangle|^2 = e^{-|\alpha-\beta|^2} > 0$, and $|\alpha = 2\rangle$ has mean $\bar{n} = 4$ spread across all $n \ge 0$.

## Related concepts

This lesson builds on Creation and annihilation ladder operators and underpins shot-noise limits in laser interferometry.
