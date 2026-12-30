# Degenerate perturbation theory and fine structure

When an unperturbed energy level $E^{(0)}$ is $g$-fold degenerate—like the hydrogen $n = 2$ shell—nondegenerate perturbation theory diverges because energy denominators vanish inside the degenerate manifold. Even a weak perturbation $\hat{H}'$ selects specific "good" linear combinations and splits the level into distinct sublevels. Degenerate perturbation theory solves this by diagonalizing the $g\times g$ matrix $W_{ab} = \langle a|\hat{H}'|b\rangle$ within the degenerate subspace, quantitatively explaining hydrogen fine structure, the linear Stark effect and the anomalous Zeeman effect.

## Secular matrix diagonalization in a degenerate subspace

On a $g$-fold degenerate subspace $\{|a\rangle\}$, first-order shifts $E^{(1)}$ are eigenvalues of $W_{ab} = \langle a|\hat{H}'|b\rangle$ ($\det(W - E^{(1)}I) = 0$). For $g = 2$, $E_\pm^{(1)} = \frac{1}{2}(W_{11} + W_{22}) \pm \frac{1}{2}\sqrt{(W_{11} - W_{22})^2 + 4|W_{12}|^2}$. Any Hermitian $\hat{A}$ commuting with both $\hat{H}_0$ and $\hat{H}'$ provides a good basis with zero off-diagonal couplings between distinct $\hat{A}$ eigenvalues.

## Hydrogen fine structure (relativistic and spin-orbit)

In hydrogen, relativistic kinetic $-\hat{p}^4/(8m_e^3 c^2)$, spin-orbit $\propto \hat{\mathbf{L}}\cdot\hat{\mathbf{S}}/r^3$ and Darwin terms are diagonal in $|n, \ell, j, m_j\rangle$ and combine into one shift depending solely on $n$ and $j$: $E_{\text{fs}}(n, j) = \frac{E_n^2}{2 m_e c^2}(3 - \frac{4n}{j + 1/2})$.

## Linear Stark effect and weak-field Zeeman splitting

An electric field $\mathcal{E}\hat{\mathbf{z}}$ couples hydrogen $2s$ and $2p_0$ via $W_{12} = -3 e a_0\mathcal{E}$, splitting $n = 2$ into $\pm 3 e a_0\mathcal{E}, 0, 0$. In a weak magnetic field ($\mu_B B \ll E_{\text{fs}}$), coupled $|j, m_j\rangle$ states shift by $\Delta E_Z = g_J \mu_B B m_j$ with Lande factor $g_J = 1 + \frac{j(j+1) + s(s+1) - \ell(\ell+1)}{2j(j+1)}$.

## Definition

With $W_{ab} = \langle\phi_a|\hat{H}'|\phi_b\rangle$ ($\mathrm{J}$ or $\mathrm{eV}$) on a $g$-fold degenerate subspace, $\det(W - E^{(1)}I) = 0$; for $g = 2$, $E_\pm^{(1)} = \frac{1}{2}(W_{11} + W_{22}) \pm \sqrt{(\frac{W_{11} - W_{22}}{2})^2 + |W_{12}|^2}$. In hydrogen:
$$E_{\text{fs}}(n, j) = \frac{E_n^2}{2 m_e c^2}\left(3 - \frac{4n}{j + 1/2}\right), \qquad g_J = 1 + \frac{j(j+1) + s(s+1) - \ell(\ell+1)}{2 j(j+1)}, \qquad \Delta E_Z = g_J\mu_B B m_j.$$

## Derivation

Insert $|\psi\rangle = \sum_{b=1}^g c_b|\phi_b\rangle + \lambda|\psi^{(1)}_\perp\rangle$ and $E = E^{(0)} + \lambda E^{(1)}$ into $(\hat{H}_0 + \lambda\hat{H}')|\psi\rangle = E|\psi\rangle$. At $\mathcal{O}(\lambda^1)$, projecting onto $\langle\phi_a|$ annihilates $(\hat{H}_0 - E^{(0)})|\psi^{(1)}_\perp\rangle$ and leaves $\sum_b W_{ab} c_b = E^{(1)} c_a$.

## Worked example

(a) A doubly degenerate level ($E^{(0)} = 10.0\,\mathrm{eV}$) has $W = \begin{pmatrix} 0.40 & 0.30 \\ 0.30 & -0.40 \end{pmatrix}\,\mathrm{eV}$. Find $E_\pm^{(1)}$ and splitting. (b) Compute $g_J$ for $2p_{3/2}$ ($\ell = 1, s = \frac{1}{2}, j = \frac{3}{2}$).

1. Eigenvalues of $W$: $E_\pm^{(1)} = 0 \pm \sqrt{0.40^2 + 0.30^2} = \pm 0.50\,\mathrm{eV}$ (levels 10.50 and $9.50\,\mathrm{eV}$; splitting $1.00\,\mathrm{eV}$).
2. Lande $g$-factor: $g_J = 1 + (15/4 + 3/4 - 2)/(30/4) = 1 + 1/3 = 4/3 \approx 1.333$.

## Limiting cases and validity

When $W$ is already diagonal ($W_{ab} = 0$ for $a \neq b$), shifts reduce to $E_a^{(1)} = W_{aa}$. In strong magnetic fields ($\mu_B B \gg E_{\text{fs}}$, Paschen-Back limit), $\hat{H}_Z$ dominates in the uncoupled $|m_\ell, m_s\rangle$ basis and fine structure becomes the perturbation. In hydrogen, $2s_{1/2}$ and $2p_{1/2}$ stay degenerate in fine structure until QED splits them via the Lamb shift.

### Common mistake

Students often compute only diagonal entries $W_{aa}$ in an arbitrary degenerate basis. In the hydrogen $n = 2$ Stark effect, both $\langle 2s|z|2s\rangle = 0$ and $\langle 2p_0|z|2p_0\rangle = 0$ vanish so ignoring $W_{12}$ misses the entire linear splitting.

## Related concepts

This lesson builds on Time-independent nondegenerate perturbation theory and Hydrogen atom energy spectrum and degeneracy.
