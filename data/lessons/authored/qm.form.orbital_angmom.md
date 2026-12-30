# Orbital angular momentum algebra

Rotational invariance in three dimensions conserves angular momentum in atoms, nuclei and rotating molecules. Promoting $\mathbf{L} = \mathbf{r}\times\mathbf{p}$ to $\hat{\mathbf{L}} = \hat{\mathbf{r}}\times(-i\hbar\nabla)$ generates the non-Abelian algebra $[\hat{L}_x, \hat{L}_y] = i\hbar\hat{L}_z$ (cyclic). Because distinct components fail to commute, only $\hat{L}^2$ and ONE component (conventionally $\hat{L}_z$) share simultaneous eigenstates $|\ell, m\rangle$, whose discrete eigenvalues $\ell(\ell + 1)\hbar^2$ and $m\hbar$ emerge purely from ladder-operator algebra.

## Fundamental commutation relations and compatibility

From $[\hat{r}_j, \hat{p}_k] = i\hbar\delta_{jk}$ follow $[\hat{L}_i, \hat{L}_j] = i\hbar\epsilon_{ijk}\hat{L}_k$ and $[\hat{L}^2, \hat{L}_i] = 0$ for $\hat{L}^2 = \hat{L}_x^2 + \hat{L}_y^2 + \hat{L}_z^2$. Therefore $\hat{L}^2$ and $\hat{L}_z$ are compatible observables sharing eigenbasis $|\ell, m\rangle$.

## Ladder operators and quantized spectrum

Defining $\hat{L}_\pm = \hat{L}_x \pm i\hat{L}_y$ gives $[\hat{L}_z, \hat{L}_\pm] = \pm\hbar\hat{L}_\pm$ and $\hat{L}^2 = \hat{L}_\mp\hat{L}_\pm + \hat{L}_z^2 \pm \hbar\hat{L}_z$. Ladder termination fixes $\hat{L}^2|\ell, m\rangle = \ell(\ell + 1)\hbar^2|\ell, m\rangle$ and $\hat{L}_z|\ell, m\rangle = m\hbar|\ell, m\rangle$ for integer $\ell = 0, 1, 2, \dots$ and $2\ell + 1$ values $m = -\ell, \dots, +\ell$.

## Vector-cone geometry and transverse fluctuations

Magnitude $|\mathbf{L}| = \hbar\sqrt{\ell(\ell + 1)} > \ell\hbar$ ($\ell \ge 1$) prevents exact $z$-alignment, setting minimum cone angle $\cos\theta_{\min} = \ell/\sqrt{\ell(\ell + 1)}$. By axial symmetry, $\langle L_x\rangle = \langle L_y\rangle = 0$ and $\langle L_x^2\rangle = \langle L_y^2\rangle = \frac{1}{2}[\ell(\ell + 1) - m^2]\hbar^2$.

## Definition

With $\hat{\mathbf{L}} = \hat{\mathbf{r}}\times\hat{\mathbf{p}}$ ($\mathrm{J\cdot s}$, dimension $M L^2 T^{-1}$) and $\hat{L}_\pm = \hat{L}_x \pm i\hat{L}_y$: $[\hat{L}_x, \hat{L}_y] = i\hbar\hat{L}_z$ (cyclic), $[\hat{L}^2, \hat{L}_i] = 0$ and $[\hat{L}_z, \hat{L}_\pm] = \pm\hbar\hat{L}_\pm$. On orthonormal $|\ell, m\rangle$ ($\ell \in \mathbb{Z}_{\ge 0}$, $m \in \{-\ell, \dots, +\ell\}$):
$$\hat{L}^2|\ell, m\rangle = \ell(\ell + 1)\hbar^2|\ell, m\rangle, \qquad \hat{L}_z|\ell, m\rangle = m\hbar|\ell, m\rangle, \qquad \hat{L}_\pm|\ell, m\rangle = \hbar\sqrt{\ell(\ell + 1) - m(m \pm 1)}\,|\ell, m \pm 1\rangle.$$

## Derivation

Positivity of $\hat{L}^2 - \hat{L}_z^2$ bounds $m^2 \le \lambda$, forcing top rung $\hat{L}_+|\lambda, \ell\rangle = 0$ and bottom rung $\hat{L}_-|\lambda, \ell'\rangle = 0$. Acting with $\hat{L}^2 = \hat{L}_\mp\hat{L}_\pm + \hat{L}_z^2 \pm \hbar\hat{L}_z$ at both ends yields $\lambda = \ell(\ell + 1) = \ell'(\ell' - 1) \implies \ell' = -\ell$. Reaching $+\ell$ from $-\ell$ in $N$ integer steps fixes $2\ell = N$ (spatial single-valuedness restricts orbital $\ell$ to integers), and $\|\hat{L}_\pm|\ell, m\rangle\|^2 = [\ell(\ell + 1) - m(m \pm 1)]\hbar^2$.

## Worked example

For $|\ell = 3, m = 1\rangle$, find $\langle L^2\rangle/\hbar^2$, degeneracy, $\langle 3, 2|\hat{L}_+|3, 1\rangle/\hbar$ and $\langle L_x^2\rangle/\hbar^2$.

1. $\ell(\ell + 1) = 12$ ($12\hbar^2$); degeneracy $2\ell + 1 = 7$.
2. Raising factor $\sqrt{12 - 2} = \sqrt{10} \approx 3.162$; transverse variance $\langle L_x^2\rangle/\hbar^2 = \frac{1}{2}(12 - 1) = 5.5$.

## Limiting cases and validity

For $\ell = 0$, $\hat{L}^2 = \hat{L}_i = 0$ (isotropic $s$-state). As $\ell \to \infty$, $\sqrt{\ell(\ell + 1)}/\ell \to 1$ and $\theta_{\min} \approx 1/\sqrt{\ell} \to 0$ recover classical vector alignment. Abstract angular momentum algebra allows half-integer $j$ (intrinsic spin), whereas orbital $\hat{\mathbf{r}}\times\hat{\mathbf{p}}$ permits only integer $\ell$.

### Common mistake

Students often write $\hat{L}^2 = \ell^2\hbar^2$ instead of $\ell(\ell + 1)\hbar^2$ or drop the square-root ladder factor $\sqrt{\ell(\ell + 1) - m(m \pm 1)}$. Writing $\ell^2\hbar^2$ violates uncertainty by forcing $L_x = L_y = 0$ at $m = \ell \neq 0$.

## Related concepts

This lesson builds on Commutators and generalized uncertainty and Torque and angular momentum of a particle. It leads directly to Spherical harmonics and angular wavefunctions, Electron spin-half and Pauli matrices and Addition of angular momentum and Clebsch-Gordan series.
