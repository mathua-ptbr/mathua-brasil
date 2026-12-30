# Electromagnetic wave equation in vacuum

In source-free space ($\rho = 0$, $\mathbf{J} = \mathbf{0}$), Maxwell's two curl equations lock $\mathbf{E}$ and $\mathbf{B}$ into a self-sustaining feedback loop: a changing magnetic field generates a curling electric field, which in turn generates a curling magnetic field, propelling both fields forward without any supporting medium. Eliminating either field yields the exact three-dimensional classical wave equation with propagation speed $c = 1/\sqrt{\mu_0\varepsilon_0} \approx 2.998 \times 10^8\text{ m/s}$. Maxwell's discovery that this electromagnetic constant matched the measured speed of light unified electricity, magnetism and optics into a single theory.

## Vacuum wave speed, frequency and wavelength

Every harmonic electromagnetic wave in vacuum obeys the linear dispersion relation
$$\omega = c k, \qquad c = \lambda f = \frac{1}{\sqrt{\mu_0 \varepsilon_0}} \approx 3.00 \times 10^8\text{ m/s},$$
where $f$ is frequency ($\text{Hz}$), $\lambda$ is wavelength ($\text{m}$), $\omega = 2\pi f$ is angular frequency ($\text{rad/s}$) and $k = 2\pi/\lambda$ is wavenumber ($\text{rad/m}$). Across the entire electromagnetic spectrum—from radio waves to gamma rays—all frequencies travel at the exact same speed $c$ in vacuum.

## Wave speed and refractive index in non-magnetic media

Inside a linear, isotropic, lossless medium of relative permittivity $\kappa$ and relative permeability $\mu_r$, replacing $\varepsilon_0 \to \kappa\varepsilon_0$ and $\mu_0 \to \mu_r\mu_0$ slows the wave speed to
$$v = \frac{1}{\sqrt{\mu\varepsilon}} = \frac{c}{n}, \qquad n = \sqrt{\kappa \mu_r}.$$
When a wave crosses from vacuum into a medium of refractive index $n$, its frequency $f$ stays fixed by boundary matching while its wavelength compresses to $\lambda_{\text{med}} = \lambda_0 / n$.

## Transverse electric-to-magnetic field amplitude ratio

Gauss's laws in source-free space ($\nabla\cdot\mathbf{E} = 0$, $\nabla\cdot\mathbf{B} = 0$) force electromagnetic plane waves to be strictly **transverse**: both $\mathbf{E}$ and $\mathbf{B}$ oscillate perpendicular to the propagation direction $\hat{\mathbf{k}}$ and to each other ($\hat{\mathbf{k}}\times\mathbf{E} = v\mathbf{B}$). Their magnitudes remain locked in phase with constant ratio
$$\frac{E_0}{B_0} = c \quad (\text{vacuum}), \qquad \frac{E_0}{B_0} = v = \frac{c}{n} \quad (\text{linear medium}).$$

## Definition

The homogeneous electromagnetic wave equations in vacuum are
$$\nabla^2 \mathbf{E} - \frac{1}{c^2}\frac{\partial^2 \mathbf{E}}{\partial t^2} = \mathbf{0}, \qquad \nabla^2 \mathbf{B} - \frac{1}{c^2}\frac{\partial^2 \mathbf{B}}{\partial t^2} = \mathbf{0}.$$
Speed $c$ has SI unit $\text{m/s}$, wavelength $\lambda$ has unit $\text{m}$, frequency $f$ has unit hertz ($\text{Hz} = \text{s}^{-1}$), wavenumber $k = 2\pi/\lambda$ has unit $\text{rad/m}$ and refractive index $n = c/v$ is dimensionless. The right-handed triad $(\mathbf{E}, \mathbf{B}, \hat{\mathbf{k}})$ satisfies $\mathbf{E}\times\mathbf{B} \parallel \hat{\mathbf{k}}$.

## Derivation

