# Induced representations and Wigner's particle classification

What is an elementary particle in relativistic quantum physics? In 1939 Eugene Wigner gave a purely mathematical answer: an elementary particle is an irreducible unitary representation of the universal cover of the Poincare group $\widetilde{\mathcal{P}} = \mathbb{R}^{1,3} \rtimes \mathrm{SL}(2, \mathbb{C})$. Using Mackey's theory of induced representations for semidirect products with an abelian normal subgroup, Wigner classified every such representation by two pieces of data: a Lorentz orbit $\mathcal{O}_{p_0}$ in momentum space (determining mass and energy sign) and an irreducible unitary representation of the stabilizer subgroup $H_{p_0} \subset \mathrm{SL}(2, \mathbb{C})$ called **Wigner's little group** (determining spin or helicity).

## Momentum orbits under SO+(1, 3)

Because the translation subgroup $\mathbb{R}^{1,3}$ is abelian, its characters are labeled by four-momenta $p \in (\mathbb{R}^{1,3})^{*}$. The restricted Lorentz group $\mathrm{SO}^{+}(1, 3)$ partitions momentum space into six families of invariant orbits $\mathcal{O}_{p_0} = \{\Lambda p_0 : \Lambda \in \mathrm{SO}^{+}(1, 3)\}$:
1. **Massive positive-energy hyperboloids** $\mathcal{O}_m^+$: $p^2 = m^2 > 0$, $p^0 > 0$ (reference vector $p_0 = (m, 0, 0, 0)$).
2. **Massive negative-energy hyperboloids** $\mathcal{O}_m^-$: $p^2 = m^2 > 0$, $p^0 < 0$.
3. **Massless future light cone** $\mathcal{O}_0^+$: $p^2 = 0$, $p^0 > 0$ (reference vector $p_0 = (E, 0, 0, E)$).
4. **Massless past light cone** $\mathcal{O}_0^-$: $p^2 = 0$, $p^0 < 0$.
5. **Spacelike tachyonic hyperboloids** $\mathcal{O}_{-\mu^2}$: $p^2 = -\mu^2 < 0$ (reference $p_0 = (0, 0, 0, \mu)$).
6. **Vacuum orbit** $\mathcal{O}_{\mathrm{vac}}$: $p = 0$.

## Wigner's little groups for massive and massless orbits

Fix a reference momentum $p_0 \in \mathcal{O}$ and define its **little group** $H_{p_0} = \{A \in \mathrm{SL}(2, \mathbb{C}) : \Phi(A)p_0 = p_0\}$.
- For a **massive particle** ($p_0 = (m, 0, 0, 0)$), the matrices fixing $p_0$ are precisely spatial rotations, so $H_{p_0} = \mathrm{SU}(2)$ (or $\mathrm{SO}(3)$ before lifting). Its unitary irreps are the $(2s+1)$-dimensional spin-$s$ spaces $D^{(s)}$ ($s \in \frac{1}{2}\mathbb{Z}_{\ge 0}$), so a massive spin-$s$ particle has $2s+1$ polarization states!
- For a **massless particle** ($p_0 = (E, 0, 0, E)$), the matrices in $\mathrm{SL}(2, \mathbb{C})$ fixing $X(p_0) = \operatorname{diag}(2E, 0)$ are upper-triangular matrices $\begin{pmatrix} e^{i\theta/2} & z \\ 0 & e^{-i\theta/2} \end{pmatrix}$ ($z \in \mathbb{C}$), forming the double cover $\widetilde{\mathrm{ISO}}(2) \cong \mathbb{R}^2 \rtimes \mathrm{U}(1)$ of the 2D Euclidean group!

## Induced Hilbert spaces and helicity quantization

Physical finite-component massless particles have the noncompact translation subgroup $\mathbb{R}^2 \subset \widetilde{\mathrm{ISO}}(2)$ acting trivially (otherwise they acquire infinitely many continuous-spin polarizations). What remains is a 1D unitary representation of $\mathrm{U}(1)$: $e^{i\theta/2} \mapsto e^{i\lambda\theta}$ where **helicity** $\lambda \in \frac{1}{2}\mathbb{Z}$ is quantized! Because $\mathrm{U}(1)$ irreps are one-dimensional, a massless particle with nonzero helicity $\lambda$ has only **1** state under $\mathcal{P}_+^\uparrow$ (or **2** states $\pm|\lambda|$ once parity is included, explaining why photons have 2 polarizations instead of $2(1)+1 = 3$!).

