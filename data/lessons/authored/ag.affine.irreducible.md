# Irreducible varieties and components

Irreducible varieties are the building blocks of affine algebraic geometry, analogous to prime factors in arithmetic. A closed set is irreducible when it cannot be split into two smaller proper closed pieces, and a general variety decomposes uniquely into finitely many irreducible components. Algebraically this is the primary decomposition of the vanishing ideal, so geometry and ideal factorization mirror each other exactly over an algebraically closed field.

## Definitions and hypotheses

A nonempty topological space $X$ is irreducible when $X\neq F_1\cup F_2$ for any proper closed subsets $F_1,F_2\subsetneq X$. Equivalently every nonempty open subset is dense in $X$, and any two nonempty open subsets meet.

**Definition.** An affine variety is an irreducible affine algebraic set $X\subset\mathbb{A}^n_k$ with the induced Zariski topology. $X$ is irreducible precisely when its coordinate ring $k[X]$ is a domain. An irreducible component of an affine algebraic set $Y$ is a maximal irreducible closed subset $Y_i\subset Y$.

## Theorem and proof

**Theorem.** For a nonempty affine algebraic set $X\subset\mathbb{A}^n_k$, the following are equivalent: $X$ is irreducible, $I(X)$ is a prime ideal and $k[X]$ is an integral domain. Moreover $X$ is a finite union of irreducible closed subsets $X=X_1\cup\dots\cup X_r$, unique up to reordering after deleting repetitions, and these are exactly its irreducible components.

**Proof sketch.** Suppose $X=F_1\cup F_2$ with proper closed subsets and choose $f_i\in I(F_i)\setminus I(X)$. Then $f_1f_2$ vanishes on both $F_i$ so $f_1f_2\in I(X)$, while neither $f_i$ lies in $I(X)$. Hence $I(X)$ is not prime. Conversely if $I(X)$ is not prime, pick $fg\in I(X)$ with $f,g\notin I(X)$. Then $X=V(I(X))\subset V(f)\cup V(g)$ and each intersection with $X$ is proper, so $X$ is reducible. For existence and uniqueness of components one uses the ascending chain condition in the Noetherian ring $k[x_1,\dots,x_n]$, which rules out infinite descending chains of closed sets; minimal primes of $I(X)$ supply the components. This derivation turns geometric decomposability into multiplication of functions.

## Worked example and failure modes

**Worked example.** Over an algebraically closed field $k$ consider $X=V(x^2-1)\subset\mathbb{A}^1_k$ with characteristic not equal to 2. The polynomial factors as $(x-1)(x+1)$, so
$$X=V(x-1)\cup V(x+1)=\{1\}\cup\{-1\}.$$
Each singleton is closed and irreducible, and neither contains the other, so $X$ has two irreducible components and $I(X)=(x^2-1)=(x-1)\cap(x+1)$. The coordinate ring $k[x]/(x^2-1)\cong k\times k$ is not a domain.

**Counterexample.** Connectedness does not imply irreducibility. Over an algebraically closed field the set $V(xy)\subset\mathbb{A}^2_k$ is the union of the two coordinate axes $V(x)$ and $V(y)$, which intersect at $(0,0)$. Thus $V(xy)$ is connected yet reducible, with two irreducible components meeting at one point.

**Common mistake.** A student may check whether a polynomial is irreducible by looking only at its degree or at whether it has a root in the base field. Over an algebraically closed field every positive-degree univariate polynomial factors, but in two variables $y^2-x^3$ has no linear factor yet defines an irreducible curve. One must test primality of the ideal, for instance by proving the quotient is a domain.

## Related concepts

This lesson builds on coordinate rings and prime ideals. It leads to dimension theory, primary decomposition, normalization and singular loci of curves and surfaces.
