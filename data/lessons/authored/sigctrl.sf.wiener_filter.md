# Optimal Wiener filtering for noisy signals

The Wiener filter is the linear estimator that minimizes mean-square error when signal and additive noise are jointly stationary with known power spectral densities. In the noncausal frequency-domain solution the optimal gain at each frequency is a ratio of signal PSD to total signal-plus-noise PSD. The residual error and normalized mean-square error quantify how much noise remains after filtering.

## Definition

Let the observed signal be $z(t)=s(t)+n(t)$, where $s$ and $n$ are uncorrelated zero-mean wide-sense stationary processes with power spectral densities $S_{ss}(\omega)$ and $S_{nn}(\omega)$. The noncausal optimal Wiener filter has frequency response $H(\omega)=\frac{S_{ss}(\omega)}{S_{ss}(\omega)+S_{nn}(\omega)}$. The minimum mean-square error spectral density is $S_{ee}(\omega)=\frac{S_{ss}(\omega)S_{nn}(\omega)}{S_{ss}(\omega)+S_{nn}(\omega)}$, and normalized mean-square error at a frequency is $S_{ee}/S_{ss}=S_{nn}/(S_{ss}+S_{nn})$. Causal Wiener filtering requires spectral factorization and generally gives a different, higher error.

## Optimal frequency-domain gain

At a single frequency the Wiener gain $H=S_{ss}/(S_{ss}+S_{nn})$ lies strictly between zero and one for positive spectral densities. It equals the signal-to-noise ratio divided by one plus that ratio. When signal power is much larger than noise power the gain approaches one, passing the observation almost unchanged; when noise dominates the gain approaches zero, suppressing both signal and noise at that frequency.

## Residual error spectrum

The error after the optimal filter has spectral density $S_{ee}=S_{ss}S_{nn}/(S_{ss}+S_{nn})$. This is smaller than both $S_{ss}$ and $S_{nn}$ individually because the filter balances attenuation of noise against distortion of the signal. If noise density goes to zero, residual error goes to zero; if signal density goes to zero, residual error also vanishes because complete suppression incurs no error when there is no signal to distort.

## Normalized mean-square error

Dividing residual error by signal PSD gives the normalized error $S_{nn}/(S_{ss}+S_{nn})$, a dimensionless fraction in $(0,1)$. It equals the reciprocal of one plus the signal-to-noise ratio at that frequency. In the high-SNR limit the normalized error approaches zero; at equal signal and noise power the normalized error is exactly one half regardless of the common scale.

## Derivation

For a frequency component write the estimate as $\hat S=H Z$ and minimize $J(H)=\mathbb{E}|\hat S-S|^2$. Expanding with uncorrelated signal and noise gives $J=|H|^2(S_{ss}+S_{nn})-2\operatorname{Re}(H)S_{ss}+S_{ss}$. Completing the square in the complex plane yields the minimum at real nonnegative $H=S_{ss}/(S_{ss}+S_{nn})$ with minimum value $S_{ss}S_{nn}/(S_{ss}+S_{nn})$. Dividing by $S_{ss}$ produces the normalized fraction. The causal constraint prevents using future observations and requires projection with a causal spectral factor.

## Worked example

Suppose at a frequency $S_{ss}=60$ and $S_{nn}=20$ in compatible units. The optimal gain is $H=60/(60+20)=0.75$. The residual error spectral density is $S_{ee}=60\times20/80=15.00$, and the normalized mean-square error is $20/(60+20)=0.25$. Thus one quarter of the signal power remains as unavoidable estimation error at that frequency.

## Counterexample

Using $H=S_{ss}/S_{nn}$ or $H=1/(1+S_{nn}/S_{ss})$ is not equivalent to the Wiener ratio. At equal densities $S_{ss}=S_{nn}=1$, the correct gain is $1/2$ with residual error $1/2$. Choosing $H=S_{ss}/S_{nn}=1$ passes the noise unchanged and gives error 1, while choosing $H=1/(1+1)=1/2$ happens to agree here but fails at other ratios because it is the complement of the correct expression. Testing unequal densities exposes the error.

### Common mistake

Common mistakes include confusing the Wiener gain with the sensitivity function, dropping the assumption that signal and noise are uncorrelated and using the noncausal formula as if it were causal. Another error is to report residual error as noise reduction without checking whether signal distortion has increased; the Wiener filter minimizes total mean-square error, not noise power alone.

## Related concepts

This lesson builds on Autocorrelation and Wiener-Khinchin power spectral density. It prepares Kalman-Bucy filtering, LQG and H-infinity robustness and Kalman controllability rank test and Gramian.