## Definition

Let $\widetilde{\mathcal{P}} = \mathbb{R}^{1,3} \rtimes \mathrm{SL}(2, \mathbb{C})$. For a momentum orbit $\mathcal{O}_{p_0}$ with Lorentz-invariant measure $d\mu(p) = \frac{d^3\mathbf{p}}{2\omega_{\mathbf{p}}}$ ($\omega_{\mathbf{p}} = \sqrt{|\mathbf{p}|^2 + m^2}$), the **Wigner little group** is $H_{p_0} = \{A \in \mathrm{SL}(2, \mathbb{C}) : \Phi(A)p_0 = p_0\}$. Given a unitary representation $\sigma \colon H_{p_0} \to \mathrm{U}(V)$ and a measurable section $L_p \in \mathrm{SL}(2, \mathbb{C})$ with $\Phi(L_p)p_0 = p$, the **induced representation** acts on $\mathcal{H} = L^2(\mathcal{O}_{p_0}, d\mu; V)$ by
$$\bigl(U(a, A)\psi\bigr)(p) = e^{ia\cdot p}\,\sigma\!\bigl(W(A, p)\bigr)\,\psi\bigl(\Phi(A)^{-1}p\bigr),$$
where $W(A, p) = L_p^{-1} A L_{\Phi(A)^{-1}p} \in H_{p_0}$ is the **Wigner rotation**.

## Theorem

**Wigner's Classification Theorem (Mackey Machine).** Every irreducible unitary representation of $\widetilde{\mathcal{P}} = \mathbb{R}^{1,3} \rtimes \mathrm{SL}(2, \mathbb{C})$ is unitarily equivalent to an induced representation $\operatorname{Ind}_{\mathbb{R}^{1,3}\rtimes H_{p_0}}^{\widetilde{\mathcal{P}}}(e^{ip_0\cdot(\cdot)} \otimes \sigma)$ determined uniquely by a momentum orbit $\mathcal{O}_{p_0}$ and an equivalence class of irreducible unitary representations $\sigma$ of $H_{p_0}$. In particular:
1. Physical massive ($m > 0, p^0 > 0$) particles are classified by mass $m > 0$ and spin $s \in \{0, \frac{1}{2}, 1, \dots\}$ with $2s+1$ internal states.
2. Physical massless ($m = 0, p^0 > 0$, finite polarization) particles are classified by a single quantized helicity $\lambda \in \frac{1}{2}\mathbb{Z}$ (1 state per $\lambda$; 2 states $\pm|\lambda|$ under parity).

## Proof

We verify unitarity and the homomorphism property of the induced representation, and derive the massless little group explicitly. First check $W(A, p) = L_p^{-1} A L_{\Phi(A)^{-1}p} \in H_{p_0}$: applying $\Phi$ to $p_0$ gives
$$\Phi(L_p^{-1})\Phi(A)\Phi(L_{\Phi(A)^{-1}p})p_0 = \Phi(L_p^{-1})\Phi(A)\Phi(A)^{-1}p = \Phi(L_p^{-1})p = p_0,$$
confirming $W(A, p) \in H_{p_0}$. Next check the cocycle composition $W(A_1 A_2, p) = L_p^{-1} A_1 A_2 L_{\Phi(A_1 A_2)^{-1}p} = (L_p^{-1} A_1 L_{\Phi(A_1)^{-1}p})(L_{\Phi(A_1)^{-1}p}^{-1} A_2 L_{\Phi(A_2)^{-1}\Phi(A_1)^{-1}p}) = W(A_1, p)\,W(A_2, \Phi(A_1)^{-1}p)$. Using $\sigma$ being a homomorphism and $a_1\cdot p + a_2\cdot(\Phi(A_1)^{-1}p) = (a_1 + \Phi(A_1)a_2)\cdot p$ immediately yields $U(a_1, A_1)U(a_2, A_2) = U((a_1, A_1)(a_2, A_2))$. Unitarity follows because $\sigma(W(A, p))$ is unitary on $V$, $|e^{ia\cdot p}| = 1$ and $d\mu(p) = d^3\mathbf{p}/(2\omega_{\mathbf{p}})$ is $\mathrm{SO}^{+}(1, 3)$-invariant.

