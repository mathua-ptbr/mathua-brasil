# Period doubling and chaos in the discrete logistic map

The discrete logistic map $x_{t+1}=r x_t(1-x_t)$ is a classic model of density-dependent regulation with non-overlapping generations. As the growth parameter $r$ increases, the stable fixed point loses stability and a cascade of period doublings produces cycles of period 2, 4 and 8 before chaotic orbits appear. The same map shows why simple biological rules can generate complicated dynamics.

## Model assumptions

Let $x_t\in[0,1]$ be population density scaled by carrying capacity and let $r\in[0,4]$ be the discrete growth parameter. The map is $x_{t+1}=r x_t(1-x_t)$. This is the Verhulst form normalized to $x=1$ carrying capacity with $r=1+r_{\text{continuous}}$ at low density. No age structure, migration, noise or time delay is included.

## Discrete logistic map and period doubling

For $0<r<1$ the only fixed point in $[0,1]$ is $x=0$ and it is stable because the multiplier is $r<1$. For $1<r<3$ the nonzero fixed point $x^*=1-1/r$ exists and is stable because $f'(x^*)=r(1-2x^*)=2-r$ has magnitude less than one. At $r=3$ the multiplier is $-1$ and a period-doubling bifurcation occurs: $x^*$ becomes unstable and a stable two-cycle appears. Further period doublings occur at $r\approx 3.449$, 3.544 and so on with intervals shrinking by a factor near 4.669 until the accumulation point $r_\infty\approx 3.5699$, beyond which chaotic orbits exist.

## Derivation

### Fixed points and two-cycles

Fixed points solve $x=r x(1-x)$. Factoring gives $x[r(1-x)-1]=0$, so $x=0$ and $x^*=1-1/r$ for $r>1$. A two-cycle consists of distinct points $a$ and $b$ with $b=f(a)$ and $a=f(b)$. Algebraically these are roots of $f(f(x))-x=0$ other than fixed points. Dividing out the fixed-point factor yields the quadratic $r^2 x^2 - r(r+1)x + (r+1)=0$. Its discriminant is $(r+1)(r-3)$, so real two-cycle points exist exactly when $r\ge 3$, matching the period-doubling threshold. At $r=3$ the two-cycle is born at the fixed point $x^*=2/3$.

## Chaos and sensitive dependence

A chaotic orbit is bounded and nonperiodic and exhibits sensitive dependence on initial conditions. For the logistic map the Lyapunov exponent is $\lambda=\lim_{T\to\infty}\frac{1}{T}\sum_{t=0}^{T-1}\ln|f'(x_t)|=\lim\frac{1}{T}\sum\ln|r(1-2x_t)|$. A positive exponent means nearby initial conditions separate exponentially as $|\delta x_T|\approx |\delta x_0|e^{\lambda T}$. At $r=4$ the substitution $x=\sin^2(\pi\theta)$ conjugates the map to the tent map $\theta_{t+1}=2\theta_t\pmod 1$, which is a standard example of deterministic chaos with positive Lyapunov exponent $\ln 2$. Because the map is nonlinear, chaos does not mean randomness: the future is determined by the exact initial condition.

## Worked example

Take $r=3.2$ and $x_0=0.25$. Then $x_1=3.2(0.25)(0.75)=0.6$. The next iterate is $x_2=3.2(0.6)(0.4)=0.768$. At $r=3.2$ the nonzero fixed point is $x^*=1-1/3.2=0.6875$ with multiplier $2-3.2=-1.2$, whose magnitude exceeds one, so the fixed point is unstable and orbits are attracted to a two-cycle. For comparison, $r=2.5$ gives $x^*=0.6$ and multiplier $-0.5$, so orbits converge to the fixed point.

## Counterexample and limitations

Chaos in this map requires $r$ in the chaotic regime and exact arithmetic; finite floating point precision produces an eventual periodic orbit for rational computer arithmetic. Chaos is not the same as unboundedness: for $0\le r\le 4$ the interval $[0,1]$ is forward invariant because $x(1-x)\le 1/4$ gives $f(x)\le r/4\le 1$. For $r>4$ some orbits leave $[0,1]$ and the biological interpretation as a density proportion fails unless a cap or return rule is added.

### Common mistake

Students often say the map is chaotic at $r=3$ because a cycle has appeared; at $r=3$ the two-cycle is just born and the fixed point is only neutrally stable at the bifurcation. They also confuse the continuous logistic growth rate with the map parameter $r$, leading to wrong units and thresholds. Finally, they may think a positive Lyapunov exponent is incompatible with a deterministic rule; determinism and sensitive dependence can coexist.

## Related concepts

This lesson builds on Ricker and Beverton-Holt maps. It connects to cobweb stability, bifurcation theory and chaos in ecological models.