Take the curl of Faraday's law $\nabla\times\mathbf{E} = -\partial\mathbf{B}/\partial t$ in source-free vacuum ($\rho = 0, \mathbf{J} = \mathbf{0}$):
$$\nabla\times(\nabla\times\mathbf{E}) = -\frac{\partial}{\partial t}(\nabla\times\mathbf{B}).$$
Apply the vector identity $\nabla\times(\nabla\times\mathbf{E}) = \nabla(\nabla\cdot\mathbf{E}) - \nabla^2\mathbf{E}$ on the left (using $\nabla\cdot\mathbf{E} = 0$) and substitute the source-free Ampere-Maxwell law $\nabla\times\mathbf{B} = \mu_0\varepsilon_0\,\partial\mathbf{E}/\partial t$ on the right:
$$-\nabla^2\mathbf{E} = -\mu_0\varepsilon_0 \frac{\partial^2\mathbf{E}}{\partial t^2} \implies \nabla^2\mathbf{E} = \mu_0\varepsilon_0 \frac{\partial^2\mathbf{E}}{\partial t^2}.$$
Comparing with the standard wave equation $\nabla^2 u = (1/v^2)\partial^2 u/\partial t^2$ identifies wave speed $c = 1/\sqrt{\mu_0\varepsilon_0}$. Repeating the identical steps starting from $\nabla\times(\nabla\times\mathbf{B})$ yields the matching wave equation for $\mathbf{B}$.

## Worked example

A radio transmitter broadcasts in vacuum at frequency $f = 150\text{ MHz} = 1.50 \times 10^8\text{ Hz}$ with peak electric field $E_0 = 4.5\text{ V/m}$. Find the vacuum wavelength $\lambda_0$, wavenumber $k$, peak magnetic field $B_0$ and the wavelength $\lambda_{\text{med}}$ when the wave enters lossless polyethylene ($\kappa = 2.25$, $\mu_r = 1$). Take $c = 3.00 \times 10^8\text{ m/s}$.

1. Vacuum wavelength: $\lambda_0 = c/f = (3.00 \times 10^8\text{ m/s}) / (1.50 \times 10^8\text{ s}^{-1}) = 2.00\text{ m}$.
2. Wavenumber: $k = 2\pi/\lambda_0 = \pi \approx 3.14\text{ rad/m}$.
3. Peak magnetic field: $B_0 = E_0/c = 4.5 / (3.00 \times 10^8) = 1.5 \times 10^{-8}\text{ T} = 15\text{ nT}$.
4. Refractive index $n = \sqrt{2.25} = 1.50$, so wavelength inside polyethylene is $\lambda_{\text{med}} = \lambda_0 / n = 2.00 / 1.50 \approx 1.33\text{ m}$.
Unit check: $(\text{V/m})/(\text{m/s}) = \text{V}\cdot\text{s/m}^2 = \text{T}$, and $1/\sqrt{(\text{H/m})(\text{F/m})} = \text{m/s}$.

## Limiting cases and validity

- **Static limit ($\omega \to 0, \lambda \to \infty$):** The second time derivative vanishes and the wave equation reduces to Laplace's equation $\nabla^2\mathbf{E} = \mathbf{0}$.
- **Dispersive and absorptive media:** In real optical glass, $\kappa(\omega)$ varies with frequency so static permittivity $\kappa(0)$ (for example $\kappa_{\text{water}}(0) \approx 80$) does NOT predict optical refractive index ($n_{\text{water}} \approx 1.33$ at visible wavelengths, because dipolar rotation cannot follow $5 \times 10^{14}\text{ Hz}$ oscillations).

### Common mistake

Assuming wave frequency $f$ changes when light enters glass (frequency stays fixed across a stationary boundary while speed $v$ and wavelength $\lambda$ drop by $1/n$), or using the static dielectric constant $\kappa(0)$ at optical frequencies without checking dispersion.

## Related concepts

This lesson builds on Maxwell equations in differential form and Wave equation and d'Alembert solution. It provides the foundation for Plane electromagnetic waves and polarization and Retarded potentials and causal propagation.
