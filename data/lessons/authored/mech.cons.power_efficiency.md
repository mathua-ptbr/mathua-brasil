# Mechanical power and energy transfer rate

Lifting a steel girder slowly with a hand crank or rapidly with a crane transfers the exact same gravitational work, yet the crane demands a far more capable motor because it delivers that energy in a fraction of the time. Mechanical power quantifies the rate of energy transfer, linking force directly to velocity, while mechanical efficiency compares useful output power against total input power whenever friction, drag or thermal losses siphon energy away.

## Definition

Average mechanical power over interval $\Delta t > 0$ ($\text{s}$) is $P_{\text{avg}} = W / \Delta t$, and instantaneous mechanical power delivered by force $\mathbf{F}$ ($\text{N}$) to a particle moving at velocity $\mathbf{v}$ ($\text{m/s}$) is $P = dW/dt = \mathbf{F}\cdot\mathbf{v}$. Power has dimension $[M][L]^2[T]^{-3}$ and SI unit watt ($\text{W} = \text{J/s} = \text{N}\cdot\text{m/s}$). Mechanical efficiency is the dimensionless ratio $\eta = P_{\text{out}} / P_{\text{in}} = W_{\text{out}} / W_{\text{in}}$ with $0 \le \eta \le 1$ (often stated as a percentage).

## Average power and energy over time

When a machine transfers total work $W$ over duration $\Delta t$, average power is $P_{\text{avg}} = W / \Delta t$. Conversely, a motor supplying constant power $P$ for duration $t$ delivers energy $W = P t$; for a vehicle accelerating from rest on level ground with negligible drag, $\frac{1}{2}m v^2 = P t$ so $v(t) = \sqrt{2Pt/m}$.

## Instantaneous power as force times velocity

Because $dW = \mathbf{F}\cdot d\mathbf{r} = \mathbf{F}\cdot\mathbf{v}\,dt$, instantaneous power is $P = \mathbf{F}\cdot\mathbf{v} = F v\cos\theta$. For a vehicle climbing a grade of slope $\sin\theta$ at steady speed $v$ against drag $F_d$, the engine must supply $P = (mg\sin\theta + F_d)v$. Under quadratic air drag $F_d = c v^2$, steady cruising power scales as $P = c v^3$—doubling speed multiplies required power by eight.

## Mechanical efficiency and parasitic losses

Real gearboxes, hoists and engines dissipate power $P_{\text{loss}} = P_{\text{in}} - P_{\text{out}} \ge 0$ as heat and sound. Given required useful output power $P_{\text{out}}$ and efficiency $\eta$, the required input power is $P_{\text{in}} = P_{\text{out}} / \eta$.

## Derivation

From the definition of work along a particle trajectory, $W(t) = \int_{t_0}^t \mathbf{F}(t')\cdot\mathbf{v}(t')\,dt'$. Differentiating with respect to the upper limit $t$ by the fundamental theorem of calculus yields $P(t) = dW/dt = \mathbf{F}(t)\cdot\mathbf{v}(t)$. Summing over all forces gives $P_{\text{net}} = \mathbf{F}_{\text{net}}\cdot\mathbf{v} = m\mathbf{a}\cdot\mathbf{v} = d(\frac{1}{2}m v^2)/dt = dK/dt$, the differential form of the work-energy theorem.

## Worked example

An electric hoist of efficiency $\eta = 0.80$ lifts a crate of mass $m = 120\text{ kg}$ vertically at constant speed $v = 2.5\text{ m/s}$ ($g = 10\text{ m/s}^2$). Find the useful output power $P_{\text{out}}$, the electrical input power $P_{\text{in}}$ and the total input energy consumed over $\Delta t = 20\text{ s}$.

At constant upward speed, cable tension equals weight: $T = mg = (120\text{ kg})(10\text{ m/s}^2) = 1200\text{ N}$. Useful output power is $P_{\text{out}} = T v = (1200\text{ N})(2.5\text{ m/s}) = 3000\text{ W}$. Accounting for efficiency, $P_{\text{in}} = P_{\text{out}}/\eta = 3000 / 0.80 = 3750\text{ W}$. Over $20\text{ s}$, input energy is $E_{\text{in}} = P_{\text{in}}\Delta t = (3750\text{ W})(20\text{ s}) = 75000\text{ J}$. Dimensional check: $(\text{N})(\text{m/s}) = \text{J/s} = \text{W}$.

## Limiting cases and validity

At zero speed ($v = 0$), a person holding a heavy weight stationary does zero mechanical work and delivers $P = 0\text{ W}$, even though biological muscles expend metabolic heat. As $\eta \to 1$, parasitic losses vanish and $P_{\text{in}} \to P_{\text{out}}$; values $\eta > 1$ violate conservation of energy. For a constant-power drive starting from $v = 0$, $F = P/v \to \infty$ is unphysical, so real vehicles are torque-limited at low speeds before entering the power-limited regime.

### Common mistake

Students often compute average power as $F_{\text{net}} v_{\text{final}}$ instead of $W/\Delta t = F_{\text{net}} v_{\text{avg}}$ during uniform acceleration from rest, overestimating average power by a factor of two. Always distinguish instantaneous power at peak speed from average power over the interval.

## Related concepts

This lesson builds on Mechanical work and the work-energy theorem. It connects directly to Ohm's law, resistivity and Joule heating in electrical power dissipation.
