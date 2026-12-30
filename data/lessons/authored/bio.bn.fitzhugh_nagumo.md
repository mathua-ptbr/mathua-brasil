# FitzHugh-Nagumo phase-plane excitability

The FitzHugh-Nagumo model reduces Hodgkin-Huxley dynamics to two variables: a fast voltage-like variable with a cubic nullcline and a slow recovery variable with a linear nullcline. Despite its simplicity it captures excitability, threshold, action-potential shape and refractory recovery. Phase-plane geometry shows why a small input may decay while a larger input triggers a large excursion.

## Model assumptions

The FitzHugh-Nagumo equations are $\frac{dv}{dt}=v-\frac{v^3}{3}-w+I$ and $\frac{dw}{dt}=\varepsilon(v+a-bw)$. Here $v$ is the fast excitation variable, $w$ is the slow recovery variable, $I$ is applied current and $a,b,\varepsilon>0$ are parameters with $0<\varepsilon\ll 1$ giving timescale separation. The cubic term produces the N-shaped fast nullcline $w=v-v^3/3+I$. The slow nullcline is the line $w=(v+a)/b$. The model is a planar autonomous system with constant parameters and no noise or spatial coupling.

## Derivation

### FitzHugh-Nagumo equations and nullclines

The vector field is $\dot v=v-v^3/3-w+I$ and $\dot w=\varepsilon(v+a-bw)$. Nullclines are obtained by setting derivatives to zero. The $v$-nullcline is $w=v-v^3/3+I$, a decreasing-then-increasing cubic with local extrema where $1-v^2=0$, that is $v=\pm 1$. Between $v=-1$ and $v=1$ the slope $1-v^2$ is positive; outside it is negative. The $w$-nullcline is $w=(v+a)/b$, a straight line of slope $1/b>0$. Equilibria are intersections of the cubic and the line. The cubic nullcline is called N-shaped because its middle branch has positive slope and acts as a threshold region. On the left and right branches of the cubic, slow drift is governed by $\dot w$, while fast jumps occur nearly horizontally along $\dot v=0$ because $|\dot v|$ is much faster than $|\dot w|$ when $\varepsilon$ is small.

## Excitability and phase-plane geometry

Suppose the equilibrium lies on the left branch of the $v$-nullcline near $v< -1$. A small perturbation that does not move the state past the middle branch relaxes back to equilibrium because $\dot v$ and $\dot w$ restore it. If the perturbation pushes $v$ across the local maximum near $v=1$, the state falls into the fast flow to the right branch of the cubic. There $\dot w>0$ slowly raises $w$, sliding the state upward until it reaches the knee near $v=1$ or the right upper branch and jumps back to the left branch. The jump right followed by slow recovery and jump left forms an action-potential-like excursion. If parameters place the equilibrium on the middle branch with positive slope, the equilibrium is unstable and the system can settle into a limit cycle rather than a single pulse.

## Linear stability at equilibrium

The Jacobian at a point $(v,w)$ is $J=\begin{pmatrix}1-v^2&-1\\\varepsilon&-\varepsilon b\end{pmatrix}$ because $\partial \dot v/\partial v=1-v^2$, $\partial \dot v/\partial w=-1$, $\partial \dot w/\partial v=\varepsilon$ and $\partial \dot w/\partial w=-\varepsilon b$. Its trace is $T=1-v^2-\varepsilon b$ and determinant is $D=(1-v^2)(-\varepsilon b)+\varepsilon=\varepsilon(1-b+bv^2)$. An equilibrium on the middle branch where $1-v^2>0$ can have positive trace if $1-v^2>\varepsilon b$, making it unstable; on the outer branches $1-v^2<0$, the trace is negative for $b>0$ and the equilibrium is stable when $D>0$. Hopf bifurcations occur where $T=0$ and $D>0$, allowing the transition from a stable rest state to repetitive firing.

## Worked example

Take $v=0$, $I=0$ and parameters $a=0.7$, $b=0.8$, $\varepsilon=0.08$. The $v$-nullcline value at $v=0$ is $w=0-0+0=0$. The $w$-nullcline gives $w=(0+0.7)/0.8=0.875$, so the lines do not intersect at $v=0$; solving $v-v^3/3+I=(v+a)/b$ is required for the equilibrium. At $v=0.5$, the $v$-nullcline is $w=0.5-0.125/3=0.5-0.0417=0.4583$ while the $w$-nullcline is $w=(0.5+0.7)/0.8=1.5$, so the vector field points toward lower $w$. For the Jacobian trace at $v=0.5$, $T=1-0.25-0.08\cdot 0.8=0.75-0.064=0.686$, positive; thus an equilibrium with $v=0.5$ would be unstable if determinant were positive.

## Counterexample and limitations

The FitzHugh-Nagumo model is a qualitative reduction and does not reproduce all detailed Hodgkin-Huxley currents or the exact shape of a real action potential. It has only two variables, so it cannot represent separate sodium activation and inactivation timescales with full fidelity. Parameter choices differ across textbooks and some sign conventions use $-v^3/3$ with different parameter names; applying trace and determinant formulas requires matching the sign convention of the equations. For $\varepsilon$ not small, the timescale separation argument weakens and the phase-plane jump geometry is approximate. Finally, the deterministic planar model cannot generate chaos, unlike higher-dimensional neuron models.

### Common mistake

Students often mistake the $v$-nullcline for the trajectory of the solution. Nullclines are loci where one derivative vanishes; trajectories cross them vertically or horizontally depending on which derivative is zero. Another mistake is to evaluate stability using $v$ as the coordinate but forgetting the $-\varepsilon b$ term in the trace. Finally, they may think any initial condition produces an action potential; subthreshold initial states return to the stable resting equilibrium.

## Related concepts

This lesson builds on Hodgkin-Huxley excitability and planar phase-plane analysis. It leads to integrate-and-fire models, relaxation oscillations and excitability in excitable media.
