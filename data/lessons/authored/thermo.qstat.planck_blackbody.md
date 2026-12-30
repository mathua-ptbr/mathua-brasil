# Photon gas and Planck blackbody radiation

Electromagnetic waves trapped inside a heated cavity equilibrate with the walls into a gas of massless spin-1 photons with chemical potential $\mu = 0$ (since walls freely emit and absorb photons). Classical equipartition assigned $k_B T$ to infinitely many short-wavelength modes — the ultraviolet catastrophe — until Max Planck quantized mode energy in steps of $\hbar\omega$, deriving the exact blackbody spectrum, Stefan-Boltzmann $T^4$ radiation law and Wien's displacement law in one stroke.

## Stefan-Boltzmann radiative power and energy density

Integrating the Planck spectral energy density over all frequencies yields cavity energy density $u = U/V$ and total radiated power $\dot{Q}$ from a surface of area $A$ and emissivity $\varepsilon \in (0, 1]$:
$$u = \frac{4\sigma}{c}T^4, \qquad \dot{Q}_{\text{emit}} = \varepsilon \sigma A T^4, \qquad \dot{Q}_{\text{net}} = \varepsilon \sigma A (T^4 - T_0^4),$$
where $\sigma = \frac{\pi^2 k_B^4}{60 \hbar^3 c^2} = 5.670 \times 10^{-8}\text{ W/(m}^2\cdot\text{K}^4)$.

## Wien displacement law for peak wavelength

Maximizing the Planck wavelength density $u_\lambda(\lambda, T) \propto \lambda^{-5}[e^{hc/(\lambda k_B T)} - 1]^{-1}$ sets $x = hc/(\lambda_{\max} k_B T) \approx 4.965$, yielding **Wien's displacement law**:
$$\lambda_{\max} T = b = 2.898 \times 10^{-3}\text{ m}\cdot\text{K}.$$
Hotter radiators shift their emission peak proportionally toward shorter (bluer) wavelengths.

## Radiation pressure and photon gas entropy

Because photons have linear dispersion $E = pc$, their isotropic pressure is $P = u/3$. Combining $U = a V T^4$ ($a = 4\sigma/c$) with $dU = T\,dS - P\,dV$ gives the photon entropy and adiabatic expansion law:
$$P = \frac{1}{3}a T^4, \qquad S = \frac{4}{3}a V T^3, \qquad V T^3 = \text{const (isentropic)}.$$

## Definition

**Stefan-Boltzmann constant** $\sigma = 5.670 \times 10^{-8}\text{ W/(m}^2\cdot\text{K}^4)$, **Wien constant** $b = 2.898 \times 10^{-3}\text{ m}\cdot\text{K}$, **energy density** $u$ ($\text{J/m}^3$), **radiation pressure** $P$ ($\text{Pa}$) and **emissivity** $\varepsilon$ (dimensionless).

## Derivation

A 3D cavity of volume $V$ has 2 photon polarizations ($g_s = 2$) with dispersion $\varepsilon = \hbar\omega = \hbar c k$, giving density of states $g(\omega) = V \omega^2 / (\pi^2 c^3)$. Multiplying by energy $\hbar\omega$ and the $\mu = 0$ Bose-Einstein occupation $[e^{\beta\hbar\omega} - 1]^{-1}$ yields Planck's law:
$$u = \frac{U}{V} = \frac{\hbar}{\pi^2 c^3}\int_0^\infty \frac{\omega^3\,d\omega}{e^{\beta\hbar\omega} - 1} = \frac{(k_B T)^4}{\pi^2 \hbar^3 c^3}\int_0^\infty \frac{x^3\,dx}{e^x - 1} = \frac{\pi^2 k_B^4}{15 \hbar^3 c^3}T^4 = \frac{4\sigma}{c}T^4,$$
using $\int_0^\infty \frac{x^3\,dx}{e^x - 1} = \frac{\pi^4}{15}$. Flux escaping a small aperture is $I = \frac{c}{4}u = \sigma T^4$. Integrating $dS = (dU + P\,dV)/T$ at fixed $V$ gives $S = \int_0^T (4a V T'^3 / T')\,dT' = \frac{4}{3}a V T^3$.

## Worked example

A blackbody sphere ($\varepsilon = 1$) of surface area $A = 0.25\text{ m}^2$ is heated to $T = 1000\text{ K}$ in an evacuated chamber with cold walls at $T_0 \approx 0\text{ K}$. Find its radiated power $\dot{Q}$ and peak wavelength $\lambda_{\max}$ ($\sigma = 5.67 \times 10^{-8}\text{ W/(m}^2\cdot\text{K}^4)$, $b = 2.90 \times 10^{-3}\text{ m}\cdot\text{K}$).

Substitute into the Stefan-Boltzmann and Wien laws:
$$\dot{Q} = \sigma A T^4 = (5.67 \times 10^{-8})(0.25)(1000)^4 = 1.418 \times 10^4\text{ W} = 14.18\text{ kW},$$
$$\lambda_{\max} = \frac{b}{T} = \frac{2.90 \times 10^{-3}\text{ m}\cdot\text{K}}{1000\text{ K}} = 2.90 \times 10^{-6}\text{ m} = 2.90\ \mu\text{m}.$$
Dimensional check: $[\text{W/(m}^2\cdot\text{K}^4)]\cdot\text{m}^2\cdot\text{K}^4 = \text{W}$ and $(\text{m}\cdot\text{K})/\text{K} = \text{m}$.

## Limiting cases and validity

In the low-frequency limit $\hbar\omega \ll k_B T$, $e^{\beta\hbar\omega} - 1 \approx \beta\hbar\omega$ recovers the classical Rayleigh-Jeans law $u_\omega \propto \omega^2 k_B T$. In the high-frequency limit $\hbar\omega \gg k_B T$, $u_\omega \propto \omega^3 e^{-\beta\hbar\omega}$ cuts off exponentially (Wien regime), curing the ultraviolet catastrophe. Note that $S \propto T^3 \to 0$ as $T \to 0$, obeying the third law automatically.

### Common mistake

Computing net radiative heat exchange as $\varepsilon \sigma A (T - T_0)^4$ instead of $\varepsilon \sigma A (T^4 - T_0^4)$ makes a massive algebra error (for $T = 600\text{ K}$ and $T_0 = 300\text{ K}$, $600^4 - 300^4 = 15 \times 300^4$, not $300^4$).

## Related concepts

This lesson builds on Bose-Einstein statistics and chemical potential bounds and Electromagnetic resonant cavities and quality factor. It leads directly to Phonons and the Debye model of solids and Quanta of light and the photoelectric effect.
