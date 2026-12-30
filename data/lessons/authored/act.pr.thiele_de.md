# Thiele's differential equation for continuous reserves

Thiele's differential equation describes how a continuous-time policy reserve evolves between policy anniversaries. It balances the growth of the reserve at the force of interest, premium income and the release of reserve upon death against the payment of the death benefit. Thiele's equation underlies continuous reserve calculations and generalizes to multi-state Markov models.

## Thiele derivative at a policy duration

For a continuous whole-life policy with reserve $V(t)$ at duration $t$, force of interest $\delta$, premium rate $P$, force of mortality $\mu_{x+t}$ and death benefit $B$, Thiele's differential equation is $\frac{dV}{dt}=\delta V(t)+P-\mu_{x+t}(B-V(t))$. The term $\delta V$ is investment income on the reserve, $P$ is premium income, and $-\mu(B-V)$ is the expected net cost of mortality after recognizing that the reserve is released on death. At a given duration with $V=2{,}000$, $\delta=0.05$, $P=600$, $\mu=0.02$ and $B=100{,}000$, the derivative is $0.05(2{,}000)+600-0.02(98{,}000)=100+600-1{,}960=-1{,}260$ per year.

## Equilibrium reserve of Thiele equation

Setting $dV/dt=0$ gives the equilibrium reserve $V^*=(\mu B-P)/(\mu+\delta)$. At this level, investment income plus premium exactly offset the net amount at risk mortality charge. With $\mu=0.02$, $B=100{,}000$, $P=1{,}800$ and $\delta=0.05$, $V^*=(2{,}000-1{,}800)/0.07=2{,}857.14$. If $P$ is higher than the net premium $\mu B$, the equilibrium reserve is negative, meaning the policy is overfunded relative to its risk; if $P$ is lower, the equilibrium is positive and a starting reserve below it grows toward it.

## Thiele solution over time under constant forces

Under constant $\mu$, $\delta$ and $P$, Thiele's equation is linear with constant coefficients and its solution is $V(t)=V^*+(V(0)-V^*)e^{(\mu+\delta)t}$, where $V^*=(\mu B-P)/(\mu+\delta)$. With $V(0)=0$, $B=100{,}000$, $P=2{,}200$, $\mu=0.02$ and $\delta=0.05$, $V^*=(2{,}000-2{,}200)/0.07=-2{,}857.14$; at $t=5$, $V(5)=-2{,}857.14+(0+2{,}857.14)e^{0.35}=-2{,}857.14+2{,}857.14(1.419068)=1{,}197.34$. The solution separates the particular equilibrium reserve from the homogeneous exponential deviation, whose growth rate is $\mu+\delta$.

## Definition and notation

Thiele's differential equation for a continuous whole-life policy with reserve $V(t)$, force of interest $\delta$, continuous premium rate $P$, force of mortality $\mu_{x+t}$ and death benefit $B$ is $V'(t)=\delta V(t)+P-\mu_{x+t}(B-V(t))$. The equilibrium reserve for constant forces is $V^*=(\mu B-P)/(\mu+\delta)$, and under constant forces with initial reserve $V(0)=V_0$ the solution is $V(t)=V^*+(V_0-V^*)e^{(\mu+\delta)t}$. The equation requires finite $\delta$ and $\mu$ and a well-defined death benefit and premium rate at each duration.

## Assumptions and scope

- The policy benefit $B$ is paid immediately at the moment of death in a continuous-time model, and premiums are paid continuously at rate $P$ while alive.
- Interest is credited continuously at constant force $\delta$, and mortality follows force $\mu_{x+t}$ conditional on survival.
- Reserves are net premium reserves without expenses, lapses or taxes unless those are added as explicit terms in the differential equation.
- The constant-force solution assumes $\mu$ and $\delta$ are constant over the time interval and $P$ and $B$ do not change.

## Derivation

Consider a short interval $[t,t+dt]$. The reserve grows by investment income $\delta V\,dt$ and premium income $P\,dt$. During the interval, with probability approximately $\mu_{x+t}\,dt$ the policyholder dies; the insurer pays $B$ and releases the reserve $V$, for a net outflow $B-V$. With probability $1-\mu\,dt$ the policy remains in force and the reserve continues. Equating the change in reserve to the expected net cash flow gives $dV=(\delta V+P)dt-\mu(B-V)dt$. Dividing by $dt$ yields Thiele's equation. When $\mu$, $\delta$, $P$ and $B$ are constant, rewrite the equation as $V'=(\mu+\delta)V-(\mu B-P)$; the particular solution is the constant $V^*=(\mu B-P)/(\mu+\delta)$, and the homogeneous solution adds a constant times $e^{(\mu+\delta)t}$. Matching $V(0)=V_0$ gives the stated solution.

## Worked example

Consider $V=2{,}000$, $\delta=0.05$, $P=600$, $\mu=0.02$ and $B=100{,}000$. Thiele's derivative is $V'=0.05(2{,}000)+600-0.02(100{,}000-2{,}000)=100+600-1{,}960=-1{,}260$ per year. For the equilibrium with $\mu=0.02$, $B=100{,}000$, $P=1{,}800$ and $\delta=0.05$, $V^*=(2{,}000-1{,}800)/(0.02+0.05)=2{,}857.14$. For the solution with $V(0)=0$, $P=2{,}200$, $\mu=0.02$, $\delta=0.05$ and $t=5$, $V^*=(2{,}000-2{,}200)/0.07=-2{,}857.14$ and $V(5)=-2{,}857.14+(0+2{,}857.14)e^{0.35}=1{,}197.34$. Differentiating $V(t)$ gives $V'(t)=0.07(V(t)+2{,}857.14)$, which matches $\delta V+P-\mu(B-V)$.

## Counterexample

Thiele's equation as stated assumes a single alive state and a death benefit paid immediately. If the benefit is paid at the end of the year rather than continuously, the term $\mu(B-V)$ is replaced by a discrete recursion and the differential equation does not apply directly. If there are lapses, the equation must add a surrender term $-\lambda(S-V)$ where $S$ is the surrender value; omitting it overstates reserve growth because lapsing policies remove liabilities and release reserves. Another failure is setting $\mu+\delta=0$ in the exponential solution and dividing by zero in $V^*$; at $\mu=-\delta$ the homogeneous solution is constant or linear depending on the forcing, and the constant-force formula must be replaced by the limiting linear solution.

## Common mistake

A common error is to write the mortality term as $-\mu B$ instead of $-\mu(B-V)$. The reserve is released on death, so only the excess of the benefit over the reserve is a net cost; using $-\mu B$ overstates the drag on the reserve. Another mistake is to treat the continuous premium rate $P$ as a discrete annual premium without adjusting for timing, or to use the discrete recursion with continuous forces without taking the limit. In the constant-force solution, sign errors between $P-\mu B$ and $\mu B-P$ reverse whether the reserve grows or decays away from equilibrium.

## Related concepts

This lesson builds on Recursive reserve relations and net amount at risk and First-order linear ODEs. It provides the foundation for Markov multi-state insurance models.
