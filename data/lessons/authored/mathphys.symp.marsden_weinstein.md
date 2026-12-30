# Marsden-Weinstein symplectic reduction

When a Hamiltonian system possesses a continuous symmetry group $G$ with an equivariant momentum map $\mu \colon M \to \mathfrak{g}^{*}$, restricting to a level set $\mu^{-1}(\nu)$ eliminates $\dim G$ variables through conservation laws, yet the restriction of $\omega$ to $\mu^{-1}(\nu)$ becomes degenerate along the directions of the symmetry orbits. Marsden-Weinstein reduction quotients out those exact degenerate directions — the orbits of the coadjoint stabilizer $G_\nu$ — producing a smaller, strictly symplectic reduced phase space $M_\nu = \mu^{-1}(\nu)/G_\nu$. Every classic symmetry reduction in mechanics, from eliminating cyclic coordinates to reducing central-force motion to radial dynamics and constructing complex projective space $\mathbb{CP}^{n-1}$ from $\mathbb{C}^n$, is an instance of this theorem.

## Level sets, isotropy subgroups and dimension count

Fix a value $\nu \in \mathfrak{g}^{*}$ and let $G_\nu = \{g \in G : \mathrm{Ad}^{*}_g \nu = \nu\}$ be its coadjoint isotropy subgroup with Lie algebra $\mathfrak{g}_\nu$. Because $\mu$ is equivariant, $G_\nu$ is the maximal subgroup of $G$ preserving the level set $\mu^{-1}(\nu)$. When $\nu$ is a regular value of $\mu$, $\mu^{-1}(\nu)$ has dimension $\dim M - \dim G$. If $G_\nu$ acts freely and properly on $\mu^{-1}(\nu)$, the quotient $M_\nu = \mu^{-1}(\nu)/G_\nu$ is a smooth manifold of dimension
$$\dim M_\nu = \dim M - \dim G - \dim G_\nu.$$
When $G$ is abelian (such as $S^1$ or $T^k$), $G_\nu = G$ so $\dim M_\nu = \dim M - 2\dim G$: each abelian symmetry removes two phase-space dimensions (one cyclic coordinate and one conserved conjugate momentum).

## Kernel of the restricted two-form

Why does quotienting by $G_\nu$ restore nondegeneracy? At any $x \in \mu^{-1}(\nu)$, the tangent space $T_x(\mu^{-1}(\nu)) = \ker(d\mu_x)$ equals the symplectic orthogonal complement $(T_x(G \cdot x))^{\omega}$ of the full $G$-orbit. Therefore the null space (radical) of the pullback two-form $i^{*}\omega$ on $\mu^{-1}(\nu)$ is
$$\ker(i^{*}\omega_x) = T_x(\mu^{-1}(\nu)) \cap (T_x(\mu^{-1}(\nu)))^{\omega} = T_x(\mu^{-1}(\nu)) \cap T_x(G \cdot x) = T_x(G_\nu \cdot x).$$
The degenerate directions of $i^{*}\omega$ coincide precisely with the tangent spaces to the $G_\nu$-orbits, so passing to the quotient $\pi \colon \mu^{-1}(\nu) \to M_\nu$ annihilates the entire kernel and produces a unique nondegenerate closed two-form $\omega_\nu$.

## Reduced Hamiltonian dynamics

Any $G$-invariant Hamiltonian $H \in C^{\infty}(M)$ restricts to a $G_\nu$-invariant function on $\mu^{-1}(\nu)$ and therefore descends to a unique reduced Hamiltonian $H_\nu \in C^{\infty}(M_\nu)$ satisfying $H_\nu \circ \pi = H \circ i$. Integral curves of $X_H$ inside $\mu^{-1}(\nu)$ project directly to integral curves of the reduced Hamiltonian vector field $X_{H_\nu}$ on $(M_\nu, \omega_\nu)$.

## Definition

Let $\Psi \colon G \times M \to M$ be a Hamiltonian action on $(M, \omega)$ with equivariant momentum map $\mu \colon M \to \mathfrak{g}^{*}$. For $\nu \in \mathfrak{g}^{*}$ with coadjoint isotropy group $G_\nu = \{g \in G : \mathrm{Ad}^{*}_g \nu = \nu\}$, assume $\nu$ is a regular value of $\mu$ and $G_\nu$ acts freely and properly on $\mu^{-1}(\nu)$. The quotient manifold $M_\nu = \mu^{-1}(\nu)/G_\nu$ with projection $\pi \colon \mu^{-1}(\nu) \to M_\nu$ and inclusion $i \colon \mu^{-1}(\nu) \hookrightarrow M$ is called the **Marsden-Weinstein symplectic quotient** (or **reduced phase space**), often written $M //_\nu G$.

## Theorem

**Marsden-Weinstein-Meyer Theorem.** Under the assumptions above, there exists a unique symplectic two-form $\omega_\nu$ on $M_\nu = \mu^{-1}(\nu)/G_\nu$ such that
$$\pi^{*}\omega_\nu = i^{*}\omega.$$
Its dimension is $\dim M_\nu = \dim M - \dim G - \dim G_\nu$ (which is always even). Furthermore, every $G$-invariant Hamiltonian $H$ descends to $H_\nu \in C^{\infty}(M_\nu)$ whose flow is the $\pi$-projection of the flow of $X_H$ on $\mu^{-1}(\nu)$.

## Proof

