# Discrete-time Fourier transform and spectral periodicity

The discrete-time Fourier transform evaluates a sequence on the unit circle and produces a spectrum that is continuous in frequency and periodic with period $2\pi$. Periodicity is the spectral signature of sampling in time. Finite sequences, geometric sequences and delayed impulses provide the basic building blocks for DTFT calculations.

## Definition

For an absolutely summable sequence $x[n]$, the discrete-time Fourier transform is $X(e^{j\Omega})=\sum_{n=-\infty}^{\infty}x[n]e^{-j\Omega n}$ with normalized angular frequency $\Omega$ in radians per sample. Because $e^{-j(\Omega+2\pi)n}=e^{-j\Omega n}$ for every integer $n$, the transform satisfies $X(e^{j(\Omega+2\pi)})=X(e^{j\Omega})$. The inverse transform integrates over one period, $x[n]=\frac{1}{2\pi}\int_{-\pi}^{\pi}X(e^{j\Omega})e^{j\Omega n}\,d\Omega$.

## Periodicity and finite sequences

A finite sequence supported on $0\le n\le L-1$ has DTFT $X(e^{j\Omega})=\sum_{n=0}^{L-1}x[n]e^{-j\Omega n}$. At $\Omega=0$ every exponential factor equals one, so $X(e^{j0})$ is the sum of the samples. If the sequence equals a constant $A$ on that interval, the sum is $AL$. Evaluating at an equivalent frequency such as $5\pi/2$ first reduces the angle modulo $2\pi$ to $\pi/2$.

## Geometric sequences on the unit circle

The causal geometric sequence $x[n]=Ar^nu[n]$ with $|r|<1$ has transform $X(e^{j\Omega})=A/(1-re^{-j\Omega})$. At $\Omega=\pi$ the factor $e^{-j\pi n}=(-1)^n$, so the series becomes the alternating geometric sum $A/(1+r)$. The magnitude at $\Omega=\pi$ is therefore smaller than the DC value $A/(1-r)$.

## Delay phase and quadrature superposition

A delay of one sample multiplies the DTFT by $e^{-j\Omega}$. For $x[n]=A\delta[n-1]+B\delta[n-2]$, the transform is $Ae^{-j\Omega}+Be^{-j2\Omega}$. At $\Omega=\pi/2$ the terms become $-jA-B$, whose magnitude is $\sqrt{A^2+B^2}$. Delays change phase and combine samples in quadrature without changing the magnitude scaling of each sample.

## Derivation

Periodicity follows directly by substituting $\Omega+2\pi$ into the defining sum and using $e^{-j2\pi n}=1$ for integer $n$. For the geometric sequence, factor the sum as $\sum_{n=0}^{\infty}A(re^{-j\Omega})^n$; convergence requires $|re^{-j\Omega}|=|r|<1$, and the ratio-series formula gives $A/(1-re^{-j\Omega})$. Substituting $\Omega=\pi$ gives $e^{-j\pi}=-1$ and the denominator $1+r$. Substituting $\Omega=\pi/2$ into the two-impulse sum gives $e^{-j\pi/2}=-j$ and $e^{-j\pi}=-1$.

## Worked example

For a sequence equal to 4 on $0\le n\le5$ and zero elsewhere, $X(e^{j0})=4\times6=24$. For $x[n]=8(0.6)^nu[n]$, the DTFT value at $\Omega=\pi$ is $8/(1+0.6)=5.00$. For $x[n]=3\delta[n-1]+4\delta[n-2]$, periodic reduction maps $5\pi/2$ to $\pi/2$, so $X=-4-3j$ and $|X|=\sqrt{16+9}=5.00$.

## Counterexample

The unit step $x[n]=u[n]$ is not absolutely summable, so the geometric formula $1/(1-e^{-j\Omega})$ is not an ordinary finite DTFT: at $\Omega=0$ the series diverges and its distributional transform contains a periodic impulse train. Treating the formula as a continuous spectrum at $\Omega=0$ misses the infinite DC mass.

### Common mistake

A very common mistake is to treat the DTFT as aperiodic and to compute a new value at $5\pi/2$ from scratch instead of reducing modulo $2\pi$. Another error is to apply continuous-time frequency scaling directly: in discrete time the independent variable is normalized angle $\Omega$, and frequency $f$ enters as $\Omega=2\pi f/f_s$. Also remember that $|X(e^{j\Omega})|$ is periodic even when the sequence is not symmetric.

## Related concepts

This lesson builds on Continuous-time Fourier transform and duality. It prepares Discrete Fourier transform and circular convolution, Z-transform and discrete regions of convergence and Short-time Fourier transform and time-frequency resolution.
