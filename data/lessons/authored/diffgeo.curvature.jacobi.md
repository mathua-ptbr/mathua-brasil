# Jacobi fields

Jacobi fields are infinitesimal variations of geodesics. They satisfy a linear second-order equation driven by curvature and determine conjugate points and the local focusing of geodesics.

## Definition

Let $\gamma$ be a geodesic in a Riemannian manifold and let $F(t,s)$ be a smooth variation of $\gamma$ by geodesics with $F(t,0)=\gamma(t)$. The variation field $J(t)=\partial_sF(t,0)\big|_{s=0}$ is a Jacobi field along $\gamma$ and satisfies the Jacobi equation
$$J''+R(J,\gamma')\gamma'=0,$$
where $J''$ is the covariant derivative along $\gamma$. A Jacobi field is determined by initial data $J(0)$ and $J'(0)$. Two points $\gamma(0)$ and $\gamma(t_0)$ are conjugate along $\gamma$ if there is a nonzero Jacobi field along $\gamma$ with $J(0)=0=J(t_0)$. The multiplicity is the dimension of the space of such Jacobi fields.

## Theorem and proof

**Theorem.** The space of Jacobi fields along a geodesic in an $n$-manifold has dimension $2n$. The subspace of Jacobi fields vanishing at $t=0$ has dimension $n$ and corresponds to variations through geodesics starting at $\gamma(0)$. In flat Euclidean space $R(J,\gamma')\gamma'=0$, so Jacobi fields are $J(t)=A+tB$. On a round sphere of radius $R$ the first conjugate point along a unit-speed geodesic occurs at distance $\pi R$ with multiplicity $n-1$.

**Proof sketch.** The Jacobi equation is a linear second-order ODE system for the components of $J$ in a parallel frame along $\gamma$. The coefficients are smooth because the curvature tensor is smooth. Existence and uniqueness for each initial pair $(J(0),J'(0))$ gives a $2n$-dimensional solution space. If $J(0)=0$, the parameter $J'(0)$ alone determines $J$, giving dimension $n$. In flat space the curvature term vanishes and integrating $J''=0$ gives linear fields. On the sphere of radius $R$, curvature is $K=1/R^2$, so in a parallel normal frame the equation is $J''+(1/R^2)J=0$; the solutions vanishing at 0 are multiples of $\sin(t/R)$, which first vanishes at $t=\pi R$ in each of the $n-1$ normal directions, giving multiplicity $n-1$.

## Worked example

In flat Euclidean space let $J(t)=A+tB$. If in one coordinate $A=3$ and $B=4$, then at $t=2$ that coordinate is $J(2)=3+2\cdot4=11$. On $S^2$ a normal Jacobi field along a geodesic has the form $J(t)=A\cos t+B\sin t$. With $A=5$ and $B=-2$, at $t=\pi/2$ we get $J(\pi/2)=B=-2$.

## Counterexample

On a flat plane the nonzero Jacobi field $J(t)=t\,e_1$ vanishes only at $t=0$, so there are no conjugate points and every Jacobi field vanishing at the start stays nonzero for $t>0$. On the unit sphere the Jacobi field $J(t)=\sin t\,e_2$ vanishes at $t=\pi$, showing that nonzero Jacobi fields can vanish again and that geodesics stop being locally minimizing at conjugate points.

## Common misconceptions

The scalar equation $J''+KJ=0$ is valid only in dimension two or for constant sectional curvature in a suitable parallel frame; in higher dimensions the curvature operator acts on the vector-valued Jacobi field. Also, a conjugate point is not always the cut point: the cut point can occur earlier than the first conjugate point in some directions.

## Related concepts

Builds on geodesics and the curvature tensor. It leads to comparison theorems, the Bonnet-Myers theorem and index form arguments.
