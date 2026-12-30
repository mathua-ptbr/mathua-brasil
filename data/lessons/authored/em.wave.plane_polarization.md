# Plane electromagnetic waves and polarization

Monochromatic plane waves are the elementary building blocks of classical optics and radio engineering: any localized electromagnetic beam or pulse can be decomposed into a superposition of plane waves by Fourier analysis. Because electromagnetic waves in free space are transverse, the electric field vector $\mathbf{E}$ has two independent oscillation directions in the plane perpendicular to the propagation wavevector $\mathbf{k}$. The geometric curve traced by the tip of $\mathbf{E}$ at a fixed point in space defines the wave's **polarization**—linear, circular or elliptical. Controlling polarization underlies LCD displays, glare-reducing sunglasses, satellite antennas and optical isolators.

## Transverse wave phase, wavenumber and propagation direction

A monochromatic plane wave with angular frequency $\omega$ and wavevector $\mathbf{k} = k\hat{\mathbf{k}}$ has electric and magnetic fields
$$\mathbf{E}(\mathbf{r}, t) = \operatorname{Re}\bigl(\tilde{\mathbf{E}}_0 e^{i(\mathbf{k}\cdot\mathbf{r} - \omega t)}\bigr), \qquad \mathbf{B}(\mathbf{r}, t) = \frac{1}{c}\,\hat{\mathbf{k}} \times \mathbf{E}(\mathbf{r}, t).$$
Surfaces of constant phase $\mathbf{k}\cdot\mathbf{r} - \omega t = \text{const}$ are infinite planes moving along $+\hat{\mathbf{k}}$ at phase speed $v_p = \omega/k = c$. Reversing the sign in the phase to $\mathbf{k}\cdot\mathbf{r} + \omega t$ reverses propagation to $-\hat{\mathbf{k}}$.

## Malus's law for linearly polarized transmission

When linearly polarized light of intensity $I_0$ passes through an ideal linear polarizer whose transmission axis makes angle $\theta$ with the incident electric field, only the parallel field component $E_0\cos\theta$ survives. Since intensity scales as $E^2$, transmitted intensity obeys **Malus's law**:
$$I = I_0 \cos^2\theta.$$
Passing *unpolarized* light through an ideal polarizer averages $\langle\cos^2\theta\rangle = \frac{1}{2}$, transmitting $I_1 = \frac{1}{2}I_{\text{unpol}}$ regardless of the polarizer orientation.

## Superposition of orthogonal linear modes into elliptical or circular polarization

Any transverse wave traveling along $+\hat{\mathbf{z}}$ decomposes into two orthogonal linear components:
$$\mathbf{E}(z, t) = E_{0x}\cos(kz - \omega t)\,\hat{\mathbf{x}} + E_{0y}\cos(kz - \omega t + \delta)\,\hat{\mathbf{y}}.$$
- If $\delta = 0$ or $\pi$, the wave is **linearly polarized** with resultant amplitude $E_{\text{tot}} = \sqrt{E_{0x}^2 + E_{0y}^2}$ and intensity $I = I_x + I_y$.
- If $E_{0x} = E_{0y} = E_0$ and $\delta = \pm \pi/2$, the tip of $\mathbf{E}$ traces a circle of constant magnitude $|\mathbf{E}| = E_0$ (**circular polarization**), with total average intensity $I = E_0^2 / Z_0$ (twice a single linear component of amplitude $E_0$).

## Definition

The wavevector $\mathbf{k}$ points in the propagation direction with magnitude $k = 2\pi/\lambda$ (SI unit $\text{rad/m}$, dimension $\text{L}^{-1}$). Relative phase $\delta$ between orthogonal polarization components is measured in radians (dimensionless). Transmitted irradiance $I$ has SI unit $\text{W/m}^2$. Convention: polarization is always defined by the orientation of the **electric** field vector $\mathbf{E}$ (not $\mathbf{B}$); right/left circular handedness specifies the rotation sense of $\mathbf{E}$ in a fixed transverse plane.

## Derivation

