# Longitudinal P-waves and transverse S-waves

A small disturbance in an elastic solid propagates as elastic waves because inertia and elastic stiffness balance in the equations of motion. In an isotropic medium there are two body-wave families: longitudinal P-waves, in which particle motion is parallel to propagation and involves both compression and shear stiffness, and transverse S-waves, in which particle motion is perpendicular to propagation and involves only shear stiffness. The two speeds differ for any stable isotropic solid, with P-waves always faster than S-waves.

## Longitudinal P-wave speed

For an unbounded homogeneous isotropic elastic solid, the longitudinal wave speed is
$$c_p = \sqrt{\frac{\lambda + 2\mu}{\rho}}.$$
With Lame parameters $\lambda = 50\text{ GPa}$ and $\mu = 30\text{ GPa}$ and density $\rho = 2500\text{ kg/m}^3$, $\lambda + 2\mu = 110\text{ GPa}$ and
$$c_p = \sqrt{\frac{110\times10^9}{2500}} = 6633.25\text{ m/s}.$$
The P-wave modulus $\lambda+2\mu$ combines shear and bulk stiffness; in fluid-like solids with $\mu = 0$, the formula reduces to the bulk acoustic speed $\sqrt{K/\rho}$ because $\lambda = K$.

## Transverse S-wave speed

Transverse waves involve shear deformation only, so their speed is
$$c_s = \sqrt{\frac{\mu}{\rho}}.$$
For shear modulus $\mu = 30\text{ GPa}$ and density $\rho = 2500\text{ kg/m}^3$,
$$c_s = \sqrt{\frac{30\times10^9}{2500}} = 3.46\times10^3\text{ m/s}.$$
Since $\lambda + 2\mu > \mu$, the ratio $c_p/c_s = \sqrt{(\lambda+2\mu)/\mu}$ is always greater than $\sqrt{4/3}$ and approaches $\sqrt{2}$ for $\lambda = 0$. An ideal fluid with $\mu = 0$ cannot support shear waves, so $c_s = 0$, which is why sound in air is purely longitudinal.

## Wave arrival time and P-wave modulus

For a seismic pulse travelling distance $d$ through a homogeneous rock mass, arrival time is $t = d/c_p$. Using $E = 50\text{ GPa}$, $\nu = 0.25$ and $\rho = 2500\text{ kg/m}^3$, the P-wave speed expressed in engineering moduli is
$$c_p = \sqrt{\frac{E(1-\nu)}{\rho(1+\nu)(1-2\nu)}}.$$
Here the factor is $0.75/(1.25\times0.5) = 1.20$, giving $c_p = 4898.98\text{ m/s}$. Over $d = 10\text{ km}$, $t = 10000/4898.98 = 2.041\text{ s} = 2041.2\text{ ms}$. Earlier arrival of P-waves than S-waves at a seismograph is the basis for locating earthquake epicentres and inferring rock properties.

## Definitions and governing equations

Let $\mathbf{u}(\mathbf{x},t)$ be the displacement in a homogeneous isotropic linear elastic medium of density $\rho$ and Lame parameters $\lambda$ and $\mu$. The Navier-Cauchy equation without body force is $\rho\partial^2\mathbf{u}/\partial t^2 = (\lambda+\mu)\nabla(\nabla\cdot\mathbf{u}) + \mu\nabla^2\mathbf{u}$. Using the vector identity $\nabla^2\mathbf{u} = \nabla(\nabla\cdot\mathbf{u}) - \nabla\times(\nabla\times\mathbf{u})$ lets the equation separate into irrotational and solenoidal parts. For a longitudinal plane wave with displacement parallel to propagation direction, $\nabla\cdot\mathbf{u} \ne 0$ and $\nabla\times\mathbf{u} = 0$, yielding $\partial^2 u/\partial t^2 = c_p^2\nabla^2 u$ with $c_p^2 = (\lambda+2\mu)/\rho$. For a transverse plane wave with displacement perpendicular to propagation, $\nabla\cdot\mathbf{u} = 0$ and the curl is nonzero, yielding $c_s^2 = \mu/\rho$. Expressing $\lambda$ and $\mu$ in terms of $E$ and $\nu$ gives $c_p = \sqrt{E(1-\nu)/[\rho(1+\nu)(1-2\nu)]}$ and $c_s = \sqrt{E/[2\rho(1+\nu)]}$. Stability requires $\mu > 0$ and $\lambda+2\mu/3 > 0$, and $c_p > c_s$ whenever $\lambda+2\mu > \mu$, which always holds for $\lambda > -\mu$; the stable range gives $c_p/c_s$ between $\sqrt{4/3}$ and infinity depending on Poisson's ratio.

