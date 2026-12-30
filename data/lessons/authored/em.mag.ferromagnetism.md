# Paramagnetism, diamagnetism and ferromagnetism

Matter exhibits three fundamentally different magnetic responses depending on atomic electronic structure and collective spin interactions. **Diamagnets** (such as bismuth, copper and water) have no permanent atomic dipoles; an applied field induces tiny opposing orbital currents ($\chi_m < 0$, $|\chi_m| \sim 10^{-5}$), weakly repelling the field. **Paramagnets** (such as aluminum and oxygen) contain unpaired electron spins whose permanent dipoles align weakly with the field against thermal agitation ($\chi_m > 0$, $\chi_m \propto 1/T$). **Ferromagnets** (iron, cobalt, nickel) lock neighboring spins parallel through quantum exchange coupling into macroscopic magnetic domains, achieving huge permeability ($\mu_r \sim 10^2\text{–}10^5$), saturation and hysteresis below the Curie temperature $T_C$.

## Curie's law for paramagnetic susceptibility and magnetization

In an ideal dilute paramagnet at absolute temperature $T$ under weak applied field ($m B \ll k_B T$), thermal randomization competes against magnetic alignment to produce Curie's law:
$$\chi_m(T) = \frac{C_C}{T}, \qquad M = \chi_m H = \frac{C_C}{T} H,$$
where $C_C$ is the material's Curie constant (SI unit $\text{K}$). Cooling a paramagnet reduces thermal agitation and increases susceptibility inversely with temperature.

## Magnetic flux enhancement in a high-permeability ferromagnetic core

Inserting a soft ferromagnetic core of effective relative permeability $\mu_r \gg 1$ into a closed toroidal coil of $N$ turns, mean circumference $\ell = 2\pi r$ and cross-sectional area $A$ amplifies magnetic field and flux by factor $\mu_r$:
$$H = \frac{N I}{\ell}, \qquad B = \mu_0 \mu_r H, \qquad \Phi_B = B A = \frac{\mu_0 \mu_r N I A}{\ell}.$$
In transformer steel, high $\mu_r$ confines virtually all magnetic flux inside the core while keeping magnetizing current $I$ small.

## Magnetic circuit reluctance and air-gap flux

A closed ferromagnetic core interrupted by a narrow air gap of length $g$ acts like a series DC circuit driven by **magnetomotive force** $\mathcal{F} = N I$:
$$\Phi_B = \frac{N I}{\mathcal{R}_{\text{core}} + \mathcal{R}_{\text{gap}}}, \qquad \mathcal{R}_{\text{core}} = \frac{\ell_{\text{core}}}{\mu_0 \mu_r A}, \qquad \mathcal{R}_{\text{gap}} = \frac{g}{\mu_0 A}.$$
Even a tiny air gap ($g \ll \ell_{\text{core}}$) often dominates total reluctance whenever $g > \ell_{\text{core}}/\mu_r$, stabilizing inductor linearity and storing most of the magnetic energy in the gap.

## Definition

Magnetic susceptibility $\chi_m = M/H$ is dimensionless, Curie's constant $C_C = \chi_m T$ has SI unit kelvin ($\text{K}$), magnetomotive force $\mathcal{F} = N I$ has unit ampere-turns ($\text{A}$, dimension $\text{I}$) and magnetic reluctance $\mathcal{R} = \mathcal{F}/\Phi_B = \ell/(\mu A)$ has SI unit inverse henry ($\text{A/Wb} = \text{H}^{-1}$, dimension $\text{M}^{-1}\cdot\text{L}^{-2}\cdot\text{T}^2\cdot\text{I}^2$). Above the Curie temperature $T_C$, ferromagnetic exchange order melts into paramagnetism following the Curie-Weiss law $\chi_m = C_C / (T - T_C)$.

## Derivation

