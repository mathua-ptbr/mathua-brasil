# Colored Gaussian noise and spectral water-filling

When Gaussian noise is not white its power spectral density varies across frequency. Splitting the band into narrow subchannels turns colored noise into a parallel Gaussian channel whose optimal power allocation is spectral water-filling.

## Colored noise as parallel subchannels

A discrete-time Gaussian channel with colored noise has a noise covariance matrix whose eigenvalues represent variances in orthogonal frequency or Karhunen-Loeve modes. Equivalently a continuous-time channel with noise power spectral density $S_N(f)$ can be approximated by dividing the band into small bins of width $\Delta f$, each behaving as an independent Gaussian subchannel with noise variance $N_i\approx S_N(f_i)\Delta f$. The transmitted power density $S_X(f)$ integrates to total power $P$ over the band and the capacity in bits per second is
$$C=\int_{W}\log_2\left(1+\frac{S_X(f)}{S_N(f)}\right)df$$
for a real baseband channel with appropriate factor accounting for one- and two-sided spectra.

## Spectral water-filling

Maximizing the integral subject to $\int S_X(f)df\le P$ and $S_X(f)\ge0$ gives the water-filling power spectral density
$$S_X(f)=(\nu-S_N(f))^+$$
with $\nu$ chosen so that the positive part integrates to $P$. Frequencies where $S_N(f)\ge\nu$ receive no power. In the sampled approximation with noise variances $N_1,\dots,N_m$ the allocation is $P_i=(\nu-N_i)^+$ exactly as in parallel Gaussian water-filling. When $S_N(f)$ is constant (white noise) the active frequencies all receive equal power density and the water-filling allocation is flat.

## White versus colored noise examples

For three subchannels with noise variances $N=(1,2,3)$ and total power $P=6$ all three are active because the water level $\nu=(P+\sum N_i)/3=4$ exceeds the largest noise variance 3. The allocations are $P=(3,2,1)$ and capacity is 1.707519 bits per use. If $P$ is small some subchannels are inactive, for example with $N=(1,3)$ and $P=1$ the noise variance 3 is above the water level and all power goes to the quieter channel. Treating the noise as white with average variance underestimates the benefit of favoring quiet bands.

## Derivation

Divide the band into narrow bins of width $df$ in which the noise is approximately flat with variance $N_i\approx S_N(f_i)\,df$. Applying the parallel Gaussian capacity formula and letting $df\to0$ gives $C=\int_W\log_2(1+S_X(f)/S_N(f))\,df$. Maximizing subject to $S_X(f)\ge0$ and $\int_W S_X(f)\,df\le P$ has the Lagrangian condition $1/(S_N(f)+S_X(f))=1/\nu$ on active frequencies, so $S_X(f)=(\nu-S_N(f))^+$ with $\nu$ chosen so the positive part integrates to $P$. Frequencies with $S_N(f)\ge\nu$ are assigned zero power.

## Worked example

Take three parallel colored-noise subchannels with variances $N_1=1$, $N_2=2$, $N_3=3$ and total power $P=6$. The water level is
$$\nu=\frac{P+N_1+N_2+N_3}{3}=\frac{6+1+2+3}{3}=\frac{12}{3}=4.$$
Since $4>3$ all three channels are active with powers $P_1=3$, $P_2=2$, $P_3=1$. The capacity is
$$C=\tfrac12\log_2\left(1+\frac31\right)+\tfrac12\log_2\left(1+\frac22\right)+\tfrac12\log_2\left(1+\frac13\right)=\tfrac12\log_2 4+\tfrac12\log_2 2+\tfrac12\log_2\frac43.$$
Numerically this is $1+0.5+0.207519=1.707519$ bits per use. For comparison, equal powers $P_i=2$ give $\tfrac12(\log_2 3+\log_2 2+\log_2 5/3)=1.660964$ bits, lower by 0.046555 bits per use.

## Counterexample

Using the average noise variance as if the noise were white is not optimal. For $N=(1,2,3)$ and $P=6$ the average noise variance is 2, and allocating $P_i=2$ per subchannel based on that average gives capacity 1.660964 bits per use. The true water-filling capacity is 1.707519 bits per use. Conversely, pretending that all bands are as quiet as the best band would overestimate capacity and assign impossible simultaneous power to every frequency.

### Common mistake

A common mistake is to allocate power uniformly across frequency regardless of the noise spectral density, or to treat colored noise capacity as equal to the white-noise Shannon-Hartley formula with average noise power. Another error is to ignore the inactive-band condition $(\nu-N_i)^+$, which can produce negative power allocations when some subchannels are very noisy.

## Related concepts

This lesson builds on parallel Gaussian channels and leads to MIMO capacity via eigenmode decomposition and practical multicarrier power loading.
