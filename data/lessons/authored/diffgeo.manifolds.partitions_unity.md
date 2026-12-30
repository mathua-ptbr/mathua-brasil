# Smooth partitions of unity

Smooth partitions of unity convert local constructions into global ones. They exist on smooth manifolds and are normalized bump functions summing to one.

## Definition

Let $\{U_\alpha\}$ be an open cover of a smooth manifold $M$. A smooth partition of unity subordinate to the cover is a family of smooth functions $\rho_i:M\to[0,1]$ such that the supports $\operatorname{supp}\rho_i=\{x:\rho_i(x)\ne0\}$ form a locally finite family, each support lies in some $U_\alpha$, and $\sum_i\rho_i(x)=1$ for every $x\in M$. On a compact manifold or compact subset the sum may be taken finite. Smooth bump functions on Euclidean space vanish outside a compact ball and equal 1 on a smaller ball.

## Theorem and proof

**Theorem.** Every open cover of a smooth manifold admits a smooth subordinate partition of unity. If locally defined positive semidefinite $(0,2)$-tensors $g_\alpha$ are given on the cover, then
$$g=\sum_i\rho_i\,g_{\alpha(i)}$$
defines a smooth positive semidefinite global tensor, and it is positive definite if at least one summand is positive definite at each point. Local sums are finite because of local finiteness.

**Proof sketch.** Take a locally finite refinement by coordinate balls whose closures lie in the original open sets. Put a smooth bump function around each ball that is positive on a smaller ball still covering $M$. The global sum $S=\sum_i\psi_i$ is locally finite, smooth and strictly positive. Set $\rho_i=\psi_i/S$; smoothness of $S>0$ preserves smoothness of each $\rho_i$, and the weights sum to one. Local finiteness makes every point see only finitely many nonzero terms.

## Worked example

Cover $S^1$ by two overlapping arcs $U_1$ and $U_2$. Choose smooth bumps $\psi_1$ supported in $U_1$ and $\psi_2$ supported in $U_2$ with $\psi_1+\psi_2>0$ everywhere. At a point where $\psi_1=2/3$ and $\psi_2=1/3$ define
$$\rho_1=\frac{2/3}{2/3+1/3}=\frac23,\qquad \rho_2=\frac{1/3}{2/3+1/3}=\frac13.$$
Then $\rho_1+\rho_2=1$. Along a tangent vector $\rho_1'+\rho_2'=0$, so in a three-function partition the third derivative is the negative sum of the other two derivative terms.

## Counterexample

On $\mathbb R$ define $\rho(x)=0$ for $x\le0$ and $\rho(x)=1$ for $x>0$. This is not continuous at 0, so it cannot be part of a smooth partition. An infinite family that is not locally finite can also fail because infinitely many nonzero bumps near one point make the sum undefined.

## Common misconceptions

A partition of unity on a noncompact manifold is locally finite but not necessarily finite. Also, the bump functions must be normalized by their positive sum; unnormalized bumps do not sum to one.

## Related concepts

Builds on smooth atlases, tubular neighborhoods and compactness. It is used to construct Riemannian metrics, connections and Haar measures on Lie groups.
