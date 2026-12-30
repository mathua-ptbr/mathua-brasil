# Sectional curvature

Sectional curvature assigns a real number to each tangent 2-plane. It packages the curvature tensor in a geometrically meaningful way and determines the tensor by polarization.

## Definition

Let $(M,g)$ be a Riemannian manifold and $P\subseteq T_pM$ a two-dimensional subspace. For independent $u,v\in P$ the sectional curvature of $P$ is
$$K(P)=\frac{\langle R(u,v)v,u\rangle}{\langle u,u\rangle\langle v,v\rangle-\langle u,v\rangle^2}.$$
The denominator is the squared area of the parallelogram spanned by $u$ and $v$ and is positive because $u$ and $v$ are independent. The number is independent of the basis chosen for $P$. For a surface, $K(P)$ is the Gaussian curvature at the point.

## Theorem and proof

**Theorem.** Sectional curvature determines the curvature tensor by polarization. A Riemannian manifold has constant sectional curvature $K$ if and only if
$$R(X,Y)Z=K\bigl(\langle Y,Z\rangle X-\langle X,Z\rangle Y\bigr)$$
for all vector fields. In dimension two scalar curvature is $S=2K$, and for a surface in $\mathbb R^3$ with principal curvatures $k_1,k_2$ at a point the Gaussian curvature is $K=k_1k_2$.

**Proof sketch.** Choose an orthonormal pair $e_i,e_j$ spanning each coordinate 2-plane and let $R_{ijij}=K_{ij}$. Pair symmetry and the algebraic Bianchi identity express every component $R_{ijkl}$ as a linear combination of the values $R_{ijij}$. This reconstruction is polarization in the space of algebraic curvature tensors. If all sectional curvatures equal $K$, then every component has the constant-curvature form. Conversely the displayed constant-curvature tensor gives $K$ on every orthonormal pair and zero cross terms. In dimension two there is only one 2-plane, so the single component equals $K$ and the Ricci trace is $K$ in both directions, giving scalar curvature $2K$. For a surface in $\mathbb R^3$ the Gauss equation says $K=\det S=k_1k_2$.

## Worked example

On a round sphere of radius $R=2$ every tangent 2-plane has sectional curvature $K=1/R^2=1/4$. If $u$ and $v$ are orthogonal tangent vectors of lengths 3 and 4, the denominator is $9\cdot16=144$. Since $K=1/4$, the numerator must be $K\cdot144=36$, and indeed $\langle R(u,v)v,u\rangle=36$. On a flat cylinder the Gaussian curvature is $K=0$ although one principal curvature is nonzero.

## Counterexample

Scaling a metric by a positive factor $c^2$ scales sectional curvature by $c^{-2}$. The unit sphere has $K=1$, while the sphere of radius 2 has $K=1/4$; sectional curvature is not invariant under scaling of the metric. Also, a symmetric bilinear form on 2-planes with the wrong Bianchi signs need not come from a curvature tensor, so not every assignment of numbers to planes is realized.

## Common misconceptions

Sectional curvature is not the Ricci curvature of a vector and not the scalar curvature of a point. In dimension $n$, Ricci curvature on a unit vector is the sum of $n-1$ sectional curvatures of planes containing it, and scalar curvature is the sum over an orthonormal basis of Ricci terms. Sign conventions for $R$ also change the sign of $K$.

## Related concepts

Builds on the curvature tensor and bilinear form ranks. It leads to Ricci curvature, scalar curvature, Gauss-Bonnet and comparison theorems.
