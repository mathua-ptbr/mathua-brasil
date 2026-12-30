# Uniform quantization and differential entropy limit

Quantizing a continuous variable to a discrete grid produces a discrete entropy that grows as the grid gets finer. The growth rate is exactly $-\log_2\Delta$, which links differential entropy to discrete coding rates and quantizer distortion.

## Uniform quantization and the differential entropy limit

A uniform scalar quantizer with step size $\Delta>0$ partitions the real line into intervals $[k\Delta,(k+1)\Delta)$ and represents each interval by one reconstruction value. The quantized variable $X^{\Delta}$ has probability masses $p_k=\int_{k\Delta}^{(k+1)\Delta}f(x)\,dx$. For a density $f$ that is Riemann integrable on its support the Riemann sum identity gives
$$H(X^{\Delta})+\log_2\Delta\longrightarrow h(X)$$
as $\Delta\to 0$ provided the entropy integral converges. Equivalently $H(X^{\Delta})\approx h(X)-\log_2\Delta$ for small step size.

## Quantizer error and step size

If the reconstruction value is the midpoint of each bin and the source density is smooth over a bin, the quantization error $e=X-X^{\Delta}$ is approximately uniform on $[-\Delta/2,\Delta/2]$. Its mean is zero and its mean squared error is
$$\mathbb E[e^2]\approx\frac1{\Delta}\int_{-\Delta/2}^{\Delta/2}t^2\,dt=\frac{\Delta^2}{12}.$$
This high-resolution approximation improves as the number of levels increases. For a source with bounded range $R$ and $N$ equal bins the step is $\Delta=R/N$ and the distortion scales as $R^2/(12N^2)$.

## Rate and resolution of scalar quantizers

A uniform quantizer with $N$ reconstruction levels carries at most $\log_2 N$ bits per sample if the level is encoded with a fixed-length prefix code. Increasing resolution by one bit doubles $N$ and halves $\Delta$, reducing distortion by a factor of four or about 6.02 dB. The high-resolution approximation $H(X^{\Delta})\approx h(X)+\log_2(1/\Delta)$ says that finer grids have larger discrete entropy because the same continuous uncertainty is spread over more cells.

## Derivation

A uniform quantizer with step $\Delta$ maps the density $f$ to masses $p_k=\int_{k\Delta}^{(k+1)\Delta}f(x)\,dx$. For small $\Delta$, $p_k\approx f(x_k)\Delta$, so
$$H(X^{\Delta})=-\sum_k p_k\log_2 p_k\approx-\sum_k f(x_k)\Delta\log_2(f(x_k)\Delta)\longrightarrow h(X)+\log_2\frac1\Delta.$$
With midpoint reconstruction the error is approximately uniform on $[-\Delta/2,\Delta/2]$, so $\mathbb E[e^2]\approx\Delta^2/12$; $N$ bins on a range $R$ give $\Delta=R/N$ and distortion $R^2/(12N^2)$.

## Worked example

Let a continuous source have differential entropy $h(X)=6$ bits and be quantized with step $\Delta=2^{-3}=1/8$. The approximation gives
$$H(X^{\Delta})\approx h(X)+\log_2\frac1{\Delta}=6+\log_2 8=6+3=9\text{ bits}.$$
The quantization error for a mid-point uniform quantizer with this step has mean squared error $\Delta^2/12=(1/64)/12=1/768\approx 0.001302$. A quantizer with $N=256$ levels has binary rate $\log_2 256=8$ bits per sample. If the source range is $R=4$ and $N=256$, the step is $4/256=1/64=0.015625$ and the high-resolution distortion is $(1/64)^2/12\approx 0.0000203$.

## Counterexample

The approximation $H(X^{\Delta})\approx h(X)-\log_2\Delta$ fails for coarse grids. Let $X$ be uniform on $[0,1]$, so $h(X)=0$ bits, and choose $\Delta=2$. The grid has at most one occupied bin, so $H(X^{\Delta})=0$ bits, whereas the formula would predict $h-\log_2 2=-1$ bit, which is impossible for a discrete entropy. The asymptotic identity requires $\Delta$ small relative to the scale over which the density varies and the entropy integral finite.

### Common mistake

A common mistake is to reverse the sign and claim that finer quantization decreases discrete entropy because the differential entropy is fixed. In fact smaller $\Delta$ increases $H(X^{\Delta})$ roughly like $\log_2(1/\Delta)$ while the quantization error decreases quadratically in $\Delta$. Another error is to use the high-resolution MSE formula for coarse quantizers with large overload or granular error.

## Related concepts

This lesson builds on differential entropy and leads to rate-distortion theory, scalar quantizer design and the discrete approximation of continuous sources.
