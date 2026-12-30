# Rotating Kerr metric, ergosphere and frame dragging

Astrophysical black holes carry angular momentum $J$, which breaks spherical symmetry down to axisymmetry and dramatically alters spacetime geometry. Roy Kerr's exact 1963 vacuum solution depends on just two parameters — mass $M$ and spin parameter $a = J/M$ (with $G = c = 1$) — and introduces a cross term $g_{t\phi} \neq 0$ that drags inertial frames around the rotation axis (**frame dragging**). Between the outer event horizon $r_+ = M + \sqrt{M^2 - a^2}$ and the outer **static limit** $r_{\mathrm{erg}}(\theta) = M + \sqrt{M^2 - a^2\cos^2\theta}$ lies the **ergosphere**, a region outside the horizon where no observer can remain stationary relative to distant stars and where the Penrose process can extract rotational energy directly from the black hole!

## Boyer-Lindquist metric and inner/outer horizons

In Boyer-Lindquist coordinates $(t, r, \theta, \phi)$ with $G = c = 1$ and signature $(-, +, +, +)$, define $\Sigma = r^2 + a^2\cos^2\theta$ and $\Delta = r^2 - 2Mr + a^2$. The Kerr line element is
$$ds^2 = -\left(1 - \frac{2Mr}{\Sigma}\right)dt^2 - \frac{4Mar\sin^2\theta}{\Sigma}\,dt\,d\phi + \frac{\Sigma}{\Delta}dr^2 + \Sigma\,d\theta^2 + \left(r^2 + a^2 + \frac{2Ma^2 r\sin^2\theta}{\Sigma}\right)\sin^2\theta\,d\phi^2.$$
When $0 \le |a| \le M$, $\Delta(r) = 0$ has two real roots: the **outer event horizon** $r_+ = M + \sqrt{M^2 - a^2}$ and the **inner Cauchy horizon** $r_- = M - \sqrt{M^2 - a^2}$ (notice $r_+ + r_- = 2M$ and $r_+ r_- = a^2$!). Setting $a = 0$ recovers Schwarzschild ($r_+ = 2M, r_- = 0$); setting $|a| = M$ yields an **extremal** Kerr black hole ($r_+ = r_- = M$).

## Ergosphere, static limit and frame dragging

Unlike Schwarzschild, the stationary Killing vector $\xi = \partial_t$ turns **spacelike** ($g_{tt} > 0$) BEFORE reaching the event horizon! Setting $g_{tt} = -(1 - 2Mr/\Sigma) = 0$ gives $r^2 - 2Mr + a^2\cos^2\theta = 0$, whose outer root is the **static limit** $r_{\mathrm{erg}}(\theta) = M + \sqrt{M^2 - a^2\cos^2\theta}$. At the poles ($\theta = 0, \pi$), $r_{\mathrm{erg}} = r_+$; at the equator ($\theta = \pi/2$), $r_{\mathrm{erg}} = 2M > r_+$ (for $a \neq 0$). Inside the **ergosphere** $r_+ < r < r_{\mathrm{erg}}(\theta)$, every future-directed timelike worldline MUST co-rotate with the black hole! A zero-angular-momentum observer (ZAMO, $L = p_\phi = 0$) is dragged around at the exact **frame-dragging angular velocity** $\omega(r, \theta) = -\frac{g_{t\phi}}{g_{\phi\phi}}$, which approaches the constant **horizon angular velocity** $\Omega_H = \frac{a}{2Mr_+} = \frac{a}{r_+^2 + a^2}$ as $r \to r_+$.

## Penrose process and irreducible mass bound

Because $\xi = \partial_t$ is spacelike inside the ergosphere, a particle inside $r_+ < r < r_{\mathrm{erg}}$ can have **negative Killing energy** $E = -p_\mu\xi^\mu < 0$ while still moving forward in time! In the Penrose process, splitting a body inside the ergosphere so one fragment with $E_1 < 0$ falls across $r_+$ allows the escaping fragment to emerge with $E_2 = E_0 - E_1 > E_0$, mining the black hole's spin energy. Hawking's area theorem ($A = 8\pi M r_+ = 4\pi(r_+^2 + a^2)$ never decreases) limits the extractable energy via the **irreducible mass** $M_{\mathrm{irr}} = \sqrt{\frac{A}{16\pi}} = \sqrt{\frac{M r_+}{2}}$: even for an extremal Kerr black hole ($a = M$), at most $1 - \frac{1}{\sqrt{2}} \approx 29.29\%$ of $M$ can be extracted!

