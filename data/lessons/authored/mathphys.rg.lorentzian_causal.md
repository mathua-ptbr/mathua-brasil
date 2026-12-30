# Lorentzian manifolds, light cones and causal structure

General relativity models spacetime not as a positive-definite Riemannian manifold, but as a smooth $n$-dimensional manifold $M$ equipped with a nondegenerate symmetric metric tensor $g$ of Lorentzian signature $(-, +, \dots, +)$ (we adopt the GR "mostly plus" signature $(-, +, +, +)$ with $c = 1$; particle-physics texts negate $g$ to $(+, -, -, -)$). Because $g$ is indefinite, every tangent space $T_p M$ splits cleanly into three invariant regimes separated by the **light cone**: timelike vectors ($g(v, v) < 0$), null/lightlike vectors ($g(v, v) = 0, v \neq 0$) and spacelike vectors ($g(v, v) > 0$). This light-cone field dictates causality globally: no massive particle or signal can escape the causal future of its emission event.

## Causal classification and the reverse Cauchy-Schwarz inequality

On $(T_p M, g_p)$ with signature $(-, +, +, +)$, a vector $v$ is **timelike** if $g_p(v, v) < 0$, **null** if $g_p(v, v) = 0$ ($v \neq 0$) and **spacelike** if $g_p(v, v) > 0$. The set of timelike vectors has two disjoint open convex components (future and past cones); a **time orientation** is a continuous global choice of future cone across $M$ (equivalently, a nowhere-vanishing timelike vector field $T$). Unlike Euclidean inner products where $|u\cdot v| \le \|u\|\,\|v\|$, two future-directed timelike vectors $u, v$ obey the **reverse Cauchy-Schwarz inequality**: $|g(u, v)| = -g(u, v) \ge \sqrt{-g(u, u)}\sqrt{-g(v, v)}$, with equality if and only if $u$ and $v$ are collinear!

## Chronological future, causal future and global hyperbolicity

A piecewise smooth curve $\gamma \colon [a, b] \to M$ is **future-directed timelike** (respectively **causal**) if $\gamma'(s)$ is future-directed timelike (respectively timelike or null) everywhere. The **chronological future** $I^+(p)$ is the set of points reachable from $p$ by a future-directed timelike curve, while the **causal future** $J^+(p)$ includes null curves and $p$ itself. Causal pathology (such as closed timelike curves) is excluded by the causal hierarchy: at the top stands **global hyperbolicity**, characterized by the existence of a **Cauchy hypersurface** $\Sigma$ intersected exactly once by every inextendible timelike curve, guaranteeing well-posedness of hyperbolic wave equations on $M$.

## Conformal invariance of light cones

Rescaling a Lorentzian metric by a strictly positive smooth function $\tilde{g} = \Omega^2 g$ ($\Omega > 0$) changes proper lengths and curvature, yet leaves the sign of $g(v, v)$ completely unchanged! Thus **conformal transformations preserve light cones, null geodesics (up to reparameterization) and the entire causal structure** $I^\pm(p)$ and $J^\pm(p)$, which is why Penrose diagrams faithfully map infinite spacetimes onto compact bounded regions.

## Definition

A **Lorentzian manifold** (or **spacetime** when connected and time-oriented) is a smooth $n$-dimensional manifold $M$ ($n \ge 2$) equipped with a smooth symmetric $(0, 2)$-tensor $g$ of signature $(-, +, \dots, +)$ at every $p \in M$. In $n = 4$ dimensions, the **spacetime interval** of a displacement $v \in T_p M$ is $ds^2 = g_p(v, v)$: timelike if $ds^2 < 0$ (proper time $d\tau = \sqrt{-ds^2}$), null if $ds^2 = 0$ ($v \neq 0$) and spacelike if $ds^2 > 0$.

## Theorem

**Reverse Cauchy-Schwarz and Reverse Triangle Inequalities.** Let $(V, g)$ be a Lorentzian vector space of signature $(-, +, \dots, +)$ and let $u, v \in V$ be future-directed timelike vectors ($g(u, u) < 0$, $g(v, v) < 0$, $g(u, v) < 0$). Setting $\|w\|_L = \sqrt{-g(w, w)} > 0$:
1. $-g(u, v) \ge \|u\|_L\,\|v\|_L$, with equality if and only if $u$ and $v$ are positive scalar multiples;
2. $\|u + v\|_L \ge \|u\|_L + \|v\|_L$, with equality if and only if $u$ and $v$ are collinear.

## Proof

