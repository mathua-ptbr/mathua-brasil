# Parseval and Plancherel energy conservation

Parseval and Plancherel identities state that orthogonal transforms preserve energy, so total signal energy can be computed in either the time or frequency domain. The normalization factor depends on the transform convention. Checking that factor catches factor-of-$N$ and factor-of-$2\pi$ errors in spectral calculations.

## Definition

For a length-$N$ sequence with DFT $X[k]$, Parseval's relation is $\sum_{n=0}^{N-1}|x[n]|^2=\frac{1}{N}\sum_{k=0}^{N-1}|X[k]|^2$. For a continuous-time signal with transform $X(\omega)$ using angular frequency, Plancherel's theorem is $\int_{-\infty}^{\infty}|x(t)|^2\,dt=\frac{1}{2\pi}\int_{-\infty}^{\infty}|X(\omega)|^2\,d\omega$. For a periodic discrete-time signal with frequency components at distinct harmonic frequencies, total average power equals the sum of mean-square powers of each orthogonal component.

## DFT energy identity

If an $N$-point DFT has magnitude $A$ in exactly $M$ bins and zero in all others, then the frequency-domain energy numerator is $MA^2$. Dividing by $N$ gives the time-domain energy $MA^2/N$. The $1/N$ factor arises because the DFT basis vectors each have squared norm $N$. Doubling the number of active bins doubles the time-domain energy if bin magnitude is held fixed.

## Plancherel for continuous-time signals

For a two-sided exponential $x(t)=Ae^{-a|t|}$ with $a>0$, the squared magnitude is $A^2e^{-2a|t|}$ and direct time integration gives energy $2\int_0^{\infty}A^2e^{-2at}\,dt=A^2/a$. Plancherel's theorem gives the same number after integrating $|X(\omega)|^2=4A^2a^2/(a^2+\omega^2)^2$ with the $1/(2\pi)$ factor. The equality requires square integrability so both integrals converge.

## Power of orthogonal sinusoids

For a periodic sequence $x[n]=A\cos(\Omega n)+B\sin(\Omega n)$ with $0<\Omega<\pi$, the cosine and sine are orthogonal over a period and each has mean square $1/2$. The average power is therefore $(A^2+B^2)/2$. This is the periodic-signal form of Parseval: power equals the sum of squared amplitudes of the Fourier series components divided by two for real sinusoids.

## Derivation

Expand $\sum_n|x[n]|^2$ using the inverse DFT $x[n]=\frac{1}{N}\sum_k X[k]e^{j2\pi kn/N}$. The double sum contains $\frac{1}{N^2}\sum_{n}e^{j2\pi(k-m)n/N}$, which equals $1/N$ when $k=m$ and zero otherwise by orthogonality of roots of unity. This collapses the double sum to $\frac{1}{N}\sum_k|X[k]|^2$. For continuous time, the analogous orthogonality of $e^{j\omega t}$ is written with the Plancherel measure $d\omega/(2\pi)$, which accounts for the prefactor.

## Worked example

Take an $N=4$ DFT whose magnitude is 3 in exactly two bins and zero elsewhere. Parseval gives time energy $2\times3^2/4=18/4=4.5$. For $x(t)=5e^{-2|t|}$, the time-domain energy is $5^2/2=12.5$. For $x[n]=3\cos(\Omega n)+4\sin(\Omega n)$, the average power is $(3^2+4^2)/2=25/2=12.5$.

## Counterexample

If one omits the $1/N$ factor in the DFT identity for the first example, the computed energy becomes $2\times9=18$ instead of 4.5, off by a factor of four. The missing factor is not optional bookkeeping: the four-point DFT basis vectors have norm squared four, so the frequency-domain sum measures energy times $N$ before normalization.

### Common mistake

The usual mistakes are mixing the $1/N$ normalization of the DFT with the $1/(2\pi)$ factor of the continuous transform and using one-sided spectra without multiplying by two appropriately. For periodic real sinusoids, another common error is to use amplitude squared instead of one half amplitude squared for the mean square of a full-period cosine or sine.

## Related concepts

This lesson builds on Discrete Fourier transform and circular convolution and Inner products. It prepares Autocorrelation and Wiener-Khinchin power spectral density and Short-time Fourier transform and time-frequency resolution.
