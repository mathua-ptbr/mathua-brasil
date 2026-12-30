# Magnetostatic boundary conditions across media

When a magnetic field crosses the interface between two materials of different magnetic permeability—such as an iron transformer core meeting an air gap or a superconducting shield bordering vacuum—bound surface currents cause the magnetic field lines to bend sharply. Just as Gaussian pillboxes and Amperian loops fixed electrostatic jumps across dielectrics, applying $\nabla\cdot\mathbf{B} = 0$ and $\nabla\times\mathbf{H} = \mathbf{J}_f$ across an interface establishes exact jump conditions for the normal component of $\mathbf{B}$ and the tangential component of $\mathbf{H}$. These rules govern magnetic shielding, air-gap flux guiding and optical boundary matching.

## Continuity of normal magnetic field across an interface

Because magnetic monopoles do not exist ($\oint \mathbf{B}\cdot d\mathbf{A} = 0$), the component of $\mathbf{B}$ normal to any boundary between medium 1 and medium 2 is always strictly continuous, even if a free surface current flows on the interface:
$$B_{2\perp} = B_{1\perp}.$$
In linear media ($\mathbf{B} = \mu\mathbf{H}$), this forces the normal component of $\mathbf{H}$ to jump inversely with permeability:
$$\mu_2 H_{2\perp} = \mu_1 H_{1\perp} \implies H_{2\perp} = \frac{\mu_{r1}}{\mu_{r2}} H_{1\perp}.$$

## Tangential H jump across a surface free current

Applying Ampere's law for $\mathbf{H}$ to a tiny loop straddling the interface (with unit normal $\hat{\mathbf{n}}$ pointing from medium 1 into medium 2) shows that the tangential component of $\mathbf{H}$ jumps by any free surface current density $\mathbf{K}_f$ on the boundary:
$$\hat{\mathbf{n}} \times (\mathbf{H}_2 - \mathbf{H}_1) = \mathbf{K}_f \implies H_{2\parallel} - H_{1\parallel} = K_{f,\perp}.$$
At a current-free interface ($\mathbf{K}_f = \mathbf{0}$), $\mathbf{H}_\parallel$ is continuous ($\mathbf{H}_{2\parallel} = \mathbf{H}_{1\parallel}$), so tangential $\mathbf{B}$ jumps proportionally to relative permeability:
$$B_{2\parallel} = \frac{\mu_{r2}}{\mu_{r1}} B_{1\parallel}.$$

## Refraction of magnetic field lines across permeable media

At a current-free interface ($\mathbf{K}_f = \mathbf{0}$) between linear media of permeabilities $\mu_{r1}$ and $\mu_{r2}$, let $\theta_1$ and $\theta_2$ be the angles that $\mathbf{B}_1$ and $\mathbf{B}_2$ make with the interface normal $\hat{\mathbf{n}}$. Dividing $B_{2\parallel}/B_{2\perp}$ by $B_{1\parallel}/B_{1\perp}$ yields the magnetostatic refraction law:
$$\frac{\tan\theta_2}{\tan\theta_1} = \frac{\mu_{r2}}{\mu_{r1}}.$$
Entering a high-permeability iron core ($\mu_{r2} \gg \mu_{r1}$), magnetic field lines bend sharply *away* from the normal so they run nearly parallel to the iron surface, funneling flux through the metal wall.

## Definition

Across a smooth interface $S$ separating medium 1 ($\mu_1 = \mu_0\mu_{r1}$) and medium 2 ($\mu_2 = \mu_0\mu_{r2}$) with unit normal $\hat{\mathbf{n}}$ directed from medium 1 to medium 2, the magnetostatic boundary conditions are $B_{2\perp} - B_{1\perp} = 0$ (SI unit $\text{T}$) and $\hat{\mathbf{n}}\times(\mathbf{H}_2 - \mathbf{H}_1) = \mathbf{K}_f$ (SI unit $\text{A/m}$). Here $\mathbf{K}_f$ is free surface current density (amperes per meter of perpendicular width) flowing strictly along the boundary plane.

## Derivation

