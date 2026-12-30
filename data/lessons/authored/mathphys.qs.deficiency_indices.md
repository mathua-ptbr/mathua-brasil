# Symmetric extensions and von Neumann deficiency indices

A formal differential expression such as momentum $-i\frac{d}{dx}$ or the radial Laplacian $-\frac{d^2}{dr^2}$ initially acts on smooth compactly supported wavefunctions $C_c^{\infty}(\Omega)$, where integration by parts makes it symmetric. Yet physical quantum mechanics demands a self-adjoint operator to generate unitary evolution via Stone's theorem. Von Neumann's extension theory solves the classification problem completely: two nonnegative integers — the deficiency indices $(n_+, n_-)$ — determine whether a closed symmetric operator is already self-adjoint, whether it admits no self-adjoint extensions at all or whether it admits an entire $\mathrm{U}(n)$ family of physically distinct boundary conditions.

## Adjoint domains and the Cayley transform

Let $T$ be a densely defined closed symmetric operator on $\mathcal{H}$, so $T \subset T^{*}$ (meaning $\mathcal{D}(T) \subset \mathcal{D}(T^{*})$ and $T^{*}|_{\mathcal{D}(T)} = T$). For any $z \in \mathbb{C} \setminus \mathbb{R}$, symmetry implies $\|(T - zI)\psi\|^2 = \|(T - \operatorname{Re}(z)I)\psi\|^2 + (\operatorname{Im} z)^2\|\psi\|^2 \ge (\operatorname{Im} z)^2\|\psi\|^2$, so $\operatorname{Ran}(T - zI)$ is a closed subspace of $\mathcal{H}$. Its orthogonal complement is the **deficiency subspace** $\mathcal{K}_z = \operatorname{Ran}(T - \bar{z}I)^{\perp} = \ker(T^{*} - zI)$. The **Cayley transform** $V = (T - iI)(T + iI)^{-1}$ maps $\operatorname{Ran}(T + iI)$ isometrically onto $\operatorname{Ran}(T - iI)$, turning the search for self-adjoint extensions of $T$ into extending a partial isometry $V$ to a unitary operator on $\mathcal{H}$.

## Deficiency indices and von Neumann's criterion

The **deficiency indices** of a closed symmetric operator $T$ are $n_+ = \dim \ker(T^{*} - iI)$ and $n_- = \dim \ker(T^{*} + iI)$ (some texts swap $\pm i$; the condition $n_+ = n_-$ is invariant). Remarkably, $\dim \ker(T^{*} - zI)$ is constant across the entire open upper half-plane $\operatorname{Im} z > 0$ and constant across $\operatorname{Im} z < 0$. By von Neumann's fundamental theorem, $T$ is self-adjoint if and only if $(n_+, n_-) = (0, 0)$; $T$ admits self-adjoint extensions if and only if $n_+ = n_-$.

## Parameterizing self-adjoint extensions by U(n)

When $n_+ = n_- = n < \infty$, every self-adjoint extension $T_U$ corresponds bijectively to a unitary isomorphism $U \colon \mathcal{K}_+ \to \mathcal{K}_-$. Its domain is the direct sum $\mathcal{D}(T_U) = \{\psi_0 + \phi_+ + U\phi_+ : \psi_0 \in \mathcal{D}(T),\; \phi_+ \in \mathcal{K}_+\}$, with action $T_U(\psi_0 + \phi_+ + U\phi_+) = T\psi_0 + i\phi_+ - iU\phi_+$. The real dimension of the parameter manifold $\mathrm{U}(n)$ is $n^2$: for momentum on $[0, L]$, $(n_+, n_-) = (1, 1)$ gives a $\mathrm{U}(1)$ circle of quasi-periodic boundary conditions $\psi(L) = e^{i\theta}\psi(0)$, while $-\frac{d^2}{dx^2}$ on $[0, L]$ has $(n_+, n_-) = (2, 2)$ giving a four-parameter $\mathrm{U}(2)$ family including Dirichlet, Neumann and Robin boundary conditions.

## Definition

Let $T$ be a densely defined closed symmetric operator on a complex Hilbert space $\mathcal{H}$. Its **deficiency subspaces** and **deficiency indices** are
$$\mathcal{K}_+ = \ker(T^{*} - iI), \qquad \mathcal{K}_- = \ker(T^{*} + iI),$$
$$n_+(T) = \dim \mathcal{K}_+, \qquad n_-(T) = \dim \mathcal{K}_-.$$
An operator $T_0$ is **essentially self-adjoint** if its closure $\overline{T_0}$ is self-adjoint, equivalently $n_+(\overline{T_0}) = n_-(\overline{T_0}) = 0$.

## Theorem

**Von Neumann Extension Theorem.** Let $T$ be a closed densely defined symmetric operator on $\mathcal{H}$.
1. **First von Neumann formula**: $\mathcal{D}(T^{*}) = \mathcal{D}(T) \dotplus \mathcal{K}_+ \dotplus \mathcal{K}_-$ (direct sum, orthogonal in the graph inner product $\langle \phi, \psi \rangle_T = \langle \phi, \psi \rangle + \langle T^{*}\phi, T^{*}\psi \rangle$).
2. $T$ admits self-adjoint extensions if and only if $n_+(T) = n_-(T)$, and when $n_+(T) = n_-(T) = n$, the self-adjoint extensions of $T$ are in bijection with unitary operators $U \colon \mathcal{K}_+ \to \mathcal{K}_-$.

## Proof

