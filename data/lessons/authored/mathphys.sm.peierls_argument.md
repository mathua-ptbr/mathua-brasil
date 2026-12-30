# Peierls contour argument for 2D Ising phase transition

Why does the 1D Ising chain remain disordered at every positive temperature, whereas the 2D square-lattice Ising model spontaneously magnetizes below a critical temperature $T_c > 0$? In 1936 Rudolf Peierls gave a breathtakingly geometric answer — made completely rigorous by Griffiths and Dobrushin — based on the competition between **energy and entropy of domain walls** (contours). Flipping a cluster of spins inside a sea of $+1$ spins costs energy proportional to the perimeter $|\gamma|$ of the enclosing contour, while the number of contours of length $|\gamma|$ grows exponentially as at most $3^{|\gamma|}$. At sufficiently low temperature, the Boltzmann penalty $e^{-2\beta J |\gamma|}$ crushes the combinatorial entropy $3^{|\gamma|}$, locking the bulk magnetization strictly positive!

## Dual-lattice contours and energy cost

Consider the 2D nearest-neighbor ferromagnetic Ising model ($J > 0, h = 0$) in a finite square box $\Lambda \Subset \mathbb{Z}^2$ with **all-plus boundary condition** ($\eta \equiv +1$ outside $\Lambda$). Between every pair of neighboring opposite spins ($\sigma_x \sigma_y = -1$), draw the unit segment on the dual lattice $(\mathbb{Z} + \frac{1}{2})^2$ perpendicular to the edge $\{x, y\}$. Because every dual vertex has an even number of incident segments (0, 2 or 4), the set of disagreed bonds decomposes into closed polygonal loops called **Peierls contours** $\gamma$. Each unit segment of $\gamma$ flips one bond from $-J$ to $+J$, raising the Hamiltonian by $2J$; therefore a contour of length $|\gamma| = \ell$ carries an exact energy cost $\Delta E(\gamma) = 2J\ell$!

## Spin-flip bijection and the Peierls probability bound

To bound the probability $\mu_\Lambda^{+}(\sigma_0 = -1)$ that the spin at the origin disagrees with the $+1$ boundary, observe that whenever $\sigma_0 = -1$, at least one Peierls contour $\gamma$ must surround the origin (since all boundary spins are $+1$). For any fixed contour $\gamma$, define the bijection $\Phi_\gamma$ on configurations containing $\gamma$ that flips every spin strictly inside $\gamma$ while leaving exterior spins untouched. This bijection **erases** $\gamma$ cleanly without creating or destroying any other contour, lowering the energy by exactly $2J|\gamma|$! Consequently,
$$\mu_\Lambda^{+}(\gamma \text{ occurs}) = \frac{\sum_{\sigma \ni \gamma} e^{-\beta H_\Lambda^+(\sigma)}}{\sum_{\sigma} e^{-\beta H_\Lambda^+(\sigma)}} \le \frac{\sum_{\sigma \ni \gamma} e^{-\beta H_\Lambda^+(\sigma)}}{\sum_{\sigma \ni \gamma} e^{-\beta H_\Lambda^+(\Phi_\gamma(\sigma))}} = e^{-2\beta J |\gamma|}.$$

## Energy-entropy balance and proof of spontaneous magnetization

How many closed contours of even length $\ell \ge 4$ surround the origin 0? Any such contour must cross the positive $x$-axis at some half-integer point $(k + \frac{1}{2}, 0)$ with $0 \le k < \ell/2$ (at most $\ell/2$ starting positions); each subsequent dual step chooses from at most 3 directions (never backtracking; even tighter, $3^{\ell - 1}$). Thus the number $N(\ell)$ of contours of length $\ell$ enclosing the origin obeys $N(\ell) \le \frac{\ell}{2}\cdot 3^{\ell - 1} < \ell \cdot 3^\ell$. Summing $\mu_\Lambda^{+}(\gamma)$ over all enclosing contours gives
$$\mu_\Lambda^{+}(\sigma_0 = -1) \le \sum_{\ell = 4, 6, 8, \dots} N(\ell)\,e^{-2\beta J \ell} \le \sum_{\ell = 4, 6, \dots} \ell\bigl(3e^{-2\beta J}\bigr)^\ell.$$
Whenever $3e^{-2\beta J} < 1$ (i.e. $\beta J > \frac{1}{2}\ln 3$) and sufficiently large so the series sums strictly below $1/2$, we obtain $\langle \sigma_0 \rangle_\Lambda^{+} = 1 - 2\mu_\Lambda^{+}(\sigma_0 = -1) > 0$ **uniformly in $\Lambda$**, proving $\mu^+ \neq \mu^-$ and a phase transition in 2D!

