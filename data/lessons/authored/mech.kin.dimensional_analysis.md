# Dimensional analysis and physical scaling

Every valid equation in physics must match in physical dimensions on both sides: you can never add a mass to a length or equate an energy to a force. Beyond catching algebraic slips, dimensional homogeneity is a remarkably powerful predictive engine. By equating exponents of mass, length and time, you can deduce how a pendulum period scales with gravity, how drag force scales with fluid speed or how orbital period scales with orbital radius—often up to a single dimensionless constant—before solving a single differential equation.

## Definition

In classical mechanics, every physical quantity $Q$ carries a dimension $[Q] = M^\alpha L^\beta T^\gamma$ expressed in three base dimensions: mass $M$ (SI unit $\text{kg}$), length $L$ ($\text{m}$) and time $T$ ($\text{s}$). Key derived dimensions are velocity $[v] = LT^{-1}$, acceleration $[a] = LT^{-2}$, force $[F] = MLT^{-2}$ ($\text{N}$), energy or work $[E] = ML^2T^{-2}$ ($\text{J}$), power $[P] = ML^2T^{-3}$ ($\text{W}$) and angular momentum $[L_{\text{ang}}] = ML^2T^{-1}$. A quantity with $\alpha = \beta = \gamma = 0$ is dimensionless (pure number).

## Dimensional homogeneity and exponent matching

To test a candidate formula or deduce a power law $Q = C\,A^p B^q D^r$ (where $C$ is a dimensionless constant), substitute the base dimensions $[A], [B], [D]$ and match the exponents of $M$, $L$ and $T$ independently. This yields a $3 \times 3$ linear system for $(p, q, r)$. Furthermore, arguments of transcendental functions such as $\sin(\cdot)$, $\exp(\cdot)$ and $\ln(\cdot)$ must always be strictly dimensionless.

## Power-law scaling ratios

Once dimensional analysis fixes the exponents $Q \propto A^p B^q D^r$, the unknown dimensionless prefactor $C$ cancels completely in any ratio between two physically similar systems:
$$\frac{Q_2}{Q_1} = \left(\frac{A_2}{A_1}\right)^p \left(\frac{B_2}{B_1}\right)^q \left(\frac{D_2}{D_1}\right)^r.$$
This scaling law lets engineers predict full-scale behavior from wind-tunnel models and lets astronomers compare planets without knowing $C$.

## Buckingham Pi groups in mechanics

If a mechanical problem involves $n$ physical variables built from $k$ independent base dimensions (typically $k = 3$ for $M, L, T$), the Buckingham Pi theorem states that the relationship collapses to $n - k$ independent dimensionless groups $\Pi_1, \dots, \Pi_{n-k}$. For example, a pendulum with period $\tau$, length $\ell$, mass $m$ and gravity $g$ has $n = 4$ variables and $k = 3$ base dimensions, leaving $n - k = 1$ dimensionless group $\Pi_1 = \tau\sqrt{g/\ell}$, which forces $\tau = C\sqrt{\ell/g}$ independent of $m$.

## Derivation

Suppose a physical law connects a target quantity $Q$ to parameters $A_1, \dots, A_m$ with $[Q] = M^{q_M}L^{q_L}T^{q_T}$ and $[A_i] = M^{a_{Mi}}L^{a_{Li}}T^{a_{Ti}}$. Under a rescaling of base units $M \to \lambda_M M$, $L \to \lambda_L L$ and $T \to \lambda_T T$, physical invariance requires $Q(\lambda A) = \lambda_M^{q_M}\lambda_L^{q_L}\lambda_T^{q_T} Q(A)$. For a monomial relation $Q = C\prod_i A_i^{p_i}$, matching powers of $\lambda_M, \lambda_L, \lambda_T$ yields the linear system $\sum_i a_{Mi} p_i = q_M$, $\sum_i a_{Li} p_i = q_L$ and $\sum_i a_{Ti} p_i = q_T$. When the dimension matrix has rank $k = 3$, the solution for three independent base parameters is unique.

## Worked example

Consider a simple pendulum whose period $\tau$ depends on string length $\ell$, bob mass $m$ and gravitational acceleration $g$: $\tau = C\,\ell^p m^q g^r$. Determine the exponents $(p, q, r)$ and find the new period if an initial pendulum of period $\tau_1 = 2\text{ s}$ has its length multiplied by 9 on the same planet.

Write base dimensions: $[\tau] = T^1$, $[\ell] = L$, $[m] = M$ and $[g] = LT^{-2}$. Equating dimensions gives
$$M^0 L^0 T^1 = L^p M^q (LT^{-2})^r = M^q L^{p+r} T^{-2r}.$$
Match exponents: $q = 0$, $-2r = 1 \implies r = -1/2$ and $p + r = 0 \implies p = 1/2$. Thus $\tau = C\sqrt{\ell/g}$. Scaling $\ell_2 = 9\ell_1$ at constant $g$ gives
$$\tau_2 = \tau_1 \sqrt{\frac{\ell_2}{\ell_1}} = (2\text{ s})\sqrt{9} = 6\text{ s}.$$
Dimensional check: $\sqrt{L/(LT^{-2})} = \sqrt{T^2} = T = \text{s}$.

## Limiting cases and validity

When an exponent equals zero ($q = 0$ above), dimensional analysis proves the variable cannot enter the power law at all unless another variable shares its base dimension. Dimensional analysis cannot determine pure numerical constants like $2\pi$ or $1/2$, nor can it pick between two competing dimensionless combinations (such as $v^2/(g\ell)$ and $\theta_0$ for a large-angle pendulum) without additional physical equations or experiment.

### Common mistake

Students sometimes treat radians as a fundamental dimension alongside $L$ and $T$, or forget that dimensionless factors like $1/2$ and $2\pi$ cannot be recovered from dimensions alone. In SI, angles are ratios of arc length to radius ($L/L = 1$), so angular velocity has dimension $T^{-1}$.

## Related concepts

This lesson builds on Acceleration and constant-acceleration kinematics and Solving systems with matrices. It underpins Dimensional analysis and Buckingham Pi theorem, Continuum hypothesis and Knudsen number and Ideal gas equation of state.
