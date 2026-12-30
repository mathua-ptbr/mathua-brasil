# Reflection, refraction and Fresnel equations

When an electromagnetic wave strikes a smooth boundary between two transparent media of refractive indices $n_1$ and $n_2$, part of its energy reflects back into medium 1 and part transmits into medium 2. Matching the tangential electric and magnetic fields across the boundary at every point and every instant fixes both the wave directions (law of reflection and Snell's law) and the exact reflected and transmitted amplitudes—the **Fresnel equations**. Because boundary conditions treat electric fields parallel to the plane of incidence ($p$-polarization) differently from fields perpendicular to it ($s$-polarization), oblique reflection naturally polarizes light and vanishes completely for $p$-polarized waves at Brewster's angle.

## Snell's law and critical angle for total internal reflection

Matching wave phase along the interface forces incident, reflected and transmitted waves to share the same tangential wavevector component:
$$\theta_r = \theta_i, \qquad n_1 \sin\theta_i = n_2 \sin\theta_t.$$
When light travels from a denser medium into a rarer medium ($n_1 > n_2$), $\theta_t$ reaches $90^\circ$ at the **critical angle**
$$\sin\theta_c = \frac{n_2}{n_1}.$$
For all incident angles $\theta_i > \theta_c$, no propagating wave enters medium 2 and **total internal reflection** ($R = 1$) occurs—the guiding mechanism of optical fibers.

## Normal-incidence Fresnel reflectance and transmittance

At normal incidence ($\theta_i = 0^\circ$) between non-magnetic dielectrics ($\mu_{r1} = \mu_{r2} = 1$), $s$ and $p$ polarizations become indistinguishable. The amplitude reflection coefficient $r$, power reflectance $R = |r|^2$ and power transmittance $T$ are
$$r = \frac{n_1 - n_2}{n_1 + n_2}, \qquad R = \left(\frac{n_1 - n_2}{n_1 + n_2}\right)^2, \qquad T = 1 - R = \frac{4 n_1 n_2}{(n_1 + n_2)^2}.$$
When $n_2 > n_1$ (external reflection, such as air to glass), $r < 0$, indicating a $\pi$ ($180^\circ$) phase inversion of the reflected electric field.

## Brewster's polarizing angle for zero p-wave reflection

For oblique incidence between non-magnetic dielectrics, $p$-polarized reflection vanishes when reflected and transmitted rays become perpendicular ($\theta_B + \theta_t = 90^\circ$), yielding **Brewster's angle**
$$\tan\theta_B = \frac{n_2}{n_1}.$$
At $\theta_i = \theta_B$, reflected light is $100\%$ $s$-polarized (parallel to the surface), explaining why vertically polarized sunglasses block horizontal glare off roads and water.

## Definition

Angles $\theta_i, \theta_r, \theta_t$ are always measured from the interface **normal** $\hat{\mathbf{n}}$ (radians or degrees). Refractive indices $n_1, n_2 \ge 1$ are dimensionless. The **plane of incidence** contains $\mathbf{k}_i$ and $\hat{\mathbf{n}}$. Reflectance $R = I_r / I_i$ and transmittance $T = (I_t\cos\theta_t)/(I_i\cos\theta_i)$ are dimensionless power fractions satisfying energy conservation $R + T = 1$ in lossless media.

## Derivation

Consider a normal-incidence plane wave traveling along $+\hat{\mathbf{z}}$ from medium 1 ($n_1$) into medium 2 ($n_2$) across $z = 0$, with incident $\mathbf{E}_i = E_0\hat{\mathbf{x}}$, reflected $\mathbf{E}_r = E_r\hat{\mathbf{x}}$ (propagating along $-\hat{\mathbf{z}}$) and transmitted $\mathbf{E}_t = E_t\hat{\mathbf{x}}$. Using $\mathbf{B} = (n/c)\hat{\mathbf{k}}\times\mathbf{E}$, the magnetic fields are $B_i = (n_1/c)E_0\hat{\mathbf{y}}$, $B_r = -(n_1/c)E_r\hat{\mathbf{y}}$ and $B_t = (n_2/c)E_t\hat{\mathbf{y}}$. Continuity of tangential $\mathbf{E}$ and $\mathbf{H} = \mathbf{B}/\mu_0$ at $z = 0$ gives two algebraic equations:
$$E_0 + E_r = E_t, \qquad n_1(E_0 - E_r) = n_2 E_t.$$
Eliminating $E_t$ yields $n_1(E_0 - E_r) = n_2(E_0 + E_r) \implies r = E_r/E_0 = (n_1 - n_2)/(n_1 + n_2)$ and $t = E_t/E_0 = 2n_1/(n_1 + n_2)$. Computing normal Poynting flux ratios gives $R = r^2 = \left(\frac{n_1 - n_2}{n_1 + n_2}\right)^2$ and $T = \frac{n_2}{n_1} t^2 = \frac{4 n_1 n_2}{(n_1 + n_2)^2}$, verifying $R + T = 1$ identically.

## Worked example

A laser beam in air ($n_1 = 1.00$) strikes a flat crown-glass window ($n_2 = 1.50$). Compute the normal-incidence reflectance $R$ and transmittance $T$, Brewster's angle $\theta_B$ and the critical angle $\theta_c$ for light attempting to exit from glass back into air.

1. Normal reflectance:
$$R = \left(\frac{1.00 - 1.50}{1.00 + 1.50}\right)^2 = \left(\frac{-0.50}{2.50}\right)^2 = (-0.20)^2 = 0.040 \quad (4.0\%).$$
2. Normal transmittance: $T = 1 - R = 0.960$ ($96.0\%$).
3. Brewster's angle: $\theta_B = \arctan(1.50/1.00) = \arctan(1.50) \approx 56.31^\circ$.
4. Critical angle (glass to air): $\theta_c = \arcsin(1.00/1.50) = \arcsin(0.6667) \approx 41.81^\circ$.
Unit check: $R$ and $T$ are dimensionless fractions in $[0, 1]$ summing to 1.000; $\theta_B$ and $\theta_c$ are angles in degrees.

## Limiting cases and validity

- **Index-matched limit ($n_2 \to n_1$):** $r \to 0$, $R \to 0$ and $T \to 1$; the boundary disappears optically.
- **Grazing-incidence limit ($\theta_i \to 90^\circ$):** Both $R_s \to 1$ and $R_p \to 1$ regardless of $n_1, n_2$, which is why even matte glass or water acts like a mirror at very shallow grazing angles.
- **Smooth-interface requirement:** Fresnel equations assume surface roughness is much smaller than $\lambda$ and media are linear and non-absorbing (absorbing media introduce complex $n = n' + i\kappa$).

### Common mistake

Computing power transmittance $T$ as $|t|^2$ instead of $(n_2/n_1)|t|^2$ at normal incidence (forgetting that Poynting intensity scales as $n E^2$, which breaks $R + T = 1$). Another error is flipping $n_1$ and $n_2$ in $\sin\theta_c = n_2/n_1$ and getting $\sin\theta_c > 1$.

## Related concepts

This lesson builds on Plane electromagnetic waves and polarization, Electrostatic boundary conditions across dielectrics and Magnetostatic boundary conditions across media. It provides the foundation for Fermat's principle, mirrors and thin lenses and Thin-film interference and phase shifts.
