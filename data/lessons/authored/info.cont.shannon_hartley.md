# Bandlimited channels and the Shannon-Hartley theorem

The Shannon-Hartley theorem translates the discrete-time AWGN capacity into a continuous waveform bandwidth and power formula. It gives the maximum reliable bit rate of a bandlimited additive Gaussian noise channel with a given signal-to-noise ratio.

## Bandlimited waveform channel and sampling

A continuous-time channel is bandlimited to bandwidth $B$ hertz when its frequency response vanishes outside $[-B,B]$. By the sampling theorem a signal bandlimited to $B$ is determined by $2B$ real samples per second. If the channel adds white Gaussian noise with power spectral density $N_0/2$ over the band, the noise power in the band is $N=N_0 B$ and each of the $2B$ real dimensions per second has noise variance $N/(2B)$. The average signal power constraint $S$ distributes as $S/(2B)$ per real dimension.

## Derivation of the Shannon-Hartley formula

Each real dimension is an AWGN channel with signal power $S/(2B)$ and noise variance $N/(2B)$, so its capacity is
$$\tfrac12\log_2\left(1+\frac{S}{N}\right)\text{ bits per dimension}.$$
Multiplying by $2B$ dimensions per second gives
$$C=B\log_2\left(1+\frac SN\right)\text{ bits per second}.$$
The spectral efficiency is $C/B=\log_2(1+S/N)$ bits per second per hertz. When the noise is white and signal power is fixed, $N=N_0B$ grows with bandwidth, so capacity approaches $S/N_0\log_2 e$ as $B\to\infty$ rather than growing without bound.

## Bandwidth, power and required rate

Solving for bandwidth gives the minimum required bandwidth for a target bit rate $R$ and SNR:
$$B_{\min}=\frac{R}{\log_2(1+S/N)}.$$
Increasing bandwidth at fixed signal power increases capacity less than linearly because bandwidth also admits more noise. Increasing signal power increases $\log_2(1+S/N)$, which grows logarithmically for large SNR. The formula assumes ideal brick-wall bandlimiting, Gaussian noise and arbitrarily powerful coding with long blocks and no delay constraint.

## Worked example

Take a bandlimited channel with bandwidth $B=1000$ Hz and signal-to-noise ratio $S/N=15$. Its capacity is
$$C=1000\log_2(1+15)=1000\cdot 4=4000\text{ bits per second}.$$
The spectral efficiency is $C/B=4$ bits per second per hertz. If the requirement is $R=8000$ bits per second at SNR $S/N=3$, then $\log_2(1+3)=2$ and the required bandwidth is
$$B=\frac{8000}{2}=4000\text{ Hz}.$$
Doubling bandwidth from 1000 Hz to 2000 Hz at fixed signal power and constant noise spectral density changes the ratio $S/N$ because $N=N_0B$ doubles, so capacity does not simply double.

## Counterexample

The formula does not allow arbitrary capacity growth by bandwidth alone. Fix signal power $S$ and noise spectral density $N_0$ so $N=N_0B$. Then as $B\to\infty$ the capacity $B\log_2(1+S/(N_0B))$ tends to $(S/N_0)\log_2 e\approx 1.4427\,S/N_0$, a finite limit. Claiming that infinitely wide bandwidth gives infinite capacity at finite power contradicts the power-bandwidth tradeoff and the Shannon limit on energy per bit.

### Common mistake

A common mistake is to insert decibels directly for $S/N$ or to mix bandwidth in kilohertz with rate in bits per second without unit conversion. Another error is to assume $N$ is fixed when bandwidth changes in a white-noise model; for fixed spectral density the total noise power scales with bandwidth, which is exactly what produces the finite infinite-bandwidth limit.

## Related concepts

This lesson builds on AWGN capacity and Fourier frequency concepts and leads to power-bandwidth tradeoffs and parallel frequency-selective channels.
