# Rectangular waveguides and cutoff frequencies

At microwave and millimeter-wave frequencies, open two-wire transmission lines suffer severe radiation and skin-effect losses. Instead, engineers channel electromagnetic energy inside hollow metallic tubes called **waveguides**. Because conducting walls force the tangential electric field to vanish on every boundary, a hollow rectangular pipe cannot support a simple transverse (TEM) plane wave. Instead, waves bounce obliquely between walls in quantized standing-wave patterns—transverse electric ($\text{TE}_{mn}$) and transverse magnetic ($\text{TM}_{mn}$) modes. Each mode has a sharp **cutoff frequency** $f_{mn}$ below which signals cannot propagate and decay evanescently, turning the waveguide into a natural high-pass filter.

## Dominant TE10 mode cutoff frequency and cutoff wavelength

In a hollow rectangular waveguide of inner width $a$ and height $b$ ($a > b$) filled with vacuum (or dielectric of wave speed $v = c/n$), the lowest propagating mode is the **dominant $\text{TE}_{10}$ mode** ($m = 1, n = 0$), which fits exactly one half-wavelength across the broad dimension $a$:
$$\lambda_{c,10} = 2a, \qquad f_{c,10} = \frac{v}{2a} = \frac{c}{2 n a}.$$
Operating strictly between $f_{c,10}$ and the next higher cutoff ($\min(f_{c,20}, f_{c,01})$) ensures single-mode propagation without modal dispersion distortion.

## Higher-order TE_mn cutoff frequencies in a rectangular waveguide

Each rectangular mode is indexed by nonnegative integers $(m, n)$ counting half-wavelengths along $x$ (width $a$) and $y$ (height $b$). Both $\text{TE}_{mn}$ ($m, n$ not both zero) and $\text{TM}_{mn}$ ($m \ge 1, n \ge 1$) share the exact same cutoff frequency formula:
$$f_{mn} = \frac{v}{2}\sqrt{\left(\frac{m}{a}\right)^2 + \left(\frac{n}{b}\right)^2}.$$
Because $\text{TM}_{m0}$ and $\text{TM}_{0n}$ vanish identically, the lowest TM mode is $\text{TM}_{11}$, which always has a higher cutoff than $\text{TE}_{10}$.

## Guided wavelength, phase velocity and group velocity

For any propagating frequency $f > f_c$, the axial propagation constant is $k_z = \frac{2\pi}{\lambda_0}\sqrt{1 - (f_c/f)^2}$. Consequently, the waveguide exhibits strong geometric dispersion:
$$\lambda_g = \frac{\lambda_0}{\sqrt{1 - (f_c/f)^2}}, \qquad v_p = \frac{c}{\sqrt{1 - (f_c/f)^2}}, \qquad v_g = c\sqrt{1 - (f_c/f)^2}.$$
Notice that $v_p > c$ while signal energy travels at the subluminal group velocity $v_g < c$, obeying the exact identity $v_p v_g = c^2$ (for vacuum fill).

## Definition

A rectangular waveguide occupies $0 \le x \le a$, $0 \le y \le b$ and extends along the propagation axis $z$, bounded by ideal conducting walls ($\mathbf{E}_\parallel = \mathbf{0}$, $B_\perp = 0$). **TE modes** satisfy $E_z \equiv 0, B_z \neq 0$; **TM modes** satisfy $B_z \equiv 0, E_z \neq 0$. Cutoff frequency $f_{mn}$ has SI unit $\text{Hz}$ (typically $\text{GHz}$), guided wavelength $\lambda_g$ has unit $\text{m}$ and velocities $v_p, v_g$ have unit $\text{m/s}$.

## Derivation

