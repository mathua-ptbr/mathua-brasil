# Discrete-time convolution sums

Discrete convolution combines an input sequence with a system impulse response to produce the output sequence. It sums products over all integer shifts and reduces to finite arithmetic when both sequences have finite support. Understanding index ranges and overlap counts prevents off-by-one errors when computing samples by hand.

## Definition

For sequences $x$ and $h$, the discrete convolution is $y[n]=(x*h)[n]=\sum_{k=-\infty}^{\infty}x[k]h[n-k]$ whenever the series converges absolutely. For causal sequences the lower limit is $k=0$ and the upper limit is $k=n$. When $x$ has support $0\le k\le N-1$ and $h$ has support $0\le m\le M-1$, the output has support $0\le n\le N+M-2$ and length $N+M-1$. Convolution is commutative, associative and distributive over addition.

## Finite-length convolution sums

For two-point sequences $x[0],x[1]$ and $h[0],h[1]$, the sample $y[1]$ receives only the pairs with $k+(1-k)=1$, namely $k=0$ and $k=1$. Thus $y[1]=h[0]x[1]+h[1]x[0]$. Terms outside the two-point supports contribute zero, so the sum does not extend beyond those indices even though the formula is written over all integers.

## Convolution with geometric sequences

When $x[n]=Sa^nu[n]$ and $h[n]=b^nu[n]$ with $a\neq b$, the output at index $n$ is a finite geometric sum $y[n]=S\sum_{k=0}^{n}a^kb^{n-k}=S(b^{n+1}-a^{n+1})/(b-a)$. The causal support of both sequences keeps the sum finite for every $n$. Equal ratios require the repeated-root limit $(n+1)a^n$ instead.

## Overlap counting for rectangular sequences

For rectangular sequences $x[n]=A$ on $0\le n\le N-1$ and $h[n]=B$ on $0\le n\le M-1$, the convolution sample $y[n]$ is $AB$ times the number of valid shifts $k$ satisfying both $0\le k\le N-1$ and $0\le n-k\le M-1$. The count is $\max(0,\min(n,N-1)-\max(0,n-(M-1))+1)$. This triangular or trapezoidal overlap shape explains why convolving rectangles produces a piecewise linear ramp and plateau.

## Derivation

Start from the convolution definition and substitute the supports of $x$ and $h$. The condition $0\le k\le N-1$ bounds the lower side and $0\le n-k\le M-1$ bounds the upper side. Intersecting the two integer intervals gives the overlap count. For the geometric pair, factor $b^n$ out of the sum to obtain $\sum_{k=0}^{n}(a/b)^k$ and evaluate the ratio-series formula.

## Worked example

Take $h[0]=3$, $h[1]=-2$, $x[0]=4$ and $x[1]=5$. At $n=1$, $y[1]=h[0]x[1]+h[1]x[0]=3(5)+(-2)(4)=15-8=7$. For $x[n]=2^nu[n]$ and $h[n]=3^nu[n]$, at $n=2$ the sum is $3^2+2\times3+2^2=9+6+4=19$, matching $(3^3-2^3)/(3-2)=19$. For rectangular sequences $x[n]=2$ on $0\le n\le3$ and $h[n]=3$ on $0\le n\le2$, at $n=3$ the valid shifts are $k=1,2,3$, three terms, so $y[3]=2\times3\times3=18$.

## Counterexample

Convolution is not pointwise multiplication. With $x=[1,1]$ and $h=[1,1]$, pointwise multiplication gives $[1,1]$, while convolution gives $y[0]=1$, $y[1]=1\times1+1\times1=2$ and $y[2]=1$, so the sequence is $[1,2,1]$. Using the pointwise product would miss the overlap term at index one entirely.

### Common mistake

The usual error is to forget which sequence is reversed and shifted, or to omit the boundary terms where only one sequence overlaps. When $n$ is small, negative indices in $h[n-k]$ fall outside the support and contribute zero. Writing the admissible interval for $k$ before summing avoids both errors.

## Related concepts

This lesson builds on Linearity, time invariance and memory. It prepares Continuous-time convolution integrals, Linear constant-coefficient difference equations and Discrete Fourier transform and circular convolution.
