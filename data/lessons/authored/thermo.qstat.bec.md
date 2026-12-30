# Bose-Einstein condensation

When a 3D gas of non-interacting conserved bosons is cooled below a sharp critical temperature $T_c$, the continuum of excited momentum states can no longer hold all $N$ particles even at the maximum allowed fugacity $z = 1$. The surplus atoms have nowhere left to go except the single zero-momentum ground orbital, producing a macroscopic quantum matter wave — a **Bose-Einstein condensate (BEC)** — observable in ultracold alkali vapors and closely linked to superfluid liquid helium.

## Critical BEC transition temperature T_c and density scaling

Setting the saturated excited-state density equal to the total number density $n = N/V$ at $z = 1$ gives $n \lambda_T(T_c)^3 = \zeta(3/2) \approx 2.612$, solving to
$$T_c = \frac{2\pi \hbar^2}{m k_B}\left(\frac{n}{\zeta(3/2)}\right)^{2/3} \propto \frac{n^{2/3}}{m}.$$
Increasing density by a factor of 8 multiplies $T_c$ by $8^{2/3} = 4$; lighter atoms condense at higher temperatures.

## Condensate fraction N_0 / N below T_c

For $T < T_c$, $\mu$ stays pinned at $0^-$ ($z \approx 1$), so the excited-state population scales purely as $N_{\text{exc}} = V \zeta(3/2)/\lambda_T^3 = N(T/T_c)^{3/2}$. Conservation $N = N_0 + N_{\text{exc}}$ yields the **condensate fraction**:
$$\frac{N_0}{N} = 1 - \left(\frac{T}{T_c}\right)^{3/2} \quad (0 \le T \le T_c), \qquad \frac{N_0}{N} = 0 \quad (T \ge T_c).$$

## Excited-state thermal depletion and pressure below T_c

Particles in the $k = 0$ condensate carry zero kinetic energy, zero entropy and zero pressure. Only the $N_{\text{exc}}$ thermal atoms contribute to $U$ and $P = \frac{2}{3}U/V$, giving
$$U(T) \propto V T^{5/2}, \qquad P(T) \propto T^{5/2}\text{ (independent of }V\text{)}, \qquad C_V(T) \propto T^{3/2}\quad (T < T_c).$$

## Definition

**BEC critical temperature** $T_c$ has SI unit $\text{K}$; **condensate fraction** $N_0/N \in [0, 1]$ and $\zeta(3/2) \approx 2.6124$ are dimensionless; $n = N/V$ has unit $\text{m}^{-3}$.

## Derivation

Splitting the total particle count into the $k = 0$ orbital and the continuum integral over $k > 0$ gives
$$N = N_0 + \frac{V}{\lambda_T^3}g_{3/2}(z).$$
Because $g_{3/2}(z)$ increases monotonically on $(0, 1]$ to its maximum $\zeta(3/2)$, the excited states can hold at most $N_{\text{exc},\max}(T) = V \zeta(3/2)/\lambda_T^3 \propto V T^{3/2}$. Defining $T_c$ by $N_{\text{exc},\max}(T_c) = N$ gives $N_{\text{exc},\max}(T) = N(T/T_c)^{3/2}$ for all $T \le T_c$. Subtracting from $N$ yields $N_0/N = 1 - (T/T_c)^{3/2}$. Evaluating $U = \int_0^\infty \varepsilon g(\varepsilon) n_{\text{BE}}(\varepsilon)\,d\varepsilon$ at $z = 1$ yields $U = \frac{3}{2} \frac{\zeta(5/2)}{\zeta(3/2)} N k_B T (T/T_c)^{3/2} \propto V T^{5/2}$, so $P = \frac{2}{3}U/V = \frac{\zeta(5/2)}{\lambda_T^3} k_B T \propto T^{5/2}$ is independent of $V$.

## Worked example

An ultracold Bose gas in a uniform box has critical temperature $T_c = 400\text{ nK}$ and total atom count $N = 8.0 \times 10^5$. Find the condensate fraction and condensed atom count $N_0$ at $T = 100\text{ nK}$, and find the new $T_c$ if the density $n$ increases by a factor of 27.

At $T/T_c = 100/400 = 1/4$, $(T/T_c)^{3/2} = (1/4)^{3/2} = 1/8 = 0.125$:
$$\frac{N_0}{N} = 1 - 0.125 = 0.875, \qquad N_0 = 0.875 \times 8.0 \times 10^5 = 7.0 \times 10^5\text{ atoms}.$$
Increasing density by a factor of 27 scales $T_c$ by $27^{2/3} = 9$:
$$T_c' = 9 \times 400\text{ nK} = 3600\text{ nK}.$$
Dimensional check: $(T/T_c)^{3/2}$ and $27^{2/3}$ are dimensionless, preserving $\text{nK}$ and atom counts.

## Limiting cases and validity

As $T \to 0$, $N_0/N \to 1$ and $C_V \propto T^{3/2} \to 0$ in agreement with the third law. At $T = T_c$, $C_V(T)$ exhibits a famous cusp (continuous, with discontinuous slope) reaching $C_V(T_c) \approx 1.925 N k_B$, above the classical $\frac{3}{2}Nk_B$ value. In harmonically trapped gases ($g(\varepsilon) \propto \varepsilon^2$), the exponent changes to $N_0/N = 1 - (T/T_c)^3$.

### Common mistake

Applying $N_0/N = 1 - (T/T_c)^{3/2}$ to a 3D *harmonic trap* instead of a uniform box uses the wrong exponent ($3/2$ vs 3), or applying it at $T > T_c$ produces a negative condensate fraction. Always check both the confining potential and $T \le T_c$.

## Related concepts

This lesson builds on Bose-Einstein statistics and chemical potential bounds.