To identify the massless little group at $p_0 = (E, 0, 0, E)$, solve $A X(p_0) A^{*} = X(p_0)$ for $A = \begin{pmatrix} a & b \\ c & d \end{pmatrix} \in \mathrm{SL}(2, \mathbb{C})$ with $X(p_0) = \begin{pmatrix} 2E & 0 \\ 0 & 0 \end{pmatrix}$:
$$A X(p_0) A^{*} = 2E \begin{pmatrix} |a|^2 & a\bar{c} \\ c\bar{a} & |c|^2 \end{pmatrix} = \begin{pmatrix} 2E & 0 \\ 0 & 0 \end{pmatrix}.$$
This forces $c = 0$ and $|a| = 1$, so $a = e^{i\theta/2}$ and $\det A = ad = 1$ forces $d = e^{-i\theta/2}$, while $b \in \mathbb{C}$ is arbitrary! Setting $z = b e^{i\theta/2}$ gives the semidirect product $\mathbb{C} \rtimes \mathrm{U}(1) \cong \widetilde{\mathrm{ISO}}(2)$. Because $\theta \mapsto \theta + 2\pi$ sends $A \mapsto -A$ and $\theta \mapsto \theta + 4\pi$ returns to $+I$, unitary 1D characters with $b$-translations trivial satisfy $\chi(e^{i\theta/2}) = e^{i\lambda\theta}$ with $2\lambda \in \mathbb{Z}$, quantizing helicity to half-integers $\lambda \in \frac{1}{2}\mathbb{Z}$.

## Worked example

Compare the polarization counts of a massive spin-2 tensor boson versus a massless graviton (helicity $\pm 2$, parity-invariant) and a massive spin-1 vector boson ($W/Z$) versus a massless photon (helicity $\pm 1$, parity-invariant):
- Massive spin $s = 1$: little group $\mathrm{SU}(2)$ gives $2(1) + 1 = 3$ polarizations (two transverse plus one longitudinal).
- Massless photon ($|\lambda| = 1$): little group $\widetilde{\mathrm{ISO}}(2)$ with trivial translations gives 1 state per helicity, totaling 2 polarizations ($\lambda = +1, -1$) under parity.
- Massive spin $s = 2$: $2(2) + 1 = 5$ polarizations, whereas a massless graviton ($|\lambda| = 2$) has only 2 polarizations ($\lambda = +2, -2$).

## Counterexample

If one keeps the noncompact translation subgroup $\mathbb{R}^2 \subset \widetilde{\mathrm{ISO}}(2)$ acting **nontrivially** on the massless orbit $\mathcal{O}_0^+$, one obtains Wigner's **continuous-spin representations** labeled by a positive radius $\rho > 0$ in the dual of $\mathbb{R}^2$. Such representations remain completely valid irreducible unitary representations of $\widetilde{\mathcal{P}}$, yet they carry an **infinite tower of helicities** (all integer or all half-integer helicities simultaneously!) at fixed momentum $p_0$, failing to match any observed finite-polarization massless particle. Similarly, on the tachyonic orbit $p^2 = -\mu^2 < 0$, the little group is noncompact $\mathrm{SL}(2, \mathbb{R}) \cong \mathrm{SU}(1, 1)$, whose nontrivial unitary representations are all infinite-dimensional!

### Common mistake

Students frequently assume a massless spin-$s$ particle has $2s + 1$ spin states just like a massive particle, forgetting that no rest frame exists at $m = 0$. The abrupt drop from $2s + 1$ states (for $m > 0$) to 2 helicity states $\pm s$ (for $m = 0$, $s > 0$) is controlled directly by the contraction of the little group from compact $\mathrm{SU}(2)$ to noncompact $\widetilde{\mathrm{ISO}}(2)$.

## Related concepts

This lesson builds on Poincare group, Casimir invariants and Lie algebra and Induced representations. It provides the group-theoretic foundation for relativistic wave equations and quantum field theory.
