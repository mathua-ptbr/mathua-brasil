# Identical particles, bosons, fermions and Pauli exclusion

Classical objects can always be painted or tracked continuously to distinguish particle 1 from particle 2. Two electrons, two photons or two helium-4 atoms are fundamentally indistinguishable: exchanging labels via $\hat{P}_{12}$ must leave every observable probability unchanged, forcing multi-particle wavefunctions to be either totally symmetric (bosons, integer spin) or totally antisymmetric (fermions, half-integer spin). That single minus sign creates Pauli exclusion, the periodic table, covalent exchange forces, white-dwarf pressure and Bose-Einstein condensation.

## Exchange symmetry and the spin-statistics theorem

Because $\hat{P}_{12}^2 = \hat{I}$, exchange eigenvalues are strictly $+1$ (bosons, integer spin) or $-1$ (fermions, half-integer spin). A composite atom or nucleus is a boson if it holds an even number of fermions and a fermion if it holds an odd number.

## Slater determinants and Pauli exclusion principle

Antisymmetrizing $N$ non-interacting fermions in spin-orbitals $\phi_1, \dots, \phi_N$ gives the Slater determinant $\Psi = (N!)^{-1/2}\det[\phi_a(x_b)]$. Any duplicate state makes two rows identical so $\Psi \equiv 0$ (Pauli exclusion). For two electrons, symmetric spatial orbitals pair with spin singlet ($S = 0$) while antisymmetric spatial orbitals pair with spin triplet ($S = 1$).

## Many-body state counting and exchange interaction

Placing $N$ particles into $g$ single-particle states yields $g^N$ states for distinguishable particles, $\binom{N + g - 1}{N}$ for bosons and $\binom{g}{N}$ for fermions. Exchange symmetry also alters mean squared separation $\langle(x_1 - x_2)^2\rangle$, pulling bosons closer and pushing spatially antisymmetric triplet fermions apart (lowering Coulomb repulsion).

## Definition

With $\hat{P}_{ij}^2 = \hat{I}$, $\hat{P}_{ij}\Psi = +\Psi$ (bosons) or $-\Psi$ (fermions). For orthonormal $\psi_a, \psi_b$ ($a \neq b$): $\Psi_\pm(1,2) = [\psi_a(1)\psi_b(2) \pm \psi_b(1)\psi_a(2)]/\sqrt{2}$. Many-body microstate counts for $N$ particles in $g$ states are
$$\Omega_{\text{dist}} = g^N, \qquad \Omega_{\text{boson}} = \binom{N + g - 1}{N}, \qquad \Omega_{\text{fermion}} = \binom{g}{N}.$$

## Derivation

Expanding $\langle(x_1 - x_2)^2\rangle = \langle x_1^2\rangle + \langle x_2^2\rangle - 2\langle x_1 x_2\rangle$ in $\Psi_\pm$ gives $\langle x_1 x_2\rangle_\pm = \langle x\rangle_a\langle x\rangle_b \pm |\langle a|x|b\rangle|^2$, so $\langle(x_1 - x_2)^2\rangle_\pm = \langle(x_1 - x_2)^2\rangle_D \mp 2|\langle a|x|b\rangle|^2$. Symmetric spatial states attract statistically while antisymmetric spatial states repel statistically.

## Worked example

Place $N = 3$ non-interacting identical particles in a 1D infinite well ($E_n = n^2 E_1$, $E_1 = 2.0\,\mathrm{eV}$); also count microstates for $N = 3, g = 5$.

1. Bosons: 3 in $n = 1 \implies 6.0\,\mathrm{eV}$. Unpolarized spin-1/2 fermions: 2 in $n = 1$ plus 1 in $n = 2 \implies 12.0\,\mathrm{eV}$. Spin-polarized fermions: $n = 1, 2, 3 \implies (1 + 4 + 9)(2.0) = 28.0\,\mathrm{eV}$.
2. Microstates ($N = 3, g = 5$): $\Omega_{\text{boson}} = \binom{7}{3} = 35$ and $\Omega_{\text{fermion}} = \binom{5}{3} = 10$.

## Limiting cases and validity

When two identical particles have zero spatial overlap ($\langle a|x|b\rangle = 0$), exchange terms vanish and they act effectively distinguishable. For $g \gg N$ (dilute high-temperature gas), both $\binom{N+g-1}{N}$ and $\binom{g}{N}$ approach $g^N/N!$ (Maxwell-Boltzmann limit). In strictly 2D systems, fractional exchange phases allow anyons.

### Common mistake

Students often claim two electrons can never occupy the same spatial orbital. Because total $\Psi = \Psi_{\text{space}}\chi_{\text{spin}}$ must be antisymmetric, two electrons CAN share the exact same spatial orbital (as in helium $1s^2$) whenever their spins form the antisymmetric singlet $S = 0$.

## Related concepts

This lesson builds on Addition of angular momentum and Clebsch-Gordan series and Indistinguishable bosons and fermions in grand canonical ensembles.
