# Double-well tunneling and level splitting

When two identical potential wells are separated by a finite barrier, a classical particle below the barrier top stays trapped forever in its starting well. Quantum tunneling couples the localized states $|L\rangle$ and $|R\rangle$, lifting their degeneracy into a lower symmetric ground state $|+\rangle = \frac{1}{\sqrt{2}}(|L\rangle + |R\rangle)$ and a higher antisymmetric excited state $|-\rangle = \frac{1}{\sqrt{2}}(|L\rangle - |R\rangle)$. Tunneling splitting explains covalent bonding in $\mathrm{H}_2^+$, the $24\,\mathrm{GHz}$ ammonia inversion maser ($\mathrm{NH}_3$) and superconducting flux qubits.

## Two-state tunneling Hamiltonian and level splitting

In the lowest localized basis $\{|L\rangle, |R\rangle\}$ of energy $E_0$, barrier tunneling introduces real negative coupling $\langle L|\hat{H}|R\rangle = -\Delta/2$ ($\Delta > 0$). Diagonalizing $H = \begin{pmatrix} E_0 & -\Delta/2 \\ -\Delta/2 & E_0 \end{pmatrix}$ yields $E_+ = E_0 - \Delta/2$ ($|+\rangle$) and $E_- = E_0 + \Delta/2$ ($|-\rangle$), split by $\Delta E = \Delta$.

## Coherent left-right tunneling oscillations

Starting in $|\psi(0)\rangle = |L\rangle = \frac{1}{\sqrt{2}}(|+\rangle + |-\rangle)$ produces $P_L(t) = \cos^2(\Delta t/(2\hbar))$ and $P_R(t) = \sin^2(\Delta t/(2\hbar))$. Complete left-to-right transfer occurs at half-period $t_{\text{flip}} = \pi\hbar/\Delta$.

## Asymmetric double wells and detuned mixing

Adding energy bias $\delta = E_R - E_L$ yields $H = \begin{pmatrix} E_0 - \delta/2 & -\Delta/2 \\ -\Delta/2 & E_0 + \delta/2 \end{pmatrix}$ with avoided-crossing eigenvalues $E_\pm = E_0 \mp \frac{1}{2}\sqrt{\delta^2 + \Delta^2}$ and reduced maximum transfer $P_{R,\max} = \Delta^2/(\delta^2 + \Delta^2)$.

## Definition

In $\{|L\rangle, |R\rangle\}$ with $E_0$, detuning $\delta \in \mathbb{R}$ and tunnel splitting $\Delta > 0$ ($\mathrm{J}$ or $\mathrm{eV}$):
$$H = \begin{pmatrix} E_0 - \delta/2 & -\Delta/2 \\ -\Delta/2 & E_0 + \delta/2 \end{pmatrix}, \qquad E_\pm = E_0 \mp \frac{1}{2}\sqrt{\delta^2 + \Delta^2}.$$
At $\delta = 0$ from $|L\rangle$: $P_L(t) = \cos^2(\Delta t/(2\hbar))$, $P_R(t) = \sin^2(\Delta t/(2\hbar))$, $t_{\text{flip}} = \pi\hbar/\Delta$ and $T_{\text{tun}} = 2\pi\hbar/\Delta$.

## Derivation

At $\delta = 0$, $\det(H - E I) = (E_0 - E)^2 - (\Delta/2)^2 = 0$ gives $E_\pm = E_0 \mp \Delta/2$ and $|\pm\rangle = (|L\rangle \pm |R\rangle)/\sqrt{2}$ (nodeless $|+\rangle$ sits lowest). Evolving $|L\rangle = (|+\rangle + |-\rangle)/\sqrt{2}$ yields $|\psi(t)\rangle = e^{-i E_0 t/\hbar}[\cos(\frac{\Delta t}{2\hbar})|L\rangle + i\sin(\frac{\Delta t}{2\hbar})|R\rangle]$, giving $P_R(t) = \sin^2(\Delta t/(2\hbar))$ peaking at $t_{\text{flip}} = \pi\hbar/\Delta$.

## Worked example

Ammonia has $\Delta = 1.00 \times 10^{-4}\,\mathrm{eV}$ ($\hbar = 6.58 \times 10^{-16}\,\mathrm{eV\cdot s}$). Find $t_{\text{flip}}$ at $\delta = 0$ plus gap $\Delta E(\delta)$ and $P_{R,\max}$ at detuning $\delta = 0.75 \times 10^{-4}\,\mathrm{eV}$.

1. Flip time: $t_{\text{flip}} = \pi(6.58 \times 10^{-16})/(1.00 \times 10^{-4}) \approx 2.07 \times 10^{-11}\,\mathrm{s} = 20.7\,\mathrm{ps}$. Unit check: $(\mathrm{eV\cdot s})/\mathrm{eV} = \mathrm{s}$.
2. Detuned gap: $\Delta E = \sqrt{0.75^2 + 1.00^2}\times 10^{-4} = 1.25 \times 10^{-4}\,\mathrm{eV}$.
3. Peak transfer: $P_{R,\max} = 1.00^2/1.25^2 = 0.64$.

## Limiting cases and validity

As barrier width $b \to \infty$, $\Delta \propto e^{-\kappa b} \to 0$ decouples the wells and $t_{\text{flip}} \to \infty$ (stabilizing chiral molecules). When $|\delta| \gg \Delta$, $P_{R,\max} \approx (\Delta/\delta)^2 \to 0$ suppresses tunneling. Two-state truncation requires $\Delta, |\delta|$ far below the intra-well excitation gap.

### Common mistake

Students frequently confuse the full oscillation period $T_{\text{tun}} = 2\pi\hbar/\Delta$ with the transfer time $t_{\text{flip}} = \pi\hbar/\Delta$ or place $|-\rangle$ below $|+\rangle$. Left-to-right transfer completes in half a cycle and the nodeless symmetric state $|+\rangle$ is always the ground state.

## Related concepts

This lesson builds on Potential barriers and quantum tunneling and Finite square well and bound-state parity.
