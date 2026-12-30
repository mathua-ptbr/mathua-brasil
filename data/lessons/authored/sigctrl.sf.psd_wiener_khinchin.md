# Autocorrelation and Wiener-Khinchin power spectral density

For a wide-sense stationary random process the autocorrelation depends only on time lag and the Wiener-Khinchin theorem identifies its Fourier transform as the power spectral density. The PSD describes how mean-square power is distributed over frequency, and its integral over all frequencies equals the autocorrelation at zero lag. White noise and random-phase sinusoids are standard stationary models with simple spectra.

## Definition

A real process $x(t)$ is wide-sense stationary when its mean is constant and its autocorrelation $R(\tau)=\mathbb{E}[x(t+\tau)x(t)]$ depends only on the lag $\tau$. The Wiener-Khinchin theorem states that the power spectral density is $S(\omega)=\int_{-\infty}^{\infty}R(\tau)e^{-j\omega\tau}\,d\tau$ for an absolutely integrable autocorrelation, with inverse $R(\tau)=\frac{1}{2\pi}\int_{-\infty}^{\infty}S(\omega)e^{j\omega\tau}\,d\omega$. Total mean-square power is $R(0)=\frac{1}{2\pi}\int S(\omega)\,d\omega$. For a random-phase sinusoid $A\cos(\omega_0t+\Theta)$ with $\Theta$ uniform on $[0,2\pi)$, the autocorrelation is $\frac{A^2}{2}\cos(\omega_0\tau)$.

## Exponential autocorrelation and PSD

For $R(\tau)=Ae^{-a|\tau|}$ with $A>0$ and $a>0$, the squared magnitude is even and the Fourier integral gives $S(\omega)=\frac{2Aa}{a^2+\omega^2}$. At zero frequency the PSD equals $2A/a$, while $R(0)=A$ is the total power obtained by integrating the Lorentzian spectrum over all frequencies. Larger decay rate $a$ broadens the spectrum while keeping total power fixed.

## Flat PSD and band-limited power

Ideal white noise has constant two-sided PSD $S(f)=N_0/2$ over all frequencies. Passing it through an ideal bandpass filter covering $[-B,B]$ yields power $P=\int_{-B}^{B}(N_0/2)\,df=N_0B$. The two-sided density halves the total weight, and the symmetric interval length $2B$ cancels that half. Total power over all frequencies would be infinite, so physical white noise is always bandlimited.

## Random-phase sinusoid autocorrelation

A sinusoid with uniformly distributed random phase has zero mean and autocorrelation $R(\tau)=\frac{A^2}{2}\cos(\omega_0\tau)$. Its value at zero lag is $A^2/2$, matching the average power computed over one period. Two independent random-phase sinusoids at distinct frequencies add their autocorrelations, so their total mean-square power is the sum $(A^2+B^2)/2$.

## Derivation

Substitute the autocorrelation definition into the Fourier transform and average over the random phase or expectation. For the exponential, split the integral at zero and evaluate two decaying exponentials to obtain the Lorentzian. For the random sinusoid, write the product in terms of sum and difference angles and average over the uniform phase; the term at twice the carrier frequency averages to zero, leaving $\frac{A^2}{2}\cos(\omega_0\tau)$. Independence of the two sinusoids kills cross terms at distinct frequencies.

## Worked example

For $R(\tau)=6e^{-3|\tau|}$, the zero-frequency PSD is $S(0)=2\times6/3=4.00$. White noise with two-sided PSD $N_0/2$ where $N_0=20$ mV$^2$/Hz passed over $[-50,50]$ Hz has power $N_0B=20\times50=1000$ mV$^2$. Two independent random-phase sinusoids with amplitudes 3 and 4 have total power $(3^2+4^2)/2=12.5$.

## Counterexample

If one forgets the two-sided factor in the exponential autocorrelation transform, one might write $S(\omega)=Aa/(a^2+\omega^2)$ instead of $2Aa/(a^2+\omega^2)$. Integrating that candidate over all frequencies gives half the known total power $R(0)=A$, so it violates the requirement that the PSD integrates to the zero-lag autocorrelation. The missing factor of two comes from integrating both positive and negative lags.

### Common mistake

The main mistakes are mixing one-sided and two-sided PSD conventions, forgetting the factor of two in $2A/a$ and using amplitude rather than amplitude squared over two for a random-phase sinusoid. Another error is assuming every deterministic signal has a conventional PSD; periodic or finite-power signals require impulses or limiting spectra rather than ordinary integrable functions.

## Related concepts

This lesson builds on Continuous-time Fourier transform and duality and Stationary random processes. It prepares Optimal Wiener filtering for noisy signals and Kalman-Bucy filtering, LQG and H-infinity robustness.
