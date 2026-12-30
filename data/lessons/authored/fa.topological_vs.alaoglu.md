# Banach-Alaoglu theorem

The Banach-Alaoglu theorem states that the closed unit ball of a dual space is compact in the weak-star topology. It converts pointwise boundedness into compactness without any separability or reflexivity assumption and is a cornerstone of variational existence arguments.

## Banach-Alaoglu theorem and its hypotheses

Let $X$ be a normed space over $\mathbb{R}$ or $\mathbb{C}$ and let $B_{X^*}=\{f\in X^*:\|f\|\le1\}$.

## Theorem

Then $B_{X^*}$ is compact in the weak-star topology $\sigma(X^*,X)$. More generally the ball $\{f:\|f\|\le M\}$ is weak-star compact for every $M\ge0$.

### Proof sketch

**Proof sketch:** map $f\in B_{X^*}$ to the tuple $(f(x))_{x\in X}$ in the product $P=\prod_{x\in X}\{z\in\mathbb{F}:|z|\le\|x\|\}$. Each factor is a compact closed disk or interval, so $P$ is compact by Tychonoff's theorem. The image is closed because it is defined by the linear identities $f(x+y)=f(x)+f(y)$ and $f(\lambda x)=\lambda f(x)$ and the norm bound. The map is a homeomorphism onto its image when $X^*$ carries the weak-star topology, because the weak-star topology is precisely the topology of coordinate evaluation. Hence $B_{X^*}$ is compact. Notice that no completeness of $X$ is needed and no separability is needed.

## Weak-star compactness from Tychonoff

The proof makes the quantifier structure of compactness explicit: for every open cover by weak-star open sets there is a finite subcover, equivalently every net in $B_{X^*}$ has a subnet converging weak-star to some $f\in B_{X^*}$. Compactness gives a **subnet**, not a subsequence; a subsequence exists only under additional metrizability or separability hypotheses such as separability of $X$. The finite-dimensional restriction is instructive: for $X=\mathbb{R}^n$ with the $\ell^1$ norm, $X^*=\ell^\infty$ is finite-dimensional and weak-star compactness of the dual ball is ordinary compactness of the cube $[-M,M]^n$.

## Worked example

For $n=12$ the unit cube has $2^{12}=4096$ extreme points, and the radius $M=6$ cube has the same number.

## Dual bounds and extreme points of finite-dimensional balls

Before applying compactness, the elementary dual bound is useful: if $\|f\|\le M$ and $\|x\|\le R$ then $|f(x)|\le MR$. With $M=8$ and $R=25$ the guaranteed bound is 200. For $x\in\ell^1_n$ with all $n$ coordinates equal to $a>0$, the dual norm of $\ell^1_n$ is the $\ell^\infty_n$ norm, so $\max_{|f(x)|\le M}|f(x)|=M\|x\|_1=Mna$. With $n=13$, $a=1$ and $M=12$ the maximum is $12\cdot13=156$. This calculation is the finite-dimensional shadow of the dual pairing $\langle f,x\rangle=f(x)$ and is a useful sanity check for dual norm computations.

## Counterexample

The closed unit ball of $\ell^2$ is not compact in the norm topology: the sequence $e_n$ has $\|e_n\|=1$ and $\|e_n-e_m\|_2=\sqrt2$ for $n\ne m$, so it has no norm-convergent subsequence. Banach-Alaoglu does not contradict this because it gives weak-star compactness of a dual ball, and the weak topology of a reflexive space is weaker than its norm topology. Claiming that Alaoglu gives norm compactness of the ball is false in every infinite-dimensional Banach space.

### Common mistake

Believing that compactness produces a convergent sequence rather than a convergent subnet, or applying Banach-Alaoglu to the unit ball of $X$ instead of the unit ball of $X^*$. The theorem is about the weak-star topology on a dual space and specifically about its closed balls.

## Related concepts

This lesson builds on Weak-star topology and Tychonoff compactness. It prepares Krein-Milman, reflexive spaces and existence results in variational analysis.
