# Electric dipole radiation and Larmor formula

Stationary charges produce static Coulomb fields decaying as $1/r^2$, and uniformly moving charges carry fields along with them without shedding energy to infinity. Only **accelerating** charges—such as electrons oscillating up and down a radio antenna—detach self-sustaining $1/r$ electromagnetic waves whose Poynting flux falls off as $1/r^2$, carrying finite nonzero power permanently across arbitrarily large spheres! The simplest radiating system is an oscillating electric dipole, whose $\omega^4$ frequency scaling explains why shorter blue wavelengths scatter vastly more strongly than red light in Earth's atmosphere (Rayleigh scattering). For a single non-relativistic accelerating charge, the exact same mechanism gives the **Larmor power formula**.

## Oscillating electric dipole radiated power and fourth-power frequency law

An ideal electric dipole oscillating harmonically along the $z$-axis with moment $p(t) = p_0\cos(\omega t)$ emits total time-averaged electromagnetic power across a distant sphere:
$$\langle P \rangle = \frac{\mu_0 p_0^2 \omega^4}{12\pi c} = \frac{p_0^2 \omega^4}{12\pi \varepsilon_0 c^3}.$$
Notice the dramatic fourth-power frequency scaling ($\langle P \rangle \propto \omega^4$): doubling oscillation frequency at fixed dipole amplitude multiplies radiated power by 16.

## Angular radiation pattern and radiation resistance of a short dipole

In the far radiation zone ($r \gg \lambda \gg d$), the electric and magnetic fields are transverse, in phase and decay as $1/r$ with a toroidal $\sin\theta$ angular profile:
$$\langle S(r, \theta) \rangle = \frac{\mu_0 p_0^2 \omega^4}{32\pi^2 c}\,\frac{\sin^2\theta}{r^2}.$$
Intensity peaks along the equatorial plane ($\theta = 90^\circ$) and vanishes along the dipole axis ($\theta = 0^\circ, 180^\circ$). For a short center-fed wire antenna of length $d \ll \lambda$ carrying uniform peak current $I_0 = \omega p_0/d$, setting $\langle P \rangle = \frac{1}{2} I_0^2 R_{\text{rad}}$ defines the **radiation resistance**
$$R_{\text{rad}} = \frac{\mu_0 c}{6\pi}\left(\frac{2\pi d}{\lambda}\right)^2 = \frac{2\pi Z_0}{3}\left(\frac{d}{\lambda}\right)^2 \approx 789.6\left(\frac{d}{\lambda}\right)^2\,\Omega \approx 80\pi^2\left(\frac{d}{\lambda}\right)^2\,\Omega.$$

## Larmor power radiated by a non-relativistic accelerating charge

For a single point charge $q$ moving at non-relativistic speed ($v \ll c$) with instantaneous acceleration magnitude $a$, replacing $\ddot{p} = q a$ yields the instantaneous **Larmor radiation formula**:
$$P_{\text{Larmor}} = \frac{\mu_0 q^2 a^2}{6\pi c} = \frac{q^2 a^2}{6\pi \varepsilon_0 c^3}.$$
Radiated power scales quadratically with both charge and acceleration, independent of the acceleration direction.

## Definition

Dipole moment amplitude $p_0 = q_0 d$ has SI unit $\text{C}\cdot\text{m}$, angular frequency $\omega = 2\pi f$ has unit $\text{rad/s}$, polar angle $\theta$ is measured from the dipole oscillation axis $\hat{\mathbf{z}}$, radiated power $P$ has unit watt ($\text{W}$), radiation resistance $R_{\text{rad}}$ has unit ohm ($\Omega$) and charge acceleration $a$ has unit $\text{m/s}^2$. Free-space impedance is $Z_0 = \mu_0 c \approx 376.73\,\Omega \approx 120\pi\,\Omega$.

## Derivation

