# Lead and lag frequency-domain compensators

Lead and lag compensators are first-order filters used to reshape loop frequency response without adding plant states. A lead network places its zero closer to the origin than its pole, adding phase lead over a band and improving phase margin. A lag network places its pole closer to the origin than its zero, adding low-frequency gain to reduce steady-state error while preserving high-frequency phase.

## Definition

A real lead compensator has $C(s)=K\frac{s+z}{s+p}$ with $0<z<p$. Its pole lies farther left than its zero. The maximum phase lead occurs at $\omega_m=\sqrt{zp}$ and equals $\phi_{\max}=\arcsin((p-z)/(p+z))$, which is strictly between $0^\circ$ and $90^\circ$. A real lag compensator has $C(s)=K\frac{s+z}{s+p}$ with $0<p<z$, so its pole is closer to the origin. Its low-frequency gain is $C(0)=Kz/p$ and its high-frequency gain is $K$. A lag network introduces negative phase in the frequency band between pole and zero and is normally placed well below crossover so its high-frequency phase penalty is small.

## Maximum phase lead and center frequency

The phase of $s+z$ is positive and the phase of $s+p$ is negative for $s=j\omega$, with the zero leading and pole lagging. Their difference has a positive peak at the geometric mean $\omega_m=\sqrt{zp}$. The peak value is $\phi_{\max}=\arcsin((p-z)/(p+z))$. Widely separated zero and pole increase both the peak phase and the slope of the magnitude transition into the high-frequency region where the compensator gain returns toward $K$.

## Lead compensation in the loop

A designer adds lead phase near the desired gain crossover to raise phase margin without lowering low-frequency gain too much. Because a lead compensator has high-frequency gain $K$ and low-frequency gain $Kz/p<K$, it attenuates low frequencies slightly while rising in gain across the lead band. The net effect is to allow a higher crossover frequency and faster response, at the cost of amplifying high-frequency sensor noise and requiring additional actuator authority.

## Lag compensator low-frequency gain

For $0<p<z$, the lag compensator transfer function at DC is $C(0)=Kz/p$, which exceeds $K$ by the ratio $z/p$. Its decibel low-frequency gain is $20\log_{10}(z/p)$. At high frequency the gain approaches $K$, so relative to DC the lag network attenuates high frequencies. Designers place the lag pole and zero well below crossover so the phase lag occurs at low frequency where loop gain is already high, while the increased low-frequency gain reduces steady-state error.

## Derivation

Write $C(j\omega)=\frac{z+j\omega}{p+j\omega}$ and note that its phase is $\arctan(\omega/z)-\arctan(\omega/p)$. Differentiate with respect to $\omega$ and set the derivative to zero: the resulting condition is $\omega^2=zp$, giving the geometric mean center frequency. At that frequency the tangent of the phase difference simplifies to $(p-z)/(2\sqrt{pz})$ and the sine of the phase equals $(p-z)/(p+z)$, producing the arcsine formula. For the lag network the ratio of DC gain to high-frequency gain is $z/p$, obtained by setting $s=0$ and taking the $s\to\infty$ limit.

## Worked example

For a lead compensator $C(s)=(s+1)/(s+5)$, the maximum phase lead is $\arcsin((5-1)/(5+1))=\arcsin(2/3)\approx41.81^\circ$, attained at $\omega_m=\sqrt{1\times5}\approx2.24$ rad/s. For a lag compensator $C(s)=(s+8)/(s+2)$ with zero farther from the origin than pole, the DC gain is $8/2=4$ and in decibels is $20\log_{10}4\approx12.04$ dB.

## Counterexample

Lead phase does not increase without bound by making the pole arbitrarily far from the zero. As $p/z\to\infty$, the ratio $(p-z)/(p+z)=(p/z-1)/(p/z+1)$ tends to one and the maximum lead angle tends to $90^\circ$ from below. A single real lead network can never provide $90^\circ$ or more of phase lead, so large phase deficits require a higher-order lead design.

### Common mistake

A common mistake is to swap the zero and pole positions of lead and lag networks, turning the desired phase lead into lag or vice versa. Another is to place a lag compensator near crossover, where its negative phase reduces the phase margin even though low-frequency error improves. Also remember that the DC gain formula of a lag network is $z/p$ for $0<p<z$, not $p/z$.

## Related concepts

This lesson builds on Gain margin, phase margin and robustness and Bode magnitude and phase asymptotes. It prepares PID control architecture and tuning tradeoffs and Time delays and right-half-plane zero limitations.
