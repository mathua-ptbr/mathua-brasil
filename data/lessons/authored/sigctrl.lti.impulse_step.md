# Unit impulse, unit step and sifting property

The unit impulse and unit step are the two elementary distributions that encode switching and sampling in signal processing. The impulse has unit area concentrated at a point and acts on a test function by sampling its value. The step switches on at a given time and integrates to a ramp, which connects derivative and convolution formulas.

## Definition

The continuous unit step is $u(t)=0$ for $t<0$ and $u(t)=1$ for $t>0$, with the value at $t=0$ fixed by convention or left unspecified. The Dirac impulse $\delta(t)$ is defined by $\int_{-\infty}^{\infty}\phi(t)\delta(t)\,dt=\phi(0)$ for every continuous test function $\phi$ at the origin and by support at $t=0$. Shifted impulses obey $\int\phi(t)\delta(t-t_0)\,dt=\phi(t_0)$ and $\int\phi(t)\delta(at-t_0)\,dt=\phi(t_0/a)/|a|$ for $a\neq0$. The discrete unit impulse is $\delta[n]=1$ at $n=0$ and zero elsewhere, and the discrete unit step is $u[n]=1$ for $n\ge0$ and zero for $n<0$.

## Sifting and sampled integrals

The sifting property turns an integral against $\delta(t-t_0)$ into evaluation of the test function at $t=t_0$. For a polynomial such as $p(t)=at^2+bt+c$, the integral over all time is simply $p(t_0)$. For a scaled argument $\delta(at-t_0)$, first rewrite it as $\delta(t-t_0/a)/|a|$ and then evaluate at $t_0/a$ with the extra factor $1/|a|$.

## Steps, impulses and integration

In the distributional sense the derivative of $u(t)$ is $\delta(t)$, and $\int_{-\infty}^{T}\delta(t-t_0)\,dt=u(T-t_0)$ for $t_0\neq T$. A signal composed of a step of height $A$ and an impulse of weight $B$ at $t_0$ integrates to $AT+B$ at any endpoint $T>t_0$. In discrete time, accumulating a block of height $A$ of length $M$ plus an impulse of weight $B$ gives $AM+B$ once the upper limit reaches the whole support.

## Causality and initial-value conventions

The step and impulse are causal distributions because their support lies on $t\ge0$ or $n\ge0$. Different textbooks assign different values to $u(0)$, and the value at a single point does not change any integral. The practical test for a causal impulse response is that it vanishes for negative time, not that it has a particular value at the origin.

## Derivation

Approximate $\delta(t)$ by narrow rectangular pulses of height $1/\epsilon$ and width $\epsilon$ centered at zero. Integrating a continuous function $\phi(t)$ against this pulse gives the average of $\phi$ over an interval of width $\epsilon$, which tends to $\phi(0)$ as $\epsilon\to0^+$. A change of variable $u=at$ in $\int\phi(t)\delta(at-t_0)\,dt$ produces the Jacobian factor $1/|a|$ and places the sample at $t=t_0/a$. Integrating $\delta(t-t_0)$ from $-\infty$ to $T$ accumulates zero until the impulse enters the interval and then one unit thereafter, which is the shifted unit step.

## Worked example

Evaluate $\int_{-\infty}^{\infty}(3t^2-2t+1)\delta(t-4)\,dt$. Sifting samples the polynomial at $t=4$, giving $3(16)-2(4)+1=48-8+1=41$. Next, for $x(t)=4u(t)+5\delta(t-2)$, integrate from $-\infty$ to 7: the step contributes $4\times7=28$ and the impulse contributes 5, so the total is 33. In discrete time, $x[k]=2$ on $0\le k\le4$ plus $3\delta[k-2]$ has accumulated sum $2\times5+3=13$ at any upper index at least four.

## Counterexample

A tempting claim is $\int f(t)\delta(2t-4)\,dt=f(4)$. The scaled impulse satisfies $\delta(2t-4)=\delta(t-2)/2$, so the integral equals $f(2)/2$. For $f(t)=t^2$ the true value is 2 while the naive evaluation at $t=4$ gives 16, showing that ignoring the scale factor is invalid.

### Common mistake

The most common error is dropping the $1/|a|$ factor when the impulse argument is scaled, or flipping the sign of the impulse weight when moving it across an integral. Another error is treating $\delta(t)$ as an ordinary function with value infinity at zero instead of using its sampling property.

## Related concepts

This lesson builds on Continuous and discrete signals, energy and power. It prepares Linearity, time invariance and memory and Continuous-time convolution integrals.
