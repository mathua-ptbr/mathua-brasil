# Electrostatic boundary conditions across dielectrics

Whenever an electrostatic field crosses the interface between two different insulating materials, the abrupt change in permittivity produces bound surface charges that cause electric field lines to kink and change magnitude. Applying the integral forms of $\nabla \cdot \mathbf{D} = \rho_f$ and $\nabla \times \mathbf{E} = \mathbf{0}$ to infinitesimal pillboxes and loops straddling the interface yields exact jump conditions linking the normal and tangential components on both sides. These electrostatic boundary conditions govern composite capacitors, high-voltage cable insulation and the normal-incidence reflection physics of optical waves.

## Normal displacement jump across a charged interface

Across a boundary separating medium 1 (permittivity $\varepsilon_1 = \kappa_1\varepsilon_0$) and medium 2 (permittivity $\varepsilon_2 = \kappa_2\varepsilon_0$) with unit normal $\hat{\mathbf{n}}$ pointing from medium 1 into medium 2, the normal component of $\mathbf{D}$ jumps by any free surface charge density $\sigma_f$ placed on the interface:
$$D_{2\perp} - D_{1\perp} = \sigma_f \implies \varepsilon_2 E_{2\perp} - \varepsilon_1 E_{1\perp} = \sigma_f.$$
At a charge-free dielectric interface ($\sigma_f = 0$), $D_\perp$ is continuous: $\kappa_1 E_{1\perp} = \kappa_2 E_{2\perp}$, so the normal electric field is weaker in the higher-$\kappa$ medium.

## Tangential field continuity across a dielectric boundary

Because static electric fields are conservative ($\oint \mathbf{E}\cdot d\mathbf{l} = 0$), the component of $\mathbf{E}$ parallel to any interface is always continuous, even when free surface charge is present:
$$\mathbf{E}_{2\parallel} = \mathbf{E}_{1\parallel}.$$
For linear dielectrics, this forces the tangential displacement field to jump in proportion to permittivity:
$$\frac{D_{2\parallel}}{\kappa_2} = \frac{D_{1\parallel}}{\kappa_1} \implies D_{2\parallel} = \frac{\kappa_2}{\kappa_1} D_{1\parallel}.$$

## Refraction of electrostatic field lines at an interface

Let $\theta_1$ and $\theta_2$ be the angles that $\mathbf{E}_1$ and $\mathbf{E}_2$ make with the interface normal $\hat{\mathbf{n}}$ across a free-charge-free boundary ($\sigma_f = 0$). Writing $\tan\theta_i = E_{i\parallel}/E_{i\perp}$ and combining $E_{2\parallel} = E_{1\parallel}$ with $\kappa_2 E_{2\perp} = \kappa_1 E_{1\perp}$ yields the electrostatic law of field-line refraction:
$$\frac{\tan\theta_2}{\tan\theta_1} = \frac{\kappa_2}{\kappa_1}.$$
Entering a higher-permittivity dielectric ($\kappa_2 > \kappa_1$), electric field lines bend *away* from the normal toward the interface plane.

## Definition

At an interface $S$ separating region 1 and region 2 with unit normal $\hat{\mathbf{n}}$ directed from region 1 toward region 2, any vector field $\mathbf{F}$ decomposes into normal scalar component $F_\perp = \mathbf{F}\cdot\hat{\mathbf{n}}$ and tangential vector $\mathbf{F}_\parallel = \mathbf{F} - F_\perp \hat{\mathbf{n}}$. The electrostatic boundary conditions are $D_{2\perp} - D_{1\perp} = \sigma_f$ (units $\text{C/m}^2$) and $\mathbf{E}_{2\parallel} - \mathbf{E}_{1\parallel} = \mathbf{0}$ (units $\text{V/m}$), while potential itself is continuous ($V_2 = V_1$) whenever no dipole layer exists on $S$.

## Derivation

1. **Normal condition:** Construct a tiny Gaussian pillbox of face area $\Delta A$ and thickness $h \to 0$ straddling $S$, with top face in medium 2 and bottom face in medium 1. As $h \to 0$, side-wall flux vanishes and enclosed free charge is $\sigma_f \Delta A$. Gauss's law $\oint \mathbf{D}\cdot d\mathbf{A} = Q_{f,\text{enc}}$ yields $(D_{2\perp} - D_{1\perp})\Delta A = \sigma_f \Delta A$, hence $D_{2\perp} - D_{1\perp} = \sigma_f$.
2. **Tangential condition:** Construct a narrow rectangular loop of length $L$ parallel to $S$ and height $h \to 0$ straddling $S$. As $h \to 0$, the short segments perpendicular to $S$ contribute vanishingly. Applying $\oint \mathbf{E}\cdot d\mathbf{l} = 0$ gives $(E_{2\parallel} - E_{1\parallel})L = 0$, hence $\mathbf{E}_{2\parallel} = \mathbf{E}_{1\parallel}$.

## Worked example

An electric field in medium 1 ($\kappa_1 = 2.0$) approaches a charge-free flat interface with medium 2 ($\kappa_2 = 6.0$) with components $E_{1\perp} = 18\text{ kV/m}$ and $E_{1\parallel} = 8\text{ kV/m}$. Find $E_{2\perp}$, $E_{2\parallel}$ and the magnitude $E_2$ in medium 2.

1. Normal component ($\sigma_f = 0 \implies \kappa_2 E_{2\perp} = \kappa_1 E_{1\perp}$):
$$E_{2\perp} = \frac{\kappa_1}{\kappa_2} E_{1\perp} = \frac{2.0}{6.0}(18\text{ kV/m}) = 6.0\text{ kV/m}.$$
2. Tangential component (always continuous):
$$E_{2\parallel} = E_{1\parallel} = 8.0\text{ kV/m}.$$
3. Resultant magnitude in medium 2:
$$E_2 = \sqrt{E_{2\perp}^2 + E_{2\parallel}^2} = \sqrt{6.0^2 + 8.0^2} = \sqrt{36 + 64} = 10.0\text{ kV/m}.$$
Unit check: $\kappa_1/\kappa_2$ is dimensionless, so $E_2$ retains units of $\text{kV/m}$. Notice $\tan\theta_1 = 8/18 = 4/9$ while $\tan\theta_2 = 8/6 = 4/3 = 3\tan\theta_1 = (\kappa_2/\kappa_1)\tan\theta_1$.

## Limiting cases and validity

- **Conductor limit ($\kappa_2 \to \infty$):** $E_{2\perp} \to 0$ and tangential field vanishes inside an ideal conductor, forcing exterior field lines to meet the boundary at $\theta_1 = 0^\circ$ (purely normal).
- **Equal-media limit ($\kappa_2 = \kappa_1, \sigma_f = 0$):** Both $E_\perp$ and $E_\parallel$ are continuous and $\theta_2 = \theta_1$, so field lines pass undeflected.
- **Time-varying regime:** Tangential $\mathbf{E}_\parallel$ remains continuous even in full electrodynamics because the area of a vanishing-height loop encloses zero changing magnetic flux.

### Common mistake

Confusing which field is continuous normally versus tangentially (setting $E_{2\perp} = E_{1\perp}$ instead of $D_{2\perp} = D_{1\perp}$), or mistakenly applying Snell's sine law ($\sin\theta_2/\sin\theta_1$) instead of the tangent refraction law ($\tan\theta_2/\tan\theta_1 = \kappa_2/\kappa_1$) to static field lines.

## Related concepts

This lesson builds on Electric displacement D and linear dielectrics and The curl of a planar field. It provides the foundation for Reflection, refraction and Fresnel equations.
