# Law of mass action in biochemical reaction networks

In a well-mixed chemical system the rate of an elementary reaction is proportional to the product of reactant concentrations raised to their stoichiometric coefficients. This empirical law converts a reaction mechanism into a system of polynomial ordinary differential equations. Mass-action kinetics is the standard starting point for enzyme kinetics, signaling networks and microbial models.

## Model assumptions

Consider a fixed-volume well-mixed reactor at constant temperature containing species with concentrations $[A],[B],\dots$ in mol/L or arbitrary concentration units. For an elementary irreversible reaction with stoichiometric coefficients, the reaction rate is $k \prod_i [X_i]^{\nu_i}$ where $k>0$ is the rate constant. Volume is constant so concentration derivatives equal molar production rates. Reactions are elementary and no spatial gradients or stochastic noise are included. For reversible reactions forward and reverse elementary steps are treated separately.

## Law of mass action for elementary reactions

For an elementary bimolecular reaction $A+B\to C$ with rate constant $k>0$ the reaction rate is $v=k[A][B]$. For a first-order reaction $A\to$ products the rate is $v=k[A]$. The concentration of a product changes at rate $+v$ per stoichiometric coefficient while a reactant changes at rate $-\nu v$. For $A+B\to C$ the mass-action ODEs are $d[A]/dt=d[B]/dt=-k[A][B]$ and $d[C]/dt=k[A][B]$. The units of $k$ depend on reaction order: for first order $k$ has units $1/\text{time}$, for second order $1/(\text{concentration}\cdot\text{time})$. Stoichiometric conservation laws follow because some linear combinations of concentrations have zero time derivative.

## Reversible first-order equilibrium

Consider the reversible first-order interconversion $A\rightleftharpoons B$ with forward rate constant $k_1$ and reverse rate constant $k_2$. Mass action gives $d[A]/dt=-k_1[A]+k_2[B]$ and $d[B]/dt=k_1[A]-k_2[B]$. The total concentration $[A]+[B]=A_0$ is conserved. At equilibrium $d[A]/dt=0$ so $k_1[A]=k_2[B]$ and therefore $[B]/[A]=k_1/k_2$. Combining with $[A]+[B]=A_0$ gives $[B]=\frac{k_1A_0}{k_1+k_2}$ and $[A]=\frac{k_2A_0}{k_1+k_2}$. The relaxation rate toward equilibrium is $k_1+k_2$, so mass-action first-order systems approach equilibrium exponentially.

## Derivation

### Second-order decay kinetics

For a second-order decay obeying $d[A]/dt=-k[A]^2$ with $A(0)=A_0>0$, separation of variables gives $\int_{A_0}^{A} -\frac{dA}{A^2}=\int_0^t k\,dt$. Integrating gives $\frac{1}{A}-\frac{1}{A_0}=kt$, so $A(t)=\frac{A_0}{1+kA_0t}$. Unlike first-order decay, the half-life depends on initial concentration and is $t_{1/2}=1/(kA_0)$. The concentration declines slowly at long times because the rate $kA^2$ vanishes as $A$ becomes small. For equal-concentration bimolecular reaction with stoichiometric factor two the effective coefficient in front of $A^2$ is $2k$; one must track stoichiometry when applying the formula.

## Worked example

For a second-order decay with $k=0.05$ per concentration per hour and $A_0=4$, after $t=5$ hours $A(5)=\frac{4}{1+0.05\cdot 4\cdot 5}=\frac{4}{1+1}=2$. The half-life is $1/(kA_0)=1/(0.05\cdot 4)=5$ hours, consistent with the calculation. For the reversible reaction $A\rightleftharpoons B$ with $k_1=2$ per hour, $k_2=1$ per hour and $A_0=30$, equilibrium has $[B]=2\cdot 30/(2+1)=20$ and $[A]=10$. The ratio $[B]/[A]=2$ equals $k_1/k_2$. The relaxation rate is $k_1+k_2=3$ per hour, so a small perturbation decays as $e^{-3t}$.

## Counterexample and limitations

Mass action for an elementary step is not valid as a complete rate law for a multi-step enzyme mechanism when intermediates are not at steady state; blindly applying $k[A][B]$ can ignore saturation. For a reaction with stoichiometry $2A\to P$, writing $d[A]/dt=-k[A]^2$ omits the stoichiometric factor and gives the wrong half-life by a factor of two. Reversible mass-action systems can also have detailed balance constraints when cycles exist; arbitrary forward and reverse constants around a cycle violate thermodynamics and can produce unphysical net flux. Finally, mass action ignores spatial inhomogeneity and molecular noise at small copy numbers.

### Common mistake

Students often write the bimolecular rate as $k([A]+[B])$ or $k[A]/[B]$ instead of $k[A][B]$. They also forget that product concentration increases by the same rate that reactants decrease only when stoichiometric coefficients match. For first-order decay they mistakenly use the second-order half-life $1/(kA_0)$ instead of $\ln 2/k$. Finally, when integrating $d[A]/dt=-k[A]^2$ they may drop the initial concentration from the denominator and write $A=A_0/(1+kt)$.

## Related concepts

This lesson builds on separable differential equations and matrix multiplication. It leads to Michaelis-Menten kinetics, Hill regulation and gene regulatory networks.
