# Decimation, interpolation and polyphase resampling

Multirate signal processing changes the sampling rate by integer or rational factors. Decimation lowers the rate by keeping every $M$-th sample after low-pass filtering, while interpolation raises the rate by zero insertion followed by low-pass filtering. Polyphase decomposition reorganizes filter operations so that each output sample requires only one branch of work.

## Definition

Downsampling by integer $M$ maps $x[n]$ to $y[n]=x[Mn]$ and lowers the sampling rate from $f_s$ to $f_s/M$. Decimation is downsampling preceded by a low-pass anti-aliasing filter with cutoff below $f_s/(2M)$. Upsampling by integer $L$ inserts $L-1$ zeros between samples and raises the rate to $Lf_s$; interpolation adds a low-pass imaging filter with cutoff below $f_s/2$ to fill the inserted zeros smoothly. Rational resampling by $L/M$ cascades upsampling and downsampling with appropriate filters. For an FIR filter of length $N$ divisible by $M$, polyphase decimation uses $N/M$ multiplications per output sample.

## Decimation and downsampling rate

Downsampling by $M$ keeps samples at indices $0,M,2M,\dots$ and produces a new sampling rate $f_s/M$. The new Nyquist frequency is $f_s/(2M)$, so any input content above that limit would alias during downsampling. An anti-aliasing filter placed before the downsampler must suppress frequencies above $f_s/(2M)$; the ideal decimator includes that filter by definition.

## Interpolation and upsampling rate

Upsampling by $L$ inserts zeros between original samples and raises the sample rate to $Lf_s$. In the frequency domain the original spectrum repeats $L$ times, creating images above the original Nyquist frequency. A low-pass interpolation filter removes those images and smooths the sequence. The final output rate is $L$ times the input rate, independent of the filter length.

## Polyphase implementation cost

In polyphase decimation the $N$ filter taps are partitioned by index modulo $M$ into $M$ shorter branch filters of length $N/M$. Because only one input sample per output is shifted into each branch in turn, each output requires only $N/M$ multiplications instead of $N$. For example a length-48 filter with decimation factor 6 uses eight multiplications per output sample. Polyphase decomposition does not change the input-output transfer function; it changes the order of filtering and downsampling using noble identities.

## Derivation

Downsampling keeps the subsequence at multiples of $M$, which stretches its DTFT in frequency by a factor $M$ and compresses the baseband; without prefiltering, frequencies separated by multiples of the new rate fold onto each other. Upsampling inserts zeros and compresses the original DTFT by factor $M=L$, repeating it at multiples of the original Nyquist frequency. Polyphase identity follows by writing $H(z)=\sum_{k=0}^{M-1}z^{-k}E_k(z^M)$ and moving the subsampling factor inside each branch, so branch $k$ processes one phase of the input and only $N/M$ multiplies are needed per output.

## Worked example

A signal sampled at 2400 Hz decimated by $M=6$ has output rate $2400/6=400$ Hz. A 400 Hz signal upsampled by $L=5$ has output rate $400\times5=2000$ Hz. A length-48 FIR filter implemented as a polyphase decimator with $M=6$ uses $48/6=8$ multiplications per output sample.

## Counterexample

Suppose a 600 Hz tone is sampled at 1000 Hz and then downsampled by keeping every second sample without an anti-aliasing filter. The new rate is 500 Hz with Nyquist frequency 250 Hz, and the kept samples obey $\cos(2\pi\cdot600\cdot2n/1000)=\cos(2\pi\cdot1.2n)=\cos(2\pi\cdot0.2n)$, which looks like a 100 Hz tone. The original 600 Hz content aliases to a fictitious low frequency because the anti-aliasing filter was omitted.

### Common mistake

The most common mistakes are decimating before anti-alias filtering, interpolating without an imaging filter and multiplying rather than dividing the sampling rate when decimating. Another error is to think polyphase filtering changes the frequency response; it produces the same output as direct filtering followed by downsampling, only with fewer operations per output because most branch products are discarded.

## Related concepts

This lesson builds on Spectral aliasing and anti-aliasing filters and Linear-phase FIR digital filters. It prepares Haar and multiresolution wavelet filter banks and Optimal Wiener filtering for noisy signals.
