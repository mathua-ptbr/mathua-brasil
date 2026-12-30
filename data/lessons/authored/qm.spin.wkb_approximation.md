# WKB semiclassical approximation and quantization

When a potential $V(x)$ varies slowly over one local de Broglie wavelength $\lambda(x) = h/p(x)$ ($|\mathrm{d}\lambda/\mathrm{d}x| \ll 1$), the Wentzel-Kramers-Brillouin (WKB) approximation produces accurate analytic wavefunctions, quantized bound energies and smooth-barrier tunneling rates. Matching oscillatory allowed-region waves to decaying forbidden tails across Airy turning points yields Bohr-Sommerfeld quantization (with Maslov phase offsets) and George Gamow's exponential tunneling law for nuclear alpha decay and field emission.

## WKB local wavelength and amplitude scaling

In a classically allowed region ($E > V$) with local momentum $p(x) = \sqrt{2m(E - V(x))}$, WKB waves read $\psi(x) \approx [C/\sqrt{p(x)}]\exp(\pm\frac{i}{\hbar}\int p(x)\,\mathrm{d}x)$. Probability density $|\psi|^2 \propto 1/p(x)$ matches classical dwell time: particles linger where they move slowest.

## Bohr-Sommerfeld WKB quantization with Maslov phases

Connecting across two smooth turning points $x_1, x_2$ adds $\pi/4$ phase per turning point, fixing $\int_{x_1}^{x_2} p(x)\,\mathrm{d}x = (n + \frac{1}{2})\pi\hbar$ ($n = 0, 1, 2, \dots$). One hard wall plus one smooth turning point gives $(n + \frac{3}{4})\pi\hbar$; two hard walls give $(n + 1)\pi\hbar$.

## WKB tunneling through smooth barriers (Gamow factor)

Across a smooth barrier $V(x) > E$ on $[x_1, x_2]$ with $\kappa(x) = \sqrt{2m(V(x) - E)}/\hbar$, WKB transmission obeys $T_{\text{WKB}} \approx \exp(-2\gamma)$ where $\gamma = \int_{x_1}^{x_2}\kappa(x)\,\mathrm{d}x$. This explains nuclear alpha half-lives spanning 24 orders of magnitude.

## Definition

With $p(x) = \sqrt{2m(E - V(x))}$ ($\mathrm{kg\cdot m/s}$) for $E > V$ and $\kappa(x) = \sqrt{2m(V(x) - E)}/\hbar$ ($\mathrm{m^{-1}}$) for $E < V$, under $|\hbar p'(x)|/p(x)^2 \ll 1$:
$$\int_{x_1}^{x_2} p(x)\,\mathrm{d}x = \left(n + \frac{\mu}{4}\right)\pi\hbar \quad (n \in \mathbb{Z}_{\ge 0}), \qquad T_{\text{WKB}} = e^{-2\gamma}, \qquad \gamma = \int_{x_1}^{x_2}\kappa(x)\,\mathrm{d}x,$$
where Maslov index $\mu = 2$ (two smooth turning points), $\mu = 3$ (one hard wall, one smooth) and $\mu = 4$ (two hard walls).

## Derivation

Substituting $\psi = A e^{i\phi}$ into $\psi'' + (p/\hbar)^2\psi = 0$ yields exact imaginary part $(A^2\phi')' = 0 \implies A = C/\sqrt{|\phi'|}$ and real part $A'' - A(\phi')^2 + (p/\hbar)^2 A = 0$. Dropping small $A''/A$ gives $\phi' = \pm p/\hbar$ and $\psi \approx C p^{-1/2}e^{\pm(i/\hbar)\int p\,\mathrm{d}x}$. Linearizing $V$ at each smooth turning point matches Airy asymptotics with $\pi/4$ phase shift per end, yielding $\int_{x_1}^{x_2} p\,\mathrm{d}x = (n + \frac{1}{2})\pi\hbar$.

## Worked example

Find WKB energies $E_n$ for the symmetric linear well $V(x) = F|x|$ ($F > 0$; turning points $\pm E/F$) and evaluate $E_2$ when $[9\pi^2\hbar^2 F^2/(32m)]^{1/3} = 1.00\,\mathrm{eV}$.

1. Action integral:
$$\int_{-E/F}^{E/F}\sqrt{2m(E - F|x|)}\,\mathrm{d}x = 2\sqrt{2m}\cdot\frac{2}{3F}E^{3/2} = \frac{4\sqrt{2m}}{3F}E^{3/2}.$$
Unit check: $\mathrm{kg^{1/2}\cdot J^{3/2}/(J/m)} = \mathrm{J\cdot s}$ (action).
2. Equating to $(n + \frac{1}{2})\pi\hbar$: $E_n = \left(\frac{9\pi^2\hbar^2 F^2}{32m}\right)^{1/3}(n + \frac{1}{2})^{2/3}$.
3. At $n = 2$: $E_2 = (2.5)^{2/3} \approx 1.84\,\mathrm{eV}$.

## Limiting cases and validity

WKB reproduces the EXACT spectrum for both the infinite square well and the harmonic oscillator. For general potentials, WKB grows asymptotically exact as $n \to \infty$ ($\hbar \to 0$). Tunneling formula $e^{-2\gamma}$ requires opaque barriers ($\gamma \gg 1$); right at a parabolic barrier peak ($\gamma = 0$), exact transmission is $\frac{1}{2}$ rather than 1.

### Common mistake

Students frequently apply $(n + \frac{1}{2})\pi\hbar$ to a gravitational bouncing well above a hard floor ($V(z) = mgz$ for $z > 0$, $\infty$ for $z \le 0$). One hard wall plus one smooth turning point shifts the quantization offset to $n + \frac{3}{4}$.

## Related concepts

This lesson builds on Potential barriers and quantum tunneling and The WKB approximation.
