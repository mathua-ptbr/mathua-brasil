# Hopf-Rinow theorem

The Hopf-Rinow theorem packages several global consequences of completeness on a connected Riemannian manifold. In particular every pair of points is joined by a minimizing geodesic.

## Definition

A connected Riemannian manifold $(M,g)$ satisfies the Hopf-Rinow hypotheses when it is complete as a metric space or geodesically complete. For a point $p\in M$, the injectivity radius is the largest radius on which $\exp_p$ is a diffeomorphism onto its image, and the diameter is $\sup_{p,q}d_g(p,q)$ when finite. A cut point along a geodesic is the first point where the geodesic fails to minimize globally.

## Theorem and proof

**Theorem.** Hopf-Rinow theorem: for a connected Riemannian manifold the following are equivalent:
(1) $(M,d_g)$ is complete;
(2) every geodesic extends for all real time;
(3) every closed bounded subset of $M$ is compact;
(4) for every pair $p,q\in M$ there exists a minimizing geodesic joining $p$ to $q$.
Consequently a compact connected Riemannian manifold is complete, and a complete manifold has finite diameter only if it is bounded.

**Proof sketch.** The implication from metric completeness to geodesic extension uses local existence of geodesics and the fact that a maximal geodesic of finite lifetime would otherwise have parameter values forming a Cauchy sequence with an interior limit. Conversely geodesic completeness makes $\exp_p$ defined on all of $T_pM$. For any $q$, choose a minimizing sequence of curves from $p$ to $q$ and use the Arzelà-Ascoli theorem on a compact parameter interval after reparameterizing by arclength; a limit curve is a minimizing geodesic from $p$ to $q$. To prove closed balls are compact, show every sequence in a closed ball can be extended to a geodesic ray and use local compactness of the unit tangent sphere. Finally, compactness of closed balls gives boundedness and completeness of Cauchy sequences by compactness.

## Worked example

The round sphere $S^n$ of radius $R$ is compact, hence complete. Its diameter is $\pi R$, and every pair of points is joined by a minimizing great-circle arc of length at most $\pi R$. For $R=2$ the diameter is $2\pi$ and the injectivity radius at every point is $\pi$. The flat square torus of side length 6 is complete with injectivity radius 3, because the shortest nonzero lattice vector has length 6 and half of it is the cut radius.

## Counterexample

The open disk of radius 1 with the Euclidean metric is incomplete: a radial geodesic reaches the boundary in finite time and stops, and a closed bounded ball of radius $1/2$ inside the disk is compact, but there are closed bounded subsets near the boundary that are not compact in the disk. Also, an incomplete punctured plane has bounded closed balls that are not compact because they contain sequences converging to the removed origin. Thus completeness cannot be dropped from the equivalence.

## Common misconceptions

Completeness does not mean compactness: $\mathbb R^n$ is complete and noncompact. Compactness implies completeness, but the converse fails. Also, a geodesic that is minimizing up to the cut point may stop minimizing beyond it, for example a great-circle arc longer than half a great circle on a sphere.

## Related concepts

Builds on completeness, normal coordinates and compactness. It is used in comparison geometry, geodesic convexity and global Riemannian geometry.
