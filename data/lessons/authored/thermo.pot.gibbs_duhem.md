# Extensivity and the Gibbs-Duhem relation

Doubling the size of a homogeneous system at fixed temperature and pressure doubles its energy, entropy, volume and particle counts while leaving $T$, $P$ and $\mu$ unchanged. That scaling symmetry — extensivity — has a deep mathematical consequence: the intensive variables $(T, P, \mu_1, \dots, \mu_c)$ are not all independent. The **Gibbs-Duhem relation** links their differentials rigidly, reducing the number of independent intensive degrees of freedom by one and enabling us to compute one component's chemical potential shift from another's.

## Euler extensivity relation for internal energy and Gibbs energy

Because $U(\lambda S, \lambda V, \lambda N_1, \dots, \lambda N_c) = \lambda U(S, V, N_1, \dots, N_c)$ is homogeneous of degree 1, Euler's theorem gives
$$U = TS - PV + \sum_{i=1}^c \mu_i N_i.$$
Rearranging $G = U + PV - TS$ immediately reveals that Gibbs free energy is purely the sum of chemical potentials weighted by particle numbers:
$$G = \sum_{i=1}^c \mu_i N_i, \qquad \mu = \frac{G}{N}\text{ (pure substance)}.$$

## Gibbs-Duhem differential constraint at constant T and P

Differentiating Euler's relation and subtracting the fundamental identity $dU = T\,dS - P\,dV + \sum_i \mu_i\,dN_i$ yields the **Gibbs-Duhem relation**:
$$S\,dT - V\,dP + \sum_{i=1}^c N_i\,d\mu_i = 0.$$
Thus at most $c + 1$ of the $c + 2$ intensive variables $(T, P, \mu_1, \dots, \mu_c)$ can vary independently in a single phase.

## Coupled chemical potential shifts in binary mixtures

At constant $T$ and $P$ ($dT = dP = 0$), dividing by total moles $N$ gives $\sum_i x_i\,d\mu_i = 0$. For a two-component mixture with mole fractions $x_1$ and $x_2 = 1 - x_1$,
$$x_1\,d\mu_1 + x_2\,d\mu_2 = 0 \implies d\mu_2 = -\frac{x_1}{x_2}\,d\mu_1.$$
For a pure substance ($c = 1$), Gibbs-Duhem becomes $d\mu = -s\,dT + v\,dP$, where $s = S/n$ and $v = V/n$ are molar entropy and molar volume.

## Definition

A thermodynamic function $f$ is **extensive** if $f(\lambda \mathbf{X}) = \lambda f(\mathbf{X})$ for all $\lambda > 0$. The **Gibbs-Duhem equation** $S\,dT - V\,dP + \sum_i n_i\,d\mu_i = 0$ balances terms in joules ($\text{J}$), with $s = S/n$ in $\text{J/(mol}\cdot\text{K)}$, $v = V/n$ in $\text{m}^3/\text{mol}$ and $x_i = n_i/n_{\text{tot}}$ dimensionless.

## Derivation

Differentiate the extensivity identity $U(\lambda S, \lambda V, \lambda N_1, \dots, \lambda N_c) = \lambda U(S, V, N_1, \dots, N_c)$ with respect to $\lambda$ and set $\lambda = 1$:
$$\left(\frac{\partial U}{\partial S}\right) S + \left(\frac{\partial U}{\partial V}\right) V + \sum_i \left(\frac{\partial U}{\partial N_i}\right) N_i = U \implies TS - PV + \sum_i \mu_i N_i = U.$$
Take the total differential of both sides:
$$dU = T\,dS + S\,dT - P\,dV - V\,dP + \sum_i \mu_i\,dN_i + \sum_i N_i\,d\mu_i.$$
Subtract the fundamental thermodynamic identity $dU = T\,dS - P\,dV + \sum_i \mu_i\,dN_i$; all $dS$, $dV$ and $dN_i$ terms cancel, leaving $S\,dT - V\,dP + \sum_i N_i\,d\mu_i = 0$.

## Worked example

In a binary liquid mixture at constant $T = 300\text{ K}$ and $P = 100\text{ kPa}$, component 1 has mole fraction $x_1 = 0.25$ and component 2 has $x_2 = 0.75$. A small composition change increases $\mu_1$ by $\Delta \mu_1 = +180\text{ J/mol}$. Find $\Delta \mu_2$.

Apply the constant-$T, P$ Gibbs-Duhem relation $x_1 \Delta \mu_1 + x_2 \Delta \mu_2 = 0$:
$$\Delta \mu_2 = -\frac{x_1}{x_2}\Delta \mu_1 = -\frac{0.25}{0.75}(+180\text{ J/mol}) = -\frac{1}{3}(180\text{ J/mol}) = -60\text{ J/mol}.$$
Dimensional check: mole fractions are dimensionless, leaving $\text{J/mol}$. Because the two components shift in opposite directions, $x_1 \Delta \mu_1 + x_2 \Delta \mu_2 = 0.25(180) + 0.75(-60) = 45 - 45 = 0$.

## Limiting cases and validity

In the dilute solute limit $x_1 \to 0$ ($x_2 \to 1$), a change in solute concentration alters $\mu_1 \sim RT \ln x_1$ strongly while $\Delta \mu_2 \approx -x_1 \Delta \mu_1 \to 0$, yielding Raoult's law for the solvent from Henry's law for the solute. For nanoscopic droplets or self-gravitating bodies where surface energy ($\propto N^{2/3}$) or long-range gravitational energy ($\propto N^2$) is non-negligible, $U$ fails to be degree-1 homogeneous and the standard Gibbs-Duhem equation requires surface-tension or field corrections.

### Common mistake

Writing $U = TS - PV + \mu N$ and forgetting that it is an *integrated* relation from extensivity can tempt students to drop $S\,dT - V\,dP + N\,d\mu$ when differentiating $U$. In fact, it is precisely the vanishing of that extra combination that produces the Gibbs-Duhem constraint.

## Related concepts

This lesson builds on Chemical potential and diffusive equilibrium. It prepares directly for Phase coexistence and Gibbs phase rule.
