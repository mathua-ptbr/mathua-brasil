# Electron spin-half and Pauli matrices

In 1922 Otto Stern and Walther Gerlach split a beam of silver atoms into two discrete spots in an inhomogeneous magnetic field, and in 1925 Goudsmit and Uhlenbeck explained anomalous Zeeman doublets via intrinsic electron spin $s = \frac{1}{2}$. Rather than classical spinning of a charged sphere, spin lives in an internal two-dimensional space $\mathbb{C}^2$ governed by the $2\times 2$ Pauli matrices $\sigma_x, \sigma_y, \sigma_z$. Together with the identity matrix, they span every single-qubit observable and generate all $SU(2)$ spinor rotations.

## Spin-1/2 operators and Pauli matrix algebra

With $\hat{\mathbf{S}} = \frac{\hbar}{2}\boldsymbol{\sigma}$, the Hermitian unitary traceless Pauli matrices $\sigma_x, \sigma_y, \sigma_z$ obey $\sigma_i\sigma_j = \delta_{ij}I + i\epsilon_{ijk}\sigma_k$ and $[\hat{S}_i, \hat{S}_j] = i\hbar\epsilon_{ijk}\hat{S}_k$.

## Eigenstates along arbitrary directions and Bloch sphere

Every directional spin $\hat{S}_{\hat{n}} = \frac{\hbar}{2}(\hat{\mathbf{n}}\cdot\boldsymbol{\sigma})$ has eigenvalues $\pm\frac{\hbar}{2}$ since $(\hat{\mathbf{n}}\cdot\boldsymbol{\sigma})^2 = I$. Normalized $|\chi\rangle = \cos(\theta/2)|\uparrow\rangle + e^{i\phi}\sin(\theta/2)|\downarrow\rangle$ points along Bloch vector $\hat{\mathbf{n}} = (\sin\theta\cos\phi, \sin\theta\sin\phi, \cos\theta)$.

## Spin-1/2 expectation values and $SU(2)$ rotations

Rotating a spinor by $\alpha$ around $\hat{\mathbf{n}}$ acts via $\hat{U}_{\hat{n}}(\alpha) = \cos(\frac{\alpha}{2})I - i\sin(\frac{\alpha}{2})(\hat{\mathbf{n}}\cdot\boldsymbol{\sigma})$. A $2\pi$ rotation sends $|\chi\rangle \to -|\chi\rangle$; a $4\pi$ rotation restores $+1$.

## Definition

In $\{|\uparrow\rangle = \binom{1}{0}, |\downarrow\rangle = \binom{0}{1}\}$, $\hat{S}_i = \frac{\hbar}{2}\sigma_i$ ($\mathrm{J\cdot s}$) and $\hat{S}^2 = \frac{3}{4}\hbar^2 I$ use
$$\sigma_x = \begin{pmatrix} 0 & 1 \\ 1 & 0 \end{pmatrix}, \quad \sigma_y = \begin{pmatrix} 0 & -i \\ i & 0 \end{pmatrix}, \quad \sigma_z = \begin{pmatrix} 1 & 0 \\ 0 & -1 \end{pmatrix}, \qquad \sigma_i\sigma_j = \delta_{ij}I + i\epsilon_{ijk}\sigma_k.$$
For normalized $\binom{a}{b}$: $\langle\sigma_x\rangle = 2\mathrm{Re}(a^*b)$, $\langle\sigma_y\rangle = 2\mathrm{Im}(a^*b)$ and $\langle\sigma_z\rangle = |a|^2 - |b|^2$.

## Derivation

Expanding $(\mathbf{a}\cdot\boldsymbol{\sigma})(\mathbf{b}\cdot\boldsymbol{\sigma}) = \sum a_i b_j(\delta_{ij}I + i\epsilon_{ijk}\sigma_k) = (\mathbf{a}\cdot\mathbf{b})I + i(\mathbf{a}\times\mathbf{b})\cdot\boldsymbol{\sigma}$ gives $(\hat{\mathbf{n}}\cdot\boldsymbol{\sigma})^2 = I$. Splitting even and odd powers of $\exp(-i\frac{\alpha}{2}\hat{\mathbf{n}}\cdot\boldsymbol{\sigma})$ yields $\cos(\frac{\alpha}{2})I - i\sin(\frac{\alpha}{2})(\hat{\mathbf{n}}\cdot\boldsymbol{\sigma})$.

## Worked example

For $|\chi\rangle = \frac{1}{5}\binom{3}{4i}$, find $P(\pm\hbar/2)$ for $\hat{S}_z$, $\langle\boldsymbol{\sigma}\rangle$ and $|\langle\boldsymbol{\sigma}\rangle|$.

1. $P(+\hbar/2) = 9/25 = 0.36$ and $P(-\hbar/2) = 16/25 = 0.64$.
2. $a^* b = \frac{12}{25}i \implies \langle\sigma_x\rangle = 0$, $\langle\sigma_y\rangle = 0.96$ and $\langle\sigma_z\rangle = -0.28$, checking $\sqrt{0^2 + 0.96^2 + 0.28^2} = 1$.

## Limiting cases and validity

Every pure spin-1/2 state lies on the Bloch sphere ($|\langle\boldsymbol{\sigma}\rangle| = 1$) while mixed thermal ensembles lie inside ($|\mathbf{P}| < 1$). Notice $\sqrt{\langle\hat{S}^2\rangle} = \frac{\sqrt{3}}{2}\hbar > \frac{1}{2}\hbar$. Higher spins ($s \ge 1$) require $(2s + 1)\times(2s + 1)$ matrices where $S_i^2 \not\propto I$.

### Common mistake

Learners often omit the $\frac{1}{2}$ in $\hat{S}_i = \frac{\hbar}{2}\sigma_i$ (reporting eigenvalues $\pm\hbar$ instead of $\pm\hbar/2$) or equate $|\langle\mathbf{S}\rangle| = \frac{\hbar}{2}$ with the total spin length $\sqrt{\langle\hat{S}^2\rangle} = \frac{\sqrt{3}}{2}\hbar$.

## Related concepts

This lesson builds on Orbital angular momentum algebra. It leads directly to Stern-Gerlach quantization and sequential measurement, Addition of angular momentum and Clebsch-Gordan series and SU(2) double cover of SO(3) and spinor representations.
