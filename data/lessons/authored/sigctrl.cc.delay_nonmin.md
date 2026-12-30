# Time delays and right-half-plane zero limitations

Time delays and right-half-plane zeros are nonminimum-phase effects: they add phase lag that cannot be removed by ordinary magnitude shaping. A pure delay leaves magnitude unchanged while accumulating phase proportional to frequency. Right-half-plane zeros, including Padé approximations of delays, cause inverse initial response and limit achievable bandwidth.

## Definition

A pure time delay of $T_d>0$ has transfer function $e^{-sT_d}$ and magnitude one at every frequency. At frequency $f$ or angular frequency $\omega=2\pi f$, its phase is $-2\pi fT_d$ radians or $-360^\circ fT_d$ degrees. A first-order Padé approximation is $e^{-sT_d}\approx\frac{1-sT_d/2}{1+sT_d/2}$, which introduces a right-half-plane zero at $s=2/T_d$ and a left-half-plane pole at $s=-2/T_d$. A real right-half-plane zero factor $(1-s/z)$ with $z>0$ has magnitude $\sqrt{1+(\omega/z)^2}$ like a left-half-plane zero but contributes phase $-\arctan(\omega/z)$ rather than $+\arctan(\omega/z)$.

## Delay phase lag

The Fourier transform time-shift property multiplies the spectrum by $e^{-j\omega T_d}$, so a pure delay adds phase lag $-360^\circ f T_d$ when $T_d$ is in the same time unit as the inverse of $f$. For $T_d=20$ ms and $f=25$ Hz, the lag is $360\times25\times0.020=180^\circ$. Unlike a rational pole, the delay phase keeps decreasing linearly without bound as frequency rises.

## Phase margin loss and delay margin

If an undelayed loop has phase margin $\mathrm{PM}_0$ degrees at gain crossover frequency $f$ in hertz, adding a delay $T_d$ reduces the margin by $360^\circ f T_d$ degrees. The remaining phase margin is $\mathrm{PM}_0-360^\circ fT_d$. The delay at which the remaining margin reaches zero is the delay margin $\tau_{\max}=\mathrm{PM}_{0,\mathrm{rad}}/\omega_{gc}$. A negative remaining margin indicates that the delayed loop has already crossed the stability boundary near that crossover.

## Right-half-plane zero phase lag

Evaluate the factor $1-s/z$ at $s=j\omega$ to get $1-j\omega/z$, whose phase is $-\arctan(\omega/z)$. At $\omega=z$ the phase is $-45^\circ$ and as frequency grows it approaches $-90^\circ$. In the time domain a right-half-plane zero causes an initial output response in the direction opposite to the final steady change when a step is applied, a phenomenon called inverse response. This undershoot cannot be removed by feedback without sacrificing speed or requiring large control effort.

## Derivation

The time-shift property follows by substituting $t'=t-T_d$ in the Fourier integral: $\int x(t-T_d)e^{-j\omega t}\,dt=e^{-j\omega T_d}X(\omega)$. The exponential has modulus one and phase $-\omega T_d$, giving the degree formula after converting $\omega=2\pi f$ and multiplying by $180/\pi$. Expanding $e^{-sT_d}$ and matching the first-order rational form yields the Padé numerator $1-sT_d/2$, whose zero at $2/T_d>0$ lies in the right half-plane. For the zero factor, $|1-j\omega/z|=\sqrt{1+(\omega/z)^2}$ and its argument is the negative arctangent.

## Worked example

A delay $T_d=20$ ms at frequency 25 Hz gives phase $-360\times25\times0.020=-180.00^\circ$. If an undelayed loop has phase margin $50^\circ$ at 10 Hz and a 5 ms delay is added, the lag is $360\times10\times0.005=18^\circ$, leaving $50-18=32.00^\circ$ of phase margin. A right-half-plane zero with $z=4$ at $\omega=3$ rad/s has phase $-\arctan(3/4)\approx-36.87^\circ$.

## Counterexample

A first-order rational approximation $1/(1+sT_d)$ is sometimes used for a delay because it matches the magnitude rolloff near low frequency. However its phase tends to $-90^\circ$ as frequency grows while the true delay phase tends to negative infinity. At high enough frequency or high enough loop gain, the true delayed loop accumulates an extra $-180^\circ$ of phase that the first-order rational model never predicts, so the model can declare a loop stable when the real delayed loop is unstable.

### Common mistake

The usual errors are to forget converting milliseconds to seconds in $360 f T_d$ and to think a time delay changes magnitude or can be canceled by a left-half-plane zero. Another common mistake is to treat a right-half-plane zero as if it contributed phase lead; its magnitude matches a left-half-plane zero but its phase is negative, so it consumes rather than adds phase margin. Finally, inverse response cannot be eliminated by simply increasing gain without checking bandwidth limitations.

## Related concepts

This lesson builds on Gain margin, phase margin and robustness and Minimum-phase and all-pass systems. It prepares PID control architecture and tuning tradeoffs and Kalman-Bucy filtering, LQG and H-infinity robustness.