Choose an orthonormal Lorentzian basis $\{e_0, e_1, \dots, e_{n-1}\}$ ($g(e_0, e_0) = -1$, $g(e_i, e_i) = +1$) such that $u = \|u\|_L e_0$ (possible by setting $e_0 = u/\|u\|_L$ and extending orthogonally on the positive-definite orthogonal complement $u^\perp$). Expand $v = v^0 e_0 + \mathbf{v}$ where $\mathbf{v} \in u^\perp$ has Euclidean squared norm $|\mathbf{v}|^2 = g(\mathbf{v}, \mathbf{v}) \ge 0$. Because $v$ is future-directed timelike, $g(u, v) = -\|u\|_L v^0 < 0$ implies $v^0 > 0$; $g(v, v) = -(v^0)^2 + |\mathbf{v}|^2 = -\|v\|_L^2$ gives
$$v^0 = \sqrt{\|v\|_L^2 + |\mathbf{v}|^2} \ge \|v\|_L,$$
with equality if and only if $\mathbf{v} = 0$ (i.e. $v$ is a positive multiple of $u$). Multiplying by $\|u\|_L$ immediately yields $-g(u, v) = \|u\|_L v^0 \ge \|u\|_L \|v\|_L$, proving (1).

For (2), compute $\|u + v\|_L^2 = -g(u + v, u + v)$ using (1):
$$\|u + v\|_L^2 = -g(u, u) - 2g(u, v) - g(v, v) = \|u\|_L^2 + 2(-g(u, v)) + \|v\|_L^2 \ge \|u\|_L^2 + 2\|u\|_L\|v\|_L + \|v\|_L^2 = \bigl(\|u\|_L + \|v\|_L\bigr)^2.$$
Taking positive square roots gives $\|u + v\|_L \ge \|u\|_L + \|v\|_L$, with equality if and only if $-g(u, v) = \|u\|_L\|v\|_L$, i.e. $u$ and $v$ are collinear. Physically, this is the **twin paradox**: a straight inertial worldline $u + v$ accumulates strictly MORE proper time than a bent two-segment worldline $u$ followed by $v$!

## Worked example

In Minkowski spacetime $(\mathbb{R}^{1,3}, \eta = \operatorname{diag}(-1, 1, 1, 1))$ with $c = 1$, consider two future-directed vectors $u = (5, 3, 0, 0)$ and $v = (13, 0, 12, 0)$. Check their causal type and proper times:
$$g(u, u) = -25 + 9 = -16 < 0 \implies \|u\|_L = 4, \qquad g(v, v) = -169 + 144 = -25 < 0 \implies \|v\|_L = 5.$$
Both are timelike. Compute $-g(u, v) = 5(13) - 3(0) - 0(12) = 65 \ge 4 \times 5 = 20$. For the sum $u + v = (18, 3, 12, 0)$, the inertial proper time is
$$\|u + v\|_L = \sqrt{18^2 - 3^2 - 12^2} = \sqrt{324 - 9 - 144} = \sqrt{171} \approx 13.077 > 4 + 5 = 9,$$
verifying the strict reverse triangle inequality.

## Counterexample

If $u$ and $v$ are **spacelike** (dropping the timelike hypothesis), BOTH the reverse Cauchy-Schwarz and reverse triangle inequalities fail! Take $u = (0, 1, 0, 0)$ and $v = (1, 1, 0, 0)$: here $u$ is spacelike ($g(u, u) = +1$), $v$ is null ($g(v, v) = 0$) and $g(u, v) = 1$, while for spacelike $w_1 = (0, 3, 0, 0)$ and $w_2 = (0, 0, 4, 0)$, $g(w_1, w_2) = 0 < \sqrt{9}\sqrt{16} = 12$ obeys the ordinary Euclidean inequality instead! Likewise, dropping **global hyperbolicity** allows closed timelike curves: identify $(t, x) \sim (t + 2\pi, x)$ on 2D Minkowski space $\mathbb{R}^{1,1}$ to get the flat cylinder $S^1 \times \mathbb{R}$, where every event lies in its own chronological future ($p \in I^+(p)$) and no Cauchy hypersurface exists.

### Common mistake

Students frequently say that a null vector $k \neq 0$ with $g(k, k) = 0$ is "zero-length and hence orthogonal to itself only if $k = 0$." In Lorentzian geometry, every nonzero null vector is orthogonal to itself ($g(k, k) = 0$); even more counterintuitively, any vector orthogonal to a timelike vector MUST be spacelike (or zero), whereas a null hypersurface (such as a black-hole event horizon) contains its own normal vector!

## Related concepts

This lesson builds on Riemannian metrics and Special relativity and Lorentz transformations. It provides the foundation for Spacetime geodesics, proper time and geodesic deviation.
