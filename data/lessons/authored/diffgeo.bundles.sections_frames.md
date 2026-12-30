# Sections and local frames

Sections choose a vector in each fiber, and local frames trivialize a bundle over a chart. Frame changes act by invertible matrices and control how section components and derivatives transform.

## Definition

Let $\pi:E\to M$ be a smooth rank-$r$ vector bundle. A smooth section is a smooth map $s:M\to E$ with $\pi\circ s=\mathrm{id}_M$. A local frame over an open set $U\subseteq M$ is a tuple of smooth sections $e_1,\dots,e_r$ of $E|_U$ that are linearly independent at each point, equivalently a local trivialization $U\times\mathbb R^r\cong E|_U$. In a frame a section is $s=\sum_{i=1}^r s^ie_i$ with smooth component functions $s^i$. If $\{e_i\}$ and $\{\tilde e_i\}$ are two frames, then $\tilde e_j=\sum_i A_i{}^j e_i$ for a smooth map $A:U\to\mathrm{GL}(r,\mathbb R)$ and components transform by $s^j=\sum_i A_i{}^j\tilde s^i$.

## Theorem and proof

**Theorem.** A rank-$r$ vector bundle is trivial over $U$ if and only if it admits a local frame over $U$, and globally trivial if and only if it admits a global frame. For a local frame with connection coefficients, the first covariant derivative of a section involves $r$ component functions and their partial derivatives in the $n$ coordinate directions. On a closed oriented $n$-manifold, a tangent vector field has isolated zeros whose indices sum to the Euler characteristic $\chi(M)$ (Poincare-Hopf); in particular $S^2$ admits no nowhere-zero tangent vector field.

**Proof sketch.** If a local frame exists, it defines a linear isomorphism $U\times\mathbb R^r\to E|_U$ by $(p,a^1,\dots,a^r)\mapsto\sum_i a^i e_i(p)$, which is a smooth bundle trivialization because the frame coefficients are linearly independent. Conversely a trivialization supplies the standard basis sections. In a local frame a section is a tuple of $r$ smooth functions; differentiating along $n$ coordinate directions yields $r\cdot n$ scalar partial derivative terms before connection terms are added. For Poincare-Hopf, perturb a generic vector field so its zeros are isolated and nondegenerate; the sum of local indices is homotopy invariant and equals $\chi(M)$ by the index theorem, while a nowhere-zero field has empty zero set and would force $\chi(M)=0$.

## Worked example

On a 2-manifold the tangent bundle has rank 2. In a local coordinate frame a section $(s^1,s^2)$ has first covariant derivative components $\partial_i s^a+\sum_b\Gamma^a_{ib}s^b$, so there are $2\cdot2=4$ scalar partial derivative terms from the two components along two coordinate directions. On the round sphere a rotational tangent vector field vanishes at the north and south poles, each with index $+1$, and the sum $1+1=2$ equals $\chi(S^2)=2$. For a frame change in rank three with diagonal matrix $\operatorname{diag}(2,3,5)$, the transition determinant is $2\cdot3\cdot5=30$.

## Counterexample

The Möbius line bundle over $S^1$ has a local frame on each chart but no global frame because the transition function is $-1$ on overlaps. On the torus $T^2=\mathbb R^2/\mathbb Z^2$ the constant vector field $\partial_x$ is a global nowhere-zero tangent vector field, consistent with $\chi(T^2)=0$. On $S^2$ every tangent vector field vanishes somewhere, consistent with $\chi(S^2)=2$. Thus the existence of a nonzero section is obstructed by topology, not merely by smoothness.

## Common misconceptions

A bundle of rank equal to the base dimension need not have a nonzero section when the Euler characteristic is nonzero, as $TS^2$ shows. Conversely, an even-dimensional closed manifold can have a nonzero section if its Euler characteristic vanishes, as on the torus. Also, a local frame is not a global object; frame changes are invertible matrices, and components of a section depend on the chosen frame.

## Related concepts

Builds on vector bundles. It leads to principal frame bundles, connections, curvature and the Euler class.
