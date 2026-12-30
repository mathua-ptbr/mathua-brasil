# Magnetic dipole moments and far fields

Because isolated magnetic monopoles do not exist, the multipole expansion of the magnetic vector potential for any localized steady current distribution begins not with a $1/r$ monopole term, but with the $1/r^2$ magnetic dipole term. Consequently, at distances far larger than the loop's physical size, every localized current loop—from a planetary dynamo and a bar magnet down to an orbiting atomic electron—looks like an elementary magnetic dipole characterized by its magnetic moment vector $\mathbf{m}$. Its far magnetic field decays as $1/r^3$ with the exact same angular geometry as an electric dipole field; its energy in an external field governs magnetic resonance and torque alignment.

## Magnetic dipole moment of planar coils and rotating charges

For a planar loop of $N$ turns enclosing area $A$ with steady current $I$, the magnetic dipole moment is $\mathbf{m} = N I A \hat{\mathbf{n}}$ (oriented by the right-hand rule along the current). For an arbitrary nonplanar closed wire loop, $\mathbf{m} = \frac{1}{2} I \oint \mathbf{r}' \times d\mathbf{l}'$. A single point charge $q$ orbiting a circle of radius $R$ at speed $v$ creates average current $I = qv/(2\pi R)$ and dipole moment $m = \frac{1}{2} q v R = \frac{q}{2m_p} L$, directly proportional to its orbital angular momentum $L$.

## On-axis and equatorial far magnetic fields of a dipole

At spherical distance $r$ much larger than the loop radius and polar angle $\theta$ measured from $\mathbf{m}$, the dipole magnetic field is
$$\mathbf{B}_{\text{dip}}(r, \theta) = \frac{\mu_0}{4\pi}\frac{m}{r^3}\bigl(2\cos\theta\,\hat{\mathbf{r}} + \sin\theta\,\hat{\boldsymbol{\theta}}\bigr).$$
Along the dipole axis ($\theta = 0^\circ$), $\mathbf{B}$ points parallel to $\mathbf{m}$ with magnitude $B_{\text{axial}} = \frac{\mu_0}{4\pi}\frac{2m}{r^3}$. On the equatorial plane ($\theta = 90^\circ$), $\mathbf{B}$ points antiparallel to $\mathbf{m}$ with half the strength: $B_{\text{eq}} = \frac{\mu_0}{4\pi}\frac{m}{r^3}$.

## Magnetic dipole potential energy and spin-flip work

A magnetic dipole $\mathbf{m}$ immersed in a uniform external magnetic field $\mathbf{B}$ has orientational potential energy
$$U = -\mathbf{m} \cdot \mathbf{B} = -m B \cos\theta.$$
Aligning $\mathbf{m}$ parallel to $\mathbf{B}$ ($\theta = 0^\circ$) gives minimum energy $U_{\min} = -m B$; flipping it completely antiparallel ($\theta = 180^\circ$) requires external work $W = U(180^\circ) - U(0^\circ) = 2 m B$.

## Definition

