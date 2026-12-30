# Smooth atlases and transition maps

A smooth atlas specifies how local Euclidean coordinates patch together on a manifold. Differentiability is intrinsic because smooth transition maps translate derivatives between charts.

## Definition

Let $M$ be a Hausdorff second-countable space. A chart is a pair $(U,\varphi)$ where $U\subseteq M$ is open and $\varphi:U\to V\subseteq\mathbb R^n$ is a homeomorphism onto an open set, with fixed $n\ge1$. A smooth atlas is a covering family of charts $\{(U_\alpha,\varphi_\alpha)\}$ such that every transition map $\varphi_\beta\circ\varphi_\alpha^{-1}$ is smooth on the open overlap $\varphi_\alpha(U_\alpha\cap U_\beta)$. A maximal atlas is a smooth structure. Empty overlaps are allowed, and the dimension $n$ is locally constant.

## Theorem and proof

**Theorem.** Transition maps satisfy the cocycle identity on triple overlaps,
$$(\varphi_\gamma\circ\varphi_\alpha^{-1})=(\varphi_\gamma\circ\varphi_\beta^{-1})\circ(\varphi_\beta\circ\varphi_\alpha^{-1}).$$
If a function $f:M\to\mathbb R$ is smooth in one chart near each point, then it is smooth in every compatible chart.

**Proof sketch.** The cocycle identity is associativity of composition. For smoothness, write $f\circ\varphi_\alpha^{-1}=(f\circ\varphi_\beta^{-1})\circ(\varphi_\beta\circ\varphi_\alpha^{-1})$ on an overlap. The composition of smooth maps between open subsets of Euclidean space is smooth by the chain rule. This uses that the transition map is smooth on the whole overlap, not only at one point.

## Worked example

On $S^1$ use stereographic projection from the north pole $N=(0,1)$ with coordinate $u=x/(1-y)$ and from the south pole $S=(0,-1)$ with coordinate $v=x/(1+y)$. On $S^1\setminus\{N,S\}$ one computes $v=1/u$. The transition map on $\mathbb R\setminus\{0\}$ has derivative $-1/u^2$. At $u=2$ this derivative equals $-1/4$, which is finite and nonzero, so the two charts form a smooth atlas.

## Counterexample

Give $\mathbb R$ the charts $\varphi_1(x)=x$ and $\varphi_2(x)=x^{1/3}$. Both are homeomorphisms onto $\mathbb R$, but the transition $\varphi_2\circ\varphi_1^{-1}(x)=x^{1/3}$ is not differentiable at 0. The pair is a topological atlas but not a smooth atlas.

## Common misconceptions

A common error is to think that any topological charts make a space smooth. Smoothness is a property of the transition maps. Another error is to insist on working in a maximal atlas; one chart suffices locally because smooth transitions make the result chart-independent.

## Related concepts

Builds on tangent bundles and manifolds with boundary. It leads to smooth maps and diffeomorphisms, smooth partitions of unity and matrix Lie groups.
