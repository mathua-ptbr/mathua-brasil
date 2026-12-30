# Complex potentials and conformal airfoil mapping

In two-dimensional incompressible irrotational flow, the velocity potential $\phi$ and stream function $\psi$ are harmonic conjugates and combine into an analytic complex potential $W(z) = \phi + i\psi$ of the complex coordinate $z = x + iy$. The complex velocity $dW/dz = u - iv$ encodes both velocity components in one analytic function. Complex potentials make superposition algebraic, and conformal maps such as the Joukowski map transform simple circle flows into flows around airfoil-like shapes.

## Complex potential of uniform flow and a source

The complex potential $W(z) = Uz + (m/(2\pi))\ln z$ combines a uniform stream along x and a point source of strength $m$ at the origin. The complex velocity is $dW/dz = U + m/(2\pi z)$. At $z = x + iy$, this gives $u = U + (m/(2\pi))x/r^2$ and $v = (m/(2\pi))y/r^2$ with $r^2 = x^2 + y^2$. With $U = 10\text{ m/s}$, $m = 20\text{ m}^2/\text{s}$, $x = 2\text{ m}$ and $y = 1\text{ m}$, $u = 10 + 0.637 = 10.64\text{ m/s}$ and $v = 0.318\text{ m/s}$, giving speed $\sqrt{u^2+v^2} = 10.64\text{ m/s}$. Analyticity of $W$ guarantees that the resulting velocity field is both incompressible and irrotational.

## Complex velocity from an analytic polynomial potential

For $W(z) = Az^2 + Bz$ with $z = x + iy$, differentiating gives $dW/dz = 2Az + B$. Writing $u - iv = 2A(x+iy) + B = (2Ax+B) + i(2Ay)$ gives $u = 2Ax + B$ and $v = -2Ay$. With $A = 0.5\text{ s}^{-1}$, $B = 1\text{ m/s}$, $x = 2\text{ m}$ and $y = 1\text{ m}$, $u = 2(0.5)(2) + 1 = 3\text{ m/s}$ and $v = -2(0.5)(1) = -1\text{ m/s}$, so speed is $\sqrt{3^2+(-1)^2} = 3.16\text{ m/s}$. The imaginary part of the complex velocity carries the minus sign on v because $dW/dz = u - iv$ under the convention $W = \phi + i\psi$ with $u = \partial_x\phi$ and $\phi_x = \psi_y$.

## Joukowski map of a circular cylinder

The Joukowski map $z = \zeta + a^2/\zeta$ transforms a circle $|\zeta| = R$ in the auxiliary plane into an ellipse in the physical z plane. Writing $\zeta = Re^{i\theta}$, the image is
$$x = \left(R + \frac{a^2}{R}\right)\cos\theta,\qquad y = \left(R - \frac{a^2}{R}\right)\sin\theta.$$
For $R = 1.0\text{ m}$, $a = 0.5\text{ m}$ and $\theta = 90^\circ$, the y coordinate is $y = (1.0 - 0.25/1.0)(1) = 0.75\text{ m}$. When $a = R$ the map sends the circle to the flat segment $y = 0$, $x = 2R\cos\theta$, the degenerate limit used to generate a flat plate; shifting the circle centre produces a cambered Joukowski airfoil shape with a sharp trailing edge. Conformal mapping preserves angles and harmonic potential flow, so a known circle flow maps directly to flow around the airfoil with circulation set by the Kutta condition.

## Definitions and governing equations

A two-dimensional incompressible irrotational flow has a harmonic velocity potential $\phi$ and a stream function $\psi$ satisfying $\phi_x = u = \psi_y$ and $\phi_y = v = -\psi_x$. These are the Cauchy-Riemann equations for the analytic function $W(z) = \phi + i\psi$ of $z = x + iy$. Differentiating gives the complex velocity $dW/dz = \phi_x + i\psi_x = u - iv$. Because $W$ is analytic, its real and imaginary parts are harmonic, so any analytic $W$ generates a valid potential flow wherever it is analytic and single-valued. Elementary potentials include uniform flow $W = Uz$, source $W = (m/(2\pi))\ln z$, vortex $W = -i(\Gamma/(2\pi))\ln z$ and doublet $W = \kappa/z$. Complex velocity of the source is $m/(2\pi z)$, whose real part gives radial outflow. The Joukowski map $z = \zeta + a^2/\zeta$ is analytic except at $\zeta = 0$ and maps circles not containing the branch cut to ellipses; the derivative $dz/d\zeta = 1 - a^2/\zeta^2$ vanishes at $\zeta = \pm a$, creating the sharp trailing edge when the circle passes through $\zeta = a$.