## Derivation

Assume a plane wave displacement $\mathbf{u} = \mathbf{A}\,e^{i(k\mathbf{n}\cdot\mathbf{x}-\omega t)}$ with wavevector $k\mathbf{n}$ and angular frequency $\omega$. Replace spatial derivatives by $ik\mathbf{n}\cdot$ and time derivatives by $-i\omega$. The Navier-Cauchy equation becomes $-\rho\omega^2\mathbf{A} = -k^2[(\lambda+\mu)(\mathbf{n}\cdot\mathbf{A})\mathbf{n} + \mu\mathbf{A}]$. If $\mathbf{A}$ is parallel to $\mathbf{n}$, the bracket is $(\lambda+2\mu)\mathbf{A}$ and $\omega^2/k^2 = (\lambda+2\mu)/\rho$, giving $c_p$. If $\mathbf{A}$ is perpendicular to $\mathbf{n}$, the first term vanishes and $\omega^2/k^2 = \mu/\rho$, giving $c_s$. The dispersion relation is linear, so these body waves are nondispersive in an unbounded homogeneous medium. Arrival time over distance $d$ is simply $d/c$, and the travel time difference between P and S waves grows linearly with distance, which allows earthquake location when both phases are recorded.

## Worked example

A rock mass has $\lambda = 50\text{ GPa}$, $\mu = 30\text{ GPa}$ and $\rho = 2500\text{ kg/m}^3$. Find P-wave and S-wave speeds, then find P-wave travel time over $10\text{ km}$ for $E = 50\text{ GPa}$ and $\nu = 0.25$.
1. P-wave speed: $c_p = \sqrt{(50+60)\times10^9/2500} = 6633.25\text{ m/s}$.
2. S-wave speed: $c_s = \sqrt{30\times10^9/2500} = 3464.10\text{ m/s}$.
3. Ratio: $c_p/c_s = 1.915$.
4. Engineering-modulus speed: $c_p = \sqrt{50\times10^9(0.75)/[2500(1.25)(0.5)]} = 4898.98\text{ m/s}$.
5. Travel time: $t = 10000/4898.98 = 2.041\text{ s} = 2041.2\text{ ms}$.
The ratio above $\sqrt{4/3}$ indicates positive Poisson's ratio and a solid rather than a fluid medium.

## Counterexample

A student models sound in water using $c = \sqrt{(\lambda+2\mu)/\rho}$ with water's nonzero shear viscosity interpreted as an elastic shear modulus $\mu$. In a fluid at rest the shear stress is zero for any static shear strain, so the elastic shear modulus is zero; viscosity resists shear rate, not shear strain, and does not support propagating transverse elastic waves. Setting $\mu = 0$ in the solid formula gives the correct longitudinal acoustic speed from the bulk modulus. Treating viscous fluids as solids with small $\mu$ would wrongly predict weak shear waves in water.

## Common mistake

The most common error is to use $c = \sqrt{E/\rho}$ for a bulk P-wave, omitting the Poisson-ratio factor that accounts for lateral constraint. That expression applies to a thin rod with free lateral surfaces, not an unbounded three-dimensional medium. Another error is to confuse $\lambda$ as wavelength with the Lame parameter $\lambda$; in wave contexts the symbol must be disambiguated. Finally, reversing the P and S speeds or assigning S-waves nonzero speed in an ideal fluid indicates a sign or constitutive error.

## Related concepts

This lesson builds on Navier-Cauchy equations of elastodynamics and Lame parameters, Young's modulus and Poisson's ratio. It provides the foundation for seismology, ultrasonic non-destructive evaluation and acoustic wave propagation in solids and fluids.