Substitute the complex plane-wave ansatz $\mathbf{E} = \tilde{\mathbf{E}}_0 e^{i(\mathbf{k}\cdot\mathbf{r} - \omega t)}$ and $\mathbf{B} = \tilde{\mathbf{B}}_0 e^{i(\mathbf{k}\cdot\mathbf{r} - \omega t)}$ into Maxwell's vacuum equations, which replaces $\nabla \to i\mathbf{k}$ and $\partial/\partial t \to -i\omega$:
1. $\nabla\cdot\mathbf{E} = 0 \implies i\mathbf{k}\cdot\tilde{\mathbf{E}}_0 = 0 \implies \tilde{\mathbf{E}}_0 \perp \mathbf{k}$.
2. $\nabla\cdot\mathbf{B} = 0 \implies i\mathbf{k}\cdot\tilde{\mathbf{B}}_0 = 0 \implies \tilde{\mathbf{B}}_0 \perp \mathbf{k}$.
3. $\nabla\times\mathbf{E} = -\partial\mathbf{B}/\partial t \implies i\mathbf{k}\times\tilde{\mathbf{E}}_0 = i\omega\tilde{\mathbf{B}}_0 \implies \tilde{\mathbf{B}}_0 = \frac{1}{\omega}\mathbf{k}\times\tilde{\mathbf{E}}_0 = \frac{1}{c}\hat{\mathbf{k}}\times\tilde{\mathbf{E}}_0$.
Passing a linearly polarized field $\mathbf{E}_0$ through a polarizer with unit transmission axis $\hat{\mathbf{u}}$ projects $\mathbf{E}_t = (\mathbf{E}_0\cdot\hat{\mathbf{u}})\hat{\mathbf{u}}$, so $I_t / I_0 = |\mathbf{E}_t|^2 / |\mathbf{E}_0|^2 = \cos^2\theta$ (Malus's law).

## Worked example

Unpolarized light of intensity $I_0 = 80\text{ W/m}^2$ passes sequentially through three ideal linear polarizers: the first is vertical ($0^\circ$), the second is oriented at $30^\circ$ from vertical and the third is horizontal ($90^\circ$, making $60^\circ$ with the second). Find the transmitted intensity after each polarizer.

1. After polarizer 1 (unpolarized light loses half):
<!-- verify: subscripted intensities I_0 and I_1 collapse to one symbol in the scalar parser; manual arithmetic gives 40 W/m^2 -->
$$I_1 = \frac{1}{2} I_0 = \frac{1}{2}(80\text{ W/m}^2) = 40\text{ W/m}^2.$$
2. After polarizer 2 ($\theta_{12} = 30^\circ$, $\cos^2 30^\circ = 3/4 = 0.75$):
$$I_2 = I_1 \cos^2 30^\circ = 40(0.75) = 30\text{ W/m}^2.$$
3. After polarizer 3 ($\theta_{23} = 90^\circ - 30^\circ = 60^\circ$, $\cos^2 60^\circ = 1/4 = 0.25$):
$$I_3 = I_2 \cos^2 60^\circ = 30(0.25) = 7.5\text{ W/m}^2.$$
Unit check: $\cos^2\theta$ is dimensionless, so $I_3$ stays in $\text{W/m}^2$. Without polarizer 2, crossed polarizers 1 and 3 would transmit $0\text{ W/m}^2$; inserting the $30^\circ$ sheet rotates the polarization state and lets $7.5\text{ W/m}^2$ through.

## Limiting cases and validity

- **Infinite-energy idealization:** A true infinite plane wave carries infinite total power across an infinite cross section; real laser beams approximate plane waves locally over widths much larger than $\lambda$ and distances shorter than their Rayleigh range.
- **Waveguide and plasma exceptions:** Inside hollow metallic waveguides or ionized plasmas, electromagnetic modes acquire longitudinal field components ($E_z$ or $B_z \neq 0$) and are no longer strictly TEM plane waves.

### Common mistake

Using $\cos\theta$ instead of $\cos^2\theta$ in Malus's law (confusing field amplitude attenuation with intensity attenuation), or measuring the third polarizer's angle from the *first* polarizer instead of the *preceding* polarizer's transmission axis.

## Related concepts

This lesson builds on Electromagnetic wave equation in vacuum and Exponential form of complex numbers (Euler's formula). It provides the foundation for Reflection, refraction and Fresnel equations, Electromagnetic waves in conductors and skin depth and Coherence and Young's double-slit interference.
