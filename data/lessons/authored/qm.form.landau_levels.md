# Charged particle in a magnetic field and Landau levels

Classically, a charge $q$ of mass $m$ in a uniform magnetic field $\mathbf{B} = B\hat{\mathbf{z}}$ executes circular cyclotron orbits at frequency $\omega_c = |q|B/m$ with arbitrary continuous energy. In 1930 Lev Landau solved the minimally coupled quantum Hamiltonian $\hat{H} = (\hat{\mathbf{p}} - q\mathbf{A})^2/(2m)$ and discovered that transverse motion quantizes into a harmonic-oscillator ladder $E_n = (n + \frac{1}{2})\hbar\omega_c$ ($n = 0, 1, 2, \dots$) with macroscopic degeneracy equal to magnetic flux divided by the flux quantum $\Phi_0 = h/|q|$. Landau quantization drives the integer and fractional quantum Hall effects.

## Minimal coupling and Landau gauge mapping to QHO

In Landau gauge $\mathbf{A} = (0, Bx, 0)$, translation invariance in $y$ and $z$ conserves $p_y = \hbar k_y$ and $p_z = \hbar k_z$. Separating $\psi = e^{i(k_y y + k_z z)}\chi(x)$ turns $x$-motion into a 1D harmonic oscillator of frequency $\omega_c = |q|B/m$ centered at guiding center $x_0 = \hbar k_y/(qB)$.

## Landau level energies and magnetic length

Solving the shifted oscillator gives $E(n, k_z) = (n + \frac{1}{2})\hbar\omega_c + \hbar^2 k_z^2/(2m)$ ($n = 0, 1, 2, \dots$). In a 2D electron gas ($k_z$ frozen), discrete levels $E_n = (n + \frac{1}{2})\hbar\omega_c$ carry characteristic magnetic length $\ell_B = \sqrt{\hbar/(|q|B)}$.

## Flux quantum and macroscopic Landau degeneracy

Requiring $0 \le x_0 \le L_x$ with periodic spacing $\Delta k_y = 2\pi/L_y$ yields degeneracy $g = |q|B L_x L_y/h = \Phi/\Phi_0$ per spin state, where $\Phi = B A$ is total magnetic flux and $\Phi_0 = h/|q| \approx 4.136 \times 10^{-15}\,\mathrm{T\cdot m^2}$ is the flux quantum.

## Definition

For mass $m > 0$ ($\mathrm{kg}$), charge $q$ ($\mathrm{C}$) and uniform field $B > 0$ ($\mathrm{T}$) over area $A = L_x L_y$ ($\mathrm{m^2}$):
$$\omega_c = \frac{|q|B}{m}, \qquad \ell_B = \sqrt{\frac{\hbar}{|q|B}}, \qquad \Phi_0 = \frac{h}{|q|},$$
$$E_n = \left(n + \frac{1}{2}\right)\hbar\omega_c \quad (n \in \mathbb{Z}_{\ge 0}), \qquad g = \frac{B A}{\Phi_0}, \qquad n_{\text{2D}} = \frac{g}{A} = \frac{|q|B}{h} = \frac{1}{2\pi\ell_B^2}.$$

## Derivation

In 2D with Landau gauge $\mathbf{A} = (0, Bx, 0)$, $\hat{H} = \frac{\hat{p}_x^2}{2m} + \frac{(\hat{p}_y - q B \hat{x})^2}{2m}$. Substituting $\psi = e^{i k_y y}\chi(x)$ gives
$$\left[\frac{\hat{p}_x^2}{2m} + \frac{1}{2}m\omega_c^2\left(x - \frac{\hbar k_y}{qB}\right)^2\right]\chi(x) = E\chi(x),$$
an exact QHO of frequency $\omega_c = |q|B/m$, fixing $E_n = (n + \frac{1}{2})\hbar\omega_c$ independently of $k_y$. Bounding $0 \le x_0 \le L_x$ limits $|k_y| \le |q|B L_x/\hbar$; dividing by $\Delta k_y = 2\pi/L_y$ yields $g = |q|B L_x L_y/(2\pi\hbar) = BA/\Phi_0$.

## Worked example

In a 2DEG with $\hbar\omega_c = 8.0\,\mathrm{meV}$ and flux $\Phi = 500\,\Phi_0$ holding $N_e = 1500$ spin-polarized electrons, find $E_3$, single-level degeneracy $g$, filling factor $\nu$ and Hall conductance $\sigma_{xy}$.

1. Level $n = 3$: $E_3 = (3 + 0.5)(8.0\,\mathrm{meV}) = 28.0\,\mathrm{meV}$. Unit check: $\mathrm{meV}$.
2. Degeneracy $g = \Phi/\Phi_0 = 500$; filling factor $\nu = N_e/g = 1500/500 = 3$, giving $\sigma_{xy} = 3\,e^2/h$.

## Limiting cases and validity

As $B \to 0$, $\hbar\omega_c \to 0$ and $\ell_B \to \infty$ recover the continuous 2D free-electron density of states $g/(A\,\hbar\omega_c) = m/(2\pi\hbar^2)$ (independent of $B$). Electron spin adds Zeeman splitting $\pm\frac{1}{2}g_s\mu_B B$; mild disorder broadens Landau spikes into localized states that create robust quantized Hall plateaus.

### Common mistake

Students often confuse canonical momentum $\hat{\mathbf{p}} = -i\hbar\nabla$ with gauge-invariant kinetic momentum $\hat{\boldsymbol{\pi}} = \hat{\mathbf{p}} - q\mathbf{A}$ or assume $E_n$ depends on the chosen gauge. Changing gauge alters $\psi$ by a local phase while leaving $E_n$ and $g = BA/\Phi_0$ strictly invariant.

## Related concepts

This lesson builds on Creation and annihilation ladder operators and Magnetic vector potential and Coulomb gauge.
