# Spherical harmonics and angular wavefunctions

Representing angular-momentum eigenstates $|\ell, m\rangle$ on the unit sphere $S^2$ produces the spherical harmonics $Y_\ell^m(\theta, \phi) = \langle\theta, \phi|\ell, m\rangle$. They govern the angular geometry of atomic $s, p, d, f$ orbitals, diatomic rotational spectra and multipole radiation patterns. Each $Y_\ell^m$ factorizes into an associated Legendre function of $\cos\theta$ times azimuthal phase $e^{im\phi}$, carrying definite spatial parity $(-1)^\ell$ and exact orthonormality over solid angle $\mathrm{d}\Omega = \sin\theta\,\mathrm{d}\theta\,\mathrm{d}\phi$.

## Angular differential operators and azimuthal quantization

In spherical coordinates, $\hat{L}_z = -i\hbar\,\partial/\partial\phi$ gives $\Phi_m(\phi) = (2\pi)^{-1/2}e^{im\phi}$. Single-valuedness $\Phi(\phi + 2\pi) = \Phi(\phi)$ demands $e^{i2\pi m} = 1$, quantizing $m$ strictly to integers.

## Associated Legendre structure, parity and angular nodes

Separating $Y_\ell^m(\theta, \phi) = \Theta_\ell^m(\theta)\Phi_m(\phi)$ yields associated Legendre functions $P_\ell^{|m|}(\cos\theta)$. Under inversion ($\theta \to \pi - \theta$, $\phi \to \phi + \pi$), $Y_\ell^m$ has parity $(-1)^\ell$ and $\ell$ total angular nodal surfaces ($|m|$ azimuthal planes in real orbitals plus $\ell - |m|$ polar cones).

## Orthonormality and angular probability distributions

Spherical harmonics satisfy $\int_{S^2} Y_{\ell'}^{m'*} Y_\ell^m\,\mathrm{d}\Omega = \delta_{\ell\ell'}\delta_{mm'}$. Because $|e^{im\phi}|^2 = 1$, every pure $|\ell, m\rangle$ eigenstate has an axisymmetric probability density $|Y_\ell^m(\theta, \phi)|^2$ independent of $\phi$.

## Definition

With polar $\theta \in [0, \pi]$, azimuth $\phi \in [0, 2\pi)$ and $\mathrm{d}\Omega = \sin\theta\,\mathrm{d}\theta\,\mathrm{d}\phi$ (dimensionless $\mathrm{sr}$), Condon-Shortley spherical harmonics ($\mathrm{sr^{-1/2}}$) obey
$$\hat{L}^2 Y_\ell^m = \ell(\ell + 1)\hbar^2 Y_\ell^m, \qquad \hat{L}_z Y_\ell^m = m\hbar Y_\ell^m, \qquad Y_\ell^m(\pi - \theta, \phi + \pi) = (-1)^\ell Y_\ell^m(\theta, \phi),$$
with $Y_0^0 = \frac{1}{\sqrt{4\pi}}$, $Y_1^0 = \sqrt{\frac{3}{4\pi}}\cos\theta$ and $Y_1^{\pm 1} = \mp\sqrt{\frac{3}{8\pi}}\sin\theta\,e^{\pm i\phi}$.

## Derivation

At $m = \ell$, $\hat{L}_+ Y_\ell^\ell = 0$ gives $f'(\theta) - \ell\cot\theta\,f(\theta) = 0 \implies Y_\ell^\ell \propto \sin^\ell\theta\,e^{i\ell\phi}$. Repeatedly applying $\hat{L}_-$ builds all lower $m$. Under inversion, $\cos(\pi - \theta) = -\cos\theta$ adds $(-1)^{\ell - |m|}$ and $e^{im(\phi + \pi)}$ adds $(-1)^m$, yielding overall parity $(-1)^\ell$.

## Worked example

For $\psi = \frac{3}{5}Y_1^0 + \frac{4}{5}Y_1^1$, find $\langle L^2\rangle/\hbar^2$, $\langle L_z\rangle/\hbar$, parity and polar-cap $P(0 \le \theta \le \pi/3)$ for $Y_1^0$.

1. Both terms have $\ell = 1$, giving $\langle L^2\rangle = 2\hbar^2$, odd parity $-1$ and $\langle L_z\rangle = (16/25)\hbar = 0.64\hbar$.
2. For $Y_1^0 = \sqrt{3/(4\pi)}\cos\theta$: $P(0 \le \theta \le \pi/3) = \frac{3}{2}\int_0^{\pi/3}\cos^2\theta\sin\theta\,\mathrm{d}\theta = \frac{1}{2}(1 - \frac{1}{8}) = 0.4375$.

## Limiting cases and validity

For $\ell = 0$, $Y_0^0 = 1/\sqrt{4\pi}$ is isotropic. For $\ell \gg 1$ with $m = \pm\ell$, $|Y_\ell^\ell|^2 \propto \sin^{2\ell}\theta$ sharpens into an equatorial ring matching a classical $xy$-plane orbit. External fields break spherical symmetry and mix $\ell$ or lift $m$-degeneracy.

### Common mistake

Students frequently omit the spherical Jacobian $\sin\theta$ from $\mathrm{d}\Omega = \sin\theta\,\mathrm{d}\theta\,\mathrm{d}\phi$ during integration. Real orbitals such as $p_x \propto Y_1^{-1} - Y_1^1$ are superpositions of $m = \pm 1$ rather than $\hat{L}_z$ eigenstates.

## Related concepts

This lesson builds on Orbital angular momentum algebra and Spherical harmonics. It leads directly to Radial Schrodinger equation in central potentials.
