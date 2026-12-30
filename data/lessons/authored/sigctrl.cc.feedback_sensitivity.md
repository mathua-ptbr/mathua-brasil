# Closed-loop feedback, sensitivity and disturbance rejection

Negative feedback compares a measured output with a reference and uses the error to drive a plant. It reduces sensitivity to plant variations, rejects disturbances and shapes bandwidth, but it also introduces stability constraints. The closed-loop transfer function, sensitivity function and disturbance transfer function are the basic algebraic objects of feedback analysis.

## Definition

Consider a linear time-invariant feedback loop with forward transfer function $G(s)$ and feedback transfer function $H(s)$ in the path returning the output to a negative summing junction. The closed-loop transfer function is $T(s)=G(s)/(1+G(s)H(s))$ and the sensitivity function is $S(s)=1/(1+G(s)H(s))$. The identity $S+HT=1$ holds. For unity feedback $H=1$ this becomes $S+T=1$. If a disturbance $D(s)$ enters at the plant input, its contribution to the output is $G(s)D(s)/(1+G(s)H(s))$. All formulas require $1+GH$ not identically zero at the operating frequency and assume the loop is internally stable.

## Closed-loop gain from forward and feedback paths

The negative-feedback loop reduces the role of the forward gain in the closed-loop response. At DC with forward gain $G$ and feedback $H$, the closed-loop gain is $T=G/(1+GH)$. When $GH$ is much larger than one, $T$ approaches $1/H$, so the closed-loop gain is set mainly by the feedback network as long as the loop remains stable. Increasing $G$ with fixed positive $H$ increases $T$ toward the limit $1/H$ from below.

## Sensitivity and disturbance rejection

The sensitivity $S=1/(1+GH)$ measures how strongly closed-loop behavior depends on multiplicative plant variations and captures low-frequency disturbance rejection. For a disturbance $D$ entering at the plant input, the output contribution is $PD/(1+PC)$ where $P$ is the plant and $C$ the controller. Large loop gain $PC$ makes this disturbance transfer small. At the same time the reference transfer $PC/(1+PC)$ approaches one, so the output tracks the command.

## Waterbed tradeoff and robustness

Feedback cannot make the sensitivity small at every frequency while respecting causality and stability. The Bode sensitivity integral constrains how much sensitivity can be pushed below one when complementary sensitivity exceeds one elsewhere. High loop gain at frequencies where the plant has phase lag can destabilize the loop rather than reject disturbances. Designers shape the loop crossover so that $|T|$ rolls off before phase reaches $-180^\circ$ and use phase and gain margins to measure robustness.

## Derivation

At the summing junction the error is $E=R-HY$ and the plant equation is $Y=GE$. Substitute $E=R-HY$ into $Y=GE$ to obtain $Y=G(R-HY)$, hence $Y(1+GH)=GR$ and $T=Y/R=G/(1+GH)$. The error transfer is $E/R=1/(1+GH)=S$, and $R-Y=(1-T)R=HTR$ gives the complementary relation. For a disturbance $D$ added to the plant input, $Y=G(D+E)=G(D+R-HY)$; setting $R=0$ gives $Y=GD/(1+GH)$.

## Worked example

For $G=20$ and $H=3$, the closed-loop DC gain is $T=20/(1+60)=20/61\approx0.33$. With $G=5$ and $H=1$, the sensitivity is $S=1/(1+5)=1/6\approx0.17$, so about seventeen percent of a low-frequency plant gain change passes into the relative closed-loop response when complementary sensitivity is near one. For plant $P=8$ and controller $C=5$ with disturbance $D=3$ at the plant input, the steady output contribution is $P D/(1+PC)=24/(1+40)=24/41\approx0.59$.

## Counterexample

Feedback improvement is not unconditional with respect to sign. If the feedback path has negative sign such that $H=-0.5$ with forward $G=2$, then $GH=-1$ and the denominator $1+GH$ vanishes. The algebraic closed-loop gain $G/(1+GH)$ is undefined and the loop has a pole on the stability boundary, so increasing gain near such a condition cannot reduce sensitivity; it drives the loop toward instability.

### Common mistake

A common error is to confuse sensitivity $S$ with closed-loop gain $T$ and to write $S+T=1$ when feedback $H$ is not unity; the correct general identity is $S+HT=1$. Another mistake is to forget the sign of negative feedback in the denominator and to use $1-GH$ by accident, which reverses stability conclusions and can predict gain where the real loop has none.

## Related concepts

This lesson builds on Series, parallel and feedback LTI interconnections and Bilateral Laplace transform and regions of convergence. It prepares System type and steady-state tracking errors, Routh-Hurwitz algebraic stability criterion and Gain margin, phase margin and robustness.
