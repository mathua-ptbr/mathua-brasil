# Holomorphic functional calculus

Holomorphic functional calculus extends polynomials and power series to holomorphic functions of a Banach-algebra element. It builds $f(a)$ from the resolvent by a Cauchy integral and respects the spectrum, products and sums.

## Holomorphic functional calculus via the resolvent

Let $\mathbb{A}$ be a unital complex Banach algebra and let $a\in\mathbb{A}$ with nonempty compact spectrum $\sigma(a)$. Let $U\subseteq\mathbb{C}$ be an open set containing $\sigma(a)$ and let $f:U\to\mathbb{C}$ be holomorphic. Choose finitely many bounded regions with positively oriented smooth boundaries $\Gamma_1,\dots,\Gamma_m$ contained in $U\setminus\sigma(a)$ such that their interiors cover $\sigma(a)$.

## Theorem

Define $f(a)=\frac{1}{2\pi i}\sum_j\int_{\Gamma_j}f(z)(z1-a)^{-1}\,dz$. The integral is a Riemann integral of a continuous Banach-algebra-valued function on a compact contour and converges in norm.

### Proof sketch

**Proof of well-definedness:** the resolvent identity and Cauchy's theorem show that deforming the contours inside $U\setminus\sigma(a)$ does not change the integral. The map $f\mapsto f(a)$ is an algebra homomorphism, agrees with polynomial calculus on polynomials and sends the constant 1 to 1. The spectral mapping theorem follows: $\sigma(f(a))=f(\sigma(a))$.

## Worked example

For example on a diagonal operator with eigenvalues $a$ and $b$ the function $f(z)=z^2$ gives $f(A)$ with eigenvalues $a^2$ and $b^2$, so $\operatorname{tr}(A^2)=a^2+b^2$. With $a=-2$ and $b=-4$ the trace is $4+16=20$.

## Jordan blocks and derivatives

If $J=\begin{pmatrix}\lambda&1\\0&\lambda\end{pmatrix}=\lambda I+N$ with $N^2=0$ and $f$ is holomorphic on a neighborhood of $\lambda$, then $f(J)=f(\lambda)I+f'(\lambda)N$, so the $(1,2)$ entry of $f(J)$ is $f'(\lambda)$. **Proof sketch:** the Taylor series of $f$ at $\lambda$ converges uniformly on a small circle around $\lambda$ and $N$ is nilpotent. Therefore $f(\lambda I+N)=\sum_{n\ge0}\frac{f^{(n)}(\lambda)}{n!}N^n=f(\lambda)I+f'(\lambda)N$ because $N^2=0$. For $f(z)=z^k$ with $k\ge2$ this gives the $(1,2)$ entry $k\lambda^{k-1}$. With $\lambda=-3$ and $k=3$ the entry is $3(-3)^2=27$; with $\lambda=-2$ and $k=5$ it is $5(-2)^4=80$. For a Jordan block of size $m$ one keeps derivatives up to order $m-1$; truncating at the first derivative would be wrong for a larger block. Holomorphy near $\lambda$ is required so that the derivatives exist and the Taylor series converges on a neighborhood of $\lambda$.

## Rational functions and resolvent evaluation

A rational function with denominator nonzero on the spectrum is the basic holomorphic functional calculus example. If $f(z)=1/(z-c)$ with $c\notin\sigma(a)$, then $f(a)=(a-c1)^{-1}$, which is the negative of the resolvent at $c$. For a scalar or diagonal eigenvalue $\lambda=a$ with $c=a-d$ and $d\ne0$, the value is $f(a)=1/d$. With $\lambda=-12$ and $d=100$ the value is $1/100=0.01$; more generally the value depends only on the gap $d=a-c$. This matches the Cauchy integral formula: a contour enclosing $\lambda$ but not $c$ gives residue 1 and value $1/(\lambda-c)$. The same principle computes inverse powers: if $a$ is invertible, $f(z)=1/z$ is holomorphic on a neighborhood of $\sigma(a)$ and $f(a)=a^{-1}$. The formula is valid for every holomorphic $f$ on a neighborhood of the spectrum, not only for polynomials.

## Counterexample

Let $f(z)=1/z$. On the spectrum $\sigma(a)=\{0\}$ the function $f$ has a pole at 0 and is not holomorphic on any open neighborhood of the spectrum. Taking $a=0$ or the nilpotent $J=\begin{pmatrix}0&1\\0&0\end{pmatrix}$, there is no element $f(a)$ obtained from the Cauchy integral because the resolvent $(z1-a)^{-1}$ has a pole inside every contour enclosing 0. This shows why the hypothesis that $f$ is holomorphic on an open neighborhood of $\sigma(a)$ cannot be weakened to defining $f$ on the spectrum alone.

### Common mistake

Applying a function entrywise to a non-diagonal Jordan block and forgetting the derivative term, or defining $f(a)$ for a function that is continuous but not holomorphic near the spectrum. On a Jordan block the off-diagonal entry is $f'(\lambda)$, not $f(\lambda)$ or zero; continuity alone does not give a holomorphic functional calculus.

## Related concepts

This lesson builds on Spectrum of an element, Resolvent set and resolvent and complex analytic function theory. It prepares the spectral theorem for normal operators and Stone's theorem.
