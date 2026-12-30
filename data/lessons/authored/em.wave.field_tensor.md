# Relativistic electromagnetic field tensor

Electric and magnetic fields are not separate, independent entities: what one inertial observer measures as a purely static electric field around a point charge, a moving observer measures as *both* an electric field and a magnetic field from the moving current! Special relativity unifies the six components of $\mathbf{E}$ and $\mathbf{B}$ into a single $4 \times 4$ antisymmetric rank-2 tensor $F^{\mu\nu}$, the **electromagnetic field tensor** (Faraday tensor). Just as Lorentz transformations mix space and time coordinates, transforming $F^{\mu\nu}$ between inertial frames mixes electric and magnetic components perpendicular to the boost velocity while leaving longitudinal components strictly unchanged.

## Antisymmetric Faraday tensor components from E and B

Using the spacetime metric $\eta_{\mu\nu} = \operatorname{diag}(-1, +1, +1, +1)$ and four-potential $A^\mu = (V/c, \mathbf{A})$, the contravariant field tensor $F^{\mu\nu} = \partial^\mu A^\nu - \partial^\nu A^\mu$ is antisymmetric ($F^{\mu\nu} = -F^{\nu\mu}$, all diagonal entries zero):
$$F^{\mu\nu} = \begin{pmatrix} 0 & E_x/c & E_y/c & E_z/c \\ -E_x/c & 0 & B_z & -B_y \\ -E_y/c & -B_z & 0 & B_x \\ -E_z/c & B_y & -B_x & 0 \end{pmatrix}$$
(with $+,-,-,-$ metric signature, signs of the top row/left column flip to $F^{0i} = -E_i/c$; always state the signature convention explicitly!). Because a $4 \times 4$ antisymmetric matrix has $4(4-1)/2 = 6$ independent entries, it packs $(E_x, E_y, E_z, B_x, B_y, B_z)$ with zero redundancy.

## Lorentz transformation of transverse electric and magnetic fields

Under a Lorentz boost along the $+x$-axis at speed $v = \beta c$ with Lorentz factor $\gamma = 1/\sqrt{1 - \beta^2}$, the components of $\mathbf{E}$ and $\mathbf{B}$ perpendicular to the boost velocity mix linearly:
$$E_y' = \gamma(E_y - v B_z), \qquad E_z' = \gamma(E_z + v B_y),$$
$$B_y' = \gamma\left(B_y + \frac{v}{c^2} E_z\right), \qquad B_z' = \gamma\left(B_z - \frac{v}{c^2} E_y\right).$$
Notice that moving through a pure magnetic field ($E_y = 0, B_z \neq 0$) generates a real electric field $E_y' = -\gamma v B_z$ in the moving frame!

## Invariant longitudinal fields along the boost axis

Field components parallel to the relative boost velocity $\mathbf{v} = v\hat{\mathbf{x}}$ are completely unaffected by the Lorentz transformation:
$$E_x' = E_x, \qquad B_x' = B_x.$$
More compactly in vector form for an arbitrary boost velocity $\mathbf{v}$: $\mathbf{E}'_\parallel = \mathbf{E}_\parallel$, $\mathbf{B}'_\parallel = \mathbf{B}_\parallel$, $\mathbf{E}'_\perp = \gamma(\mathbf{E}_\perp + \mathbf{v}\times\mathbf{B})$ and $\mathbf{B}'_\perp = \gamma(\mathbf{B}_\perp - \frac{1}{c^2}\mathbf{v}\times\mathbf{E})$.

## Definition

In SI units, every entry of the Faraday tensor $F^{\mu\nu}$ shares the exact same unit: tesla ($\text{T} = \text{V}\cdot\text{s/m}^2$, dimension $\text{M}\cdot\text{T}^{-2}\cdot\text{I}^{-1}$), since $E/c$ has units $(\text{V/m})/(\text{m/s}) = \text{T}$. The four-position is $x^\mu = (ct, x, y, z)$, the dimensionless speed ratio is $\beta = v/c \in (-1, 1)$ and the Lorentz factor is $\gamma = (1 - \beta^2)^{-1/2} \ge 1$. Under Lorentz matrix $\Lambda^\mu{}_\alpha$, the tensor transforms as $F'^{\mu\nu} = \Lambda^\mu{}_\alpha \Lambda^\nu{}_\beta F^{\alpha\beta}$.

## Derivation

