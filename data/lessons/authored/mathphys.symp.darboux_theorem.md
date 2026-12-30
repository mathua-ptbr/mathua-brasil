# Darboux's theorem and local canonical coordinates

Riemannian geometry possesses local invariants such as sectional and scalar curvature that prevent two metrics from being locally isometric unless their curvature tensors match. Symplectic geometry behaves in a radically different way: Darboux's theorem establishes that every $2n$-dimensional symplectic manifold is locally symplectomorphic to standard Euclidean phase space $(\mathbb{R}^{2n}, \omega_0)$. Physically, this means that around any phase-space point one can always choose local generalized positions and conjugate momenta in which Hamilton's equations take their universal canonical form without any local curvature obstruction.

## Absence of local symplectic invariants

Because all $2n$-dimensional symplectic manifolds look identical in sufficiently small neighborhoods, symplectic geometry has no local curvature tensor. Every nontrivial distinction between symplectic manifolds of the same dimension is global or topological, such as symplectic volume, cohomology class $[\omega]$ or Gromov's nonsqueezing width. In mechanics, non-canonical coordinates (for instance, magnetic momentum coordinates where $\omega = dq \wedge dp + B(q)\,dq^1 \wedge dq^2$) can always be transformed locally back to canonical coordinates whenever the magnetic field satisfies the closure condition $dB = 0$.

## Moser's homotopy trick and time-dependent flows

Modern proofs of Darboux's theorem use Moser's path method. Given two symplectic forms $\omega_0$ and $\omega_1$ that coincide at a point $x_0$, one interpolates linearly by $\omega_t = (1-t)\omega_0 + t\omega_1$ for $t \in [0,1]$. Shrink the neighborhood of $x_0$ until $\omega_t$ remains nondegenerate for all $t \in [0,1]$. Because $d(\omega_1 - \omega_0) = 0$, the Poincare lemma on a contractible ball yields a one-form $\alpha$ with $\omega_1 - \omega_0 = d\alpha$ and $\alpha_{x_0} = 0$. Solving the linear algebraic equation $\iota_{X_t}\omega_t = -\alpha$ defines a time-dependent vector field $X_t$ whose flow $\psi_t$ satisfies $\psi_t^{*}\omega_t = \omega_0$, so $\psi_1$ pulls $\omega_1$ back to $\omega_0$.

## Constructing local canonical charts

To build explicit Darboux coordinates around $x_0$, first apply linear symplectic diagonalization on $T_{x_0} M$ so that in initial coordinates $(x^1, \dots, x^n, y_1, \dots, y_n)$ centered at $x_0$, the form $\omega$ agrees at $x_0$ with $\omega_0 = \sum_{i=1}^n dx^i \wedge dy_i$. Then integrate the Moser vector field $X_t$ from $t = 0$ to $t = 1$ (or apply the inductive coordinate construction using a Hamiltonian flow). The pulled-back coordinates $(q^i, p_i) = (x^i \circ \psi_1^{-1}, y_i \circ \psi_1^{-1})$ satisfy $\omega = \sum_{i=1}^n dq^i \wedge dp_i$ throughout a neighborhood $U$ of $x_0$.

## Definition

Let $(M, \omega)$ be a $2n$-dimensional symplectic manifold. A local coordinate chart $(U, (q^1, \dots, q^n, p_1, \dots, p_n))$ around $x_0 \in M$ is called a **Darboux chart** (or **canonical coordinate system**) if on $U$,
$$\omega|_U = \sum_{i=1}^{n} dq^i \wedge dp_i.$$
The coordinates $q^i$ and $p_i$ are called canonically conjugate coordinates.

## Theorem

**Darboux's Theorem.** Let $(M, \omega)$ be a smooth $2n$-dimensional symplectic manifold and let $x_0 \in M$. There exists an open neighborhood $U$ of $x_0$ and a diffeomorphism $\varphi \colon U \to V \subset \mathbb{R}^{2n}$ with $\varphi(x_0) = 0$ such that
$$\varphi^{*}\omega_0 = \omega|_U, \qquad \omega_0 = \sum_{i=1}^{n} dq^i \wedge dp_i.$$

## Proof

Choose an initial chart around $x_0$ mapping $x_0$ to $0 \in \mathbb{R}^{2n}$ in which $\omega_0 = \sum_{i=1}^n dx^i \wedge dy_i$ satisfies $\omega|_{0} = \omega_0|_{0}$ (possible by symplectic linear algebra on $T_{x_0}M$). Define the family of closed two-forms $\omega_t = \omega_0 + t(\omega - \omega_0)$ for $t \in [0, 1]$. At the origin, $\omega_t|_0 = \omega_0|_0$ is nondegenerate for all $t \in [0, 1]$; by continuity of the determinant and compactness of $[0, 1]$, there is a convex ball $B$ around 0 on which $\omega_t$ is nondegenerate for every $t \in [0, 1]$.