For a $\text{TE}$ mode propagating as $B_z(x, y, z, t) = B_0(x, y)e^{i(k_z z - \omega t)}$ in a vacuum-filled pipe, substituting into the wave equation $(\nabla^2 + \omega^2/c^2)B_z = 0$ yields the 2D Helmholtz equation
$$\frac{\partial^2 B_0}{\partial x^2} + \frac{\partial^2 B_0}{\partial y^2} + k_\perp^2 B_0 = 0, \qquad k_\perp^2 = \frac{\omega^2}{c^2} - k_z^2.$$
Normal magnetic field and tangential electric field boundary conditions on $x = 0, a$ and $y = 0, b$ require $\partial B_0/\partial x = 0$ at $x = 0, a$ and $\partial B_0/\partial y = 0$ at $y = 0, b$. Separating variables gives $B_0(x, y) = \cos(m\pi x/a)\cos(n\pi y/b)$, fixing the transverse wavenumber
$$k_\perp^2 = \left(\frac{m\pi}{a}\right)^2 + \left(\frac{n\pi}{b}\right)^2 \implies k_z = \sqrt{\frac{\omega^2}{c^2} - \left(\frac{m\pi}{a}\right)^2 - \left(\frac{n\pi}{b}\right)^2}.$$
Setting $k_z = 0$ defines cutoff angular frequency $\omega_{mn} = c k_\perp$, so $f_{mn} = \frac{c}{2}\sqrt{(m/a)^2 + (n/b)^2}$. Differentiating $\omega(k_z) = c\sqrt{k_z^2 + k_\perp^2}$ gives $v_g = d\omega/dk_z = c^2 k_z/\omega = c^2/v_p$.

## Worked example

An air-filled rectangular microwave waveguide has inner dimensions $a = 3.0\text{ cm} = 0.030\text{ m}$ and $b = 1.5\text{ cm} = 0.015\text{ m}$. Find the $\text{TE}_{10}$ cutoff frequency $f_{10}$, the $\text{TE}_{11}$ cutoff frequency $f_{11}$ and the group velocity $v_g$ and guided wavelength $\lambda_g$ of a $\text{TE}_{10}$ signal at $f = 10.0\text{ GHz}$ ($c = 3.00 \times 10^8\text{ m/s}$).

1. Dominant $\text{TE}_{10}$ cutoff:
$$f_{10} = \frac{c}{2a} = \frac{3.00 \times 10^8\text{ m/s}}{2(0.030\text{ m})} = 5.00 \times 10^9\text{ Hz} = 5.00\text{ GHz}.$$
2. $\text{TE}_{11}$ cutoff ($1/a = 33.33\text{ m}^{-1}$, $1/b = 66.67\text{ m}^{-1}$):
$$f_{11} = \frac{c}{2}\sqrt{\left(\frac{1}{a}\right)^2 + \left(\frac{1}{b}\right)^2} = f_{10}\sqrt{1 + (a/b)^2} = 5.00\sqrt{1 + 4} = 5\sqrt{5} \approx 11.18\text{ GHz}.$$
3. At $f = 10.0\text{ GHz}$, $f_{10}/f = 0.50$, so $\sqrt{1 - (f_{10}/f)^2} = \sqrt{0.75} \approx 0.8660$.
   - Free-space wavelength $\lambda_0 = c/f = 3.00\text{ cm}$, guided wavelength $\lambda_g = 3.00 / 0.8660 \approx 3.46\text{ cm}$.
   - Group velocity $v_g = 0.8660\,c \approx 2.60 \times 10^8\text{ m/s}$.
Unit check: $(\text{m/s})/\text{m} = \text{Hz}$, and $\sqrt{1 - (f_c/f)^2}$ is dimensionless.

## Limiting cases and validity

- **Below-cutoff evanescent limit ($f < f_c$):** $k_z = i\alpha$ becomes purely imaginary with $\alpha = \frac{2\pi f_c}{c}\sqrt{1 - (f/f_c)^2}$; the wave decays exponentially as $e^{-\alpha z}$ without transferring net average power.
- **High-frequency geometric limit ($f \gg f_c$):** $\sqrt{1 - (f_c/f)^2} \to 1$, so $v_p \to c$, $v_g \to c$ and $\lambda_g \to \lambda_0$, behaving like free-space rays grazing straight down the guide.
- **Finite wall conductivity:** Real copper/aluminum walls have finite skin depth $\delta$, adding small ohmic attenuation along $z$.

### Common mistake

Thinking $v_p > c$ inside a waveguide violates special relativity (phase crests carry no information; energy and signals propagate at $v_g < c$), or writing $\lambda_g = \lambda_0\sqrt{1 - (f_c/f)^2}$ instead of dividing by the square root ($\lambda_g$ is always *longer* than $\lambda_0$).

## Related concepts

This lesson builds on Electromagnetic waves in conductors and skin depth and Eigenfunction expansions. It provides the foundation for Electromagnetic resonant cavities and quality factor.
