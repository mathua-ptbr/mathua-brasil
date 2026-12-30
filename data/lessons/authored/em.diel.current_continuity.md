# Electric current density and charge continuity

Electric charge is strictly conserved in every known physical process: charge can never be created or destroyed locally, only transported from one region to another. To express this local conservation law mathematically, we describe charge flow with the vector current density $\mathbf{J}(\mathbf{r}, t)$, which tracks both the direction of charge motion and the current crossing a unit perpendicular area. Integrating $\mathbf{J}$ over an open surface gives macroscopic current $I$, while taking its divergence relates outflow at a point directly to the rate at which local charge density $\rho$ drops. This continuity equation underpins circuit junction rules and forced Maxwell to add displacement current to Ampere's law.

## Current density, drift velocity and total current

When mobile carriers of number density $n$ (carriers per unit volume) and charge $q$ move with average drift velocity $\mathbf{v}_d$, the current density is
$$\mathbf{J} = n q \mathbf{v}_d.$$
For uniform current density $\mathbf{J}$ crossing a flat cross-sectional area $A$ with unit normal $\hat{\mathbf{n}}$, the total electric current is
$$I = \int_S \mathbf{J}\cdot d\mathbf{A} = J A \cos\theta.$$
By convention, $\mathbf{J}$ points in the direction positive charges move (opposite to electron drift velocity when $q = -e < 0$).

## Local charge conservation via the continuity equation

Local conservation of electric charge is expressed in differential form by the continuity equation:
$$\nabla \cdot \mathbf{J} + \frac{\partial \rho}{\partial t} = 0 \implies \frac{\partial \rho}{\partial t} = -\nabla \cdot \mathbf{J}.$$
If more current flows out of an infinitesimal volume than flows in ($\nabla\cdot\mathbf{J} > 0$), the charge density at that point must decrease ($\partial\rho/\partial t < 0$). Steady currents satisfy $\partial\rho/\partial t = 0$, which requires $\nabla\cdot\mathbf{J} = 0$ everywhere.

## Net outward current and enclosed charge decay rate

Integrating the continuity equation over a fixed closed volume $\mathcal{V}$ bounded by closed surface $S = \partial\mathcal{V}$ with outward normal $\hat{\mathbf{n}}$ gives the integral conservation law:
$$I_{\text{out}} = \oint_S \mathbf{J}\cdot d\mathbf{A} = -\frac{dQ_{\text{enc}}}{dt}.$$
In an ohmic conductor of conductivity $\sigma$ and permittivity $\varepsilon$, combining $\mathbf{J} = \sigma\mathbf{E}$ and $\nabla\cdot\mathbf{E} = \rho/\varepsilon$ yields $\partial\rho/\partial t = -(\sigma/\varepsilon)\rho$, so any interior charge decays exponentially with relaxation time $\tau = \varepsilon/\sigma$.

## Definition

Electric current $I = dQ/dt$ has SI base unit ampere ($\text{A} = \text{C/s}$, dimension $\text{I}$). Volume current density $\mathbf{J}$ has SI unit $\text{A/m}^2$ (dimension $\text{I}\cdot\text{L}^{-2}$), carrier density $n$ has unit $\text{m}^{-3}$ and drift speed $v_d$ has unit $\text{m/s}$. For a closed surface $S$, the outward normal convention means $I_{\text{out}} > 0$ represents net positive charge leaving the enclosed volume, paired with $dQ_{\text{enc}}/dt < 0$.

## Derivation

Consider a fixed control volume $\mathcal{V}$ enclosed by surface $S = \partial\mathcal{V}$. The total charge inside is $Q_{\text{enc}}(t) = \int_{\mathcal{V}} \rho(\mathbf{r}, t)\,d\tau$. Because charge cannot vanish or appear spontaneously, the rate at which $Q_{\text{enc}}$ decreases must equal the net rate at which charge crosses $S$ outward:
$$-\frac{d}{dt}\int_{\mathcal{V}} \rho(\mathbf{r}, t)\,d\tau = \oint_S \mathbf{J}(\mathbf{r}, t)\cdot d\mathbf{A}.$$
Bring the time derivative inside the integral over the fixed volume and apply the divergence theorem to the right-hand side:
$$\int_{\mathcal{V}} \left(\frac{\partial \rho}{\partial t} + \nabla \cdot \mathbf{J}\right) d\tau = 0.$$
Since this holds for every arbitrary subvolume $\mathcal{V}$, the integrand itself must vanish identically: $\partial\rho/\partial t + \nabla\cdot\mathbf{J} = 0$.

## Worked example

Inside a coaxial plasma channel, the current density is $\mathbf{J}(x, y, z) = (3x^2\hat{\mathbf{x}} + 4y\hat{\mathbf{y}} - 2z\hat{\mathbf{z}})\text{ A/m}^2$ (with $x, y, z$ in meters). Find $\partial\rho/\partial t$ at $(x, y, z) = (2\text{ m}, 1\text{ m}, 3\text{ m})$.

1. Compute the Cartesian divergence of $\mathbf{J}$:
$$\nabla \cdot \mathbf{J} = \frac{\partial (3x^2)}{\partial x} + \frac{\partial (4y)}{\partial y} + \frac{\partial (-2z)}{\partial z} = 6x + 4 - 2 = 6x + 2.$$
2. Evaluate at $x = 2\text{ m}$: $\nabla\cdot\mathbf{J} = 6(2) + 2 = 14\text{ A/m}^3$.
3. Apply the continuity equation:
$$\frac{\partial \rho}{\partial t} = -\nabla \cdot \mathbf{J} = -14\text{ C/(m}^3\cdot\text{s)}.$$
Unit check: $(\text{A/m}^2)/\text{m} = \text{A/m}^3 = \text{C/(m}^3\cdot\text{s)}$, matching $\partial\rho/\partial t$.

## Limiting cases and validity

- **Magnetostatic steady-state limit ($\partial\rho/\partial t = 0$):** $\nabla\cdot\mathbf{J} = 0$ forces current tubes to form closed loops or run to infinity, which directly yields Kirchhoff's junction rule $\sum I_{\text{in}} = \sum I_{\text{out}}$ in lumped circuits.
- **High-frequency charging limit:** Near capacitor plates or antennas where charge accumulates rapidly ($\partial\rho/\partial t \neq 0$), steady-current $\nabla\cdot\mathbf{J} = 0$ fails and the full continuity equation is essential.

### Common mistake

Treating current $I$ as a vector rather than a flux scalar, or omitting the minus sign in $\partial\rho/\partial t = -\nabla\cdot\mathbf{J}$, which wrongly claims that positive outward divergence increases enclosed charge density.

## Related concepts

This lesson builds on Gauss's law for electric flux and Divergence. It provides the foundation for Ohm's law, resistivity and Joule heating, Biot-Savart law for steady currents, Maxwell's displacement current and Probability current and local conservation.
