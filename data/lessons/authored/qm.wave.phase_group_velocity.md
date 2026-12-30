# Dispersion relations, phase velocity and group velocity

A pure infinite sine wave carries no localized signal because it fills all space uniformly. Real pulses—water wave trains, optical fiber bits and quantum wave packets—are superpositions of many wavenumbers obeying a dispersion relation $\omega(k)$. Whenever $\omega(k)$ is not strictly linear in $k$, individual phase crests move at the phase velocity $v_p = \omega/k$ while the localized pulse envelope and its energy travel at the group velocity $v_g = \mathrm{d}\omega/\mathrm{d}k$. Deep-water waves, hollow waveguides, plasmas and free Schrodinger particles all exhibit distinct $v_p$ and $v_g$.

## Dispersion relations across physical media

The function $\omega(k)$ encodes the medium's wave PDE. Nondispersive strings obey $\omega = ck$; deep-water gravity waves follow $\omega = \sqrt{gk}$; waveguides and Klein-Gordon fields obey $\omega = \sqrt{\omega_c^2 + c^2 k^2}$; nonrelativistic free matter waves obey $\omega = \hbar k^2/(2m)$.

## Phase velocity versus group velocity

Monochromatic crests advance at $v_p(k) = \omega(k)/k$ while the packet envelope travels at $v_g(k) = \mathrm{d}\omega/\mathrm{d}k$. For deep-water waves $v_g = \frac{1}{2}v_p$ so crests emerge at the rear and vanish at the front. For a free quantum particle, $v_g = \hbar k/m = 2 v_p$ matches the classical speed $p/m$.

## Optical dispersion and refractive index

In a dielectric with refractive index $n(\omega)$, $k(\omega) = n(\omega)\omega/c$ gives $v_p = c/n$ and $v_g = c/n_g$ with group index $n_g = n + \omega\,\mathrm{d}n/\mathrm{d}\omega = n - \lambda\,\mathrm{d}n/\mathrm{d}\lambda$. Normal dispersion ($\mathrm{d}n/\mathrm{d}\omega > 0$) yields $v_g < v_p$; anomalous dispersion ($\mathrm{d}n/\mathrm{d}\omega < 0$) raises $v_g$ above $v_p$.

## Definition

For a differentiable dispersion relation $\omega(k)$ relating angular frequency $\omega$ ($\mathrm{rad/s}$, dimension $T^{-1}$) to wavenumber $k > 0$ ($\mathrm{rad/m}$, dimension $L^{-1}$), phase velocity and group velocity ($\mathrm{m/s}$, dimension $L T^{-1}$) are
$$v_p(k) = \frac{\omega(k)}{k}, \qquad v_g(k) = \frac{\mathrm{d}\omega}{\mathrm{d}k}.$$
For power-law dispersion $\omega = \alpha k^p$, $v_g/v_p = p$. In dispersive optics, $n_g = n + \omega\,\mathrm{d}n/\mathrm{d}\omega$ (dimensionless) and $v_g = c/n_g$.

## Derivation

Superpose two modes $k_0 \pm \Delta k$ with $\omega_0 \pm \Delta\omega$ ($\Delta\omega \approx (\mathrm{d}\omega/\mathrm{d}k)\Delta k$):
$$\psi(x,t) = 2A\cos(\Delta k\,x - \Delta\omega\,t)\cos(k_0 x - \omega_0 t).$$
Carrier crests obey $k_0 x - \omega_0 t = \text{const}$ ($v_p = \omega_0/k_0$) while envelope peaks obey $\Delta k\,x - \Delta\omega\,t = \text{const}$ ($v_g = \Delta\omega/\Delta k \to \mathrm{d}\omega/\mathrm{d}k$).

## Worked example

A waveguide obeys $\omega(k) = \sqrt{\omega_c^2 + c^2 k^2}$ with $\omega_c = 6 \times 10^9\,\mathrm{rad/s}$, $c = 3 \times 10^8\,\mathrm{m/s}$ and $k = 25\,\mathrm{rad/m}$. Compute $\omega$, $v_p$ and $v_g$.

1. $ck = 7.5 \times 10^9\,\mathrm{rad/s} \implies \omega = \sqrt{36 + 56.25}\times 10^9 \approx 9.605 \times 10^9\,\mathrm{rad/s}$.
2. $v_p = \omega/k \approx 3.842 \times 10^8\,\mathrm{m/s} > c$; differentiating $\omega^2 = \omega_c^2 + c^2 k^2$ gives $v_g = c^2 k/\omega = c^2/v_p \approx 2.343 \times 10^8\,\mathrm{m/s} < c$ ($v_p v_g = c^2$, unit $\mathrm{m^2/s^2}$).

## Limiting cases and validity

As $k \to \infty$ in the waveguide, $v_p \to c$ and $v_g \to c$ (nondispersive vacuum limit). As $k \to 0^+$ (cutoff), $v_g \to 0$ while $v_p \to \infty$ with no causality violation. Near strong absorption lines where $\mathrm{d}^2\omega/\mathrm{d}k^2$ is large, pulses reshape rapidly and $v_g$ no longer equals the front signal speed.

### Common mistake

A frequent misconception is claiming that $v_p > c$ in a plasma or waveguide violates special relativity. Phase velocity tracks the geometric phase pattern of an infinite wave rather than causal energy transfer, which moves at $v_g < c$ in weakly dispersive regimes.

## Related concepts

This lesson builds on Wave superposition and beat frequencies and Derivative as slope of tangent line. It leads directly to Gaussian wave packets and dispersion.
