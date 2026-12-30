# Finite windowing and spectral leakage

Any finite-record DFT implicitly multiplies the signal by a rectangular window, broadening each tone into a main lobe and a train of sidelobes. Leakage causes energy from a frequency between bins to appear in many bins. Tapered windows such as Hann trade a wider main lobe for much lower sidelobes, with quantifiable bin spacing and equivalent noise bandwidth.

## Definition

Let $x[n]$ be sampled at rate $f_s$ and observed for $N$ samples with window $w[n]$, $0\le n\le N-1$. The windowed DFT is $X_w[k]=\sum_{n=0}^{N-1}x[n]w[n]e^{-j2\pi kn/N}$. Adjacent DFT bin spacing is $\Delta f=f_s/N$. The rectangular window $w[n]=1$ has first positive null at $f_s/N$ and null-to-null main-lobe width $2f_s/N$. The Hann window $w[n]=0.5-0.5\cos(2\pi n/(N-1))$ has null-to-null main-lobe width $4f_s/N$ and equivalent noise bandwidth $\mathrm{ENBW}=1.5f_s/N$.

## Bin spacing and rectangular first null

The DFT samples frequency at multiples of $f_s/N$. A rectangular window of $N$ samples has a Dirichlet-kernel transform whose first positive zero occurs exactly one bin away at $f_s/N$, and whose null-to-null width is $2f_s/N$. A longer observation narrows the main lobe and improves the ability to separate two tones with nearby frequencies.

## Hann main-lobe width

The Hann window is a raised cosine with taper to zero at both ends. In the frequency domain it is a sum of shifted Dirichlet kernels that broadens the main lobe to twice that of the rectangular window. Its null-to-null width is $4f_s/N$. The wider main lobe is the price paid for much lower sidelobes and reduced leakage from strong out-of-bin tones.

## Equivalent noise bandwidth

Equivalent noise bandwidth measures the width of an ideal rectangular noise window passing the same total noise power as the chosen window. For Hann it equals 1.5 DFT bins, so in hertz $\mathrm{ENBW}=1.5f_s/N$. The rectangular window has ENBW equal to one bin. When estimating broadband noise power spectral density, the coherent gain of the window must also be accounted for.

## Derivation

Multiply the infinite-duration signal by a finite window in time, which convolves its spectrum with the window transform and replaces each pure tone by a shifted copy of that transform. For the rectangular window, sum the geometric series $\sum_{n=0}^{N-1}e^{-j2\pi fn T_s}$; its magnitude is $|\sin(\pi fNT_s)/\sin(\pi fT_s)|$, with zeros at integer multiples of $f_s/N$ away from zero. The Hann window is a linear combination of rectangular-window kernels shifted by one bin, doubling the main-lobe width. Integrating the squared window transform and dividing by its squared peak gives ENBW in bins.

## Worked example

Take $f_s=1000$ Hz and $N=100$ samples. The bin spacing is $1000/100=10$ Hz. The rectangular first null lies 10 Hz from the tone center. A Hann window of the same length has null-to-null width $4\times1000/100=40$ Hz and ENBW $1.5\times1000/100=15$ Hz.

## Counterexample

Suppose $f_s=100$ Hz and $N=100$ so bins are spaced by 1 Hz. A pure 5.5 Hz tone does not fall on a bin center. Its rectangular-window DFT spreads energy across many bins instead of appearing in one bin, and increasing $N$ narrows the leakage pattern but never confines an off-bin tone to a single bin. A single-bin spectrum occurs only when the tone frequency is an exact bin multiple and the observation has an integer number of periods.

### Common mistake

Students frequently confuse bin spacing $f_s/N$ with main-lobe width $2f_s/N$ or $4f_s/N$, and mistakenly claim that a longer window eliminates leakage completely. Longer windows reduce leakage between nearby frequencies, but off-bin tones still leak unless the tone frequency is an exact bin center or a specialized interpolation method is used. Another error is applying a Hann window without correcting its coherent gain of about one half when measuring amplitudes.

## Related concepts

This lesson builds on Discrete Fourier transform and circular convolution. It prepares Linear-phase FIR digital filters, Short-time Fourier transform and time-frequency resolution and Haar and multiresolution wavelet filter banks.
