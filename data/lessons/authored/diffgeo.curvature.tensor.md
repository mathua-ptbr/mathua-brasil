# Curvature tensor on a manifold

The Riemann curvature tensor measures the failure of covariant derivatives to commute. Its symmetries encode metric compatibility and torsion-freeness and reduce its independent components to one scalar function in surface theory.

## Definition

For the Levi-Civita connection $\nabla$ of a Riemannian manifold $(M,g)$, the Riemann curvature endomorphism is
$$R(X,Y)Z=\nabla_X\nabla_YZ-\nabla_Y\nabla_XZ-\nabla_{[X,Y]}Z.$$
It is $C^\infty(M)$-multilinear in $X,Y,Z$, so it is a $(1,3)$-tensor. Lowering the upper index with $g$ gives $R(X,Y,Z,W)=g(R(X,Y)Z,W)$. The sign convention is the one in the displayed formula. On a smooth manifold of dimension $n\ge1$, the tensor is defined on all smooth vector fields.

## Theorem and proof

**Theorem.** The lowered curvature tensor satisfies
$$R(X,Y,Z,W)=-R(Y,X,Z,W)=-R(X,Y,W,Z)=R(Z,W,X,Y),$$
and the first Bianchi identity
$$R(X,Y)Z+R(Y,Z)X+R(Z,X)Y=0.$$
In dimension $n$, the space of algebraic curvature tensors has dimension $n^2(n^2-1)/12$. A Riemannian metric is locally flat if and only if $R=0$ identically.

**Proof sketch.** Multilinearity follows from the Leibniz rule for $\nabla$ and the properties of the commutator; evaluating on $fX$ produces cancellation of derivative terms. Skew-symmetry in the first pair is immediate from the definition, and metric compatibility gives skew-symmetry in the last pair because $g(R(X,Y)Z,W)=-g(R(X,Y)W,Z)$. Pair symmetry and the algebraic Bianchi identity follow by expanding the second derivatives of $g$ in normal coordinates and using the Jacobi identity for the commutators. Counting independent components means selecting a symmetric bilinear form on the space $\Lambda^2T_p^*M$ with values in $\Lambda^2T_p^*M$ satisfying the Bianchi trace condition; the dimension calculation gives $\binom n2^2-\binom n4$ minus the Bianchi relation, which simplifies to $n^2(n^2-1)/12$. Vanishing curvature makes the connection flat by the Frobenius theorem applied to the frame bundle, and a flat metric locally isometric to Euclidean space has zero curvature.

## Worked example

In dimension $n=4$ the number of independent curvature components is
$$\frac{4^2(4^2-1)}{12}=\frac{16\cdot15}{12}=20.$$
For a space of constant sectional curvature $K$, the curvature endomorphism is $R(X,Y)Z=K(g(Y,Z)X-g(X,Z)Y)$. In dimension 2 there is only one independent component, and the Gauss equation identifies it with the Gaussian curvature $K$; for the unit sphere $K=1$ and $R(e_1,e_2)e_2=e_1$.

## Counterexample

A connection with nonzero torsion need not satisfy the pair symmetry or the algebraic Bianchi identity in the stated form; those identities use torsion-freeness and metric compatibility. Also, in polar coordinates on the flat plane some connection coefficients are nonzero and vary, yet all components of $R$ vanish after the full formula is evaluated, so the presence of nonzero Christoffel symbols does not imply nonzero curvature.

## Common misconceptions

Vanishing of $R$ at a single point does not make the manifold flat near that point; derivatives of curvature also matter and nonzero higher-order terms can appear. Also, the order of indices in $R(X,Y)Z$ is fixed by convention; changing it changes signs in the Bianchi identity and sectional curvature formulas.

## Related concepts

Builds on the Levi-Civita connection. It leads to sectional curvature, Ricci curvature, scalar curvature and the Bianchi identities.
