# Linear-phase FIR digital filters

Finite impulse response filters have finite length and can achieve exact linear phase when their taps are symmetric. Linear phase means constant group delay and no phase distortion of the passed waveform. Ideal low-pass impulse responses are sinc sequences whose truncation and windowing determine the practical tradeoff between transition width and ripple.

## Definition

An FIR filter of length $L$ has finite impulse response $h[0],\dots,h[L-1]$ and frequency response $H(e^{j\Omega})=\sum_{n=0}^{L-1}h[n]e^{-j\Omega n}$. It has linear phase when the taps satisfy symmetry $h[n]=h[L-1-n]$ or antisymmetry $h[n]=-h[L-1-n]$. A symmetric FIR has constant group delay $\tau=(L-1)/2$ samples. The ideal discrete-time low-pass impulse response with normalized cutoff $f_c$ in cycles per sample is $h_{\mathrm{ideal}}[n]=2f_c\,\mathrm{sinc}(2f_c(n-M))$ centered at $M$, with center tap $2f_c$. A uniform moving average of length $L$ sampled at $f_s$ has spectral nulls at nonzero multiples of $f_s/L$.

## Symmetry and constant group delay

When $h[n]=h[L-1-n]$, pairing each term $e^{-j\Omega n}$ with $e^{-j\Omega(L-1-n)}$ factors out $e^{-j\Omega(L-1)/2}$ and leaves a real trigonometric function. The phase is therefore linear with slope $-(L-1)/2$, and the group delay is $(L-1)/2$ samples at every frequency. Odd length gives an integer delay while even length gives a half-sample delay.

## Low-pass sinc center tap

The ideal low-pass frequency response equals one on $|f|\le f_c$ and zero elsewhere in the fundamental frequency interval, where $f_c$ is measured in cycles per sample. Its inverse discrete-time Fourier transform is a sinc sequence with peak $2f_c$ at the center index. Truncating to a finite symmetric length leaves the center tap unchanged at $2f_c$ and determines the passband width of the windowed design.

## Moving-average frequency nulls

An $L$-tap moving average has all taps equal to $1/L$. Its magnitude is proportional to $|\sin(\pi L f/f_s)/\sin(\pi f/f_s)|$, which vanishes whenever $L f/f_s$ is a nonzero integer. The first positive spectral null is therefore at $f_s/L$. Longer averaging suppresses higher-frequency components more strongly but moves the first null lower, narrowing the passband.

## Derivation

For symmetry, substitute $n'=L-1-n$ in the frequency-response sum and combine the paired exponentials into cosines: $e^{-j\Omega n}+e^{-j\Omega(L-1-n)}=2e^{-j\Omega(L-1)/2}\cos(\Omega(n-(L-1)/2))$. The common exponential is the entire phase factor, proving constant group delay. The ideal lowpass inverse transform integrates $e^{j\Omega n}$ over the passband, producing a sinc with peak width $2f_c$ at its center. For equal taps, summing the finite geometric series $\sum_{n=0}^{L-1}e^{-j\Omega n}$ gives a numerator sine with zeros when $L\Omega$ is a multiple of $2\pi$.

## Worked example

A symmetric FIR of length 9 has group delay $(9-1)/2=4.00$ samples. An ideal low-pass with normalized cutoff $f_c=0.3$ cycles per sample has center tap $2\times0.3=0.60$. A 5-tap moving average sampled at 20 kHz has its first positive spectral null at $20/5=4.00$ kHz.

## Counterexample

An even-length symmetric FIR filter cannot implement a high-pass response because its frequency response at the Nyquist frequency $\Omega=\pi$ is forced to zero. For example the length-four symmetric taps $[1,2,2,1]$ give $H(e^{j\pi})=1-2+2-1=0$. More generally a Type II symmetric filter has a null at $\Omega=\pi$, so a high-pass design must use an odd length or a different symmetry class.

### Common mistake

The common error is to give the group delay of a length-$L$ linear-phase FIR as $L/2$ instead of $(L-1)/2$, off by half a sample. Another is to assume every FIR filter has linear phase; arbitrary tap values generally distort phase. Finally, cutoff frequency must be normalized consistently: cycles per sample versus radians per sample differ by $2\pi$.

## Related concepts

This lesson builds on Finite windowing and spectral leakage and Z-transform and discrete regions of convergence. It prepares Decimation, interpolation and polyphase resampling and Minimum-phase and all-pass systems.
