# Lame parameters, Young's modulus and Poisson's ratio

The isotropic linear elastic solid has two independent elastic constants. The Lame parameters $\lambda$ and $\mu$ are convenient because they appear directly in the stress-strain law and in the elastic wave equations. Young's modulus $E$, Poisson's ratio $\nu$, shear modulus $G$ and bulk modulus $K$ are algebraically equivalent combinations of the same two constants. Converting among them correctly is essential for comparing material data, wave speeds and structural stiffness.

## Lame first parameter and shear modulus

For an isotropic elastic solid with Young's modulus $E$ and Poisson's ratio $\nu$, the first Lame parameter is
$$\lambda = \frac{E\nu}{(1+\nu)(1-2\nu)}.$$
With $E = 200\text{ GPa}$ and $\nu = 0.30$, $\lambda = 200(0.30)/[(1.30)(0.40)] = 115.38\text{ GPa}$. The second Lame parameter is the shear modulus $\mu = G = E/[2(1+\nu)] = 76.92\text{ GPa}$ for the same values. A positive $\lambda$ requires $0 < \nu < 0.5$; negative Poisson ratio auxetics can have negative $\lambda$ yet remain stable if $\mu > 0$ and $K > 0$.

## Young's modulus from Lame constants

Inverting the Lame relations gives
$$E = \frac{\mu(3\lambda + 2\mu)}{\lambda + \mu}.$$
For $\lambda = 100\text{ GPa}$ and $\mu = 80\text{ GPa}$, $3\lambda + 2\mu = 300 + 160 = 460\text{ GPa}$ and $\lambda + \mu = 180\text{ GPa}$, so $E = 80(460)/180 = 204.44\text{ GPa}$. The corresponding Poisson's ratio is $\nu = \lambda/[2(\lambda+\mu)] = 100/360 = 0.278$. These conversions let structural beam formulas stated in $E$ be evaluated from seismic or ultrasonic measurements expressed as $\lambda$ and $\mu$.

## Bulk modulus and incompressibility limit

The bulk modulus is the resistance to hydrostatic compression,
$$K = \lambda + \frac{2}{3}\mu = \frac{E}{3(1-2\nu)}.$$
For $E = 200\text{ GPa}$ and $\nu = 0.30$, $K = 200/[3(0.40)] = 166.67\text{ GPa}$. As $\nu$ approaches 0.50, the denominator tends to zero and $K$ diverges while shear modulus $G$ remains finite for fixed $E$. Rubber has $\nu$ close to 0.5 and a large bulk modulus relative to its shear modulus, which is why rubber is easy to shear but very difficult to compress.

## Definitions and governing equations

The isotropic linear elastic stress-strain relation is $\sigma_{ij} = \lambda\varepsilon_{kk}\delta_{ij} + 2\mu\varepsilon_{ij}$, where $\lambda$ and $\mu$ are Lame parameters and $\delta_{ij}$ is the Kronecker delta. The shear modulus equals $\mu$. Taking the trace gives $\sigma_{kk} = (3\lambda + 2\mu)\varepsilon_{kk}$, and for hydrostatic compression $\sigma_{kk} = -3p$, so $K = \lambda + 2\mu/3$. Uniaxial tension gives axial strain $\varepsilon_{11} = \sigma_{11}\lambda/(\mu(3\lambda+2\mu)) + \sigma_{11}/(2\mu) = \sigma_{11}/E$ with $E = \mu(3\lambda+2\mu)/(\lambda+\mu)$. Lateral contraction $\varepsilon_{22} = -\nu\varepsilon_{11}$ defines Poisson's ratio $\nu = \lambda/[2(\lambda+\mu)]$. Solving those two definitions simultaneously yields $\lambda = E\nu/[(1+\nu)(1-2\nu)]$ and $\mu = E/[2(1+\nu)]$. Positive definiteness of the elastic energy requires $\mu > 0$ and $3\lambda + 2\mu > 0$, which in $(E,\nu)$ variables is $E > 0$ and $-1 < \nu < 0.5$.

## Derivation

Take the trace of Hooke's law to get $\sigma_{kk} = (3\lambda + 2\mu)\varepsilon_{kk}$. For isotropic pressure $\sigma_{kk} = -3p$, so $K = -p/\varepsilon_{kk} = \lambda + 2\mu/3$. To derive $E$ and $\nu$, solve the uniaxial boundary condition $\sigma_{22} = \sigma_{33} = 0$ for lateral strains in terms of $\varepsilon_{11}$. Inverting the constitutive matrix gives $\varepsilon_{11} = \sigma_{11}/E$ with the stated formula for $E$, and $\varepsilon_{22} = -\nu\sigma_{11}/E = -\nu\varepsilon_{11}$. Substituting $\mu$ and $\lambda$ into $E = \mu(3\lambda+2\mu)/(\lambda+\mu)$ and simplifying yields $E = 2\mu(1+\nu)$. Combining with $\lambda = E\nu/[(1+\nu)(1-2\nu)]$ lets any pair convert to any other. The bulk modulus formula follows from $E/[3(1-2\nu)]$, showing the divergence at $\nu = 0.5$ when $E$ is held fixed.

## Worked example

A solid has $E = 200\text{ GPa}$ and $\nu = 0.30$. Find $\lambda$, $\mu$ and $K$. Then convert $\lambda = 100\text{ GPa}$, $\mu = 80\text{ GPa}$ back to $E$.
1. First Lame parameter: $\lambda = 200(0.30)/((1.30)(0.40)) = 115.38\text{ GPa}$.
2. Shear modulus: $\mu = E/[2(1+\nu)] = 200/2.60 = 76.92\text{ GPa}$.
3. Bulk modulus: $K = 200/[3(0.40)] = 166.67\text{ GPa}$.
4. Young's modulus from Lame: $E = 80(3\cdot100 + 2\cdot80)/(100+80) = 204.44\text{ GPa}$.
5. Check consistency: $\nu = 100/(2\cdot 180) = 0.278$ and $E = 2\mu(1+\nu) = 160(1.278) = 204.44\text{ GPa}$.

## Counterexample

A student sets $\lambda = 0$ for an incompressible material because it resists volume change. That is backwards: $K = \lambda + 2\mu/3$ diverges as $\nu\to0.5$ while $\lambda$ and $K$ both become large for fixed $\mu$. Setting $\lambda = 0$ gives a very compressible material with $\nu = 0$ and $K = 2\mu/3$, which is not incompressible. Another trap is using $\nu = 0.5$ exactly in formulas with $1-2\nu$ in the denominator, producing division by zero instead of treating the incompressible limit separately.

## Common mistake

The most common mistake is to treat Poisson's ratio as a percentage or to use $G = E(1+\nu)/2$ instead of $E/[2(1+\nu)]$. Also, defining $\mu$ as a different modulus when $\mu$ is the standard symbol for shear modulus and for magnetic permeability in other contexts; in elasticity $\mu = G$. Finally, reporting $\lambda$ and $\mu$ in mixed units, such as GPa for one and MPa for the other, invalidates every conversion formula unless reconciled first.

## Related concepts

This lesson builds on Isotropic linear elasticity and Hooke's law. It provides the foundation for the Navier-Cauchy equations of elastodynamics, elastic wave speeds and plane strain effective moduli.
