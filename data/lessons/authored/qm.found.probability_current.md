# Probability current and local conservation

Global normalization $\int_{-\infty}^\infty |\psi(x,t)|^2\,\mathrm{d}x = 1$ guarantees a particle never vanishes, yet quantum mechanics enforces an even tighter local conservation law: probability flows continuously across boundaries rather than teleporting. Exactly like electric charge density and current density in electromagnetism, quantum probability density $\rho = |\psi|^2$ and probability current $J$ obey the continuity equation $\partial\rho/\partial t + \partial J/\partial x = 0$. In scattering problems, $J$ defines incident, reflected and transmitted fluxes, fixing reflection and transmission probabilities $R$ and $T$.

## Quantum continuity equation

Integrating $\partial\rho/\partial t + \partial J/\partial x = 0$ over $[a, b]$ yields $\frac{\mathrm{d}}{\mathrm{d}t}\int_a^b \rho\,\mathrm{d}x = J(a,t) - J(b,t)$: probability builds up inside an interval at the net inflow rate across its endpoints.

## Probability current for plane waves and superpositions

A right-moving plane wave $\psi = A e^{ikx}$ carries current $J = (\hbar k/m)|A|^2 = v|A|^2$. For counter-propagating waves $\psi = A e^{ikx} + B e^{-ikx}$, cross terms cancel to give $J = (\hbar k/m)(|A|^2 - |B|^2)$.

## Phase gradients and standing-wave zero current

Writing $\psi = R e^{iS/\hbar}$ (real $R = \sqrt{\rho}$ and phase $S/\hbar$) gives $J = (\rho/m)\,\partial S/\partial x$. Thus probability flows exclusively where phase varies in space; every real bound state or pure standing wave carries $J = 0$.

## Definition

For mass $m > 0$ ($\mathrm{kg}$), wavefunction $\psi(x,t)$ ($\mathrm{m^{-1/2}}$) and $\rho = |\psi|^2$ ($\mathrm{m^{-1}}$), the 1D probability current (SI unit $\mathrm{s^{-1}}$, dimension $T^{-1}$; positive for $+x$ flow) is
$$J(x,t) = \frac{\hbar}{2 m i}\left(\psi^*\frac{\partial\psi}{\partial x} - \psi\frac{\partial\psi^*}{\partial x}\right) = \frac{\hbar}{m}\,\mathrm{Im}\!\left(\psi^*\frac{\partial\psi}{\partial x}\right), \qquad \frac{\partial\rho}{\partial t} + \frac{\partial J}{\partial x} = 0.$$

## Derivation

Multiply $i\hbar\,\partial_t\psi = -\frac{\hbar^2}{2m}\partial_x^2\psi + V\psi$ by $\psi^*$, subtract $\psi$ times its conjugate (canceling real $V\psi^*\psi$) and divide by $i\hbar$:
$$\frac{\partial\rho}{\partial t} = \frac{i\hbar}{2m}(\psi^*\psi_{xx} - \psi\psi_{xx}^*) = -\frac{\partial}{\partial x}\left[\frac{\hbar}{2mi}(\psi^*\psi_x - \psi\psi_x^*)\right] = -\frac{\partial J}{\partial x}.$$

## Worked example

A particle beam with $\hbar k/m = 4.0 \times 10^5\,\mathrm{m/s}$ has $\psi(x) = 5.0\,e^{ikx} + 3.0\,e^{-ikx}$ (amplitudes in $\mathrm{m^{-1/2}}$). Find $J_{\text{inc}}$, $J_{\text{refl}}$, $J_{\text{net}}$ and $R$.

1. Incident flux: $J_{\text{inc}} = (4.0 \times 10^5)(25) = 1.00 \times 10^7\,\mathrm{s^{-1}}$. Unit check: $(\mathrm{m/s})(\mathrm{m^{-1}}) = \mathrm{s^{-1}}$.
2. Reflected flux: $J_{\text{refl}} = -(4.0 \times 10^5)(9) = -3.60 \times 10^6\,\mathrm{s^{-1}}$.
3. Net flux and reflection: $J_{\text{net}} = 6.40 \times 10^6\,\mathrm{s^{-1}}$ and $R = |B|^2/|A|^2 = 9/25 = 0.36$.

## Limiting cases and validity

In any stationary state, $\partial\rho/\partial t = 0$ forces spatially uniform $J$, guaranteeing $R + T = 1$ across arbitrary barriers. A single real exponential $C e^{-\kappa x}$ has $J = 0$, whereas a complex sum $C e^{-\kappa x} + D e^{\kappa x}$ inside a finite barrier carries nonzero tunneling flux $J = (2\hbar\kappa/m)\,\mathrm{Im}(C^* D)$. In magnetic vector potential $\mathbf{A}$, gauge invariance adds a $-q\mathbf{A}/m$ term to $\mathbf{J}$.

### Common mistake

Students often claim $J = 0$ inside a tunneling barrier because each real exponential $e^{\pm\kappa x}$ has zero current. Inside a finite barrier both terms appear with complex amplitudes whose cross term carries the exact transmitted probability flux.

## Related concepts

This lesson builds on Time-dependent Schrodinger equation and Electric current density and charge continuity. It leads directly to Step potentials, reflection and transmission and Delta-function well and barrier potentials.
