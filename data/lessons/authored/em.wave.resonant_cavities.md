# Electromagnetic resonant cavities and quality factor

Closing both ends of a hollow metallic waveguide with conducting walls traps electromagnetic waves inside a sealed box, forming a **resonant cavity**. Just as a plucked guitar string vibrates only at discrete standing-wave harmonics, electromagnetic fields inside a cavity exist only at discrete resonant frequencies $f_{mnp}$ where half-wavelengths fit cleanly along all three interior dimensions. Because finite wall conductivity slowly drains field energy through skin-depth ohmic heating, every real cavity exhibits a finite **quality factor** $Q$ that governs resonance sharpness, spectral bandwidth and energy ring-down time. Resonant cavities serve as precision frequency references, microwave ovens, particle-accelerator RF stages and optical laser resonators.

## Rectangular cavity resonant mode frequencies

Inside a rectangular conducting box of interior dimensions $a \times b \times d$ filled with a lossless medium of wave speed $v = c/n$, standing waves along all three axes quantize the wavevector components to $k_x = m\pi/a$, $k_y = n\pi/b$ and $k_z = p\pi/d$, giving resonant frequencies
$$f_{mnp} = \frac{v}{2}\sqrt{\left(\frac{m}{a}\right)^2 + \left(\frac{n}{b}\right)^2 + \left(\frac{p}{d}\right)^2},$$
where at least two of the nonnegative integers $(m, n, p)$ must be nonzero (specifically, $\text{TE}_{mnp}$ requires $p \ge 1$ and $m, n$ not both zero; $\text{TM}_{mnp}$ requires $m \ge 1, n \ge 1, p \ge 0$).

## Quality factor, stored energy and power dissipation

The dimensionless **quality factor** $Q$ measures the ratio of electromagnetic energy $U$ stored inside the cavity to the energy dissipated per radian of oscillation ($P_{\text{loss}}/\omega_0$):
$$Q = \omega_0 \frac{U}{P_{\text{loss}}} = 2\pi f_0 \frac{U}{P_{\text{loss}}}.$$
Because surface losses scale with skin depth $\delta$ and surface area $A_{\text{wall}}$ while stored energy scales with cavity volume $\mathcal{V}$, metallic cavities satisfy the geometric estimate $Q \sim \mathcal{V}/(\delta A_{\text{wall}})$—typically $10^3\text{–}10^5$ for copper and up to $10^{10}$ for superconducting niobium accelerator cavities.

## Resonance bandwidth and energy decay time

In the time domain, free-decaying cavity energy obeys $dU/dt = -P_{\text{loss}} = -(\omega_0/Q)U$, decaying exponentially as $U(t) = U_0 e^{-t/\tau_E}$ with **energy decay time**
$$\tau_E = \frac{Q}{\omega_0} = \frac{Q}{2\pi f_0}.$$
In the frequency domain (for high-$Q$ cavities, $Q \gg 1$), the full width at half-maximum (FWHM) spectral **bandwidth** of the Lorentzian power resonance peak is
$$\Delta f = \frac{f_0}{Q}, \qquad \Delta\omega = \frac{\omega_0}{Q} = \frac{1}{\tau_E}.$$

## Definition

Mode indices $(m, n, p)$ are nonnegative integers indexing standing-wave half-cycles along $(x, y, z)$. Resonant frequency $f_{mnp}$ and FWHM bandwidth $\Delta f$ have SI unit $\text{Hz}$; stored energy $U$ has unit $\text{J}$; average wall dissipation power $P_{\text{loss}}$ has unit $\text{W}$; energy ring-down time $\tau_E$ has unit $\text{s}$; quality factor $Q$ is dimensionless. Note that field amplitude decays as $e^{-t/(2\tau_E)}$ (half as fast as energy $U \propto E^2$).

## Derivation

