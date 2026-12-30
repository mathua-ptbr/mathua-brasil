# Vector bundles

A vector bundle attaches a vector space to each point of a manifold with smoothly varying transition data. It generalizes tangent and cotangent bundles and supports sections, frames and characteristic classes.

## Definition

Let $M$ be a smooth manifold. A smooth real vector bundle of rank $r$ is a smooth manifold $E$ with a smooth surjection $\pi:E\to M$ such that each fiber $E_p=\pi^{-1}(p)$ is an $r$-dimensional real vector space and every $p\in M$ has a neighborhood $U$ with a diffeomorphism $\Phi_U:\pi^{-1}(U)\to U\times\mathbb R^r$ that is linear on fibers and compatible with projection. On overlaps $U_\alpha\cap U_\beta$, transition functions $g_{\alpha\beta}:U_\alpha\cap U_\beta\to\mathrm{GL}(r,\mathbb R)$ satisfy the cocycle identity
$$g_{\alpha\gamma}=g_{\alpha\beta}g_{\beta\gamma}$$
with the left-to-right composition convention. Complex vector bundles use $\mathbb C^r$ and $\mathrm{GL}(r,\mathbb C)$. The tangent bundle $TM$, cotangent bundle $T^*M$ and trivial bundle $M\times\mathbb R^r$ are examples.

## Theorem and proof

**Theorem.** The transition functions of a vector bundle satisfy the cocycle identity and determine the bundle up to isomorphism. The total space dimension is $\dim M+r$; in local coordinates a vector bundle looks like $U\times\mathbb R^r$. A rank-$r$ bundle over an open set $U$ is trivial if and only if it admits $r$ smooth sections that are linearly independent at every point. A vector bundle need not be globally trivial even when the base is compact and connected.

**Proof sketch.** Compatibility of two trivializations on a triple overlap gives $g_{\alpha\gamma}=g_{\alpha\beta}g_{\beta\gamma}$ by applying the change of fiber coordinates in sequence. Conversely transition functions satisfying the cocycle condition define an equivalence relation on disjoint unions of $U_\alpha\times\mathbb R^r$ whose quotient is a smooth vector bundle. Total space dimension is base dimension plus fiber dimension because local trivializations are diffeomorphisms onto open product sets. If $s_1,\dots,s_r$ are everywhere independent sections, they give a basis of each fiber and define a global bundle isomorphism $M\times\mathbb R^r\to E$; if a global trivialization exists, its constant coordinate sections are such a frame. The tangent bundle of $S^2$ is nontrivial because a nowhere-zero tangent vector field would contradict the hairy ball theorem, confirming that compactness of the base does not force triviality.

## Worked example

The tangent bundle $TS^2$ has rank 2 over a base of dimension 2. The zero section is a copy of $S^2$ and each fiber adds two dimensions, so $\dim TS^2=2+2=4$. In a local tangent coordinate frame a transition matrix is a $2\times2$ invertible matrix with 4 entries. For the trivial bundle $S^1\times\mathbb R^1$, rank is one and total dimension is $1+1=2$. The tensor product of a rank-2 bundle and a rank-3 bundle has rank $2\cdot3=6$ because each fiber is the tensor product of vector spaces.

## Counterexample

The Möbius line bundle over $S^1$ is a smooth real rank-one vector bundle with transition function $-1$ on the overlap of two charts. It is not isomorphic to the trivial bundle $S^1\times\mathbb R$ because it has no globally nonvanishing smooth section: the corresponding Möbius band has no continuous choice of nonzero vector in each line. Thus a rank-one bundle over a connected base need not be trivial.

## Common misconceptions

Not every vector bundle admits a global frame; the Möbius bundle and $TS^2$ are standard counterexamples. Also, the rank and the dimension of the base are distinct: total space dimension is the sum, not the rank alone. Transition functions are not arbitrary matrices at each point; they must satisfy the cocycle condition on triple overlaps.

## Related concepts

Builds on tangent maps and the cotangent bundle. It leads to sections and local frames, principal bundles and characteristic classes.
