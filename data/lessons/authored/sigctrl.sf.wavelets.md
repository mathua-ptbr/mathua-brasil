# Haar and multiresolution wavelet filter banks

Wavelet analysis decomposes a signal into scaled and shifted basis functions that localize both time and scale. The Haar wavelet is the simplest orthonormal example, built from a two-tap averaging filter and a two-tap difference filter. Cascading the low-pass branch produces a multiresolution filter bank that preserves total energy.

## Definition

The orthonormal Haar scaling function and wavelet on one sample pair are represented by the low-pass coefficients $[1/\sqrt2,1/\sqrt2]$ and high-pass coefficients $[1/\sqrt2,-1/\sqrt2]$. For a sample pair $x[0],x[1]$, the level-one approximation coefficient is $a=(x[0]+x[1])/\sqrt2$ and the detail coefficient is $d=(x[0]-x[1])/\sqrt2$. For a four-sample signal the two detail coefficients are $d_0=(x[0]-x[1])/\sqrt2$ and $d_1=(x[2]-x[3])/\sqrt2$. Orthogonality gives the energy identity $\sum_n x[n]^2=\sum a_k^2+\sum d_k^2$. Repeating the decomposition on the approximation sequence yields a multiresolution pyramid.

## Haar approximation coefficients

The approximation branch averages adjacent samples with normalization $1/\sqrt2$. For a pair $[a,b]$ the approximation coefficient is $(a+b)/\sqrt2$. Equal samples reduce to $\sqrt2$ times their common value, while opposite samples cancel to zero. This branch captures the local low-frequency average and feeds the next scale of decomposition.

## Haar detail coefficients

The detail branch subtracts adjacent samples with normalization $1/\sqrt2$: $d=(a-b)/\sqrt2$. Equal samples give zero detail, detecting that the pair is locally constant. Opposite samples give the largest magnitude, detecting a jump. The detail coefficient measures local change at the scale of two samples and is the high-frequency companion of the approximation branch.

## Detail subband energy conservation

For four samples, applying the orthogonal Haar pair to each adjacent pair produces two detail coefficients and two approximation coefficients. The total squared norm is preserved because the transform matrix is orthogonal. The energy in the first-level detail subband alone is $[(x[0]-x[1])^2+(x[2]-x[3])^2]/2$. Constant pairs contribute zero detail energy, while the full energy is split between approximation and detail subbands.

## Derivation

The two-by-two Haar analysis matrix $\frac{1}{\sqrt2}\begin{pmatrix}1&1\\1&-1\end{pmatrix}$ is symmetric and satisfies $H^TH=I$, so it is orthogonal. Multiplying by $x=[a,b]^T$ gives approximation $(a+b)/\sqrt2$ and detail $(a-b)/\sqrt2$, and norm preservation follows from $x^TH^THx=x^Tx$. Applying the same matrix blockwise to four samples gives two detail coefficients and two approximation coefficients, and factoring the detail energy yields the half-sum of squared differences. Recursing on the approximation branch repeats this orthogonal splitting at coarser scales.

## Worked example

For the pair $[5,1]$, the approximation coefficient is $(5+1)/\sqrt2=6/\sqrt2\approx4.24$ and the detail coefficient is $(5-1)/\sqrt2=4/\sqrt2\approx2.83$. For the four samples $[3,1,2,4]$, the detail energy is $((3-1)^2+(2-4)^2)/2=(4+4)/2=4.00$. The two approximation coefficients are $2\sqrt2$ and $3\sqrt2$, whose squared sum is $8+18=26$, while the original energy is $9+1+4+16=30$ and $26+4=30$, confirming energy conservation.

## Counterexample

Using unnormalized Haar sums and differences $[a+b,a-b]$ instead of the orthonormal coefficients changes the energy. For $[3,1]$ the unnormalized transform is $[4,2]$ with squared norm 20, while the original squared norm is 10. The factor of two error shows that the $1/\sqrt2$ normalization is necessary for the Parseval-like energy identity; without it, thresholds applied to detail coefficients do not correspond to energy at the original sample scale.

### Common mistake

A frequent error is to forget the $1/\sqrt2$ factor, which makes coefficients larger by $\sqrt2$ and energies larger by two. Another is to assume the detail subband carries the entire signal energy; at each level the energy divides between approximation and detail. Finally, the Haar wavelet is discontinuous and has poor frequency decay compared with smoother wavelets, so its localization in frequency is coarse for a fixed number of vanishing moments.

## Related concepts

This lesson builds on Short-time Fourier transform and time-frequency resolution and Parseval and Plancherel energy conservation. It prepares Decimation, interpolation and polyphase resampling.