Cap a rectangular waveguide of cross section $a \times b$ with conducting plates at $z = 0$ and $z = d$. Superposing forward ($e^{+ik_z z}$) and backward ($e^{-ik_z z}$) waveguide modes to enforce tangential $\mathbf{E}_\parallel = \mathbf{0}$ at both $z = 0$ and $z = d$ requires $\sin(k_z d) = 0 \implies k_z = p\pi/d$ for integer $p$. Substituting into the waveguide dispersion relation $\omega^2/v^2 = k_x^2 + k_y^2 + k_z^2$ directly yields
$$f_{mnp} = \frac{\omega_{mnp}}{2\pi} = \frac{v}{2}\sqrt{\left(\frac{m}{a}\right)^2 + \left(\frac{n}{b}\right)^2 + \left(\frac{p}{d}\right)^2}.$$
From $Q = \omega_0 U / P_{\text{loss}}$ and energy conservation $dU/dt = -P_{\text{loss}}$, we obtain $dU/dt = -(\omega_0/Q)U \implies U(t) = U_0 e^{-\omega_0 t / Q}$, fixing $\tau_E = Q/\omega_0$. Taking the Fourier transform of the damped field amplitude $e^{-i\omega_0 t - t/(2\tau_E)}$ produces a Lorentzian power spectrum $|F(\omega)|^2 \propto [(\omega - \omega_0)^2 + (1/(2\tau_E))^2]^{-1}$ with FWHM $\Delta\omega = 1/\tau_E = \omega_0/Q$.

## Worked example

An air-filled rectangular microwave cavity has dimensions $a = 6.0\text{ cm}$, $b = 4.0\text{ cm}$ and $d = 3.0\text{ cm}$ ($c = 3.00 \times 10^8\text{ m/s}$). Find the fundamental $\text{TE}_{101}$ resonant frequency $f_{101}$. If the cavity has $Q = 4000$ while storing $U = 2.0\text{ mJ}$ of energy, compute its FWHM bandwidth $\Delta f$ and wall dissipation power $P_{\text{loss}}$.

1. Fundamental $\text{TE}_{101}$ frequency ($m=1, n=0, p=1$ with $a = 0.060\text{ m}, d = 0.030\text{ m}$):
$$f_{101} = \frac{3.00 \times 10^8}{2}\sqrt{\left(\frac{1}{0.060}\right)^2 + \left(\frac{1}{0.030}\right)^2} = (1.50 \times 10^8)\sqrt{277.78 + 1111.11} = (1.50 \times 10^8)(37.268) \approx 5.59\text{ GHz}.$$
2. Bandwidth: $\Delta f = f_0 / Q = (5.59 \times 10^9\text{ Hz})/4000 \approx 1.40 \times 10^6\text{ Hz} = 1.40\text{ MHz}$.
3. Power loss ($\omega_0 = 2\pi f_0 \approx 3.512 \times 10^{10}\text{ rad/s}$):
$$P_{\text{loss}} = \frac{\omega_0 U}{Q} = \frac{(3.512 \times 10^{10}\text{ s}^{-1})(2.0 \times 10^{-3}\text{ J})}{4000} \approx 17.56\text{ kW}.$$
Unit check: $\text{s}^{-1}\cdot\text{J} = \text{W}$, and $\text{Hz}/1 = \text{Hz}$.

## Limiting cases and validity

- **Ideal lossless limit ($Q \to \infty$):** Wall conductivity $\sigma \to \infty$, $P_{\text{loss}} \to 0$, $\tau_E \to \infty$ and $\Delta f \to 0$, giving infinitely sharp delta-function resonant lines.
- **High-frequency mode density limit ($f \gg c/a$):** Counting integer lattice points $(m, n, p)$ inside an octant of radius $2a f/c$ gives two polarizations per $(m,n,p)$ and mode density $g(f) = 8\pi f^2 / c^3$ per unit volume—the exact classical foundation of Planck's blackbody radiation law!

### Common mistake

Using $Q = f_0 U / P_{\text{loss}}$ instead of $Q = 2\pi f_0 U / P_{\text{loss}} = \omega_0 U / P_{\text{loss}}$ (missing the factor of $2\pi$ because $Q$ is defined per *radian*, not per *cycle*). Another pitfall is trying to excite a $\text{TE}_{100}$ cavity mode (which vanishes identically when $p = 0$ because $\sin(0) = 0$).

## Related concepts

This lesson builds on Rectangular waveguides and cutoff frequencies and Driven oscillators and resonance. It provides the foundation for Photon gas and Planck blackbody radiation.
