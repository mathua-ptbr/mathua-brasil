# Fredholm operators

A Fredholm operator between Banach spaces has finite-dimensional kernel and cokernel and closed range. Atkinson's theorem characterizes Fredholm operators as those invertible modulo compact operators, and the Fredholm index is invariant under compact perturbations.

## Fredholm operators and Atkinson's theorem

Let $T:X\to Y$ be bounded. Then $T$ is **Fredholm** when $\dim\ker T<\infty$, the range $\operatorname{ran}T$ is closed and $\dim(Y/\operatorname{ran}T)<\infty$; the last dimension is $\dim\operatorname{coker}T$.

## Theorem

Atkinson's theorem states that $T$ is Fredholm iff there exist bounded operators $S_1,S_2$ with $S_1T-I$ and $TS_2-I$ compact, equivalently $T$ is invertible in the Calkin algebra $B(X)/K(X)$.

### Proof sketch

**Proof sketch:** when $T$ is Fredholm with closed range, choose finite-dimensional complements $X_0$ to $\ker T$ and $Y_0$ to $\operatorname{ran}T$; then $T|_{X_0}:X_0\to\operatorname{ran}T$ is a bounded isomorphism and extending its inverse by zero on $Y_0$ gives operators whose error with $T$ has finite rank and is therefore compact. Conversely, a compact-perturbation inverse forces the kernel and cokernel to be finite-dimensional, because a compact operator cannot be the identity on an infinite-dimensional subspace.

## Index of shifts and direct sums

For the unilateral shift $S:\ell^2\to\ell^2$ given by $Se_n=e_{n+1}$, the kernel is $\{0\}$.

## Worked example

The range is the closed subspace $\{e_1\}^\perp$ of codimension 1, so $\operatorname{index}(S)=0-1=-1$. Index is additive under composition, hence $\operatorname{index}(S^k)=k\operatorname{index}(S)=-k$; for $k=7$ this is $-7$. The adjoint $S^*$ has kernel spanned by $e_1$ of dimension 1 and range all of $\ell^2$, because $S^*e_{n+1}=e_n$, so $\operatorname{index}(S^*)=1-0=+1$. A direct sum of $a$ copies of $S$ and $b$ copies of $S^*$ has index $-a+b$. With $a=14$ and $b=5$ this is $-9$. These shift examples calibrate the sign convention in every index computation.

## Compact perturbation invariance and products

If $S$ and $T$ are Fredholm then $TS$ is Fredholm and $\operatorname{index}(TS)=\operatorname{index}(T)+\operatorname{index}(S)$; with indices $a=-4$ and $b=9$ the product has index 5. If $K$ is compact then $T+K$ is Fredholm whenever $T$ is, and $\operatorname{index}(T+K)=\operatorname{index}(T)$. **Proof sketch:** Atkinson's theorem gives compact-perturbation inverses and the index additivity follows from the exact sequence $0\to\ker S\to\ker TS\to\ker T\to\operatorname{coker}S\to\operatorname{coker}TS\to\operatorname{coker}T\to0$ by taking alternating dimensions. For a compact perturbation, the map $t\mapsto T+tK$ stays inside the open set of Fredholm operators for $t\in[0,1]$, and the index is locally constant on that open set because it equals the index of a nearby trivialization of the cokernel bundle.

## Counterexample

The compact diagonal operator $D=\operatorname{diag}(1/n)$ on $\ell^2$ is injective: $Dx=0$ implies $x_n/n=0$ for every $n$, so $x=0$. Its range is dense because it contains all finitely supported sequences, but the range is not closed: the vectors $y^{(m)}=(1,1/2,\ldots,1/m,0,\ldots)$ converge in $\ell^2$ to $y=(1/n)$, which is not in the range of $D$ because the only preimage is $(1,1,\ldots)\notin\ell^2$. Hence $\operatorname{coker}D$ is infinite-dimensional and $D$ is not Fredholm, despite being injective with dense range.

### Common mistake

Thinking injectivity plus dense range implies Fredholmness, or forgetting the closed-range requirement in the definition. Also check the sign of the index: the unilateral shift has index $-1$, not $+1$. A bounded operator with dense nonclosed range can have finite kernel and still fail to be Fredholm.

## Related concepts

This lesson builds on Compact operators, Essential spectrum and Banach-space operator theory. It prepares Fredholm index, Toeplitz operators and index theory.