## Definition

The **Kerr spacetime** of mass $M > 0$ and spin parameter $a = J/M$ ($|a| \le M$, $G = c = 1$) is the stationary axisymmetric vacuum metric in Boyer-Lindquist coordinates with $\Delta = r^2 - 2Mr + a^2$ and $\Sigma = r^2 + a^2\cos^2\theta$. Its **event horizon** is $r_+ = M + \sqrt{M^2 - a^2}$, its **ergosphere** is the region $r_+ < r < M + \sqrt{M^2 - a^2\cos^2\theta}$, its **horizon angular velocity** is $\Omega_H = \frac{a}{2Mr_+}$ and its **horizon area** is $A_H = 8\pi M r_+$.

## Theorem

**Frame Dragging, Horizon Rigidity and Penrose Area Bound.** For a sub-extremal or extremal Kerr black hole ($0 \le a \le M$):
1. Every zero-angular-momentum observer ($p_\phi = 0$) rotates at angular velocity $\frac{d\phi}{dt} = \omega(r, \theta) = -\frac{g_{t\phi}}{g_{\phi\phi}}$, which is independent of $\theta$ on the horizon and equals $\Omega_H = \frac{a}{r_+^2 + a^2} = \frac{a}{2Mr_+}$.
2. The linear combination $\chi = \partial_t + \Omega_H \partial_\phi$ is a Killing vector field that is **null** on the horizon $r = r_+$.
3. Any classical process dropping energy $\delta M$ and angular momentum $\delta J$ into the black hole while preserving future-directedness satisfies $\delta M \ge \Omega_H \delta J$, which is equivalent to non-decrease of horizon area $\delta A_H \ge 0$ and irreducible mass $\delta M_{\mathrm{irr}} \ge 0$.

## Proof

For (1), a ZAMO has vanishing axial Killing momentum $p_\phi = g_{\phi t}\dot{t} + g_{\phi\phi}\dot{\phi} = 0$. Dividing by $\dot{t} > 0$ gives immediately
$$\omega(r, \theta) = \frac{d\phi}{dt} = -\frac{g_{t\phi}}{g_{\phi\phi}} = \frac{2Mar}{(r^2 + a^2)\Sigma + 2Ma^2 r\sin^2\theta}.$$
At the horizon $r = r_+$, we have $r_+^2 + a^2 = 2Mr_+$ (since $\Delta(r_+) = 0$). Substituting $2Mr_+ = r_+^2 + a^2$ into the denominator gives
$$(r_+^2 + a^2)\Sigma + (r_+^2 + a^2)a^2\sin^2\theta = (r_+^2 + a^2)\bigl(r_+^2 + a^2\cos^2\theta + a^2\sin^2\theta\bigr) = (r_+^2 + a^2)^2.$$
Meanwhile the numerator is $a(r_+^2 + a^2)$, so $\omega(r_+, \theta) = \frac{a}{r_+^2 + a^2} = \frac{a}{2Mr_+} = \Omega_H$, independent of $\theta$!

For (2), compute $g(\chi, \chi) = g_{tt} + 2\Omega_H g_{t\phi} + \Omega_H^2 g_{\phi\phi}$ using $g_{t\phi} = -\omega g_{\phi\phi}$: at $r = r_+$, $\omega = \Omega_H$, so $g(\chi, \chi) = g_{tt} - \frac{g_{t\phi}^2}{g_{\phi\phi}} = \frac{g_{tt}g_{\phi\phi} - g_{t\phi}^2}{g_{\phi\phi}}$. A direct algebraic check of the Kerr metric yields the exact identity $g_{tt}g_{\phi\phi} - g_{t\phi}^2 = -\Delta\sin^2\theta$, which vanishes identically on $\Delta(r_+) = 0$! Hence $\chi$ is null on the entire event horizon (a Killing horizon).