1. **Normal $\mathbf{B}$:** Enclose a patch $\Delta A$ of $S$ inside a wafer-thin Gaussian pillbox of height $h \to 0$. As $h \to 0$, side-wall flux vanishes and $\oint \mathbf{B}\cdot d\mathbf{A} = 0$ reduces to $(B_{2\perp} - B_{1\perp})\Delta A = 0$, proving $B_{2\perp} = B_{1\perp}$.
2. **Tangential $\mathbf{H}$:** Place a narrow rectangular Amperian loop of width $L$ parallel to $S$ and height $h \to 0$ straddling $S$, with unit loop normal $\hat{\mathbf{t}}\times\hat{\mathbf{n}}$ where $\hat{\mathbf{t}}$ is the tangential direction along the top leg in medium 2. As $h \to 0$, vertical legs contribute nothing and the loop encloses free current $I_{f,\text{enc}} = \mathbf{K}_f \cdot (\hat{\mathbf{t}}\times\hat{\mathbf{n}}) L = (\hat{\mathbf{n}}\times\mathbf{K}_f)\cdot\hat{\mathbf{t}}\,L$. Ampere's law gives $(H_{2,t} - H_{1,t})L = (\mathbf{K}_f\times\hat{\mathbf{n}})\cdot\hat{\mathbf{t}}\,L$, which in vector form is $\hat{\mathbf{n}}\times(\mathbf{H}_2 - \mathbf{H}_1) = \mathbf{K}_f$.

## Worked example

A magnetic field in air ($\mu_{r1} = 1$) approaches a current-free flat interface with a soft ferrite block ($\mu_{r2} = 5$) with components $B_{1\perp} = 0.30\text{ T}$ and $B_{1\parallel} = 0.080\text{ T}$. Find $B_{2\perp}$, $B_{2\parallel}$ and the total magnitude $B_2$ inside the ferrite.

1. Normal component (always continuous): $B_{2\perp} = B_{1\perp} = 0.30\text{ T}$.
2. Tangential component ($\mathbf{K}_f = \mathbf{0} \implies H_{2\parallel} = H_{1\parallel}$):
$$B_{2\parallel} = \frac{\mu_{r2}}{\mu_{r1}} B_{1\parallel} = \frac{5}{1}(0.080\text{ T}) = 0.40\text{ T}.$$
3. Resultant magnitude inside the ferrite:
$$B_2 = \sqrt{B_{2\perp}^2 + B_{2\parallel}^2} = \sqrt{0.30^2 + 0.40^2} = \sqrt{0.09 + 0.16} = 0.50\text{ T}.$$
Unit check: $\mu_{r2}/\mu_{r1}$ is dimensionless, so $B_2$ retains units of $\text{T}$. Note $\tan\theta_1 = 0.08/0.30 = 4/15$ while $\tan\theta_2 = 0.40/0.30 = 4/3 = 5\tan\theta_1$.

## Limiting cases and validity

- **High-permeability shield limit ($\mu_{r2}/\mu_{r1} \to \infty$):** Exiting iron into air forces $\tan\theta_{\text{air}} = (\mu_{r1}/\mu_{r2})\tan\theta_{\text{iron}} \to 0$, so magnetic field lines emerge virtually perpendicular to a high-$\mu$ iron face, while inside a hollow mu-metal shell field lines stay guided within the wall rather than entering the cavity.
- **Full electrodynamics:** Both $B_{2\perp} = B_{1\perp}$ and $\hat{\mathbf{n}}\times(\mathbf{H}_2 - \mathbf{H}_1) = \mathbf{K}_f$ remain exact even for time-varying waves because the vanishing area of the Amperian loop encloses zero displacement-current flux.

### Common mistake

Swapping the roles of $\mathbf{B}$ and $\mathbf{H}$ at the boundary—setting $H_\perp$ continuous instead of $B_\perp$, or setting $B_\parallel$ continuous instead of $H_\parallel$—and forgetting that a sheet of free current $\mathbf{K}_f$ produces a jump perpendicular to $\mathbf{K}_f$ in the boundary plane, not parallel to it.

## Related concepts

This lesson builds on Auxiliary magnetic field H and linear media. It provides the foundation for Reflection, refraction and Fresnel equations.
