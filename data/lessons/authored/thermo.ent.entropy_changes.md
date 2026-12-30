# Entropy calculation for ideal gases and mixing

Because entropy $S$ is a state function, we can compute $\Delta S$ between any two equilibrium states by choosing the simplest reversible path connecting them — even if the real physical process is an abrupt free expansion or irreversible mixing. Integrating $dS = \delta Q_{\text{rev}}/T$ for ideal gases and constant-heat-capacity bodies yields closed-form logarithmic formulas that govern chemical mixing, thermal equilibration and engine analysis.

## Ideal gas entropy change with temperature and volume

For $n$ moles of an ideal gas with constant molar heat capacities $C_V$ and $C_P = C_V + R$, the entropy change between states $(T_1, V_1, P_1)$ and $(T_2, V_2, P_2)$ is
$$\Delta S = n C_V \ln\!\left(\frac{T_2}{T_1}\right) + n R \ln\!\left(\frac{V_2}{V_1}\right) = n C_P \ln\!\left(\frac{T_2}{T_1}\right) - n R \ln\!\left(\frac{P_2}{P_1}\right).$$
These equations hold even for irreversible processes (such as Joule free expansion, where $T_2 = T_1$ gives $\Delta S = nR \ln(V_2/V_1) > 0$).

## Isobaric and isochoric entropy integrals

For an incompressible solid or liquid with constant heat capacity $C$ heated from $T_1$ to $T_2$,
$$\Delta S = \int_{T_1}^{T_2} \frac{C\,dT}{T} = C \ln\!\left(\frac{T_2}{T_1}\right).$$
When two identical bodies of heat capacity $C$ initially at $T_1$ and $T_2$ equilibrate adiabatically at $T_f = (T_1 + T_2)/2$, the total entropy change is $\Delta S_{\text{tot}} = C \ln[T_f^2 / (T_1 T_2)] \ge 0$ by the AM-GM inequality.

## Entropy of mixing for distinct ideal gases

When distinct ideal gases with mole numbers $n_1, \dots, n_k$ at the same initial $T$ and $P$ mix isothermally into a combined volume $V = \sum V_i$, each species expands from $V_i$ to $V$ (mole fraction $x_i = n_i / n_{\text{tot}} = V_i / V$), producing
$$\Delta S_{\text{mix}} = -R \sum_{i=1}^k n_i \ln x_i > 0.$$
For equal moles ($n_1 = n_2 = n$, $x_1 = x_2 = 1/2$), $\Delta S_{\text{mix}} = 2nR \ln 2$.

## Definition

**Entropy change** $\Delta S = S_2 - S_1$ ($\text{J/K}$; dimension $\text{M L}^2\text{T}^{-2}\Theta^{-1}$) is evaluated via $\int_1^2 \delta Q_{\text{rev}}/T$, with mole fraction $x_i = n_i / \sum_j n_j$ dimensionless and $R = 8.314\text{ J/(mol}\cdot\text{K)}$. Sign convention: $\Delta U = Q - W$ with $W = \int P\,dV$.

## Derivation

Start from the first law for a reversible step of an ideal gas: $\delta Q_{\text{rev}} = dU + P\,dV = n C_V\,dT + (nRT/V)\,dV$. Dividing by $T$ gives the exact differential
$$dS = \frac{\delta Q_{\text{rev}}}{T} = n C_V \frac{dT}{T} + n R \frac{dV}{V}.$$
Integrating from $(T_1, V_1)$ to $(T_2, V_2)$ for constant $C_V$ immediately yields $\Delta S = n C_V \ln(T_2/T_1) + n R \ln(V_2/V_1)$. Substituting $V_2/V_1 = (T_2/T_1)(P_1/P_2)$ and $C_V + R = C_P$ transforms it into the $(T, P)$ form:
$$\Delta S = n(C_V + R)\ln\!\left(\frac{T_2}{T_1}\right) - nR\ln\!\left(\frac{P_2}{P_1}\right) = n C_P \ln\!\left(\frac{T_2}{T_1}\right) - nR\ln\!\left(\frac{P_2}{P_1}\right).$$

## Worked example

Two moles ($n = 2.0\text{ mol}$) of a monatomic ideal gas ($C_V = \frac{3}{2}R$) expand from $T_1 = 300\text{ K}$, $V_1 = 0.020\text{ m}^3$ to $T_2 = 600\text{ K}$, $V_2 = 0.040\text{ m}^3$. Calculate $\Delta S$ using $R = 8.314\text{ J/(mol}\cdot\text{K)}$ and $\ln 2 \approx 0.69315$.

Substitute into the $(T, V)$ entropy formula:
$$\Delta S = n C_V \ln\!\left(\frac{600}{300}\right) + n R \ln\!\left(\frac{0.040}{0.020}\right) = n\left(\frac{3}{2}R + R\right)\ln 2 = 2.0 \times \frac{5}{2}(8.314) \times 0.69315 = 28.81\text{ J/K}.$$
Dimensional check: $\text{mol}\cdot[\text{J/(mol}\cdot\text{K)}]\cdot 1 = \text{J/K}$. Note that $P_2/P_1 = (T_2/T_1)(V_1/V_2) = 1$, so the $(T, P)$ formula gives $n C_P \ln 2 = 2.0 \times \frac{5}{2}R \ln 2 = 28.81\text{ J/K}$, confirming path independence.

## Limiting cases and validity

For a reversible adiabatic process, $T_2/T_1 = (V_1/V_2)^{\gamma - 1}$, so $\Delta S = n C_V \ln[(V_1/V_2)^{R/C_V}] + n R \ln(V_2/V_1) = 0$, confirming isentropic behavior. For isothermal compression ($T_2 = T_1$, $V_2 < V_1$), $\Delta S < 0$ for the gas while the surroundings gain at least $|\Delta S|$. For identical gases separated by a partition at equal $T$ and $P$, removing the partition is reversible and produces $\Delta S_{\text{mix}} = 0$ (the Gibbs paradox resolution requires quantum indistinguishability).

### Common mistake

Applying $\Delta S_{\text{mix}} = -R \sum n_i \ln x_i$ to two chambers holding the *same* gas at equal $T$ and $P$ falsely predicts positive mixing entropy upon removing a barrier. The mixing formula applies only to distinguishable species (or distinct initial pressures/temperatures).

## Related concepts

This lesson builds on Clausius inequality and thermodynamic entropy and Heat capacities at constant volume and pressure. It leads directly to Irreversible entropy production and lost work, Nernst heat theorem and the third law and Microstates, multiplicity and Boltzmann entropy.