For an oscillating dipole $\mathbf{p}(t) = p_0\cos(\omega t)\hat{\mathbf{z}}$ of length $d \ll \lambda$ observed at $r \gg \lambda$, the retarded vector potential is $\mathbf{A}(\mathbf{r}, t) = \frac{\mu_0}{4\pi r}\dot{\mathbf{p}}(t - r/c) = -\frac{\mu_0 p_0\omega}{4\pi r}\sin(\omega(t - r/c))\hat{\mathbf{z}}$. Taking $\mathbf{B} = \nabla\times\mathbf{A}$ and retaining only the $1/r$ radiation term (from differentiating $t_r = t - r/c$) yields
$$\mathbf{B}_{\text{rad}} = -\frac{\mu_0 p_0 \omega^2}{4\pi c}\frac{\sin\theta}{r}\cos\bigl(\omega(t - r/c)\bigr)\hat{\boldsymbol{\phi}}, \qquad \mathbf{E}_{\text{rad}} = c\,\mathbf{B}_{\text{rad}}\times\hat{\mathbf{r}} = c B_{\text{rad}}\hat{\boldsymbol{\theta}}.$$
Computing the time-averaged Poynting vector $\langle\mathbf{S}\rangle = \frac{1}{2\mu_0} E_0 B_0\hat{\mathbf{r}} = \frac{\mu_0 p_0^2 \omega^4}{32\pi^2 c}\frac{\sin^2\theta}{r^2}\hat{\mathbf{r}}$ and integrating over a sphere of radius $r$ using $\int_0^\pi \sin^3\theta\,d\theta = \frac{4}{3}$ and $\int_0^{2\pi} d\phi = 2\pi$ gives
$$\langle P \rangle = \frac{\mu_0 p_0^2 \omega^4}{32\pi^2 c}\left(\frac{8\pi}{3}\right) = \frac{\mu_0 p_0^2 \omega^4}{12\pi c}.$$
Substituting time-averaged $\langle \ddot{p}^2 \rangle = \frac{1}{2} p_0^2 \omega^4 \implies \langle P \rangle = \frac{\mu_0}{6\pi c}\langle \ddot{p}^2 \rangle$ recovers Larmor's formula for $\ddot{p} = q a$.

## Worked example

A short Hertzian dipole antenna of length $d = 0.25\text{ m}$ transmits at wavelength $\lambda = 5.0\text{ m}$ ($f = 60\text{ MHz}$) with peak uniform current $I_0 = 2.0\text{ A}$. Compute its radiation resistance $R_{\text{rad}}$ (using $Z_0 = 120\pi\,\Omega$, so $R_{\text{rad}} = 80\pi^2(d/\lambda)^2$) and its time-averaged radiated power $\langle P \rangle$.

1. Ratio $d/\lambda = 0.25 / 5.0 = 0.050$, so $(d/\lambda)^2 = 0.0025$.
2. Radiation resistance:
$$R_{\text{rad}} = 80\pi^2 (0.0025) = 0.20\pi^2 \approx 1.974\,\Omega.$$
3. Time-averaged radiated power:
$$\langle P \rangle = \frac{1}{2} I_0^2 R_{\text{rad}} = \frac{1}{2}(2.0\text{ A})^2 (1.974\,\Omega) \approx 3.95\text{ W}.$$
Unit check: $Z_0$ has unit $\Omega$ and $(d/\lambda)^2$ is dimensionless, so $R_{\text{rad}}$ is in $\Omega$ and $\frac{1}{2}I_0^2 R_{\text{rad}}$ is in $\text{W}$.

## Limiting cases and validity

- **Near-field static zone ($r \ll \lambda$):** In the near zone, $1/r^3$ electrostatic dipole fields and $1/r^2$ induction fields dominate over the $1/r$ radiation field, storing reactive oscillating energy locally rather than radiating it.
- **Relativistic limit ($v \to c$):** When particle velocity approaches $c$, Larmor's formula generalizes to the **Lienard formula**, multiplying radiated power by $\gamma^4$ (for transverse synchrotron acceleration) or $\gamma^6$ (for longitudinal acceleration) and beaming radiation forward into a narrow cone of half-angle $\sim 1/\gamma$.

### Common mistake

Assuming an electric dipole radiates strongest along its oscillation axis ($\theta = 0^\circ$ is actually a complete *null* where $\sin^2\theta = 0$, because a charge oscillating directly along the line of sight exhibits zero transverse acceleration!). Another pitfall is forgetting that $R_{\text{rad}} \approx 80\pi^2(d/\lambda)^2$ applies to uniform current along a short Hertzian dipole ($d \ll \lambda$), whereas a triangular-current short dipole has one-quarter that resistance ($20\pi^2(d/\lambda)^2$).

## Related concepts

This lesson builds on Retarded potentials and causal propagation and Poynting vector and electromagnetic energy balance. It underlies antenna design, Rayleigh sky scattering and synchrotron radiation physics.
