# Cotangent bundle

The cotangent bundle is dual to the tangent bundle and carries a canonical one-form and symplectic form. These structures require no metric or coordinate choice.

## Definition

For a smooth $n$-manifold $M$, the cotangent space is $T_p^*M=\operatorname{Hom}_{\mathbb R}(T_pM,\mathbb R)$ and the cotangent bundle is
$$T^*M=\{(p,\alpha):p\in M,\ \alpha\in T_p^*M\}$$
with projection $\pi(p,\alpha)=p$. It is a smooth rank-$n$ vector bundle and a manifold of dimension $2n$. In local coordinates $(x^1,\dots,x^n)$, a covector is $\alpha=\sum_i p_i\,dx^i$, and on overlaps $p'_j=\sum_i p_i\,\partial x^i/\partial y^j$.

## Theorem and proof

**Theorem.** The cotangent bundle is a smooth rank-$n$ vector bundle. The Liouville one-form
$$\theta=\sum_{i=1}^n p_i\,dx^i$$
is defined invariantly by $\theta_{(p,\alpha)}(v)=\alpha(d\pi_{(p,\alpha)}v)$. Its exterior derivative $\omega=-d\theta=\sum_i dx^i\wedge dp_i$ is closed and nondegenerate, hence a symplectic form on $T^*M$.

**Proof sketch.** The transition law for $p_i$ is the dual of the tangent transformation law because $\alpha(v)$ is invariant. The cocycle identity for inverse transpose Jacobians follows from the chain rule. Under a coordinate change, the term from transforming $dx^i$ cancels the transformation of $p_i$, so $\theta$ is global. In cotangent coordinates $-d\theta=\sum_i dx^i\wedge dp_i$ is a constant nondegenerate skew form, and $d\omega=0$ follows from $d^2=0$.

## Worked example

On $T^*\mathbb R^2$ with coordinates $(x,y,p_x,p_y)$ the Liouville form is $\theta=p_x\,dx+p_y\,dy$. At the point $(0,0,3,-1)$ apply $\theta$ to the tangent vector $v=(2,4,5,6)$. Since $d\pi(v)=(2,4)$,
$$\theta(v)=p_x\cdot2+p_y\cdot4=3\cdot2+(-1)\cdot4=2.$$
The momentum components 5 and 6 do not contribute because $\theta$ vanishes on vertical vectors.

## Counterexample

The tangent and cotangent bundles of a general manifold are not canonically isomorphic. In polar coordinates tangent components transform contravariantly while covector components transform covariantly. Also, with $\theta=\sum p_i\,dx^i$ the symplectic form is $\omega=-d\theta$; some texts use $\theta=-\sum p_i\,dx^i$ and $\omega=d\theta$.

## Common misconceptions

A covector is not a tangent vector with the same coordinate transformation law. The fiber of $T_p^*M$ has dimension $n$, not $2n$; the total space has dimension $2n$ because the base contributes another $n$ dimensions.

## Related concepts

Builds on tangent maps and differential forms. It leads to tensor bundles, the metric identification of tangent and cotangent spaces and symplectic geometry.
