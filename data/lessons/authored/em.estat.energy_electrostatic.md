# Electrostatic potential energy and field energy density

Assembling a configuration of charges from infinitely separated pieces requires mechanical work against electrostatic forces. That work is stored reversibly as electrostatic potential energy $U$, which can be recovered as kinetic energy if the charges are released. Remarkably, this assembly energy admits a second, completely local interpretation: it equals the volume integral of an energy density $u_E = \frac{1}{2}\varepsilon_0 E^2$ distributed wherever the electric field is nonzero. Viewing energy as stored in the field itself becomes indispensable in electrodynamics, where electromagnetic waves carry energy across empty space far from their sources.

## Assembly energy of discrete point charges

Bringing $N$ point charges $q_1, \dots, q_N$ from infinity to positions $\mathbf{r}_1, \dots, \mathbf{r}_N$ stores total electrostatic potential energy
$$U = \frac{1}{2}\sum_{i=1}^N \sum_{j \neq i} \frac{k_e q_i q_j}{r_{ij}} = \sum_{1 \le i < j \le N} \frac{k_e q_i q_j}{r_{ij}},$$
where $r_{ij} = |\mathbf{r}_i - \mathbf{r}_j|$. Each unordered pair appears exactly once, avoiding double-counting and omitting infinite point-charge self-energies ($i = j$).

## Electrostatic field energy density in vacuum

For any continuous charge distribution, the total stored electrostatic energy equals the integral of the local energy density over all space:
$$u_E = \frac{1}{2}\varepsilon_0 E^2, \qquad U = \int_{\text{all space}} \frac{1}{2}\varepsilon_0 E^2\,d\tau.$$
Because $E^2 \ge 0$, the field energy density is strictly nonnegative everywhere; doubling the electric field quadruples the stored energy per unit volume.

## Total field energy in a uniform-field region or charged shell

Inside a volume $\mathcal{V}$ with uniform electric field $E$, the stored field energy is $U = \frac{1}{2}\varepsilon_0 E^2 \mathcal{V}$. For a thin spherical conducting shell of radius $R$ carrying total charge $Q$, the field vanishes for $r < R$ and equals $Q/(4\pi\varepsilon_0 r^2)$ for $r > R$; integrating $u_E$ from $r = R$ to $\infty$ yields
$$U = \frac{k_e Q^2}{2R} = \frac{Q^2}{8\pi\varepsilon_0 R}.$$

## Definition

Electrostatic potential energy $U$ is the total quasi-static external work required to assemble a charge configuration from infinite mutual separation, measured in joules ($\text{J} = \text{kg}\cdot\text{m}^2/\text{s}^2$, dimension $\text{M}\cdot\text{L}^2\cdot\text{T}^{-2}$). The electric field energy density $u_E = \frac{1}{2}\varepsilon_0 |\mathbf{E}|^2$ has SI unit joule per cubic meter ($\text{J/m}^3$, dimension $\text{M}\cdot\text{L}^{-1}\cdot\text{T}^{-2}$). Sign convention: $U > 0$ for net repulsive assemblies (like charges pushed together) and $U < 0$ for bound attractive assemblies (opposite charges pulled together).

## Derivation

For a continuous charge distribution $\rho(\mathbf{r})$ with potential $V(\mathbf{r})$, assembling charge incrementally gives $U = \frac{1}{2}\int \rho V\,d\tau$. Substitute Gauss's law $\rho = \varepsilon_0 \nabla \cdot \mathbf{E}$ and apply the product rule $\nabla \cdot (V\mathbf{E}) = (\nabla V)\cdot\mathbf{E} + V(\nabla\cdot\mathbf{E})$ over a large sphere $\Omega$ of radius $R$ with boundary $\partial\Omega$:
$$U = \frac{\varepsilon_0}{2}\int_\Omega V(\nabla \cdot \mathbf{E})\,d\tau = \frac{\varepsilon_0}{2}\oint_{\partial\Omega} V\mathbf{E}\cdot d\mathbf{A} - \frac{\varepsilon_0}{2}\int_\Omega (\nabla V)\cdot\mathbf{E}\,d\tau.$$
Using $\mathbf{E} = -\nabla V$, the volume term becomes $+\frac{\varepsilon_0}{2}\int_\Omega E^2\,d\tau$. For any localized distribution, $V \sim 1/R$, $E \sim 1/R^2$ and $dA \sim R^2$, so the boundary integral decays as $1/R \to 0$ as $R \to \infty$. Thus $U = \frac{1}{2}\varepsilon_0 \int_{\text{all space}} E^2\,d\tau$.

## Worked example

Three point charges $q_1 = +2\,\mu\text{C}$, $q_2 = +3\,\mu\text{C}$ and $q_3 = -4\,\mu\text{C}$ are placed at the vertices of an equilateral triangle of side $a = 0.30\text{ m}$. Find the total assembly energy $U$ using $k_e = 9 \times 10^9\text{ N}\cdot\text{m}^2/\text{C}^2$.

1. Sum over the three distinct pairs $(1,2)$, $(1,3)$ and $(2,3)$:
$$q_1 q_2 + q_1 q_3 + q_2 q_3 = \bigl((2)(3) + (2)(-4) + (3)(-4)\bigr)\times 10^{-12}\text{ C}^2 = (6 - 8 - 12)\times 10^{-12} = -14 \times 10^{-12}\text{ C}^2.$$
2. Multiply by $k_e / a$:
$$U = \frac{(9 \times 10^9)(-14 \times 10^{-12})}{0.30} = \frac{-0.126}{0.30} = -0.42\text{ J}.$$
Unit check: $(\text{N}\cdot\text{m}^2/\text{C}^2)\cdot\text{C}^2/\text{m} = \text{N}\cdot\text{m} = \text{J}$. The negative sign shows net work is extracted as the charges come together.

## Limiting cases and validity

- **Point-charge self-energy divergence ($R \to 0$):** In $U = k_e Q^2/(2R)$, shrinking a charged shell to a mathematical point sends $U \to \infty$. Thus the continuous integral $\int \frac{1}{2}\varepsilon_0 E^2\,d\tau$ is strictly positive and includes self-energy, whereas the discrete pair sum omits self-energy and can be negative.
- **Superposition non-additivity:** Because $u_E \propto |\mathbf{E}_1 + \mathbf{E}_2|^2 = E_1^2 + E_2^2 + 2\mathbf{E}_1\cdot\mathbf{E}_2$, electrostatic energy does NOT superpose linearly; the cross term $\varepsilon_0 \int \mathbf{E}_1\cdot\mathbf{E}_2\,d\tau$ is precisely the mutual interaction energy.

### Common mistake

Double-counting pairs when computing $U = \sum_{i<j} k_e q_i q_j / r_{ij}$ by forgetting the factor of $\frac{1}{2}$ in $\frac{1}{2}\sum_i q_i V_i$, or assuming the field energy of two overlapping fields equals $U_1 + U_2$ without the cross term.

## Related concepts

This lesson builds on Electric potential and conservative electrostatic fields and Mechanical work and the work-energy theorem. It provides the foundation for Capacitance and capacitor networks and Poynting vector and electromagnetic energy balance.
