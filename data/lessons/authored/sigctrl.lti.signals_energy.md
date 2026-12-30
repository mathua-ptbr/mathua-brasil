# Continuous and discrete signals, energy and power

Signals are classified by time domain and by whether their energy or average power is finite. Energy measures the total squared amplitude accumulated over all time, while average power measures the long-run rate of energy delivery. Distinguishing the two prevents applying finite-energy formulas to persistent periodic waveforms.

## Definition

A continuous-time signal is a function $x:\mathbb{R}\to\mathbb{C}$ and a discrete-time signal is a sequence $x:\mathbb{Z}\to\mathbb{C}$. A continuous signal has total energy $E=\int_{-\infty}^{\infty}|x(t)|^2\,dt$ when the improper integral converges. Its average power is $P=\lim_{T\to\infty}\frac{1}{2T}\int_{-T}^{T}|x(t)|^2\,dt$ when the limit exists. A discrete signal has energy $E=\sum_{n=-\infty}^{\infty}|x[n]|^2$ and average power $P=\lim_{N\to\infty}\frac{1}{2N+1}\sum_{n=-N}^{N}|x[n]|^2$. A signal is an energy signal when $0<E<\infty$ and a power signal when $0<P<\infty$ with $E=\infty$.

## Energy of decaying exponentials and geometric sequences

For a causal continuous exponential $x(t)=Ae^{-at}u(t)$ with $a>0$, the signal is zero for $t<0$ and the energy is $E=\int_0^{\infty}A^2e^{-2at}\,dt=A^2/(2a)$. For a causal discrete geometric sequence $x[n]=Ar^nu[n]$ with $0<r<1$, the energy is $E=\sum_{n=0}^{\infty}A^2r^{2n}=A^2/(1-r^2)$. Both formulas require decay; setting $a=0$ or $r=1$ makes the series diverge.

## Average power of periodic signals

For a periodic signal $x(t)=D+A\cos(\omega t+\phi)$ with period $2\pi/\omega$, the DC component has mean square $D^2$ and the sinusoid has mean square $A^2/2$. The cross term averages to zero over a period, so the average power is $P=D^2+A^2/2$. The phase $\phi$ does not change the average power because shifting a cosine preserves its mean square.

## Energy and power classification

An isolated pulse such as $Ae^{-at}u(t)$ has finite energy and average power zero, because the fixed energy is spread over an unbounded time interval. A periodic waveform such as $D+A\cos(\omega t+\phi)$ has infinite energy and finite nonzero average power. Some signals belong to neither class: $x(t)=t^{-1/4}u(t-1)$ has divergent energy and average power tending to zero, which shows that infinite energy does not imply positive average power.

## Derivation

For the causal exponential, substitute $|x(t)|^2=A^2e^{-2at}$ on $t\ge0$ and integrate to get $A^2[-e^{-2at}/(2a)]_0^{\infty}=A^2/(2a)$. The discrete geometric sum is a ratio-$r^2$ series with first term $A^2$, so it converges to $A^2/(1-r^2)$ precisely when $r^2<1$. For the periodic signal, write $x=D+A\cos\theta$ and expand $|x|^2=D^2+2DA\cos\theta+A^2\cos^2\theta$. Over one period the cosine term averages to zero and $\cos^2\theta$ averages to $1/2$.

## Worked example

Consider $x(t)=6e^{-4t}u(t)$. Its energy is $36/(2\times4)=4.5$. For $y[n]=3(0.5)^nu[n]$, the energy is $9/(1-0.25)=12$. For $z(t)=2+5\cos(3t+\pi/4)$, the average power is $2^2+5^2/2=4+12.5=16.5$.

## Counterexample

The unit step $x(t)=u(t)$ is sometimes fed into the exponential energy formula with $a=0$. The integral $\int_0^{\infty}1\,dt$ diverges, so the finite-energy conclusion fails. Instead $u(t)$ has infinite energy and average power $1/2$ under the symmetric limit; it is a power signal rather than an energy signal.

### Common mistake

A common mistake is to use $A^2/(2a)$ for a two-sided signal $Ae^{-a|t|}$. That two-sided signal integrates over both $t\ge0$ and $t<0$, giving $E=A^2/a$, exactly twice the causal value. Always check whether the signal is multiplied by $u(t)$ or extends over both time directions.

## Related concepts

This lesson builds on Definite integrals and area and Modulus of a complex number. It prepares Unit impulse, unit step and sifting property and BIBO stability and absolute summability.
