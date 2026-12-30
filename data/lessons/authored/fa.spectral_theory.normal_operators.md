# Normal operators

A bounded operator is normal when it commutes with its adjoint. Normal operators are exactly those with an orthonormal eigenbasis over the complex field, their norm equals their spectral radius and the spectral theorem gives them a functional calculus on their complex spectrum.

## Normal operators and adjoint norms

Let $H$ be a complex Hilbert space and $T\in B(H)$. Then $T$ is **normal** when $TT^*=T^*T$. This is equivalent to the identity $\|Tx\|=\|T^*x\|$ for every $x\in H$, because $\|Tx\|^2-\|T^*x\|^2=\langle (T^*T-TT^*)x,x\rangle$ and a bounded operator with zero quadratic form for all $x$ is zero over $\mathbb{C}$. Self-adjoint and unitary operators are normal. The real rotation-scaling matrix $[[a,b],[-b,a]]$ is normal because $A^*=[[a,-b],[b,a]]$ commutes with $A$. If $a=sp$ and $b=sq$ with scale $s=6$ and Pythagorean legs $p=12$, $q=16$ of hypotenuse 20, then $a=72$, $b=96$ and the operator norm is $\sqrt{a^2+b^2}=6\cdot20=120$. For normal finite-dimensional operators the spectral theorem gives an orthonormal basis of eigenvectors, so the operator is unitarily diagonalizable over $\mathbb{C}$.

## Theorem

For a normal operator $T$ the spectral radius equals the norm: $\|T\|=\rho(T)=\sup_{\lambda\in\sigma(T)}|\lambda|$. Consequently $\|T^k\|=\|T\|^k$ for every positive integer $k$ and $\|p(T)\|=\sup_{\lambda\in\sigma(T)}|p(\lambda)|$ for every polynomial $p$.

## Spectral radius and powers of normal operators

### Proof sketch

**Proof sketch:** in an orthonormal eigenbasis for finite-dimensional $T$, or via the spectral measure in general, $T$ is a multiplication operator by a bounded function and its norm is the essential supremum of that function, which equals the largest spectral modulus. Powers multiply values, so the supremum of $|\lambda|^k$ is the $k$-th power of the supremum.

## Worked example

With $\|T\|=r=5$, scalar $c=3$ and exponent $k=4$ we get $\|T\|=5$, $\|T^4\|=625$ and $\|3T^4\|=1875$. Normality is what makes the inequality $\|p(T)\|\le\sup|p|$ an equality; a non-normal matrix can have much larger norm than its spectral radius.

## Frobenius norms and eigenvalue moduli

If $T$ is normal on a finite-dimensional Hilbert space, unitary diagonalization $T=U\Lambda U^*$ preserves the Hilbert-Schmidt (Frobenius) norm, so $\|T\|_{HS}^2=\sum_i|\lambda_i|^2$ where $\lambda_i$ are the eigenvalues counted with multiplicity. Also $\operatorname{tr}(T)=\sum_i\lambda_i$ and the spectral projections onto distinct eigenvalues are pairwise orthogonal. For the normal matrix $[[a,b],[-b,a]]$ with $a=10$ and $b=1$ the Frobenius norm squared is $2a^2+2b^2=2(100+1)=202$, which equals the sum of squared moduli of the eigenvalues $a\pm ib$, namely $(a^2+b^2)+(a^2+b^2)=202$. The numerical range of a normal operator is the convex hull of its spectrum. These formulas fail for non-normal matrices: eigenvalues alone do not determine the Frobenius norm when eigenvectors are not orthogonal.

## Counterexample

The matrix $T=[[1,1],[0,1]]$ has only the eigenvalue 1, so its spectral radius is 1. However $\|T\|=1$ and $T^2=[[1,2],[0,1]]$ has norm $\|T^2\|>1$, while normality would force $\|T^2\|=\|T\|^2=1$. Indeed $T$ is not normal: $T^*T=[[1,1],[1,2]]$ and $TT^*=[[2,1],[1,1]]$ differ. Thus non-normal operators need not satisfy $\|T^k\|=\|T\|^k$ or $\|T\|=\rho(T)$.

### Common mistake

Assuming normal means self-adjoint or that eigenvalues of a normal operator are real. Unitary and rotation matrices are normal with complex eigenvalues on the unit circle. Also over the real field a normal matrix need not have an orthonormal basis of real eigenvectors, as a real rotation shows.

## Related concepts

This lesson builds on Adjoint operators and Self-adjoint operators. It prepares Unitary operators, Spectral theorem for normal operators and functional calculus for normal operators.
