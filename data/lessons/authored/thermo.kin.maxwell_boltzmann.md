# Maxwell-Boltzmann speed distribution

Molecules in thermal equilibrium do not all share the same speed: incessant collisions spread them across a smooth, asymmetric spectrum from near-stationary particles to rare high-speed outliers that drive chemical reactions and atmospheric escape. James Clerk Maxwell and Ludwig Boltzmann derived this exact speed density by combining isotropic three-dimensional velocity space with exponential Boltzmann weights. It holds for any classical dilute gas in equilibrium.

## Characteristic speeds v_p, v_avg and v_rms

In three dimensions, the Maxwell-Boltzmann speed probability density is
$$f(v) = 4\pi \left(\frac{m}{2\pi k_B T}\right)^{3/2} v^2 \exp\!\left(-\frac{m v^2}{2 k_B T}\right).$$
Three benchmark speeds characterize this asymmetric peak:
$$v_p = \sqrt{\frac{2 k_B T}{m}}, \qquad \langle v \rangle = \sqrt{\frac{8 k_B T}{\pi m}}, \qquad v_{\text{rms}} = \sqrt{\frac{3 k_B T}{m}}.$$
Because the high-speed tail skews the distribution rightward, $v_p < \langle v \rangle < v_{\text{rms}}$ always.

## Ratio of molecular speeds and temperature scaling

The ratios among characteristic speeds are universal constants independent of gas mass and temperature:
$$v_p : \langle v \rangle : v_{\text{rms}} = 1 : \frac{2}{\sqrt{\pi}} : \sqrt{\frac{3}{2}} \approx 1 : 1.128 : 1.225.$$
Since $\int_0^\infty f(v)\,dv = 1$, heating the gas shifts $v_p \propto \sqrt{T}$ rightward while flattening the peak height ($\propto T^{-1/2}$).

## Gaussian velocity components and speed probability

Each Cartesian component $v_x, v_y, v_z$ follows an independent zero-mean Gaussian with variance $\sigma^2 = k_B T / m$:
$$g(v_x) = \sqrt{\frac{m}{2\pi k_B T}}\exp\!\left(-\frac{m v_x^2}{2 k_B T}\right).$$
Multiplying $g(v_x)g(v_y)g(v_z)$ by the spherical velocity-shell volume $4\pi v^2\,dv$ creates the $v^2$ prefactor that suppresses $v \to 0$.

## Definition

The **speed probability density** $f(v)$ has SI unit $\text{s/m}$ (dimension $\text{L}^{-1}\text{T}$) so $f(v)\,dv$ is dimensionless and $\int_0^\infty f(v)\,dv = 1$. Here $m$ is particle mass ($\text{kg}$), $T$ is absolute temperature ($\text{K}$) and $v \ge 0$ is speed ($\text{m/s}$).

## Derivation

In thermal equilibrium, the probability of a single molecule having velocity in $d^3\mathbf{v}$ is proportional to the Boltzmann weight $\exp[-m(v_x^2 + v_y^2 + v_z^2)/(2k_B T)]\,dv_x\,dv_y\,dv_z$. Normalizing each 1D Gaussian using $\int_{-\infty}^{\infty} e^{-\alpha u^2}\,du = \sqrt{\pi/\alpha}$ with $\alpha = m/(2k_B T)$ gives normalization constant $(m/(2\pi k_B T))^{3/2}$. Converting to spherical velocity coordinates $d^3\mathbf{v} = 4\pi v^2\,dv$ yields $f(v)$. Setting $df/dv = 0$ gives $2v - (mv^3/k_B T) = 0 \implies v_p = \sqrt{2k_B T/m}$. Integrating $\langle v \rangle = \int_0^\infty v f(v)\,dv$ using $\int_0^\infty x^3 e^{-\alpha x^2}\,dx = 1/(2\alpha^2)$ yields $\sqrt{8k_B T/(\pi m)}$.

## Worked example

Nitrogen molecules ($M = 0.0280\text{ kg/mol}$) are at $T = 300\text{ K}$ ($R = 8.314\text{ J/(mol}\cdot\text{K)}$). Compute $v_p$, $\langle v \rangle$ and $v_{\text{rms}}$.

First compute $v_p$:
$$v_p = \sqrt{\frac{2RT}{M}} = \sqrt{\frac{2(8.314)(300)}{0.0280}} = \sqrt{1.7816 \times 10^5} = 422.1\text{ m/s}.$$
Using the exact ratios:
$$\langle v \rangle = v_p \frac{2}{\sqrt{\pi}} = 422.1 \times 1.1284 = 476.3\text{ m/s}, \qquad v_{\text{rms}} = v_p \sqrt{\frac{3}{2}} = 422.1 \times 1.2247 = 517.0\text{ m/s}.$$
Dimensional check: $\sqrt{(\text{J/mol})/(\text{kg/mol})} = \text{m/s}$, and $422.1 < 476.3 < 517.0$ confirms the skew ordering.

## Limiting cases and validity

As $v \to 0$, $f(v) \propto v^2 \to 0$ even though $g(v_x)$ peaks at $v_x = 0$, because the velocity-shell area $4\pi v^2$ vanishes at the origin. As $v \to \infty$, the Gaussian tail decays exponentially, though non-relativistically it extends formally past $c$ (requiring the Maxwell-Juttner relativistic distribution when $k_B T \gtrsim 0.1 mc^2$). In dense quantum gases, Fermi-Dirac or Bose-Einstein distributions replace Maxwell-Boltzmann.

### Common mistake

Assuming the most probable speed $v_p$ is zero because the 1D velocity distribution $g(v_x)$ peaks at $v_x = 0$ ignores the 3D phase-space factor $4\pi v^2$. There is only one velocity vector with $v = 0$, whereas spherical shells of larger speed contain quadratically more velocity states.

## Related concepts

This lesson builds on Kinetic theory of ideal gas pressure and temperature and The exponential family. It prepares directly for Collision cross section, mean free path and transport.
