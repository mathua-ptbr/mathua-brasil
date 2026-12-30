# Sobolev spaces on domains

Sobolev spaces $W^{k,p}(\Omega)$ consist of $L^p$ functions whose weak derivatives up to order $k$ also lie in $L^p$. They are Banach spaces, generalize both smooth functions and finite-energy functions and provide the natural setting for weak solutions of partial differential equations.

## Definition and the Sobolev norm

Let $\Omega\subseteq\mathbb{R}^n$ be open, let $1\le p\le\infty$ and let $k\ge0$ be an integer. The Sobolev space $W^{k,p}(\Omega)$ consists of functions $u\in L^p(\Omega)$ such that for every multi-index $\alpha$ with $|\alpha|\le k$ there exists a weak derivative $D^\alpha u\in L^p(\Omega)$ satisfying $\int_\Omega u\,D^\alpha\varphi=(-1)^{|\alpha|}\int_\Omega D^\alpha u\,\varphi$ for every $\varphi\in C_c^\infty(\Omega)$. The norm is $\|u\|_{W^{k,p}}=\big(\sum_{|\alpha|\le k}\|D^\alpha u\|_p^p\big)^{1/p}$ for finite $p$, with the usual supremum modification for $p=\infty$. The space is complete, hence a Banach space, because a Cauchy sequence in the norm is Cauchy in $L^p$ together with all its weak derivatives and the limits satisfy the integration-by-parts identities. For $k=1$ and $p=2$ on $(0,1)$, the squared $H^1$ norm of $u(x)=ax+b$ is $\|u\|_2^2+\|u'\|_2^2=a^2/3+ab+b^2+a^2$. Multiplying by 3 gives $4a^2+3ab+3b^2$; with $a=-4$ and $b=6$ this is $64-72+108=100$.

## Weak derivatives and integration by parts

The weak derivative is unique almost everywhere and agrees with the classical derivative when $u$ is sufficiently smooth.

## Theorem

If $u(x)=c|x|$ on $(-a,a)$, then $u'=c\operatorname{sgn}(x)$ weakly, and for the test integral $\int_{-a}^a u'(x)x\,dx=c\int_{-a}^a|x|\,dx=c a^2$. With $c=15$ and $a=7$ this is $15\cdot49=735$.

### Proof sketch

**Proof of the weak derivative:** for a test function $\varphi\in C_c^\infty(-a,a)$, splitting at zero and integrating by parts gives $\int_0^a c x\varphi'(x)\,dx=-c\int_0^a\varphi(x)\,dx$ and $\int_{-a}^0 c(-x)\varphi'(x)\,dx=c\int_{-a}^0\varphi(x)\,dx$. Adding gives $-\int_{-a}^a c\operatorname{sgn}(x)\varphi(x)\,dx$, which is the weak derivative identity. Functions in $W^{1,p}$ on an interval are absolutely continuous after modification on a null set, so they cannot have jump discontinuities; in higher dimensions functions in $W^{1,p}$ need not be continuous when $p\le n$.

## Multi-index counts and structure of the Sobolev norm

The Sobolev norm of order $k$ contains one term for each multi-index $\alpha=(\alpha_1,\dots,\alpha_n)$ with $|\alpha|\le k$. The number of such multi-indices is the stars-and-bars count $\binom{n+k}{k}$: writing $|\alpha|+\alpha_{n+1}=k$ with a nonnegative slack variable $\alpha_{n+1}$ gives $\binom{n+k}{k}$ solutions.

## Worked example

For $n=6$ and $k=8$ this is $\binom{14}{8}=3003$. In the Hilbert case $H^k(\Omega)=W^{k,2}(\Omega)$ the norm comes from the inner product $\langle u,v\rangle_{H^k}=\sum_{|\alpha|\le k}\int_\Omega D^\alpha u\,\overline{D^\alpha v}$, and Fourier transform gives the equivalent weight representation $\|u\|_{H^k}^2=\int(1+|\xi|^2)^k|\widehat u(\xi)|^2\,d\xi$ on $\mathbb{R}^n$. The count $\binom{n+k}{k}$ grows polynomially in $n$ and $k$ and gives the number of jet components needed to state the Sobolev norm.

## Counterexample

The sign function $\operatorname{sgn}(x)$ on $(-1,1)$ lies in $L^p$ for every $p<\infty$, but it does not belong to $W^{1,p}(-1,1)$. Its distributional derivative is $2\delta_0$, which is not a function in $L^p$; equivalently, integrating by parts across the jump produces a boundary term that cannot be represented by an $L^p$ function. Thus membership in $L^p$ does not imply weak differentiability with an $L^p$ weak derivative, and weak derivatives cannot be defined merely as almost-everywhere classical derivatives.

### Common mistake

Thinking that every $L^p$ function has a weak derivative, or assuming a function with a jump discontinuity belongs to $W^{1,p}$. Also forgetting to check all derivatives up to order $k$; a function may have one weak derivative in $L^p$ and fail to have all mixed partial derivatives required for a higher-order Sobolev space.

## Related concepts

This lesson builds on Distributional derivatives, Lebesgue integration and multi-index calculus. It prepares Sobolev embedding theorem, Rellich-Kondrachov theorem and Lax-Milgram theorem.
