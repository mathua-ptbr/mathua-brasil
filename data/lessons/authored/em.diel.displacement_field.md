# Electric displacement D and linear dielectrics

Because bound charges in a dielectric depend on the very electric field they help create, solving electrostatics in matter by tracking $\rho_f$ and $\rho_b$ separately can become circular. Introducing the auxiliary electric displacement field $\mathbf{D} = \varepsilon_0 \mathbf{E} + \mathbf{P}$ neatly absorbs the bound charge density into the field definition so that Gauss's law for $\mathbf{D}$ responds solely to free charges controlled by batteries and electrodes. In linear, isotropic, homogeneous dielectrics, $\mathbf{P}$ is proportional to $\mathbf{E}$, so $\mathbf{D} = \varepsilon \mathbf{E}$ simply rescales vacuum electrostatics by the dielectric constant $\kappa = \varepsilon/\varepsilon_0$.

## Electric displacement and permittivity in linear dielectrics

In a linear isotropic dielectric, polarization follows the total macroscopic electric field linearly: $\mathbf{P} = \varepsilon_0 \chi_e \mathbf{E}$, where $\chi_e \ge 0$ is the dimensionless electric susceptibility. Substituting into $\mathbf{D} = \varepsilon_0\mathbf{E} + \mathbf{P}$ yields
$$\mathbf{D} = \varepsilon_0(1 + \chi_e)\mathbf{E} = \varepsilon_0 \kappa \mathbf{E} = \varepsilon \mathbf{E},$$
where $\kappa = \varepsilon_r = 1 + \chi_e$ is the relative permittivity (dielectric constant) and $\varepsilon = \kappa\varepsilon_0$ is the absolute permittivity.

## Polarization and electric susceptibility

Given the electric field $E$ and dielectric constant $\kappa$ (or susceptibility $\chi_e = \kappa - 1$), the induced polarization magnitude is
$$P = \varepsilon_0 \chi_e E = \varepsilon_0(\kappa - 1)E = \frac{\kappa - 1}{\kappa} D.$$
Notice that the ratio $P/D = (\kappa - 1)/\kappa$ approaches 0 in vacuum ($\kappa = 1$) and approaches 1 in very high-$\kappa$ ceramics, where bound surface charge almost completely screens the free electrode charge.

## Free-charge Gauss law in a dielectric-filled capacitor

Gauss's law in matter takes the compact form
$$\oint_S \mathbf{D} \cdot d\mathbf{A} = Q_{f,\text{enc}}, \qquad \nabla \cdot \mathbf{D} = \rho_f.$$
Between large parallel plates carrying free surface charge density $\pm \sigma_f$ and filled with a uniform linear dielectric $\kappa$, symmetry gives $D = \sigma_f$ independent of $\kappa$. Consequently, the electric field drops by a factor of $\kappa$ to $E = \sigma_f / (\varepsilon_0 \kappa)$; the induced bound surface density on the dielectric face is $\sigma_b = -\sigma_f(\kappa - 1)/\kappa$.

## Definition

The electric displacement field is defined universally (even in nonlinear or anisotropic media) as $\mathbf{D} = \varepsilon_0\mathbf{E} + \mathbf{P}$. Its SI unit is coulomb per square meter ($\text{C/m}^2$, dimension $\text{I}\cdot\text{T}\cdot\text{L}^{-2}$). Free volume charge density $\rho_f$ ($\text{C/m}^3$) includes all charges not bound to dielectric molecules, such as conduction charges on metal plates or implanted ions. Relative permittivity $\kappa = \varepsilon/\varepsilon_0$ and electric susceptibility $\chi_e = \kappa - 1$ are dimensionless positive quantities ($\kappa \ge 1$ in static equilibrium).

## Derivation

