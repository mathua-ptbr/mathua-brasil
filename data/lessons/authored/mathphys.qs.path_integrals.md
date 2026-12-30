# Trotter product formula and Feynman path integrals

When a Hamiltonian splits into noncommuting kinetic and potential parts $H = T + V$, the exponential fails to factorize: $e^{-it(T+V)} \neq e^{-itT}e^{-itV}$. Yet over an infinitesimal time slice $\Delta t = t/n$, the Baker-Campbell-Hausdorff error is $O((\Delta t)^2)$, so repeating $n$ alternating slices accumulates only $O(n(\Delta t)^2) = O(t^2/n) \to 0$. The Trotter product formula makes this splitting rigorous for unbounded self-adjoint operators and, when written out as an $n$-fold position integral, directly produces Feynman's time-sliced path integral weighted by the classical action $e^{iS/\hbar}$.

## Operator splitting and the Lie-Trotter theorem

For finite-dimensional matrices $A$ and $B$, Sophus Lie proved $\lim_{n \to \infty}(e^{A/n}e^{B/n})^n = e^{A+B}$ because $e^{A/n}e^{B/n} = e^{(A+B)/n + \frac{1}{2n^2}[A, B] + O(n^{-3})}$. Hale Trotter (1959) extended this to unbounded self-adjoint operators: if $A$ and $B$ are self-adjoint and $A + B$ is essentially self-adjoint on $\mathcal{D}(A) \cap \mathcal{D}(B)$, then $(e^{-itA/n}e^{-itB/n})^n \to e^{-it\overline{(A+B)}}$ strongly for all $t \in \mathbb{R}$; similarly for contraction semigroups $(e^{-\beta A/n}e^{-\beta B/n})^n \to e^{-\beta(A+B)}$ when $A, B \ge 0$. Symmetric Strang splitting $e^{-i\Delta t B/2}e^{-i\Delta t A}e^{-i\Delta t B/2}$ cancels the $O((\Delta t)^2)$ commutator error, improving the global error from $O(t^2/n)$ to $O(t^3/n^2)$.

## From time slicing to the Feynman action functional

Apply the Trotter formula to $H = H_0 + V$ on $L^2(\mathbb{R})$ with $H_0 = -\frac{\hbar^2}{2m}\frac{d^2}{dx^2}$ and slice $\Delta t = t/n$. The free propagator kernel is $K_0(x, y; \Delta t) = \sqrt{\frac{m}{2\pi i\hbar\Delta t}}\exp\!\left(\frac{im(x-y)^2}{2\hbar\Delta t}\right)$. Inserting $n-1$ resolutions of the identity into $(e^{-i\Delta t H_0/\hbar}e^{-i\Delta t V/\hbar})^n\psi(x_n)$ yields
$$\psi_n(x_n, t) = \left(\frac{m}{2\pi i\hbar\Delta t}\right)^{n/2}\int_{\mathbb{R}^n} \exp\!\left(\frac{i}{\hbar}\sum_{j=1}^{n}\Delta t\left[\frac{m}{2}\left(\frac{x_j - x_{j-1}}{\Delta t}\right)^2 - V(x_{j-1})\right]\right)\psi(x_0)\,dx_0\cdots dx_{n-1}.$$
The Riemann sum in the exponent is precisely the discretized classical action $S_n = \sum_{j=1}^n \Delta t\,L(x_j, \dot{x}_j)$, converging formally to $S[x] = \int_0^t \left(\frac{1}{2}m\dot{x}^2 - V(x)\right)ds$.

## Stationary phase and the classical limit hbar -> 0

Unlike the Euclidean Wiener integral, Cameron's theorem (1960) proves there is **no countably additive complex measure** on path space reproducing the real-time Feynman kernel. Instead, the time-sliced limit must be interpreted via Trotter products, analytic continuation from Euclidean time or Fresnel oscillatory integrals. As $\hbar \to 0$, rapid oscillations of $e^{iS[x]/\hbar}$ cancel destructively except near paths where the first variation $\delta S[x] = 0$, recovering the Euler-Lagrange equations of classical mechanics.

## Definition

Let $A$ and $B$ be self-adjoint operators on $\mathcal{H}$ such that $A + B$ is essentially self-adjoint on $\mathcal{D}(A) \cap \mathcal{D}(B)$ with closure $C = \overline{A + B}$. The **$n$-slice Lie-Trotter product** at time $t \in \mathbb{R}$ is $U_n(t) = (e^{-itA/n}e^{-itB/n})^n$. For a one-dimensional particle of mass $m$ in potential $V$, the **time-sliced classical action** along waypoints $(x_0, x_1, \dots, x_n)$ with step $\Delta t = t/n$ is
$$S_n(x_0, \dots, x_n) = \sum_{j=1}^{n} \Delta t\left[\frac{m}{2}\left(\frac{x_j - x_{j-1}}{\Delta t}\right)^2 - V(x_{j-1})\right].$$

## Theorem

**Trotter Product Formula.** Let $A$ and $B$ be self-adjoint operators on $\mathcal{H}$ such that $A + B$ is essentially self-adjoint on $\mathcal{D}(A) \cap \mathcal{D}(B)$, and let $C = \overline{A + B}$. Then for every $\psi \in \mathcal{H}$ and every $t \in \mathbb{R}$,
$$\lim_{n \to \infty} \bigl(e^{-itA/n}e^{-itB/n}\bigr)^n \psi = e^{-itC}\psi \qquad \text{in }\mathcal{H}.$$