## Definition

For an Ising configuration $\sigma \in \{-1, +1\}^\Lambda$ with $+$ boundary conditions on $\Lambda \Subset \mathbb{Z}^2$, a **Peierls contour** $\gamma$ is a connected closed loop of unit edges on the dual lattice $(\mathbb{Z} + \frac{1}{2})^2$ separating $+1$ spins from $-1$ spins (resolving 4-valent vertices by a fixed consistent splitting rule). Its **length** $|\gamma|$ is the number of dual edges in $\gamma$ (always an even integer $\ge 4$ on $\mathbb{Z}^2$).

## Theorem

**Peierls Theorem (2D Ising Phase Transition).** For the two-dimensional nearest-neighbor ferromagnetic Ising model on $\mathbb{Z}^2$ at zero magnetic field ($h = 0, J > 0$), there exists a finite inverse temperature $\beta_0 < \infty$ such that for all $\beta > \beta_0$,
$$\lim_{\Lambda \uparrow \mathbb{Z}^2} \langle \sigma_0 \rangle_\Lambda^{+} = m^{*}(\beta) > 0,$$
while by spin-flip symmetry $\lim_{\Lambda \uparrow \mathbb{Z}^2} \langle \sigma_0 \rangle_\Lambda^{-} = -m^{*}(\beta) < 0$. Hence $|\mathcal{G}(\gamma)| \ge 2$ and spontaneous symmetry breaking occurs.

## Proof

Let $\mathcal{C}_0$ denote the set of all closed contours on the dual lattice enclosing the origin $0 \in \Lambda$. If $\sigma_0 = -1$, because $\eta \equiv +1$ on $\Lambda^c$, the finite connected cluster of $-1$ spins containing 0 has an outer boundary contour $\gamma \in \mathcal{C}_0$. By the union bound,
$$\mu_\Lambda^{+}(\sigma_0 = -1) \le \sum_{\gamma \in \mathcal{C}_0} \mu_\Lambda^{+}(\gamma \in \Gamma(\sigma)).$$
For each fixed $\gamma \in \mathcal{C}_0$, let $E_\gamma = \{\sigma \in \Omega_\Lambda : \gamma \in \Gamma(\sigma)\}$ and define the spin-flip map $\Phi_\gamma \colon E_\gamma \to \Omega_\Lambda$ that reverses $\sigma_x \mapsto -\sigma_x$ for all $x \in \operatorname{Int}(\gamma)$ and leaves $\sigma_x$ unchanged outside $\gamma$. Clearly $\Phi_\gamma$ is injective. Moreover, reversing all spins inside $\gamma$ preserves the relative sign of every interior bond and every exterior bond while aligning every bond crossing $\gamma$ (switching $\sigma_x\sigma_y = -1$ to $+1$). Hence $H_\Lambda^{+}(\Phi_\gamma(\sigma)) = H_\Lambda^{+}(\sigma) - 2J|\gamma|$, so $e^{-\beta H_\Lambda^+(\sigma)} = e^{-2\beta J|\gamma|}e^{-\beta H_\Lambda^+(\Phi_\gamma(\sigma))}$. Summing over $\sigma \in E_\gamma$ gives
$$\mu_\Lambda^{+}(E_\gamma) = \frac{\sum_{\sigma \in E_\gamma} e^{-2\beta J|\gamma|}e^{-\beta H_\Lambda^+(\Phi_\gamma(\sigma))}}{\sum_{\omega \in \Omega_\Lambda} e^{-\beta H_\Lambda^+(\omega)}} \le e^{-2\beta J|\gamma|} \frac{\sum_{\omega \in \Phi_\gamma(E_\gamma)} e^{-\beta H_\Lambda^+(\omega)}}{\sum_{\omega \in \Omega_\Lambda} e^{-\beta H_\Lambda^+(\omega)}} \le e^{-2\beta J|\gamma|}.$$
For any even $\ell \ge 4$, a contour $\gamma \in \mathcal{C}_0$ of length $\ell$ crosses the ray $[0, \infty) \times \{0\}$ at some point $(k + \frac{1}{2}, 0)$ with $0 \le k \le \frac{\ell}{2} - 1$ (at most $\ell/2$ choices) and is traced as a non-backtracking walk of $\ell$ steps from that vertical edge (at most $3^{\ell - 1}$ choices). Setting $x = 3e^{-2\beta J} < 1$,
$$\mu_\Lambda^{+}(\sigma_0 = -1) \le \sum_{m=2}^{\infty} m\cdot 3^{2m-1} e^{-4\beta J m} = \frac{1}{3}\sum_{m=2}^{\infty} m (x^2)^m = \frac{x^4(2 - x^2)}{3(1 - x^2)^2}.$$
Because the right-hand side is independent of $\Lambda$ and approaches 0 as $\beta \to \infty$ ($x \to 0$), there is $\beta_0$ (explicitly $x \le 0.72$, i.e. $\beta J \ge 0.72$) such that $\mu_\Lambda^{+}(\sigma_0 = -1) < 1/2$ for all $\Lambda \ni 0$. Hence $\langle \sigma_0 \rangle_\Lambda^{+} = 1 - 2\mu_\Lambda^{+}(\sigma_0 = -1) > 0$ uniformly in $\Lambda$, proving $m^{*}(\beta) > 0$.

