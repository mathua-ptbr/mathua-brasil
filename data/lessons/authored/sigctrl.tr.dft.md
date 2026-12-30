# Discrete Fourier transform and circular convolution

The discrete Fourier transform samples the DTFT of a finite sequence at equally spaced frequencies and is the computational core of spectral analysis. It is a linear bijection on length-$N$ sequences, so frequency-domain multiplication corresponds to circular convolution rather than ordinary linear convolution. Understanding wraparound and zero padding is essential for correct filter implementations.

## Definition

The $N$-point discrete Fourier transform of a length-$N$ sequence $x[0],\dots,x[N-1]$ is $X[k]=\sum_{n=0}^{N-1}x[n]e^{-j2\pi kn/N}$ for $k=0,\dots,N-1$. The inverse is $x[n]=\frac{1}{N}\sum_{k=0}^{N-1}X[k]e^{j2\pi kn/N}$. The length-$N$ circular convolution of $x$ and $h$ is $y[n]=\sum_{m=0}^{N-1}x[m]h[(n-m)\bmod N]$, and its DFT is the product $X[k]H[k]$. Linear convolution of lengths $N_1$ and $N_2$ matches length-$N$ circular convolution when $N\ge N_1+N_2-1$ with zero padding.

## DC bin and sum of samples

At $k=0$ every twiddle factor $e^{-j2\pi 0 n/N}$ equals one, so $X[0]=\sum_{n=0}^{N-1}x[n]$ is the sum of all samples. For an affine sequence $x[n]=A+Bn$ on $0\le n\le N-1$, this sum is $NA+B\,N(N-1)/2$. The zero-frequency bin therefore measures the average or DC component multiplied by the record length.

## Two-tap transforms and bin magnitude

For a four-point sequence with only $x[0]=A$ and $x[1]=B$ nonzero, the bin $k=1$ is $X[1]=A+Be^{-j2\pi/4}=A-jB$. Its magnitude is $\sqrt{A^2+B^2}$. More generally, each bin probes a complex projection of the samples onto a pair of orthogonal sinusoidal basis vectors; the root of unity phases depend on both $k$ and $N$.

## Circular convolution and wraparound

Circular convolution folds indices modulo $N$. For two length-two sequences $x=[a,b]$ and $h=[c,d]$ with $N=2$, the first output is $y[0]=x[0]h[0]+x[1]h[1]=ac+bd$ because the index $-1$ wraps to 1. Linear convolution would begin with $ac$ only and place $bd$ at index two. Zero padding to length three separates the wrapped term and recovers linear convolution.

## Derivation

The DFT basis vectors satisfy the orthogonality relation $\sum_{n=0}^{N-1}e^{j2\pi (k-m)n/N}=N$ when $k\equiv m\pmod N$ and zero otherwise. Substituting the forward transform into the inverse sum and using orthogonality returns $x[n]$. For circular convolution, write the DFT of $y[n]=\sum_m x[m]h[(n-m)\bmod N]$ and interchange sums; the change of index produces the product $X[k]H[k]$. Wraparound occurs because the index arithmetic is modulo $N$.

## Worked example

For an $N=5$ sequence $x[n]=3+2n$ on $0\le n\le4$, the DC bin is $X[0]=5\times3+2\times(5\times4/2)=15+20=35$. For a four-point sequence $x[0]=3$, $x[1]=4$ and the rest zero, $|X[1]|=|3-j4|=\sqrt{25}=5.00$. For length-two sequences $x=[2,1]$ and $h=[3,-4]$ convolved circularly at $N=2$, $y[0]=2\times3+1\times(-4)=2$.

## Counterexample

The length-two linear convolution of $x=[2,1]$ and $h=[3,-4]$ is $y_{\mathrm{lin}}=[6,-5,-4]$. Its length-two circular convolution is $y_{\mathrm{circ}}=[2,-5]$, because the last term $-4$ wraps onto index zero. Using a two-point DFT product to compute the linear output would therefore return 6 only for the first sample if wraparound is ignored; the actual circular first sample is 2.

### Common mistake

The standard errors are forgetting the $1/N$ normalization in the inverse transform, confusing circular convolution with linear convolution and applying an $N$-point DFT product when $N$ is smaller than $N_1+N_2-1$. Another trap is evaluating a bin with the wrong sign of the exponent or omitting the factor of $N$ in the Parseval identity.

## Related concepts

This lesson builds on Discrete-time Fourier transform and spectral periodicity and Matrix multiplication. It prepares Cooley-Tukey fast Fourier transform complexity, Parseval and Plancherel energy conservation and Finite windowing and spectral leakage.
