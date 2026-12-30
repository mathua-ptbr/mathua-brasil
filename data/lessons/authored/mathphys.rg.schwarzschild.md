# Schwarzschild spacetime, event horizon and Birkhoff theorem

Only weeks after Einstein published his field equations, Karl Schwarzschild found their first exact nontrivial vacuum solution: the unique spherically symmetric gravitational field outside any spherical star or non-rotating black hole of mass $M$. Remarkable geometric features emerge immediately from this metric: a **Schwarzschild event horizon** at $r_s = 2GM/c^2$ that is merely a removable coordinate singularity in Kruskal-Szekeres coordinates (whereas $r = 0$ is a genuine curvature singularity), gravitational redshift diverging at $r_s$, an innermost stable circular orbit (ISCO) at $r = 3r_s = 6M$ and **Birkhoff's theorem**, proving that any spherically symmetric vacuum spacetime is automatically static — so a radially pulsating spherical star emits zero gravitational waves!

## Schwarzschild line element, event horizon and Kretschmann scalar

In Schwarzschild coordinates $(t, r, \theta, \phi)$ with signature $(-, +, +, +)$ and geometric units $G = c = 1$ (restoring $r_s = 2GM/c^2$ in SI units), the exterior vacuum metric of mass $M > 0$ is
$$ds^2 = -\left(1 - \frac{2M}{r}\right)dt^2 + \left(1 - \frac{2M}{r}\right)^{-1}dr^2 + r^2(d\theta^2 + \sin^2\theta\,d\phi^2).$$
At $r = r_s = 2M$, $g_{tt} \to 0$ and $g_{rr} \to \infty$, yet the coordinate-invariant **Kretschmann curvature scalar** $K = R_{\mu\nu\rho\sigma}R^{\mu\nu\rho\sigma} = \frac{48M^2}{r^6}$ remains completely finite at the horizon ($K(r_s) = \frac{3}{4M^4}$)! Transforming to Eddington-Finkelstein or **Kruskal-Szekeres** coordinates shows $r = 2M$ is a smooth null hypersurface (the event horizon) across which future-directed light cones tip inward, trapping every causal curve inside $r < 2M$ until it hits the true curvature singularity $K \to \infty$ at $r = 0$.

## Effective potential, photon sphere and ISCO

Because Schwarzschild spacetime is static ($\partial_t$ Killing) and spherically symmetric ($\partial_\phi$ Killing in the equatorial plane $\theta = \pi/2$), geodesic motion reduces to a 1D radial energy equation $\frac{1}{2}\dot{r}^2 + V_{\mathrm{eff}}(r) = \frac{1}{2}E^2$:
- For **massive particles** ($\epsilon = 1$): $V_{\mathrm{eff}}(r) = \frac{1}{2}\left(1 - \frac{2M}{r}\right)\left(1 + \frac{L^2}{r^2}\right) = \frac{1}{2} - \frac{M}{r} + \frac{L^2}{2r^2} - \frac{ML^2}{r^3}$. The extra general-relativistic $-\frac{ML^2}{r^3}$ term creates an unstable barrier at small $r$ and eliminates stable circular orbits below the **ISCO** radius $r_{\mathrm{ISCO}} = 6M = 3r_s$ (with minimum angular momentum $L_{\mathrm{ISCO}} = 2\sqrt{3}M$)!
- For **photons** ($\epsilon = 0$): $V_{\mathrm{eff}}(r) = \frac{L^2}{2r^2}\left(1 - \frac{2M}{r}\right)$, peaking at the unstable **photon sphere** $r_{\mathrm{ph}} = 3M = \frac{3}{2}r_s$!

## Birkhoff's theorem and gravitational redshift

**Birkhoff's theorem** proves that EVERY $C^2$ spherically symmetric solution of the vacuum Einstein equations $R_{\mu\nu} = 0$ (even without assuming time-independence!) is locally isometric to a patch of the Schwarzschild manifold (or flat Minkowski space when $M = 0$). For a static observer held at radius $r > r_s$, proper time ticks slower than coordinate time at infinity by $d\tau = \sqrt{1 - r_s/r}\,dt$, giving exact **gravitational redshift** $1 + z = \frac{\lambda_{\infty}}{\lambda_{\mathrm{emit}}} = \left(1 - \frac{r_s}{r}\right)^{-1/2}$.

## Definition

The **Schwarzschild spacetime** of mass $M > 0$ (in geometric units $G = c = 1$) is the maximally extended smooth vacuum solution (Kruskal manifold) containing the exterior static region $r > r_s = 2M$ with metric
$$ds^2 = -\left(1 - \frac{2M}{r}\right)dt^2 + \left(1 - \frac{2M}{r}\right)^{-1}dr^2 + r^2\,d\Omega^2.$$
The **Schwarzschild radius** is $r_s = 2GM/c^2$, the **photon sphere** is $r_{\mathrm{ph}} = 3M$ and the **ISCO** is $r_{\mathrm{ISCO}} = 6M$.

## Theorem

**Birkhoff's Theorem and Circular Orbit Stability.**
1. Any spherically symmetric $C^2$ solution of the 4D vacuum Einstein equations $R_{\mu\nu} = 0$ is locally isometric to the Schwarzschild spacetime for some constant $M \in \mathbb{R}$ (and hence admits a fourth Killing vector field $\partial_t$, timelike for $r > 2M$).
2. In the exterior Schwarzschild spacetime ($M > 0$), circular timelike geodesics exist for all $r > 3M$ and are stable if and only if $r \ge 6M$.

