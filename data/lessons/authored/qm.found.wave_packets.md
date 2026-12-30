# Gaussian wave packets and dispersion

A single de Broglie plane wave $e^{i(kx - \omega t)}$ carries exact momentum $\hbar k$ but spreads uniformly across all space, so it cannot describe a localized particle. Localizing a quantum particle requires superposing a continuous band of wavenumbers via Fourier synthesis to build a wave packet. The Gaussian wave packet is the canonical prototype: its Fourier transform is again Gaussian, it saturates $\sigma_x\sigma_p = \hbar/2$ at $t = 0$ and its free-particle time evolution closes analytically, showing center motion at $v_g = p_0/m$ alongside dispersive broadening.

## Fourier duality and initial packet widths

An unchirped Gaussian packet with initial position standard deviation $\sigma_0$ has a Gaussian wavenumber distribution of standard deviation $\sigma_k = 1/(2\sigma_0)$ and momentum spread $\sigma_p = \hbar/(2\sigma_0)$. Narrowing $\sigma_0$ inversely widens $\sigma_p$.

## Free-particle wave packet spreading

Under free dispersion $\omega(k) = \hbar k^2/(2m)$, faster wavenumber components pull ahead of slower ones. The centroid moves classically at $x_c(t) = (\hbar k_0/m)t$ while spatial width expands as $\sigma_x(t) = \sigma_0\sqrt{1 + (t/\tau)^2}$ with spreading time $\tau = 2 m \sigma_0^2/\hbar$.

## Spreading timescale across mass regimes

Because $\tau = 2 m \sigma_0^2/\hbar$ scales linearly with mass and quadratically with width, an electron localized to $0.1\,\mathrm{nm}$ doubles its width in femtoseconds while a $1\,\mathrm{g}$ marble localized to $1\,\mu\mathrm{m}$ takes longer than the age of the universe to spread.

## Definition

At $t = 0$, a normalized 1D Gaussian packet ($\mathrm{m^{-1/2}}$) of width $\sigma_0 > 0$ ($\mathrm{m}$) and momentum $p_0 = \hbar k_0$ is $\psi(x,0) = (2\pi\sigma_0^2)^{-1/4}\exp[-x^2/(4\sigma_0^2) + i k_0 x]$. Its momentum spread and free-evolution width at time $t$ ($\mathrm{s}$) obey
$$\sigma_p = \frac{\hbar}{2\sigma_0}, \qquad \sigma_x(t) = \sigma_0\sqrt{1 + \left(\frac{t}{\tau}\right)^2}, \qquad \tau = \frac{2 m \sigma_0^2}{\hbar}.$$

## Derivation

Completing the square in the Fourier transform yields $\tilde{\psi}(k) = (2\sigma_0^2/\pi)^{1/4}\exp[-\sigma_0^2(k - k_0)^2]$, so $|\tilde{\psi}(k)|^2$ has variance $\sigma_k^2 = 1/(4\sigma_0^2)$ and $\sigma_p = \hbar/(2\sigma_0)$. Multiplying by $e^{-i\hbar k^2 t/(2m)}$ replaces $\sigma_0^2$ by $\alpha(t) = \sigma_0^2 + i\hbar t/(2m)$ upon inversion, yielding centroid $x_c(t) = (\hbar k_0/m)t$ and variance $\sigma_x^2(t) = |\alpha(t)|^2/\sigma_0^2 = \sigma_0^2[1 + (t/\tau)^2]$.

## Worked example

A free Gaussian packet has $\sigma_0 = 3.0\,\mathrm{nm}$, spreading time $\tau = 4.0\,\mathrm{ns}$ and mean speed $v_0 = 5.0 \times 10^5\,\mathrm{m/s}$. Find $x_c$ and $\sigma_x$ at $t = 3.0\,\mathrm{ns}$ plus the time to triple the width.

1. Centroid: $x_c = (5.0 \times 10^5\,\mathrm{m/s})(3.0 \times 10^{-9}\,\mathrm{s}) = 1.5\,\mathrm{mm}$.
2. Width ($t/\tau = 0.75$): $\sigma_x = 3.0\sqrt{1 + 0.75^2} = 3.0(1.25) = 3.75\,\mathrm{nm}$. Unit check: dimensionless radical leaves $\mathrm{nm}$.
3. Tripling ($\sigma_x = 3\sigma_0$): $1 + (t/\tau)^2 = 9 \implies t = \sqrt{8}\,\tau \approx 11.31\,\mathrm{ns}$.

## Limiting cases and validity

For $t \ll \tau$, $\sigma_x(t) \approx \sigma_0[1 + t^2/(2\tau^2)]$ stays nearly rigid. For $t \gg \tau$, $\sigma_x(t) \approx (\sigma_p/m)t$ matches ballistic classical ensemble spreading. As $\hbar \to 0$ or $m \to \infty$, $\tau \to \infty$ and spreading vanishes. Free evolution assumes $V = 0$; a harmonic potential yields non-spreading coherent states.

### Common mistake

A common error is thinking momentum spread $\sigma_p$ also grows in time during free evolution. Free propagation multiplies $\tilde{\psi}(k)$ only by a unit-modulus phase $e^{-i\omega(k)t}$, keeping $|\tilde{\psi}(k,t)|^2$ and $\sigma_p$ strictly constant while $\sigma_x(t)$ grows.

## Related concepts

This lesson builds on de Broglie matter waves and electron diffraction, Dispersion relations, phase velocity and group velocity and Fourier transforms and ODEs. It leads directly to Heisenberg position-momentum uncertainty relation and Wavefunctions and the Born probability interpretation.
