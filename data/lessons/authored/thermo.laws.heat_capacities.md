# Heat capacities at constant volume and pressure

Adding the same amount of heat to different substances produces vastly different temperature rises, and even for the same substance the temperature rise depends on whether volume or pressure is held fixed. Heat capacity quantifies this thermal inertia as a path-dependent derivative of heat with respect to temperature. For an ideal gas, heating at constant pressure always requires more heat per kelvin than heating at constant volume because the expanding gas also performs mechanical work.

## Isochoric and isobaric heat transfer

For $n$ moles of a substance with temperature-independent molar heat capacities $C_V$ and $C_P$, heating at constant volume ($W = 0$) and at constant pressure ($P = \text{const}$) transfer heat
$$Q_V = n C_V \Delta T = \Delta U, \qquad Q_P = n C_P \Delta T.$$
For an ideal gas, $U$ depends only on $T$, so $\Delta U = n C_V \Delta T$ holds for *every* process, even when volume changes.

## Mayer relation and adiabatic index

For any ideal gas, the difference between molar heat capacities at constant pressure and constant volume equals the universal gas constant, known as **Mayer's relation**:
$$C_P - C_V = R.$$
The dimensionless **adiabatic index** (heat capacity ratio) is $\gamma = C_P / C_V > 1$. Combining these two equations gives
$$C_V = \frac{R}{\gamma - 1}, \qquad C_P = \frac{\gamma R}{\gamma - 1}.$$
At room temperature, a monatomic ideal gas has $C_V = \frac{3}{2}R$, $C_P = \frac{5}{2}R$, $\gamma = 5/3$, while a rigid diatomic ideal gas has $C_V = \frac{5}{2}R$, $C_P = \frac{7}{2}R$, $\gamma = 7/5$.

## Calorimetric thermal mixing

When two bodies with total heat capacities $C_1$ and $C_2$ at initial temperatures $T_1$ and $T_2$ are placed in thermal contact inside an adiabatic calorimeter ($Q_{\text{ext}} = 0$, $W = 0$), energy conservation demands $C_1(T_f - T_1) + C_2(T_f - T_2) = 0$, giving the weighted average
$$T_f = \frac{C_1 T_1 + C_2 T_2}{C_1 + C_2}.$$

## Definition

The **heat capacity at constant volume** is $C_V^{\text{tot}} = (\partial U/\partial T)_V$ and the **heat capacity at constant pressure** is $C_P^{\text{tot}} = (\partial H/\partial T)_P$ (SI unit: $\text{J/K}$; dimension $\text{M L}^2\text{T}^{-2}\Theta^{-1}$). Dividing by $n$ gives molar heat capacities $C_V, C_P$ in $\text{J/(mol}\cdot\text{K)}$; dividing by mass $m$ gives specific heats $c_V, c_P$ in $\text{J/(kg}\cdot\text{K)}$. Sign convention: $\Delta U = Q - W$ with $W = \int P\,dV$.

## Derivation

Start from the first law $dU = \delta Q - P\,dV$ and treat $U = U(T, V)$ as a function of $T$ and $V$:
$$\delta Q = \left(\frac{\partial U}{\partial T}\right)_V dT + \left[\left(\frac{\partial U}{\partial V}\right)_T + P\right] dV.$$
At constant volume ($dV = 0$), $(\delta Q / dT)_V = (\partial U / \partial T)_V = n C_V$. At constant pressure, dividing by $dT$ gives
$$n C_P = n C_V + \left[\left(\frac{\partial U}{\partial V}\right)_T + P\right]\left(\frac{\partial V}{\partial T}\right)_P.$$
For an ideal gas, Joule's free-expansion result gives $(\partial U / \partial V)_T = 0$ and $PV = nRT$ gives $(\partial V / \partial T)_P = nR/P$. Substituting yields $n C_P = n C_V + P(nR/P) = n C_V + nR$, so $C_P - C_V = R$.

## Worked example

A sample of $n = 3.0\text{ mol}$ of a diatomic ideal gas ($C_V = \frac{5}{2}R$) is heated at constant pressure by $\Delta T = 40\text{ K}$, with $R = 8.314\text{ J/(mol}\cdot\text{K)}$. Find $C_P$, the heat absorbed $Q_P$, the internal energy change $\Delta U$ and the work $W$.

By Mayer's relation, $C_P = C_V + R = \frac{7}{2}R = 29.099\text{ J/(mol}\cdot\text{K)}$. Thus:
$$Q_P = n C_P \Delta T = 3.0 \times 29.099 \times 40 = 3491.9\text{ J},$$
$$\Delta U = n C_V \Delta T = 3.0 \times (2.5 \times 8.314) \times 40 = 2494.2\text{ J},$$
$$W = Q_P - \Delta U = n R \Delta T = 3.0 \times 8.314 \times 40 = 997.7\text{ J}.$$
Dimensional check: $\text{mol}\cdot[\text{J/(mol}\cdot\text{K)}]\cdot\text{K} = \text{J}$, and $2494.2 + 997.7 = 3491.9\text{ J}$ verifies the first law.

## Limiting cases and validity

For incompressible liquids and solids where thermal expansion is tiny ($\Delta V \approx 0$), $C_P \approx C_V$ closely, unlike gases. As $T \to 0\text{ K}$, quantum mechanics forces both $C_V \to 0$ and $C_P \to 0$ in accordance with the third law, breaking the constant-heat-capacity assumption. At very high temperatures in polyatomic gases, vibrational modes activate and $C_V(T)$ rises in steps.

### Common mistake

Using $\Delta U = n C_P \Delta T$ for a constant-pressure ideal-gas process confuses enthalpy change ($Q_P = \Delta H$) with internal energy change. For an ideal gas, $\Delta U = n C_V \Delta T$ always, regardless of whether the process is isobaric, isochoric or adiabatic.

## Related concepts

This lesson builds on Heat, internal energy and the first law and Partial derivatives. It connects directly to Adiabatic processes and polytropic relations, Enthalpy and Joule-Thomson throttling, Entropy calculation for ideal gases and mixing, Response functions and thermodynamic identities and Equipartition theorem and its quantum failure.