Start from the four-potential $A^\mu = (V/c, A_x, A_y, A_z)$ and metric $\eta_{\mu\nu} = \operatorname{diag}(-1, +1, +1, +1)$, so $\partial^\mu = (-\frac{1}{c}\partial_t, \partial_x, \partial_y, \partial_z)$. Computing $F^{0i} = \partial^0 A^i - \partial^i A^0 = -\frac{1}{c}\partial_t A_i - \frac{1}{c}\partial_i V = \frac{1}{c}(-\nabla V - \partial_t\mathbf{A})_i = E_i/c$ together with $F^{12} = \partial_x A_y - \partial_y A_x = B_z$ builds the complete tensor. Now apply a standard boost along $+x$ with matrix entries $\Lambda^0{}_0 = \Lambda^1{}_1 = \gamma$, $\Lambda^0{}_1 = \Lambda^1{}_0 = -\gamma\beta$ and $\Lambda^2{}_2 = \Lambda^3{}_3 = 1$:
- $F'^{01} = \Lambda^0{}_\alpha \Lambda^1{}_\beta F^{\alpha\beta} = (\gamma^2 - \gamma^2\beta^2) F^{01} = F^{01} \implies E_x' = E_x$.
- $F'^{02} = \Lambda^0{}_0 \Lambda^2{}_2 F^{02} + \Lambda^0{}_1 \Lambda^2{}_2 F^{12} = \gamma(E_y/c) - \gamma\beta B_z \implies E_y' = \gamma(E_y - v B_z)$.
- $F'^{12} = \Lambda^1{}_0 \Lambda^2{}_2 F^{02} + \Lambda^1{}_1 \Lambda^2{}_2 F^{12} = -\gamma\beta(E_y/c) + \gamma B_z \implies B_z' = \gamma(B_z - (v/c^2)E_y)$.

## Worked example

In laboratory frame $S$, a uniform electromagnetic field has $\mathbf{E} = (30\hat{\mathbf{x}} + 60\hat{\mathbf{y}})\text{ kV/m}$ and $\mathbf{B} = (0.20\hat{\mathbf{x}} + 0.50\hat{\mathbf{z}})\text{ mT}$. Frame $S'$ moves along $+x$ at speed $v = 0.60 c$ ($\beta = 0.60$, $\gamma = 1/\sqrt{1 - 0.36} = 1.25$, $c = 3.00 \times 10^8\text{ m/s}$). Find $E_x'$, $E_y'$ and $B_z'$ in frame $S'$.

1. Longitudinal component is unchanged: $E_x' = E_x = 30\text{ kV/m}$.
2. Compute $v B_z = (0.60 \times 3.00 \times 10^8\text{ m/s})(0.50 \times 10^{-3}\text{ T}) = 9.0 \times 10^4\text{ V/m} = 90\text{ kV/m}$. Then
$$E_y' = \gamma(E_y - v B_z) = 1.25(60 - 90)\text{ kV/m} = -37.5\text{ kV/m}.$$
3. Compute $(v/c^2)E_y = (\beta/c)E_y = (0.60 / (3.00 \times 10^8))(6.0 \times 10^4) = 1.20 \times 10^{-4}\text{ T} = 0.12\text{ mT}$. Then
$$B_z' = \gamma\left(B_z - \frac{v}{c^2}E_y\right) = 1.25(0.50 - 0.12)\text{ mT} = 0.475\text{ mT}.$$
Unit check: $(\text{m/s})\cdot\text{T} = \text{V/m}$, and $(\text{m/s})/(\text{m/s})^2 \cdot (\text{V/m}) = \text{T}$.

## Limiting cases and validity

- **Low-speed Galilean limit ($v \ll c$, $\gamma \approx 1$):** $E_y' \approx E_y - v B_z$ reproduces non-relativistic motional EMF $\mathbf{E}' \approx \mathbf{E} + \mathbf{v}\times\mathbf{B}$, whereas the magnetic correction $(v/c^2)E_y$ is suppressed by $1/c^2$ (the reason magnetism appears tiny until currents or high speeds are reached).
- **Inertial-frame scope:** The flat-spacetime transformation $F' = \Lambda F \Lambda^T$ holds globally between inertial frames in special relativity; accelerating or curved-spacetime frames require covariant derivatives in general relativity.

### Common mistake

Applying the Lorentz factor $\gamma$ to the longitudinal components $E_x$ and $B_x$ (components parallel to the boost velocity never change!), or flipping the sign of $\mathbf{v}\times\mathbf{B}$ between a boost of frame $S'$ along $+\mathbf{v}$ versus a particle moving at $+\mathbf{v}$.

## Related concepts

This lesson builds on Electrodynamic potentials and Lorenz gauge and Relativistic energy and four-momentum. It provides the foundation for Covariant Maxwell equations and field invariants and Principal bundles, gauge potentials and covariant derivatives.
