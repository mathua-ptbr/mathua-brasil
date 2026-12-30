# Biot-Savart law for steady currents

Just as Coulomb's law builds the electrostatic field by summing inverse-square contributions from every charge element, the Biot-Savart law constructs the magnetostatic field $\mathbf{B}(\mathbf{r})$ by integrating cross-product contributions from every steady current element $I\,d\mathbf{l}'$. Because each differential segment contributes a field curling around the wire according to the right-hand rule, magnetic field lines close on themselves rather than beginning or ending on sources. The Biot-Savart law is exact for any steady current distribution ($\partial\rho/\partial t = 0$, $\nabla\cdot\mathbf{J} = 0$) in vacuum and yields analytical fields for straight wires, circular arcs and coils.

## Magnetic field of a long straight wire

Integrating the Biot-Savart law along an infinitely long straight wire carrying steady current $I$ produces concentric circular magnetic field lines centered on the wire with magnitude at perpendicular distance $r > 0$:
$$B(r) = \frac{\mu_0 I}{2\pi r}.$$
Wrapping the fingers of the right hand around the wire with the thumb pointing along $I$ gives the azimuthal direction $\hat{\boldsymbol{\phi}}$ of $\mathbf{B}$.

## Magnetic field at the center of a circular current loop or arc

For a circular arc of radius $R$ subtending central angle $\phi$ (in radians) carrying steady current $I$, every element $d\mathbf{l}'$ is perpendicular to $\hat{\boldsymbol{\mathcal{R}}}$ pointing toward the center, so all elements add constructively along the axis:
$$B_{\text{arc}} = \frac{\mu_0 I \phi}{4\pi R}.$$
For a full circular loop ($\phi = 2\pi$) of $N$ turns, this simplifies to $B_{\text{center}} = \mu_0 N I / (2R)$. Straight radial leads pointing directly toward or away from the center satisfy $d\mathbf{l}' \times \hat{\boldsymbol{\mathcal{R}}} = \mathbf{0}$ and contribute zero field there.

## On-axis magnetic field of a circular current loop

Along the symmetry axis ($z$-axis) of a circular loop of radius $R$ carrying current $I$ in the $xy$-plane, perpendicular field components cancel around the ring, leaving an axial magnetic field
$$B_z(z) = \frac{\mu_0 I R^2}{2(z^2 + R^2)^{3/2}}.$$
For an $N$-turn thin coil, multiply by $N$. Notice that unlike a charged ring whose axial electric field vanishes at $z = 0$, the loop's axial magnetic field reaches its maximum at the center $z = 0$.

## Definition

The Biot-Savart law for a filamentary steady current $I$ along curve $C$ in vacuum is
$$\mathbf{B}(\mathbf{r}) = \frac{\mu_0}{4\pi} \int_C \frac{I\,d\mathbf{l}' \times \hat{\boldsymbol{\mathcal{R}}}}{\mathcal{R}^2}, \qquad \boldsymbol{\mathcal{R}} = \mathbf{r} - \mathbf{r}',$$
where $\mu_0 = 4\pi \times 10^{-7}\text{ T}\cdot\text{m/A}$ (dimension $\text{M}\cdot\text{L}\cdot\text{T}^{-2}\cdot\text{I}^{-2}$) is the vacuum permeability, $d\mathbf{l}'$ points along conventional current $I$ ($\text{A}$) and $\hat{\boldsymbol{\mathcal{R}}} = \boldsymbol{\mathcal{R}}/\mathcal{R}$ points from source element $\mathbf{r}'$ toward field point $\mathbf{r}$. Magnetic field $\mathbf{B}$ has SI unit tesla ($\text{T}$).

## Derivation

Place a circular loop of radius $R$ in the $xy$-plane centered at the origin with counterclockwise current $I$ when viewed from $+z$. At field point $\mathbf{r} = (0, 0, z)$, a source element at angle $\phi'$ has $\mathbf{r}' = R\hat{\mathbf{s}}$ and $d\mathbf{l}' = R\,d\phi'\,\hat{\boldsymbol{\phi}}$, giving separation vector $\boldsymbol{\mathcal{R}} = z\hat{\mathbf{z}} - R\hat{\mathbf{s}}$ of magnitude $\mathcal{R} = \sqrt{z^2 + R^2}$. Because $d\mathbf{l}' \perp \boldsymbol{\mathcal{R}}$, the differential magnitude is $dB = (\mu_0 I R\,d\phi')/(4\pi\mathcal{R}^2)$. By rotational symmetry, radial components cancel around the loop; the axial projection carries factor $\sin\alpha = R/\mathcal{R}$:
$$B_z(z) = \int_0^{2\pi} \frac{\mu_0 I R\,d\phi'}{4\pi (z^2 + R^2)} \frac{R}{\sqrt{z^2 + R^2}} = \frac{\mu_0 I R^2 (2\pi)}{4\pi (z^2 + R^2)^{3/2}} = \frac{\mu_0 I R^2}{2(z^2 + R^2)^{3/2}}.$$

## Worked example

A circular coil of $N = 10$ turns and radius $R = 0.40\text{ m}$ carries steady current $I = 5.0\text{ A}$. Compute the on-axis magnetic field at $z = 0.30\text{ m}$.

1. Slant distance: $\sqrt{z^2 + R^2} = \sqrt{0.30^2 + 0.40^2} = 0.50\text{ m}$, so $(z^2 + R^2)^{3/2} = 0.125\text{ m}^3$.
2. Substitute into the $N$-turn axial Biot-Savart formula with $\mu_0 = 4\pi \times 10^{-7}\text{ T}\cdot\text{m/A}$:
$$B_z = \frac{N \mu_0 I R^2}{2(z^2 + R^2)^{3/2}} = \frac{10 (4\pi \times 10^{-7})(5.0)(0.16)}{2(0.125)} = \frac{3.2\pi \times 10^{-6}}{0.25} = 12.8\pi \times 10^{-6}\text{ T} \approx 40.21\,\mu\text{T}.$$
Unit check: $(\text{T}\cdot\text{m/A})\cdot\text{A}\cdot\text{m}^2/\text{m}^3 = \text{T}$.

## Limiting cases and validity

- **Loop center ($z = 0$):** $B_z(0) = \mu_0 N I / (2R)$, matching the arc formula for $\phi = 2\pi$.
- **Far-field dipole limit ($|z| \gg R$):** $(z^2 + R^2)^{3/2} \approx |z|^3$, so $B_z \approx \frac{\mu_0}{4\pi}\frac{2(N I \pi R^2)}{|z|^3} = \frac{\mu_0}{4\pi}\frac{2\mu}{|z|^3}$, recovering the exact axial magnetic dipole field.
- **Steady-current restriction:** Biot-Savart fails for rapidly varying currents where displacement current and retardation ($t_r = t - \mathcal{R}/c$) generate radiation fields.

### Common mistake

Using the angle factor $z/\sqrt{z^2 + R^2}$ (from the charged electric ring) instead of $R/\sqrt{z^2 + R^2}$ for the magnetic loop's axial projection, or forgetting that straight wire segments aimed directly at the observation point contribute zero field because $d\mathbf{l}' \times \hat{\boldsymbol{\mathcal{R}}} = \mathbf{0}$.

## Related concepts

This lesson builds on Magnetic Lorentz force and cyclotron motion and Electric current density and charge continuity. It provides the foundation for Ampere's circuital law and magnetostatic curl.
