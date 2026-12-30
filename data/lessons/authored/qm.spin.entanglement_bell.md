# Quantum entanglement and Bell inequalities

In 1935 Einstein, Podolsky and Rosen argued that quantum mechanics must be incomplete because measuring one particle of an entangled pair instantaneously determines the distant partner's state. In 1964 John Bell proved that ANY local realistic hidden-variable model obeys quantitative correlation limits—Bell inequalities—that quantum mechanics violates. Precision Bell experiments consistently violate the Clauser-Horne-Shimony-Holt (CHSH) bound $|S| \le 2$, reaching the quantum Tsirelson bound $2\sqrt{2} \approx 2.828$ and founding quantum cryptography and quantum information.

## Separable product states versus entangled Bell states

A normalized two-qubit pure state $|\Psi\rangle = \sum_{i,j \in \{0,1\}} c_{ij}|ij\rangle$ is separable ($|\alpha\rangle_A\otimes|\beta\rangle_B$) iff $c_{00}c_{11} - c_{01}c_{10} = 0$. Concurrence $C = 2|c_{00}c_{11} - c_{01}c_{10}| \in [0, 1]$ reaches 1 for the four maximally entangled Bell states $|\Phi^\pm\rangle = \frac{1}{\sqrt{2}}(|00\rangle \pm |11\rangle)$ and $|\Psi^\pm\rangle = \frac{1}{\sqrt{2}}(|01\rangle \pm |10\rangle)$.

## Singlet spin correlations and reduced density matrices

For the spin singlet $|\Psi^-\rangle = \frac{1}{\sqrt{2}}(|\uparrow\downarrow\rangle - |\downarrow\uparrow\rangle)$ measured along axes $\hat{\mathbf{a}}, \hat{\mathbf{b}}$ separated by angle $\theta$, the spin correlation is $E(\hat{\mathbf{a}}, \hat{\mathbf{b}}) = -\hat{\mathbf{a}}\cdot\hat{\mathbf{b}} = -\cos\theta$. Tracing out Bob leaves $\rho_A = \mathrm{Tr}_B(|\Psi^-\rangle\langle\Psi^-|) = \frac{1}{2}I$ (purity $\mathrm{Tr}(\rho_A^2) = \frac{1}{2}$), keeping Alice's marginal probabilities $50/50$ independently of Bob's setting.

## CHSH inequality and Tsirelson quantum bound

With outcomes $A, A', B, B' \in \{+1, -1\}$, define $S = E(\hat{\mathbf{a}}, \hat{\mathbf{b}}) - E(\hat{\mathbf{a}}, \hat{\mathbf{b}}') + E(\hat{\mathbf{a}}', \hat{\mathbf{b}}) + E(\hat{\mathbf{a}}', \hat{\mathbf{b}}')$. Every local hidden-variable (LHV) theory satisfies $|S| \le 2$; quantum mechanics reaches $|S| = 2\sqrt{2} \approx 2.828$ at coplanar angles $(0^\circ, 45^\circ, 90^\circ, 135^\circ)$.

## Definition

For normalized $|\Psi\rangle = \sum c_{ij}|ij\rangle$, concurrence is $C = 2|c_{00}c_{11} - c_{01}c_{10}|$ and $(\rho_A)_{ik} = \sum_j c_{ij}c_{kj}^*$. For singlet $|\Psi^-\rangle$ at relative angle $\theta$:
$$E(\hat{\mathbf{a}}, \hat{\mathbf{b}}) = -\cos\theta, \qquad P_{\text{same}} = \sin^2\!\left(\frac{\theta}{2}\right), \qquad P_{\text{opp}} = \cos^2\!\left(\frac{\theta}{2}\right), \qquad |S|_{\text{LHV}} \le 2 < |S|_{\text{QM}} \le 2\sqrt{2}.$$

## Derivation

In any LHV model with pre-assigned $A, A', B, B' \in \{\pm 1\}$, $s(\lambda) = A(B - B') + A'(B + B')$ always equals $\pm 2$ (either $B = B'$ or $B = -B'$), so averaging gives $|S| \le 2$. For quantum singlet $|\Psi^-\rangle$ with $\hat{\mathbf{a}} = \hat{\mathbf{z}}$, $+1$ (prob $\frac{1}{2}$) collapses Bob to $|\downarrow\rangle$ ($\langle\hat{\mathbf{b}}\cdot\boldsymbol{\sigma}\rangle = -\cos\theta$) and $-1$ collapses Bob to $|\uparrow\rangle$ ($+\cos\theta$), yielding $E(\hat{\mathbf{a}}, \hat{\mathbf{b}}) = -\cos\theta$. Coplanar angles $0^\circ, 45^\circ, 90^\circ, 135^\circ$ yield $S = -4(\sqrt{2}/2) = -2\sqrt{2}$, so $|S| = 2\sqrt{2} \approx 2.828 > 2$.

## Worked example

Evaluate (a) concurrence $C$ and purity $\mathrm{Tr}(\rho_A^2)$ for $|\Psi\rangle = \frac{3}{5}|00\rangle + \frac{4}{5}|11\rangle$ and (b) singlet $|S|$ at coplanar angles $0^\circ, 60^\circ, 120^\circ, 180^\circ$.

1. $C = 2(0.6)(0.8) = 0.96$; $\rho_A = \mathrm{diag}(0.36, 0.64)$ has purity $0.36^2 + 0.64^2 = 0.5392 < 1$.
2. $E = -0.5, +1.0, -0.5, -0.5 \implies S = -0.5 - 1.0 - 0.5 - 0.5 = -2.5 \implies |S| = 2.50 > 2$.

## Limiting cases and validity

Separable states ($C = 0$) have pure $\rho_A$ ($\mathrm{Tr}(\rho_A^2) = 1$) and obey $|S| \le 2$. Noisy Werner states $\rho_W = p|\Psi^-\rangle\langle\Psi^-| + \frac{1-p}{4}I$ give $|S_{\max}| = 2\sqrt{2}\,p$, violating CHSH only for $p > 1/\sqrt{2} \approx 0.7071$. Since $\rho_A$ does not depend on Bob's setting, no faster-than-light signaling occurs.

### Common mistake

A common misconception claims measuring one entangled spin lets Bob send an instant bit to Alice. Alice's outcomes stay $50/50$ random for every axis Bob picks; correlations emerge only when both compare logs classically.

## Related concepts

This lesson builds on Stern-Gerlach quantization and sequential measurement and Addition of angular momentum and Clebsch-Gordan series.
