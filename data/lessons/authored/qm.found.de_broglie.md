# de Broglie matter waves and electron diffraction

Because electromagnetic waves carry particle-like energy $E = hf$ and momentum $p = h/\lambda$, Louis de Broglie proposed in 1924 that material particles—electrons, neutrons and atoms—symmetrically carry wave properties with wavelength $\lambda = h/p$. Three years later Davisson and Germer observed Bragg diffraction peaks from low-energy electrons scattering off nickel while G. P. Thomson recorded electron diffraction rings through gold foil. Matter-wave diffraction now powers picometer-resolution electron microscopes and molecular interferometry.

## de Broglie wavelength and momentum

Every particle of momentum magnitude $p$ carries wavelength $\lambda = h/p$ and wavenumber $k = p/\hbar$. Nonrelativistically ($K = p^2/(2m)$), $\lambda = h/\sqrt{2mK}$; at fixed kinetic energy, heavier particles have shorter wavelengths.

## Accelerating voltage and electron wavelength

An electron accelerated from rest across voltage $V$ gains kinetic energy $K = eV$ (for $eV \ll m_e c^2 = 511\,\mathrm{keV}$), giving $\lambda = h/\sqrt{2 m_e e V} \approx 1.226\,\mathrm{nm}/\sqrt{V/\mathrm{V}}$. Even $V = 100\,\mathrm{V}$ produces $\lambda \approx 0.123\,\mathrm{nm}$, comparable to crystal spacings.

## Bragg crystal diffraction of matter waves

Matter waves of wavelength $\lambda$ striking crystal planes spaced by $d$ at grazing angle $\theta$ (measured from the planes) interfere constructively when $2d\sin\theta = n\lambda$ ($n = 1, 2, 3, \dots$), verifying $\lambda \propto V^{-1/2}$ directly.

## Definition

For particle mass $m > 0$ ($\mathrm{kg}$) and momentum magnitude $p > 0$ ($\mathrm{kg\cdot m/s}$, dimension $M L T^{-1}$), with $\hbar = h/(2\pi) = 1.0546 \times 10^{-34}\,\mathrm{J\cdot s}$, the de Broglie wavelength ($\mathrm{m}$, dimension $L$) and wavenumber ($\mathrm{rad/m}$) are
$$\lambda = \frac{h}{p}, \qquad k = \frac{p}{\hbar}, \qquad \lambda_{\text{NR}} = \frac{h}{\sqrt{2 m K}}, \qquad 2 d \sin\theta = n\lambda \quad (n \in \mathbb{Z}^+).$$
Relativistically, $p = \sqrt{K^2 + 2 K m c^2}/c$.

## Derivation

Four-momentum $P^\mu = (E/c, \mathbf{p})$ and four-wavevector $K^\mu = (\omega/c, \mathbf{k})$ both transform as Lorentz four-vectors. Since $E = \hbar\omega$ equates their time components for quanta, Lorentz covariance across all inertial frames demands $P^\mu = \hbar K^\mu$, fixing $\mathbf{p} = \hbar\mathbf{k}$ and $\lambda = 2\pi/k = h/p$.

For parallel crystal planes spaced by $d$ at grazing angle $\theta$, reflection from the deeper plane adds path length $d\sin\theta$ on entry and $d\sin\theta$ on exit. Setting total path difference $2d\sin\theta = n\lambda$ yields Bragg's law.

## Worked example

Electrons accelerate across $V = 144\,\mathrm{V}$ onto a crystal with plane spacing $d = 0.204\,\mathrm{nm}$. Using $h/\sqrt{2 m_e e} = 1.224\,\mathrm{nm\cdot V^{1/2}}$, find $\lambda$ and the first-order Bragg grazing angle $\theta_1$.

1. Wavelength: $\lambda = 1.224/\sqrt{144} = 1.224/12 = 0.102\,\mathrm{nm}$. Unit check: $(\mathrm{nm\cdot V^{1/2}})/\mathrm{V^{1/2}} = \mathrm{nm}$; $144\,\mathrm{eV} \ll 511\,\mathrm{keV}$ confirms nonrelativistic validity.
2. First-order angle ($n = 1$): $\sin\theta_1 = \lambda/(2d) = 0.102/0.408 = 0.25 \implies \theta_1 \approx 14.48^\circ$.

## Limiting cases and validity

For macroscopic bodies ($m \sim 1\,\mathrm{kg}, v \sim 1\,\mathrm{m/s}$), $\lambda = h/(mv) \sim 10^{-34}\,\mathrm{m}$ renders diffraction unobservable and restores classical trajectories. When $eV$ approaches $511\,\mathrm{keV}$ (high-voltage electron microscopes), nonrelativistic $h/\sqrt{2m_e eV}$ overestimates $\lambda$ and the relativistic momentum must be used.

### Common mistake

Common errors include applying the massless photon relation $\lambda = hc/E$ to massive electrons or measuring the Bragg angle $\theta$ from the surface normal instead of the crystal planes (which replaces $\sin\theta$ with $\cos\theta$).

## Related concepts

This lesson builds on Compton scattering and photon momentum and Coherence and Young's double-slit interference. It leads directly to Gaussian wave packets and dispersion.
