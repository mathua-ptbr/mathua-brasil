# Seminorms and gauges

Seminorms are the building blocks of locally convex analysis: they are homogeneous and subadditive functions that may vanish on a nontrivial subspace. Gauges turn convex balanced absorbing sets into seminorms and turn seminorms back into unit balls.

## Seminorm axioms and kernels

A function $p:X\to[0,\infty)$ on a real or complex vector space is a **seminorm** when $p(\lambda x)=|\lambda|p(x)$ for all scalars $\lambda$ and all $x\in X$, and $p(x+y)\le p(x)+p(y)$ for all $x,y\in X$. Setting $\lambda=0$ gives $p(0)=0$, and the reverse triangle inequality $|p(x)-p(y)|\le p(x-y)$ follows from subadditivity. The kernel $N=\{x:p(x)=0\}$ is a linear subspace: if $p(x)=p(y)=0$ then $p(x+y)=0$ and $p(\lambda x)=0$. Thus $p$ induces a norm on the quotient $X/N$ by $\|x+N\|=p(x)$ exactly when $N$ is closed if topological completeness is wanted. A seminorm is a norm precisely when $N=\{0\}$. The triangle inequality must hold for every pair, not only for basis vectors.

## Minkowski gauges of balanced absorbing sets

Conversely, let $A\subseteq X$ be absorbing, balanced and convex.

## Theorem

Then $p_A$ is a seminorm and $A$ is recovered from its gauge up to the boundary: $\{p_A<1\}\subseteq A\subseteq\{p_A\le 1\}$.

### Proof sketch

The proof uses three quantifier steps. Absorption gives, for each $x$, a scalar $t_x>0$ with $x\in t_xA$, so $p_A(x)<\infty$. Balancedness gives $p_A(\lambda x)=|\lambda|p_A(x)$ for every nonzero scalar. Convexity gives: if $x\in sA$ and $y\in tA$ with $s,t>0$, then $x+y\in (s+t)A$, hence $p_A(x+y)\le s+t$, and taking infima yields subadditivity. Without convexity the subadditivity step can fail; without balancedness homogeneity can fail.

## Weighted box and l1 gauges

Two explicit families make the axioms concrete.

## Worked example

On $\mathbb{R}^2$ take $p(x,y)=|a x-y|$ with $a=8$ at $(-7,11)$: the value is $|-56-11|=67$, and its kernel is the line $y=ax$. For the weighted box gauge $p(x,y)=\max(|x|/a,|y|/b)$ with $a=5$, $b=5$ at the scaled point $(a u,b v)$ with $(u,v)=(-2,-8)$ the value is $\max(2,8)=8$. For the weighted $\ell^1$ gauge $p(x,y)=a|x|+b|y|$ with $a=7$, $b=7$ at $(8,7)$ the value is $7\cdot 8+7\cdot 7=105$. In each case the homogeneity and triangle inequality can be checked term by term.

## Counterexample

The function $p(x,y)=|xy|^{1/2}$ on $\mathbb{R}^2$ is nonnegative and homogeneous of degree one because $p(\lambda x,\lambda y)=|\lambda|p(x,y)$. It is not a seminorm: $p(1,0)=0$ and $p(0,1)=0$, while $p((1,0)+(0,1))=p(1,1)=1>0+0$, so subadditivity fails. This shows that homogeneity alone does not produce a seminorm.

### Common mistake

Assuming that a seminorm must vanish only at the origin, or checking only $p(x+y)=p(x)+p(y)$ on coordinate axes. A seminorm may have a large kernel, and subadditivity must be tested on arbitrary pairs of vectors.

## Related concepts

This lesson builds on Locally convex spaces and normed vector spaces. It prepares Frechet spaces, dual pairs and the Minkowski functional constructions used in separation theorems.
