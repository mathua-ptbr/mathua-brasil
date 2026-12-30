# Binary and Gaussian rate-distortion curves

Two rate-distortion curves recur throughout lossy compression: the fair binary source under Hamming distortion and the Gaussian source under squared-error distortion. They have different distortion geometries and different domains but share the same convex decreasing shape and an exponential relation between rate and distortion in the Gaussian case.

## Binary rate-distortion curve

For a fair binary source under Hamming distortion $D\in[0,1/2]$ the curve is
$$R_{\mathrm{bin}}(D)=1-h_2(D),\qquad D(R)=\frac12\bigl(1-\sqrt{1-2^{1-2R}}\bigr)$$
for $0\le R\le1$. At $D=0$ the rate is 1 bit per symbol, at $D=1/4$ the rate is $1-h_2(1/4)=0.188722$ bits and at $D=1/2$ the rate is zero. For a biased source with $p\ne1/2$ the formula shifts to $R(D)=h_2(p)-h_2(D)$ on $0\le D\le\min(p,1-p)$, so the maximum rate at zero distortion is $h_2(p)$ rather than one bit.

## Gaussian rate-distortion curve

For a Gaussian source with variance $\sigma^2$ and squared-error distortion the curve is
$$R_{\mathrm{G}}(D)=\frac12\log_2\frac{\sigma^2}{D},\qquad D\in(0,\sigma^2],$$
with inverse $D(R)=\sigma^2 2^{-2R}$. Each extra bit of rate reduces the allowed squared error by a factor of four, or about 6.02 dB of distortion-to-signal ratio. At variance 16 the rate at distortion $D=1$ is 2 bits per symbol, while at rate $R=1$ the distortion is $16\cdot 2^{-2}=4$.

## Comparing curves and designing quantizers

Both curves satisfy the same operational meaning, but their distortion measures differ. Binary Hamming distortion counts a symbol error and its zero-rate threshold is $1/2$ for the fair source; squared-error distortion is continuous and its zero-rate threshold is the variance $\sigma^2$. Neither formula estimates the other. A quantizer designed for a bounded binary alphabet should be evaluated with Hamming distortion while a continuous Gaussian source under mean squared error uses the logarithmic Gaussian curve. High-rate quantization theory approximates any smooth source by $R\approx h(X)-\tfrac12\log_2(12D)$ under squared error, which differs from the Gaussian rate by the entropy gap constant.

## Derivation

For a fair binary source $H(X)=1$ and Fano's inequality bounds $H(X\mid\hat X)\le h_2(D)$ when the Hamming distortion is $D$, so $R(D)\ge 1-h_2(D)$; the binary symmetric test channel with crossover $D$ attains equality. Inverting $R=1-h_2(D)$ gives $D(R)=\tfrac12(1-\sqrt{1-2^{1-2R}})$. For a Gaussian source the test channel $X=\hat X+Z$ with error variance $D$ gives $R(D)=h(X)-\tfrac12\log_2(2\pi e D)=\tfrac12\log_2(\sigma^2/D)$, whose inverse is $D(R)=\sigma^2 2^{-2R}$.

## Worked example

Take the fair binary source at Hamming distortion $D=1/8$. The binary entropy is $h_2(1/8)=0.543564$ bits, so
$$R_{\mathrm{bin}}(1/8)=1-0.543564=0.456436\text{ bits per symbol}.$$
For a Gaussian source of variance 8 at squared-error distortion $D=1$ the rate is
$$R_{\mathrm{G}}(1)=\tfrac12\log_2 8=\tfrac12\cdot 3=1.5\text{ bits per symbol}.$$
Conversely at rate $R=1.5$ bits per symbol the Gaussian distortion is $D=8\cdot 2^{-3}=1$, matching the forward computation. At $D=1/4$ the fair binary source requires $1-h_2(1/4)=0.188722$ bits, showing that binary distortion near its threshold is cheap in rate.

## Counterexample

Applying the Gaussian entropy formula to a binary source gives inconsistent numbers. A fair binary variable with error probability $D=1/8$ under Hamming distortion has true rate 0.456436 bits, but if one substitutes variance $1/4$ and distortion $1/8$ into the Gaussian formula, one obtains $\tfrac12\log_2((1/4)/(1/8))=\tfrac12\log_2 2=0.5$ bits. The distortion measures and source geometries are different, so the mismatch is not a rounding error.

### Common mistake

A common mistake is to treat the two curves as interchangeable formulas for the same problem, or to plug a Hamming distortion into the Gaussian logarithm and vice versa. Another error is to forget that the fair binary curve stops at distortion $1/2$ while the Gaussian curve extends up to the source variance, and that biased binary sources have a lower maximum rate $h_2(p)$.

## Related concepts

This lesson builds on the rate-distortion function and quantization and leads to practical lossy codecs, source-channel separation with distortion and rate allocation.
