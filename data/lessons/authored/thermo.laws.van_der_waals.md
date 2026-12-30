# Real gases and the van der Waals equation

Real molecules are neither point masses nor completely non-interacting: at short distances their electron clouds repel strongly, while at intermediate distances induced dipoles attract one another. The van der Waals equation incorporates both microscopic mechanisms with two empirical constants, turning the ideal gas law into a minimal model that captures non-ideal compressibility and liquid-vapor condensation. It is accurate qualitatively across the fluid phase diagram and quantitatively at moderate densities.

## Excluded volume and attractive pressure corrections

For $n$ moles in container volume $V$ at temperature $T$, the van der Waals equation reads
$$\left(P + a\frac{n^2}{V^2}\right)(V - nb) = nRT, \qquad P = \frac{nRT}{V - nb} - a\frac{n^2}{V^2}.$$
Here $b$ (units $\text{m}^3/\text{mol}$) accounts for the excluded volume per mole unavailable to molecular centers, and $a$ (units $\text{Pa}\cdot\text{m}^6/\text{mol}^2$) measures the strength of pairwise attractions that pull wall-bound molecules inward, lowering the measured pressure by $a(n/V)^2$.

## Compressibility factor and deviation from ideality

In terms of molar volume $v = V/n$, the dimensionless compressibility factor $Z = Pv/(RT)$ measures departure from ideality ($Z = 1$ for an ideal gas):
$$Z = \frac{v}{v - b} - \frac{a}{RTv}.$$
When $Z < 1$, intermolecular attraction dominates and the gas is more compressible than an ideal gas; when $Z > 1$, excluded-volume repulsion dominates and the gas resists compression more strongly than an ideal gas.

## Second virial coefficient and Boyle temperature

At low density ($b/v \ll 1$), expanding $(1 - b/v)^{-1} = 1 + b/v + (b/v)^2 + \cdots$ casts $Z$ into the virial expansion
$$Z = 1 + \frac{B_2(T)}{v} + \frac{b^2}{v^2} + \cdots, \qquad B_2(T) = b - \frac{a}{RT}.$$
The **Boyle temperature** $T_B = a/(Rb)$ is the unique temperature where $B_2(T_B) = 0$, causing attraction and repulsion to cancel to first order in density.

## Definition

The **van der Waals equation of state** is $(P + a/v^2)(v - b) = RT$, where $P$ is pressure ($\text{Pa}$), $v = V/n$ is molar volume ($\text{m}^3/\text{mol}$), $T$ is absolute temperature ($\text{K}$), $a$ has SI units $\text{J}\cdot\text{m}^3/\text{mol}^2$ (dimension $\text{M L}^5\text{T}^{-2}\text{N}^{-2}$) and $b$ has SI units $\text{m}^3/\text{mol}$ (dimension $\text{L}^3\text{N}^{-1}$). The sign convention for work remains $W = \int P\,dV$.

## Derivation

Consider a gas of hard spheres of diameter $d$ with weak long-range attraction. For any pair of colliding spheres, the center of one cannot approach within distance $d$ of the other, excluding a sphere of volume $\frac{4}{3}\pi d^3 = 8 v_{\text{mol}}$ per pair or $4 v_{\text{mol}}$ per molecule. Multiplying by $N_A$ gives $b = 4 N_A v_{\text{mol}}$, replacing $V$ by free volume $V - nb$. Next, a molecule near the container wall experiences a net inward attractive force proportional to the bulk number density $n/V$. Because the flux of molecules striking the wall is also proportional to $n/V$, the momentum transfer per unit area and time decreases by an amount proportional to $(n/V)^2$, written $a(n/V)^2$. Combining both adjustments in $P_{\text{kin}} V_{\text{free}} = nRT$ yields $(P + a n^2 / V^2)(V - nb) = nRT$.

## Worked example

One mole of $\text{CO}_2$ ($a = 0.364\text{ Pa}\cdot\text{m}^6/\text{mol}^2$, $b = 4.27 \times 10^{-5}\text{ m}^3/\text{mol}$) occupies $v = 1.00 \times 10^{-3}\text{ m}^3/\text{mol}$ at $T = 300\text{ K}$ ($R = 8.314\text{ J/(mol}\cdot\text{K)}$). Compute its pressure $P$ and Boyle temperature $T_B$.

First compute the free molar volume $v - b = (1.00 - 0.0427) \times 10^{-3} = 9.573 \times 10^{-4}\text{ m}^3/\text{mol}$. Then
$$P = \frac{8.314 \times 300}{9.573 \times 10^{-4}} - \frac{0.364}{(1.00 \times 10^{-3})^2} = 2.605 \times 10^6\text{ Pa} - 0.364 \times 10^6\text{ Pa} = 2.241\text{ MPa}.$$
The ideal gas prediction would be $2.494\text{ MPa}$, so attraction lowers the pressure ($Z = 0.899 < 1$). The Boyle temperature is
$$T_B = \frac{a}{Rb} = \frac{0.364}{8.314 \times 4.27 \times 10^{-5}} = 1025\text{ K}.$$
Dimensional check: $(\text{Pa}\cdot\text{m}^6/\text{mol}^2) / [(\text{J/(mol}\cdot\text{K)})(\text{m}^3/\text{mol})] = \text{K}$ since $\text{Pa}\cdot\text{m}^3 = \text{J}$.

## Limiting cases and validity

In the dilute limit $v \gg b$ and $a/(vRT) \ll 1$, both correction terms vanish and the equation reduces smoothly to $Pv = RT$ with $Z \to 1$. In the high-temperature limit $T \gg T_B$, attraction becomes negligible relative to thermal energy and $Z \approx 1 + b/v > 1$. Below the critical temperature $T_c = 8a/(27Rb)$, the van der Waals isotherm develops an unphysical mechanical instability ($\partial P/\partial v > 0$) that must be replaced by a constant-pressure coexistence tie line via the Maxwell construction.

### Common mistake

Students frequently forget to convert $a$ and $b$ from liter-atmosphere tables into SI units ($\text{m}^3$ and $\text{Pa}$), causing factor-of-$10^3$ or $10^6$ errors in the pressure subtraction. Always check that $RT/(v - b)$ and $a/v^2$ carry identical pressure units before subtracting.

## Related concepts

This lesson builds on Ideal gas equation of state. It lays the groundwork for Phase diagrams, critical points and Maxwell construction.
