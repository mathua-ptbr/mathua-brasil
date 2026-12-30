# Stern-Gerlach quantization and sequential measurement

Passing a beam of neutral silver atoms through an inhomogeneous magnetic field $\mathbf{B}(z)$ exerts a vertical magnetic dipole force $F_z = \mu_z(\partial B_z/\partial z)$ proportional to spin projection $S_z$. Classically, randomly oriented dipoles would form one continuous band; instead Stern and Gerlach saw TWO sharp discrete spots ($S_z = \pm\hbar/2$), demonstrating space quantization directly. Chaining Stern-Gerlach (SG) filters along tilted axes exposes projective state collapse, incompatibility of spin components and beam restoration by intermediate misaligned analyzers.

## Magnetic dipole force and spatial beam splitting

An electron carries spin magnetic moment $\boldsymbol{\mu}_s = -g_s\mu_B(\mathbf{S}/\hbar)$ ($g_s \approx 2$, Bohr magneton $\mu_B = e\hbar/(2m_e) = 9.274 \times 10^{-24}\,\mathrm{J/T}$). In gradient $G = \partial B_z/\partial z$, $m_s = \pm\frac{1}{2}$ atoms feel opposite forces $F_z = \mp\mu_B G$, separating vertically by $\Delta z_{\text{sep}} = \mu_B G L^2/(M v^2)$ across magnet length $L$.

## Tilted-analyzer transmission law ($\cos^2(\theta/2)$)

If Stage 1 prepares $|+z\rangle$ and Stage 2 selects $|+\theta\rangle$ tilted by angle $\theta$ from $+z$, transmission obeys $P(+\theta|+z) = \cos^2(\theta/2)$ and $P(-\theta|+z) = \sin^2(\theta/2)$. Orthogonal spin states lie $180^\circ$ apart rather than $90^\circ$ as with optical polarizers.

## Sequential Stern-Gerlach cascades

Each ideal SG filter projects the beam into its output eigenstate, so an $N$-stage chain with consecutive relative angles $\theta_1, \dots, \theta_{N-1}$ transmits fraction $\prod_j \cos^2(\theta_j/2)$. Inserting a $|+x\rangle$ filter between crossed $|+z\rangle$ and $|-z\rangle$ filters raises transmission from $0\%$ to $\cos^2(45^\circ)\cos^2(45^\circ) = 25\%$.

## Definition

With $\mu_B = 9.274 \times 10^{-24}\,\mathrm{J/T}$, atom mass $M$ ($\mathrm{kg}$), gradient $G = \partial B_z/\partial z$ ($\mathrm{T/m}$), magnet length $L$ ($\mathrm{m}$) and speed $v$ ($\mathrm{m/s}$): $F_z = \pm\mu_B G$ and $\Delta z_{\text{sep}} = \mu_B G L^2/(M v^2)$. For SG+ analyzers separated by angle $\theta = \arccos(\hat{\mathbf{n}}_1\cdot\hat{\mathbf{n}}_2) \in [0, \pi]$:
$$P(+\hat{\mathbf{n}}_2\,|\,+\hat{\mathbf{n}}_1) = \cos^2\!\left(\frac{\theta}{2}\right) = \frac{1 + \hat{\mathbf{n}}_1\cdot\hat{\mathbf{n}}_2}{2}, \qquad P(-\hat{\mathbf{n}}_2\,|\,+\hat{\mathbf{n}}_1) = \sin^2\!\left(\frac{\theta}{2}\right).$$

## Derivation

Align $\hat{\mathbf{n}}_1 = \hat{\mathbf{z}}$ ($|+z\rangle = \binom{1}{0}$) and $\hat{\mathbf{n}}_2 = (\sin\theta, 0, \cos\theta)$. Solving $(\hat{\mathbf{n}}_2\cdot\boldsymbol{\sigma})|+\theta\rangle = +|+\theta\rangle$ gives $\beta/\alpha = (1 - \cos\theta)/\sin\theta = \tan(\theta/2)$, yielding $|+\theta\rangle = \binom{\cos(\theta/2)}{\sin(\theta/2)}$ and Born probability $P(+\theta|+z) = \cos^2(\theta/2)$.

## Worked example

An unpolarized beam of $N_0 = 8000$ silver atoms passes through three SG filters: Stage 1 selects $|+z\rangle$, Stage 2 selects $|+60^\circ\rangle$ and Stage 3 selects $|-z\rangle$ ($120^\circ$ from $+60^\circ$). Find $N_1, N_2, N_3$.

1. Unpolarized to $|+z\rangle$: $N_1 = 8000 \times 0.50 = 4000$.
2. $+z \to +60^\circ$: $N_2 = 4000\cos^2(30^\circ) = 4000(0.75) = 3000$.
3. $+60^\circ \to -z$ ($\theta = 120^\circ$): $N_3 = 3000\cos^2(60^\circ) = 3000(0.25) = 750$ atoms (versus 0 without Stage 2).

## Limiting cases and validity

For $\theta = 0$, $\cos^2(0) = 1$ (repeatable measurement); for $\theta = \pi$, $\cos^2(\pi/2) = 0$. Using $N$ intermediate analyzers stepping from 0 to $\pi$ by $\pi/N$ yields $[\cos^2(\pi/(2N))]^N \to 1$ as $N \to \infty$ (quantum Zeno steering). Stern-Gerlach applies to neutral atoms because Lorentz forces overwhelm dipole forces on free electrons.

### Common mistake

Students frequently use optical Malus's law $\cos^2\theta$ instead of spin-1/2 $\cos^2(\theta/2)$, predicting $0\%$ transmission at $\theta = 90^\circ$ instead of $50\%$. Spin-1/2 orthogonal states sit at $\theta = 180^\circ$.

## Related concepts

This lesson builds on Electron spin-half and Pauli matrices and Magnetic dipole moments and far fields. It leads directly to Quantum entanglement and Bell inequalities.