Apply Ampere's law for $\mathbf{H}$ around the centerline of a gapped ferromagnetic core of core path length $\ell_c$, air gap length $g$ and uniform cross-sectional area $A$ (neglecting fringing when $g \ll \sqrt{A}$):
$$\oint \mathbf{H}\cdot d\mathbf{l} = H_c \ell_c + H_g g = N I.$$
By normal flux continuity across the core-air interface ($B_{2\perp} = B_{1\perp}$), both sections carry the same magnetic flux $\Phi_B = B A$, so $H_c = \Phi_B/(\mu_0 \mu_r A)$ and $H_g = \Phi_B/(\mu_0 A)$. Substituting into Ampere's law yields
$$\Phi_B \left(\frac{\ell_c}{\mu_0 \mu_r A} + \frac{g}{\mu_0 A}\right) = N I \implies \Phi_B = \frac{N I}{\mathcal{R}_{\text{core}} + \mathcal{R}_{\text{gap}}}.$$
Notice the exact algebraic analogy with Ohm's law $I = \mathcal{E}/(R_1 + R_2)$: $\Phi_B \leftrightarrow I$, $N I \leftrightarrow \mathcal{E}$ and $\mathcal{R} \leftrightarrow R$.

## Worked example

An iron magnetic core ($\mu_r = 1000$, core length $\ell_c = 0.40\text{ m}$, cross-sectional area $A = 5.0 \times 10^{-4}\text{ m}^2$) has a narrow air gap of width $g = 1.6\text{ mm} = 1.6 \times 10^{-3}\text{ m}$ and is wound with $N = 200$ turns carrying $I = 2.0\text{ A}$. Compute the effective magnetic field $B$ in the gap and the magnetic flux $\Phi_B$.

1. Effective air-equivalent path length:
$$\ell_{\text{eff}} = \frac{\ell_c}{\mu_r} + g = \frac{0.40}{1000} + 0.0016 = 0.0004 + 0.0016 = 0.0020\text{ m}.$$
Notice the $1.6\text{ mm}$ air gap accounts for $80\%$ of the total reluctance!
2. Gap field $B = \Phi_B / A = \mu_0 N I / \ell_{\text{eff}}$:
$$B = \frac{(4\pi \times 10^{-7}\text{ T}\cdot\text{m/A})(200)(2.0\text{ A})}{0.0020\text{ m}} = 2.513 \times 10^{-1}\text{ T} \approx 0.251\text{ T}.$$
3. Total magnetic flux: $\Phi_B = B A = (0.2513\text{ T})(5.0 \times 10^{-4}\text{ m}^2) = 1.257 \times 10^{-4}\text{ Wb} = 125.7\,\mu\text{Wb}$.
Unit check: $(\text{T}\cdot\text{m/A})\cdot\text{A}/\text{m} = \text{T}$, and $\text{T}\cdot\text{m}^2 = \text{Wb}$.

## Limiting cases and validity

- **High-field paramagnetic saturation ($m B \gg k_B T$):** Curie's law $M = C_C H/T$ cannot grow unboundedly as $T \to 0$; magnetization saturates smoothly at $M_{\text{sat}} = n_d m$ once all atomic dipoles align.
- **Hysteresis and core loss:** Real ferromagnets trace a history-dependent $B$-$H$ hysteresis loop; the enclosed area $\oint H\,dB$ equals energy dissipated as heat per unit volume per AC magnetization cycle, breaking single-valued $\mu_r$.

### Common mistake

Neglecting a millimeter air gap in a ferromagnetic core because $g \ll \ell_c$; dividing $\ell_c$ by $\mu_r \sim 10^3$ makes the small air gap carry far more reluctance than the entire iron ring. Another pitfall is plugging Celsius temperature instead of absolute kelvin $T$ into Curie's law $\chi_m = C_C/T$.

## Related concepts

This lesson builds on Auxiliary magnetic field H and linear media. It underpins transformer core engineering, high-inductance coils, permanent magnets and magnetic data storage.
