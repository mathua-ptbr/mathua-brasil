# Elastic strain energy and Betti reciprocity

Work done by external loads on a linear elastic body is stored reversibly as elastic strain energy. The strain energy density is quadratic in stress or strain, so it is always nonnegative for a stable material. Clapeyron's theorem and Castigliano's theorem connect stored energy to generalized forces and displacements. Betti's reciprocity theorem shows that the work done by one load system through the displacements of another equals the work done in the reverse order when the body is linear elastic.

## Strain energy density in uniaxial stress

For a linear elastic material under uniaxial stress, the strain energy per unit volume is
$$u = \frac{1}{2}\sigma\varepsilon = \frac{\sigma^2}{2E} = \frac{1}{2}E\varepsilon^2.$$
With $\sigma = 200\text{ MPa}$ and $E = 200\text{ GPa}$, $u = (200\times10^6)^2/[2(200\times10^9)] = 1.00\times10^5\text{ J/m}^3 = 100\text{ kJ/m}^3$. The factor of one half comes from averaging stress over the linear loading path from zero to the final value. Since $\sigma^2 \ge 0$ and $E>0$, the stored energy is nonnegative, and it vanishes only when stress is zero.

## Axial strain energy and Castigliano's theorem

For a uniform axial bar of length $L$, cross-sectional area $A$ and Young's modulus $E$ under tensile force $P$, the total strain energy is
$$U = \frac{P^2 L}{2EA}.$$
With $P = 50\text{ kN}$, $L = 2.0\text{ m}$, $E = 200\text{ GPa}$ and $A = 10\text{ cm}^2 = 1.00\times10^{-3}\text{ m}^2$, $EA = 2.00\times10^8\text{ N}$ and $U = (50\times10^3)^2(2.0)/[2(2.00\times10^8)] = 12.5\text{ J}$. Castigliano's second theorem states that the displacement in the direction of a load equals $\partial U/\partial P$; differentiating gives $\delta = PL/(EA)$, the usual axial extension.

## Maxwell-Betti reciprocity and cross flexibility

Maxwell-Betti reciprocity states that for a linear elastic body, the work of load system 1 through displacements caused by system 2 equals the work of system 2 through displacements caused by system 1. For a cantilever of length $L$ loaded at its tip by $P$, the deflection at distance $a$ from the fixed support is
$$\delta(a) = \frac{Pa^2(3L-a)}{6EI}.$$
This equals the tip deflection produced when the same load is applied at $a$, a direct reciprocity check. With $P = 100\text{ N}$, $L = 1.0\text{ m}$, $a = 0.5\text{ m}$, $E = 200\text{ GPa}$ and $I = 100\text{ cm}^4 = 1.00\times10^{-6}\text{ m}^4$, $\delta = 0.052\text{ mm}$. Reciprocity lets one flexibility coefficient give two load cases without solving the beam twice.

## Definitions and governing equations

For a linear elastic solid the strain energy density is $W = \frac{1}{2}\sigma_{ij}\varepsilon_{ij} = \frac{1}{2}\lambda(\varepsilon_{kk})^2 + \mu\varepsilon_{ij}\varepsilon_{ij}$. Positive definiteness requires $\lambda + 2\mu/3 > 0$ and $\mu > 0$, so $W \ge 0$ with equality only for zero strain. Integrating over the body gives total stored energy $U = \int_V W\,dV$. If external loads are applied proportionally from zero to final values on a linear structure, the work done equals $\frac{1}{2}\sum P_i\delta_i = U$. Castigliano's theorem follows from differentiating the complementary energy; for a linear elastic body it states $\delta_i = \partial U/\partial P_i$. For a uniform axial bar, $\sigma = P/A$ is constant and volume is $AL$, so $U = (\sigma^2/(2E))AL = P^2L/(2EA)$. Betti's theorem follows from symmetry of the elastic stiffness operator: the mutual work $\int_V \sigma^{(1)}_{ij}\varepsilon^{(2)}_{ij}\,dV$ equals $\int_V \sigma^{(2)}_{ij}\varepsilon^{(1)}_{ij}\,dV$ by equality of mixed contractions and Hooke's law symmetry. Thus a flexibility matrix $C_{ij}$ with $\delta_i = C_{ij}P_j$ is symmetric, $C_{12} = C_{21}$. For a cantilever, the deflection at $a$ due to a tip load $P$ is $P a^2(3L-a)/(6EI)$; the tip deflection due to a load $P$ applied at $a$ is the same by reciprocity.

