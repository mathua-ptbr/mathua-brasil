# Self-inductance and magnetic field energy

Any electric circuit carrying current $I$ creates a magnetic field whose flux threads the circuit itself. Because $\mathbf{B}$ is proportional to $I$ in vacuum or linear media, this self-flux linkage is proportional to $I$, with geometric proportionality constant $L$ called the **self-inductance**. Whenever current tries to change, Faraday's law generates a self-induced back EMF $\mathcal{E}_L = -L\,dI/dt$ opposing the change—giving current a kind of electromagnetic inertia. Building a steady current against this back EMF requires external work, which is stored reversibly in the surrounding magnetic field at local energy density $u_B = B^2/(2\mu_0)$.

## Self-inductance of a solenoid and back EMF

For a long ideal solenoid of length $\ell$, cross-sectional area $A$, total turns $N$ (turn density $n = N/\ell$) and core relative permeability $\mu_r$, the uniform field $B = \mu_0\mu_r(N/\ell)I$ produces flux linkage $N\Phi_B = N B A = (\mu_0\mu_r N^2 A/\ell)I$, giving
$$L = \frac{\mu_0 \mu_r N^2 A}{\ell}, \qquad \mathcal{E}_L = -L \frac{dI}{dt}.$$
Notice $L$ scales quadratically with the number of turns $N^2$ and depends purely on coil geometry and core permeability, not on the current.

## Stored magnetic energy in an inductor and RL time constant

Ramping current through an inductor $L$ from 0 to $I$ stores total magnetic energy
$$U_B = \frac{1}{2} L I^2.$$
When an inductor $L$ is wired in series with resistance $R$ and a DC supply $\mathcal{E}$, current approaches steady state $\mathcal{E}/R$ exponentially with inductive **RL time constant**
$$\tau_L = \frac{L}{R}, \qquad I(t) = \frac{\mathcal{E}}{R}\bigl(1 - e^{-t/\tau_L}\bigr).$$
Increasing resistance *shortens* the RL time constant (opposite to RC circuits where $\tau = RC$ grows with $R$).

## Magnetic field energy density in vacuum and linear cores

Just as electrostatic energy resides in the electric field at $u_E = \frac{1}{2}\varepsilon_0 E^2$, magnetostatic energy is stored locally wherever $\mathbf{B}$ exists with volumetric energy density
$$u_B = \frac{B^2}{2\mu_0} \quad (\text{vacuum}), \qquad u_B = \frac{B^2}{2\mu_0\mu_r} = \frac{1}{2}\mathbf{B}\cdot\mathbf{H} \quad (\text{linear medium}).$$
Inside a uniform field region of volume $\mathcal{V}$, the stored magnetic energy is $U_B = u_B \mathcal{V}$.

## Definition

Self-inductance $L = N\Phi_B / I$ has SI unit henry ($\text{H} = \text{Wb/A} = \text{V}\cdot\text{s/A} = \Omega\cdot\text{s}$, dimension $\text{M}\cdot\text{L}^2\cdot\text{T}^{-2}\cdot\text{I}^{-2}$). Magnetic energy $U_B$ has unit joule ($\text{J}$), magnetic energy density $u_B$ has unit $\text{J/m}^3$ and time constant $\tau_L = L/R$ has unit second ($\text{s}$). Sign convention: passive inductor voltage drop in the direction of current $I$ is $V_L = +L\,dI/dt$, whereas the opposing back EMF is $\mathcal{E}_L = -L\,dI/dt$.

## Derivation

To ramp current $i(t)$ through an ideal inductor $L$ against its back EMF $\mathcal{E}_L = -L\,di/dt$, an external source must supply instantaneous power $P = i(L\,di/dt)$. Integrating from $i = 0$ to final current $I$ gives
$$U_B = \int_0^I L i\,di = \frac{1}{2} L I^2.$$
Applying this to a long air-core solenoid of volume $\mathcal{V} = A\ell$, where $L = \mu_0 n^2 A\ell$ and $B = \mu_0 n I \implies I = B/(\mu_0 n)$:
$$U_B = \frac{1}{2}(\mu_0 n^2 A\ell)\left(\frac{B}{\mu_0 n}\right)^2 = \frac{B^2}{2\mu_0}(A\ell) \implies u_B = \frac{U_B}{\mathcal{V}} = \frac{B^2}{2\mu_0}.$$
In general magnetostatics, transforming $U_B = \frac{1}{2}\int \mathbf{J}\cdot\mathbf{A}\,d\tau$ using $\mathbf{J} = (\nabla\times\mathbf{B})/\mu_0$ and integrating by parts confirms $U_B = \int \frac{B^2}{2\mu_0}\,d\tau$ for any localized current distribution.

## Worked example

An air-core solenoid of length $\ell = 0.40\text{ m}$, cross-sectional area $A = 5.0 \times 10^{-3}\text{ m}^2$ and $N = 1000$ turns carries steady current $I = 4.0\text{ A}$. Compute its self-inductance $L$, its stored magnetic energy $U_B$ and the back EMF magnitude if the current drops uniformly to zero in $\Delta t = 0.020\text{ s}$.

1. Self-inductance ($\mu_0 = 4\pi \times 10^{-7}\text{ H/m}$):
$$L = \frac{\mu_0 N^2 A}{\ell} = \frac{(4\pi \times 10^{-7})(10^6)(5.0 \times 10^{-3})}{0.40} = 5\pi \times 10^{-3}\text{ H} \approx 15.71\text{ mH}.$$
2. Stored magnetic energy:
$$U_B = \frac{1}{2} L I^2 = \frac{1}{2}(0.015708\text{ H})(4.0\text{ A})^2 = 0.1257\text{ J} = 125.7\text{ mJ}.$$
3. Back EMF magnitude ($|dI/dt| = 4.0 / 0.020 = 200\text{ A/s}$):
$$|\mathcal{E}_L| = L \left|\frac{dI}{dt}\right| = (0.015708\text{ H})(200\text{ A/s}) = 3.14\text{ V}.$$
Unit check: $(\text{H/m})\cdot\text{m}^2/\text{m} = \text{H}$, $\text{H}\cdot\text{A}^2 = \text{J}$ and $\text{H}\cdot(\text{A/s}) = \text{V}$.

## Limiting cases and validity

- **Abrupt switch opening ($dI/dt \to -\infty$):** Attempting to interrupt inductor current instantaneously generates huge voltage spikes ($-L\,dI/dt$) capable of arcing across switches unless a flyback diode or snubber path carries the decaying current.
- **Short-solenoid and skin-effect limits:** $L = \mu_0 N^2 A/\ell$ assumes $\ell \gg \sqrt{A}$ (negligible end fringing) and steady or low-frequency uniform current distribution across the wire cross section.

### Common mistake

Scaling solenoid self-inductance linearly with $N$ instead of $N^2$ (forgetting that $N$ multiplies both the magnetic field $B \propto N$ and the flux linkage $N\Phi_B$), or writing the RL time constant as $R L$ by analogy with $R C$ instead of $L/R$.

## Related concepts

This lesson builds on Faraday's law of electromagnetic induction and Mechanical work and the work-energy theorem. It provides the foundation for Mutual inductance and coupled transformers and Poynting vector and electromagnetic energy balance.
