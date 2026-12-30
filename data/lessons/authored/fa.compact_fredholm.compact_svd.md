# Singular value decomposition of compact operators

Every compact operator between Hilbert spaces admits a singular value decomposition with nonnegative singular values tending to zero. The decomposition reduces the operator to a diagonal action between two orthonormal families and makes rank, norms and spectral data transparent.

## Singular value decomposition of compact operators

Let $H_1$ and $H_2$ be separable Hilbert spaces and let $T:H_1\to H_2$ be compact.

## Theorem

Then there exist orthonormal families $(e_n)$ in $H_1$ and $(f_n)$ in $H_2$ and nonincreasing nonnegative singular values $s_1\ge s_2\ge\cdots$, either finitely many nonzero terms or $s_n\to0$, such that $Tx=\sum_n s_n\langle x,e_n\rangle f_n$ and $T^*y=\sum_n s_n\langle y,f_n\rangle e_n$.

### Proof sketch

**Proof sketch:** $T^*T$ is compact, positive and self-adjoint. The spectral theorem for compact self-adjoint operators gives an orthonormal basis of eigenvectors $e_n$ with eigenvalues $\lambda_n\downarrow0$ on the orthogonal complement of the kernel. Set $s_n=\sqrt{\lambda_n}$ and, when $s_n>0$, define $f_n=s_n^{-1}Te_n$. Then $\langle f_n,f_m\rangle=s_n^{-1}s_m^{-1}\langle T^*Te_n,e_m\rangle=\delta_{nm}$, and the series converges in operator norm because $\|T-T_N\|=\sup_{n>N}s_n\to0$. Compactness is used to make the spectral problem discrete with singular values tending to zero.

## Eigenvalues of T*T and singular values

The singular values of $T$ are the nonnegative square roots of the nonzero eigenvalues of $T^*T$, counted with multiplicity. The largest singular value is the operator norm, $\|T\|=s_1$. The sum of squared singular values is the squared Hilbert-Schmidt norm, $\|T\|_{HS}^2=\sum_n s_n^2$, and the sum of singular values is the trace norm $\|T\|_1=\sum_n s_n$. For a finite-rank operator the sum is finite; for a compact operator it may diverge.

## Worked example

For a diagonal compact operator with diagonal entries $a=-15$, $b=15$ and $c=0$, the singular values are 15, 15 and 0, the operator norm is 15, the nuclear norm is 30 and the rank is 2. The minimax formula for singular values follows from the decomposition by restricting $T$ to the span of the first $k+1$ right singular vectors and noting that any rank-$k$ operator has a nonzero kernel there.

## Diagonal and finite-dimensional examples

For a diagonal compact operator $D=\operatorname{diag}(a,b,c)$ the standard basis is an orthonormal eigenbasis and the singular values are $|a|$, $|b|$ and $|c|$. The largest singular value is $\max(|a|,|b|,|c|)$, the nuclear norm is $|a|+|b|+|c|$ and the rank is the number of nonzero entries among $a,b,c$. For $a=-15$, $b=15$ and $c=0$ the largest singular value is 15 and the nuclear norm is 30. In finite dimensions the SVD is $T=F\Sigma E^*$ with unitary matrices $E$ and $F$ and a rectangular diagonal matrix $\Sigma$ of singular values. The rank equals the number of positive diagonal entries of $\Sigma$, and the kernel dimension is the number of zero singular values when the domain equals the codomain. For compact operators the same formulas hold with $e_n$ and $f_n$ sequences rather than finite bases.

## Counterexample

Let $I$ be the identity operator on infinite-dimensional $\ell^2$. Its singular values would all equal 1, so they do not tend to zero and the SVD partial sums $P_N=\sum_{n=1}^N\langle\cdot,e_n\rangle e_n$ satisfy $\|I-P_N\|=1$ for every $N$. Hence the SVD series does not converge to $I$ in operator norm, even though it converges strongly. This refutes the claim that every bounded operator has a norm-convergent singular value decomposition; compactness is exactly what makes the tail norm tend to zero.

### Common mistake

Confusing singular values with eigenvalues, or forgetting to take absolute values on diagonal entries. Singular values are nonnegative by definition even when eigenvalues are negative or complex. Also the norm convergence of the SVD series needs compactness; for a bounded noncompact operator the singular series may only converge strongly.

## Related concepts

This lesson builds on Compact operators, spectral theorem for compact self-adjoint operators and Hilbert spaces. It prepares Schatten classes, best low-rank approximation and compact operator ideals.
