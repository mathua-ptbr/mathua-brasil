# Dimensional analysis and Buckingham Pi theorem

Physical laws must be dimensionally homogeneous, so any meaningful relation among dimensional variables can be rewritten in terms of dimensionless groups. The Buckingham Pi theorem states that if a problem involves $n$ dimensional variables built from $k$ independent fundamental dimensions, it can be reduced to $n - k$ independent dimensionless parameters. In fluid mechanics this reduction produces the Reynolds, Mach, Froude, Strouhal, Euler and drag-coefficient groups that organise experiments and scale models.

## Buckingham-Pi construction and drag coefficient

The Buckingham Pi theorem says that $n$ dimensional variables with rank $k$ of their dimension matrix reduce to $n - k$ independent Pi groups. For drag on a sphere, the relevant variables $F$, $\rho$, $U$ and diameter $d$ involve three independent dimensions (mass, length and time), so one dimensionless group results when the variables are combined. The standard drag coefficient normalises force by dynamic pressure times frontal area:
$$C_D = \frac{2F}{\rho U^2 A},\qquad A = \frac{\pi d^2}{4}.$$
With $F = 1.0\text{ N}$, $\rho = 1000\text{ kg/m}^3$, $U = 2.0\text{ m/s}$ and $d = 0.05\text{ m}$, $A = 1.963\times10^{-3}\text{ m}^2$ and $C_D = 2(1.0)/[1000(4)(1.963\times10^{-3})] = 0.255$. The result is dimensionless because force has units kg m/s² and the denominator $\rho U^2 A$ has the same units.

## Strouhal number for vortex shedding

The Strouhal number is the dimensionless frequency of periodic flow, formed from shedding frequency $f$, characteristic length $L$ and flow speed $U$:
$$St = \frac{fL}{U}.$$
With a vortex street shedding at $f = 100\text{ Hz}$ behind a body of length $L = 0.05\text{ m}$ in a stream of $U = 10\text{ m/s}$, $St = 100(0.05)/10 = 0.500$. For flow past a circular cylinder at moderate Reynolds numbers, the Strouhal number stays near 0.2 over a broad range, which makes it a practical dimensionless shedding frequency and allows scale-model prediction of vortex-induced vibration. The group has no dimensions because $f$ has units 1/s, $L$ has m and $U$ has m/s.

## Euler number and dynamic pressure scaling

The Euler number compares a pressure difference to dynamic pressure:
$$Eu = \frac{\Delta p}{\rho U^2}.$$
It is the dimensionless pressure-loss or pressure-difference coefficient in internal and external flows. With $\Delta p = 20\text{ kPa}$, $\rho = 1000\text{ kg/m}^3$ and $U = 10\text{ m/s}$, $Eu = 20\,000/[1000(100)] = 0.200$. Sometimes defined with a factor of one half in the denominator as $\Delta p/(\frac{1}{2}\rho U^2)$, the convention must be stated; either version is dimensionless and allows pressure losses to be compared across flow speeds and densities.

## Definitions and governing equations

Let a physical problem depend on $n$ dimensional variables $q_1,\dots,q_n$ that can be expressed in terms of $k$ independent fundamental dimensions such as mass M, length L and time T. The dimension matrix has rank $k$. Buckingham's theorem guarantees that the variables can be grouped into $r = n - k$ independent dimensionless products $\Pi_1,\dots,\Pi_r$ and that the dimensional relation among the variables can be written as a relation among the Pi groups alone. The proof constructs each Pi by choosing $k$ repeating variables that span the dimension space and combining them with one remaining variable at a time to cancel all fundamental dimensions. Any other dimensionless combination is a function of the resulting independent set. For example, drag force $F$ on a sphere depends on density $\rho$, speed $U$ and diameter $d$ when viscosity is absent from the list; four variables with three fundamental dimensions produce one Pi group $F/(\rho U^2 d^2)$ up to a constant. Adding viscosity $\mu$ increases $n$ to five and produces a second independent group $\rho U d/\mu$, the Reynolds number. The drag coefficient and Strouhal number are useful combinations of these basic Pi groups.

## Derivation

To construct a Pi group, write the dimensions of each variable as a vector in the M, L, T basis: force $[F] = M L T^{-2}$, density $[\rho] = M L^{-3}$, speed $[U] = L T^{-1}$ and area $[A] = L^2$. Seek exponents $F^1 \rho^a U^b A^c$ with net dimension one: mass gives $1 + a = 0$, so $a = -1$; time gives $-2 - b = 0$, so $b = -2$; length gives $1 - 3a - b + 2c = 0$, giving $1 + 3 + 2 + 2c = 0$ and $c = -1$. Hence $\Pi = F/(\rho U^2 A)$ is dimensionless. For the Strouhal number, frequency has dimension $T^{-1}$, length L and speed $L T^{-1}$; multiplying $f^1 L^1 U^{-1}$ gives $T^{-1} L (L T^{-1})^{-1} = 1$. For Euler number, pressure has dimension $M L^{-1} T^{-2}$ and $\rho U^2$ has $(M L^{-3})(L^2 T^{-2}) = M L^{-1} T^{-2}$, so the ratio is dimensionless. In each case the dimension count $n - k$ matches the number of independent groups found.

## Worked example

A sphere of diameter $0.05\text{ m}$ experiences $1.0\text{ N}$ drag in water of density $1000\text{ kg/m}^3$ moving at $2.0\text{ m/s}$. Find its drag coefficient. A vortex street sheds at $100\text{ Hz}$ behind a $0.05\text{ m}$ body in a $10\text{ m/s}$ stream; find the Strouhal number. A $20\text{ kPa}$ pressure loss in $1000\text{ kg/m}^3$ fluid at $10\text{ m/s}$ has what Euler number?
1. Frontal area: $A = \pi(0.05)^2/4 = 1.963\times10^{-3}\text{ m}^2$.
2. Drag coefficient: $C_D = 2(1.0)/[1000(2.0)^2(1.963\times10^{-3})] = 0.255$.
3. Strouhal number: $St = fL/U = 100(0.05)/10 = 0.500$.
4. Euler number: $Eu = 20\,000/[1000(10)^2] = 0.200$.
Each answer is dimensionless; comparing the dimensional expression to the group confirms that mass, length and time cancel.

## Counterexample

A student counts fundamental dimensions as four by including temperature when the variables are mechanical and temperature never appears; the theorem then predicts too few Pi groups and misses a real dimensionless parameter. Dimension counting must use only the independent dimensions actually present in the variable list. Another counterexample is treating two groups with the same dimension vector as independent without checking rank: density and dynamic viscosity both contain mass, but their ratio gives kinematic viscosity and adds an independent combination only when viscosity is in the variable list. Omitting a physically relevant variable such as viscosity from the list cannot be repaired by the theorem; dimensional analysis cannot create a missing parameter.

## Common mistake

Using the wrong area in the drag coefficient, such as wetted surface area rather than frontal area, changes $C_D$ and its physical interpretation. Mixing up the Strouhal number with a reduced frequency or frequency ratio produces a group with different scaling. In Euler number, dropping the factor of one half is a convention issue but silently mixing definitions across sources creates factor-of-two inconsistencies. Finally, attempting to reduce $n$ variables with rank $k$ where the dimension matrix rank is less than the number of fundamental dimensions present (because a dimension appears in only one variable) overcounts independent groups.

## Related concepts

This lesson builds on Dimensional analysis and physical scaling and Navier-Stokes equations for Newtonian fluids. It provides the foundation for the Reynolds, Mach and Froude similarity numbers and for laboratory scale modeling.
