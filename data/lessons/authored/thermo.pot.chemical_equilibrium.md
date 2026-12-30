# Law of mass action in chemical thermodynamics

When reacting gases or solutes reach chemical equilibrium at constant temperature and pressure, reactants do not vanish completely: instead, forward and reverse conversions balance at a composition that minimizes total Gibbs free energy. Minimizing $G$ with respect to the extent of reaction produces the **law of mass action**, fixing a single temperature-dependent equilibrium constant $K(T)$ that controls product yields across chemistry, combustion and astrophysics.

## Reaction Gibbs energy and equilibrium constant K

For a chemical reaction $\sum_i \nu_i A_i = 0$ (with $\nu_i > 0$ for products and $\nu_i < 0$ for reactants), the reaction Gibbs energy is $\Delta_r G = \sum_i \nu_i \mu_i = \Delta_r G^0 + RT \ln Q$, where $Q = \prod_i (P_i / P^0)^{\nu_i}$ is the reaction quotient. At equilibrium ($\Delta_r G = 0$, $Q = K$),
$$\Delta_r G^0 = -RT \ln K, \qquad K = \exp\!\left(-\frac{\Delta_r G^0}{RT}\right).$$
When $Q < K$, $\Delta_r G < 0$ and the reaction proceeds forward; when $Q > K$, it proceeds in reverse.

## Law of mass action for gas-phase partial pressures

For an ideal gas mixture at equilibrium, the pressure equilibrium constant $K_p$ satisfies the **law of mass action**:
$$K_p(T) = \prod_i \left(\frac{P_i}{P^0}\right)^{\nu_i}.$$
If total pressure changes at fixed $T$, partial pressures $P_i = x_i P$ shift according to Le Chatelier's principle whenever $\Delta \nu = \sum_i \nu_i \neq 0$.

## Van 't Hoff temperature dependence of K

Differentiating $\ln K = -\Delta_r G^0/(RT) = -\Delta_r H^0/(RT) + \Delta_r S^0/R$ with respect to $T$ yields the **van 't Hoff equation**:
$$\frac{d(\ln K)}{dT} = \frac{\Delta_r H^0}{R T^2} \implies \ln\!\left(\frac{K_2}{K_1}\right) = -\frac{\Delta_r H^0}{R}\left(\frac{1}{T_2} - \frac{1}{T_1}\right).$$
Raising $T$ increases $K$ for endothermic reactions ($\Delta_r H^0 > 0$) and decreases $K$ for exothermic reactions ($\Delta_r H^0 < 0$).

## Definition

The **extent of reaction** $\xi$ ($\text{mol}$) tracks composition changes via $dn_i = \nu_i\,d\xi$. **Standard reaction Gibbs energy** $\Delta_r G^0 = \sum_i \nu_i \mu_i^0(T)$ and **standard reaction enthalpy** $\Delta_r H^0$ have SI units $\text{J/mol}$, while the **thermodynamic equilibrium constant** $K$ and reaction quotient $Q$ are strictly dimensionless (referenced to standard pressure $P^0 = 10^5\text{ Pa}$).

## Derivation

At fixed $T$ and $P$, the total Gibbs differential for a reacting mixture is $dG = \sum_i \mu_i\,dn_i = \left(\sum_i \nu_i \mu_i\right) d\xi$. Equilibrium requires $(\partial G/\partial \xi)_{T,P} = \sum_i \nu_i \mu_i = 0$. Substituting the ideal-gas chemical potential $\mu_i = \mu_i^0(T) + RT \ln(P_i / P^0)$ yields
$$\sum_i \nu_i \mu_i^0(T) + RT \sum_i \nu_i \ln\!\left(\frac{P_i}{P^0}\right) = 0 \implies \Delta_r G^0 + RT \ln\prod_i \left(\frac{P_i}{P^0}\right)^{\nu_i} = 0.$$
Exponentiating gives $\prod_i (P_i/P^0)^{\nu_i} = \exp(-\Delta_r G^0/(RT)) \equiv K(T)$. Applying the Gibbs-Helmholtz identity $\partial(\Delta_r G^0/T)/\partial T = -\Delta_r H^0/T^2$ immediately produces $d(\ln K)/dT = \Delta_r H^0/(RT^2)$.

## Worked example

Consider the gas dissociation $A_2(g) \rightleftharpoons 2A(g)$ with $K_p = 4.0$ at $T = 500\text{ K}$ (referenced to $P^0 = 1.0\text{ bar}$). Find $\Delta_r G^0$, and find the equilibrium partial pressure $P_A$ if $P_{A_2} = 0.25\text{ bar}$.

Using $R = 8.314\text{ J/(mol}\cdot\text{K)}$ and $\ln 4 \approx 1.3863$:
$$\Delta_r G^0 = -RT\ln K_p = -(8.314)(500)(1.3863) = -5763\text{ J/mol} = -5.76\text{ kJ/mol}.$$
By the law of mass action, $K_p = (P_A/P^0)^2 / (P_{A_2}/P^0)$:
$$\left(\frac{P_A}{P^0}\right)^2 = K_p \left(\frac{P_{A_2}}{P^0}\right) = 4.0 \times 0.25 = 1.00 \implies P_A = 1.00\text{ bar}.$$
Dimensional check: $P_i/P^0$ is dimensionless, matching dimensionless $K_p$ and $RT$ yields $\text{J/mol}$ for $\Delta_r G^0$.

## Limiting cases and validity

When $\Delta_r G^0 \ll -RT$, $K \gg 1$ and equilibrium lies overwhelmingly toward products; when $\Delta_r G^0 \gg +RT$, $K \ll 1$ and almost no product forms. When $\Delta \nu = 0$ (equal moles of gas on both sides, as in $\text{H}_2 + \text{I}_2 \rightleftharpoons 2\text{HI}$), changing total pressure leaves equilibrium mole fractions invariant. For high-pressure real gases or concentrated ionic solutions, partial pressures must be replaced by fugacities or activities to account for intermolecular interactions.

### Common mistake

Thinking that $\Delta_r G^0 = 0$ at chemical equilibrium confuses the *standard* reaction Gibbs energy $\Delta_r G^0$ with the *actual* reaction Gibbs energy $\Delta_r G$. At equilibrium $\Delta_r G = 0$, whereas $\Delta_r G^0 = -RT \ln K$ is nonzero whenever $K \neq 1$.

## Related concepts

This lesson builds on Chemical potential and diffusive equilibrium.
