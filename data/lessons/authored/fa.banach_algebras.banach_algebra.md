# Banach algebras

A Banach algebra is a complete normed algebra whose norm is submultiplicative. This single inequality makes multiplication continuous, powers grow at most geometrically and the Neumann series available, and it ties algebra to analysis.

## Algebra norms and submultiplicativity

Let $\mathbb{A}$ be an associative algebra over $\mathbb{F}=\mathbb{R}$ or $\mathbb{C}$ with a norm $\|\cdot\|$ that is complete and satisfies $\|ab\|\le\|a\|\|b\|$ for all $a,b\in\mathbb{A}$. Then multiplication is jointly continuous because $\|ab-a_0b_0\|\le\|a-a_0\|\|b\|+\|a_0\|\|b-b_0\|$. A **unital** Banach algebra has a multiplicative identity 1; one may rescale the norm so that $\|1\|=1$ without changing the topology. Standard examples include $\mathbb{C}$ with absolute value, $M_n(\mathbb{C})$ with the operator norm, $C(X)$ with the supremum norm for compact Hausdorff $X$ and $\ell^1(\mathbb{Z})$ with convolution. Submultiplicativity is part of the definition: not every algebra norm satisfies it. For two elements with $\|A\|=6$ and $\|B\|=7$ the inequality gives $\|AB\|\le 6\cdot7=42$. Completeness is used later for series and for the spectral theory.

## The Neumann series and inverse bounds

Let $\mathbb{A}$ be a unital Banach algebra with $\|1\|=1$ and let $x\in\mathbb{A}$ satisfy $\|x\|<1$.

## Theorem

Then $1-x$ is invertible and $(1-x)^{-1}=\sum_{n=0}^{\infty}x^n$, with the bound $\|(1-x)^{-1}\|\le1/(1-\|x\|)$.

### Proof sketch

**Proof sketch:** the partial sums $S_N=\sum_{n=0}^N x^n$ form a Cauchy sequence because $\|x^{n+1}\|\le\|x\|^{n+1}$ and $\|x\|<1$. Completeness produces $S=\lim S_N$. The identity $(1-x)S_N=1-x^{N+1}$ passes to the limit since $\|x^{N+1}\|\to0$, giving $(1-x)S=1$; the same computation on the other side gives $S(1-x)=1$. The norm estimate follows from the triangle inequality and the geometric series: $\|S\|\le\sum_{n=0}^{\infty}\|x\|^n=1/(1-\|x\|)$.

## Worked example

If $\|x\|=a/b=56/60$ then the bound is $b/(b-a)=60/4=15$. The strict inequality $\|x\|<1$ and completeness are both essential.

## Finite-dimensional examples: upper triangular matrix algebras

The set of upper triangular $n\times n$ matrices over $\mathbb{R}$ or $\mathbb{C}$ is closed under multiplication and addition, so it is a finite-dimensional Banach algebra under any operator norm. Its dimension is the number of entries with $i\le j$, namely $1+2+\cdots+n=n(n+1)/2$. **Proof of closure:** if $A$ and $B$ are upper triangular and $i>j$, then $(AB)_{ij}=\sum_{k=1}^n A_{ik}B_{kj}$; every term needs $i\le k\le j$, which is impossible when $i>j$. A direct sum of $k$ copies of this algebra has dimension $k n(n+1)/2$. For $n=18$ and $k=10$ this is $10\cdot18\cdot19/2=1710$. The same count applies to lower triangular matrices and to strictly triangular matrices with nilpotent multiplication.

## Counterexample

On $M_2(\mathbb{R})$ take the entrywise maximum norm $\|A\|_{\max}=\max_{i,j}|a_{ij}|$ and let $A=B=\begin{pmatrix}1&1\\1&1\end{pmatrix}$. Then $\|A\|_{\max}=\|B\|_{\max}=1$, but $A^2=\begin{pmatrix}2&2\\2&2\end{pmatrix}$ has norm $2>1\cdot1$. Hence this algebra norm is not submultiplicative and $M_2(\mathbb{R})$ with the entrywise maximum norm is not a Banach algebra in the sense used here.

### Common mistake

Assuming that every complete algebra norm is automatically submultiplicative, or forgetting completeness when expanding an inverse as a Neumann series. One may always replace an algebra norm by $c\|\cdot\|$ only if submultiplicativity survives the constant, so the normalization requires care.

## Related concepts

This lesson builds on Banach spaces and the definition of a ring. It prepares Invertible group of a Banach algebra, Spectrum of an element and Holomorphic functional calculus.
