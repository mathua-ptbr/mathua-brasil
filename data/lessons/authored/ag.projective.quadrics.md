# Conics and quadrics

Quadrics are projective varieties defined by homogeneous polynomials of degree two. Over an algebraically closed field of characteristic not two, every quadratic form can be diagonalized and its zero locus depends only on the rank and the number of variables. Smooth conics in the projective plane are all isomorphic to the projective line, while higher-dimensional smooth quadrics carry rich geometry accessed through their rank and tangent hyperplanes.

## Definitions and hypotheses

Let $k$ be an algebraically closed field with $\operatorname{char} k\neq2$. A homogeneous quadratic polynomial in $n+1$ variables is
$$Q(x)=\sum_{i,j=0}^{n} a_{ij}x_ix_j,$$
which determines a symmetric matrix $A=(a_{ij})$ after collecting cross terms, with $Q(x)=x^T A x$. The projective quadric is $Q_{\mathrm{pr}}=V_h(Q)\subset\mathbb{P}^n_k$.

**Definition.** The rank of the quadric is the rank of the symmetric matrix $A$. The quadric is smooth when $A$ is nonsingular, equivalently when the partial derivatives $\partial Q/\partial x_i$ have no common nonzero zero. A conic is the case $n=2$, where a nonzero quadratic form has six monomial coefficients before projectivization.

## Theorem and proof

**Theorem.** Over an algebraically closed field of characteristic not two, every quadratic form $Q$ in $n+1$ variables is equivalent under a linear change of coordinates to a sum of $r$ squares
$$Q\sim x_0^2+\dots+x_{r-1}^2,$$
where $r=\operatorname{rank}(A)$. The quadric $Q=0$ is smooth if and only if $r=n+1$. If $r=n+1$ the projective quadric is irreducible of dimension $n-1$ and is smooth at every point. Over the finite field $\mathbb{F}_q$ with $q$ odd every smooth conic in $\mathbb{P}^2_{\mathbb{F}_q}$ has $q+1$ rational points.

**Proof sketch.** Symmetric bilinear forms over a field of characteristic not two are diagonalizable by congruent operations, and over an algebraically closed field every nonzero diagonal entry can be scaled to 1. Thus only the number of nonzero diagonal entries, the rank $r$, matters. The partial derivatives of the diagonal form are $2x_i$ for $i<r$ and zero otherwise, so they vanish simultaneously only when $x_0=\dots=x_{r-1}=0$; a nonzero common zero exists precisely when $r<n+1$ because the remaining variables are free. When $r=n+1$ the quadric is a smooth hypersurface of degree two in $\mathbb{P}^n$ and has dimension $n-1$ by the principal ideal theorem. A smooth conic has genus zero and is isomorphic to $\mathbb{P}^1$, which gives $q+1$ points over $\mathbb{F}_q$. This derivation reduces all quadrics to diagonal forms.

## Worked example and failure modes

**Worked example.** In $\mathbb{P}^2_{\mathbb{C}}$ take $Q=x^2+y^2-z^2$. Its matrix is diagonal with entries $1,1,-1$ and rank 3, so the conic $C=V_h(Q)$ is smooth. The line $z=x$ meets $C$ where $x^2+y^2-x^2=y^2=0$, giving the single point $[1:0:1]$ with multiplicity 2. The line $z=0$ meets $C$ at the two points $[1:i:0]$ and $[1:-i:0]$, each with multiplicity one. Over $\mathbb{F}_5$ the smooth conic has $5+1=6$ rational points.

**Counterexample.** The degenerate quadratic form $Q=xy$ has matrix rank $2<3$, so the conic $V_h(xy)$ is singular. It factors as $V_h(x)\cup V_h(y)$, the union of two projective lines meeting at the singular point $[0:0:1]$. Over $\mathbb{R}$ the form $x^2+y^2+z^2$ is nonsingular as a complex conic but has no real points; smoothness over the algebraic closure does not guarantee real points on the projective quadric.

**Common mistake.** A student may identify two quadratic forms over a field of characteristic not two by comparing the number of variables or the nondegeneracy alone without checking rank and the base field. Over an algebraically closed field of characteristic not two rank is the complete invariant for projective zero sets up to linear change. Over $\mathbb{R}$ signature also matters: $x^2+y^2-z^2=0$ and $x^2+y^2+z^2=0$ both have rank three yet one is empty over $\mathbb{R}$ and the other is a real conic.

## Related concepts

This lesson builds on projective varieties, homogeneous quadratic polynomials and smoothness. It leads to higher-dimensional quadrics, genus zero conics and bilinear forms in projective geometry.