Since $d(\omega - \omega_0) = 0$ on the star-shaped ball $B$, the Poincare lemma yields a smooth one-form $\alpha$ on $B$ with $d\alpha = \omega - \omega_0$; subtracting the constant one-form $\alpha|_0$ preserves $d\alpha$ and ensures $\alpha|_0 = 0$. Because $\omega_t$ is nondegenerate on $B$, there is a unique smooth time-dependent vector field $X_t$ on $B$ solving $\iota_{X_t}\omega_t = -\alpha$, with $X_t(0) = 0$. By compactness of $[0, 1]$ and $X_t(0) = 0$, there is a smaller neighborhood $U \subset B$ of 0 on which the flow $\psi_t$ of $X_t$ exists for all $t \in [0, 1]$ and remains in $B$. Differentiating $\psi_t^{*}\omega_t$ via Cartan's magic formula gives:
$$\frac{d}{dt}(\psi_t^{*}\omega_t) = \psi_t^{*}\!\left(\mathcal{L}_{X_t}\omega_t + \frac{d\omega_t}{dt}\right) = \psi_t^{*}\!\left(d(\iota_{X_t}\omega_t) + \iota_{X_t}d\omega_t + \omega - \omega_0\right) = \psi_t^{*}(-d\alpha + 0 + d\alpha) = 0.$$
Therefore $\psi_1^{*}\omega = \psi_1^{*}\omega_1 = \psi_0^{*}\omega_0 = \omega_0$ on $U$. Setting $\varphi = \psi_1^{-1}$ on $\psi_1(U)$ gives $\varphi^{*}\omega_0 = \omega$.

## Worked example

Consider the symplectic two-form on $\mathbb{R}^2$ given by $\omega = (1 + 2x)\,dx \wedge dy$ on the open half-plane $x > -1/2$, which is closed (every two-form on $\mathbb{R}^2$ is closed) and nondegenerate since $1 + 2x > 0$. To find explicit Darboux coordinates $(q, p)$ satisfying $dq \wedge dp = (1 + 2x)\,dx \wedge dy$, set $p = y$ and solve $dq = (1 + 2x)\,dx$. Integrating gives $q(x, y) = x + x^2$ with $q(0, 0) = 0$. Checking the exterior product:
$$dq \wedge dp = (1 + 2x)\,dx \wedge dy = \omega.$$
At the point $(x, y) = (2, 3)$, the Darboux coordinate is $q = 2 + 2^2 = 6$, while the Jacobian determinant of $(x, y) \mapsto (q, p)$ is $\partial(q, p)/\partial(x, y) = 1 + 2x = 5$, matching the area density of $\omega$.

## Counterexample

If closedness $d\omega = 0$ is dropped on a manifold of dimension $2n \ge 4$, Darboux's theorem fails. On $\mathbb{R}^4$ with coordinates $(x^1, x^2, y_1, y_2)$, take $\omega = (1 + (x^2)^2)\,dx^1 \wedge dy_1 + dx^2 \wedge dy_2$. It is nondegenerate on all of $\mathbb{R}^4$, yet $d\omega = 2x^2\,dx^2 \wedge dx^1 \wedge dy_1 \neq 0$. Because any pullback $\varphi^{*}(dq^1 \wedge dp_1 + dq^2 \wedge dp_2)$ is automatically closed ($d(\varphi^{*}\omega_0) = \varphi^{*}(d\omega_0) = 0$), no local diffeomorphism $\varphi$ can transform $\omega$ into $\omega_0$.

### Common mistake

Students sometimes infer from Darboux's theorem that every symplectic manifold is globally symplectomorphic to $\mathbb{R}^{2n}$ or $T^{*}Q$. Darboux's theorem is strictly local: the Moser flow only integrates up to $t = 1$ on a sufficiently small neighborhood where $\omega_t$ stays nondegenerate and $\omega - \omega_0$ is exact. Compact symplectic manifolds like $S^2$ or $T^2$ can never be globally symplectomorphic to $\mathbb{R}^2$.

## Related concepts

This lesson builds on Symplectic manifolds and nondegenerate two-forms and Lie derivative and flows. It provides the foundation for Symplectomorphisms and generating functions.
