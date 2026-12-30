# Relativistic energy and four-momentum

Accelerate an electron in a particle collider and no matter how much energy you pump into it, its speed can never cross $c$: instead, its relativistic momentum and kinetic energy climb without bound as $\gamma \to \infty$. Combining energy and three-momentum into a single four-vector $p^\mu = (E/c, \mathbf{p})$ unifies mass and energy through $E = \gamma m c^2$, yields the frame-invariant energy-momentum relation $E^2 = (pc)^2 + (mc^2)^2$ and governs every high-energy decay, photon collision and pair-production threshold.

## Definition

For a particle of invariant rest mass $m \ge 0$ ($\text{kg}$ or $\text{MeV}/c^2$) moving at velocity $\mathbf{v}$ ($\|\mathbf{v}\| < c$, $\beta = v/c$, $\gamma = (1 - \beta^2)^{-1/2}$), relativistic three-momentum is $\mathbf{p} = \gamma m\mathbf{v}$ ($\text{kg}\cdot\text{m/s}$), rest energy is $E_0 = mc^2$, total relativistic energy is $E = \gamma mc^2$ and relativistic kinetic energy is $K = (\gamma - 1)mc^2$ ($\text{J}$ or $\text{MeV}$). The energy-momentum four-vector is $p^\mu = (E/c, p_x, p_y, p_z)$ with Minkowski norm squared
$$p_\mu p^\mu = \left(\frac{E}{c}\right)^2 - \|\mathbf{p}\|^2 = (mc)^2 \iff E^2 = (pc)^2 + (mc^2)^2.$$

## Relativistic momentum, total energy and kinetic energy

Unlike Newtonian mechanics where $K = \frac{1}{2}mv^2$, relativistic kinetic energy is $K = (\gamma - 1)mc^2 = E - mc^2$. Useful algebraic links connecting $\beta$, $p$ and $E$ are $pc = \beta E = \gamma\beta mc^2$ and $v = pc^2/E$. For a massless photon ($m = 0$), $\beta = 1$ and $E = pc$.

## Invariant mass of multi-particle systems

In any isolated relativistic collision or decay, total four-momentum $P^\mu = \sum_i p_i^\mu = (E_{\text{tot}}/c, \mathbf{P}_{\text{tot}})$ is strictly conserved. The invariant mass $M_{\text{inv}}$ of the system is identical in every inertial frame:
$$(M_{\text{inv}} c^2)^2 = E_{\text{tot}}^2 - (\|\mathbf{P}_{\text{tot}}\|c)^2.$$
Crucially, two massless photons moving in opposite directions with energy $E_\gamma$ each carry zero total momentum ($\mathbf{P}_{\text{tot}} = \mathbf{0}$) yet have nonzero invariant mass $M_{\text{inv}} = 2E_\gamma/c^2$!

## Relativistic decay kinematics and reaction thresholds

When a stationary parent particle of mass $M$ decays into two daughters of masses $m_1$ and $m_2$, conserving $P^\mu = p_1^\mu + p_2^\mu$ fixes daughter 1's energy purely in terms of masses:
$$E_1 = \frac{M^2 + m_1^2 - m_2^2}{2M}c^2.$$
In fixed-target collisions, equating $(P_{\text{initial}})^2$ in the lab frame to $(M_{\text{final}} c^2)^2$ in the threshold CM frame yields the exact minimum lab beam energy without ever boosting individual particles!

## Derivation

Start from $E = \gamma mc^2$ and $pc = \gamma\beta mc^2$ where $\gamma^2(1 - \beta^2) = 1$. Subtract $(pc)^2$ from $E^2$:
$$E^2 - (pc)^2 = \gamma^2(mc^2)^2(1 - \beta^2) = (mc^2)^2.$$
Because $p^\mu = m\,dx^\mu/d\tau$ is a constant rest mass $m$ times the four-velocity $u^\mu$, $p^\mu$ transforms identically to $(ct, \mathbf{r})$ under Lorentz boosts, proving $p_\mu p^\mu = (E/c)^2 - p^2 = (mc)^2$ is strictly Lorentz-invariant. For two-body decay $P^\mu = p_1^\mu + p_2^\mu$, isolate $p_2^\mu = P^\mu - p_1^\mu$ and square both sides in the parent rest frame ($P^\mu = (Mc, \mathbf{0})$): $m_2^2 c^2 = M^2 c^2 + m_1^2 c^2 - 2 M E_1/c$, solving immediately for $E_1 = (M^2 + m_1^2 - m_2^2)c^2/(2M)$.

## Worked example

A particle with rest energy $mc^2 = 12\text{ MeV}$ moves at $\beta = 3/5$ ($v = 0.6c$). Find its Lorentz factor $\gamma$, total energy $E$, kinetic energy $K$ and momentum $pc$ (all in $\text{MeV}$). Then find the invariant mass $M_{\text{inv}} c^2$ of two identical particles each of rest energy $3\text{ MeV}$ colliding head-on with total energy $E = 5\text{ MeV}$ each.

For the single particle, $\gamma = 1/\sqrt{1 - (3/5)^2} = 5/4 = 1.25$. Total energy is $E = \gamma mc^2 = (5/4)(12) = 15\text{ MeV}$, kinetic energy is $K = E - mc^2 = 15 - 12 = 3\text{ MeV}$ and momentum is $pc = \beta E = (3/5)(15) = 9\text{ MeV}$ (check: $\sqrt{12^2 + 9^2} = \sqrt{144 + 81} = 15\text{ MeV}$!). For the head-on pair, total momentum cancels ($\mathbf{P}_{\text{tot}} = \mathbf{0}$) and total energy is $E_{\text{tot}} = 5 + 5 = 10\text{ MeV}$, so $M_{\text{inv}} c^2 = \sqrt{10^2 - 0^2} = 10\text{ MeV}$—strictly greater than the sum of rest energies $3 + 3 = 6\text{ MeV}$!

## Limiting cases and validity

For $\beta \ll 1$, expanding $\gamma = 1 + \frac{1}{2}\beta^2 + \frac{3}{8}\beta^4 + \dots$ gives $K = (\gamma - 1)mc^2 \approx \frac{1}{2}mv^2$ and $p = \gamma mv \approx mv$, smoothly recovering Newtonian mechanics. For $m = 0$ (photons), $E = pc$ and no rest frame exists. Four-momentum conservation holds exactly in special relativity for all particle interactions and breaks down globally only in curved expanding spacetime where no global timelike Killing symmetry exists.

### Common mistake

Students frequently assume the invariant mass of a composite system equals the sum of the individual rest masses ($M_{\text{inv}} = m_1 + m_2$). Mass is NOT additive in special relativity: internal kinetic energy increases invariant mass (as in the $10\text{ MeV}$ pair above), while binding energy lowers it (nuclear mass defect).

## Related concepts

This lesson builds on Special relativity and Lorentz transformations and Linear momentum and impulse. It prepares Relativistic electromagnetic field tensor and Compton scattering and photon momentum.
