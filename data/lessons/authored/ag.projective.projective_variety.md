# Projective varieties

A projective variety is an irreducible closed subset of projective space. Unlike an affine variety it has no missing points at infinity, so projective curves and surfaces enjoy strong finiteness properties such as Bezout's theorem and completeness. Its homogeneous coordinate ring carries one more dimension than the variety because it also records the scaling direction through the affine cone over the variety.

## Definitions and hypotheses

Let $k$ be an algebraically closed field and let $I\subset S=k[x_0,\dots,x_n]$ be a homogeneous radical saturated ideal with $V_h(I)\neq\emptyset$ and $S/I$ a domain. The projective variety associated with $I$ is
$$X=V_h(I)=\{[x]\in\mathbb{P}^n_k:F(x)=0\text{ for all homogeneous }F\in I\},$$
with the Zariski topology whose closed sets are intersections with zero sets of homogeneous ideals.

**Definition.** The homogeneous coordinate ring of $X$ is $S(X)=S/I(X)$, where $I(X)$ is the homogeneous ideal of all homogeneous polynomials vanishing on $X$. The dimension of $X$ is the maximum length $d$ of a chain of nonempty irreducible closed subsets $X_0\subsetneq X_1\subsetneq\dots\subsetneq X_d=X$. Equivalently $\dim X=\dim S(X)-1$ by the principal ideal theorem for the affine cone.

## Theorem and proof

**Theorem.** Let $X\subset\mathbb{P}^n_k$ be a projective variety cut out by a homogeneous ideal $I$ of height $c$. Then every minimal prime component of $X$ has dimension $n-c$, and the coordinate ring $S(X)$ is a finitely generated graded domain whose graded pieces are finite dimensional. If $X$ is irreducible and defined by $r$ equations forming a regular sequence of homogeneous degrees $d_1,\dots,d_r$, then $\dim X=n-r$ and the Hilbert polynomial leading coefficient is proportional to the product of the degrees.

**Proof sketch.** The affine cone $C(X)=\{x\in k^{n+1}:F(x)=0\text{ for all }F\in I\}$ has coordinate ring $S(X)$ and is a domain when $S(X)$ is a domain. Its Krull dimension equals $\dim S(X)$, and projectivizing removes the one-dimensional scaling direction, which lowers the dimension by one. Hence $\dim X=\dim C(X)-1$. For a complete intersection of $r$ homogeneous equations in $n+1$ affine variables, Krull's height theorem gives $\dim C(X)=n+1-r$, so $\dim X=n-r$. The degree statement follows from the leading term of the Hilbert series $\prod_{i=1}^r(1-t^{d_i})/(1-t)^{n+1}$. This derivation explains the exact dimension shift between projective and affine cones.

## Worked example and failure modes

**Worked example.** The projective line $\mathbb{P}^1_k\subset\mathbb{P}^1_k$ is defined by the zero ideal and has dimension 1. A single point $P=[1:0:1]\in\mathbb{P}^2_k$ is the projective variety cut out by the two independent homogeneous linear forms $x_1=0$ and $x_0-x_2=0$, whose common zero locus has dimension $2-2=0$. In homogeneous coordinates the point satisfies $x_1=0$ and $x_0=x_2$, so every representative is a nonzero multiple of $(1,0,1)$.

**Counterexample.** The affine line $\mathbb{A}^1_k$ is not a projective variety in the naive sense of being a closed subset of some $\mathbb{P}^n$ isomorphic to $\mathbb{A}^1$. Any closed subset of $\mathbb{P}^1$ is either finite or all of $\mathbb{P}^1$ because every nonzero homogeneous polynomial in two variables has only finitely many projective roots. The missing point at infinity cannot be restored inside $\mathbb{P}^1$, so $\mathbb{A}^1$ is not complete in the same way as a projective variety.

**Common mistake.** Students often announce that the dimension of a projective curve defined by one homogeneous equation in $\mathbb{P}^2$ is 2 because the coordinate ring has three variables before imposing one relation. The affine cone has dimension $3-1=2$, but the projective curve has dimension 1 after projectivization. Always subtract one from the affine cone dimension, so a plane curve in $\mathbb{P}^2$ is one-dimensional.

## Related concepts

This lesson builds on projective space, homogeneous ideals and affine dimension. It leads to Bezout's theorem, curves and their genus and projective embeddings such as the Segre and Veronese maps.