## Derivation

Differentiate a complex potential term by term using $d(z^n)/dz = nz^{n-1}$ and $d(\ln z)/dz = 1/z$. For $W = Uz + (m/(2\pi))\ln z$, invert the logarithmic derivative using $1/z = (x-iy)/(x^2+y^2)$ to separate real and imaginary parts: $dW/dz = U + (m/(2\pi))(x-iy)/r^2$, so $u = U + mx/(2\pi r^2)$ and $-v = -my/(2\pi r^2)$ giving $v = my/(2\pi r^2)$. For $W = Az^2 + Bz$, $dW/dz = 2Az + B$; substituting $z = x+iy$ gives real part $2Ax+B$ and imaginary part $2Ay$, and comparison with $u - iv$ sets $u = 2Ax+B$, $v = -2Ay$. For the Joukowski map, set $\zeta = Re^{i\theta}$ and compute $1/\zeta = R^{-1}e^{-i\theta}$; then $z = (R + a^2/R)\cos\theta + i(R - a^2/R)\sin\theta$, which gives the ellipse formula directly.

## Worked example

A complex potential $W = 10z + (20/(2\pi))\ln z$ has units of m²/s. Find the speed at $z = 2 + i$ m. Then find speed for $W = 0.5z^2 + z$ at the same point, and the image of $R = 1\text{ m}$, $a = 0.5\text{ m}$, $\theta = 90^\circ$ under the Joukowski map.
1. Source field: $r^2 = 5$, $u = 10 + 20(2)/(2\pi(5)) = 11.27\text{ m/s}$, $v = 20(1)/(2\pi(5)) = 0.637\text{ m/s}$, speed $= 11.29\text{ m/s}$.
2. Polynomial field: $u = 2(0.5)(2) + 1 = 3\text{ m/s}$, $v = -2(0.5)(1) = -1\text{ m/s}$, speed $= 3.16\text{ m/s}$.
3. Joukowski image: $y = (R - a^2/R)\sin\theta = (1 - 0.25)(1) = 0.75\text{ m}$.
The imaginary part of $dW/dz$ is not v; it equals $-v$ under the $W = \phi+i\psi$ convention.

## Counterexample

A student takes the complex velocity $dW/dz$ of $W = Uz$ as $U$ and writes $v = U$ instead of $v = 0$, because they read the complex number as a vector in the velocity plane. The complex velocity is $U + 0i = u - iv$, so $u = U$ and $v = 0$; misreading the imaginary part confuses the sign and component. Another counterexample is applying the Joukowski map to a circle that encloses the branch point $\zeta = 0$; the map is not single-valued around that circle and the image is not a closed simple airfoil, so the conformal construction fails when the circle does not pass appropriately relative to the branch cut.

## Common mistake

Confusing $dW/dz = u - iv$ with $u + iv$ reverses the sign of the vertical velocity and changes the direction of circulation and lift. Treating the logarithm in a complex potential as single-valued around the origin misses the multivalued angle term that represents a source or vortex circulation. In the Joukowski map, using $R + a^2/R$ for the y semi-axis instead of $R - a^2/R$ swaps the ellipse axes, and forgetting that the map sends a circle to a flat plate at $a = R$ misidentifies the degenerate limit.

## Related concepts

This lesson builds on Potential flow and Velocity potentials and Laplace flow and Analytic functions of a complex variable. It provides the foundation for Kutta-Joukowski lift, conformal airfoil design and two-dimensional panel methods.
