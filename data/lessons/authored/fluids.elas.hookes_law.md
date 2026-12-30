# Isotropic linear elasticity and Hooke's law

In a linear elastic solid, stress is proportional to strain for sufficiently small deformations, and the proportionality is isotropic when the material has no preferred direction. Hooke's law in uniaxial tension relates axial stress to axial strain through Young's modulus, in shear through the shear modulus, and in hydrostatic compression through the bulk modulus. These three moduli describe different stress states of the same isotropic material and are linked by Poisson's ratio.

## Uniaxial stress and axial strain

For a prismatic bar in uniaxial tension with axial stress $\sigma$ and small axial strain $\varepsilon = \Delta L/L$, Hooke's law is $\sigma = E\varepsilon$. With $E = 200\text{ GPa}$, original length $L = 500\text{ mm}$ and extension $\Delta L = 100\,\mu\text{m} = 0.100\text{ mm}$, $\varepsilon = 0.100/500 = 2.00\times10^{-4}$. The axial stress is
$$\sigma = E\varepsilon = (200\times10^9)(2.00\times10^{-4}) = 40.0\text{ MPa}.$$
The lateral contraction is governed by Poisson's ratio and does not enter this uniaxial relation directly.

## Hooke's law in shear

For pure shear, shear stress is proportional to shear strain: $\tau = G\gamma$, where the shear modulus is $G = E/[2(1+\nu)]$ for an isotropic elastic solid. With $E = 200\text{ GPa}$, $\nu = 0.30$ and $\gamma = 0.0005$, $G = 200/[2(1.30)] = 76.92\text{ GPa}$ and
$$\tau = G\gamma = (76.92\times10^9)(0.0005) = 38.46\text{ MPa}.$$
The shear strain $\gamma$ is dimensionless and equal to the angular distortion in radians. Shear modulus is always smaller than Young's modulus for a stable isotropic material with positive Poisson's ratio.

## Volumetric strain and bulk modulus

Under hydrostatic pressure $p$, a material changes volume with volumetric strain $\varepsilon_v = \Delta V/V = -p/K$, where $K$ is the bulk modulus. With an initial volume $V_0 = 20\text{ L}$, pressure increase $p = 10\text{ MPa}$ and $K = 100\text{ GPa}$, the fractional compression is $10\times10^6/100\times10^9 = 1.00\times10^{-4}$, so the volume decrease magnitude is
$$\Delta V = V_0\frac{p}{K} = 20\text{ L}\times 10^{-4} = 0.0020\text{ L} = 2.00\text{ mL}.$$
For an isotropic elastic solid $K = E/[3(1-2\nu)]$, which diverges as $\nu\to 0.5$ in the incompressible limit.

## Definitions and governing equations

For an isotropic linear elastic solid, the generalized Hooke's law relates the symmetric stress tensor $\sigma_{ij}$ and the symmetric infinitesimal strain tensor $\varepsilon_{ij}$ by $\sigma_{ij} = \lambda\varepsilon_{kk}\delta_{ij} + 2\mu\varepsilon_{ij}$, with Lame parameters $\lambda$ and $\mu$. Young's modulus $E$, Poisson's ratio $\nu$, shear modulus $G = \mu$ and bulk modulus $K$ follow from $\mu = E/[2(1+\nu)]$, $\lambda = E\nu/[(1+\nu)(1-2\nu)]$ and $K = \lambda + 2\mu/3 = E/[3(1-2\nu)]$. Uniaxial tension has only $\sigma_{11} = \sigma$ and lateral stresses zero; inverting the isotropic relation gives $\varepsilon_{11} = \sigma/E$, so $\sigma = E\varepsilon_{11}$. Pure shear has only $\sigma_{12} = \tau$ and gives $\gamma_{12} = 2\varepsilon_{12} = \tau/G$. Hydrostatic pressure $\sigma_{ij} = -p\delta_{ij}$ gives $\varepsilon_{kk} = -p/K$, so volume change is $\Delta V/V = -p/K$. Stability requires $G > 0$ and $K > 0$, hence $-1 < \nu < 0.5$.

## Derivation

In uniaxial tension, set $\sigma_{22} = \sigma_{33} = \sigma_{12} = \sigma_{13} = \sigma_{23} = 0$ and solve the inverse isotropic law $\varepsilon_{11} = [\sigma_{11} - \nu(\sigma_{22}+\sigma_{33})]/E = \sigma_{11}/E$. Strain is $\Delta L/L_0$, so extension $\Delta L$ gives stress $E\Delta L/L_0$. For pure shear, substitute the strain tensor with only $\varepsilon_{12} = \varepsilon_{21} = \gamma/2$; the deviatoric stress component is $2\mu\varepsilon_{12} = \mu\gamma = G\gamma$. For hydrostatic compression, contraction of $\sigma_{ij} = -p\delta_{ij}$ with the compliance gives $\varepsilon_{kk} = (-p)(1-2\nu)/E = -p/K$; multiplying by initial volume yields the absolute volume change.

## Worked example

A steel bar with $E = 200\text{ GPa}$, length $500\text{ mm}$ and extension $100\,\mu\text{m}$ carries what stress? A solid with $E = 200\text{ GPa}$ and $\nu = 0.30$ undergoes shear strain 0.0005; what shear stress results? A fluid volume of $20\text{ L}$ with $K = 100\text{ GPa}$ is compressed by $10\text{ MPa}$; how much volume change occurs?
1. Axial strain: $\varepsilon = 0.100\text{ mm}/500\text{ mm} = 2.00\times10^{-4}$.
2. Axial stress: $\sigma = (200\times10^9)(2.00\times10^{-4}) = 40.0\text{ MPa}$.
3. Shear modulus: $G = 200/[2(1.30)] = 76.92\text{ GPa}$, so $\tau = G(0.0005) = 38.46\text{ MPa}$.
4. Volume change: $\Delta V = V_0 p/K = 20 \times 10/100000 = 0.0020\text{ L} = 2.00\text{ mL}$.
All strains are below $10^{-3}$ so the linear elastic approximation is consistent.

## Counterexample

A rubber band with $E$ very small stretches nonlinearly at large extension; applying $\sigma = E\varepsilon$ beyond small strain gives a stress that is far below measured values and misses stiffening at chain alignment. The linear Hooke law is not a counterexample to elasticity itself but to its unrestricted use outside small strain. Another counterexample is a material with $\nu = 0.5$ exactly incompressible: $K = E/[3(1-2\nu)]$ diverges, so prescribing hydrostatic pressure determines a Lagrange multiplier pressure rather than a finite volume change.

## Common mistake

Forgetting to convert extension from micrometers to millimeters before dividing by length gives strains off by a factor of one thousand. In shear, confusing tensor strain $\varepsilon_{xy}$ with engineering shear strain $\gamma_{xy} = 2\varepsilon_{xy}$ halves or doubles the computed stress. Finally, using $K = E/(3(1-2\nu))$ with radians or percentages instead of a dimensionless Poisson ratio corrupts the denominator.

## Related concepts

This lesson builds on Constitutive modeling and frame indifference and Finite and infinitesimal strain tensors. It provides the foundation for Lame parameters, isotropic wave speeds and elastic strain energy.
