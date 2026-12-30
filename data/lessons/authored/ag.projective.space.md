# Projective space

Projective space compactifies affine space by adding points at infinity so that parallel directions acquire intersections. It is built from lines through the origin in a vector space and therefore carries homogeneous coordinates defined up to simultaneous rescaling by a nonzero scalar. This quotient construction makes projective spaces natural targets for compactifying algebraic varieties and for counting solutions of homogeneous systems over finite fields.

## Definitions and hypotheses

Let $k$ be a field and let $V=k^{n+1}$ be the vector space with basis $e_0,\dots,e_n$. Projective $n$-space is the quotient
$$\mathbb{P}^n_k = (k^{n+1}\setminus\{0\})/k^\times,$$
where $\lambda\cdot (x_0,\dots,x_n)=(\lambda x_0,\dots,\lambda x_n)$ for $\lambda\in k^\times$. A point is written $[x_0:\dots:x_n]$ and is called a projective point or a line in $k^{n+1}$.

**Definition.** The homogeneous coordinate ring of $\mathbb{P}^n_k$ is $S=k[x_0,\dots,x_n]$. For a homogeneous polynomial $F$ of degree $d$ the condition $F(\lambda x)=\lambda^d F(x)=0$ is independent of the representative $\lambda$, so $F$ has a well-defined zero set in $\mathbb{P}^n_k$. The standard affine chart $U_i$ is the subset where $x_i\neq0$, with coordinates $t_j=x_j/x_i$ for $j\neq i$.

## Theorem and proof

**Theorem.** Projective $n$-space over $k$ is covered by the $n+1$ affine charts $U_0,\dots,U_n$, each isomorphic to affine $n$-space $\mathbb{A}^n_k$ via
$$\varphi_i:U_i\to\mathbb{A}^n_k,\qquad [x_0:\dots:x_n]\mapsto \left(\frac{x_0}{x_i},\dots,\widehat{\frac{x_i}{x_i}},\dots,\frac{x_n}{x_i}\right).$$
Over the finite field $\mathbb{F}_q$ the number of points of $\mathbb{P}^n$ is
$$|\mathbb{P}^n(\mathbb{F}_q)|=\frac{q^{n+1}-1}{q-1}=1+q+\dots+q^n.$$
Points with multiple nonzero coordinates lie in several charts, and the charts overlap in principal open sets.

**Proof sketch.** Given a nonzero vector $x$, at least one coordinate $x_i$ is nonzero by definition of the quotient domain, so the chart $U_i$ contains $[x]$. Once $x_i$ is fixed to 1 by rescaling, the remaining $n$ ratios determine the point uniquely, which gives the bijection $U_i\cong\mathbb{A}^n_k$. For the finite count, nonzero vectors in $\mathbb{F}_q^{n+1}$ number $q^{n+1}-1$. Each projective point has a scaling orbit of size $q-1$ because $\lambda\in\mathbb{F}_q^\times$ acts freely. Dividing gives the stated formula. This derivation makes clear why the zero vector is excluded and why projective dimension counts directions rather than vectors.

## Worked example and failure modes

**Worked example.** Over $\mathbb{F}_2$ we have $q=2$ and $n=2$, so $\mathbb{P}^2(\mathbb{F}_2)$ has $(2^3-1)/(2-1)=7$ points. Explicitly the seven points are $[1:0:0]$, $[0:1:0]$, $[0:0:1]$, $[1:1:0]$, $[1:0:1]$, $[0:1:1]$ and $[1:1:1]$. The chart $U_0$ has coordinates $(x_1/x_0,x_2/x_0)$ ranging over $\mathbb{F}_2^2$ and contains the four points with first coordinate 1: $[1:0:0],[1:1:0],[1:0:1],[1:1:1]$.

**Counterexample.** One cannot count projective points by counting all vectors in $k^{n+1}$. Over $\mathbb{F}_2$ the vector space $\mathbb{F}_2^2$ has four vectors, but $\mathbb{P}^1(\mathbb{F}_2)$ has only three points. The zero vector corresponds to no projective point, while the three nonzero vectors represent the three distinct points $[1:0],[0:1],[1:1]$ because the only nonzero scalar is 1.

**Common mistake.** A frequent error is to forget that homogeneous coordinates are only defined up to a nonzero scalar and to treat $[1:2:3]$ and $[2:4:6]$ as different points. In the projective plane over a field these are the same point because multiplying by 2 gives the second representative. Always normalize one nonzero coordinate to 1 before comparing or counting points.

## Related concepts

This lesson builds on affine algebraic sets and topological spaces. It supports affine charts, projective subspaces, homogeneous ideals and representations of projective varieties by homogeneous equations.
