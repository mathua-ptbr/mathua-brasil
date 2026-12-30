# Cobweb diagrams and multiplier stability for maps

A cobweb diagram visualizes iterations of a one-dimensional map by alternating vertical steps to the graph and horizontal steps to the diagonal. Near a fixed point the geometry of the cobweb is controlled by the slope of the map, called the multiplier. This lesson connects the visual staircase or spiral to the analytic stability condition $|F'(N^*)|<1$ and shows how deviations decay or grow.

## Model assumptions

Consider a smooth map $x_{t+1}=F(x_t)$ on an interval with a fixed point $x^*=F(x^*)$. Near $x^*$ let $\mu=F'(x^*)$ be the multiplier. The linear approximation is $x_t-x^*\approx \mu^t(x_0-x^*)$. Cobwebs use the graph $y=F(x)$ and the diagonal $y=x$; a fixed point is an intersection of the two. The analysis is local unless stated otherwise and assumes $F$ is differentiable near $x^*$.

## Cobweb construction and diagonal step

Starting from $x_0$ on the horizontal axis, move vertically to $(x_0,F(x_0))$, then horizontally to the diagonal at $(F(x_0),F(x_0))$. Repeating gives a staircase or spiral whose successive horizontal coordinates are $x_1=F(x_0)$, $x_2=F(x_1)$ and so on. The signed vertical distance from the diagonal is $F(x_t)-x_t$. If this distance is positive the orbit moves right; if negative it moves left. The diagonal is not an approximation; it is the exact device that carries the output $F(x_t)$ back to the next input. A fixed point appears wherever the graph crosses the diagonal, and the slope of the graph there determines whether the cobweb is attracted to or repelled from the crossing.

## Derivation

### Multiplier criterion for local stability

Let $x_t=x^*+\epsilon_t$ with $|\epsilon_0|$ small. Taylor expansion gives $\epsilon_{t+1}=F(x^*+\epsilon_t)-F(x^*)\approx \mu\epsilon_t+O(\epsilon_t^2)$ where $\mu=F'(x^*)$. Iterating gives $\epsilon_t\approx \mu^t\epsilon_0$. Therefore $|\epsilon_t|\to 0$ if $|\mu|<1$, the fixed point is locally asymptotically stable. If $|\mu|>1$ the deviation grows exponentially and the fixed point is unstable. If $|\mu|=1$ linearization is inconclusive and nonlinear terms decide. For the logistic map $F(x)=rx(1-x)$ the nonzero fixed point has $\mu=2-r$, so the cobweb spirals inward for $1<r<3$, becomes neutral at $r=3$ and spirals outward for $r>3$. In a linear contraction with multiplier $a\in(0,1)$ the deviation after $n$ steps is $a^n$ of the initial deviation.

## Convergence and nonconvergent orbits

For a contraction with $0<a<1$ the cobweb approaches the fixed point monotonically from one side. For a negative multiplier with $-1<\mu<0$ the orbit alternates sides and spirals inward. When $|\mu|>1$ the orbit moves away and a nonlinear map may settle onto a cycle or a chaotic attractor instead of the fixed point. The convergence factor after $n$ steps is $|\mu|^n$, so the half-life of a deviation is $\ln(1/2)/\ln|\mu|$ when $0<|\mu|<1$. A useful diagnostic is to plot $|F(x_t)-x_t|$ against $t$: geometric decay indicates linear stability while nonmonotone or sustained oscillations indicate a cycle or nonlinear behavior.

## Worked example

Take the logistic map with $r=2.5$. The nonzero fixed point is $x^*=1-1/2.5=0.6$ and the multiplier is $\mu=2-2.5=-0.5$. Starting from $x_0=0.4$, the first step gives $x_1=2.5(0.4)(0.6)=0.6$, already at the fixed point. Starting from $x_0=0.2$, $x_1=2.5(0.2)(0.8)=0.4$ and $x_2=2.5(0.4)(0.6)=0.6$. The deviation from 0.6 went from $-0.4$ to $-0.2$, a factor of 0.5 per step matching $|\mu|=0.5$. For a linear map with multiplier 0.8, after 10 steps only $0.8^{10}\approx 0.1074$ of the initial deviation remains.

## Counterexample and limitations

A common error is to evaluate the multiplier at the origin instead of the nonzero fixed point. For the logistic map at $x=0$ the multiplier is $r$, so $x=0$ is unstable for $r>1$ even though a cobweb started near zero can initially move right. Another mistake is to call a cobweb that spirals outward divergent when it may settle on a stable two-cycle. Finally, when $|\mu|=1$ one cannot conclude stability from the slope alone: the map $F(x)=x-x^3$ has multiplier one at zero yet is locally attracting, while $F(x)=x+x^3$ has multiplier one and is repelling.

### Common mistake

Students often think a negative multiplier means instability. A multiplier of $-0.5$ has magnitude below one and produces damped alternation, which is stable. They also confuse the vertical distance from the curve to the diagonal with the error from the fixed point; the diagonal distance is $F(x)-x$, which vanishes at every fixed point but its sign alone does not give the multiplier.

## Related concepts

This lesson builds on discrete maps and derivatives. It connects to fixed-point stability, period doubling and the logistic map.
