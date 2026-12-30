# Resolvent set and resolvent

For an element $a$ of a unital Banach algebra the resolvent set is the open set of scalars where $\lambda1-a$ is invertible, and the resolvent function is the inverse. Away from the spectrum it is controlled by a Neumann series, and its algebraic identities drive the spectral theory.

## Resolvent set and the resolvent identity

Let $\mathbb{A}$ be a unital complex Banach algebra and $a\in\mathbb{A}$. The **resolvent set** is $\rho(a)=\{\lambda\in\mathbb{C}:\lambda1-a\in G(\mathbb{A})\}$ and the **resolvent** is $R(\lambda,a)=(\lambda1-a)^{-1}$. Because $G(\mathbb{A})$ is open and $\lambda\mapsto\lambda1-a$ is continuous, $\rho(a)$ is open.

## Theorem

For $\lambda,\mu\in\rho(a)$ the resolvent identity holds: $R(\lambda,a)-R(\mu,a)=(\mu-\lambda)R(\lambda,a)R(\mu,a)$.

### Proof sketch

**Proof:** start from the algebraic identity $(\lambda1-a)^{-1}[(\mu1-a)-(\lambda1-a)](\mu1-a)^{-1}=(\lambda1-a)^{-1}(\mu-\lambda)1(\mu1-a)^{-1}$, then cancel the middle resolvents to rewrite the left side as $R(\lambda,a)-R(\mu,a)$. The identity quantifies over all $\lambda,\mu$ in the resolvent set and shows that commuting resolvents satisfy a divided-difference law.

## Worked example

For an upper triangular matrix with diagonal entries $a$ and $b$ the distance from $\lambda$ to the spectrum is $\min(|\lambda-a|,|\lambda-b|)$.

## Resolvent norm bounds away from the spectrum

If $|\lambda|>\|a\|$, the resolvent exists and its norm satisfies $\|(\lambda1-a)^{-1}\|\le1/(|\lambda|-\|a\|)$. **Proof sketch:** write $\lambda1-a=\lambda(1-\lambda^{-1}a)$ and expand $(1-\lambda^{-1}a)^{-1}=\sum_{n\ge0}(\lambda^{-1}a)^n$. The geometric series has norm at most $\sum_{n\ge0}(\|a\|/|\lambda|)^n=1/(1-\|a\|/|\lambda|)$, and multiplying by $1/|\lambda|$ gives the bound. This estimate is the quantitative core of the spectral radius formula. Multiplying by $\|a\|\le r$ gives the often-used bound $\|a\|\|(\lambda1-a)^{-1}\|\le r/(M-r)$ when $|\lambda|=M>r$. With $r=54$ and $M=57$ the bound is $54/(57-54)=18$. The hypothesis $M>r$ is essential: the estimate is derived from $\|\lambda^{-1}a\|<1$, and on the boundary $M=r$ the Neumann series need not converge.

## Finite-dimensional resolvent determinants

For a finite-dimensional matrix $A$ the resolvent entries are rational functions with denominator $\det(\lambda I-A)$, so the spectrum is exactly the zero set of the characteristic polynomial. For a $2\times2$ upper triangular matrix $A=\begin{pmatrix}a&b\\0&d\end{pmatrix}$ the matrix $\lambda I-A$ is upper triangular with diagonal entries $\lambda-a$ and $\lambda-d$, hence $\det(\lambda I-A)=(\lambda-a)(\lambda-d)$. With $a=1$, $d=5$ and $\lambda=3$ this determinant is $(3-1)(3-5)=2(-2)=-4$. The resolvent itself is $\begin{pmatrix}1/(\lambda-a)&-b/((\lambda-a)(\lambda-d))\\0&1/(\lambda-d)\end{pmatrix}$ whenever $\lambda$ is different from both eigenvalues. This explicit formula lets one check the resolvent identity entry by entry and explains why poles occur only at spectral points.

## Counterexample

Let $A=\operatorname{diag}(2,0)$ on $\mathbb{C}^2$ and take $\lambda=1$. Then $\|A\|=2$ and $|\lambda|-\|A\|=-1$, so the formula $\|(\lambda I-A)^{-1}\|\le1/(|\lambda|-\|A\|)$ would give a negative upper bound. Yet $I-A=\operatorname{diag}(-1,1)$ is invertible with inverse norm 1. The inequality is not false as a statement about this $\lambda$ because its hypothesis $|\lambda|>\|A\|$ fails; it is simply unavailable outside the disk of radius $\|A\|$.

### Common mistake

Assuming that the resolvent inequality holds wherever the resolvent happens to exist, or forgetting the strict condition $|\lambda|>\|a\|$. Also signs in the resolvent identity are easy to reverse; test the formula on a scalar $a$ where $R(\lambda)=1/(\lambda-a)$ immediately gives the correct sign.

## Related concepts

This lesson builds on Spectrum of an element and the Neumann series in Banach algebras. It prepares Spectral radius formula, Holomorphic functional calculus and the resolvent-based spectral theorem.