## Worked example

Consider a rectangular block of $3 \times 4$ flipped $(-1)$ spins embedded inside a sea of $+1$ spins on $\mathbb{Z}^2$ with coupling $J = 2$. Its enclosing Peierls contour is a dual rectangle of perimeter $\ell = 2(3 + 4) = 14$. The exact energy penalty of flipping this cluster is
$$\Delta E = 2J\ell = 2(2)(14) = 56.$$
At inverse temperature $\beta = 0.5$, the Peierls upper bound on the probability of this specific contour is $e^{-2\beta J\ell} = e^{-2(0.5)(2)(14)} = e^{-28}$. For the general Peierls sum with $x = 3e^{-2\beta J}$, setting $\beta J = 1$ gives $x = 3e^{-2} \approx 0.4060$ and $x^2 \approx 0.1648$, yielding the rigorous bound $\mu_\Lambda^{+}(\sigma_0 = -1) \le \frac{(0.1648)^2(2 - 0.1648)}{3(1 - 0.1648)^2} \approx 0.0238$, which forces magnetization $\langle \sigma_0 \rangle^{+} \ge 1 - 2(0.0238) = 0.9524 > 0$!

## Counterexample

Why does the Peierls argument **fail in dimension $d = 1$**? On a finite interval $\{-L, \dots, L\} \subset \mathbb{Z}$ with $+$ boundary conditions, flipping a contiguous interval of $-1$ spins containing the origin creates only **two** domain-wall kinks (at $-a - \frac{1}{2}$ and $+b + \frac{1}{2}$), so the energy cost is $\Delta E = 4J$ **independent of the cluster size**! Meanwhile the number of positions for those two kinks grows as $L^2 \to \infty$ as $L \to \infty$. Thus $\sum \text{entropy} \cdot e^{-4\beta J} \sim L^2 e^{-4\beta J} \to \infty$ for every finite $\beta > 0$: entropy always overwhelms constant energy cost in 1D, destroying long-range order at every $T > 0$!

### Common mistake

Students often mistake the Peierls threshold $\beta_0$ (where the upper bound on $\mu^+(\sigma_0 = -1)$ crosses $1/2$) for the exact Onsager critical point $\beta_c J = \frac{1}{2}\ln(1 + \sqrt{2}) \approx 0.4407$. Peierls' union bound is a **sufficient** condition for ordering ($\beta_0 J \approx 0.72 > \beta_c J$) because it overcounts self-intersecting walks and drops the negative inclusion-exclusion overlaps between multiple contours; its purpose is to prove rigorously that $T_c > 0$, not to compute $T_c$ exactly.

## Related concepts

This lesson builds on Infinite-volume Gibbs states and DLR equations and Transfer-matrix solution of the one-dimensional Ising model. It is the archetype of Pirogov-Sinai low-temperature contour expansions in statistical mechanics.