Start from the exact microscopic Gauss law containing total charge density $\rho = \rho_f + \rho_b$:
$$\nabla \cdot \mathbf{E} = \frac{\rho_f + \rho_b}{\varepsilon_0}.$$
Substitute the bound volume charge density $\rho_b = -\nabla\cdot\mathbf{P}$:
$$\varepsilon_0 \nabla \cdot \mathbf{E} = \rho_f - \nabla \cdot \mathbf{P} \implies \nabla \cdot (\varepsilon_0 \mathbf{E} + \mathbf{P}) = \rho_f.$$
Defining $\mathbf{D} \equiv \varepsilon_0 \mathbf{E} + \mathbf{P}$ gives $\nabla\cdot\mathbf{D} = \rho_f$, and integrating over any closed volume via the divergence theorem produces $\oint_S \mathbf{D}\cdot d\mathbf{A} = Q_{f,\text{enc}}$. For a linear isotropic medium with $\mathbf{P} = \varepsilon_0\chi_e\mathbf{E}$, factoring $\mathbf{E}$ immediately yields $\mathbf{D} = \varepsilon_0(1 + \chi_e)\mathbf{E} = \kappa\varepsilon_0\mathbf{E}$.

## Worked example

A parallel-plate capacitor with gap $d = 2.0\text{ mm}$ holds free surface charge density $\sigma_f = 8.854 \times 10^{-7}\text{ C/m}^2$ on its plates and is filled with glass of dielectric constant $\kappa = 5.0$. Find $D$, $E$, $P$ and the potential difference $\Delta V$.

1. By Gauss's law for free charge, $D = \sigma_f = 8.854 \times 10^{-7}\text{ C/m}^2$.
2. Electric field inside glass (using $\varepsilon_0 = 8.854 \times 10^{-12}\text{ C}^2/(\text{N}\cdot\text{m}^2)$):
$$E = \frac{D}{\kappa\varepsilon_0} = \frac{8.854 \times 10^{-7}}{5.0 \times 8.854 \times 10^{-12}} = 2.0 \times 10^4\text{ V/m} = 20\text{ kV/m}.$$
3. Polarization magnitude:
$$P = \frac{\kappa - 1}{\kappa} D = \frac{4}{5}(8.854 \times 10^{-7}) = 7.083 \times 10^{-7}\text{ C/m}^2.$$
4. Voltage across the plates: $\Delta V = E d = (2.0 \times 10^4\text{ V/m})(2.0 \times 10^{-3}\text{ m}) = 40\text{ V}$.
Unit check: $D/(\kappa\varepsilon_0)$ has units $(\text{C/m}^2)/(\text{C}^2/(\text{N}\cdot\text{m}^2)) = \text{N/C} = \text{V/m}$.

## Limiting cases and validity

- **Vacuum limit ($\chi_e \to 0, \kappa \to 1$):** $\mathbf{P} = \mathbf{0}$ and $\mathbf{D} = \varepsilon_0 \mathbf{E}$, recovering standard vacuum electrostatics.
- **Curl non-vanishing caveat:** Unlike $\mathbf{E}$, $\nabla \times \mathbf{D} = \nabla \times \mathbf{P}$ is NOT generally zero at boundaries of finite dielectrics! Thus $\mathbf{D}$ is completely determined by $\rho_f$ alone only when symmetry guarantees $\nabla \times \mathbf{P} = \mathbf{0}$ everywhere.
- **Nonlinear and ferroelectric limits:** At very strong electric fields or in ferroelectrics, $\mathbf{P}(\mathbf{E})$ saturates or exhibits hysteresis, breaking linear proportionality $\mathbf{D} = \varepsilon\mathbf{E}$.

### Common mistake

Assuming $\mathbf{D}$ always equals the vacuum field times $\varepsilon_0$ for any dielectric shape; whenever a finite dielectric boundary breaks symmetry, $\nabla \times \mathbf{P} \neq \mathbf{0}$ alters $\mathbf{D}$ even though $\nabla\cdot\mathbf{D} = \rho_f$ still holds.

## Related concepts

This lesson builds on Dielectric polarization and bound charges and Gauss's law for electric flux. It provides the foundation for Electrostatic boundary conditions across dielectrics and Maxwell equations in integral form and media.