Because $G_\nu$ acts freely and properly on the embedded submanifold $Z = \mu^{-1}(\nu)$, the quotient $\pi \colon Z \to M_\nu$ is a principal $G_\nu$-bundle. First determine the kernel of $i^{*}\omega$ at $x \in Z$. A vector $v \in T_x M$ lies in $T_x Z = \ker(d\mu_x)$ if and only if $d\mu^\xi(v) = 0$ for all $\xi \in \mathfrak{g}$, which by $\iota_{\xi_M}\omega = d\mu^\xi$ means $\omega_x(\xi_M(x), v) = 0$ for all $\xi \in \mathfrak{g}$. Thus $T_x Z = (T_x(G \cdot x))^{\omega}$. Taking symplectic complements gives $(T_x Z)^{\omega} = T_x(G \cdot x)$.

Next, a vector $\xi_M(x) \in T_x(G \cdot x)$ lies in $T_x Z = \ker(d\mu_x)$ if and only if $0 = d\mu_x(\xi_M(x)) = \left.\frac{d}{dt}\right|_{t=0} \mathrm{Ad}^{*}_{\exp(t\xi)}\nu = \mathrm{ad}^{*}_\xi \nu$ (using equivariance of $\mu$), which holds precisely when $\xi \in \mathfrak{g}_\nu$. Hence
$$\ker(i^{*}\omega_x) = T_x Z \cap (T_x Z)^{\omega} = T_x Z \cap T_x(G \cdot x) = T_x(G_\nu \cdot x) = \ker(d\pi_x).$$
Because $i^{*}\omega$ is $G_\nu$-invariant and vanishes on vertical vectors $\ker(d\pi)$, it descends to a unique smooth two-form $\omega_\nu$ on $M_\nu$ satisfying $\pi^{*}\omega_\nu = i^{*}\omega$. Nondegeneracy follows directly because $\ker(i^{*}\omega_x) = \ker(d\pi_x)$: if $\omega_\nu(d\pi(u), d\pi(v)) = 0$ for all $v \in T_x Z$, then $u \in \ker(d\pi_x)$ so $d\pi(u) = 0$. Finally, $\pi^{*}(d\omega_\nu) = d(\pi^{*}\omega_\nu) = d(i^{*}\omega) = i^{*}(d\omega) = 0$; surjectivity of $d\pi$ implies $d\omega_\nu = 0$.

## Worked example

Consider $M = \mathbb{C}^n \cong \mathbb{R}^{2n}$ with $\omega = \sum_{j=1}^n dq^j \wedge dp_j = \frac{i}{2}\sum_{j=1}^n dz^j \wedge d\bar{z}^j$ and the diagonal $G = S^1$ action $e^{i\theta} \cdot z = e^{i\theta} z$. Its equivariant momentum map is $\mu(z) = -\frac{1}{2}|z|^2$ (or $+\frac{1}{2}|z|^2$ with opposite sign convention). For any regular value $\nu = -\frac{r^2}{2} < 0$, the level set $\mu^{-1}(\nu)$ is the $(2n-1)$-sphere $S^{2n-1}(r)$ of radius $r$. Since $S^1$ is abelian, $G_\nu = S^1$ acts freely on $S^{2n-1}(r)$, yielding the reduced symplectic manifold
$$M_\nu = S^{2n-1}(r)/S^1 = \mathbb{CP}^{n-1}$$
equipped with a multiple of the Fubini-Study symplectic form. For $n = 4$ ($\dim M = 8$, $\dim G = \dim G_\nu = 1$), $\dim M_\nu = 8 - 1 - 1 = 6$, which matches $\dim_{\mathbb{R}} \mathbb{CP}^3 = 6$. For non-abelian $G = \mathrm{SO}(3)$ acting on $T^{*}\mathbb{R}^3$ ($\dim M = 6$, $\dim G = 3$) at nonzero angular momentum $\nu \neq 0$, the stabilizer is rotations around $\nu$, so $G_\nu \cong \mathrm{SO}(2)$ has $\dim G_\nu = 1$, giving $\dim M_\nu = 6 - 3 - 1 = 2$ (radial position and radial momentum).

## Counterexample

If the $G_\nu$-action on $\mu^{-1}(\nu)$ fails to be free, the quotient $M_\nu$ develops orbifold or conical singularities and is no longer a smooth symplectic manifold. On $M = \mathbb{C}^2$ with $S^1$ acting by weights $(1, 2)$, i.e., $e^{i\theta}\cdot(z_1, z_2) = (e^{i\theta} z_1, e^{2i\theta} z_2)$ and $\mu(z_1, z_2) = \frac{1}{2}(|z_1|^2 + 2|z_2|^2)$, the value $\nu = 1$ is regular, yet the point $(0, 1/\sqrt{2}) \in \mu^{-1}(1)$ has nontrivial stabilizer $\mathbb{Z}_2 = \{\pm 1\} \subset S^1$. Thus $\mu^{-1}(1)/S^1$ is the weighted projective space $\mathbb{CP}(1, 2)$, a symplectic orbifold with a $\mathbb{Z}_2$ cone point rather than a smooth manifold. At $\nu = 0$ (not a regular value), $\mu^{-1}(0) = \{0\}$ collapses to a point.

### Common mistake

A common error when computing the reduced dimension for a non-abelian symmetry group $G$ is to write $\dim M - 2\dim G$ instead of $\dim M - \dim G - \dim G_\nu$. For a free particle or Kepler problem in $\mathbb{R}^3$ with $G = \mathrm{SO}(3)$ ($\dim G = 3$), writing $6 - 2(3) = 0$ would falsely predict a zero-dimensional reduced phase space; because a nonzero angular momentum vector $\nu \neq 0$ has stabilizer $G_\nu = \mathrm{SO}(2)$ ($\dim G_\nu = 1$), the true reduced phase space has dimension $6 - 3 - 1 = 2$.

## Related concepts

This lesson builds on Hamiltonian group actions and equivariant momentum maps and Principal G-bundles. It serves as the blueprint for gauge reduction in Yang-Mills theory and cotangent bundle reduction in mechanics.
