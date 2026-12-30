# Ampere's circuital law and magnetostatic curl

Evaluating Biot-Savart integrals directly becomes cumbersome for thick wires, solenoids and toroids, just as integrating Coulomb's law over volumes is tedious without Gauss's law. Ampere's circuital law provides the magnetostatic counterpart: the circulation of the magnetic field around any closed Amperian loop depends exclusively on the net steady electric current piercing the surface bounded by that loop. While Ampere's law holds universally for all steady currents ($\nabla\cdot\mathbf{J} = 0$), it unlocks instant algebraic solutions for $\mathbf{B}$ whenever cylindrical, planar or toroidal symmetry aligns $\mathbf{B}$ along the loop with constant magnitude.

## Enclosed current and Amperian line integral

For any closed oriented loop $C$ bounding an open surface $S$, Ampere's circuital law in magnetostatics states
$$\oint_C \mathbf{B} \cdot d\mathbf{l} = \mu_0 I_{\text{enc}},$$
where $I_{\text{enc}} = \int_S \mathbf{J}\cdot d\mathbf{A}$ is the algebraic sum of currents piercing $S$. By the right-hand rule, curl your right-hand fingers in the traversal direction of $C$: currents crossing $S$ in the thumb direction are positive; currents crossing oppositely are negative.

## Magnetic field inside a uniform current-carrying wire

Consider an infinitely long cylindrical conductor of radius $R$ carrying steady current $I$ uniformly across its cross section ($J = I/(\pi R^2)$). Choosing a concentric circular Amperian loop of radius $r < R$ encloses current $I_{\text{enc}} = I(r^2/R^2)$, giving
$$B(r)(2\pi r) = \mu_0 I \frac{r^2}{R^2} \implies B(r) = \frac{\mu_0 I r}{2\pi R^2} \qquad (r \le R).$$
Inside the wire, $B$ rises linearly from 0 at the axis to its peak $\mu_0 I/(2\pi R)$ at the surface $r = R$, then falls as $1/r$ outside.

## Magnetic field inside an ideal solenoid and toroid

- **Long ideal solenoid** with $n = N/L$ turns per unit length carrying current $I$: applying a rectangular Amperian loop straddling one wall with negligible exterior field gives a uniform interior axial field
$$B_{\text{sol}} = \mu_0 n I.$$
- **Toroidal coil** with $N$ total turns carrying current $I$: a concentric circular Amperian loop of radius $r$ inside the core encloses $N I$ and yields
$$B_{\text{tor}}(r) = \frac{\mu_0 N I}{2\pi r},$$
while $B = 0$ both inside the inner hole and outside the outer wall.

## Definition

Ampere's law in integral form is $\oint_C \mathbf{B}\cdot d\mathbf{l} = \mu_0 I_{\text{enc}}$ and in differential form is $\nabla \times \mathbf{B} = \mu_0 \mathbf{J}$ (magnetostatics). Magnetic circulation $\oint \mathbf{B}\cdot d\mathbf{l}$ has SI unit $\text{T}\cdot\text{m}$ (dimension $\text{M}\cdot\text{L}\cdot\text{T}^{-2}\cdot\text{I}^{-1}$), matching $\mu_0 I$. Turn density $n = N/L$ has SI unit $\text{m}^{-1}$. Orientation pairs loop traversal $d\mathbf{l}$ with surface normal $d\mathbf{A}$ through the right-hand rule.

## Derivation

Taking the curl of the Biot-Savart law for a localized steady volume current $\mathbf{J}(\mathbf{r}')$ satisfying $\nabla'\cdot\mathbf{J} = 0$ and applying the identity $\nabla^2(1/\mathcal{R}) = -4\pi\delta^{(3)}(\boldsymbol{\mathcal{R}})$ yields the differential magnetostatic law
$$\nabla \times \mathbf{B}(\mathbf{r}) = \mu_0 \mathbf{J}(\mathbf{r}).$$
Integrating both sides over any smooth open surface $S$ bounded by closed loop $C = \partial S$ and applying Stokes' theorem $\int_S (\nabla\times\mathbf{B})\cdot d\mathbf{A} = \oint_C \mathbf{B}\cdot d\mathbf{l}$ directly gives
$$\oint_C \mathbf{B} \cdot d\mathbf{l} = \mu_0 \int_S \mathbf{J} \cdot d\mathbf{A} = \mu_0 I_{\text{enc}}.$$
Notice that $\nabla\cdot(\nabla\times\mathbf{B}) \equiv 0$ demands $\nabla\cdot\mathbf{J} = 0$, proving why steady currents are required for the magnetostatic form.

## Worked example

A long cylindrical copper busbar of radius $R = 2.0\text{ cm} = 0.020\text{ m}$ carries uniform steady current $I = 80\text{ A}$. Find the magnetic field magnitude at interior radius $r = 1.5\text{ cm} = 0.015\text{ m}$ and verify continuity at $r = R$.

1. Fraction of cross-sectional area enclosed inside $r = 0.015\text{ m}$: $(r/R)^2 = (0.015/0.020)^2 = (3/4)^2 = 9/16$, so $I_{\text{enc}} = 80(9/16) = 45\text{ A}$.
2. Apply Ampere's law on the concentric circle of circumference $2\pi r$:
$$B(0.015) = \frac{\mu_0 I_{\text{enc}}}{2\pi r} = \frac{(4\pi \times 10^{-7}\text{ T}\cdot\text{m/A})(45\text{ A})}{2\pi(0.015\text{ m})} = \frac{2 \times 10^{-7} \times 45}{0.015} = 6.0 \times 10^{-4}\text{ T} = 0.60\text{ mT}.$$
3. Surface check at $r = 0.020\text{ m}$: both interior and exterior formulas give $(2 \times 10^{-7})(80)/0.020 = 0.80\text{ mT}$.
Unit check: $(\text{T}\cdot\text{m/A})\cdot\text{A}/\text{m} = \text{T}$.

## Limiting cases and validity

- **Infinite-solenoid limit ($L \gg R_{\text{sol}}$):** Only when solenoid length greatly exceeds its radius is the exterior field negligible; at the open ends of a long solenoid, symmetry cuts the axial field exactly in half to $\frac{1}{2}\mu_0 n I$.
- **Non-steady charging currents ($\partial\mathbf{E}/\partial t \neq \mathbf{0}$):** Between charging capacitor plates, $\nabla\cdot\mathbf{J} \neq 0$ breaks $\nabla\times\mathbf{B} = \mu_0\mathbf{J}$ until Maxwell's displacement current $\mu_0\varepsilon_0\,\partial\mathbf{E}/\partial t$ is added.

### Common mistake

Using the full current $I$ instead of the enclosed fraction $I(r^2/R^2)$ inside a thick wire, or confusing total turn count $N$ with turn density $n = N/L$ in the solenoid formula $B = \mu_0 n I$.

## Related concepts

This lesson builds on Biot-Savart law for steady currents, Green's theorem and The curl of a planar field. It provides the foundation for Magnetic vector potential and Coulomb gauge, Auxiliary magnetic field H and linear media, Faraday's law of electromagnetic induction and Maxwell's displacement current.
