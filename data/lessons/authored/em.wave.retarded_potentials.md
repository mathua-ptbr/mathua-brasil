# Retarded potentials and causal propagation

In electrostatics and magnetostatics, potentials appear to respond instantaneously to distant charges and currents. In electrodynamics, however, no electromagnetic influence can propagate faster than the vacuum speed of light $c$. Solving the inhomogeneous Lorenz-gauge wave equations for $V$ and $\mathbf{A}$ enforces strict relativistic causality automatically: the potentials observed at field point $\mathbf{r}$ and time $t$ depend not on what the sources are doing *right now*, but on what each source element at $\mathbf{r}'$ was doing at the earlier **retarded time** $t_r = t - |\mathbf{r} - \mathbf{r}'|/c$—precisely early enough for a light-speed news signal to arrive at $(\mathbf{r}, t)$.

## Retarded time and light-cone causal delay

For a source element at position $\mathbf{r}'$ and an observer at position $\mathbf{r}$ separated by distance $\mathcal{R} = |\mathbf{r} - \mathbf{r}'|$, the light-travel delay is $\Delta t = \mathcal{R}/c$ and the **retarded time** is
$$t_r = t - \frac{\mathcal{R}}{c} = t - \frac{|\mathbf{r} - \mathbf{r}'|}{c}.$$
In spacetime geometry, all source events $(\mathbf{r}', t_r)$ influencing the observer at $(\mathbf{r}, t)$ lie strictly on the observer's **past light cone** $|\mathbf{r} - \mathbf{r}'| = c(t - t_r)$ with $t_r \le t$.

## Retarded scalar potential of a time-varying source

Replacing static charge density $\rho(\mathbf{r}')$ with retarded charge density $\rho(\mathbf{r}', t_r)$ gives the exact Lorenz-gauge retarded scalar potential:
$$V(\mathbf{r}, t) = \frac{1}{4\pi\varepsilon_0} \int \frac{\rho(\mathbf{r}', t_r)}{\mathcal{R}}\,d\tau'.$$
For a compact stationary source at the origin with time-varying charge $Q(t)$ observed at distance $r \gg d$, $V(r, t) = k_e Q(t - r/c)/r$—the news of any charge pulse arrives strictly after delay $r/c$.

## Retarded vector potential and radiation-zone delay phase

Similarly, the exact Lorenz-gauge retarded vector potential is
$$\mathbf{A}(\mathbf{r}, t) = \frac{\mu_0}{4\pi} \int \frac{\mathbf{J}(\mathbf{r}', t_r)}{\mathcal{R}}\,d\tau'.$$
For a harmonically oscillating localized current $\mathbf{J}(\mathbf{r}', t) = \mathbf{J}_0(\mathbf{r}')e^{-i\omega t}$, evaluating at $t_r = t - \mathcal{R}/c$ inserts the propagating spatial phase factor $e^{i\omega\mathcal{R}/c} = e^{ik\mathcal{R}}$ where $k = \omega/c = 2\pi/\lambda$. Across a source of finite size $d$, retardation phase lag between opposite ends is $\Delta\phi = k d = 2\pi d/\lambda$.

## Definition

Retarded time $t_r = t - |\mathbf{r} - \mathbf{r}'|/c$ has SI unit second ($\text{s}$, dimension $\text{T}$). Light-travel distance $\mathcal{R} = |\mathbf{r} - \mathbf{r}'|$ has unit meter ($\text{m}$). Retarded scalar potential $V$ has unit $\text{V}$, retarded vector potential $\mathbf{A}$ has unit $\text{T}\cdot\text{m}$ and vacuum wave speed is $c = 2.998 \times 10^8\text{ m/s}$ (often taken as $3.00 \times 10^8\text{ m/s}$). Selecting $t_r = t - \mathcal{R}/c$ (rather than the mathematically valid advanced time $t_a = t + \mathcal{R}/c$) imposes physical causality: effects follow causes.

## Derivation

Consider a point source at the origin governed by the Lorenz-gauge wave equation $\left(\nabla^2 - \frac{1}{c^2}\frac{\partial^2}{\partial t^2}\right)V = -\frac{q(t)}{\varepsilon_0}\delta^{(3)}(\mathbf{r})$. Away from $r = 0$, spherical symmetry gives $\frac{1}{r}\frac{\partial^2(r V)}{\partial r^2} - \frac{1}{c^2}\frac{\partial^2(r V)}{\partial t^2} = 0$, whose general d'Alembert solution is $r V(r, t) = f(t - r/c) + g(t + r/c)$. Discarding the incoming acausal wave $g(t + r/c)$ leaves $V(r, t) = f(t - r/c)/r$. As $r \to 0$, $t - r/c \to t$; integrating $\nabla^2 V$ over a tiny sphere of radius $\epsilon \to 0$ must recover the instantaneous Coulomb singularity $q(t)/(4\pi\varepsilon_0 r)$, fixing $f(t) = q(t)/(4\pi\varepsilon_0)$. Superposing over continuous volume sources $\rho(\mathbf{r}', t)$ and $\mathbf{J}(\mathbf{r}', t)$ immediately yields the retarded integrals for $V$ and $\mathbf{A}$.

## Worked example

A localized radio beacon at the origin switches on an oscillating current $I(t) = I_0\sin(\omega t)$ at $t = 0$ with frequency $f = 50\text{ MHz}$ ($c = 3.00 \times 10^8\text{ m/s}$). An observer sits at distance $r = 120\text{ m}$. Find the causal arrival time $t_{\text{arr}}$, the retarded time $t_r$ corresponding to laboratory time $t = 1.00\,\mu\text{s}$ and the propagation phase lag $\Delta\phi = \omega r / c$ in radians.

1. Light-travel delay (arrival time of first wavefront):
$$t_{\text{arr}} = \frac{r}{c} = \frac{120\text{ m}}{3.00 \times 10^8\text{ m/s}} = 4.00 \times 10^{-7}\text{ s} = 0.40\,\mu\text{s}.$$
2. Retarded time at $t = 1.00\,\mu\text{s}$:
$$t_r = t - \frac{r}{c} = 1.00\,\mu\text{s} - 0.40\,\mu\text{s} = 0.60\,\mu\text{s}.$$
3. Phase lag ($\lambda = c/f = 3.00 \times 10^8 / (50 \times 10^6) = 6.00\text{ m}$):
$$\Delta\phi = \frac{2\pi r}{\lambda} = \frac{2\pi(120\text{ m})}{6.00\text{ m}} = 40\pi \approx 125.66\text{ rad} \quad (20\text{ full cycles}).$$
Unit check: $\text{m}/(\text{m/s}) = \text{s}$, and $(\text{rad/s})\cdot\text{m}/(\text{m/s}) = \text{rad}$.

## Limiting cases and validity

- **Quasistatic near-field limit ($d/\lambda \ll 1$ and $r/\lambda \ll 1$):** When propagation delay $r/c$ is negligible compared to the source oscillation period $T = 1/f$, $t_r \approx t$ and retarded potentials collapse cleanly back into instantaneous Coulomb and Biot-Savart integrals.
- **Moving point charges (Lienard-Wiechert correction):** When a point charge moves at relativistic velocity $\mathbf{v}$, the finite transit time of the light shell across the charge's extent multiplies the denominator by $(1 - \hat{\boldsymbol{\mathcal{R}}}\cdot\mathbf{v}/c)$, producing the Lienard-Wiechert potentials.

### Common mistake

Computing $\mathbf{E}$ and $\mathbf{B}$ from retarded potentials by differentiating only the explicit $1/\mathcal{R}$ factor while forgetting the chain-rule spatial derivative of $t_r = t - \mathcal{R}/c$ (specifically $\nabla t_r = -\hat{\boldsymbol{\mathcal{R}}}/c$); that chain-rule term is precisely what generates the $1/r$ electromagnetic radiation fields!

## Related concepts

This lesson builds on Electrodynamic potentials and Lorenz gauge and Electromagnetic wave equation in vacuum. It provides the foundation for Electric dipole radiation and Larmor formula.
