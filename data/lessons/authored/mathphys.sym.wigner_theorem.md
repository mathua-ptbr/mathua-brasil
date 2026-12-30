# Wigner's theorem on symmetry transformations

In quantum mechanics, observable transition probabilities between pure states depend only on the squared modulus $|\langle \phi, \psi \rangle|^2$ of unit rays in the projective Hilbert space $\mathbb{P}(\mathcal{H})$, never on global phases. A physical symmetry is therefore any bijection of rays that preserves all transition probabilities. Wigner's theorem proves that this purely probabilistic invariance forces remarkable algebraic rigidity: every ray symmetry lifts to a map on $\mathcal{H}$ that is either linear and unitary or antilinear and antiunitary, uniquely determined up to a global phase factor.

## Ray space and transition-probability symmetries

Let $\mathbb{P}(\mathcal{H}) = \{[\psi] : \psi \in \mathcal{H}\setminus\{0\}\}$ be the space of pure-state rays, equipped with the transition probability $P([\phi], [\psi]) = \frac{|\langle \phi, \psi \rangle|^2}{\|\phi\|^2\|\psi\|^2}$. Because $P$ is invariant under multiplying vectors by unit phases $e^{i\theta}$, a symmetry transformation $T \colon \mathbb{P}(\mathcal{H}) \to \mathbb{P}(\mathcal{H})$ need only satisfy $P(T[\phi], T[\psi]) = P([\phi], [\psi])$ without any a priori assumption of linearity or continuity.

## Unitary versus antiunitary realizations

An operator $U \colon \mathcal{H} \to \mathcal{H}$ is **unitary** if it is surjective, complex-linear and satisfies $\langle U\phi, U\psi \rangle = \langle \phi, \psi \rangle$; it is **antiunitary** if it is surjective, conjugate-linear ($U(\alpha\phi + \beta\psi) = \bar{\alpha}U\phi + \bar{\beta}U\psi$) and satisfies $\langle U\phi, U\psi \rangle = \overline{\langle \phi, \psi \rangle} = \langle \psi, \phi \rangle$. Both preserve $|\langle U\phi, U\psi \rangle|^2 = |\langle \phi, \psi \rangle|^2$. Continuous symmetry groups connected to the identity must be unitary because the square of any antiunitary operator is unitary, whereas discrete symmetries such as time reversal $\Theta$ require antiunitarity to keep energies positive.

## Phase ambiguity and Bargmann invariants

If $U$ and $V$ both implement the same ray symmetry $T$ ($[U\psi] = [V\psi]$ for all $\psi \neq 0$), then $U = e^{i\alpha}V$ for a single constant phase $e^{i\alpha} \in \mathrm{U}(1)$ independent of $\psi$. A clean diagnostic distinguishing unitary from antiunitary lifts is the three-ray **Bargmann invariant** $\Delta_3(\psi_1, \psi_2, \psi_3) = \langle \psi_1, \psi_2 \rangle\langle \psi_2, \psi_3 \rangle\langle \psi_3, \psi_1 \rangle$: unitary maps preserve $\Delta_3$ whereas antiunitary maps send $\Delta_3$ to its complex conjugate $\overline{\Delta_3}$.

## Definition

Let $\mathcal{H}$ be a complex Hilbert space. A bijection $T \colon \mathbb{P}(\mathcal{H}) \to \mathbb{P}(\mathcal{H})$ is a **Wigner symmetry** if $P(T[\phi], T[\psi]) = P([\phi], [\psi])$ for all $[\phi], [\psi] \in \mathbb{P}(\mathcal{H})$. A surjective map $U \colon \mathcal{H} \to \mathcal{H}$ is a **vector representative** of $T$ if $T[\psi] = [U\psi]$ for every $\psi \neq 0$.

## Theorem

**Wigner's Theorem.** Let $T \colon \mathbb{P}(\mathcal{H}) \to \mathbb{P}(\mathcal{H})$ be a Wigner symmetry on a complex Hilbert space $\mathcal{H}$. Then there exists a vector representative $U \colon \mathcal{H} \to \mathcal{H}$ of $T$ which is either unitary or antiunitary. Moreover, any two such representatives differ by a constant phase factor: $V = e^{i\alpha}U$ for some $\alpha \in \mathbb{R}$.

## Proof

Choose an orthonormal basis $\{e_k\}_{k \in I}$ of $\mathcal{H}$ (assuming $\dim \mathcal{H} \ge 2$; the case $\dim \mathcal{H} = 1$ is trivial). Because $T$ preserves $P = 0$, the images $T[e_k]$ are mutually orthogonal rays. Pick a unit vector $f_1 \in T[e_1]$. For each $k \neq 1$, consider the superposition $w_k = \frac{1}{\sqrt{2}}(e_1 + e_k)$ and pick a unit vector $g_k \in T[w_k]$. Since $P(T[e_1], T[w_k]) = P([e_1], [w_k]) = 1/2$ and $P(T[e_j], T[w_k]) = 0$ for $j \notin \{1, k\}$, rotating $g_k$ by a phase fixes $\langle f_1, g_k \rangle = \frac{1}{\sqrt{2}}$ and defines a unique unit vector $f_k \in T[e_k]$ such that $g_k = \frac{1}{\sqrt{2}}(f_1 + f_k)$.

