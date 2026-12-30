# Kinetic theory of ideal gas pressure and temperature

Macroscopic gas pressure feels smooth and continuous, yet microscopically it arises from billions of molecules slamming elastically against the container walls every second. Kinetic theory connects Newtonian mechanics of point particles directly to thermodynamics, showing that temperature is proportional to average molecular translational kinetic energy and deriving the ideal gas law from first principles. This picture applies to dilute classical gases where collision durations are negligible compared to free flight times.

## Momentum transfer and kinetic pressure

For $N$ identical point molecules of mass $m$ moving isotropically inside volume $V$ with mass density $\rho = Nm/V$ and mean-square speed $\langle v^2 \rangle = v_{\text{rms}}^2$, pressure equals
$$P = \frac{1}{3}\frac{N}{V}m\langle v^2 \rangle = \frac{1}{3}\rho v_{\text{rms}}^2 = \frac{2}{3}\frac{U_{\text{tr}}}{V}.$$

## Average translational kinetic energy and temperature

Matching $P = \frac{2}{3}(N/V)\langle K \rangle$ against the ideal gas law $PV = Nk_B T$ identifies absolute temperature with average translational kinetic energy:
$$\langle K \rangle = \frac{1}{2}m v_{\text{rms}}^2 = \frac{3}{2}k_B T, \qquad U_{\text{tr}} = \frac{3}{2}nRT.$$
At equal temperature, light helium atoms and heavy xenon atoms have the exact same mean translational kinetic energy.

## Root-mean-square speed and effusion scaling

Solving $\frac{1}{2}m v_{\text{rms}}^2 = \frac{3}{2}k_B T$ gives the **root-mean-square speed** in molecular or molar form ($M = N_A m$ in $\text{kg/mol}$):
$$v_{\text{rms}} = \sqrt{\frac{3 k_B T}{m}} = \sqrt{\frac{3 R T}{M}}.$$
Consequently, effusion rates and rms speeds of two gases at identical $T$ scale inversely as $\sqrt{M_2/M_1}$ (Graham's law).

## Definition

**Kinetic pressure** $P$ ($\text{Pa} = \text{N/m}^2$) is average normal momentum flux to a wall; **root-mean-square speed** $v_{\text{rms}} = \sqrt{\langle v^2 \rangle}$ has SI unit $\text{m/s}$; **Boltzmann's constant** is $k_B = 1.381 \times 10^{-23}\text{ J/K}$ and $R = 8.314\text{ J/(mol}\cdot\text{K)}$. Standard work sign convention $\Delta U = Q - W$ with $W = \int P\,dV$ applies.

## Derivation

Consider a cubic box of side $L$ and volume $V = L^3$. A molecule with velocity component $v_x$ hits the right wall ($x = L$) elastically, imparting impulse $\Delta p_x = 2m v_x$ to the wall. The round-trip time between collisions with that wall is $\Delta t = 2L/v_x$, so its average force is $F_i = \Delta p_x / \Delta t = m v_{x,i}^2 / L$. Summing over all $N$ molecules and dividing by wall area $L^2$ gives
$$P = \frac{1}{L^2}\sum_{i=1}^N \frac{m v_{x,i}^2}{L} = \frac{N m}{V}\langle v_x^2 \rangle.$$
By isotropy, $\langle v_x^2 \rangle = \langle v_y^2 \rangle = \langle v_z^2 \rangle = \frac{1}{3}\langle v^2 \rangle$, yielding $P = \frac{1}{3}(N/V)m\langle v^2 \rangle$. Setting $PV = Nk_B T$ directly yields $\frac{1}{2}m\langle v^2 \rangle = \frac{3}{2}k_B T$.

## Worked example

Find $v_{\text{rms}}$ for oxygen gas ($\text{O}_2$, $M = 0.0320\text{ kg/mol}$) at $T = 300\text{ K}$ and find the pressure of a gas with density $\rho = 1.20\text{ kg/m}^3$ at $v_{\text{rms}} = 500\text{ m/s}$.

Using $R = 8.314\text{ J/(mol}\cdot\text{K)}$:
$$v_{\text{rms}} = \sqrt{\frac{3(8.314)(300)}{0.0320}} = \sqrt{2.338 \times 10^5} = 483.6\text{ m/s}.$$
For the pressure:
$$P = \frac{1}{3}\rho v_{\text{rms}}^2 = \frac{1}{3}(1.20\text{ kg/m}^3)(500\text{ m/s})^2 = 1.00 \times 10^5\text{ Pa} = 100\text{ kPa}.$$
Dimensional check: $\sqrt{(\text{kg}\cdot\text{m}^2/\text{s}^2)/\text{kg}} = \text{m/s}$, and $(\text{kg/m}^3)(\text{m}^2/\text{s}^2) = \text{N/m}^2 = \text{Pa}$.

## Limiting cases and validity

As $T \to 0\text{ K}$, classical $v_{\text{rms}} \to 0$, though quantum zero-point motion keeps fermion speeds finite in degenerate gases. At ultra-relativistic temperatures ($k_B T \gg mc^2$), $E = pc$ changes the pressure-energy relation from $P = \frac{2}{3}u$ to $P = \frac{1}{3}u$. At high density, intermolecular potentials contribute virial pressure beyond kinetic momentum transfer.

### Common mistake

Substituting molar mass in grams per mole (such as 32 instead of $0.032\text{ kg/mol}$) into $\sqrt{3RT/M}$ underestimates $v_{\text{rms}}$ by a factor of $\sqrt{1000} \approx 31.6$. Always convert $M$ to $\text{kg/mol}$.

## Related concepts

This lesson builds on Ideal gas equation of state and Elastic collisions in one and two dimensions. It prepares directly for Maxwell-Boltzmann speed distribution.
