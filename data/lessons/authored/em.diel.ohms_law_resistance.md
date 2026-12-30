# Ohm's law, resistivity and Joule heating

In metals and many doped semiconductors at fixed temperature, charge carriers accelerate briefly in an applied electric field before scattering off lattice vibrations and impurities, reaching a steady average drift velocity proportional to $\mathbf{E}$. This linear material response is Ohm's law. Unlike Gauss's law or charge conservation, Ohm's law is an empirical constitutive relation rather than a fundamental law of nature: it accurately describes metallic resistors and electrolytes across wide operating ranges, while breaking down in diodes, plasmas and superconductors. Whenever current flows through resistive matter, electric field work transfers irreversibly into thermal energy via Joule heating.

## Wire resistance from resistivity and geometry

For a uniform cylindrical conductor of length $L$, cross-sectional area $A$ and intrinsic resistivity $\rho_e$ (the reciprocal of electrical conductivity $\sigma = 1/\rho_e$), the macroscopic resistance is
$$R = \rho_e \frac{L}{A} = \frac{L}{\sigma A}.$$
Longer wires oppose current more strongly ($R \propto L$), whereas thicker wires provide wider parallel conduction channels ($R \propto 1/A$).

## Microscopic and macroscopic Ohm's law

Locally inside an isotropic ohmic conductor, current density is proportional to electric field:
$$\mathbf{J} = \sigma \mathbf{E} = \frac{\mathbf{E}}{\rho_e}.$$
For a uniform wire of length $L$ and area $A$ carrying steady current $I = J A$ under voltage drop $V = E L$, this local relation integrates directly into macroscopic Ohm's law:
$$V = I R.$$

## Joule heating power and dissipated energy

As charge $dq = I\,dt$ drops through potential difference $V$ across a resistor, the electric field does work $dW = V\,dq = V I\,dt$, which collisions convert into heat. The instantaneous Joule heating power is
$$P = I V = I^2 R = \frac{V^2}{R},$$
and locally the dissipated power per unit volume is $p = \mathbf{J}\cdot\mathbf{E} = \sigma E^2 = \rho_e J^2$. Over steady duration $t$, total thermal energy dissipated is $W = P t$.

## Definition

Electrical resistance $R = V/I$ has SI unit ohm ($\Omega = \text{V/A} = \text{kg}\cdot\text{m}^2/(\text{s}^3\cdot\text{A}^2)$, dimension $\text{M}\cdot\text{L}^2\cdot\text{T}^{-3}\cdot\text{I}^{-2}$). Resistivity $\rho_e$ has unit $\Omega\cdot\text{m}$, conductivity $\sigma = 1/\rho_e$ has unit $\text{S/m} = (\Omega\cdot\text{m})^{-1}$ and power $P$ has unit watt ($\text{W} = \text{J/s}$). Sign convention: conventional current $I > 0$ flows through a passive resistor from higher potential to lower potential, making dissipated power $P = I^2 R$ strictly nonnegative.

## Derivation

In the classical Drude model, an electron of charge $-e$ and mass $m$ between random collisions (mean scattering time $\tau_c$) accelerates at $\mathbf{a} = -e\mathbf{E}/m$, acquiring mean drift velocity $\mathbf{v}_d = -(e\tau_c/m)\mathbf{E}$. Substituting into $\mathbf{J} = n(-e)\mathbf{v}_d$ gives
$$\mathbf{J} = \left(\frac{n e^2 \tau_c}{m}\right)\mathbf{E} = \sigma \mathbf{E}.$$
For a uniform wire along $+x$ of length $L$ and area $A$ with constant $E_x = V/L$ and $J_x = I/A$, rewriting $E_x = \rho_e J_x$ yields $V/L = \rho_e (I/A)$, so $V = (\rho_e L/A)I = I R$. Integrating local power density $\mathbf{J}\cdot\mathbf{E}$ over volume $AL$ gives $P = (I/A)(V/L)(AL) = IV = I^2 R$.

## Worked example

A nichrome heating wire of resistivity $\rho_e = 1.2 \times 10^{-6}\,\Omega\cdot\text{m}$, length $L = 5.0\text{ m}$ and cross-sectional area $A = 0.50\text{ mm}^2 = 5.0 \times 10^{-7}\text{ m}^2$ is connected across $V = 24\text{ V}$. Find its resistance $R$, current $I$ and Joule heating power $P$.

1. Wire resistance:
$$R = \rho_e \frac{L}{A} = (1.2 \times 10^{-6}\,\Omega\cdot\text{m})\frac{5.0\text{ m}}{5.0 \times 10^{-7}\text{ m}^2} = 12\,\Omega.$$
2. Current via Ohm's law: $I = V/R = 24\text{ V} / 12\,\Omega = 2.0\text{ A}$.
3. Dissipated Joule power: $P = I^2 R = (2.0\text{ A})^2 (12\,\Omega) = 48\text{ W}$ (equivalently $V^2/R = 576/12 = 48\text{ W}$).
Unit check: $(\Omega\cdot\text{m})\cdot\text{m}/\text{m}^2 = \Omega$ and $\text{A}^2\cdot\Omega = \text{A}\cdot\text{V} = \text{W}$.

## Limiting cases and validity

- **Temperature dependence:** Heating raises lattice scattering in metals, increasing $\rho_e(T) \approx \rho_0[1 + \alpha(T - T_0)]$, so an incandescent filament departs from constant-$R$ ohmic behavior between cold and hot states.
- **Non-ohmic devices and superconductors:** Semiconductor p-n junctions exhibit exponential $I(V)$ curves, and superconductors below $T_c$ drop to $\rho_e = 0$ identically, allowing persistent currents with zero Joule loss.

### Common mistake

Confusing resistivity $\rho_e$ (an intensive material property in $\Omega\cdot\text{m}$) with resistance $R$ (an extensive object property in $\Omega$), or using $P = V^2/R$ with the total battery voltage rather than the voltage drop across that specific resistor in a multi-resistor circuit.

## Related concepts

This lesson builds on Electric current density and charge continuity and Mechanical power and energy transfer rate. It provides the foundation for Kirchhoff's junction and loop rules and Electromagnetic waves in conductors and skin depth.
