# Chemical potential and diffusive equilibrium

Just as temperature governs the direction of heat flow and pressure governs mechanical expansion, **chemical potential** $\mu$ governs the flow of particles across permeable boundaries, phase interfaces and chemical reactions. Whenever two systems at the same temperature can exchange particles, matter moves spontaneously from higher $\mu$ to lower $\mu$ until their chemical potentials equalize. For a single-component substance, $\mu$ is simply the Gibbs free energy per particle (or per mole).

## Chemical potential of an ideal gas

Because $(\partial \mu / \partial P)_T = v = RT/P$ for one mole of an ideal gas, integrating at fixed temperature from a reference pressure $P^0$ to pressure $P$ yields
$$\mu(T, P) = \mu^0(T) + RT \ln\!\left(\frac{P}{P^0}\right) = \mu^0(T) + RT \ln\!\left(\frac{n_{\text{num}}}{n_{\text{num}}^0}\right).$$
Higher density or partial pressure raises $\mu$, driving particles to diffuse into lower-density regions.

## Diffusive equilibrium and particle flow direction

Consider two subsystems at equal temperature $T$ exchanging $\delta N$ particles from subsystem 1 to subsystem 2 ($\delta N_2 = -\delta N_1 = \delta N$). At fixed $(T, V)$ or $(T, P)$, the free-energy change is
$$dG = \mu_1\,dN_1 + \mu_2\,dN_2 = (\mu_2 - \mu_1)\,dN \le 0.$$
Thus spontaneous flow ($dN > 0$ from 1 to 2) occurs whenever $\mu_1 > \mu_2$, and diffusive equilibrium requires $\mu_1 = \mu_2$.

## Barometric and external-field equilibrium

In a static external potential $U_{\text{ext}}(\mathbf{r})$ (such as gravity $mgz$ or electrostatic potential $q\phi$), equilibrium requires the *total* chemical potential $\mu_{\text{tot}}(\mathbf{r}) = \mu_{\text{int}}(\mathbf{r}) + U_{\text{ext}}(\mathbf{r})$ to be spatially uniform. For an isothermal ideal gas under uniform gravity,
$$k_B T \ln\!\left(\frac{P(z)}{P_0}\right) + m g z = 0 \implies P(z) = P_0 \exp\!\left(-\frac{mgz}{k_B T}\right).$$

## Definition

**Chemical potential** $\mu$ is the intensive conjugate to particle count $N$ (SI unit: $\text{J}$ per particle, or $\text{J/mol}$ when conjugate to moles $n$; dimension $\text{M L}^2\text{T}^{-2}$ or $\text{M L}^2\text{T}^{-2}\text{N}^{-1}$). It satisfies four equivalent definitions:
$$\mu = \left(\frac{\partial U}{\partial N}\right)_{S,V} = \left(\frac{\partial H}{\partial N}\right)_{S,P} = \left(\frac{\partial F}{\partial N}\right)_{T,V} = \left(\frac{\partial G}{\partial N}\right)_{T,P}.$$

## Derivation

From the fundamental entropy differential $dS = \frac{1}{T}dU + \frac{P}{T}dV - \frac{\mu}{T}dN$, consider an isolated system split into two rigid chambers (fixed $V_1, V_2$) separated by a diathermal, particle-permeable membrane so $U_1 + U_2 = U_{\text{tot}}$ and $N_1 + N_2 = N_{\text{tot}}$. Maximizing total entropy $S_{\text{tot}} = S_1 + S_2$ yields
$$dS_{\text{tot}} = \left(\frac{1}{T_1} - \frac{1}{T_2}\right)dU_1 - \left(\frac{\mu_1}{T_1} - \frac{\mu_2}{T_2}\right)dN_1 = 0.$$
Setting both coefficients to zero gives $T_1 = T_2 = T$ and $\mu_1 = \mu_2$. When $T_1 = T_2 = T$ but $\mu_1 \neq \mu_2$, $dS_{\text{tot}} = (\mu_1 - \mu_2)\,dN_2 / T \ge 0$, proving that particles flow from higher $\mu$ to lower $\mu$.

## Worked example

An ideal gas at $T = 300\text{ K}$ ($R = 8.314\text{ J/(mol}\cdot\text{K)}$) is compressed isothermally from $P_1 = 100\text{ kPa}$ to $P_2 = 400\text{ kPa}$. Compute the molar chemical potential change $\Delta \mu$. Also compute the height $z$ at which isothermal nitrogen ($M = 0.028\text{ kg/mol}$, $g = 9.8\text{ m/s}^2$) drops to $1/e$ of its sea-level pressure at $300\text{ K}$.

Using $\ln 4 = 2\ln 2 \approx 1.3863$:
$$\Delta \mu = RT\ln\!\left(\frac{P_2}{P_1}\right) = (8.314)(300)\ln 4 = 2494.2 \times 1.3863 = 3458\text{ J/mol}.$$
For the barometric scale height $H = RT/(Mg)$ where $P(H) = P_0 e^{-1}$:
$$H = \frac{RT}{Mg} = \frac{8.314 \times 300}{0.028 \times 9.8} = \frac{2494.2}{0.2744} = 9090\text{ m} \approx 9.09\text{ km}.$$
Dimensional check: $[\text{J/(mol}\cdot\text{K)}]\cdot\text{K} / [(\text{kg/mol})(\text{m/s}^2)] = (\text{kg}\cdot\text{m}^2/\text{s}^2)/(\text{kg}\cdot\text{m/s}^2) = \text{m}$.

## Limiting cases and validity

In the dilute classical limit ($P \to 0$ at fixed $T$), $\mu(T, P) \to -\infty$, reflecting the huge entropy gain of adding a particle to an almost empty box. In the dense or quantum degenerate limit, classical ideal-gas $\mu$ breaks down: fermions push $\mu$ positive up to the Fermi energy $\varepsilon_F > 0$, while ideal bosons obey $\mu \le 0$.

### Common mistake

Assuming chemical potential is always positive or thinking that particles always diffuse toward lower concentration even in an external field overlooks external potential energy: in Earth's atmosphere or across a charged cell membrane, equilibrium equalizes $\mu_{\text{int}} + U_{\text{ext}}$, maintaining strong concentration gradients permanently.

## Related concepts

This lesson builds on Gibbs free energy and constant-T-P equilibrium. It leads directly to Extensivity and the Gibbs-Duhem relation, Law of mass action in chemical thermodynamics, Grand canonical ensemble and grand potential and Membrane potential, Nernst and Goldman equations.
