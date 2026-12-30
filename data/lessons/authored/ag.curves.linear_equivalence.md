# Linear equivalence and divisor class groups

Linear equivalence identifies divisors that differ by the divisor of a rational function. The quotient of all divisors by principal divisors is the divisor class group, and restricting to degree-zero divisors gives the Picard group component Pic^0. Linear equivalence classes of effective divisors form projective linear systems, which translate divisor questions into linear algebra of global sections.

## Definitions and hypotheses

Let $C$ be a smooth projective curve over an algebraically closed field $k$. Two divisors $D,D'$ on $C$ are linearly equivalent, written $D\sim D'$, when $D-D'=(f)$ for some nonzero rational function $f\in k(C)^\times$.

**Definition.** The divisor class group is $\operatorname{Cl}(C)=\operatorname{Div}(C)/\operatorname{Prin}(C)$. Since principal divisors have degree zero, the degree map descends to a homomorphism $\deg:\operatorname{Cl}(C)\to\mathbb{Z}$ with kernel $\operatorname{Pic}^0(C)$. For a divisor $D$ of degree $d$, the complete linear system is
$$|D|=\{E\ge0:E\sim D\},$$
which is in bijection with the projectivization $\mathbb{P}(L(D))$ of the space of rational functions with $\operatorname{div}(f)+D\ge0$.

## Theorem and proof

**Theorem.** Let $C$ be a smooth projective curve over an algebraically closed field. Then:
1. The complete linear system $|D|$ is a projective space of dimension $l(D)-1$, where $l(D)=\dim_k L(D)$.
2. If $\deg D<0$ then $l(D)=0$ and $|D|=\emptyset$; if $\deg D=0$ then $l(D)=1$ if $D\sim0$ and $l(D)=0$ otherwise.
3. On $\mathbb{P}^1_k$ every two effective divisors of the same degree are linearly equivalent, and $|d[\infty]|\cong\mathbb{P}^d_k$.
4. On a curve of genus $g\ge1$ there exist effective divisors of the same degree that are not linearly equivalent, and $\operatorname{Pic}^0(C)$ is a $g$-dimensional algebraic group.

**Proof sketch.** A section of $L(D)$ is determined by a rational function $f$ with no poles worse than $D$; scaling $f$ by a nonzero scalar does not change the divisor $(f)+D\ge0$. Thus $|D|$ is the projectivization of the vector space $L(D)$, giving dimension $l(D)-1$. A function with $(f)+D\ge0$ and $\deg D<0$ would have a divisor of nonnegative degree equivalent to a negative-degree divisor, contradicting degree-zero invariance of principal divisors. On $\mathbb{P}^1$, let $D$ be an effective divisor of degree $d$ with finite part $D_f=\sum_{a_i\neq\infty} n_i[a_i]$ of degree $d_f$ and coefficient $m$ at infinity, so $d=d_f+m$. The monic polynomial $p(t)=\prod_{a_i\neq\infty}(t-a_i)^{n_i}$ has divisor $D_f-d_f[\infty]$, so $D_f\sim d_f[\infty]$, and therefore $D=D_f+m[\infty]\sim d_f[\infty]+m[\infty]=d[\infty]$. Every effective degree $d$ divisor is therefore linearly equivalent to $d[\infty]$. This derivation produces explicit equivalences on the projective line. For genus $g\ge1$, Abel's theorem and the Jacobian variety identify the neutral component of the divisor class group with a $g$-dimensional abelian variety.

## Worked example and failure modes

**Worked example.** On $\mathbb{P}^1_k$ with coordinate $t$, the function $f(t)=t$ has divisor
$$(t)=[0]-[\infty],$$
so $[0]\sim[\infty]$. More generally for any two distinct points $[a],[b]$ the function $(t-a)/(t-b)$ has divisor $[a]-[b]$, giving $[a]\sim[b]$. Consequently the effective divisor $2[0]$ is linearly equivalent to $2[\infty]$, and the complete linear system $|2[\infty]|$ consists of all effective divisors of degree two. It is isomorphic to $\mathbb{P}^2_k$ because homogeneous binary forms of degree two modulo nonzero scalar form a three-dimensional vector space whose projectivization is a projective plane with coordinates $[a:b:c]$.

**Counterexample.** On an elliptic curve $E$ with origin $O$ the divisors $[P]$ and $[Q]$ for $P\neq Q$ both have degree one, but they are not linearly equivalent. This allows one to define the group structure on $E$ by declaring $P\sim Q$ in $\operatorname{Pic}^0$ after subtracting the base point $O$, which produces a nontrivial group. More directly, if $[P]-[Q]=(f)$ then $f$ would have one simple zero and one simple pole, defining a degree-one map $E\to\mathbb{P}^1$ and forcing $E\cong\mathbb{P}^1$, a contradiction.

**Common mistake.** A student may assume that $\operatorname{Pic}^0(C)$ is trivial because any divisor can be moved to any other divisor of the same degree. That is true on $\mathbb{P}^1$ but false on positive-genus curves, where the dimension of $\operatorname{Pic}^0(C)$ is the genus $g$. Also one must not confuse linear equivalence with equality of divisors: on $\mathbb{P}^1$ the divisors $[0]$ and $[\infty]$ are distinct as formal sums, yet they are linearly equivalent because $(t)=[0]-[\infty]$.

## Related concepts

This lesson builds on Weil divisors, Cartier divisors and rational functions. It supports Riemann-Roch, the group law on elliptic curves and the geometry of linear systems on curves.
