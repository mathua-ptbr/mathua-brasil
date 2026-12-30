# Additive white Gaussian noise channel

The additive white Gaussian noise channel is the canonical continuous-input channel of information theory. Its capacity is given by a logarithm of signal-to-noise ratio and is achieved by Gaussian inputs under an average power constraint.

## AWGN channel model and capacity

A real discrete-time additive white Gaussian noise channel satisfies $Y_i=X_i+Z_i$ where the noise sequence $Z_i$ is independent and identically distributed $N(0,N)$ and independent of the inputs. The input is subject to an average power constraint $\frac1n\sum_{i=1}^n X_i^2\le P$ with probability tending to one. The capacity in bits per real channel use is
$$C=\tfrac12\log_2\left(1+\frac PN\right).$$
For complex baseband channels with $N_0$ noise per complex dimension and power $P$ the corresponding formula is $\log_2(1+P/N_0)$ bits per complex use because each complex use has two real dimensions.

## Signal-to-noise ratio and spectral efficiency

Write $\mathrm{SNR}=P/N$ for the linear signal-to-noise ratio. The capacity increases monotonically with SNR and with the available power, and it is concave in $\mathrm{SNR}$. In decibels the ratio is $\mathrm{SNR}_{\mathrm{dB}}=10\log_{10}(P/N)$, so a 10 dB increase multiplies linear SNR by ten. To achieve a target spectral efficiency $R$ bits per real use with vanishing error, the minimum required linear SNR is
$$\frac PN=2^{2R}-1.$$
This inversion follows directly by solving $R=\tfrac12\log_2(1+P/N)$ for $P/N$.

## Required SNR and operating points

AWGN capacity is achieved by choosing $X\sim N(0,P)$ independent over uses. The converse uses the entropy power inequality or the maximum-entropy inequality for Gaussian variables: $I(X;Y)=h(Y)-h(Y\mid X)=h(Y)-h(Z)\le \tfrac12\log_2(2\pi e(P+N))-\tfrac12\log_2(2\pi eN)=\tfrac12\log_2(1+P/N)$. Under a peak power or discrete constellation constraint the Gaussian formula is an upper bound and the achievable rate is lower.

## Derivation

For $Y=X+Z$ with $Z\sim N(0,N)$ independent of $X$ and $\mathbb E[X^2]\le P$, write $I(X;Y)=h(Y)-h(Y\mid X)=h(Y)-h(Z)$. The Gaussian maximum-entropy bound gives $h(Y)\le\tfrac12\log_2(2\pi e(P+N))$ and $h(Z)=\tfrac12\log_2(2\pi e N)$, so
$$I(X;Y)\le\tfrac12\log_2(1+P/N).$$
Choosing $X\sim N(0,P)$ makes $Y\sim N(0,P+N)$ and attains equality. Solving $R=\tfrac12\log_2(1+P/N)$ for $P/N$ gives $P/N=2^{2R}-1$.

## Worked example

A real AWGN channel has signal power $P=9$ and noise variance $N=1$. Its capacity is
$$C=\tfrac12\log_2(1+9)=\tfrac12\log_2 10=1.660964\text{ bits per channel use}.$$
For a signal-to-noise ratio of 10 dB the linear ratio is $10^{10/10}=10$, so capacity is
$$\tfrac12\log_2(1+10)=\tfrac12\log_2 11=1.729716\text{ bits per use}.$$
To run at spectral efficiency $R=1.5$ bits per real use the minimum linear SNR is $2^{3}-1=7$, which is $10\log_{10}7\approx 8.451$ dB. Doubling the spectral efficiency to 2 bits per use requires $2^{4}-1=15$, more than twice the linear SNR, illustrating the exponential cost of rate.

## Counterexample

Gaussian inputs are optimal only under an average power constraint. Suppose the transmitter is restricted to binary antipodal signalling with $X\in\{-\sqrt P,+\sqrt P\}$. The input entropy is at most 1 bit per use, while the Gaussian capacity formula at SNR $P/N=15$ would give $\tfrac12\log_2 16=2$ bits per use. No binary input scheme can achieve two bits per use regardless of block length, so the Gaussian formula is an upper bound rather than an achievable rate for that constrained alphabet.

### Common mistake

A common mistake is to omit the factor $1/2$ for a real baseband channel and write $\log_2(1+P/N)$, which counts complex dimensions. Another error is to treat decibels as linear and compute capacity from $P_{dB}/N_{dB}$ directly instead of converting $10^{\mathrm{SNR}_{dB}/10}$. The formula requires linear power ratio and consistent real or complex dimension counting.

## Related concepts

This lesson builds on differential entropy and Gaussian maximum entropy and leads to Shannon-Hartley, power-bandwidth tradeoffs and parallel Gaussian channels.
