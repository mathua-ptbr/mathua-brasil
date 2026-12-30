# Linearity, time invariance and memory

System properties such as linearity, time invariance and memory determine which analysis tools apply. LTI systems admit convolution and frequency-domain descriptions, while nonlinear or time-varying systems require other methods. Check superposition and shifted responses directly before assuming a system is LTI.

## Definition

A system $T$ maps an input signal $x$ to an output $y=T\{x\}$. It is linear when $T\{ax_1+bx_2\}=aT\{x_1\}+bT\{x_2\}$ for all signals and scalars $a,b$. It is time-invariant when shifting the input by $t_0$ shifts the output by the same amount: if $T\{x(t)\}=y(t)$ then $T\{x(t-t_0)\}=y(t-t_0)$. A system is LTI when both properties hold. It is memoryless when $y(t)$ depends only on $x(t)$ at the same instant. A causal discrete FIR filter of length $M$ uses $x[n]$ through $x[n-M+1]$ and therefore has finite memory spanning $M-1$ samples.

## Superposition for linear systems

Linearity combines two parts: additivity $T\{x_1+x_2\}=T\{x_1\}+T\{x_2\}$ and homogeneity $T\{ax\}=aT\{x\}$. A zero-input response must be zero for a linear system with zero initial state. If the response at time $T$ to $x_1$ is $y_1$ and to $x_2$ is $y_2$, then the response to $c_1x_1+c_2x_2$ is $c_1y_1+c_2y_2$ at the same time, including negative coefficients.

## Time invariance and shifted responses

Time invariance means the system rule does not depend on the absolute clock time. If $y_1(t)$ is the response to $x_1(t)$, then the response to $x_2(t)=x_1(t-T_s)$ is $y_1(t-T_s)$. Evaluating at a later time $T$ therefore requires evaluating the original response at $T-T_s$. A time-varying system such as a multiplier by $t$ violates this rule because its gain changes with absolute time.

## Memoryless versus memory systems

A memoryless system at time $n$ depends only on $x[n]$ at that sample. A tapped delay system $y[n]=h[0]x[n]+h[1]x[n-1]+h[2]x[n-2]$ stores the two previous inputs and has memory length two. Memory length is counted from the oldest input sample to the present one, so a three-tap causal FIR filter spans three samples and two delays.

## Derivation

For an LTI system with impulse response $h$, the output is the superposition integral $y(t)=\int h(\tau)x(t-\tau)\,d\tau$. Linearity pulls scalar coefficients outside the integral. Time invariance allows the response to an impulse at time $\tau$ to be written as $h(t-\tau)$ rather than a separate kernel $h(t,\tau)$. Restricting the convolution sum to a finite set of delays produces the FIR readout formula and fixes the memory length.

## Worked example

An LTI system has $y_1(T)=5$ for input $x_1$ and $y_2(T)=-2$ for input $x_2$. By linearity, the response to $3x_1-2x_2$ at time $T$ is $3(5)-2(-2)=15+4=19$. If the unshifted response is $y_1(t)=4t^2-3$, then the response to $x_1(t-5)$ at $t=8$ is $y_1(8-5)=4(3)^2-3=33$. For the causal FIR filter $y[n]=2x[n]-x[n-1]+3x[n-2]$ with $x[10]=4$, $x[9]=-2$ and $x[8]=5$, the output is $2(4)-1(-2)+3(5)=8+2+15=25$.

## Counterexample

The system $y(t)=tx(t)$ is linear because multiplication by the fixed number $t$ is homogeneous and additive at each $t$. It is not time-invariant: the response to $x(t-1)$ is $tx(t-1)$, whereas shifting the original response $y(t)=tx(t)$ by one second gives $(t-1)x(t-1)$. The two responses differ for every nonzero input, so linearity alone does not imply time invariance.

### Common mistake

Students often test only homogeneity with one input, or assume every linear system is time-invariant. A second common mistake is confusing memory length with impulse-response support: a system with three nonzero taps has two delays of memory, not three. Checking both superposition and a shifted input catches these errors.

## Related concepts

This lesson builds on Unit impulse, unit step and sifting property. It prepares Discrete-time convolution sums, Causality and impulse-response support and Series, parallel and feedback LTI interconnections.
