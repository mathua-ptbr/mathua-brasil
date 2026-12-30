# Embedded submanifolds and level sets

Embedded submanifolds are subsets that are locally coordinate slices. The regular value theorem gives the standard supply of examples from level sets.

## Definition

A subset $S\subseteq M$ is an embedded $k$-submanifold of a smooth $m$-manifold $M$ if around each $p\in S$ there is a chart $(U,\varphi)$ of $M$ such that
$$\varphi(U\cap S)=\{x\in\varphi(U):x^{k+1}=\cdots=x^m=0\}.$$
Equivalently $S$ is locally the zero set of $m-k$ smooth functions with independent differentials. If $F:M^m\to N^n$ is smooth and $c\in N$ is a regular value, meaning $dF_p$ is surjective for every $p\in F^{-1}(c)$, then $F^{-1}(c)$ is an embedded submanifold of dimension $m-n$.

## Theorem and proof

**Theorem.** Under the regularity hypothesis above, every nonempty regular level set $F^{-1}(c)$ has dimension $m-n$ and satisfies
$$T_pF^{-1}(c)=\ker dF_p$$
at each of its points. If $m<n$ a regular value cannot lie in the image when $m-n<0$; if $m=n$ the level set is discrete.

**Proof sketch.** Translate $c$ to 0 and choose coordinates around $p$ and $c$. Since $dF_p$ has rank $n$, an $n\times n$ minor of the Jacobian is invertible. By the implicit function theorem the corresponding $n$ coordinates solve as smooth functions of the remaining $m-n$ variables, giving a graph over an open set of $\mathbb R^{m-n}$. Differentiating $F(x)=c$ shows tangent vectors lie in $\ker dF_p$, and both spaces have dimension $m-n$.

## Worked example

Let $F:\mathbb R^4\to\mathbb R^2$ be $F(x_1,x_2,x_3,x_4)=(x_1,x_2)$. The differential is the constant $2\times4$ matrix with rows $(1,0,0,0)$ and $(0,1,0,0)$, which has rank 2 everywhere. Every value is regular and $F^{-1}(c)$ is an embedded 2-submanifold, the affine plane $x_1=c_1$ and $x_2=c_2$. For a curved example, $S^2$ in $\mathbb R^3$ has dimension 2 and tangent space at $p$ orthogonal to $p$.

## Counterexample

For $F(x,y)=x^2-y^2$ the differential vanishes at $(0,0)$, so 0 is not a regular value. The level set $F^{-1}(0)$ is the union of the lines $y=x$ and $y=-x$, which is not a 1-submanifold near the origin.

## Common misconceptions

Do not state the regular value theorem for a level set without checking every point of the fiber. Also, an injective immersion is not automatically an embedded submanifold unless it is a homeomorphism onto its image with the subspace topology.

## Related concepts

Builds on immersions and submersions plus the implicit function theorem. It prepares the second fundamental form and surface curvature theory.
