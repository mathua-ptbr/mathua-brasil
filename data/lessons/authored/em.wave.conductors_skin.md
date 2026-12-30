# Electromagnetic waves in conductors and skin depth

When an electromagnetic wave enters an ohmic conductor of conductivity $\sigma$, its oscillating electric field drives free conduction currents $\mathbf{J} = \sigma\mathbf{E}$ that dissipate electromagnetic energy into Joule heat. Consequently, the wave cannot propagate indefinitely: its amplitude decays exponentially with depth inside the metal over a characteristic length called the **skin depth** $\delta$. High-frequency currents and radio signals therefore crowd into a thin surface skin of thickness $\delta$, forcing microwave engineers to plate waveguides with high-conductivity silver, limiting submarine radio communication to ultra-low frequencies and allowing thin metal foils to shield sensitive electronics.

## Good-conductor skin depth from frequency and conductivity

In a good ohmic conductor where conduction current greatly exceeds displacement current ($\sigma \gg \omega\varepsilon$), the wavevector splits equally into real propagation and imaginary attenuation parts ($k = (1 + i)/\delta$), giving the **skin depth**
$$\delta = \sqrt{\frac{2}{\omega \mu \sigma}} = \frac{1}{\sqrt{\pi f \mu \sigma}},$$
where $\mu = \mu_0\mu_r$ and $f = \omega/(2\pi)$. Higher frequency $f$ or higher conductivity $\sigma$ squeezes fields into a thinner skin ($\delta \propto 1/\sqrt{f\sigma}$).

## Exponential field and power attenuation into a conductor

Inside a flat conductor filling $z \ge 0$, the electric and magnetic field amplitudes decay exponentially with depth $z$:
$$E(z) = E_0 e^{-z/\delta}, \qquad B(z) = B_0 e^{-z/\delta}.$$
Because electromagnetic power density scales as $E^2$, wave intensity attenuates twice as rapidly:
$$I(z) = I_0 e^{-2z/\delta}.$$
At depth $z = \delta$, field amplitude drops to $e^{-1} \approx 36.8\%$ while power drops to $e^{-2} \approx 13.5\%$.

## Conductor crossover frequency and phase velocity

The dimensionless quality ratio $\sigma/(\omega\varepsilon)$ separates good conductors from poor-conductor (lossy dielectric) regimes, crossing unity at the **crossover (relaxation) frequency**
$$f_c = \frac{\sigma}{2\pi\varepsilon}.$$
Inside a good conductor ($f \ll f_c$), the phase constant is $\operatorname{Re}(k) = 1/\delta$, yielding a dramatically slowed phase velocity and compressed wavelength:
$$v_p = \frac{\omega}{\operatorname{Re}(k)} = \omega \delta = \sqrt{\frac{2\omega}{\mu\sigma}}, \qquad \lambda_{\text{cond}} = 2\pi\delta.$$

## Definition

Skin depth $\delta$ is the penetration distance over which the electric field amplitude of a plane wave in a conductor decays by factor $1/e$ (SI unit meter, $\text{m}$, dimension $\text{L}$). Electrical conductivity $\sigma$ has SI unit $\text{S/m} = (\Omega\cdot\text{m})^{-1}$, permeability $\mu = \mu_0\mu_r$ has unit $\text{H/m}$ and angular frequency $\omega = 2\pi f$ has unit $\text{rad/s}$. Inside a good conductor, $\mathbf{B}$ lags $\mathbf{E}$ in phase by $45^\circ$ ($\pi/4\text{ rad}$) and carries far more energy density than $\mathbf{E}$.

## Derivation

