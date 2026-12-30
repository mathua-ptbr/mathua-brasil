# Continuous-time Fourier transform and duality

The continuous-time Fourier transform decomposes an absolutely integrable signal into complex exponentials indexed by angular frequency. It converts convolution into multiplication and differentiation into multiplication by $j\omega$. Duality and geometric transform pairs let many spectra be obtained from a small table.

## Definition

For an absolutely integrable signal $x:\mathbb{R}\to\mathbb{C}$, the Fourier transform is $X(\omega)=\int_{-\infty}^{\infty}x(t)e^{-j\omega t}\,dt$ with angular frequency $\omega$ in radians per second. When $X$ is also integrable, the inverse transform is $x(t)=\frac{1}{2\pi}\int_{-\infty}^{\infty}X(\omega)e^{j\omega t}\,d\omega$. Transform properties include linearity, time shift $x(t-t_0)\leftrightarrow e^{-j\omega t_0}X(\omega)$, differentiation $dx/dt\leftrightarrow j\omega X(\omega)$ in the distributional sense and the duality relation between a time-domain pulse and a sinc-shaped spectrum.

## Fourier integrals of exponentials and sinc pulses

The two-sided exponential $x(t)=Ae^{-a|t|}$ with $a>0$ has transform $X(\omega)=2Aa/(a^2+\omega^2)$. Its value at $\omega=0$ is the total area $2A/a$. A scaled sinc pulse $x(t)=A\,\mathrm{sinc}(at)$ with normalized $\mathrm{sinc}(u)=\sin(\pi u)/(\pi u)$ has area $A/a$ because the substitution $v=at$ factors out $1/a$ and the normalized sinc integrates to one. Both pairs show that pulse duration and spectral width trade off inversely.

## Duality and derivative properties

The derivative property multiplies the transform by $j\omega$: if $x(t)$ is absolutely continuous and its derivative is integrable, then $\mathcal{F}\{x'(t)\}=j\omega X(\omega)$. The magnitude of this transform at a frequency is $|\omega||X(\omega)|$. Duality exchanges the roles of time and frequency; a broad rectangular pulse transforms to a narrow sinc and a narrow time pulse transforms to a broad sinc.

## DC value and spectral magnitude

Setting $\omega=0$ gives $X(0)=\int x(t)\,dt$, the signed or complex area under the signal. For real even signals the transform is real and even, so no phase calculation is needed. For a causal exponential $Ae^{-at}u(t)$, $X(\omega)=A/(a+j\omega)$ and its magnitude decays like $A/|\omega|$ at large frequency.

## Derivation

For $Ae^{-a|t|}$, split the integral into negative and positive time: $X(\omega)=A\int_0^{\infty}e^{-(a+j\omega)t}\,dt+A\int_{-\infty}^{0}e^{(a-j\omega)t}\,dt$, which evaluates to $A/(a+j\omega)+A/(a-j\omega)=2Aa/(a^2+\omega^2)$. For the derivative property, integrate by parts: $\int x'(t)e^{-j\omega t}\,dt=[x(t)e^{-j\omega t}]_{-\infty}^{\infty}+j\omega\int x(t)e^{-j\omega t}\,dt$; the boundary terms vanish for an absolutely continuous signal vanishing at infinity, leaving $j\omega X(\omega)$.

## Worked example

For $x(t)=4e^{-2|t|}$, the DC value is $X(0)=2\times4/2=4.00$. For $x(t)=9\,\mathrm{sinc}(3t)$, the total area is $X(0)=9/3=3.00$. For $x(t)=6e^{-2t}u(t)$ the transform is $X(\omega)=6/(2+j\omega)$, so the transform of $x'(t)$ at $\omega=4$ has magnitude $6\times4/\sqrt{2^2+4^2}=24/\sqrt{20}\approx5.37$.

## Counterexample

Applying the derivative property naively to the unit step $x(t)=u(t)$ gives $j\omega X(\omega)=j\omega(\pi\delta(\omega)+1/(j\omega))=1$ away from the origin, which misses the impulse $\pi\delta(\omega)$ and the distributional subtleties at $\omega=0$. The ordinary derivative property assumes a function with integrable derivative and no jump; $u(t)$ jumps by one at the origin and its true derivative is $\delta(t)$.

### Common mistake

The usual errors are forgetting the $2\pi$ factor when converting between angular frequency and ordinary frequency, using the forward transform formula for the inverse without reversing the sign of the exponent and confusing magnitude with the signed real transform. For a complex exponential input, always take the modulus of the complex number $X(\omega)$, not just its real part.

## Related concepts

This lesson builds on Complex exponentials as LTI eigenfunctions and Fourier transforms. It prepares Discrete-time Fourier transform and spectral periodicity, Parseval and Plancherel energy conservation and Wiener-Khinchin power spectral density.