## Proof

For (1), write the most general spherically symmetric 4D metric in areal-radius coordinates $(t, r, \theta, \phi)$ (where $r$ is defined intrinsically by $4\pi r^2 = \text{Area}(S^2)$ and $g_{tr}$ is diagonalized via a time redefinition):
$$ds^2 = -e^{2\alpha(t, r)}dt^2 + e^{2\beta(t, r)}dr^2 + r^2(d\theta^2 + \sin^2\theta\,d\phi^2).$$
Computing the Ricci components gives $R_{tr} = \frac{2}{r}\partial_t\beta$. Thus vacuum $R_{tr} = 0$ forces $\partial_t\beta = 0$, so $\beta = \beta(r)$ is strictly independent of $t$! Next, the linear combination $e^{-2\alpha}R_{tt} + e^{-2\beta}R_{rr} = \frac{2}{r}\partial_r(\alpha + \beta) = 0$ forces $\alpha(t, r) + \beta(r) = f(t)$. Redefining the time coordinate $d\tilde{t} = e^{f(t)}dt$ absorbs $f(t)$ cleanly, making $\alpha(r) = -\beta(r)$ completely time-independent! Finally, the angular equation $R_{\theta\theta} = 1 - \frac{d}{dr}(r e^{-2\beta}) = 0$ integrates directly to $r e^{-2\beta} = r - 2M$ for a constant $2M$, giving $e^{2\alpha} = e^{-2\beta} = 1 - \frac{2M}{r}$ — the exact static Schwarzschild metric!

For (2), differentiate the massive effective potential $V_{\mathrm{eff}}(r) = \frac{1}{2} - \frac{M}{r} + \frac{L^2}{2r^2} - \frac{ML^2}{r^3}$:
$$V'_{\mathrm{eff}}(r) = \frac{M}{r^2} - \frac{L^2}{r^3} + \frac{3ML^2}{r^4} = 0 \implies L^2 = \frac{Mr^2}{r - 3M},$$
which requires $r > 3M$ for real $L$. Substituting $L^2 = \frac{Mr^2}{r - 3M}$ into the second derivative gives
$$V''_{\mathrm{eff}}(r) = -\frac{2M}{r^3} + \frac{3L^2}{r^4} - \frac{12ML^2}{r^5} = \frac{M(r - 6M)}{r^3(r - 3M)}.$$
Stability requires $V''_{\mathrm{eff}}(r) \ge 0$, which holds if and only if $r \ge 6M$, establishing $r_{\mathrm{ISCO}} = 6M$.

## Worked example

Consider a Schwarzschild black hole with geometric mass $M = 5\,\text{km}$ (so $r_s = 2M = 10\,\text{km}$).
- Event horizon: $r_s = 10\,\text{km}$; photon sphere: $r_{\mathrm{ph}} = 3M = 15\,\text{km}$; ISCO: $r_{\mathrm{ISCO}} = 6M = 30\,\text{km}$.
- Kretschmann scalar at the horizon: $K(r_s) = \frac{48M^2}{(2M)^6} = \frac{3}{4M^4} = \frac{3}{4(625)} = 0.0012\,\text{km}^{-4}$ (completely finite!).
- A static beacon hovering at $r = 16\,\text{km}$ emits light of wavelength $\lambda_{\mathrm{emit}} = 400\,\text{nm}$. Its gravitational redshift factor is
$$1 + z = \left(1 - \frac{10}{16}\right)^{-1/2} = \left(\frac{6}{16}\right)^{-1/2} = \sqrt{\frac{8}{3}} \approx 1.633,$$
At $r = \frac{25}{16}r_s = 15.625\,\text{km}$, $\sqrt{1 - r_s/r} = \frac{3}{5} = 0.6$, giving exact gravitational redshift $z = \frac{5}{3} - 1 = \frac{2}{3}$.

## Counterexample

Birkhoff's theorem requires **vacuum** ($T_{\mu\nu} = 0$, $\Lambda = 0$) and **spherical symmetry**; moreover, in the interior region $r < 2M$, the Killing vector $\partial_t$ becomes **spacelike** ($g_{tt} > 0$), so the spacetime inside the horizon is **dynamical (not static!)** even though it is isometric to the Schwarzschild metric! If we drop spherical symmetry (say an axially symmetric pulsating quadrupole mass), the exterior vacuum metric is NOT time-independent and radiates gravitational waves. If we add a nonzero cosmological constant $\Lambda \neq 0$, the unique spherically symmetric solution shifts to the Schwarzschild-de Sitter metric $f(r) = 1 - \frac{2M}{r} - \frac{\Lambda}{3}r^2$.

### Common mistake

Students often interpret the blow-up of $g_{rr} = (1 - 2M/r)^{-1}$ at $r = 2M$ as a physical singularity where tidal forces become infinite, or claim a falling observer takes infinite *proper* time to reach the horizon. In fact, $K(2M) = \frac{3}{4M^4}$ is finite (even tiny for supermassive black holes!); a freely falling observer crosses $r = 2M$ in **finite proper time** (only the distant Schwarzschild coordinate time $t$ diverges!).

## Related concepts

This lesson builds on Stress-energy conservation and Einstein field equations. It provides the foundation for Rotating Kerr metric, ergosphere and frame dragging.
