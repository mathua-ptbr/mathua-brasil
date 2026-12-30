# Lossy compression and the rate-distortion function

Lossy compression allows a controlled amount of distortion in exchange for a lower rate. The rate-distortion function gives the minimum mutual information needed to represent a source at distortion no larger than a prescribed level.

## Rate-distortion function definition

Let $X$ be a source with distribution $p(x)$ on a finite or continuous alphabet and let $d(x,\hat x)\ge0$ be a per-symbol distortion measure. For $D\ge0$ the rate-distortion function in bits per source symbol is
$$R(D)=\min_{p(\hat x\mid x):\ \mathbb E[d(X,\hat X)]\le D} I(X;\hat X),$$
where the joint law must have marginal $p(x)$ and the expectation is over $p(x)p(\hat x\mid x)$. The function is nonincreasing and convex in $D$, satisfies $R(D)=0$ for $D\ge D_{\max}=\min_{\hat x}\mathbb E[d(X,\hat x)]$ and is the infimum of rates for which block codes exist with average distortion at most $D$.

## Binary source under Hamming distortion

For a Bernoulli$(p)$ source with Hamming distortion $d(x,\hat x)=\mathbf 1\{x\ne\hat x\}$ the rate-distortion function is
$$R(D)=h_2(p)-h_2(D),\qquad 0\le D\le\min(p,1-p),$$
and $R(D)=0$ for $D\ge\min(p,1-p)$. For a fair binary source $p=1/2$ this simplifies to $R(D)=1-h_2(D)$ for $0\le D\le 1/2$. Achievability uses random covering of typical sequences by $2^{nR}$ reproduction codewords whose Hamming balls of radius $D$ cover the typical set. The converse applies Fano's inequality to the reconstruction.

## Gaussian source under squared-error distortion

For a Gaussian source with variance $\sigma^2$ and squared-error distortion $d(x,\hat x)=(x-\hat x)^2$ the rate-distortion function is
$$R(D)=\frac12\log_2\frac{\sigma^2}{D},\qquad 0<D\le\sigma^2,$$
and $R(D)=0$ for $D\ge\sigma^2$. Inverting gives the minimum distortion at rate $R$:
$$D(R)=\sigma^2\,2^{-2R}.$$
The achiever is a test channel $\hat X=X+Z$ with Gaussian backward noise, and the converse follows from the maximum-entropy bound $h(X-\hat X)\le\tfrac12\log_2(2\pi e D)$ together with the data-processing and conditional entropy identities.

## Derivation

For a Bernoulli$(p)$ source under Hamming distortion, a binary symmetric test channel with crossover $D$ gives $I(X;\hat X)=H(X)-H(X\mid\hat X)=h_2(p)-h_2(D)$ for $0\le D\le\min(p,1-p)$, and Fano's inequality on the reconstruction supplies the matching converse. For a Gaussian source with variance $\sigma^2$ and squared error, the backward Gaussian test channel $X=\hat X+Z$ with $Z\sim N(0,D)$ gives
$$I(X;\hat X)=h(X)-h(Z)=\tfrac12\log_2\frac{\sigma^2}{D},$$
while $h(X-\hat X)\le\tfrac12\log_2(2\pi e D)$ bounds the converse from below.

## Worked example

Take a Bernoulli source with $p=1/4$ and Hamming distortion $D=1/8$. Since $1/8\le\min(1/4,3/4)$, the rate-distortion formula applies:
$$R(1/8)=h_2(1/4)-h_2(1/8)=0.811278-0.543564=0.267714\text{ bits per symbol}.$$
For a Gaussian source with variance $\sigma^2=16$ and squared-error distortion $D=1$ the rate is
$$R(1)=\tfrac12\log_2\frac{16}{1}=\tfrac12\cdot 4=2\text{ bits per symbol}.$$
Running the Gaussian formula backward at rate $R=2$ gives distortion $D=16\cdot 2^{-4}=1$, consistent with the forward value.

## Counterexample

The binary formula must be clamped at zero beyond $D_{\max}$. For a Bernoulli source with $p=0.1$, the expression $h_2(0.1)-h_2(0.5)=0.469 -1=-0.531$ bits is negative when $D=1/2$. The true value is $R(1/2)=0$ because the distortion threshold is $D_{\max}=\min(p,1-p)=0.1$, and any distortion above 0.1 can be achieved with a constant reconstruction at rate zero. Negative rates are impossible by the definition as a mutual information.

### Common mistake

A common mistake is to evaluate the binary rate-distortion formula outside its domain $0\le D\le\min(p,1-p)$, or to use the Gaussian squared-error formula with Hamming distortion. Another error is to confuse the distortion variable $D$ with a distortion-rate slope or to forget that $R(D)$ is convex decreasing with a vertical tangent at $D=0$ for the binary fair source.

## Related concepts

This lesson builds on source coding and mutual information and leads to binary and Gaussian rate-distortion curves, quantization and joint source-channel coding.
