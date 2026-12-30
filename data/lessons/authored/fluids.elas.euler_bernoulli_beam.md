# Euler-Bernoulli beam bending

A slender beam resists transverse loads mainly through bending stiffness $EI$, the product of Young's modulus and second moment of area. Euler-Bernoulli beam theory assumes plane cross-sections remain plane and perpendicular to the deformed neutral axis, neglects shear deformation and is valid when length is much larger than depth. Integrating the moment-curvature relation along the beam with boundary conditions gives deflection, slope and internal stress for common loading cases.

## Cantilever deflection under a tip load

For a cantilever beam of length $L$ with a point load $P$ at the free end and flexural rigidity $EI$, the tip deflection is
$$\delta = \frac{PL^3}{3EI}.$$
With $P = 100\text{ N}$, $L = 2.0\text{ m}$, $E = 200\text{ GPa}$ and $I = 100\text{ cm}^4 = 100\times10^{-8}\text{ m}^4 = 1.00\times10^{-6}\text{ m}^4$, $EI = 2.00\times10^5\text{ N m}^2$. Then $\delta = 100(8)/[3(2.00\times10^5)] = 1.33\times10^{-3}\text{ m} = 1.33\text{ mm}$. Deflection scales with length cubed, so small length changes strongly affect stiff structures.

## Bending stress in a simply supported beam

A simply supported beam of length $L$ under uniform load $w$ has maximum bending moment $M_{\max} = wL^2/8$ at midspan. For a rectangular cross-section of width $b$ and depth $h$, the second moment is $I = bh^3/12$ and extreme-fiber distance is $c = h/2$, so
$$\sigma_{\max} = \frac{M_{\max}c}{I} = \frac{6M_{\max}}{bh^2}.$$
With $w = 1000\text{ N/m}$, $L = 4\text{ m}$, $b = 100\text{ mm}$ and $h = 200\text{ mm}$, $M_{\max} = 2000\text{ N m}$, and $\sigma_{\max} = 6(2000)/[(0.1)(0.2)^2] = 3.00\text{ MPa}$. The extreme fibers carry equal tensile and compressive stresses of this magnitude.

## Cantilever deflection under uniform load

For a cantilever beam of length $L$ carrying a uniform load $w$ per unit length, double integration of $EI\,d^2v/dx^2 = M(x) = -w(L-x)^2/2$ with clamped-free boundary conditions gives the free-end deflection
$$\delta = \frac{wL^4}{8EI}.$$
With $w = 1000\text{ N/m}$, $L = 2.0\text{ m}$, $E = 200\text{ GPa}$ and $I = 100\text{ cm}^4 = 1.00\times10^{-6}\text{ m}^4$, $\delta = 1000(16)/[8(2.00\times10^5)] = 0.010\text{ m} = 10.0\text{ mm}$. The maximum bending moment occurs at the fixed end and equals $wL^2/2 = 2000\text{ N m}$, twice the peak moment of a simply supported beam with the same span and load.

## Definitions and governing equations

The Euler-Bernoulli beam equation relates transverse deflection $v(x)$ to the distributed load $q(x)$, bending moment $M(x)$ and shear force $V(x)$ through $EI\,d^2v/dx^2 = M(x)$, $dM/dx = V(x)$, $dV/dx = -q(x)$ and therefore $EI\,d^4v/dx^4 = q(x)$ for constant $EI$. The bending strain at distance $y$ from the neutral axis is $\varepsilon_{xx} = -y\,d^2v/dx^2 = -yM/(EI)$. For a linear elastic material $\sigma_{xx} = E\varepsilon_{xx} = -My/I$. Cross-sections remain plane and normal to the neutral axis, and transverse shear deformation is neglected, which restricts validity to slender beams with span-to-depth ratio above about ten and small slopes compared with unity. Boundary conditions are essential: a clamped end has $v = 0$ and $dv/dx = 0$, a pinned end has $v = 0$ and $M = 0$, and a free end has $M = 0$ and $V = 0$. The second moment of area about the bending axis is $I = \int y^2\,dA$; for a rectangle of width $b$ and height $h$ it is $bh^3/12$. Units require $E$ in Pa, $I$ in m^4 and $L$ in m so $EI$ has units N m² and $PL^3/(EI)$ has units m.

