# Inertia tensor and principal axes

When a rigid body rotates about an arbitrary axis in three dimensions, its angular momentum vector $\mathbf{L}$ does not generally point along its angular velocity vector $\boldsymbol{\omega}$—a misbalanced car tire wobbles violently on its axle for exactly this reason! Replacing the scalar moment of inertia $I$ with the symmetric $3 \times 3$ inertia tensor $\mathbf{I}$ maps any $\boldsymbol{\omega}$ cleanly to $\mathbf{L} = \mathbf{I}\boldsymbol{\omega}$. Diagonalizing $\mathbf{I}$ reveals three orthogonal principal axes along which $\mathbf{L}$ and $\boldsymbol{\omega}$ align without bearing wobble.

## Definition

For $N$ point masses $m_\alpha > 0$ ($\text{kg}$) at body-frame positions $\mathbf{r}_\alpha = (x_\alpha, y_\alpha, z_\alpha)$ ($\text{m}$), the inertia tensor $\mathbf{I}$ ($\text{kg}\cdot\text{m}^2$, dimension $[M][L]^2$) is the real symmetric $3 \times 3$ matrix with entries
$$I_{ij} = \sum_{\alpha=1}^{N} m_\alpha\left(r_\alpha^2\delta_{ij} - r_{\alpha,i} r_{\alpha,j}\right).$$
Explicitly, the diagonal moments are $I_{xx} = \sum m_\alpha(y_\alpha^2 + z_\alpha^2)$ (and cyclic permutations) and the off-diagonal products of inertia are $I_{xy} = I_{yx} = -\sum m_\alpha x_\alpha y_\alpha$ (and cyclic permutations). Angular momentum is $\mathbf{L} = \mathbf{I}\boldsymbol{\omega}$ and rotational kinetic energy is $K_{\text{rot}} = \frac{1}{2}\boldsymbol{\omega}^T \mathbf{I}\boldsymbol{\omega}$.

## Computing inertia tensor components and products of inertia

Diagonal entries $I_{xx}, I_{yy}, I_{zz} \ge 0$ obey the triangle inequality $I_{xx} + I_{yy} \ge I_{zz}$ (equality holds only for a flat lamina in the $xy$-plane). Off-diagonal products of inertia ($I_{xy}, I_{xz}, I_{yz}$) can be positive, negative or zero; they measure mass asymmetry across coordinate planes and vanish whenever a coordinate plane is a plane of mirror symmetry.

## Principal axes and eigenvalues of the inertia tensor

Because $\mathbf{I}$ is real and symmetric, the spectral theorem guarantees three real nonnegative principal moments $(I_1, I_2, I_3)$ and three mutually orthogonal unit eigenvectors $(\hat{\mathbf{e}}_1, \hat{\mathbf{e}}_2, \hat{\mathbf{e}}_3)$ satisfying $\mathbf{I}\hat{\mathbf{e}}_k = I_k\hat{\mathbf{e}}_k$. Rotating about any principal axis gives $\mathbf{L} = I_k\boldsymbol{\omega}$ parallel to $\boldsymbol{\omega}$.

## Directional inertia and kinetic energy in principal coordinates

For rotation at $\boldsymbol{\omega} = \omega\hat{\mathbf{n}}$ along any unit direction $\hat{\mathbf{n}}$, the scalar moment of inertia about $\hat{\mathbf{n}}$ is $I_{\hat{\mathbf{n}}} = \hat{\mathbf{n}}^T \mathbf{I}\hat{\mathbf{n}}$. In the principal-axis basis, $\boldsymbol{\omega} = (\omega_1, \omega_2, \omega_3)$ yields
$$\mathbf{L} = (I_1\omega_1, I_2\omega_2, I_3\omega_3), \qquad K_{\text{rot}} = \frac{1}{2}\left(I_1\omega_1^2 + I_2\omega_2^2 + I_3\omega_3^2\right).$$

## Derivation

