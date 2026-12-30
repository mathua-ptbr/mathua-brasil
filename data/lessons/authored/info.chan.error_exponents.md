# Random-coding error exponents and reliability function

Capacity tells whether error probability can vanish at a given rate, while error exponents tell how fast it vanishes with block length. Random coding gives explicit exponential bounds through the Bhattacharyya parameter, the cutoff rate and Gallager's error exponent.

## Random-coding error exponent

For a discrete memoryless channel with input law $p_X$ Gallager's function is
$$E_0(\rho,p_X)=-\log_2\sum_{y\in\mathcal Y}\left(\sum_{x\in\mathcal X}p_X(x)W(y\mid x)^{1/(1+\rho)}\right)^{1+\rho}$$
for $0\le\rho\le 1$. The random-coding exponent is $E_r(R)=\max_{0\le\rho\le1}[E_0(\rho,p_X)-\rho R]$ maximized over input laws. A random codebook of $2^{nR}$ codewords has average error probability at most $2^{-nE_r(R)}$ when the exponent is positive, so $E_r(R)>0$ for every $R<C$. The reliability function $E(R)$ is the largest achievable error exponent for rate $R$ and satisfies $E(R)\ge E_r(R)$.

## Bhattacharyya parameter and cutoff rate

For a binary symmetric channel with crossover $e$ the Bhattacharyya parameter is
$$Z=2\sqrt{e(1-e)}.$$
The pairwise Bhattacharyya bound gives $P_e\le (M-1)Z^n$ for $M$ codewords under maximum-likelihood decoding. The cutoff rate is
$$R_0=1-\log_2(1+Z)=1-\log_2\bigl(1+2\sqrt{e(1-e)}\bigr).$$
At $\rho=1$ the Gallager function equals $R_0$ and the random-coding exponent satisfies $E_r(R)\ge R_0-R$ for $R\le R_0$. The cutoff rate is a lower bound on capacity and equals $1-h_2(e)$ only in the noiseless limit $e\to0$.

## Union bound and reliability function

The union bound on pairwise errors gives the negative base-two logarithm of the error prefactor $M Z^n$ as
$$-\log_2(M Z^n)=-\log_2 M-n\log_2 Z=n\left(-\log_2 Z-R\right).$$
This exponent is positive when $R<-\log_2 Z$. The more refined cutoff threshold $R_0=1-\log_2(1+Z)$ is below $-\log_2 Z$ and marks where the elementary cutoff bound loses positivity. Reliable communication at rate $R<C$ has positive error exponent even when the simple pairwise union bound is not tight, and the reliability function $E(R)$ is positive on the whole interval $[0,C)$.

## Derivation

For a binary symmetric channel with crossover $e$, the Bhattacharyya coefficient between two codewords is $Z=\sum_y\sqrt{W(y\mid 0)W(y\mid 1)}=2\sqrt{e(1-e)}$. For $M$ equiprobable codewords and maximum-likelihood decoding, the pairwise union bound gives $P_e\le (M-1)Z^n$. Writing $M=2^{nR}$ gives the exponent $-\log_2((M-1)Z^n)\approx n(-\log_2 Z-R)$, positive when $R<-\log_2 Z$. At $\rho=1$ Gallager's $E_0$ gives the sharper cutoff rate $R_0=1-\log_2(1+Z)$.

## Worked example

Take a BSC with crossover $e=1/8$. Then $h_2(1/8)=0.543564$ bits and capacity is $C=1-0.543564=0.456436$ bits per use. The Bhattacharyya parameter is
$$Z=2\sqrt{(1/8)(7/8)}=\tfrac{\sqrt7}{4}=0.661438.$$
The cutoff rate is $R_0=1-\log_2(1+0.661438)=1-0.732432=0.267568$ bits per use, which is strictly below capacity. For $M=2$ and $n=10$ the union-bound exponent is
$$-\log_2(2 Z^{10})=-1-10\log_2(0.661438)=-1+10(0.596323)=4.963225\text{ bits},$$
so the Bhattacharyya bound predicts error probability at most $2^{-4.963225}\approx 0.0321$.

## Counterexample

Bhattacharyya union bounds become useless when their exponent is negative. For the same BSC with $e=1/8$ and a code of rate $R=0.4$ bits per use at block length $n=20$, the code has $M=2^8=256$ codewords. The bound gives $M-1$ times $Z^{20}$, whose base-two exponent is $-8-20\log_2 Z=-8+11.926=3.926$ and is still positive here, but at $n=10$ with $M=256$ the exponent is $-8+5.963=-2.037$, so the bound exceeds one and gives no useful guarantee even though $R=0.4<C$ is achievable with a better exponent analysis.

### Common mistake

A common mistake is to identify the Bhattacharyya parameter $Z$ with capacity or with an error probability; it is a pairwise overlap parameter between two output distributions. Another error is to claim the cutoff rate equals capacity or that the elementary union-bound exponent is the optimal reliability exponent. Capacity, cutoff rate and the true reliability function are distinct quantities.

## Related concepts

This lesson builds on coding achievability and jointly typical sets and connects to channel capacity and error-probability analysis.
