# Scalar curvature

Scalar curvature is the single scalar obtained by tracing Ricci curvature. It measures average sectional curvature and enters the Einstein-Hilbert action.

## Definition

The scalar curvature of a Riemannian manifold $(M,g)$ is the metric trace of the Ricci tensor:
$$S=\operatorname{tr}_g\operatorname{Ric}=\sum_{i,j=1}^n g^{ij}\operatorname{Ric}(\partial_i,\partial_j).$$
In an orthonormal frame $e_1,\dots,e_n$,
$$S=\sum_{i=1}^n\operatorname{Ric}(e_i,e_i)=\sum_{i\ne j}K(e_i,e_j).$$
For a surface, $S=2K$. For constant sectional curvature $K$ in dimension $n$, $S=n(n-1)K$. On a product $M^m\times N^n$ with constant curvatures $K_M,K_N$, scalar curvature adds: $S=m(m-1)K_M+n(n-1)K_N$.

## Theorem and proof

**Theorem.** Scalar curvature is isometry-invariant. It is the full contraction of the curvature tensor and satisfies $S=2K$ in dimension two and $S=n(n-1)K$ for constant sectional curvature $K$ in dimension $n$. Scalar curvature adds on Riemannian products. The scalar curvature at a point is the sum over an orthonormal frame of Ricci eigenvalues and can be negative.

**Proof sketch.** Taking the trace of $\operatorname{Ric}$ in an orthonormal frame gives the sum of diagonal Ricci entries. Each diagonal entry is the sum of $n-1$ sectional curvatures in planes containing that frame vector; summing over all frame vectors counts each unordered pair twice, giving $S=\sum_{i\ne j}K(e_i,e_j)$. For constant curvature $K$, each of the $n(n-1)$ ordered pairs contributes $K$. In dimension two there is one ordered pair and one unordered plane, so $S=K+K=2K$. On a product the tangent space splits orthogonally into the two factors; mixed sectional curvatures vanish and the curvature tensor is the direct sum of the factor tensors, so traces add.

## Worked example

On $S^4$ of radius 1, $K=1$ on every 2-plane, so
$$S=4\cdot3\cdot1=12.$$
For a product $S^2\times S^3$ with constant curvatures 3 on the $S^2$ factor and 1 on the $S^3$ factor, the scalar curvature is
$$S=2\cdot1\cdot3+3\cdot2\cdot1=6+6=12.$$
On a surface with principal curvatures 2 and 3, $K=6$ and $S=2K=12$.

## Counterexample

Take the product $S^2\times H^2$ where $S^2$ has curvature 3 and the hyperbolic factor has curvature $-1$. Its scalar curvature is $2\cdot1\cdot3+2\cdot1\cdot(-1)=6-2=4>0$, yet the hyperbolic planes have sectional curvature $-1$. Hence positive scalar curvature does not imply positive sectional curvature.

## Common misconceptions

Scalar curvature does not determine the full curvature tensor; in dimension at least three the traceless Weyl part can be nonzero even when scalar curvature vanishes. Also, positive scalar curvature does not force positive sectional or Ricci curvature in every direction.

## Related concepts

Builds on Ricci curvature and sectional curvature. It leads to the Bianchi identities, comparison theorems and variational curvature functionals.