## Derivation

For a uniform bar, $U = \int_V (\sigma^2/(2E))dV$. With constant axial force $P$, $\sigma = P/A$, so $U = (P^2/(2EA^2))(AL) = P^2L/(2EA)$. Differentiating with respect to $P$ gives $\partial U/\partial P = PL/(EA) = \delta$, matching direct integration of strain $\varepsilon = P/(EA)$. For a cantilever loaded at the tip, integrating the bending moment energy $U = \int_0^L M(x)^2/(2EI)\,dx$ with $M(x) = -P(L-x)$ gives $U = P^2L^3/(6EI)$, and $\partial U/\partial P = PL^3/(3EI)$ reproduces tip deflection. To find interior deflection at $a$ from a tip load, apply a dummy load $Q$ at $a$; the cross term in energy between $P$ and $Q$ is linear in $Q$ and its derivative at $Q=0$ gives $Pa^2(3L-a)/(6EI)$. Symmetry of that cross coefficient is exactly Betti reciprocity: the deflection at $a$ due to $P$ at the tip equals the tip deflection due to $P$ at $a$.

## Worked example

A steel bar has $P = 50\text{ kN}$, $L = 2\text{ m}$, $E = 200\text{ GPa}$ and $A = 10\text{ cm}^2$. Find its strain energy and extension. Also find the uniaxial strain energy density at $200\text{ MPa}$ and the interior deflection of a cantilever of length $1\text{ m}$, $E = 200\text{ GPa}$, $I = 100\text{ cm}^4$ at $a = 0.5\text{ m}$.
1. Axial energy: $U = P^2L/(2EA) = (50\times10^3)^2(2.0)/(2(200\times10^9)(1.0\times10^{-3})) = 12.5\text{ J}$.
2. Axial extension: $\delta = \partial U/\partial P = PL/(EA) = 50\times10^3(2.0)/(2.0\times10^8) = 0.500\text{ mm}$.
3. Energy density: $u = \sigma^2/(2E) = (200\times10^6)^2/(2\times200\times10^9) = 100\text{ kJ/m}^3$.
4. Cross deflection: $\delta = 100(0.5)^2(3(1.0)-0.5)/(6(200\times10^9)(1.0\times10^{-6})) = 0.052\text{ mm}$.

## Counterexample

A student assumes a structure with nonlinear load-deflection relation $P = k\delta^n$ with $n \ne 1$ still obeys $\partial U/\partial P = \delta$ with $U = \frac{1}{2}P\delta$. For a nonlinear elastic spring the complementary energy and strain energy differ, and the one-half factor applies only to linear response. Betti reciprocity also fails for a nonlinear or elasto-plastic body that unloads along a different path: applying load 1 then 2 leaves residual deformation, and the mutual work relation no longer holds because the stiffness operator depends on load history.

## Common mistake

Using $U = P^2L/(EA)$ without the factor of one half doubles the strain energy. Confusing force in kilonewtons with newtons and area in square centimeters with square meters causes factors of $10^6$ and $10^{-4}$ errors. In Betti reciprocity, applying two load systems simultaneously and then claiming the total work equals the sum of individual works ignores the cross term; the cross term is exactly what symmetry of the flexibility matrix controls.

## Related concepts

This lesson builds on Isotropic linear elasticity and Hooke's law and Work and kinetic energy. It provides the foundation for structural energy methods, finite element stiffness matrices and fracture energy release rates.
