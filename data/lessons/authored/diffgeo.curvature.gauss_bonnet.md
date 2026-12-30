# Gauss-Bonnet theorem

The Gauss-Bonnet theorem links the integral of Gaussian curvature to the topology of a compact oriented surface. Boundary terms encode geodesic curvature and corner angles.

## Definition

Let $S$ be a compact connected oriented smooth surface with smooth boundary $\partial S$ (possibly empty). Let $K$ be its Gaussian curvature and $k_g$ the geodesic curvature of the boundary measured with respect to the induced orientation. The Euler characteristic is
$$\chi(S)=2-2g-b$$
for a surface of genus $g$ with $b$ boundary components. The boundary is geodesic if $k_g=0$ along it.

## Theorem and proof

**Theorem.** Gauss-Bonnet theorem: for a compact oriented surface with smooth boundary,
$$\int_S K\,dA+\oint_{\partial S}k_g\,ds=2\pi\chi(S).$$
For a closed oriented surface ($b=0$) this becomes $\int_S K\,dA=4\pi(1-g)$. If the boundary consists of geodesic segments with exterior turning angles $\theta_i$, the boundary integral is replaced by the sum of turning angles. The theorem is independent of the Riemannian metric on a closed surface and depends only on topology.

**Proof sketch.** Triangulate $S$ by small geodesic triangles and apply the local Gauss-Bonnet formula on each triangle: the curvature integral plus boundary geodesic curvature integral equals the sum of interior angles minus $\pi$ plus corner terms. Summing over all triangles, the geodesic curvature along interior edges cancels because edges are traversed in opposite directions, and the angle contributions at each interior vertex sum to $2\pi$. If there are $V$ vertices, $E$ edges and $F$ faces, the result is $2\pi(V-E+F)=2\pi\chi(S)$ for a closed triangulation. With boundary, boundary edges and vertices leave exactly the boundary geodesic curvature and turning angle terms. Since every compact surface admits such a triangulation, the formula holds globally. Independence of the metric for closed surfaces follows because the left side is always $2\pi\chi(S)$.

## Worked example

For the sphere $S^2$ of radius 2, Gaussian curvature is $K=1/4$ and area is $4\pi R^2=16\pi$, so
$$\int_{S^2}K\,dA=\frac14\cdot16\pi=4\pi=2\pi\chi(S^2)=2\pi\cdot2.$$
For a closed orientable surface of genus $g=1$ (a torus), $\chi=2-2=0$ and the total curvature integral must vanish. A geodesic triangle on the unit sphere with three right angles has angle excess $\pi/2$ and area $\pi/2$, matching $\int K\,dA=\pi/2$.

## Counterexample

Let $S$ be a spherical cap on the unit sphere bounded by a latitude circle at colatitude $\theta$. Its curvature integral is $2\pi(1-\cos\theta)$ and its geodesic boundary curvature integral is $2\pi\cos\theta$, so the sum is $2\pi$. If one omits the boundary term and applies $\int K\,dA=2\pi\chi$ to this disk, one falsely concludes $2\pi(1-\cos\theta)=2\pi$, which fails for every $\theta\ne0$. The boundary term is essential whenever $\partial S\ne\varnothing$.

## Common misconceptions

Gauss-Bonnet is not only a theorem about closed surfaces; for a surface with boundary the geodesic curvature of the boundary must be included. Also, the integral of $K$ on a closed oriented surface is topological, but this does not say $K$ is constant or zero; a torus can have regions of positive and negative curvature whose integral cancels.

## Related concepts

Builds on sectional curvature, Green's theorem and the degree of the Gauss map. It leads to the Euler class and higher-dimensional Gauss-Bonnet-Chern formulas.
