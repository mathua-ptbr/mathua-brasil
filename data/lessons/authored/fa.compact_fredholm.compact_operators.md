# Compact operators

A bounded linear operator between Banach spaces is compact when it maps bounded sets to relatively compact sets. Compact operators form a closed two-sided ideal, and on a Hilbert space they are exactly the norm limits of finite-rank operators and are characterized by singular values tending to zero.

## Compact operators and precompact images

Let $T:X\to Y$ be a bounded linear operator between Banach spaces. Then $T$ is **compact** when the image $T(B_X)$ of the closed unit ball is relatively compact in $Y$, equivalently every bounded sequence $(x_n)$ in $X$ has a subsequence whose image $(Tx_{n_k})$ converges in $Y$. Every finite-rank operator is compact. The identity $I$ on $X$ is compact if and only if $\dim X<\infty$: in infinite dimensions the Riesz lemma produces a sequence of unit vectors separated by a positive distance, so the unit ball is not relatively compact. Sums and scalar multiples of compact operators are compact; if $T$ is compact and $S$ is bounded then $ST$ and $TS$ are compact; and the space $K(X,Y)$ is closed in $B(X,Y)$ because a norm limit of compact operators maps bounded sets into totally bounded sets. On $\ell^2$ the diagonal operator $D=\operatorname{diag}(d_n)$ is compact exactly when $d_n\to0$, because the distance from $D$ to its first $N$ coordinates is $\sup_{n>N}|d_n|$.

## Singular values and best rank-k approximations

In a Hilbert space the compact diagonal operator with singular values $\sigma_n=a/n$ has best rank-$k$ approximation error equal to the next singular value $\sigma_{k+1}=a/(k+1)$. With $a=6$ and $k=2$ the error is $6/3=2$. For singular values $a/n^2$ the value at index $n$ is $a/n^2$; with $a=12$ and $n=7$ this is $12/49$, which rounds to 0.24.

## Theorem

The general extremal characterization is $\sigma_{k+1}(T)=\inf\{\|T-F\|:F\text{ is bounded of rank at most }k\}$.

### Proof sketch

**Proof sketch:** if $F$ has rank at most $k$, then $F$ has a nonzero kernel in the $(k+1)$-dimensional span of the first $k+1$ right singular vectors of $T$; a unit vector $x$ in that kernel satisfies $\|(T-F)x\|=\|Tx\|\ge\sigma_{k+1}$, giving the lower bound. Truncating the singular value expansion after $k$ terms gives an operator $F$ with $\|T-F\|=\sigma_{k+1}$, giving the upper bound. Thus singular value decay measures compressibility of a compact operator.

## Spectral decay of compact diagonal operators

A compact diagonal operator with singular values $a/n$ has only finitely many singular values above any positive threshold.

## Worked example

The inequality $a/n>a/d$ is equivalent to $n<d$, so the number of singular values strictly greater than $a/d$ is $d-1$; for $d=12$ this gives 11. In general the singular values of a compact operator satisfy $\sigma_n\to0$, so for each $\varepsilon>0$ only finitely many satisfy $\sigma_n\ge\varepsilon$. This decay is exactly what makes the finite-rank truncations converge in operator norm and what forces the nonzero spectrum of a compact operator to consist of isolated eigenvalues of finite multiplicity. The compactness of $D$ itself follows from the same tail calculation $\|D-D_N\|=\sup_{n>N}|a/n|\to0$. Compactness is a strict condition: a bounded diagonal operator with entries not tending to zero fails to be compact.

## Counterexample

The identity operator $I$ on $\ell^2$ is bounded with $\|I\|=1$ but is not compact. The standard basis $(e_n)$ lies in the closed unit ball and $\|e_n-e_m\|_2=\sqrt2$ for $n\ne m$, so $(e_n)$ has no convergent subsequence. Hence the unit ball is not relatively compact and the claim that every bounded operator on a Hilbert space is compact fails.

### Common mistake

Treating compactness as boundedness, or thinking a compact operator must map bounded sets to closed compact sets rather than relatively compact sets. Also confusing compact with finite rank: the diagonal operator with entries $1/n$ is compact with infinite-dimensional range and is not finite rank.

## Related concepts

This lesson builds on Bounded operators and Banach spaces. It prepares Finite-rank approximation, Riesz-Schauder theory, Hilbert-Schmidt operators and Singular value decomposition of compact operators.
