# Immersions and submersions

Immersions and submersions are constant-rank smooth maps. The constant rank theorem straightens an immersion into an inclusion and a submersion into a projection.

## Definition

A smooth map $f:M^m\to N^n$ is an immersion if $df_p$ is injective for every $p\in M$, which forces $m\le n$. It is a submersion if $df_p$ is surjective for every $p\in M$, which forces $m\ge n$. A value $c\in N$ is regular if every $p\in f^{-1}(c)$ satisfies surjectivity of $df_p$. An embedding is an injective immersion that is a homeomorphism onto its image with the subspace topology.

## Theorem and proof

**Theorem.** If $f$ has constant rank $r$ near $p$, there are charts in which
$$f(x_1,\dots,x_m)=(x_1,\dots,x_r,0,\dots,0).$$
Hence an immersion is locally an embedding and a submersion is locally a projection. If $c$ is a regular value of $f:M^m\to N^n$, then $f^{-1}(c)$ is an embedded submanifold of dimension $m-n$ with tangent space $\ker df_p$.

**Proof sketch.** Rearrange coordinates so an $r\times r$ minor of $df_p$ is invertible and apply the inverse function theorem to straighten the first $r$ coordinate functions. The remaining $m-r$ variables are killed. For a regular value translate $c$ to 0; the last $n$ coordinates form a submersion onto $\mathbb R^n$, so its fibers are coordinate slices of dimension $m-n$. Curves in the fiber have zero derivative in the normal directions, giving the tangent space.

## Worked example

Let $F:\mathbb R^3\to\mathbb R$ be $F(x,y,z)=x^2+y^2+z^2$. Its differential at $p=(x,y,z)$ is the row $(2x,2y,2z)$, which is nonzero whenever $F(p)=1$. Thus 1 is a regular value and $S^2=F^{-1}(1)$ is an embedded submanifold of dimension $3-1=2$. At $p=(1,0,0)$ the tangent space is the plane $v_x=0$.

## Counterexample

The curve $\gamma(t)=(t^2,t^3)$ has $\gamma'(0)=(0,0)$, so it is not an immersion at $t=0$. The figure-eight curve $\beta(t)=(\sin2t,\sin t)$ is an immersion everywhere but $\beta(0)=\beta(\pi)=(0,0)$, so it is not an embedding. Immersion alone does not force injectivity.

## Common misconceptions

An immersion need not be an embedding because self-intersections can occur. Also, not every level set is a submanifold: for $F(x,y)=x^2-y^2$ the value 0 is critical at $(0,0)$ and $F^{-1}(0)$ is two crossing lines.

## Related concepts

Builds on tangent maps and the inverse function theorem, with transversality as a related prerequisite. It leads to embedded submanifolds and the second fundamental form.
