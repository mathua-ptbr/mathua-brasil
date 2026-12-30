# Commutators and generalized uncertainty

Why can a hydrogen atom carry sharp energy $E_n$, sharp $L^2$ and sharp $L_z$ simultaneously while never having sharp $L_x$ and $L_y$ together? The governing object is the commutator $[\hat{A}, \hat{B}] = \hat{A}\hat{B} - \hat{B}\hat{A}$. Two Hermitian observables share a complete common eigenbasis—allowing simultaneous disturbance-free measurement—if and only if they commute ($[\hat{A}, \hat{B}] = 0$). Whenever $[\hat{A}, \hat{B}] \neq 0$, Howard Robertson proved in 1929 that their spreads obey $\sigma_A\sigma_B \ge \frac{1}{2}|\langle[\hat{A}, \hat{B}]\rangle|$, unifying position-momentum, angular-momentum and spin complementarity.

## Commutator algebra and canonical identities

The commutator is bilinear, antisymmetric ($[\hat{B}, \hat{A}] = -[\hat{A}, \hat{B}]$) and obeys Leibniz rules $[\hat{A}, \hat{B}\hat{C}] = [\hat{A}, \hat{B}]\hat{C} + \hat{B}[\hat{A}, \hat{C}]$ and $[\hat{A}\hat{B}, \hat{C}] = \hat{A}[\hat{B}, \hat{C}] + [\hat{A}, \hat{C}]\hat{B}$. From $[\hat{x}, \hat{p}] = i\hbar$ follow $[\hat{x}^n, \hat{p}] = i\hbar n\hat{x}^{n-1}$ and $[f(\hat{x}), \hat{p}] = i\hbar f'(\hat{x})$.

## Compatible observables and complete sets (CSCO)

When $[\hat{A}, \hat{B}] = 0$, measuring $\hat{B}$ preserves a sharp $\hat{A}$ eigenvalue. A maximal mutually commuting set whose joint eigenvalues uniquely specify every basis vector—such as $\{\hat{H}, \hat{L}^2, \hat{L}_z\}$ for spinless hydrogen—forms a complete set of commuting observables (CSCO).

## Robertson generalized uncertainty inequality

For any Hermitian pair $\hat{A}, \hat{B}$ on normalized $|\psi\rangle$, $\sigma_A\sigma_B \ge \frac{1}{2}|\langle\psi|[\hat{A}, \hat{B}]|\psi\rangle|$. Unlike the constant canonical bound $\hbar/2$, the right side is state-dependent: $\sigma_{L_x}\sigma_{L_y} \ge \frac{\hbar}{2}|\langle L_z\rangle|$ vanishes when $\langle L_z\rangle = 0$.

## Definition

Define $[\hat{A}, \hat{B}] = \hat{A}\hat{B} - \hat{B}\hat{A}$, $\{\hat{A}, \hat{B}\} = \hat{A}\hat{B} + \hat{B}\hat{A}$ and $\Delta\hat{A} = \hat{A} - \langle\hat{A}\rangle\hat{I}$. For Hermitian $\hat{A}, \hat{B}$ (units of $A$ times $B$):
$$\sigma_A^2\sigma_B^2 \ge \left|\frac{1}{2i}\langle[\hat{A}, \hat{B}]\rangle\right|^2 + \left|\frac{1}{2}\langle\{\Delta\hat{A}, \Delta\hat{B}\}\rangle\right|^2 \implies \sigma_A\sigma_B \ge \frac{1}{2}\left|\langle[\hat{A}, \hat{B}]\rangle\right|.$$

## Derivation

Set $|f\rangle = \Delta\hat{A}|\psi\rangle$ and $|g\rangle = \Delta\hat{B}|\psi\rangle$. Cauchy-Schwarz yields $\sigma_A^2\sigma_B^2 = \langle f|f\rangle\langle g|g\rangle \ge |\langle f|g\rangle|^2 = (\mathrm{Re}\,\langle f|g\rangle)^2 + (\mathrm{Im}\,\langle f|g\rangle)^2$. Splitting $\Delta\hat{A}\Delta\hat{B} = \frac{1}{2}\{\Delta\hat{A}, \Delta\hat{B}\} + \frac{1}{2}[\hat{A}, \hat{B}]$ gives $\mathrm{Im}\,\langle f|g\rangle = \frac{1}{2i}\langle[\hat{A}, \hat{B}]\rangle$; dropping $(\mathrm{Re}\,\langle f|g\rangle)^2 \ge 0$ leaves $\sigma_A\sigma_B \ge \frac{1}{2}|\langle[\hat{A}, \hat{B}]\rangle|$.

## Worked example

Find the Robertson lower bound on (a) $\sigma_{x^3}\sigma_p$ when $\langle x^2\rangle = 9.0\,\mathrm{nm^2}$ and (b) $\sigma_{S_x}\sigma_{S_y}$ when $\langle S_z\rangle = 0.30\hbar$.

1. $[\hat{x}^3, \hat{p}] = 3i\hbar\hat{x}^2 \implies \sigma_{x^3}\sigma_p \ge 1.5\hbar(9.0\,\mathrm{nm^2}) = 13.5\,\hbar\cdot\mathrm{nm^2}$.
2. $[\hat{S}_x, \hat{S}_y] = i\hbar\hat{S}_z \implies \sigma_{S_x}\sigma_{S_y} \ge \frac{1}{2}\hbar(0.30\hbar) = 0.15\,\hbar^2$.

## Limiting cases and validity

When $[\hat{A}, \hat{B}] = 0$, the bound vanishes so simultaneous eigenstates exist. For $\hat{x}, \hat{p}$, $[\hat{x}, \hat{p}] = i\hbar$ recovers $\sigma_x\sigma_p \ge \hbar/2$. Even when $[\hat{A}, \hat{B}] \neq 0$, special states can give $\langle[\hat{A}, \hat{B}]\rangle = 0$ (such as $\ell = 0$ for $\hat{L}_x, \hat{L}_y$).

### Common mistake

Students often claim $[\hat{A}, \hat{B}] \neq 0$ forces $\sigma_A\sigma_B > 0$ on EVERY state. Because the bound uses $\langle[\hat{A}, \hat{B}]\rangle$, an $s$-orbital ($\ell = 0$) has $\sigma_{L_x} = \sigma_{L_y} = 0$.

## Related concepts

This lesson builds on Hermitian operators and spectral measurement and Heisenberg position-momentum uncertainty relation. It leads directly to Unitary time evolution and Heisenberg picture and Orbital angular momentum algebra.
