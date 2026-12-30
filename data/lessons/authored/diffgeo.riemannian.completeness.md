# Metric completeness of Riemannian manifolds

Metric completeness means that every Cauchy sequence converges in the manifold. It is a global property and is equivalent to geodesic completeness for connected Riemannian manifolds by Hopf-Rinow.

## Definition

A Riemannian manifold $(M,g)$ is metrically complete if every Cauchy sequence in the metric space $(M,d_g)$ converges to a point of $M$. It is geodesically complete if every geodesic can be extended to a geodesic defined for all $t\in\mathbb R$. A closed subset of a complete metric space is complete; a compact Riemannian manifold is complete because every metric space that is compact is complete. The open unit ball and the punctured plane with their Euclidean metrics are incomplete models.

## Theorem and proof

**Theorem.** For a connected Riemannian manifold $(M,g)$, metric completeness is equivalent to geodesic completeness: every Cauchy sequence with respect to $d_g$ converges if and only if every maximal geodesic extends to all real times. This equivalence is the core of the Hopf-Rinow theorem. Closed bounded subsets are compact in complete Riemannian manifolds.

**Proof sketch.** If geodesics are complete, then every tangent vector $v\in T_pM$ yields a geodesic defined through time one, so $\exp_p$ is defined on all of $T_pM$. For any Cauchy sequence, use the exponential map and local compactness of closed balls in $T_pM$ to extract a convergent subsequence along minimizing geodesic directions; local Euclidean estimates show the limit lies in $M$. Conversely, if a maximal geodesic stops at finite time without reaching the boundary of the manifold, its parameter values form a Cauchy sequence whose limit would be a point where local existence extends the geodesic, a contradiction. Hence completeness forces geodesic extension. The closed bounded compactness statement follows by covering the manifold with finitely many coordinate balls and using local compactness and normal coordinates.

## Worked example

On a round sphere of radius $R$ completeness follows from compactness, and every geodesic extends indefinitely. A full great circle has length $2\pi R$, so at $R=3$ the period is $6\pi$. In the punctured Euclidean plane $\mathbb R^2\setminus\{0\}$, the sequence $(1/n,0)$ is Cauchy because its pairwise distances tend to zero, but it has no limit in the punctured plane, so the space is incomplete. The radial geodesic at distance 2 from the origin cannot reach the missing origin even though its remaining radial length would be 2.

## Counterexample

The open interval $(0,1)$ with the usual metric is bounded and every geodesic of the form $\gamma(t)=t$ stays inside only for limited time, while the sequence $1/n$ is Cauchy with limit 0 outside the space. Thus boundedness does not imply completeness. The punctured plane also shows that completeness can fail from removing a single point.

## Common misconceptions

Bounded metric spaces need not be complete; compactness, not boundedness, gives completeness. A closed subset of a complete metric space is complete, but an open subset usually is not. Also, geodesic completeness is a statement about all real parameter times, not just about local existence.

## Related concepts

Builds on length and distance plus metric completeness. It leads to the Hopf-Rinow theorem and comparison theorems.
