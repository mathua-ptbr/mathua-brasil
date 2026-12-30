# Fredholm index

The Fredholm index of a Fredholm operator is the integer difference between the dimensions of its kernel and cokernel. It is stable under compact perturbations and continuous deformations, additive under composition and computable from exact sequences.

## Definition and kernel-cokernel formula

Let $T:X\to Y$ be a Fredholm operator between Banach spaces. Its **Fredholm index** is the integer $\operatorname{index}(T)=\dim\ker T-\dim\operatorname{coker}T$, where $\operatorname{coker}T=Y/\operatorname{ran}T$. Both dimensions are finite, so the difference is a well-defined integer. For a Fredholm operator with $\dim\ker T=a$ and $\dim\operatorname{coker}T=b$ the index is $a-b$; with $a=11$ and $b=4$ it is 7. If $T:V\to W$ is a linear map between finite-dimensional spaces with $\dim V=m$, $\dim W=n$ and rank $r$, then rank-nullity gives $\dim\ker T=m-r$ and $\dim\operatorname{coker}T=n-r$. Hence $\operatorname{index}(T)=(m-r)-(n-r)=m-n$, independent of the rank $r$. With $m=12$, $n=8$ and $r=5$ the index is 4. Every finite-dimensional operator is Fredholm, and its index is zero exactly when $\dim V=\dim W$.

## Additivity and invariance

The index is additive under composition: if $S:X\to Y$ and $T:Y\to Z$ are Fredholm then $\operatorname{index}(TS)=\operatorname{index}(S)+\operatorname{index}(T)$. For a direct sum $S\oplus T$ the index is the sum of the indices, and for the unilateral shift $S$ on $\ell^2$ the power $S^k$ has index $-k$; for $k=7$ this is $-7$.

## Theorem

If $K$ is compact then $\operatorname{index}(T+K)=\operatorname{index}(T)$ for every Fredholm $T$.

### Proof sketch

**Proof sketch:** the exact sequence $0\to\ker S\to\ker TS\to\ker T\to\operatorname{coker}S\to\operatorname{coker}TS\to\operatorname{coker}T\to0$ telescopes alternating dimensions to additivity. For compact perturbations, the path $t\mapsto T+tK$ stays in the open set of Fredholm operators for $t\in[0,1]$, and the index is locally constant there because the quotient cokernel bundle is locally trivial.

## Worked example

The product of operators with indices $a=-4$ and $b=9$ has index 5.

## Cokernel dimension from the index

Because $\operatorname{index}(T)=\dim\ker T-\dim\operatorname{coker}T$, any two of the three quantities determine the third. If $\dim\ker T=a$ and $\operatorname{index}(T)=c$ then $\dim\operatorname{coker}T=a-c$. With $a=10$ and $c=-3$ the cokernel has dimension 13. This relation is useful when the Fredholm alternative computes the kernel dimension and homotopy invariance computes the index; the cokernel dimension then follows without solving the adjoint equation. The sign convention also makes clear that a positive index means the kernel is larger than the cokernel, as for the adjoint shift $S^*$ where the index is $+1$. Reversing the convention changes every sign and breaks the adjoint relation $\operatorname{index}(T^*)=-\operatorname{index}(T)$.

## Counterexample

The identity operator $I$ on $\ell^2$ has index 0, while the unilateral shift $S$ is Fredholm with index $-1$. Writing $S=I+(S-I)$ exhibits $S$ as a bounded perturbation of $I$ by $S-I$, so a general bounded perturbation can change the Fredholm index. This does not contradict compact perturbation invariance because $S-I$ is not compact; indeed $S$ is an isometry on an infinite-dimensional space and $S-I$ has essential spectrum intersecting the unit circle.

### Common mistake

Reversing the sign in the definition of index, or thinking every bounded perturbation preserves the index. Only compact perturbations and norm-continuous deformations inside the Fredholm set preserve the index; a general bounded perturbation can change both Fredholm status and index.

## Related concepts

This lesson builds on Fredholm operators and exact sequences of vector spaces. It prepares Toeplitz index theory, spectral flow and the Atiyah-Singer index theorem.