Combine Faraday's law $\nabla\times\mathbf{E} = -\partial\mathbf{B}/\partial t$ with the Ampere-Maxwell law in an ohmic linear medium ($\mathbf{J}_f = \sigma\mathbf{E}$), $\nabla\times\mathbf{B} = \mu\sigma\mathbf{E} + \mu\varepsilon\,\partial\mathbf{E}/\partial t$. Taking the curl of Faraday's law in a neutral conductor ($\nabla\cdot\mathbf{E} = 0$) gives the telegrapher wave equation:
$$\nabla^2\mathbf{E} = \mu\sigma\frac{\partial\mathbf{E}}{\partial t} + \mu\varepsilon\frac{\partial^2\mathbf{E}}{\partial t^2}.$$
Substituting a harmonic plane wave $\mathbf{E}(z, t) = \mathbf{E}_0 e^{i(\tilde{k}z - \omega t)}$ yields the complex dispersion relation
$$\tilde{k}^2 = \mu\varepsilon\omega^2 + i\mu\sigma\omega = \mu\varepsilon\omega^2\left(1 + i\frac{\sigma}{\omega\varepsilon}\right).$$
In the good-conductor limit ($\sigma/(\omega\varepsilon) \gg 1$), drop the 1 to get $\tilde{k}^2 \approx i\mu\sigma\omega$. Using $\sqrt{i} = (1 + i)/\sqrt{2}$ gives $\tilde{k} = \sqrt{\frac{\omega\mu\sigma}{2}}(1 + i) = \frac{1}{\delta} + \frac{i}{\delta}$, so $e^{i\tilde{k}z} = e^{-z/\delta} e^{iz/\delta}$ and $\delta = \sqrt{2/(\omega\mu\sigma)}$.

## Worked example

Seawater has conductivity $\sigma = 4.0\text{ S/m}$ and $\mu_r = 1$. Calculate the skin depth $\delta$ at submarine VLF radio frequency $f = 10\text{ kHz} = 1.0 \times 10^4\text{ Hz}$, and find the fraction of incident wave intensity surviving at depth $z = 5.0\text{ m}$ ($\mu_0 = 4\pi \times 10^{-7}\text{ H/m}$).

1. Skin depth:
$$\delta = \frac{1}{\sqrt{\pi f \mu_0 \sigma}} = \frac{1}{\sqrt{\pi(1.0 \times 10^4)(4\pi \times 10^{-7})(4.0)}} = \frac{1}{\sqrt{16\pi^2 \times 10^{-3}}} = \frac{1}{0.3974} \approx 2.52\text{ m}.$$
2. Intensity fraction at $z = 5.0\text{ m}$ ($2z/\delta = 10.0 / 2.516 \approx 3.974$):
$$\frac{I(5.0\text{ m})}{I_0} = e^{-2z/\delta} = e^{-3.974} \approx 0.0188 \quad (1.88\%).$$
Unit check: $1/\sqrt{\text{s}^{-1}\cdot(\Omega\cdot\text{s/m})\cdot(\Omega^{-1}\cdot\text{m}^{-1})} = 1/\sqrt{\text{m}^{-2}} = \text{m}$.

## Limiting cases and validity

- **Perfect-conductor limit ($\sigma \to \infty$):** $\delta \to 0$; electromagnetic fields are completely excluded from the interior and reflect $100\%$ from the surface with zero loss.
- **High-frequency plasma transparency ($\omega > \omega_p$):** Above optical/UV plasma frequencies (and when $\omega\tau_c \gtrsim 1$ exceeds the electron collision rate), Drude conductivity becomes reactive rather than resistive and metals turn transparent to ultraviolet and X-rays.

### Common mistake

Using $e^{-z/\delta}$ instead of $e^{-2z/\delta}$ for *power* or *intensity* attenuation (forgetting that $I \propto E^2$), or plugging linear frequency $f$ directly into $\sqrt{2/(\omega\mu\sigma)}$ without multiplying by $2\pi$.

## Related concepts

This lesson builds on Plane electromagnetic waves and polarization and Ohm's law, resistivity and Joule heating. It provides the foundation for Rectangular waveguides and cutoff frequencies.