For (3), any particle crossing $r = r_+$ has a future-directed causal four-momentum $p^\mu$, while $\chi^\mu$ is future-directed null on $r = r_+$; therefore $-p_\mu \chi^\mu \ge 0$. Substituting $E = -p_t = \delta M$ and $L = p_\phi = \delta J$ gives
$$0 \le -p_\mu(\partial_t^\mu + \Omega_H\partial_\phi^\mu) = \delta M - \Omega_H\delta J \implies \delta M \ge \Omega_H\delta J.$$
Now differentiate $M_{\mathrm{irr}}^2 = \frac{1}{2}M r_+ = \frac{1}{2}\bigl(M^2 + \sqrt{M^4 - J^2}\bigr)$:
$$\delta(M_{\mathrm{irr}}^2) = \frac{M r_+}{\sqrt{M^4 - J^2}}\left(M\,\delta M - \frac{J}{2Mr_+}\delta J\cdot M\right) = \frac{M^2 r_+}{\sqrt{M^4 - J^2}}\bigl(\delta M - \Omega_H \delta J\bigr) \ge 0,$$
proving $\delta M_{\mathrm{irr}} \ge 0$ and $\delta A_H = 16\pi\,\delta(M_{\mathrm{irr}}^2) \ge 0$!

## Worked example

Consider a Kerr black hole with mass $M = 10$ and spin parameter $a = 6$ (so $J = aM = 60$, $G = c = 1$).
- Horizon radii: $\sqrt{M^2 - a^2} = \sqrt{100 - 36} = 8$, so $r_+ = 10 + 8 = 18$ and $r_- = 10 - 8 = 2$.
- Equatorial static limit ($\theta = \pi/2$): $r_{\mathrm{erg}}(\pi/2) = 2M = 20$, giving an equatorial ergosphere thickness $r_{\mathrm{erg}} - r_+ = 20 - 18 = 2$.
- Horizon angular velocity: $\Omega_H = \frac{a}{2Mr_+} = \frac{6}{2(10)(18)} = \frac{6}{360} = \frac{1}{60}$.
- Irreducible mass squared: $M_{\mathrm{irr}}^2 = \frac{M r_+}{2} = \frac{10(18)}{2} = 90$, so $M_{\mathrm{irr}} = \sqrt{90} \approx 9.487$ and maximum extractable rotational energy is $M - M_{\mathrm{irr}} \approx 0.513$.

## Counterexample

If the spin exceeds the extremal bound ($|a| > M$, **over-extremal Kerr**), the discriminant $M^2 - a^2 < 0$ is negative and $\Delta(r) = r^2 - 2Mr + a^2$ has **no real roots**! There is NO event horizon at all: the ring singularity $\Sigma = 0$ ($r = 0, \theta = \pi/2$) becomes a **naked singularity** visible to distant observers, violating Penrose's weak cosmic censorship conjecture and furthermore exposing closed timelike curves in the region near $r < 0$. Notice also that **Birkhoff's theorem fails** for rotating axisymmetric spacetimes: unlike Schwarzschild, the exterior metric of a rotating star is NOT uniquely Kerr (multipole moments differ from Kerr's rigid $Q_2 = -M a^2$).

### Common mistake

Students often confuse the **ergosphere boundary** $r_{\mathrm{erg}}(\theta)$ (where $g_{tt} = 0$) with the **event horizon** $r_+$ (where $\Delta = 0$). Unlike Schwarzschild where both coincide at $r = 2M$, in Kerr spacetime a rocket inside the ergosphere $r_+ < r < r_{\mathrm{erg}}$ CANNOT hover at fixed $\phi$, yet it CAN still escape cleanly back to spatial infinity — only crossing $r_+$ is a point of no return!

## Related concepts

This lesson builds on Schwarzschild spacetime, event horizon and Birkhoff theorem. It underpins black-hole thermodynamics, astrophysics of accretion disks and the Kerr uniqueness (no-hair) theorem.
