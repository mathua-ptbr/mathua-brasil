# Quantum density of states in momentum space

Replacing discrete sums over quantum wavevectors $\mathbf{k}$ with smooth integrals requires knowing how many single-particle orbitals pack into each energy interval $[E, E + dE]$. That weighting function — the **density of states** $g(E)$ — depends purely on spatial dimensionality $d$, the dispersion relation $E(k)$ and internal spin degeneracy $g_s$. It is the geometric backbone of Fermi gases, Bose-Einstein condensates, Planck radiation and Debye phonons.

## Momentum-space k-state counting in a cubic box

For a particle in a 3D cubic box of volume $V = L^3$ with periodic boundary conditions, allowed wavevectors form a grid $k_i = 2\pi n_i / L$ with spacing $2\pi/L$, so each orbital occupies $k$-space volume $(2\pi)^3 / V$. Including spin degeneracy $g_s$, the total number of orbitals with $|\mathbf{k}| \le k$ is
$$N(k) = g_s \frac{\frac{4}{3}\pi k^3}{(2\pi)^3/V} = g_s \frac{V k^3}{6\pi^2}.$$

## Energy density of states g(E) in 1D, 2D and 3D

For non-relativistic particles with quadratic dispersion $E = \hbar^2 k^2 / (2m)$, converting $N(k)$ to $N(E)$ and differentiating gives $g(E) = dN/dE \propto E^{d/2 - 1}$:
$$g_{3\text{D}}(E) = g_s \frac{V}{4\pi^2}\left(\frac{2m}{\hbar^2}\right)^{3/2} E^{1/2}, \qquad g_{2\text{D}}(E) = g_s \frac{A m}{2\pi \hbar^2}\text{ (constant)}, \qquad g_{1\text{D}}(E) \propto E^{-1/2}.$$

## Spin degeneracy and relativistic linear-dispersion DOS

For massless bosons (photons or acoustic phonons with $E = \hbar c k$ and polarization count $g_s$), substituting $k = E/(\hbar c)$ into $N(k)$ in 3D gives
$$N(E) = g_s \frac{V E^3}{6\pi^2 (\hbar c)^3} \implies g_{\text{rel}}(E) = g_s \frac{V E^2}{2\pi^2 (\hbar c)^3} \propto E^2.$$

## Definition

The **density of states** $g(E) = dN/dE$ has SI unit $\text{J}^{-1}$ (or $\text{J}^{-1}\text{m}^{-3}$ per unit volume), so $g(E)\,dE$ is the dimensionless number of single-particle quantum states in $[E, E + dE]$. Here $V$ ($\text{m}^3$), $k$ ($\text{m}^{-1}$) and $\hbar = 1.055 \times 10^{-34}\text{ J}\cdot\text{s}$.

## Derivation

With hard-wall boundary conditions $\psi = 0$ on the faces of a cube of side $L$, $k_x, k_y, k_z = \pi n_i / L$ with *positive* integers $n_i \ge 1$, giving $k$-cell volume $(\pi/L)^3$ restricted to the positive octant ($\frac{1}{8}$ of the sphere). Thus
$$N(k) = g_s \frac{\frac{1}{8}\left(\frac{4}{3}\pi k^3\right)}{(\pi/L)^3} = g_s \frac{V k^3}{6\pi^2},$$
identical to periodic boundary conditions. Substituting $k = \sqrt{2mE}/\hbar$ gives $N(E) = g_s \frac{V}{6\pi^2}(2m/\hbar^2)^{3/2} E^{3/2}$; differentiating with respect to $E$ produces $g_{3\text{D}}(E) = g_s \frac{V}{4\pi^2}(2m/\hbar^2)^{3/2} E^{1/2}$.

## Worked example

A 3D non-relativistic gas ($g(E) = C V E^{1/2}$) has $g(E_0) = 1.20 \times 10^{22}\text{ J}^{-1}$ at $E_0 = 4.0\text{ eV}$ in volume $V_0$. Find $g(E)$ when energy rises to $E_1 = 9.0\text{ eV}$ and volume doubles to $V_1 = 2 V_0$. Also find the ratio $N_{\text{rel}}(2E)/N_{\text{rel}}(E)$ for 3D photons.

Because $g_{3\text{D}}(E) \propto V E^{1/2}$:
$$g(E_1, V_1) = g(E_0, V_0)\left(\frac{V_1}{V_0}\right)\left(\frac{E_1}{E_0}\right)^{1/2} = (1.20 \times 10^{22})(2)\sqrt{\frac{9.0}{4.0}} = (2.40 \times 10^{22})(1.5) = 3.60 \times 10^{22}\text{ J}^{-1}.$$
For 3D photons, $N(E) \propto E^3$, so doubling the cutoff energy multiplies the state count by $2^3 = 8$. Dimensional check: all ratios are dimensionless, preserving $\text{J}^{-1}$.

## Limiting cases and validity

In the macroscopic limit $L \to \infty$, level spacing $\Delta E \propto L^{-2} \to 0$ becomes much smaller than $k_B T$, justifying the continuum integral $\sum_k \to \int g(E)\,dE$. In mesoscopic quantum dots or nanowires where $\Delta E \gtrsim k_B T$, the continuum DOS fails and discrete energy levels must be summed directly. Note also that $g_{3\text{D}}(0) = 0$, which suppresses low-energy states unless a macroscopic ground-state condensate forms separately (as in BEC).

### Common mistake

Forgetting to divide by 8 when using hard-wall $k_i = \pi n_i / L$ (counting all eight octants instead of only $n_i > 0$) overcounts $N(k)$ and $g(E)$ by a factor of 8. Periodic boundary conditions avoid this sign pitfall automatically.

## Related concepts

This lesson builds on Microcanonical ensemble and phase-space volume and Triple integrals over a box. It directly supports Indistinguishable bosons and fermions in grand canonical ensembles and Time-dependent perturbations and Fermi's golden rule.
