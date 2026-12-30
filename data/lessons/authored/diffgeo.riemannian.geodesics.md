# Geodesics on Riemannian manifolds

Geodesics are curves with zero acceleration in the Levi-Civita connection. Locally they minimize length, and they are governed by a second-order ODE.

## Definition

Let $\gamma:I\to M$ be a smooth curve in a Riemannian manifold. It is a geodesic if its velocity is parallel along itself,
$$\nabla_{\gamma'}\gamma'=0.$$
In local coordinates this is the geodesic equation
$$\frac{d^2\gamma^k}{dt^2}+\sum_{i,j}\Gamma^k_{ij}\frac{d\gamma^i}{dt}\frac{d\gamma^j}{dt}=0.$$
An affine parameterization has constant speed because $\frac d{dt}g(\gamma',\gamma')=2g(\nabla_{\gamma'}\gamma',\gamma')=0$. A curve is a geodesic segment if it is a geodesic and is minimizing between nearby points.

## Theorem and proof

**Theorem.** Every initial condition $(p,v)\in TM$ determines a unique maximal geodesic $\gamma_v$ with $\gamma_v(0)=p$ and $\gamma_v'(0)=v$. A unit-speed geodesic locally minimizes length: for each $p$ there is a normal neighborhood $U$ such that every geodesic segment inside $U$ is the unique length-minimizing curve between its endpoints. Every geodesic has constant speed proportional to its affine parameter.

**Proof sketch.** The geodesic equation is an explicit second-order system of $n$ ODEs with smooth coefficients $\Gamma^k_{ij}$ on a coordinate chart. Picard-Lindelöf gives existence and uniqueness for a maximal time interval. Constant speed follows by metric compatibility: $\frac d{dt}g(\gamma',\gamma')=2g(\nabla_{\gamma'}\gamma',\gamma')=0$. For local minimization choose normal coordinates at $p$; in a small geodesic ball, the Gauss lemma shows that radial geodesics are stationary for length and the squared-distance function is strictly convex along non-radial curves, so radial geodesics uniquely minimize.

## Worked example

On a round sphere of radius $R$ the geodesics are the great circles traversed at constant speed. A full great circle has length $2\pi R$, so a semicircle joining antipodal points has length $\pi R$. At $R=2$ the semicircle length is $2\pi$. In the Euclidean plane in polar coordinates a geodesic has conserved angular momentum $h=r^2\dot\theta$; at $r=3$ and $\dot\theta=2$ this is $h=9\cdot2=18$.

## Counterexample

A latitude circle on $S^2$ other than the equator is not a geodesic. Its tangent vector has nonzero geodesic curvature, so $\nabla_{\gamma'}\gamma'$ does not vanish; its acceleration in $\mathbb R^3$ has a component tangent to the sphere pointing toward the pole. Also, a great circle longer than a half-circle is not globally minimizing even though it is a geodesic.

## Common misconceptions

Geodesics need not globally minimize length; on the sphere the longer arc between two non-antipodal points is a geodesic but not minimizing. Also, coordinate straight lines in curvilinear coordinates are not automatically geodesics; the geodesic equation includes the Christoffel terms.

## Related concepts

Builds on parallel transport. It leads to the exponential map, normal coordinates and the Jacobi equation.
