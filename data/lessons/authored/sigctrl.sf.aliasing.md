# Spectral aliasing and anti-aliasing filters

Aliasing is the folding of spectral content above the Nyquist frequency back into the observable band after sampling. Frequencies separated by integer multiples of the sample rate become indistinguishable. An anti-aliasing low-pass filter before the sampler and a transition guard band are the standard defenses.

## Definition

Let a continuous tone have frequency $f_0\ge0$ and be sampled at rate $f_s>0$. Write the remainder $r=f_0\bmod f_s$ in $[0,f_s)$. The apparent frequency in the baseband $[0,f_s/2]$ is $f_{\mathrm{alias}}=r$ when $r\le f_s/2$ and $f_{\mathrm{alias}}=f_s-r$ when $r>f_s/2$. Equivalently $f_{\mathrm{alias}}=|((f_0+f_s/2)\bmod f_s)-f_s/2|$. Frequencies $f_0$ and $f_0+kf_s$ share the same samples for every integer $k$, and so do $f_s-f_0$ and $f_0$ for a real cosine.

## Folding a single tone

Reduce the input frequency modulo $f_s$ to obtain $r$. If $r$ lies below the Nyquist frequency $f_s/2$, it is already the alias. If $r>f_s/2$, reflect it across $f_s/2$ to $f_s-r$. For $f_0=1700$ Hz and $f_s=1000$ Hz, $r=700$ Hz exceeds 500 Hz, so the alias is $1000-700=300$ Hz.

## Odd sample rates and half-bin folding

When $f_s$ is odd the Nyquist frequency is a half-integer and an alias can be a non-integer such as 3.00 Hz or 5.50 Hz. The same modulo-and-reflect rule applies without rounding: for $f_s=11$ Hz and $f_0=30$ Hz, $r=8$ Hz, which folds to $11-8=3.00$ Hz. The fold boundary is a half-integer, and a remainder equal to $f_s/2$ would sit exactly on it.

## Guard band and anti-alias cutoff

An ideal sampler would require an infinite-order low-pass filter with cutoff at $f_s/2$ and zero transition width. Real filters need a transition band between the highest passband frequency $f_{\max}$ and the stopband at $f_s-f_{\max}$. Reserving a guard band $g$ below $f_s/2$ limits the passband edge to $f_s/2-g$, so a 48 kHz sampler with a 4 kHz guard band can pass content only up to 20 kHz.

## Derivation

A sampled real tone satisfies $\cos(2\pi f_0(n/f_s))=\cos(2\pi r n/f_s)$ because adding an integer multiple of $2\pi n$ to the phase does not change the cosine. A cosine is also even, so $\cos(2\pi r n/f_s)=\cos(2\pi(f_s-r)n/f_s)$ for integer $n$. These two identities show that $r$ and $f_s-r$ produce identical samples. Choosing the representative in $[0,f_s/2]$ gives the stated folding formula; the guard band follows immediately from setting the stopband start at $f_s-f_{\max}$.

## Worked example

A 1700 Hz tone sampled at 1000 Hz has remainder 700 Hz and folds to $1000-700=300$ Hz. For $f_s=11$ Hz and $f_0=30$ Hz, the remainder is $30\bmod11=8$ Hz, which folds to $11-8=3.00$ Hz. A 48 kHz sampler with a 4 kHz guard band below the 24 kHz Nyquist frequency passes frequencies only up to $24-4=20$ kHz.

## Counterexample

Sampling a 1000 Hz tone at $f_s=1000$ Hz gives $r=0$ and alias frequency 0 Hz. The sampled sequence is the constant $\cos(2\pi n)=1$ at every sample, so the digital record looks like a DC signal and the oscillation disappears. This demonstrates that aliasing can collapse a nonzero tone onto zero frequency when the tone is an integer multiple of the sample rate.

### Common mistake

The most common error is to stop after taking $f_0\bmod f_s$ and forget to reflect values above $f_s/2$. For 1700 Hz with 1000 Hz sampling this would report 700 Hz rather than the true 300 Hz alias. Another mistake is trying to remove aliasing with a digital low-pass filter after sampling; the folded components already coincide with valid low-frequency bins, so filtering before the sampler is required.

## Related concepts

This lesson builds on Nyquist-Shannon sampling theorem. It prepares Decimation, interpolation and polyphase resampling and Poles, zeros and geometric frequency response.
