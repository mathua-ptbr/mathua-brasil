# Kinematic constraints and degrees of freedom

Particles in real mechanisms rarely wander freely through three-dimensional space: a bead stays on a wire, two blocks tied by a taut cord move in lockstep and the atoms of a rigid body maintain fixed mutual distances. Each geometric restriction removes independent ways the system can move and generates a constraint relation linking positions, velocities and accelerations. Counting the remaining degrees of freedom and differentiating constraint equations prepares both Newtonian pulley problems and the generalized coordinates of Lagrangian mechanics.

## Definition

A system of $N$ point particles in $d$-dimensional Euclidean space ($d \in \{1, 2, 3\}$) starts with $dN$ unconstrained Cartesian coordinates (each with dimension $[L]$). A holonomic constraint is an algebraic equation of the form $f_j(\mathbf{r}_1, \dots, \mathbf{r}_N, t) = 0$ for $j = 1, \dots, m$. When the $m$ holonomic constraints are independent (their Jacobian matrix has full row rank $m$), the number of configuration degrees of freedom is
$$n = dN - m.$$
A constraint is scleronomic if $\partial f_j/\partial t = 0$ (time-independent) and rheonomic if $t$ appears explicitly. Nonholonomic constraints take non-integrable differential form or inequalities (such as a particle resting on a sphere $r \ge R$ that can lift off).

## Holonomic constraints and degree-of-freedom counting

For $N$ particles in 3D joined by $m$ rigid massless rods of fixed lengths, each independent distance relation $\|\mathbf{r}_a - \mathbf{r}_b\|^2 = \ell_{ab}^2$ subtracts one degree of freedom. A rigid body of $N \ge 3$ non-collinear particles in 3D has exactly $n = 6$ degrees of freedom (three translational coordinates of one point plus three orientation angles), because fixing the mutual distances of three non-collinear points already fixes the entire body's rigid frame ($3(3) - 3 = 6$ and each additional particle adds 3 coordinates and 3 distance constraints).

## Differentiating constraints for velocity and acceleration links

Differentiating a scleronomic constraint $f(\mathbf{r}_1, \dots, \mathbf{r}_N) = 0$ once with respect to time links the velocities and differentiating twice links the accelerations. For an inextensible rope of constant length $L$ wrapped over pulleys, writing $L$ as a linear combination of segment lengths,
$$c_1 x_1 + c_2 x_2 + \dots + c_k x_k = L_{\text{eff}},$$
immediately yields $c_1 v_1 + c_2 v_2 + \dots + c_k v_k = 0$ and $c_1 a_1 + c_2 a_2 + \dots + c_k a_k = 0$.

## Rolling and velocity-level constraints

A wheel of radius $R$ rolling without slipping along a straight line has zero velocity at the instantaneous contact point, yielding the velocity constraint $v_{\text{cm}} = R\omega$ (and $a_{\text{cm}} = R\alpha$). In one dimension this integrates to the holonomic relation $x_{\text{cm}} - R\theta = \text{const}$, reducing a two-coordinate disk $(x, \theta)$ to $n = 1$ degree of freedom. By contrast, a sphere rolling without slipping on a flat plane has 5 configuration coordinates $(x, y, \text{three angles})$ and 2 non-integrable no-slip velocity constraints, giving a classic nonholonomic system.

## Derivation

Consider a double-pulley hoist where a fixed-length rope of total length $L$ starts at a ceiling anchor, runs down around a movable pulley holding mass $B$ at depth $y_B$, goes up over a fixed pulley and connects to mass $A$ at depth $y_A$ (positive $y$ downward from the ceiling). Ignoring constant wrap lengths around pulley rims, the rope length satisfies
$$y_A + 2y_B = L_{\text{eff}}.$$
Because the rope is inextensible ($dL_{\text{eff}}/dt = 0$), differentiating once gives $\dot{y}_A + 2\dot{y}_B = 0 \implies v_A = -2v_B$. Differentiating a second time gives $\ddot{y}_A + 2\ddot{y}_B = 0 \implies a_A = -2a_B$. The kinematic mechanical advantage of 2 emerges purely from geometry, independent of masses or friction.

## Worked example

Consider $N = 4$ beads in 3D space, where bead 1 is pinned to a fixed sphere of radius $R$, beads 1 and 2 are joined by a rigid rod, beads 2 and 3 are joined by a rigid rod and beads 3 and 4 are joined by a rigid rod (an open chain with no closed triangles). Count the degrees of freedom. In addition, for a pulley system obeying $2y_1 + 3y_2 = L_{\text{eff}}$, find the acceleration $a_1$ when $a_2 = 4\text{ m/s}^2$.

For the beads, unconstrained 3D space provides $3N = 3(4) = 12$ coordinates. The sphere surface adds 1 independent constraint and the 3 non-redundant rods add 3 more, giving $m = 4$ independent holonomic constraints and $n = 12 - 4 = 8$ degrees of freedom. For the pulley rope, differentiating $2y_1 + 3y_2 = L_{\text{eff}}$ twice yields $2a_1 + 3a_2 = 0$, so
$$a_1 = -\frac{3}{2}a_2 = -\frac{3}{2}(4\text{ m/s}^2) = -6\text{ m/s}^2.$$
The negative sign means mass 1 accelerates upward at $6\text{ m/s}^2$ while mass 2 accelerates downward at $4\text{ m/s}^2$.

## Limiting cases and validity

When $m = 0$ (no constraints), $n = dN$ recovers free particles. If a redundant constraint is added (for instance a fourth rod whose length is already fixed by three rods in a rigid tetrahedron), the Jacobian rank does not increase and $n$ stays unchanged. Rope constraints break down immediately if the tension drops to zero and the rope goes slack, turning the equality $c_1 y_1 + c_2 y_2 = L_{\text{eff}}$ into an inequality $\le L_{\text{eff}}$.

### Common mistake

Students often subtract the raw number of constraint equations without checking whether the equations are independent, or they count a collinear rod of three beads as having 6 degrees of freedom like a 3D rigid body. Three collinear particles have only 5 degrees of freedom because rotation around the rod axis does not move any point mass.

## Related concepts

This lesson builds on Acceleration in polar and cylindrical coordinates and Rank of a matrix. It directly supports Atwood machines and constrained dynamics and Generalized coordinates and virtual work.
