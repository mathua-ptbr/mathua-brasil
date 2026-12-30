# Power-bandwidth tradeoff and Shannon limit

Communication systems trade bandwidth for energy efficiency. The Shannon-Hartley theorem yields a minimum energy per bit when bandwidth is unlimited and shows how spectral efficiency and required energy per bit move in opposite directions.

## Bandwidth expansion and Eb/N0

Let $R$ be the bit rate in bits per second, $W$ the bandwidth in hertz, $E_b$ the energy per bit and $N_0/2$ the noise power spectral density. The noise power is $N=N_0W$ and the signal power is $S=E_bR$. Define spectral efficiency $r=R/W$ and bandwidth expansion factor $b=W/R=1/r$. The Shannon-Hartley theorem $R\le W\log_2(1+S/N)$ becomes
$$r\le\log_2\left(1+\frac{E_b}{N_0}r\right).$$
At equality the required energy per bit satisfies
$$\frac{E_b}{N_0}=\frac{2^r-1}{r}=b\left(2^{1/b}-1\right).$$

## The infinite-bandwidth Shannon limit

For fixed bit rate and energy per bit, increasing bandwidth $b\to\infty$ makes $2^{1/b}-1=\frac{\ln2}{b}+O(1/b^2)$ and therefore
$$\lim_{b\to\infty} b\left(2^{1/b}-1\right)=\ln 2\approx 0.693147.$$
In decibels this is $10\log_{10}(\ln 2)\approx -1.591\text{ dB}$. This is the Shannon limit: no reliable communication scheme can operate below $E_b/N_0=\ln 2$ linear no matter how much bandwidth is available. The limit is approached from above as bandwidth grows, so at finite bandwidth the required energy per bit is strictly larger than $\ln 2$.

## Energy efficiency versus spectral efficiency

At small spectral efficiency $r\to 0$ the required $E_b/N_0$ approaches $\ln 2$, which is energy-efficient but uses enormous bandwidth. At $r=1$ bit per second per hertz the required $E_b/N_0$ is $(2^1-1)/1=1$, which is 0 dB. To get $r=2$ bits per second per hertz requires $(2^2-1)/2=1.5$, about 1.761 dB. Increasing spectral efficiency above one therefore costs exponential energy per bit. The tradeoff is a universal bound on any reliable coding scheme over an AWGN channel.

## Derivation

Set $r=R/W$, $N=N_0W$ and $S=E_bR$. Shannon-Hartley gives $R\le W\log_2(1+S/N)$, which divides by $W$ to yield $r\le\log_2(1+(E_b/N_0)r)$. Solving equality for $E_b/N_0$ gives $(2^r-1)/r$, and substituting $b=1/r$ gives $b(2^{1/b}-1)$. As $b\to\infty$, $2^{1/b}-1=(\ln2)/b+O(b^{-2})$, so the product tends to $\ln2$ from above and hence $E_b/N_0\ge\ln2$.

## Worked example

Take bandwidth expansion factor $b=4$, so each bit is spread over four hertz of bandwidth. The required energy per bit is
$$\frac{E_b}{N_0}=4\left(2^{1/4}-1\right)=4(1.189207-1)=0.756828,$$
which is $-1.210$ dB. The gap above the Shannon limit is $0.756828-\ln 2=0.756828-0.693147=0.063681$ in linear units. At spectral efficiency $r=2$ bits per second per hertz the required linear ratio is $(2^2-1)/2=1.5$, which equals $10\log_{10}1.5=1.760913$ dB. These values show the rapid energy penalty when pushing spectral efficiency above one bit per second per hertz.

## Counterexample

The Shannon limit is not 0 dB or 1 linear. The 0 dB point corresponds to spectral efficiency $r=1$ bit per second per hertz where $(2^1-1)/1=1$. Using the infinite-bandwidth limit at finite spectral efficiency underestimates the required energy; for example at $r=2$ the actual minimum is 1.5 linear or 1.761 dB, not $-1.591$ dB. Conversely one cannot achieve negative decibels below $-1.591$ dB by adding more bandwidth.

### Common mistake

A common mistake is to use $2^r$ in place of $2^r-1$ when inverting the capacity equation. Another error is to state that infinite bandwidth makes $E_b/N_0$ tend to zero; it tends to $\ln 2$ because noise power grows proportionally to bandwidth. Finally spectral efficiency $r$ is bits per second per hertz and must not be confused with total rate in bits per second.

## Related concepts

This lesson builds on Shannon-Hartley and AWGN capacity and connects to coding bounds and link-budget analysis.
