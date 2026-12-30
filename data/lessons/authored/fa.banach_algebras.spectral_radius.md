# Spectral radius formula

The spectral radius is the largest modulus of a point in the spectrum. Gelfand's formula identifies it as the asymptotic growth rate of powers, a result that lets one compute spectra from norms and explains why nilpotent or off-diagonal terms do not affect long-term growth.

## Spectral radius definition and Gelfand formula

Let $\mathbb{A}$ be a unital complex Banach algebra and $a\in\mathbb{A}$. The **spectral radius** is $\rho(a)=\sup\{|\lambda|:\lambda\in\sigma(a)\}$.

## Theorem

The spectral radius formula, also called the Gelfand formula or Beurling-Gelfand formula, states that $\rho(a)=\lim_{n\to\infty}\|a^n\|^{1/n}=\inf_{n\ge1}\|a^n\|^{1/n}$.

### Proof sketch

**Proof sketch:** submultiplicativity gives $\|a^{m+n}\|\le\|a^m\|\|a^n\|$, so Fekete's lemma shows the limit of $\|a^n\|^{1/n}$ exists and equals the infimum. On the other hand, for $|\lambda|>\rho(a)$ the resolvent series $(\lambda1-a)^{-1}=\sum_{n\ge0}a^n/\lambda^{n+1}$ converges and its radius of convergence is exactly $\rho(a)$ by the Cauchy-Hadamard formula applied to the Banach-space-valued analytic function, forcing $\limsup\|a^n\|^{1/n}\le\rho(a)$. Together with $\rho(a)\le\|a\|$ and the spectral radius of $a^n$ being $\rho(a)^n$ one obtains equality. The theorem uses the complex field; for real algebras one complexifies.

## Spectral radius of powers and norm limits

The formula is multiplicative for powers: $\rho(a^k)=\rho(a)^k$ for every positive integer $k$. One proof uses the spectral mapping theorem $\sigma(a^k)=\{\lambda^k:\lambda\in\sigma(a)\}$, which gives $\sup|\lambda|^k=(\sup|\lambda|)^k$. Another proof applies Gelfand's formula along the subsequence $kn$: $\rho(a)^k=\lim_n(\|(a^k)^n\|^{1/(kn)})^k$.

## Worked example

If an operator satisfies $\|A^n\|=p$ with $n$ positive, then $p^{1/n}$ is a directly computable candidate for $\rho(A)$; with $n=5$ and $p=32$ the fifth root is 2. Likewise if $\rho(A)=9$, then $\rho(A^4)=9^4=6561$. The formula is an asymptotic statement: the sequence $\|a^n\|^{1/n}$ may oscillate before converging, so one must take the limit or infimum rather than just the first term.

## Triangular matrices and off-diagonal independence

For an upper triangular matrix $T=\begin{pmatrix}a&b\\0&d\end{pmatrix}$ the characteristic polynomial is $(\lambda-a)(\lambda-d)$, so $\sigma(T)=\{a,d\}$ and $\rho(T)=\max(|a|,|d|)$. The off-diagonal entry $b$ has no effect on the spectrum or spectral radius. For $a=-12$, $d=5$ and $b=20$ the spectral radius is $\max(12,5)=12$. This independence is a special case of the fact that adding a commuting nilpotent or triangular perturbation changes Jordan structure but not diagonal eigenvalues. It also shows why $\|T\|$ can exceed $\rho(T)$ substantially when $b$ is large while the eigenvalues stay fixed. For normal operators and for self-adjoint operators the spectral radius equals the norm, but for general matrices the inequality $\rho(T)\le\|T\|$ can be strict.

## Counterexample

Let $N=\begin{pmatrix}0&1\\0&0\end{pmatrix}$ with the operator norm induced by the Euclidean norm. Then $\|N\|=1$, while $N^2=0$ and $N^m=0$ for all $m\ge2$. Hence $\|N^m\|^{1/m}=0$ for $m\ge2$ and $\rho(N)=0<1=\|N\|$. This refutes the claim that the spectral radius always equals the operator norm, and it shows that off-diagonal entries can make the norm large without creating nonzero eigenvalues.

### Common mistake

Confusing the spectral radius with the norm, or computing $\lim\|a^n\|^{1/n}$ using only $n=1$. The norm is only an upper bound for the spectral radius, with equality for normal operators. Also remember that the $k$-th power of a spectrum is the set of $k$-th powers, not the $k$-th root set when solving for spectrum of a power.

## Related concepts

This lesson builds on Spectrum of an element and Resolvent set and resolvent. It prepares Holomorphic functional calculus, C-star algebras and the spectral theorem for normal operators.
