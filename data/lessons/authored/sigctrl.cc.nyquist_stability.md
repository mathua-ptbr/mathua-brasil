# Argument principle and Nyquist stability criterion

The Nyquist criterion determines closed-loop stability from the open-loop frequency response by counting encirclements of the critical point $-1$. It follows from the argument principle applied to $1+L(s)$ around the right half-plane. The method handles open-loop unstable plants and reveals how gain and phase together affect closed-loop stability.

## Definition

Let $L(s)$ be the open-loop transfer function. The Nyquist contour traverses the boundary of the right half-plane in the clockwise direction: up the imaginary axis and along a large semicircle through the right half-plane from $+i\infty$ to $-i\infty$. Let $P$ be the number of open-loop right-half-plane poles and let $N$ be the number of clockwise encirclements of the critical point $-1$ by the mapped contour $L(s)$. Then the number of closed-loop right-half-plane poles is $Z=P+N$. The closed-loop system is stable exactly when $Z=0$, that is $N=-P$. If $L$ is open-loop stable, stability requires zero net encirclements of $-1$.

## Encirclement count and closed-loop pole count

The identity $Z=P+N$ follows from the argument principle. For an open-loop stable system $P=0$, a closed-loop stable design must have $N=0$, meaning the Nyquist plot neither encircles $-1$ nor has an uncompensated net winding around it. Conversely a clockwise encirclement adds a right-half-plane closed-loop pole while a counterclockwise encirclement removes one. If the desired closed-loop count is $Z$, the required clockwise count is $N=Z-P$.

## Open-loop right-half-plane poles

When the plant is open-loop unstable, $P>0$ and stability requires $P$ counterclockwise encirclements of $-1$, so $N=-P$ in the clockwise-positive convention. For the simple plant $L(s)=K/(s-p)$ with one unstable pole $p>0$, the closed-loop characteristic polynomial is $s-p+K$. Its root is $s=p-K$, so the loop is stable exactly when $K>p$. At the threshold $K=p$ the closed-loop pole reaches the imaginary axis at the origin.

## Critical gain and graphical interpretation

Increasing gain scales the Nyquist plot about the origin without changing its shape. Stability is lost or gained when a point of the locus crosses $-1$. For a loop with one unstable pole, increasing gain moves the plot outward until it encloses $-1$ in the counterclockwise direction required to stabilize the closed loop. For a loop with open-loop poles on the imaginary axis, the contour is indented around those poles and the resulting infinitesimal arcs contribute fixed phase transitions.

## Derivation

Consider $F(s)=1+L(s)$, whose zeros are the closed-loop poles and whose poles are the open-loop poles. Along a simple closed clockwise contour enclosing the right half-plane, the argument principle gives the total phase change of $F$ as $2\pi(P-Z)$ for the clockwise traversal, which equals $-2\pi$ times the clockwise winding number of $F$ about zero. Since $F-1=L$, winding of $F$ about zero equals winding of $L$ about $-1$. Thus $P-Z=N$, so $Z=P+N$. Setting $Z=0$ gives the stability condition, and substituting a parametric loop such as $K/(s-p)$ verifies the sign by direct root calculation.

## Worked example

If an open-loop system has $P=2$ right-half-plane poles and the designer wants a stable closed loop with $Z=0$, the required clockwise encirclement count is $N=Z-P=0-2=-2$, meaning two net counterclockwise encirclements of $-1$. If a measured plot has $P=1$ and $N=-1$, then $Z=1+(-1)=0$ and the closed loop is stable. For $L(s)=K/(s-5)$ with one unstable pole, the critical gain where the closed-loop pole reaches the imaginary axis is $K=5$.

## Counterexample

Take the open-loop transfer function $L(s)=2/(s-1)$, which has one right-half-plane pole so $P=1$. The closed-loop characteristic polynomial is $s-1+2=s+1$, with its root at $-1$, so the closed loop is stable with $Z=0$. The Nyquist plot of $L$ encircles $-1$ once counterclockwise, so its clockwise count is $N=-1$ and $Z=P+N=1-1=0$. A student who drops the sign convention and writes $Z=P-N$ would predict two unstable closed-loop poles, contradicting the actual characteristic root.

### Common mistake

The most common error is to get the sign of $N$ wrong by counting counterclockwise encirclements as positive while using the formula $Z=P+N$. Always state which direction is positive, and remember that the Nyquist contour is traversed clockwise around the right half-plane. Another error is forgetting to count open-loop poles on the imaginary axis or to indent the contour around them, which changes the relevant encirclement count.

## Related concepts

This lesson builds on Bode magnitude and phase asymptotes and Routh-Hurwitz algebraic stability criterion. It prepares Gain margin, phase margin and robustness and Lead and lag frequency-domain compensators.
