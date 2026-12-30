# Exponential map of a Riemannian manifold

The Riemannian exponential map sends a tangent vector to the point reached at time one along the geodesic with that initial velocity. Near the origin it is a diffeomorphism and produces geodesic normal coordinates.

## Definition

Let $(M,g)$ be a Riemannian manifold and $p\in M$. For $v\in T_pM$, let $\gamma_v$ be the maximal geodesic with $\gamma_v(0)=p$ and $\gamma_v'(0)=v$. The exponential map at $p$ is
$$\exp_p(v)=\gamma_v(1)$$
for all $v$ for which $\gamma_v$ is defined on $[0,1]$. Its domain is an open star-shaped neighborhood of $0\in T_pM$. On a complete manifold $\exp_p$ is defined on all of $T_pM$. Identifying $T_0(T_pM)$ with $T_pM$, the differential satisfies $d(\exp_p)_0=\mathrm{id}_{T_pM}$.

## Theorem and proof

**Theorem.** The exponential map $\exp_p$ is smooth on its domain, maps $t\mapsto\exp_p(tv)$ to the geodesic with initial velocity $v$, and is a diffeomorphism from a small ball around 0 onto a neighborhood of $p$. Its inverse on that neighborhood defines normal coordinates. On a complete manifold $\exp_p$ is defined on all $T_pM$, and the injectivity radius at $p$ is the supremum of radii on which $\exp_p$ is a diffeomorphism.

**Proof sketch.** Smooth dependence of geodesics on their initial data follows from the ODE theorem applied to the geodesic equation. The curve $t\mapsto\exp_p(tv)=\gamma_v(t)$ is the geodesic with initial velocity $v$. For $v=0$ the geodesic is constant, and the derivative of $\exp_p$ at 0 in direction $v$ is the derivative of $\gamma_{tv}$ at $t=0$, which is $v$; hence $d(\exp_p)_0=id$. The inverse function theorem then makes $\exp_p$ a local diffeomorphism near 0. On a complete manifold geodesics exist for all time by Hopf-Rinow, so the domain is all of $T_pM$.

## Worked example

In flat Euclidean space the geodesic with initial data $(p,v)$ is $\gamma(t)=p+tv$, so $\exp_p(v)=p+v$. For $p=(1,2)$ and $v=(3,-1)$, $\exp_p(v)=(4,1)$, whose squared distance from the origin is $4^2+1^2=17$. On a round sphere of radius $R$, a tangent vector of norm $\pi R/3$ decays to a chord of length $2R\sin(\pi/6)=R$ between $p$ and $\exp_p(v)$.

## Counterexample

On $S^2$ the map $\exp_p$ is not injective globally: $\exp_p(v)=\exp_p(v')$ whenever $v'$ is obtained by adding a $2\pi$ multiple along the same great-circle direction, and vectors of length $\pi$ in opposite directions both map to the antipode. At the antipode the differential of $\exp_p$ is singular. On complete manifolds $\exp_p$ can still fail to be a global diffeomorphism beyond the cut locus.

## Common misconceptions

The exponential map is only a local diffeomorphism near 0; it need not be global or injective. Also, it is distinct from the Lie group exponential map in general: they coincide for bi-invariant metrics on Lie groups but not for arbitrary left-invariant metrics.

## Related concepts

Builds on geodesics and the inverse function theorem. It leads to normal coordinates, Gauss's lemma and the Hopf-Rinow theorem.
