# Internal forces and many-particle dynamics

When a firework shell explodes mid-flight, dozens of burning fragments scatter violently in all directions, driven by fierce chemical forces inside the casing. Yet if you track the mass-weighted average position of all fragments (ignoring air resistance), that center of mass continues smoothly along the exact original parabola as if no explosion had occurred. Newton's third law guarantees that every pairwise internal force cancels identically when summed over the system, so only net external forces can accelerate the center of mass.

## Definition

Consider a system of $N$ particles with masses $m_i > 0$ ($\text{kg}$), total mass $M = \sum_{i=1}^N m_i$, positions $\mathbf{r}_i$ ($\text{m}$) and velocities $\mathbf{v}_i$ ($\text{m/s}$). On particle $i$, the total force splits into an external force $\mathbf{F}_i^{\text{ext}}$ from agents outside the system plus internal forces $\sum_{j \neq i} \mathbf{F}_{ji}$ from the other particles inside the system (all in newtons $\text{N}$). The total linear momentum is $\mathbf{P} = \sum_{i=1}^N m_i \mathbf{v}_i = M\mathbf{V}_{\text{cm}}$ ($\text{kg}\cdot\text{m/s}$) and the center-of-mass acceleration is $\mathbf{A}_{\text{cm}} = d^2\mathbf{R}_{\text{cm}}/dt^2$ ($\text{m/s}^2$).

## Center-of-mass equation of motion

Summing Newton's second law across all $N$ particles eliminates every internal force pair and yields
$$\mathbf{F}_{\text{ext}} = \sum_{i=1}^{N} \mathbf{F}_i^{\text{ext}} = M\mathbf{A}_{\text{cm}} = \frac{d\mathbf{P}}{dt}.$$
No matter how complex the internal springs, collisions or explosions are, the center of mass moves exactly as a single particle of mass $M$ acted upon by $\mathbf{F}_{\text{ext}}$.

## Fragmentation and midpoint trajectory tracking

If a projectile of mass $M$ breaks in midair solely under internal explosive forces into two pieces $m_1$ and $m_2$, the center of mass still lands at the unexploded range $R_{\text{cm}}$. Knowing where $m_1$ lands at $x_1$ immediately fixes where $m_2$ must land:
$$m_1 x_1 + m_2 x_2 = (m_1 + m_2)R_{\text{cm}} \implies x_2 = \frac{(m_1 + m_2)R_{\text{cm}} - m_1 x_1}{m_2}.$$

## Koenig's kinetic energy decomposition

Decomposing each particle's velocity relative to the center of mass as $\mathbf{v}_i = \mathbf{V}_{\text{cm}} + \mathbf{u}_i$ (where $\sum m_i \mathbf{u}_i = \mathbf{0}$) separates total kinetic energy cleanly into bulk translational energy plus internal relative kinetic energy:
$$K_{\text{tot}} = \frac{1}{2}M V_{\text{cm}}^2 + \frac{1}{2}\sum_{i=1}^{N} m_i u_i^2 = K_{\text{cm}} + K_{\text{rel}}.$$
Internal forces cannot alter $K_{\text{cm}}$, although they can convert stored chemical or spring energy into $K_{\text{rel}}$ (explosions) or dissipate $K_{\text{rel}}$ into heat (inelastic collisions).

## Derivation

Write Newton's second law for particle $i$: $m_i\ddot{\mathbf{r}}_i = \mathbf{F}_i^{\text{ext}} + \sum_{j \neq i}\mathbf{F}_{ji}$. Sum over $i = 1, \dots, N$:
$$\sum_{i=1}^{N} m_i \ddot{\mathbf{r}}_i = \sum_{i=1}^{N} \mathbf{F}_i^{\text{ext}} + \sum_{i=1}^{N}\sum_{j \neq i} \mathbf{F}_{ji}.$$
Group each unordered pair $\{i, j\}$ in the double sum as $(\mathbf{F}_{ji} + \mathbf{F}_{ij})$. By Newton's third law, $\mathbf{F}_{ji} + \mathbf{F}_{ij} = \mathbf{0}$ for every pair, so the entire internal double sum vanishes identically. Because $\sum m_i \ddot{\mathbf{r}}_i = M\ddot{\mathbf{R}}_{\text{cm}}$, we obtain $\mathbf{F}_{\text{ext}} = M\mathbf{A}_{\text{cm}}$. For kinetic energy, expanding $\frac{1}{2}\sum m_i\|\mathbf{V}_{\text{cm}} + \mathbf{u}_i\|^2$ gives $\frac{1}{2}M V_{\text{cm}}^2 + \mathbf{V}_{\text{cm}}\cdot(\sum m_i \mathbf{u}_i) + \frac{1}{2}\sum m_i u_i^2$ and the cross term vanishes because $\sum m_i \mathbf{u}_i = \mathbf{0}$.

## Worked example

A test shell of mass $M = 10\text{ kg}$ is launched over level ground on a trajectory whose intact landing point would be $R_{\text{cm}} = 120\text{ m}$. At the apex, an internal charge splits the shell into a $m_1 = 4\text{ kg}$ piece that drops straight down and lands at $x_1 = 60\text{ m}$ and a $m_2 = 6\text{ kg}$ piece. Find the landing position $x_2$ of the second piece.

Gravity is the only external force before impact, so the center of mass still reaches $X_{\text{cm}} = 120\text{ m}$ at the moment both fragments hit the ground (they were launched horizontally from the same apex height, so both have the same fall time). Apply the center-of-mass identity:
$$4(60) + 6 x_2 = 10(120) \implies 240 + 6 x_2 = 1200 \implies 6 x_2 = 960 \implies x_2 = 160\text{ m}.$$
Dimensional check: $(\text{kg}\cdot\text{m})/\text{kg} = \text{m}$.

## Limiting cases and validity

When $\mathbf{F}_{\text{ext}} = \mathbf{0}$, $\mathbf{A}_{\text{cm}} = \mathbf{0}$ and total momentum $\mathbf{P}$ is conserved. For a single particle ($N = 1$), $\mathbf{u}_1 = \mathbf{0}$, $K_{\text{rel}} = 0$ and the system equations collapse to $\mathbf{F} = m\mathbf{a}$. In the shell fragmentation example, the simple landing relation $m_1 x_1 + m_2 x_2 = M R_{\text{cm}}$ holds only while both fragments remain airborne under the same external gravity; once one fragment hits the ground, an external normal impulse from Earth acts on it and shifts $\mathbf{A}_{\text{cm}}$.

### Common mistake

Students often claim that internal forces cannot change the kinetic energy of a system. Internal forces cannot change total momentum $\mathbf{P}$ or $K_{\text{cm}}$, yet an internal explosion or released spring readily increases $K_{\text{rel}}$ (and thus $K_{\text{tot}}$) while keeping $\mathbf{P}$ strictly fixed.

## Related concepts

This lesson builds on Center of mass of particle systems. It directly supports Linear momentum and impulse and Static equilibrium of rigid assemblies.
