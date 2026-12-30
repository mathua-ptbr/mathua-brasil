# Parallel transport

Parallel transport moves fiber vectors along a curve while keeping the covariant derivative zero. Metric compatibility preserves inner products, and holonomy measures the failure of transport to be path-independent.

## Definition

Let $\gamma:[a,b]\to M$ be a piecewise smooth curve in a Riemannian manifold and let $V$ be a vector field along $\gamma$. Then $V$ is parallel along $\gamma$ if $\nabla_{\gamma'}V=0$. In a local frame the components satisfy
$$\frac{dV^k}{dt}+\sum_{i,j}\Gamma^k_{ij}\gamma'^iV^j=0.$$
Parallel transport from $\gamma(a)$ to $\gamma(b)$ is the resulting linear map $P_\gamma:T_{\gamma(a)}M\to T_{\gamma(b)}M$. If $\gamma$ is a loop based at $p$, the composition around the loop is the holonomy transformation at $p$.

## Theorem and proof

**Theorem.** For every piecewise smooth curve $\gamma$ and initial vector $V(a)$, there is a unique parallel vector field along $\gamma$. Parallel transport is a linear isometry between tangent spaces: if $V$ and $W$ are parallel then $g(V,W)$ is constant along $\gamma$. On a simply connected manifold, parallel transport is path-independent exactly when the curvature tensor vanishes.

**Proof sketch.** In a local trivialization the parallel condition is a linear first-order ODE for the components $V^k$. Existence and uniqueness follow from the standard linear ODE theorem on each smooth piece; continuity at corners gives a unique transported vector. For metric compatibility,
$$\frac d{dt}g(V,W)=g(\nabla_{\gamma'}V,W)+g(V,\nabla_{\gamma'}W)=0$$
when both are parallel, so inner products and lengths are preserved. For a small coordinate loop, the holonomy is the integral of the curvature tensor to leading order; vanishing curvature makes the connection locally flat and the transport path-independent on simply connected domains. Conversely a nonzero curvature component produces nonzero holonomy around a sufficiently small loop.

## Worked example

On the unit sphere $S^2$, parallel transport around a geodesic triangle with interior angles $90^\circ$, $90^\circ$ and $90^\circ$ rotates a tangent vector by the spherical excess $90^\circ+90^\circ+90^\circ-180^\circ=90^\circ=\pi/2$ radians. Around a latitude circle of colatitude $\theta$, the holonomy rotation is $2\pi(1-\cos\theta)$; at $\theta=\pi/3$ this is $2\pi(1-1/2)=\pi$ radians.

## Counterexample

In the Euclidean plane parallel transport around any closed loop is the identity. On the unit sphere transport around the octant triangle rotates a tangent vector by $90^\circ$, so transport from north pole to equator depends on the path taken. A flat connection on a non-simply-connected base can still have nontrivial holonomy along noncontractible loops.

## Common misconceptions

Parallel transport does not keep a vector pointing in the same ambient direction in $\mathbb R^3$; it rotates the vector so that it stays tangent and has zero covariant derivative. Also, zero curvature gives path independence only on simply connected domains, not on every manifold loop.

## Related concepts

Builds on the Levi-Civita connection. It leads to geodesics, holonomy of connections and the Ambrose-Singer theorem.
