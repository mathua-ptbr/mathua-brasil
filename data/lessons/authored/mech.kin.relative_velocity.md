# Galilean relative velocity and frames

Motion has no absolute backdrop in Newtonian mechanics: a passenger walking down a train aisle moves slowly relative to the seats, rapidly relative to the station platform and at an oblique angle relative to a passing car. Galilean relativity provides the exact classical transformation connecting position, velocity and acceleration measurements made by observers moving at constant velocity relative to one another. These linear vector rules hold with high precision whenever all speeds are much smaller than the speed of light $c \approx 3 \times 10^8\text{ m/s}$.

## Definition

Let $S$ and $S'$ be two inertial reference frames whose coordinate axes remain parallel and whose origins coincide at $t = 0$. Suppose frame $S'$ moves at constant velocity $\mathbf{V}$ ($\text{m/s}$, dimension $[L][T]^{-1}$) relative to frame $S$. A particle located at $\mathbf{r}(t)$ in $S$ has position $\mathbf{r}'(t)$ in $S'$ at the same universal time $t' = t$ ($\text{s}$). We write $\mathbf{v}_{A/B}$ for the velocity of object $A$ measured in the rest frame of object $B$, satisfying the antisymmetry rule $\mathbf{v}_{B/A} = -\mathbf{v}_{A/B}$.

## Galilean coordinate and velocity transformations

Under the Galilean transformation,
$$\mathbf{r}'(t) = \mathbf{r}(t) - \mathbf{V}t, \qquad t' = t.$$
Differentiating with respect to time gives the velocity addition rule:
$$\mathbf{v}' = \mathbf{v} - \mathbf{V} \iff \mathbf{v} = \mathbf{v}' + \mathbf{V}.$$
Equivalently, in subscript notation for three objects $A$, $B$ and $C$, the chain rule for relative velocity reads $\mathbf{v}_{A/C} = \mathbf{v}_{A/B} + \mathbf{v}_{B/C}$.

## Two-dimensional crossings and vector navigation

When a boat crosses a river or an aircraft flies through a crosswind, the ground velocity is the vector sum of the craft's velocity relative to the medium and the medium's velocity relative to the ground:
$$\mathbf{v}_{\text{craft/ground}} = \mathbf{v}_{\text{craft/medium}} + \mathbf{v}_{\text{medium/ground}}.$$
To travel straight across a river of width $W$ with current speed $u$ using a boat of water-speed $v_b > u$, the boat must aim upstream at angle $\sin\phi = u / v_b$, giving crossing speed $\sqrt{v_b^2 - u^2}$.

## Invariance of acceleration across inertial frames

Differentiating $\mathbf{v}' = \mathbf{v} - \mathbf{V}$ once more while $\mathbf{V}$ is constant yields
$$\mathbf{a}' = \frac{d\mathbf{v}'}{dt} = \frac{d\mathbf{v}}{dt} - \mathbf{0} = \mathbf{a}.$$
Because every inertial observer measures the exact same acceleration $\mathbf{a}$ and mass $m$, Newton's second law $\mathbf{F} = m\mathbf{a}$ takes the identical form in all inertial frames.

## Derivation

At time $t$, the origin $O'$ of frame $S'$ sits at $\mathbf{R}_{O'/O}(t) = \mathbf{V}t$ relative to origin $O$ of frame $S$. By vector addition of position arrows, $\mathbf{r}(t) = \mathbf{R}_{O'/O}(t) + \mathbf{r}'(t) = \mathbf{V}t + \mathbf{r}'(t)$. Taking the time derivative under the Newtonian assumption $t' = t$ gives $\dot{\mathbf{r}} = \mathbf{V} + \dot{\mathbf{r}}'$. A second time derivative with $\dot{\mathbf{V}} = \mathbf{0}$ produces $\ddot{\mathbf{r}} = \ddot{\mathbf{r}}'$, proving Galilean acceleration invariance.

## Worked example

A ferry capable of $v_b = 10\text{ m/s}$ in still water must cross a river of width $W = 240\text{ m}$ flowing east at $u = 6\text{ m/s}$ so that its net path goes straight north to the opposite dock. Find the required northward ground speed and the crossing time.

Let $+x$ point east and $+y$ point north. To cancel the eastward current, set the ferry's water-velocity $x$-component to $v_{bx} = -6\text{ m/s}$. Since $v_{bx}^2 + v_{by}^2 = v_b^2$, the northward component is
$$v_{by} = \sqrt{v_b^2 - u^2} = \sqrt{10^2 - 6^2} = \sqrt{100 - 36} = \sqrt{64} = 8\text{ m/s}.$$
The ground velocity is $\mathbf{v}_{\text{ferry/ground}} = (-6 + 6)\hat{\mathbf{i}} + 8\hat{\mathbf{j}} = 8\hat{\mathbf{j}}\text{ m/s}$. Crossing $W = 240\text{ m}$ takes $t = W / v_{by} = 240\text{ m} / (8\text{ m/s}) = 30\text{ s}$. Dimensional check: $\text{m}/(\text{m/s}) = \text{s}$.

## Limiting cases and validity

When $\mathbf{V} = \mathbf{0}$, frames $S$ and $S'$ coincide ($\mathbf{v}' = \mathbf{v}$). In the river problem, if $u \to v_b^-$, the northward speed $\sqrt{v_b^2 - u^2} \to 0$ and the crossing time diverges; for $u \ge v_b$ no straight-north crossing is possible. Galilean addition fails at relativistic speeds where $v/c$ is not tiny, because Einstein's velocity addition formula caps all speeds at $c$ and replaces universal time $t' = t$ with the Lorentz transformation.

### Common mistake

Students often reverse the sign in $\mathbf{v}_{A/B} = \mathbf{v}_A - \mathbf{v}_B$, computing $\mathbf{v}_B - \mathbf{v}_A$ instead. Remember that if you sit in car $B$ moving at $+20\text{ m/s}$ and pass car $A$ moving at $+15\text{ m/s}$, car $A$ appears to move backward relative to you: $v_{A/B} = 15 - 20 = -5\text{ m/s}$.

## Related concepts

This lesson builds on Position, displacement and velocity in mechanics and Vector addition and scalar multiplication. It lays the foundation for Inertia and Newton's first law and Special relativity and Lorentz transformations.
