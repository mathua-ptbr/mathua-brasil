# Collision cross section, mean free path and transport

Air molecules move at nearly $500\text{ m/s}$, yet perfume opened across a room takes minutes to arrive. Molecules do not fly unimpeded across the room: they collide billions of times per second, executing a random walk with tiny steps of length $\lambda$ — the **mean free path**. Combining $\lambda$ with mean speed $\langle v \rangle$ predicts gas viscosity, diffusion and thermal conductivity directly from molecular diameter $d$, yielding Maxwell's celebrated prediction that gas viscosity is independent of pressure.

## Hard-sphere collision cross section and mean free path

Two hard spheres of diameter $d$ collide whenever their centers pass within distance $d$, defining the **collision cross section** $\sigma = \pi d^2$. Accounting for relative motion of Maxwell-Boltzmann partners ($\langle v_{\text{rel}} \rangle = \sqrt{2}\langle v \rangle$) gives the **mean free path**:
$$\lambda = \frac{1}{\sqrt{2}\,n_{\text{num}}\sigma} = \frac{k_B T}{\sqrt{2}\,\pi d^2 P}.$$

## Mean collision frequency and collision time

A molecule moving at average speed $\langle v \rangle$ suffers collisions at mean rate $z$ and mean free time $\tau$:
$$z = \frac{\langle v \rangle}{\lambda} = \sqrt{2}\,n_{\text{num}}\sigma\langle v \rangle, \qquad \tau = \frac{1}{z} = \frac{\lambda}{\langle v \rangle}.$$
The dimensionless **Knudsen number** $\text{Kn} = \lambda / L$ compares $\lambda$ to container size $L$.

## Kinetic transport coefficients for viscosity and diffusion

Elementary mean-free-path transport theory gives self-diffusion $D$, dynamic viscosity $\eta$ and thermal conductivity $k$:
$$D \approx \frac{1}{3}\langle v \rangle \lambda, \qquad \eta \approx \frac{1}{3}\rho \langle v \rangle \lambda = \frac{m\langle v \rangle}{3\sqrt{2}\,\sigma}, \qquad k \approx \frac{1}{3}\frac{N}{V} c_v \langle v \rangle \lambda.$$
Remarkably, density $\rho = m n_{\text{num}}$ cancels $1/n_{\text{num}}$ in $\lambda$, making $\eta$ and $k$ independent of pressure over wide ranges!

## Definition

**Collision cross section** $\sigma = \pi d^2$ has SI unit $\text{m}^2$, **mean free path** $\lambda$ has unit $\text{m}$, **collision frequency** $z$ has unit $\text{s}^{-1}$, **diffusion coefficient** $D$ has unit $\text{m}^2/\text{s}$ and **dynamic viscosity** $\eta$ has unit $\text{Pa}\cdot\text{s} = \text{kg/(m}\cdot\text{s)}$.

## Derivation

Track one target molecule of diameter $d$ moving at mean relative speed $\langle v_{\text{rel}} \rangle$ through a gas of number density $n_{\text{num}}$. In time $\Delta t$, its exclusion cylinder of radius $d$ sweeps volume $\pi d^2 \langle v_{\text{rel}} \rangle \Delta t$, encountering $n_{\text{num}} \pi d^2 \langle v_{\text{rel}} \rangle \Delta t$ partners on average. For two independent Maxwellian velocities $\mathbf{v}_1$ and $\mathbf{v}_2$, $\langle |\mathbf{v}_1 - \mathbf{v}_2|^2 \rangle = \langle v_1^2 \rangle + \langle v_2^2 \rangle = 2\langle v^2 \rangle$, so $\langle v_{\text{rel}} \rangle = \sqrt{2}\langle v \rangle$. Dividing the distance traveled $\langle v \rangle \Delta t$ by the collision count gives $\lambda = 1 / (\sqrt{2} n_{\text{num}} \pi d^2)$. In shear flow $u_x(z)$, layers one mean free path above and below plane $z$ carry momentum flux $\Pi_{xz} \approx -\frac{1}{3}\rho \langle v \rangle \lambda (du_x/dz)$, yielding $\eta \approx \frac{1}{3}\rho \langle v \rangle \lambda$.

## Worked example

A gas has number density $n_{\text{num}} = 2.50 \times 10^{25}\text{ m}^{-3}$, molecular diameter $d = 3.00 \times 10^{-10}\text{ m}$ and average speed $\langle v \rangle = 480\text{ m/s}$. Calculate $\sigma$, $\lambda$ and collision frequency $z$.

First compute the cross section:
$$\sigma = \pi d^2 = \pi (3.00 \times 10^{-10}\text{ m})^2 = 2.827 \times 10^{-19}\text{ m}^2.$$
Then the mean free path and collision rate are
$$\lambda = \frac{1}{\sqrt{2}(2.50 \times 10^{25})(2.827 \times 10^{-19})} = 1.00 \times 10^{-7}\text{ m} = 100\text{ nm},$$
$$z = \frac{\langle v \rangle}{\lambda} = \frac{480\text{ m/s}}{1.00 \times 10^{-7}\text{ m}} = 4.80 \times 10^9\text{ s}^{-1}.$$
Dimensional check: $1/(\text{m}^{-3}\cdot\text{m}^2) = \text{m}$, and $(\text{m/s})/\text{m} = \text{s}^{-1}$.

## Limiting cases and validity

In the high-vacuum limit ($P \to 0$, $\text{Kn} = \lambda/L \gg 1$), molecules strike the walls far more often than each other (free molecular flow) and $\eta$ finally drops proportional to $P$ because $L$ replaces $\lambda$. At very high pressures where $\lambda \sim d$, binary-collision kinetic theory fails and dense-fluid correlations govern viscosity.

### Common mistake

Using molecular *radius* $r = d/2$ in $\pi r^2$ instead of diameter $d$ in $\sigma = \pi d^2 = 4\pi r^2$ underestimates the collision cross section by a factor of 4 and overestimates the mean free path by a factor of 4.

## Related concepts

This lesson builds on Maxwell-Boltzmann speed distribution. It directly supports Continuum hypothesis and Knudsen number.