## Derivation

For a cantilever with a free-end point load, the bending moment at position $x$ measured from the fixed end is $M(x) = -P(L-x)$. Integrating $EI\,v'' = M$ once gives $EI\,v' = -P(Lx - x^2/2) + C_1$; the clamped condition $v'(0) = 0$ yields $C_1 = 0$. Integrating again gives $EI\,v = -P(Lx^2/2 - x^3/6) + C_2$; the clamped condition $v(0) = 0$ yields $C_2 = 0$. Evaluating at $x = L$ gives $v(L) = -P(L^3/2 - L^3/6)/(EI) = -PL^3/(3EI)$, with magnitude $PL^3/(3EI)$. For a uniform load, $M(x) = -w(L-x)^2/2$; two integrations with clamped conditions give $v(x) = -w(x^4 - 4Lx^3 + 6L^2x^2)/(24EI)$? At $x = L$ this simplifies to $-wL^4/(8EI)$. In both cases the extreme stress follows from $\sigma = Mc/I$ with $c = h/2$ for a symmetric section, and substituting $I = bh^3/12$ gives $\sigma = 6M/(bh^2)$.

## Worked example

A steel cantilever has $E = 200\text{ GPa}$, $I = 100\text{ cm}^4$, length $2\text{ m}$ and a free-end load of $100\text{ N}$. Find its tip deflection, then find the maximum bending stress in a simply supported beam of span $4\text{ m}$, uniform load $1000\text{ N/m}$, width $100\text{ mm}$ and depth $200\text{ mm}$. Also find the cantilever tip deflection under $1000\text{ N/m}$ uniform load.
1. Flexural rigidity: $I = 100\times10^{-8} = 1.00\times10^{-6}\text{ m}^4$, so $EI = 200\times10^9 \times 1.00\times10^{-6} = 2.00\times10^5\text{ N m}^2$.
2. Point-load deflection: $\delta = PL^3/(3EI) = 100(8)/(3\times2.00\times10^5) = 1.33\text{ mm}$.
3. Simply supported moment: $M = wL^2/8 = 1000(16)/8 = 2000\text{ N m}$.
4. Bending stress: $\sigma = 6M/(bh^2) = 12000/[(0.1)(0.2)^2] = 3.00\text{ MPa}$.
5. Uniform-load cantilever deflection: $\delta = wL^4/(8EI) = 1000(16)/(8\times2.00\times10^5) = 10.0\text{ mm}$.

## Counterexample

A short deep beam with span-to-depth ratio below three loaded in shear is predicted by Euler-Bernoulli theory to deflect mainly by bending, but measured deflection is significantly larger because transverse shear deformation is no longer negligible. The Euler-Bernoulli theory omits the shear term $V/(\kappa GA)$ and therefore underestimates deflection in deep beams. Similarly, large deflections beyond small-slope assumptions require nonlinear beam theory; Euler-Bernoulli linear theory cannot capture membrane stretching or the nonlinear load-deflection curve of a highly flexible cantilever.

## Common mistake

Using the diameter or radius where the second moment of area belongs is a common error; for beams one needs $I = bh^3/12$, not area $A$ or polar moment. Forgetting to convert $\text{cm}^4$ to $\text{m}^4$ with the factor $10^{-8}$ makes deflections wrong by a factor of one hundred million. In bending stress, using the full depth $h$ instead of half-depth $c = h/2$ doubles the stress, and using the wrong exponent of $h$ in $6M/(bh^2)$ ignores the cube in $I$ that cancels one power of $h$ against $c$.

## Related concepts

This lesson builds on Lame parameters, Young's modulus and Poisson's ratio and Boundary-value problems for ordinary differential equations. It provides the foundation for Euler column buckling, beam vibrations and structural mechanics applications of elasticity.
