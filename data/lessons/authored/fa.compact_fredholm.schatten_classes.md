# Schatten classes

The Schatten classes interpolate between the trace-class operators at p=1 and the bounded operators at p=infinity, with Hilbert-Schmidt operators at p=2. They are noncommutative sequence spaces whose norms are defined from singular values.

## Schatten p-norms and singular values

For $1\le p<\infty$ define the Schatten $p$-class $S_p(H)=\{T\in B(H):\sum_{n=1}^{\infty}s_n(T)^p<\infty\}$ with norm $\|T\|_p=(\sum_{n=1}^{\infty}s_n(T)^p)^{1/p}$. The case $p=1$ is the trace class with the trace norm, $p=2$ is the Hilbert-Schmidt class, and $p=\infty$ is $B(H)$ with the operator norm $\|T\|_\infty=\sup_n s_n(T)$. Each $S_p$ is a two-sided ideal in $B(H)$ for $1\le p<\infty$, and $S_p\subseteq S_q$ whenever $1\le p\le q\le\infty$. For a diagonal operator with singular values $a=4$, $b=9$ and $c=7$ the operator norm is $\max(4,9,7)=9$. For singular values $sp$ and $sq$ with scale $s=7$ and Pythagorean legs $(p,q)=(9,40)$ with hypotenuse 41, the Schatten 2-norm is $\sqrt{(7\cdot9)^2+(7\cdot40)^2}=7\sqrt{81+1600}=7\cdot41=287$. The singular values are the nonnegative square roots of the eigenvalues of $T^*T$.

## Theorem

Schatten classes satisfy a Holder inequality: for $1<p<\infty$ with conjugate exponent $q=p/(p-1)$, any $T\in S_p$ and $S\in S_q$ have trace-class product $TS$ and $|\operatorname{tr}(TS)|\le\|T\|_p\|S\|_q$. Under this pairing the dual of $S_p$ is isometrically $S_q$ for $1<p<\infty$, the dual of $S_1$ is $B(H)$ under the trace pairing, and the dual of the compact operators is $S_1$. For $p=3$ the conjugate exponent is $q=3/2=1.50$; multiplying by $m=8$ gives 12.00.

## Duality and conjugate exponents

### Proof sketch

The Holder inequality follows by writing the trace pairing in the singular value bases and applying the finite-dimensional Holder inequality to the sequences $s_n(T)$ and $s_n(S)$, then passing to the limit. The case $p=q=2$ is the Cauchy-Schwarz inequality for the Hilbert-Schmidt inner product.

## Worked example

On a finite-dimensional space every operator lies in every $S_p$ for $1\le p\le\infty$, and the norms depend on $p$: for the identity on $\mathbb{C}^n$, $\|I\|_\infty=1$ while $\|I\|_p=n^{1/p}$.

## Examples and nesting

On an infinite-dimensional Hilbert space inclusion is strict: the diagonal operator with singular values $1/n$ lies in $S_p$ precisely when $\sum n^{-p}<\infty$, which holds for $p>1$ and fails for $p=1$. Thus it is Hilbert-Schmidt and in every $S_p$ with $p>1$, but not trace class. The operator $\operatorname{diag}(1/\sqrt n)$ is not Hilbert-Schmidt either because $\sum n^{-1}$ diverges, but it is still compact. Positive nonincreasing singular values can be prescribed arbitrarily subject to $s_n\to0$ for compactness, so these diagonal examples realize the entire nesting pattern.

## Counterexample

The operator $T=\operatorname{diag}(1,1)$ on $\mathbb{C}^2$ is self-adjoint with operator norm $\|T\|_\infty=1$, but its Schatten 2-norm is $\sqrt{1^2+1^2}=\sqrt2>1$ and its trace norm is 2. Thus different Schatten norms do not coincide and the operator norm is not equal to the Hilbert-Schmidt or trace norm. On infinite-dimensional $\ell^2$ the identity has $\|I\|_\infty=1$ but $\|I\|_p=\infty$ for every finite $p$, so it belongs to $S_\infty$ but to no finite Schatten class.

### Common mistake

Treating Schatten classes as equal without checking summability, or assuming that $S_\infty$ consists of compact operators. By definition $S_\infty=B(H)$ includes the identity and all bounded operators, while the compact operators form a proper subclass of $S_\infty$.

## Related concepts

This lesson builds on Trace-class operators, Hilbert-Schmidt operators and Holder inequalities for sequences. It prepares noncommutative Lp theory, Schatten norm inequalities and singular value asymptotics.
