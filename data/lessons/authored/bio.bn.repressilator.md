# Feedback delays and the genetic repressilator

The repressilator is a synthetic gene circuit in which three repressor proteins form a cycle: each represses the next promoter in the ring. Negative feedback with an odd number of repressions can produce sustained oscillations when cooperativity and delay are large enough. The ring has a symmetric steady state whose stability depends on the loop gain and the time delay around the cycle.

## Model assumptions

In a three-gene repressilator let $m_i$ be the concentration of repressor $i$ for $i=1,2,3$. Gene $i+1$ is repressed by protein $i$ with Hill production $\frac{\alpha}{1+(m_i/K)^n}$ and linear degradation at rate $\delta$. A reduced symmetric model lumps mRNA synthesis and translation into one production term and can be written $\dot m_i=\frac{\alpha}{1+(m_{i-1}/K)^n}-\delta m_i$ with cyclic indices. Because each repression is negative, the product of three negative interactions is negative feedback. A delayed feedback approximation replaces the instantaneous Hill response by a loop gain $g$ and delay $\tau$, giving $\dot Y=-\delta Y-gY(t-\tau)$. Parameters are assumed identical for all three genes.

## Repressilator ring and Hill repression

In the symmetric repressilator each gene has the same production function $f(m)=\frac{\alpha}{1+(m/K)^n}$ evaluated at the upstream repressor. At the symmetric steady state $m_1=m_2=m_3=m^*$, so $\delta m^*=\frac{\alpha}{1+(m^*/K)^n}$. The transcriptional repression factor relative to maximal production is $\frac{1}{1+(m/K)^n}$, which falls from one at $m=0$ to one half at $m=K$ to zero as $m\to\infty$. The slope magnitude of the production function is $|f'(m)|=\frac{\alpha n (m/K)^{n-1}}{K[1+(m/K)^n]^2}$. At the half-repression point $m=K$ this simplifies to $|f'(K)|=\frac{\alpha n}{4K}$. The ring has odd length three, so small perturbations can propagate around the loop and return with reversed sign after a delay.

## Delay-induced oscillations

Linearize a symmetric delayed negative feedback model $\dot Y=-\delta Y-gY(t-\tau)$ around its steady state. Exponential solutions $Y=e^{\lambda t}$ satisfy the characteristic equation $\lambda+\delta+g e^{-\lambda\tau}=0$. To find a Hopf bifurcation set $\lambda=i\omega$ with $\omega>0$. Separating real and imaginary parts gives $\delta+g\cos(\omega\tau)=0$ and $\omega-g\sin(\omega\tau)=0$. Thus $\cos(\omega\tau)=-\delta/g$ and $\omega=\sqrt{g^2-\delta^2}$ with the requirement $g>\delta$ so that $\omega$ is real. The smallest positive delay satisfying the phase condition is $\tau_c=\frac{\arccos(-\delta/g)}{\sqrt{g^2-\delta^2}}$. For $\tau<\tau_c$ the steady state is stable; as $\tau$ increases past $\tau_c$ a pair of eigenvalues crosses the imaginary axis and a limit cycle emerges.

## Derivation

### Slope at half-repression

For a promoter with production $P(m)=\frac{\alpha}{1+(m/K)^n}$ the derivative is $P'(m)=-\frac{\alpha n (m/K)^{n-1}}{K[1+(m/K)^n]^2}$. At $m=K$ the factor $(m/K)^{n-1}=1$ and the denominator $[1+1]^2=4$, so $|P'(K)|=\frac{\alpha n}{4K}$. In units of concentration per time per concentration this slope determines the local loop gain when protein acts on the next promoter. In a repressilator, the product of the three local negative slopes around the ring determines the linear feedback strength; larger $\alpha$, larger Hill exponent $n$ or smaller $K$ all steepen the switch. For example doubling $\alpha$ doubles the local slope at half repression, while doubling $K$ halves it.

## Worked example

Take $\alpha=100$ per hour, $K=2$ concentration units and $n=3$. At $m=K=2$, production is $100/(1+1^3)=50$ per hour and the slope magnitude is $\alpha n/(4K)=100\cdot 3/(4\cdot 2)=37.5$ per hour per concentration unit. In the delayed feedback model with $g=2$ per hour and $\delta=1$ per hour, we have $g>\delta$ and $\omega=\sqrt{4-1}=\sqrt{3}\approx 1.732$ per hour. The phase angle is $\arccos(-\delta/g)=\arccos(-0.5)=2\pi/3\approx 2.094$ radians, so $\tau_c=2.094/1.732\approx 1.209$ hours. Delays shorter than about 1.21 hours are predicted to remain stable at these linearized parameters.

## Counterexample and limitations

The repressilator model ignores mRNA-protein timescale separation when it lumps them into one equation. In real circuits transcriptional delay is often minutes and protein degradation is slow, so the mapping from $\tau$ to molecular rates is not unique. The linear Hopf analysis predicts onset but not the amplitude or waveform of the oscillation; nonlinear saturation determines those. If the Hill coefficient is too low or production too weak, the symmetric steady state remains stable and the repressilator does not oscillate even with delay. Finally, noise can cause amplitude fluctuations and phase diffusion in a small-cell repressilator, so deterministic limit cycles overstate regularity.

### Common mistake

Students often write the delay characteristic equation as $\lambda+\delta+g e^{+\lambda\tau}=0$ with the wrong sign; for negative feedback the delayed term is $-gY(t-\tau)$ which yields $+g e^{-\lambda\tau}=0$ after substitution. They also forget the condition $g>\delta$; when $g\le\delta$ the feedback is too weak to overcome degradation and no Hopf frequency exists. Finally, they may call $\tau_c$ the period of oscillation; it is the critical delay for onset, while the oscillation period near onset is $2\pi/\omega$.

## Related concepts

This lesson builds on the genetic toggle switch and Hopf bifurcations. It connects to synthetic biology, circadian rhythms and feedback control in cells.