Now take any unit vector $\psi = \sum_k c_k e_k$ with $c_1 \neq 0$ (rescale $\psi$ so $c_1 > 0$). Pick $U\psi \in T[\psi]$ with $\langle f_1, U\psi \rangle = c_1 > 0$ and expand $U\psi = \sum_k d_k f_k$ where $d_1 = c_1$ and $|d_k| = |c_k|$ from $P(T[e_k], T[\psi]) = |c_k|^2$. Matching transition probabilities against $w_k$ gives $|c_1 + c_k|^2 = |d_1 + d_k|^2$, which with $d_1 = c_1 > 0$ and $|d_k| = |c_k|$ forces $\operatorname{Re}(d_k) = \operatorname{Re}(c_k)$, so $d_k = c_k$ or $d_k = \bar{c}_k$.

Check relative phases against $v_{jk} = \frac{1}{\sqrt{2}}(e_j + i e_k)$ (or $e_1 + ie_k$): the condition $|c_1 - ic_k|^2 = |\langle f_1 + i\sigma f_k, U\psi \rangle|^2$ fixes a single sign $\sigma \in \{+1, -1\}$ uniformly across all $k$ and all $\psi$. If $\sigma = +1$, then $d_k = c_k$ everywhere and $U$ is unitary; if $\sigma = -1$, then $d_k = \bar{c}_k$ everywhere and $U$ is antiunitary. Finally, if $V$ also represents $T$, then $U^{-1}V$ preserves every ray, so $U^{-1}V(e_j) = \lambda_j e_j$ and $U^{-1}V(e_1 + e_j) = \mu(e_1 + e_j)$ forces $\lambda_j = \lambda_1 = e^{i\alpha}$ for all $j$.

## Worked example

Consider $\mathcal{H} = \mathbb{C}^2$ with unit vectors $\psi_1 = (1, 0)^T$, $\psi_2 = \frac{1}{\sqrt{2}}(1, 1)^T$ and $\psi_3 = \frac{1}{\sqrt{2}}(1, i)^T$. Compute their Bargmann invariant:
$$\Delta_3 = \langle \psi_1, \psi_2 \rangle\langle \psi_2, \psi_3 \rangle\langle \psi_3, \psi_1 \rangle = \left(\frac{1}{\sqrt{2}}\right)\left(\frac{1 + i}{2}\right)\left(\frac{1}{\sqrt{2}}\right) = \frac{1 + i}{4}.$$
Under the antiunitary complex-conjugation symmetry $K(z_1, z_2)^T = (\bar{z}_1, \bar{z}_2)^T$, the images are $\psi_1' = (1, 0)^T$, $\psi_2' = \frac{1}{\sqrt{2}}(1, 1)^T$ and $\psi_3' = \frac{1}{\sqrt{2}}(1, -i)^T$. Their transition probabilities match identically ($1/2$, $1/2$, $1/2$), yet $\Delta_3' = \frac{1 - i}{4} = \overline{\Delta_3}$, proving $K$ cannot be represented by any unitary matrix.

## Counterexample

Surjectivity of $T$ on $\mathbb{P}(\mathcal{H})$ is required for $U$ to be unitary/antiunitary rather than merely an isometry. On $\mathcal{H} = \ell^2(\mathbb{N})$, the unilateral right shift $S(x_1, x_2, \dots) = (0, x_1, x_2, \dots)$ satisfies $|\langle S\phi, S\psi \rangle|^2 = |\langle \phi, \psi \rangle|^2$ for all vectors, so it induces an injective probability-preserving map on rays; however $T$ misses the ray $[e_1]$ and $S$ is not unitary ($SS^{*} \neq I$). Likewise, dropping complex scalars to a two-dimensional real Hilbert space fails uniqueness of the phase structure.

### Common mistake

Students sometimes claim that Wigner's theorem implies every quantum symmetry is unitary, forgetting the antiunitary branch. Time reversal $\Theta$ must satisfy $\Theta H \Theta^{-1} = H$ while flipping $t \mapsto -t$ in $e^{-itH}$, which requires $\Theta(iH)\Theta^{-1} = -iH$; a unitary operator would force $\Theta H \Theta^{-1} = -H$ and invert the energy spectrum to be unbounded below!

## Related concepts

This lesson builds on Dirac-von Neumann Hilbert-space axioms of quantum mechanics. It provides the foundation for Projective representations and central extensions and Parity, charge conjugation and time-reversal symmetries.