The magnetic dipole moment of a localized current density $\mathbf{J}(\mathbf{r}')$ is $\mathbf{m} = \frac{1}{2}\int \mathbf{r}' \times \mathbf{J}(\mathbf{r}')\,d\tau'$, with SI unit ampere-square meter ($\text{A}\cdot\text{m}^2 = \text{J/T}$, dimension $\text{I}\cdot\text{L}^2$). The magnetic constant $\mu_0/(4\pi) = 10^{-7}\text{ T}\cdot\text{m/A}$ simplifies far-field calculations cleanly. Sign convention: $\mathbf{m}$ follows the right-hand circulation rule around conventional current; $U = -\mathbf{m}\cdot\mathbf{B}$ sets zero energy at perpendicular orientation $\theta = 90^\circ$.

## Derivation

Expand $1/|\mathbf{r} - \mathbf{r}'| = \frac{1}{r} + \frac{\mathbf{r}'\cdot\hat{\mathbf{r}}}{r^2} + O(r'^2/r^3)$ inside the Coulomb-gauge vector potential $\mathbf{A}(\mathbf{r}) = \frac{\mu_0 I}{4\pi}\oint \frac{d\mathbf{l}'}{|\mathbf{r} - \mathbf{r}'|}$. The leading $1/r$ monopole term integrates $\oint d\mathbf{l}' = \mathbf{0}$ identically for every closed loop! The next term gives the magnetic dipole vector potential:
$$\mathbf{A}_{\text{dip}}(\mathbf{r}) = \frac{\mu_0 I}{4\pi r^2} \oint (\mathbf{r}'\cdot\hat{\mathbf{r}})\,d\mathbf{l}' = \frac{\mu_0}{4\pi}\frac{\mathbf{m} \times \hat{\mathbf{r}}}{r^2},$$
where the vector identity $\oint (\mathbf{r}'\cdot\hat{\mathbf{r}})\,d\mathbf{l}' = -\hat{\mathbf{r}}\times\left(\frac{1}{2}\oint \mathbf{r}'\times d\mathbf{l}'\right)$ introduces $\mathbf{m}$. Taking $\mathbf{m} = m\hat{\mathbf{z}}$ gives $\mathbf{A}_{\text{dip}} = \frac{\mu_0 m \sin\theta}{4\pi r^2}\hat{\boldsymbol{\phi}}$, whose spherical curl directly yields $\mathbf{B}_{\text{dip}} = \frac{\mu_0 m}{4\pi r^3}(2\cos\theta\,\hat{\mathbf{r}} + \sin\theta\,\hat{\boldsymbol{\theta}})$.

## Worked example

A small circular sensor coil of $N = 25$ turns and area $A = 4.0 \times 10^{-3}\text{ m}^2$ carries $I = 2.0\text{ A}$. Find its magnetic dipole moment $m$, its axial far-field strength at $r = 0.50\text{ m}$ and the work needed to rotate it from aligned ($\theta = 0^\circ$) to perpendicular ($\theta = 90^\circ$) in a $0.40\text{ T}$ uniform field.

1. Magnetic dipole moment: $m = N I A = (25)(2.0\text{ A})(4.0 \times 10^{-3}\text{ m}^2) = 0.20\text{ A}\cdot\text{m}^2$.
2. Axial magnetic field at $r = 0.50\text{ m}$ ($r^3 = 0.125\text{ m}^3$):
$$B_{\text{axial}} = \left(10^{-7}\text{ T}\cdot\text{m/A}\right)\frac{2(0.20\text{ A}\cdot\text{m}^2)}{0.125\text{ m}^3} = 3.2 \times 10^{-7}\text{ T} = 0.32\,\mu\text{T}.$$
3. Rotation work: $W = U(90^\circ) - U(0^\circ) = 0 - (-m B) = (0.20\text{ J/T})(0.40\text{ T}) = 0.080\text{ J} = 80\text{ mJ}$.
Unit check: $(\text{T}\cdot\text{m/A})(\text{A}\cdot\text{m}^2)/\text{m}^3 = \text{T}$, and $(\text{A}\cdot\text{m}^2)\cdot\text{T} = \text{J}$.

## Limiting cases and validity

- **Far-field validity ($r \gg R_{\text{loop}}$):** When $r$ is comparable to the coil radius, the full Biot-Savart formula $\mu_0 N I R^2 / (2(r^2 + R^2)^{3/2})$ must replace the $1/r^3$ dipole approximation.
- **Origin singularity difference from electric dipoles:** Inside a tiny current loop, the hyperfine contact field is $\frac{2}{3}\mu_0 \mathbf{m}\,\delta^{(3)}(\mathbf{r})$ (pointing *parallel* to $\mathbf{m}$), whereas an electric point dipole carries $-\frac{1}{3\varepsilon_0}\mathbf{p}\,\delta^{(3)}(\mathbf{r})$ (pointing *antiparallel* to $\mathbf{p}$).

### Common mistake

Forgetting the factor of 2 on the dipole axis ($B_{\text{axial}} = 2 B_{\text{eq}}$ at equal distances), or dropping the minus sign in $U = -m B \cos\theta$ and concluding that spin-flip work from $0^\circ$ to $180^\circ$ is $mB$ instead of $2mB$.

## Related concepts

This lesson builds on Magnetic vector potential and Coulomb gauge and Multipole expansion and electric dipoles. It provides the foundation for Magnetization and bound currents.