## Proof

Write $V(s) = e^{-isA}e^{-isB}$ and $U(s) = e^{-isC}$ for $s \in \mathbb{R}$; both are unitary operators. For any $\psi \in \mathcal{H}$, telescoping the difference $V(t/n)^n\psi - U(t/n)^n\psi$ gives
$$V(t/n)^n\psi - U(t/n)^n\psi = \sum_{k=0}^{n-1} V(t/n)^k \bigl(V(t/n) - U(t/n)\bigr) U(t/n)^{n-1-k}\psi.$$
Taking norms and using unitarity of $V(t/n)$ yields
$$\bigl\|V(t/n)^n\psi - U(t)\psi\bigr\| \le n \sup_{0 \le r \le t} \left\|\frac{V(t/n) - U(t/n)}{t/n} U(r)\psi\right\| \cdot \frac{|t|}{n} = |t| \sup_{0 \le r \le t} \left\|\frac{V(s) - U(s)}{s} U(r)\psi\right\|_{s = t/n}.$$
Now check the strong derivative at $s = 0$ on $\mathcal{D}_0 = \mathcal{D}(A) \cap \mathcal{D}(B)$. For any $\phi \in \mathcal{D}_0$,
$$\frac{V(s)\phi - \phi}{s} = e^{-isA}\frac{e^{-isB}\phi - \phi}{s} + \frac{e^{-isA}\phi - \phi}{s} \xrightarrow{s \to 0} -iB\phi - iA\phi = -iC\phi = \lim_{s \to 0}\frac{U(s)\phi - \phi}{s}.$$
Hence $\lim_{s \to 0} \frac{V(s) - U(s)}{s}\phi = 0$ for every $\phi \in \mathcal{D}_0$. Because $\mathcal{D}_0$ is a core for $C$, the resolvent $(C + iI)^{-1}$ maps the dense subspace $(C + iI)\mathcal{D}_0$ onto $\mathcal{D}_0$. Applying the uniform boundedness principle (via Chernoff's lemma on the family $s^{-1}(V(s) - I)$ against $(C + iI)^{-1}$) extends $\lim_{s \to 0} \|s^{-1}(V(s) - U(s))U(r)\psi\| = 0$ uniformly over compact $r \in [0, t]$ for all $\psi$ in the dense set $\mathcal{D}(C)$ (and by unitarity of $V(t/n)^n$ and $U(t)$, to all $\psi \in \mathcal{H}$).

## Worked example

Consider a free particle of mass $m = 2$ moving from $x_0 = 0$ to $x_2 = 6$ in total time $t = 2$ with $n = 2$ slices ($\Delta t = 1$) along a piecewise-linear path through $x_1 = 2$ in a constant potential $V(x) = 3$. The sliced velocities are $v_1 = (2 - 0)/1 = 2$ and $v_2 = (6 - 2)/1 = 4$. The time-sliced classical action is
$$S_2 = \Delta t\left(\frac{1}{2}m v_1^2 - V\right) + \Delta t\left(\frac{1}{2}m v_2^2 - V\right) = 1\cdot(4 - 3) + 1\cdot(16 - 3) = 1 + 13 = 14.$$
Compare with the stationary classical path $x_{\mathrm{cl}}(s) = 3s$ passing through $x_1 = 3$ ($v_1 = v_2 = 3$): its action is $S_{\mathrm{cl}} = 1\cdot(9 - 3) + 1\cdot(9 - 3) = 12 < 14$, illustrating Hamilton's least-action principle. For $2 \times 2$ Pauli matrices $A = \sigma_x$ and $B = \sigma_z$, the commutator norm is $\|[A, B]\| = \|2i\sigma_y\| = 2$, controlling the $O(t^2/n)$ Trotter splitting error.

## Counterexample

Essential self-adjointness of $A + B$ on $\mathcal{D}(A) \cap \mathcal{D}(B)$ is indispensable. If $A$ and $B$ are self-adjoint yet $\mathcal{D}(A) \cap \mathcal{D}(B) = \{0\}$, $A + B$ is not even densely defined. More subtly, take two self-adjoint operators $A, B \ge 0$ whose algebraic sum on $\mathcal{D}(A) \cap \mathcal{D}(B)$ is symmetric yet has nonzero deficiency indices (not essentially self-adjoint): then $(e^{-\beta A/n}e^{-\beta B/n})^n$ still converges to the **form sum** $e^{-\beta(A \dot{+} B)}$ (Kato's theorem), whereas the unitary Trotter product $(e^{-itA/n}e^{-itB/n})^n$ can fail to converge to a chosen operator extension or fail to distinguish among inequivalent self-adjoint extensions!

### Common mistake

Students often assert that the Feynman path integral is defined by an actual complex probability measure $\mu_F$ on $C([0, t], \mathbb{R})$ analogous to Wiener measure. Cameron's theorem proves that no countably additive complex measure of finite total variation exists for $\exp(\frac{im}{2\hbar}\int \dot{x}^2\,ds)\mathcal{D}x$ because the Fresnel density $(2\pi i\Delta t)^{-1/2}$ has total $L^1$ norm $\infty$ (and even for Gaussian-regularized complex variance $\sigma^2 = \epsilon + i$, the $n$-slice total variation blows up like $(1 + \epsilon^{-2})^{n/4} \to \infty$).

## Related concepts

This lesson builds on Wiener measure and the Feynman-Kac formula. It bridges quantum mechanics with Euclidean quantum field theory and Hamiltonian simulation algorithms.