First verify graph orthogonality of $\mathcal{D}(T)$, $\mathcal{K}_+$ and $\mathcal{K}_-$. For $\psi \in \mathcal{D}(T)$ and $\phi_\pm \in \mathcal{K}_\pm$,
$$\langle \psi, \phi_\pm \rangle_T = \langle \psi, \phi_\pm \rangle + \langle T\psi, \pm i\phi_\pm \rangle = \pm i\langle (T \pm iI)\psi, \phi_\pm \rangle = 0$$
because $\mathcal{K}_\pm = \ker(T^{*} \mp iI) = \operatorname{Ran}(T \pm iI)^{\perp}$ (with inner product linear in the second slot). Similarly $\langle \phi_+, \phi_- \rangle_T = \langle \phi_+, \phi_- \rangle + \langle i\phi_+, -i\phi_- \rangle = \langle \phi_+, \phi_- \rangle - \langle \phi_+, \phi_- \rangle = 0$.

If $w \in \mathcal{D}(T^{*})$ is graph-orthogonal to $\mathcal{D}(T) \oplus \mathcal{K}_+ \oplus \mathcal{K}_-$, then for all $\psi \in \mathcal{D}(T)$, $\langle \psi, w \rangle + \langle T\psi, T^{*}w \rangle = 0$, which means $T^{*}w \in \mathcal{D}(T^{*})$ with $(T^{*})^2 w = -w$. Thus $(T^{*} - iI)(T^{*} + iI)w = 0$, so $(T^{*} + iI)w \in \mathcal{K}_+$. Meanwhile for any $\phi_+ \in \mathcal{K}_+$, $\langle \phi_+, (T^{*} + iI)w \rangle = 0$ because $w \perp_T \mathcal{K}_+$, forcing $(T^{*} + iI)w = 0$, hence $w \in \mathcal{K}_-$. Since $w \perp_T \mathcal{K}_-$, $w = 0$. This proves the direct sum decomposition.

For (2), any closed symmetric extension $S$ of $T$ corresponds to a subspace $M \subset \mathcal{K}_+ \oplus \mathcal{K}_-$ on which the symplectic boundary form $B(\phi, \psi) = \langle T^{*}\phi, \psi \rangle - \langle \phi, T^{*}\psi \rangle$ vanishes. Evaluating on $\phi = \phi_+ + \phi_-$ gives $B(\phi, \phi) = -2i(\|\phi_+\|^2 - \|\phi_-\|^2)$, so $B$ vanishes on $M$ if and only if $\|\phi_+\| = \|\phi_-\|$ for all $\phi_+ + \phi_- \in M$, i.e., $M$ is the graph of an isometry $U \colon D_U \subset \mathcal{K}_+ \to \mathcal{K}_-$. Maximality (self-adjointness, $n_\pm(S) = 0$) holds if and only if $D_U = \mathcal{K}_+$ and $\operatorname{Ran}(U) = \mathcal{K}_-$, which requires $n_+ = n_-$ and makes $U$ unitary.

## Worked example

Consider the minimal momentum operator $T = -i\frac{d}{dx}$ on $\mathcal{H} = L^2(0, 1)$ with domain $\mathcal{D}(T) = H_0^1(0, 1) = \{\psi \in H^1(0, 1) : \psi(0) = \psi(1) = 0\}$. Its adjoint is $T^{*} = -i\frac{d}{dx}$ on $\mathcal{D}(T^{*}) = H^1(0, 1)$. Solve $T^{*}\phi_\pm = \pm i\phi_\pm$:
- $-i\phi_+' = i\phi_+ \implies \phi_+' = -\phi_+ \implies \phi_+(x) = c_+ e^{-x} \in L^2(0, 1)$, so $n_+ = 1$.
- $-i\phi_-' = -i\phi_- \implies \phi_-' = \phi_- \implies \phi_-(x) = c_- e^{x} \in L^2(0, 1)$, so $n_- = 1$.

Since $(n_+, n_-) = (1, 1)$, $T$ has a $\mathrm{U}(1)$ circle of self-adjoint extensions $T_\alpha$ ($\alpha \in [0, 2\pi)$) with boundary condition $\psi(1) = e^{i\alpha}\psi(0)$ and eigenvalues $k_m = 2\pi m + \alpha$ ($m \in \mathbb{Z}$).

## Counterexample

On the half-line $\mathcal{H} = L^2(0, \infty)$, let $T = -i\frac{d}{dx}$ on $H_0^1(0, \infty) = \{\psi \in H^1(0, \infty) : \psi(0) = 0\}$. Again $T^{*} = -i\frac{d}{dx}$ on $H^1(0, \infty)$, so:
- $T^{*}\phi_+ = i\phi_+ \implies \phi_+(x) = c_+ e^{-x} \in L^2(0, \infty) \implies n_+ = 1$.
- $T^{*}\phi_- = -i\phi_- \implies \phi_-(x) = c_- e^{x} \notin L^2(0, \infty) \implies n_- = 0$.

Because $n_+ = 1 \neq 0 = n_-$, von Neumann's theorem proves that $T$ has **no self-adjoint extensions at all** on $L^2(0, \infty)$: physically, translations cannot be unitary on a half-line because probability flows out of or into the boundary $x = 0$.

### Common mistake

A frequent error is to assume that any symmetric operator bounded from below has $(n_+, n_-) = (0, 0)$ (essential self-adjointness). Semiboundedness only guarantees $n_+ = n_-$ (so at least one self-adjoint extension exists, notably the Friedrichs extension); for example, $-\frac{d^2}{dx^2}$ on $C_c^{\infty}(0, 1)$ is strictly positive yet has $(n_+, n_-) = (2, 2)$ and an entire four-parameter $\mathrm{U}(2)$ family of self-adjoint extensions.

## Related concepts

This lesson builds on Symmetric operators and domain conditions and Dirac-von Neumann Hilbert-space axioms of quantum mechanics. It provides the foundation for Relative boundedness and the Kato-Rellich theorem.
