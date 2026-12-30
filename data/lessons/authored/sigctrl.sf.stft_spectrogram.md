# Short-time Fourier transform and time-frequency resolution

The short-time Fourier transform analyzes a signal in both time and frequency by computing windowed DFTs on overlapping frames. Frame length determines frequency bin spacing and time resolution simultaneously, so one cannot improve both without limit. The spectrogram displays squared STFT magnitude over time and frequency.

## Definition

For a discrete signal $x[n]$ and window $w[n]$ of length $L$, the STFT at frame index $m$ and bin index $k$ is $X(m,k)=\sum_{n=0}^{L-1}x[n+mH]w[n]e^{-j2\pi kn/L}$, where $H$ is the hop size between frame starts. Frequency bin spacing is $\Delta f=f_s/L$ and the frame duration is $L/f_s$. For a signal of $N$ samples the number of complete frames is $\lfloor(N-L)/H\rfloor+1$ when $N\ge L$. The spectrogram is $|X(m,k)|^2$. The time-frequency uncertainty principle states that a window cannot be localized arbitrarily tightly in both time and frequency simultaneously.

## Frame bin spacing

Within each frame the DFT bins are spaced by $f_s/L$ in hertz. A longer window produces finer frequency spacing and better separation of steady tones. The bin spacing depends on the window length $L$, not on the hop size $H$; changing the hop only changes how densely frames are placed in time.

## Window duration and time resolution

Each frame covers $L$ samples, which at sampling rate $f_s$ is a time span of $L/f_s$ seconds. Shorter windows localize rapidly changing events more accurately but widen every spectral peak. If the sampling rate is expressed in kHz, sample count divided by kHz gives milliseconds directly, because one kilohertz means one sample per millisecond.

## Frame count and hop overlap

The first frame starts at sample zero and each subsequent frame advances by $H$ samples. Complete frames fit until the last window ends within the signal, giving $\lfloor(N-L)/H\rfloor+1$ frames. When $H=L$ adjacent frames do not overlap; when $H<L$ they overlap, and the overlap fraction is $(L-H)/L$. Overlapping frames improve visual continuity and spectrogram redundancy.

## Derivation

Multiply the signal by a shifted analysis window that isolates a short segment and take its DFT. The DTFT multiplication corresponds to convolution in frequency, so the window shape sets the resolution blob. The DFT of the length-$L$ frame samples the continuous frequency response at multiples of $f_s/L$, and frame starts are separated by $H$ samples or $H/f_s$ seconds. Dividing the record into nonoverlapping or overlapping blocks gives the floor formula for complete frames.

## Worked example

For $f_s=1000$ Hz and $L=64$, the frequency bin spacing is $1000/64=15.625$ Hz, which rounds to 15.63 Hz. For $L=128$ and $f_s=8$ kHz, the window duration is $128/8=16.00$ ms. A 1000-sample record analyzed with $L=64$ and $H=16$ has $\lfloor(1000-64)/16\rfloor+1=58+1=59$ complete frames.

## Counterexample

A long window is often claimed to give better spectrograms in every respect. Take a recording containing two short clicks separated by 10 ms sampled at 8 kHz. A 256-sample window lasts 32 ms, so both clicks fall inside the same frame and can no longer be resolved in time even though frequency resolution is excellent. A short 16-sample window separates the clicks in time but cannot separate nearby tones in frequency.

### Common mistake

A common mistake is to compute bin spacing using the hop size $H$ instead of window length $L$, or to assume a shorter window improves frequency resolution. The uncertainty tradeoff moves in opposite directions: smaller $L$ improves time localization and worsens frequency resolution. Also remember the frame count formula counts complete windows only and must use integer floor division.

## Related concepts

This lesson builds on Finite windowing and spectral leakage and Discrete Fourier transform and circular convolution. It prepares Haar and multiresolution wavelet filter banks and Cooley-Tukey fast Fourier transform complexity.
