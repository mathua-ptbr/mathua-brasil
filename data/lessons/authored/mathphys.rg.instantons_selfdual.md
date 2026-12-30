# Self-dual Yang-Mills fields and BPST instantons

The Yang-Mills field equations $d_A(\star F) = 0$ are a daunting system of coupled second-order nonlinear PDEs. Yet in four-dimensional Euclidean spacetime, Belavin, Polyakov, Schwartz and Tyupkin (BPST, 1975) discovered a geometric miracle: completing the square inside the Yang-Mills action splits $S_{\mathrm{YM}}[A]$ into a strictly nonnegative integral of $|F \mp \star F|^2$ plus a **topological invariant** — the second Chern number $k \in \mathbb{Z}$! Consequently, any connection solving the **first-order** self-duality equation $\star F = \pm F$ automatically solves the full second-order Yang-Mills equations and achieves the exact **absolute minimum** of the action $S_{\mathrm{YM}} = \frac{8\pi^2 |k|}{g^2}$ in its topological sector!

## Hodge duality in 4D Euclidean space and the Bogomolny bound

On an oriented 4D Riemannian manifold (such as $\mathbb{R}^4$ or $S^4$), the Hodge star $\star \colon \Omega^2 \to \Omega^2$ satisfies $\star^2 = +1$, splitting every curvature two-form orthogonally into self-dual ($F_+ = \frac{1}{2}(F + \star F)$ with $\star F_+ = +F_+$) and anti-self-dual ($F_- = \frac{1}{2}(F - \star F)$ with $\star F_- = -F_-$) parts. Expanding the nonnegative integral $-\frac{1}{2g^2}\int \operatorname{Tr}((F \mp \star F) \wedge \star(F \mp \star F)) \ge 0$ yields the **Bogomolny topological lower bound**:
$$S_{\mathrm{YM}}[A] = -\frac{1}{2g^2}\int \operatorname{Tr}(F \wedge \star F) \ge \frac{1}{2g^2}\left|\int \operatorname{Tr}(F \wedge F)\right| = \frac{8\pi^2 |k|}{g^2},$$
where $k = -\frac{1}{8\pi^2}\int \operatorname{Tr}(F \wedge F) \in \mathbb{Z}$ is the **instanton number** (Pontryagin / second Chern number, with $\operatorname{Tr}(T_a T_b) = -\frac{1}{2}\delta_{ab}$). Equality holds if and only if $\star F = +F$ ($k > 0$, **instanton**) or $\star F = -F$ ($k < 0$, **anti-instanton**).

## Why self-duality implies the full Yang-Mills equations

Whenever $\star F = \pm F$, substituting directly into the automatic Bianchi identity $d_A F = 0$ gives
$$d_A(\star F) = \pm d_A F = 0!$$
Thus every solution of the first-order self-duality PDE automatically solves the second-order Yang-Mills equation and minimizes the action within its homotopy class. Physically, Euclidean instantons describe nonperturbative quantum tunneling events between topologically distinct gauge vacua, weighted by the tunneling amplitude $e^{-S_{\mathrm{YM}}} = e^{-8\pi^2 |k|/g^2}$ (invisible to all orders in perturbation theory because $e^{-c/g^2}$ has identically zero Taylor series at $g = 0$!).

## Explicit BPST instanton and moduli space dimension

For $G = \mathrm{SU}(2)$ on $\mathbb{R}^4$, the explicit $k = 1$ **BPST instanton** centered at $x_0 \in \mathbb{R}^4$ with arbitrary scale size $\rho > 0$ has potential $A_\mu(x) = \frac{|x - x_0|^2}{|x - x_0|^2 + \rho^2} g(x)^{-1}\partial_\mu g(x)$ (where $g(x) = \frac{(x_4 - x_{0,4})I + i(\mathbf{x} - \mathbf{x}_0)\cdot\boldsymbol{\sigma}}{|x - x_0|} \in \mathrm{SU}(2)$ winds once around $S^3_\infty \to \mathrm{SU}(2) \cong S^3$, realizing $\pi_3(\mathrm{SU}(2)) \cong \mathbb{Z}$). Its curvature density peaks at $x_0$ as $\frac{192\rho^4}{(|x - x_0|^2 + \rho^2)^4}$ and integrates cleanly to $S_{\mathrm{YM}} = \frac{8\pi^2}{g^2}$ independent of $\rho$ (by 4D conformal invariance!). By the Atiyah-Hitchin-Singer index theorem, the moduli space of charge-$k$ $\mathrm{SU}(2)$ instantons on $S^4$ (modulo framed gauge transformations) has dimension $8k - 3$ (for $k = 1$: 4 position coordinates $x_0$ plus 1 scale size $\rho$, totaling 5!).

## Definition

