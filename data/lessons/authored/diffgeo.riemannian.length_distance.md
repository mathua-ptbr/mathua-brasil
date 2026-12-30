# Length and distance

Length is the integral of speed, and Riemannian distance is the infimum of curve lengths. This distance makes each connected Riemannian manifold a metric space with the manifold topology.

## Definition

For a piecewise smooth curve $\gamma:[a,b]\to(M,g)$ its length is
$$L_g(\gamma)=\int_a^b\sqrt{g_{\gamma(t)}(\gamma'(t),\gamma'(t))}\,dt.$$
For $p,q\in M$ in the same connected component,
$$d_g(p,q)=\inf\{L_g(\gamma):\gamma(a)=p,\ \gamma(b)=q\},$$
where the infimum runs over piecewise smooth curves. If $M$ is disconnected, the distance between different components is infinite. Length is invariant under smooth reparameterization. A curve is a geodesic segment if it is locally minimizing and has constant speed in affine parameter.

## Theorem and proof

**Theorem.** On a connected Riemannian manifold $(M,g)$, $d_g$ is a metric: it is nonnegative, $d_g(p,q)=0$ if and only if $p=q$, symmetric and satisfies the triangle inequality. Its topology equals the manifold topology. On a compact manifold $(M,d_g)$ is complete and bounded, and local distance in a chart is equivalent to Euclidean distance on compact sub-balls.

**Proof sketch.** Positivity follows because a smooth curve joining distinct points has nonzero speed on a subinterval, while the constant curve gives $d_g(p,p)=0$. Reversing parameterization preserves the speed integral, giving symmetry. Concatenating curves from $p$ to $q$ and from $q$ to $r$ makes the length additive, and taking infima gives the triangle inequality. Continuity and positive definiteness of $g$ bound speeds between positive constants on a compact coordinate ball, giving the local comparison with Euclidean distance. Compactness yields a finite cover by such balls and completeness.

## Worked example

In the Euclidean plane the segment from $(0,0)$ to $(3,4)$ has
$$L=\int_0^1\sqrt{3^2+4^2}\,dt=5.$$
The triangle inequality shows no shorter curve joins these endpoints. On a circle of circumference 10, if one oriented arc between two points has length 7, the other has length 3, so the Riemannian distance is $\min(7,3)=3$.

## Counterexample

In the punctured plane $\mathbb R^2\setminus\{0\}$ the points $(-1,0)$ and $(1,0)$ have distance 2, because curves avoiding the origin have lengths approaching 2 from above. No curve in the punctured plane attains length 2, so a shortest curve need not exist. Also the closed ball around $(1,0)$ of radius 2 is bounded and closed but not compact because the Cauchy sequence $(1/n,0)$ has no limit in the punctured plane.

## Common misconceptions

The Riemannian distance is not always achieved by a minimizing geodesic; Hopf-Rinow guarantees this in complete manifolds, not in incomplete models such as the punctured plane. Length is also not the length of a coordinate straight line in an arbitrary chart; the metric integrand matters.

## Related concepts

Builds on Riemannian metrics and arc length. It leads to geodesics, metric completeness and Hopf-Rinow.
