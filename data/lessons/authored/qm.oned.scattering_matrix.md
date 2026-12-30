# One-dimensional scattering and transfer matrices

Solving a single potential barrier requires matching four boundary equations while multi-layer semiconductor superlattices, resonant-tunneling diodes and optical Bragg mirrors cascade dozens of barriers. Two $2\times 2$ matrix tools organize arbitrary 1D scattering cleanly: the scattering matrix ($S$-matrix) maps incoming wave amplitudes into outgoing amplitudes whereas the transfer matrix ($M$-matrix) propagates amplitudes from left to right so cascaded barriers simply multiply: $M_{\text{tot}} = M_N \cdots M_2 M_1$. Flux conservation and time-reversal symmetry constrain both matrices tightly.

## Scattering matrix and unitarity ($S^\dagger S = I$)

With $\psi = A e^{ikx} + B e^{-ikx}$ on the left and $F e^{ikx} + G e^{-ikx}$ on the right, $S = \begin{pmatrix} r_L & t_R \\ t_L & r_R \end{pmatrix}$ maps incoming $(A, G)^T$ to outgoing $(B, F)^T$. Flux conservation $|A|^2 + |G|^2 = |B|^2 + |F|^2$ forces unitarity $S^\dagger S = I$, so $|r_L|^2 + |t_L|^2 = 1$ and $r_L^* t_R + t_L^* r_R = 0$.

## Transfer matrix composition and determinant

The transfer matrix maps left amplitudes $(A, B)^T$ to right amplitudes $(F, G)^T$: $\binom{F}{G} = M\binom{A}{B}$. Cascading barriers across a free drift $d$ multiplies $M_{\text{tot}} = M_2 P(d) M_1$ with $P(d) = \mathrm{diag}(e^{ikd}, e^{-ikd})$. Equal asymptotic wavenumbers enforce $\det M = 1$, $M_{22} = M_{11}^*$ and $M_{21} = M_{12}^*$.

## Converting between $M$-matrix and $S$-matrix observables

Setting $G = 0$ (left incidence only) yields $t_L = 1/M_{22}$ and $r_L = -M_{21}/M_{22}$, giving $T = 1/|M_{22}|^2 = 1/(1 + |M_{21}|^2)$ and $R = |M_{21}|^2/|M_{22}|^2$. Resonant $T = 1$ occurs algebraically whenever $M_{21} = 0$.

## Definition

For a localized real potential with equal asymptotic wavenumber $k = \sqrt{2mE}/\hbar > 0$ ($\mathrm{m^{-1}}$), the dimensionless $2\times 2$ matrices $S$ and $M$ obey
$$\begin{pmatrix} B \\ F \end{pmatrix} = \begin{pmatrix} r_L & t_R \\ t_L & r_R \end{pmatrix}\begin{pmatrix} A \\ G \end{pmatrix}, \qquad \begin{pmatrix} F \\ G \end{pmatrix} = \begin{pmatrix} M_{11} & M_{12} \\ M_{21} & M_{22} \end{pmatrix}\begin{pmatrix} A \\ B \end{pmatrix},$$
with $S^\dagger S = I$, $S^T = S$ ($t_L = t_R = t$), $\det M = 1$, $T = 1/|M_{22}|^2$ and $R = |M_{21}|^2/|M_{22}|^2$.

## Derivation

Setting $A = 1, G = 0, B = r_L, F = t_L$ in $\binom{F}{G} = M\binom{A}{B}$ gives $0 = M_{21} + M_{22}r_L \implies r_L = -M_{21}/M_{22}$ and $t_L = M_{11} + M_{12}r_L = (\det M)/M_{22}$. Wronskian constancy $W(\psi_1, \psi_2) = \text{const}$ equates $2ik(A_1 B_2 - B_1 A_2) = 2ik(F_1 G_2 - G_1 F_2)$, proving $\det M = 1$ and $t_L = 1/M_{22}$. Flux conservation $|A|^2 - |B|^2 = |F|^2 - |G|^2$ gives $|M_{22}|^2 - |M_{21}|^2 = 1$, ensuring $R + T = (|M_{21}|^2 + 1)/|M_{22}|^2 = 1$.

## Worked example

A delta barrier has transfer matrix $M = \begin{pmatrix} 1 - 2i & -2i \\ 2i & 1 + 2i \end{pmatrix}$. Check $\det M = 1$ and compute $T$, $R$ and $t_L$.

1. Determinant: $(1 - 2i)(1 + 2i) - (-2i)(2i) = 5 - 4 = 1$.
2. Probabilities: $|M_{22}|^2 = 1 + 4 = 5 \implies T = 1/5 = 0.20$ and $R = 4/5 = 0.80$. Flux check: $R + T = 1$.
3. Amplitude: $t_L = 1/(1 + 2i) = (1 - 2i)/5$ with $|t_L|^2 = 0.20$.

## Limiting cases and validity

For $V \equiv 0$, $M = I$ gives $T = 1$ and $R = 0$. As $|M_{21}| \to \infty$, $T \to 0$ and $R \to 1$. In periodic crystals, allowed Bloch energy bands satisfy $|\mathrm{Tr}(M_{\text{cell}})| \le 2$ while $|\mathrm{Tr}(M_{\text{cell}})| > 2$ forms band gaps. Absorbing complex potentials break unitarity ($S^\dagger S < I$).

### Common mistake

Students often multiply $S$-matrices directly to combine two barriers ($S_{\text{tot}} \neq S_2 S_1$). Multiple internal reflections invalidate $S$-matrix multiplication; always convert to $M$-matrices, multiply $M_2 P(d) M_1$ and convert back to $S$.

## Related concepts

This lesson builds on Potential barriers and quantum tunneling and Matrix multiplication. It lays the groundwork for Scattering theory, Moller wave operators and S-matrix.
