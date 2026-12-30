# Cooley-Tukey fast Fourier transform complexity

The Cooley-Tukey fast Fourier transform computes a discrete Fourier transform recursively by splitting even and odd indices. For power-of-two lengths it reduces the operation count from quadratic to $N\log_2 N$ by reusing intermediate results across stages. Counting butterflies, complex multiplications and complex additions verifies both complexity claims and implementation budgets.

## Definition

A radix-2 decimation-in-time FFT of length $N=2^m$ arranges the computation in $m=\log_2 N$ stages. Each stage performs $N/2$ butterflies, and the total number of radix-2 butterflies is $(N/2)\log_2 N$. Each butterfly pairs two values with a complex twiddle factor and requires one complex multiplication and two complex additions in the standard cost model. The direct DFT requires $N^2$ complex multiplications, while the FFT requires $(N/2)\log_2 N$ complex multiplications and $N\log_2 N$ complex additions.

## Radix-2 decomposition and butterfly count

The even-index samples and odd-index samples are each transformed as half-length DFTs and then combined with twiddle factors. A length-$N$ transform therefore has $\log_2 N$ stages with $N/2$ butterflies per stage. For example, a length-eight transform has three stages and $3\times4=12$ butterflies. Processing $B$ independent frames multiplies every operation count by $B$.

## Complex multiplication savings over direct DFT

Direct evaluation of $N$ outputs from $N$ samples costs $N^2$ complex multiplications before exploiting symmetry. The radix-2 FFT costs $(N/2)\log_2 N$ complex multiplications per transform, so the saved multiplication count is $N^2-(N/2)\log_2 N$ per transform. At $N=8$ this is $64-12=52$ saved complex multiplications, and for $B$ frames the total saving is $B$ times that value.

## Addition count and operation budget

Each butterfly combines two complex values with one addition and one subtraction, so the number of complex additions per transform is twice the butterfly count, namely $N\log_2 N$. In a real-time implementation the per-frame operation budget must multiply both multiplication and addition counts by the frame rate. This makes the $O(N\log N)$ scaling decisive for long transforms.

## Derivation

Write the DFT as $X[k]=E[k]+e^{-j2\pi k/N}O[k]$ where $E$ and $O$ are the length-$N/2$ DFTs of the even and odd samples and the twiddle factor has period $N/2$ in $k$. Computing $E$ and $O$ recursively gives the recurrence $T(N)=2T(N/2)+O(N)$ with base $T(1)=0$, whose solution is $O(N\log N)$. Counting one butterfly per pair of combined values in each of the $m$ stages gives $mN/2$ butterflies. Two additions and one multiplication per butterfly produce the stated operation counts.

## Worked example

For $N=8$, we have $m=\log_2 8=3$. The butterfly count is $3\times(8/2)=12$ per transform. The direct DFT uses $8^2=64$ complex multiplications and the FFT uses 12, so 52 multiplications are saved per transform. The complex addition count is $N\log_2 N=8\times3=24$. For two frames the totals double to 24 butterflies, 104 saved multiplications and 48 additions.

## Counterexample

The radix-2 butterfly count does not apply unchanged to $N=6$. Since six is not a power of two, the transform cannot be split into equal even and odd halves repeatedly down to length one; a mixed-radix algorithm or zero padding to length eight is required. Quoting $N/2\log_2 N$ decompositions for an arbitrary integer $N$ is therefore invalid.

### Common mistake

A frequent error is to quote the FFT complex multiplication count as $N\log_2 N$ rather than $(N/2)\log_2 N$, confusing additions with multiplications, or to forget that the transform must be padded or factored when the length is not a power of two. Another is to multiply per-transform operation counts by the number of stages twice; stage count and butterflies per stage already give the total.

## Related concepts

This lesson builds on Discrete Fourier transform and circular convolution. It prepares Short-time Fourier transform and time-frequency resolution and Haar and multiresolution wavelet filter banks.
