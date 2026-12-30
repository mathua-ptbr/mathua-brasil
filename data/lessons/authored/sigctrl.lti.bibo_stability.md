# BIBO stability and absolute summability

Bounded-input bounded-output stability asks whether every bounded input yields a bounded output. For LTI systems the answer is completely characterized by integrability or summability of the impulse response. The resulting finite gain bound is the $L^1$ or absolute-sum norm of the impulse response.

## Definition

An LTI system is BIBO stable when there exists $M<\infty$ such that $|x(t)|\le M$ for all $t$ implies $|y(t)|\le M_y<\infty$ for all $t$. For a continuous-time LTI system with impulse response $h$, BIBO stability is equivalent to $\int_{-\infty}^{\infty}|h(t)|\,dt<\infty$. For a discrete-time LTI system it is equivalent to $\sum_{n=-\infty}^{\infty}|h[n]|<\infty$. The output bound is $|y(t)|\le M\int|h|$ or $|y[n]|\le M\sum|h|$, and the integral or sum is called the BIBO gain bound.

## Absolute integrability for continuous systems

For a causal exponential $h(t)=Ae^{-at}u(t)$ with $a>0$, the absolute integral is $\int_0^{\infty}Ae^{-at}\,dt=A/a$. This finite value bounds the amplitude of the response to any bounded input. If $a=0$ the integral diverges and the causal system accumulates a constant input into an unbounded ramp.

## Absolute summability for geometric responses

For $h[n]=Ar^nu[n]$ with $0<r<1$, the absolute sum is $A/(1-r)$. For a two-sided geometric sequence $h[n]=Ar^{|n|}$, the absolute sum includes both tails and equals $A(1+r)/(1-r)$. These formulas agree with the continuous-time $L^1$ test applied to a sampled exponential only when the discrete ratio lies strictly between zero and one.

## Relating poles to bounded-input gain

For a causal rational continuous-time system, BIBO stability requires every pole to lie strictly in the left half-plane; for a causal rational discrete system, every pole must lie strictly inside the unit circle. A pole on the imaginary axis or unit circle produces a nondecaying impulse-response component whose absolute integral or sum diverges. The pole condition is equivalent to the absolute integrability or summability test for causal systems.

## Derivation

For a bounded input $|x(t)|\le M$, the convolution inequality gives $|y(t)|\le M\int|h(\tau)|\,d\tau$, so absolute integrability is sufficient. For necessity, choose the bounded input $x(t)=\operatorname{sgn}(h(-t))$ on a large interval beyond the desired output time; then $y(0)$ accumulates $\int|h|$, which becomes unbounded if the integral diverges. The discrete argument is identical with a sum. For a causal geometric sequence, summing $A\sum r^n$ gives $A/(1-r)$ when $r<1$.

## Worked example

For $h(t)=6e^{-3t}u(t)$, the $L^1$ norm is $6/3=2.00$, so a unit-amplitude sinusoidal input can produce at most magnitude two in the worst phase. For $h[n]=8(0.75)^nu[n]$, the absolute sum is $8/(1-0.75)=32$. For $h[n]=4(0.8)^{|n|}$, the absolute sum is $4(1+0.8)/(1-0.8)=4(1.8)/0.2=36$. All three systems are BIBO stable.

## Counterexample

The causal impulse response $h(t)=u(t-1)$ is bounded pointwise because it equals one after $t=1$. Nevertheless its absolute integral is infinite, and a unit step input produces the unbounded ramp $y(t)=\max(0,t-1)$. Boundedness of $h$ alone does not imply BIBO stability; absolute integrability is the correct criterion.

### Common mistake

A common error is to test only whether the impulse response stays finite as $t\to\infty$ or to check only one side of a two-sided sequence. Another mistake is to declare a discrete system stable at $|r|=1$; at $r=1$ the impulse response is constant and the absolute sum diverges. Always evaluate the sign-stripped integral or sum over the full support.

## Related concepts

This lesson builds on Causality and impulse-response support and Positive-term series convergence. It prepares Bilateral Laplace transform and regions of convergence and Z-transform and discrete regions of convergence.