For a rigid body rotating about a fixed point $O$ with $\mathbf{v}_\alpha = \boldsymbol{\omega} \times \mathbf{r}_\alpha$, compute total angular momentum using the BAC-CAB identity $\mathbf{A}\times(\mathbf{B}\times\mathbf{C}) = (\mathbf{A}\cdot\mathbf{C})\mathbf{B} - (\mathbf{A}\cdot\mathbf{B})\mathbf{C}$:
$$\mathbf{L} = \sum_\alpha m_\alpha \mathbf{r}_\alpha \times (\boldsymbol{\omega} \times \mathbf{r}_\alpha) = \sum_\alpha m_\alpha\left[r_\alpha^2\boldsymbol{\omega} - (\mathbf{r}_\alpha\cdot\boldsymbol{\omega})\mathbf{r}_\alpha\right].$$
Writing the $i$-th component gives $L_i = \sum_j \left[\sum_\alpha m_\alpha(r_\alpha^2\delta_{ij} - r_{\alpha,i}r_{\alpha,j})\right]\omega_j = \sum_j I_{ij}\omega_j$. Kinetic energy follows identically: $K_{\text{rot}} = \frac{1}{2}\sum_\alpha m_\alpha (\boldsymbol{\omega}\times\mathbf{r}_\alpha)\cdot\mathbf{v}_\alpha = \frac{1}{2}\boldsymbol{\omega}\cdot\mathbf{L} = \frac{1}{2}\boldsymbol{\omega}^T\mathbf{I}\boldsymbol{\omega}$.

## Worked example

Two identical point masses $m = 2\text{ kg}$ are rigidly fixed at $(1, 1, 0)\text{ m}$ and $(-1, -1, 0)\text{ m}$ in the $xy$-plane. Compute $I_{xx}$, $I_{yy}$, $I_{xy}$ and the principal moments $(I_1, I_2, I_3)$.

Evaluate the entries: $I_{xx} = 2(1^2 + 0) + 2((-1)^2 + 0) = 4\text{ kg}\cdot\text{m}^2$, $I_{yy} = 2(1^2 + 0) + 2((-1)^2 + 0) = 4\text{ kg}\cdot\text{m}^2$, $I_{zz} = 2(2) + 2(2) = 8\text{ kg}\cdot\text{m}^2$ and $I_{xy} = -[2(1)(1) + 2(-1)(-1)] = -4\text{ kg}\cdot\text{m}^2$ (with $I_{xz} = I_{yz} = 0$). The upper-left $2\times 2$ block is $\begin{pmatrix} 4 & -4 \\ -4 & 4 \end{pmatrix}$, whose eigenvalues satisfy $(4 - \lambda)^2 - 16 = 0 \implies \lambda = 0$ and $\lambda = 8$. Thus $(I_1, I_2, I_3) = (0, 8, 8)\text{ kg}\cdot\text{m}^2$—confirming the rod axis along $(1, 1, 0)$ has zero inertia while both perpendicular axes have $2(2)(\sqrt{2})^2 = 8\text{ kg}\cdot\text{m}^2$.

## Limiting cases and validity

A spherical top ($I_1 = I_2 = I_3$, such as a cube or uniform sphere) has $\mathbf{I} = I_0\mathbf{1}$, so every axis through its center is a principal axis and $\mathbf{L} \parallel \boldsymbol{\omega}$ always. A symmetric top has two equal principal moments ($I_1 = I_2 \neq I_3$). Note that $\mathbf{I}$ is constant in the body-fixed frame; in the space-fixed laboratory frame, $\mathbf{I}(t) = R(t)\mathbf{I}_{\text{body}}R(t)^T$ rotates continuously with time.

### Common mistake

Students routinely drop the minus sign in the off-diagonal product of inertia $I_{xy} = -\sum m_\alpha x_\alpha y_\alpha$, which rotates the computed principal axes by $90^\circ$ or flips the sign of off-axis bearing torques. Always retain the minus sign from $r^2\delta_{ij} - r_i r_j$.

## Related concepts

This lesson builds on Moment of inertia and parallel-axis theorem and Matrix diagonalization. It leads directly to Euler equations for rigid-body dynamics.