Let $A$ be a finite-action connection on a principal $\mathrm{SU}(N)$-bundle over Euclidean $\mathbb{R}^4$ (extending by Uhlenbeck's theorem to $S^4$) with anti-Hermitian curvature $F = \frac{1}{2}F_{\mu\nu}dx^\mu \wedge dx^\nu$ and $\operatorname{Tr}(T_a T_b) = -\frac{1}{2}\delta_{ab}$. The **topological charge** (**instanton number**) is
$$k = -\frac{1}{8\pi^2}\int_{\mathbb{R}^4} \operatorname{Tr}(F \wedge F) = \frac{1}{32\pi^2}\int_{\mathbb{R}^4} F_{\mu\nu}^a (\star F)^{a\mu\nu}\,d^4 x \in \mathbb{Z}.$$
The connection $A$ is **self-dual** (an **instanton**) if $\star F = +F$ and **anti-self-dual** (an **anti-instanton**) if $\star F = -F$.

## Theorem

**Bogomolny Bound for 4D Euclidean Yang-Mills.** For every smooth finite-action $\mathrm{SU}(N)$ connection $A$ on $\mathbb{R}^4$ with instanton number $k \in \mathbb{Z}$,
$$S_{\mathrm{YM}}[A] \ge \frac{8\pi^2 |k|}{g^2},$$
with equality if and only if $A$ is self-dual ($\star F = +F$, when $k \ge 0$) or anti-self-dual ($\star F = -F$, when $k \le 0$). Moreover, every (anti-)self-dual connection automatically satisfies the Yang-Mills equation $d_A(\star F) = 0$.

## Proof

Because the Euclidean inner product $-\operatorname{Tr}(\alpha \wedge \star\alpha)$ on $\mathfrak{su}(N)$-valued two-forms is strictly positive definite, we have for either choice of sign $\pm$:
$$0 \le -\frac{1}{2g^2}\int_{\mathbb{R}^4} \operatorname{Tr}\bigl((F \mp \star F) \wedge \star(F \mp \star F)\bigr).$$
Expand the integrand using $\star^2 = +1$ on two-forms in 4D Euclidean space and $\operatorname{Tr}(\star F \wedge F) = \operatorname{Tr}(F \wedge \star F)$ (since two-forms commute under $\wedge$ and trace is cyclic):
$$(F \mp \star F) \wedge \star(F \mp \star F) = F \wedge \star F + (\star F) \wedge F \mp 2 F \wedge F = 2(F \wedge \star F) \mp 2(F \wedge F).$$
Substituting into the inequality yields
$$0 \le -\frac{1}{g^2}\int_{\mathbb{R}^4} \operatorname{Tr}(F \wedge \star F) \pm \frac{1}{g^2}\int_{\mathbb{R}^4} \operatorname{Tr}(F \wedge F) = 2 S_{\mathrm{YM}}[A] \mp \frac{16\pi^2 k}{g^2}.$$
Dividing by 2 gives BOTH $S_{\mathrm{YM}}[A] \ge +\frac{8\pi^2 k}{g^2}$ and $S_{\mathrm{YM}}[A] \ge -\frac{8\pi^2 k}{g^2}$, so $S_{\mathrm{YM}}[A] \ge \frac{8\pi^2 |k|}{g^2}$! Equality occurs if and only if $F \mp \star F = 0$ identically, i.e. $\star F = \pm F$. Finally, whenever $\star F = \pm F$, the Bianchi identity $d_A F = 0$ immediately gives $d_A(\star F) = \pm d_A F = 0$.

## Worked example

Compute the exact BPST instanton action, moduli space dimension and self-dual field relation for an $\mathrm{SU}(2)$ instanton of topological charge $k = 3$ at gauge coupling $g = 2$:
- Minimum Euclidean action:
$$S_{\mathrm{YM}} = \frac{8\pi^2 |k|}{g^2} = \frac{8\pi^2 (3)}{4} = 6\pi^2 \approx 59.22.$$
- Dimension of the unframed $\mathrm{SU}(2)$ instanton moduli space on $S^4$ (for $k \ge 1$): $\dim \mathcal{M}_k = 8k - 3 = 8(3) - 3 = 21$ (and for general $\mathrm{SU}(N)$: $4Nk - N^2 + 1$ for sufficiently large $k$, or $4Nk$ framed!).
- Checking $\star F = +F$ in components ($\varepsilon_{1234} = +1$): $F_{12}^a = F_{34}^a$, $F_{13}^a = -F_{24}^a$ and $F_{14}^a = F_{23}^a$, i.e. Euclidean electric and magnetic fields are equal ($\mathbf{E}^a = \mathbf{B}^a$)!

## Counterexample

Real-valued self-dual instantons exist ONLY in **Euclidean signature** $(+, +, +, +)$ and ONLY for **non-abelian** (or compact manifold) bundles! In **Minkowski signature** $(-, +, +, +)$, the Hodge star on two-forms satisfies $\star^2 = -1$ (NOT $+1$!), so its eigenvalues are $\pm i$! Consequently, $\star F = \pm F$ has NO nonzero real-valued solutions in Minkowski spacetime ($F = \star^2 F = -F \implies F = 0$): instantons are strictly Euclidean tunneling configurations! Moreover, for abelian $G = \mathrm{U}(1)$ on $\mathbb{R}^4$, $\pi_3(\mathrm{U}(1)) = 0$, so there are NO nontrivial finite-action $\mathrm{U}(1)$ instantons on $\mathbb{R}^4$!

### Common mistake

Students frequently assume that every finite-action solution of the 4D Euclidean Yang-Mills equations $d_A(\star F) = 0$ must be self-dual or anti-self-dual. While every **local minimum** in $k = \pm 1$ is (anti-)self-dual, Sibner, Sibner and Uhlenbeck (1989) proved that non-minimal **saddle-point** solutions of $d_A(\star F) = 0$ exist on $S^4$ (even in the $k = 0$ sector!) that satisfy neither $\star F = +F$ nor $\star F = -F$.

## Related concepts

This lesson builds on Yang-Mills curvature, action and field equations and Chern classes and Chern-Weil theory. It provides the foundation for Chern-Simons forms, monopoles and topological invariants.
