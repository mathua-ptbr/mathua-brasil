# Radial Schrodinger equation in central potentials

Whenever a particle moves in a spherically symmetric potential $V(r)$—such as the Coulomb atom, 3D isotropic harmonic oscillator or spherical nuclear well—rotational symmetry separates the 3D Schrodinger PDE into spherical harmonics $Y_\ell^m(\theta, \phi)$ and one radial ODE for $u(r) = r R(r)$ on $r \in [0, \infty)$. Angular motion leaves a repulsive centrifugal barrier $\hbar^2\ell(\ell + 1)/(2 m r^2)$ that pushes higher-$\ell$ states away from the origin and shapes atomic shells.

## Separation of the 3D Laplacian and reduced radial function

Setting $\psi = [u(r)/r]Y_\ell^m(\theta, \phi)$ removes the $(2/r)R'$ term from the spherical Laplacian, reducing radial dynamics to a 1D TISE $-\frac{\hbar^2}{2m}u'' + V_{\text{eff}}(r)u = E u$ on $r \ge 0$ with $u(0) = 0$ and $\int_0^\infty |u(r)|^2\,\mathrm{d}r = 1$.

## Centrifugal barrier and effective potential

The effective potential is $V_{\text{eff}}(r) = V(r) + \hbar^2\ell(\ell + 1)/(2 m r^2)$. For $\ell = 0$, the barrier vanishes so $R(0)$ can be nonzero; for $\ell \ge 1$, the $1/r^2$ barrier enforces $u(r) \sim r^{\ell + 1}$ ($R(r) \sim r^\ell$) near the origin.

## Radial probability density and 3D spherical box / oscillator

The spherical-shell probability density is $P(r) = |u(r)|^2 = r^2|R(r)|^2$. In a 3D infinite spherical well of radius $a$ with $\ell = 0$, $u_n(r) = \sqrt{2/a}\sin(n\pi r/a)$ yields $E_n = n^2\pi^2\hbar^2/(2 m a^2)$. In a 3D isotropic harmonic oscillator, $E_N = (N + \frac{3}{2})\hbar\omega$ has shell degeneracy $\frac{1}{2}(N + 1)(N + 2)$.

## Definition

On $r \in [0, \infty)$ ($\mathrm{m}$) with central potential $V(r)$ ($\mathrm{J}$ or $\mathrm{eV}$) and $u(r) = r R(r)$ ($\mathrm{m^{-1/2}}$):
$$-\frac{\hbar^2}{2m}\frac{\mathrm{d}^2 u}{\mathrm{d}r^2} + V_{\text{eff}}(r)\,u(r) = E\,u(r), \qquad V_{\text{eff}}(r) = V(r) + \frac{\hbar^2\ell(\ell + 1)}{2 m r^2},$$
with $u(0) = 0$, $P(r) = |u(r)|^2 = r^2|R(r)|^2$ ($\mathrm{m^{-1}}$) and small-$r$ scaling $u(r) \propto r^{\ell + 1}$.

## Derivation

In spherical coordinates, $-\frac{\hbar^2}{2m}\nabla^2 = -\frac{\hbar^2}{2m}\frac{1}{r^2}\partial_r(r^2\partial_r) + \hat{L}^2/(2 m r^2)$. Inserting $\psi = [u(r)/r]Y_\ell^m$, replacing $\hat{L}^2 \to \ell(\ell + 1)\hbar^2$ and noting $\frac{1}{r^2}(r^2(u/r)')' = u''/r$ produces $-\frac{\hbar^2}{2m}u'' + V_{\text{eff}}u = E u$. As $r \to 0$ (assuming $r^2 V(r) \to 0$), $u'' \approx \ell(\ell + 1)u/r^2$ gives $r^{\ell+1}$ or $r^{-\ell}$; square-integrability and regularity at the origin eliminate $r^{-\ell}$, forcing $u(0) = 0$.

## Worked example

For a 3D isotropic harmonic oscillator ($\hbar\omega = 0.40\,\mathrm{eV}$), find $E_3$ and degeneracy $g_3$. Separately, compute the centrifugal barrier $V_{\text{cent}}$ for $\ell = 2$ at $r = 0.50\,\mathrm{nm}$ when $\hbar^2/(2m) = 0.04\,\mathrm{eV\cdot nm^2}$.

1. 3D oscillator ($N = 3$): $E_3 = (3 + 1.5)(0.40) = 1.80\,\mathrm{eV}$ and $g_3 = (4 \times 5)/2 = 10$ states.
2. Centrifugal energy ($\ell(\ell + 1) = 6$): $V_{\text{cent}} = (0.04)(6)/(0.50)^2 = 0.96\,\mathrm{eV}$. Unit check: $(\mathrm{eV\cdot nm^2})/\mathrm{nm^2} = \mathrm{eV}$.

## Limiting cases and validity

For $\ell = 0$, $u(0) = 0$ turns the 3D radial problem into the odd-parity sector of a 1D symmetric potential—which is why a 3D finite spherical well has NO bound state unless $z_0 > \pi/2$. As $\hbar \to 0$ at fixed $L = \hbar\sqrt{\ell(\ell + 1)}$, $V_{\text{eff}}(r) \to V(r) + L^2/(2 m r^2)$ recovers the classical central effective potential.

### Common mistake

Students frequently maximize $|\psi(r)|^2 = |R(r)|^2$ instead of $P(r) = r^2|R(r)|^2$ when finding the most probable radius. Because the shell volume $4\pi r^2\,\mathrm{d}r$ vanishes at $r = 0$, hydrogen's $1s$ orbital peaks at $r = a_0$ even though $|R_{10}(0)|^2$ is maximal.

## Related concepts

This lesson builds on Spherical harmonics and angular wavefunctions and Central-force reduction and effective potential. It leads directly to Hydrogen atom energy spectrum and degeneracy.
