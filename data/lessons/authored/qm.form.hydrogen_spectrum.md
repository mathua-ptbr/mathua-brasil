# Hydrogen atom energy spectrum and degeneracy

The sharp optical emission lines of atomic hydrogen—the Lyman, Balmer and Paschen series—provided the decisive test of early quantum mechanics. Solving the radial Schrodinger equation for the attractive Coulomb potential $V(r) = -Z e^2/(4\pi\epsilon_0 r)$ predicts the exact Rydberg ladder $E_n = -13.6\,\mathrm{eV}\,Z^2/n^2$ ($n = 1, 2, 3, \dots$) with zero free parameters. Remarkably, nonrelativistic Coulomb energies depend ONLY on $n$, producing an accidental $\ell$-degeneracy of $n^2$ spatial states ($2n^2$ with spin) rooted in hidden $SO(4)$ Laplace-Runge-Lenz symmetry.

## Bohr radius and Coulomb energy eigenvalues

The Bohr radius is $a_0 = 4\pi\epsilon_0\hbar^2/(m_e e^2) \approx 0.0529\,\mathrm{nm}$ and the Rydberg energy is $E_R = 13.606\,\mathrm{eV}$. For any hydrogen-like ion of nuclear charge $Ze$ ($\mathrm{H}, \mathrm{He}^+, \mathrm{Li}^{2+}$), bound energies obey $E_n = -13.6\,\mathrm{eV}\,Z^2/n^2$ relative to ionization ($E = 0$).

## Rydberg transitions and spectral series

Dropping from $n_i$ to $n_f < n_i$ emits a photon of energy $\Delta E = E_R Z^2(1/n_f^2 - 1/n_i^2)$ and wavelength $\lambda = hc/\Delta E$. Transitions ending on $n_f = 1, 2, 3$ form the Lyman (UV), Balmer (visible) and Paschen (IR) series.

## Quantum numbers and accidental $n^2$ degeneracy

For principal quantum number $n \ge 1$, allowed subshells run $\ell = 0, \dots, n - 1$ with $2\ell + 1$ states each. Summing $\sum_{\ell=0}^{n-1}(2\ell + 1) = n^2$ gives spatial degeneracy; multiplying by 2 electron spins produces periodic shell capacities $2n^2 = 2, 8, 18, 32, \dots$.

## Definition

For reduced mass $\mu = m_e M/(m_e + M) \approx m_e$, nuclear charge $Z \in \mathbb{Z}^+$, $a_0 = 0.05292\,\mathrm{nm}$ and $E_R = 13.6\,\mathrm{eV}$:
$$E_n = -\frac{E_R Z^2}{n^2}, \qquad \Delta E_{n_i \to n_f} = E_R Z^2\left(\frac{1}{n_f^2} - \frac{1}{n_i^2}\right), \qquad g_{\text{orb}}(n) = n^2, \qquad g_{\text{tot}}(n) = 2n^2,$$
with Coulomb virial values $\langle T\rangle_n = -E_n$ and $\langle V\rangle_n = 2 E_n$.

## Derivation

Set $\kappa = \sqrt{-2\mu E}/\hbar$ and $\rho = \kappa r$ in the Coulomb radial TISE: $u'' = [1 - \rho_0/\rho + \ell(\ell + 1)/\rho^2]u$ with $\rho_0 = 2Z/(a_0\kappa)$. Substituting $u(\rho) = \rho^{\ell+1}e^{-\rho}\sum_{j=0}^\infty c_j\rho^j$ gives recursion
$$c_{j+1} = \frac{2(j + \ell + 1) - \rho_0}{(j + 1)(j + 2\ell + 2)}\,c_j.$$
Preventing exponential divergence $e^{+\rho}$ forces termination at $j_{\max} = n_r \ge 0$, setting $\rho_0 = 2(n_r + \ell + 1) = 2n$ ($n \ge \ell + 1$). Thus $\kappa = Z/(n a_0)$ and $E_n = -\hbar^2\kappa^2/(2\mu) = -E_R Z^2/n^2$.

## Worked example

An ion $\mathrm{Li}^{2+}$ ($Z = 3$) transitions from $n_i = 3$ to $n_f = 2$. Using $E_R = 13.6\,\mathrm{eV}$ and $hc = 1240\,\mathrm{eV\cdot nm}$, find $E_3$, $E_2$, $\Delta E$, $\lambda$ and $g_{\text{tot}}(3)$.

1. Energies ($Z^2 = 9$): $E_3 = -13.6(9)/9 = -13.6\,\mathrm{eV}$ and $E_2 = -13.6(9)/4 = -30.6\,\mathrm{eV}$. Unit check: $\mathrm{eV}$.
2. Photon: $\Delta E = -13.6 - (-30.6) = 17.0\,\mathrm{eV}$ and $\lambda = 1240/17.0 \approx 72.94\,\mathrm{nm}$.
3. Total degeneracy ($n = 3$): $g_{\text{tot}}(3) = 2(3^2) = 18$ states.

## Limiting cases and validity

As $n \to \infty$, $E_n \to 0^-$ approaches ionization while adjacent spacing $\Delta E \approx 2 E_R Z^2/n^3$ matches classical Kepler orbital frequency. Reduced mass $\mu$ halves positronium energies ($\mu = m_e/2 \implies E_1 = -6.8\,\mathrm{eV}$). Relativistic kinematics, spin-orbit coupling and the QED Lamb shift lift the $\ell$-degeneracy at order $\alpha^2 \sim 10^{-4}$.

### Common mistake

Students frequently drop the minus sign on bound energies $E_n = -13.6 Z^2/n^2\,\mathrm{eV}$ or scale hydrogen-like ions linearly with $Z$ instead of $Z^2$. Remember also that $\ell$ reaches at most $n - 1$.

## Related concepts

This lesson builds on Radial Schrodinger equation in central potentials and Electric potential and conservative electrostatic fields. It leads directly to Hydrogen radial wavefunctions and orbital nodes and Degenerate perturbation theory and fine structure.
