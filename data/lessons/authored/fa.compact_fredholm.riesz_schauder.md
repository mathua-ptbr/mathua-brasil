# Riesz-Schauder theory

Riesz-Schauder theory is the Fredholm alternative for compact operators. The equation $(I-K)x=y$ has the same finite-dimensional solvability structure as a matrix equation, and the nonzero spectrum of $K$ consists of isolated eigenvalues of finite multiplicity accumulating only at zero.

## Fredholm alternative and spectrum of compact operators

Let $X$ be a Banach space and let $K:X\to X$ be compact.

## Theorem

Then $T=I-K$ is Fredholm of index 0: $\dim\ker(I-K)=\dim\operatorname{coker}(I-K)<\infty$. The **Fredholm alternative** says that for $y\in X$ the equation $(I-K)x=y$ is solvable iff every $f\in X^*$ with $(I-K)^*f=0$ vanishes on $y$; equivalently either $I-K$ is invertible or 1 is an eigenvalue of $K$ with a nonzero finite-dimensional eigenspace. The nonzero spectrum of $K$ consists of isolated eigenvalues of finite multiplicity, and the only possible accumulation point is 0.

### Proof sketch

**Proof sketch:** if $T=I-K$ had an infinite-dimensional kernel or cokernel, the Riesz lemma would give a bounded sequence in its kernel or in a complement of its range such that pairwise differences are bounded away from zero. Since $K$ is compact, such a sequence cannot exist after applying $I-K$. The index-zero statement follows by applying the same argument to $T^*=I-K^*$ and using the compactness of $K^*$.

## Resolvent gaps and isolated eigenvalues

Away from zero the spectrum of a compact operator is discrete. For the compact diagonal operator $K=\operatorname{diag}(1/n)$ on $\ell^2$ the nonzero spectrum is $\{1/n:n\ge1\}$. For $\lambda=1/d$ with integer $d\ge3$, the nearest nonzero spectral points are $1/(d-1)$ and $1/(d+1)$. The closer one is $1/(d+1)$, because $1/d-1/(d+1)=1/(d(d+1))$ is smaller than $1/(d-1)-1/d=1/(d(d-1))$.

## Worked example

Hence the reciprocal of the distance from $1/d$ to the nearest nonzero spectral point is $d(d+1)$. For $d=3$ this is $3\cdot4=12$. As $d$ increases the gaps shrink to zero, illustrating that zero is the only accumulation point. At $\lambda=1/d$ the operator $d^{-1}I-K$ has kernel spanned by $e_d$ and is not invertible.

## Multiplicity sums and eigenvalue counting

Nonzero eigenvalues of a compact operator have finite multiplicity. In the model where $a/n$ is an eigenvalue repeated $n$ times for each $n\ge1$, the total multiplicity of eigenvalues of magnitude at least $1/d$ is found from $a/n\ge1/d$, which is equivalent to $n\le ad$. Setting $m=ad$, the indices $1,2,\ldots,m$ contribute multiplicities $1,2,\ldots,m$, whose sum is $m(m+1)/2$. With $a=2$ and $d=3$ we have $m=6$ and the total multiplicity is $6\cdot7/2=21$. This counting reflects the general compactness fact that only finitely many eigenvalues can have magnitude above a given positive threshold, because infinitely many independent eigenvectors above that threshold would produce a bounded sequence whose compact image has no convergent subsequence.

## Counterexample

The identity operator $K=I$ on an infinite-dimensional Hilbert space has eigenvalue 1 with infinite multiplicity, so it violates the finite-multiplicity conclusion of Riesz-Schauder. The identity is bounded but not compact. Similarly the unilateral shift has spectrum the whole closed unit disk rather than a discrete set accumulating only at zero, and it is not compact either.

### Common mistake

Thinking that a compact operator may have infinitely many nonzero eigenvalues inside a disk bounded away from zero, or assuming every nonzero spectral point is in the resolvent set. Riesz-Schauder permits infinitely many nonzero eigenvalues only when they tend to zero, and at an eigenvalue the resolvent does not exist.

## Related concepts

This lesson builds on Compact operators and finite-rank perturbations. It prepares Essential spectrum, Fredholm operators and Fredholm index.
