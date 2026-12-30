# Relative boundedness and the Kato-Rellich theorem

Proving directly that an atomic or molecular Hamiltonian $H = -\Delta + V(x)$ is self-adjoint is daunting when the Coulomb potential $V(x) = -Z/|x|$ diverges at the nucleus. The Kato-Rellich theorem resolves this perturbatively: if a symmetric perturbation $V$ is controlled by a known self-adjoint base operator $A$ with relative bound $a < 1$, then $A + V$ remains self-adjoint on the exact same domain $\mathcal{D}(A)$ without acquiring extra boundary conditions. Kato's landmark 1951 application of this theorem proved the fundamental self-adjointness of all nonrelativistic atomic and molecular Hamiltonians.

## Operator-bounded perturbations and relative bounds

Let $A$ be a self-adjoint operator on $\mathcal{H}$. A linear operator $B$ is **$A$-bounded** if $\mathcal{D}(A) \subset \mathcal{D}(B)$ and there exist nonnegative constants $a, b \ge 0$ such that
$$\|B\psi\| \le a\|A\psi\| + b\|\psi\| \qquad \text{for all }\psi \in \mathcal{D}(A).$$
The infimum $a_0$ of all admissible $a$ is called the **$A$-bound** of $B$. Whenever $a_0 = 0$, $B$ is called **infinitesimally $A$-bounded** (for every $\varepsilon > 0$ there is $b_\varepsilon$ with $\|B\psi\| \le \varepsilon\|A\psi\| + b_\varepsilon\|\psi\|$). Bounded operators always have $A$-bound $a_0 = 0$ with $b = \|B\|$.

## The Kato-Rellich theorem and Neumann series resolvent

The Kato-Rellich theorem guarantees that if $A$ is self-adjoint and $B$ is symmetric with $A$-bound $a_0 < 1$, then $A + B$ is self-adjoint on $\mathcal{D}(A)$ and essentially self-adjoint on any core of $A$. The proof reduces self-adjointness to surjectivity of $A + B \pm i\mu I$ for large $\mu > 0$: factoring out $(A \pm i\mu I)$ yields $I + B(A \pm i\mu I)^{-1}$, whose perturbation norm $\|B(A \pm i\mu I)^{-1}\| \le a + b/\mu$ drops strictly below 1 for $\mu > b/(1-a)$, making it invertible by a convergent Neumann series.

## Application to Coulomb and L^2 + L^infinity potentials

In $\mathbb{R}^3$, Sobolev embedding gives $\|\psi\|_\infty \le c_1\|\Delta\psi\|_2 + c_2\|\psi\|_2$ with $c_1$ arbitrarily small. Splitting the Coulomb potential $V(x) = -Z/|x|$ into a square-integrable short-range part $V_1 = V\mathbf{1}_{|x|\le R} \in L^2(\mathbb{R}^3)$ and a bounded tail $V_2 = V\mathbf{1}_{|x|>R} \in L^{\infty}(\mathbb{R}^3)$ shows that $V$ is infinitesimally $(-\Delta)$-bounded ($a_0 = 0$). Hence $H = -\Delta - Z/|x|$ is self-adjoint on the Sobolev space $\mathcal{D}(-\Delta) = H^2(\mathbb{R}^3)$ and bounded from below!

## Definition

Let $A$ and $B$ be linear operators on a Hilbert space $\mathcal{H}$. The operator $B$ is **relatively bounded with respect to $A$** (or **$A$-bounded**) if $\mathcal{D}(A) \subset \mathcal{D}(B)$ and there exist real constants $a \ge 0$ and $b \ge 0$ such that
$$\|B\psi\| \le a\|A\psi\| + b\|\psi\| \qquad \text{for all }\psi \in \mathcal{D}(A).$$
The **relative bound** ($A$-bound) of $B$ is $a_0 = \inf\{a \ge 0 : \exists\, b \ge 0 \text{ satisfying the inequality above}\}$.

## Theorem

**Kato-Rellich Theorem.** Let $A$ be self-adjoint on $\mathcal{D}(A) \subset \mathcal{H}$ and let $B$ be symmetric with $\mathcal{D}(A) \subset \mathcal{D}(B)$ and $A$-bound $a_0 < 1$ (so $\|B\psi\| \le a\|A\psi\| + b\|\psi\|$ for some $0 \le a < 1$ and $b \ge 0$). Then:
1. $A + B$ is self-adjoint on $\mathcal{D}(A + B) = \mathcal{D}(A)$;
2. $A + B$ is essentially self-adjoint on any core of $A$;
3. If $A \ge m I$ is bounded below, then $A + B$ is bounded below by $m - \max\!\left(\frac{b}{1-a},\, a|m| + b\right)$.

## Proof

Because $A$ and $B$ are symmetric on $\mathcal{D}(A)$, $A + B$ is symmetric on $\mathcal{D}(A)$. By the fundamental criterion for self-adjointness, it suffices to find $\mu > 0$ such that $\operatorname{Ran}(A + B \pm i\mu I) = \mathcal{H}$. Since $A$ is self-adjoint, $(A \pm i\mu I) \colon \mathcal{D}(A) \to \mathcal{H}$ is bijective for every $\mu > 0$. By the spectral theorem for $A$, for any $\phi \in \mathcal{H}$ and $\psi = (A \pm i\mu I)^{-1}\phi \in \mathcal{D}(A)$:
$$\|A\psi\| = \|A(A \pm i\mu I)^{-1}\phi\| \le \|\phi\|, \qquad \|\psi\| = \|(A \pm i\mu I)^{-1}\phi\| \le \frac{1}{\mu}\|\phi\|$$
(since $|\lambda/(\lambda \pm i\mu)| \le 1$ and $|1/(\lambda \pm i\mu)| \le 1/\mu$ for all $\lambda \in \mathbb{R}$). Substituting into the relative bound yields
$$\|B(A \pm i\mu I)^{-1}\phi\| \le a\|A\psi\| + b\|\psi\| \le \left(a + \frac{b}{\mu}\right)\|\phi\|.$$
Because $a < 1$, we can choose $\mu > \frac{b}{1 - a}$ so that $q = a + \frac{b}{\mu} < 1$. Then the bounded operator $K_\pm = B(A \pm i\mu I)^{-1}$ has $\|K_\pm\| \le q < 1$, so $I + K_\pm$ is invertible on $\mathcal{H}$ via the convergent Neumann series $\sum_{k=0}^\infty (-K_\pm)^k$. Finally,
$$(A + B \pm i\mu I)(A \pm i\mu I)^{-1} = I + B(A \pm i\mu I)^{-1} = I + K_\pm$$
is surjective onto $\mathcal{H}$, which forces $\operatorname{Ran}(A + B \pm i\mu I) = \mathcal{H}$. Hence $A + B$ is self-adjoint on $\mathcal{D}(A)$.

## Worked example

Suppose $A$ is a nonnegative self-adjoint Hamiltonian ($A \ge 0$) and $B$ is a symmetric perturbation satisfying $\|B\psi\| \le 0.4\|A\psi\| + 12\|\psi\|$ for all $\psi \in \mathcal{D}(A)$. Since $a = 0.4 < 1$, Kato-Rellich applies. To make the Neumann contraction ratio $q = a + b/\mu$ strictly less than 1, we require
$$0.4 + \frac{12}{\mu} < 1 \iff \frac{12}{\mu} < 0.6 \iff \mu > 20.$$
Choosing $\mu = 30$ gives $\|B(A \pm 30iI)^{-1}\| \le 0.4 + 12/30 = 0.8 < 1$. Moreover, because $A \ge 0$, the theorem guarantees the ground-state energy lower bound
$$A + B \ge -\frac{b}{1 - a}I = -\frac{12}{0.6}I = -20I.$$

## Counterexample

The strict inequality $a < 1$ cannot be relaxed to $a = 1$ in general. Take any unbounded self-adjoint operator $A$ on $\mathcal{D}(A)$ and set $B = -A$. Clearly $B$ is symmetric on $\mathcal{D}(A)$ with $\|B\psi\| = 1\cdot\|A\psi\| + 0\cdot\|\psi\|$, so its $A$-bound is $a_0 = 1$. Yet $A + B = 0|_{\mathcal{D}(A)}$ is not closed (and hence not self-adjoint!) on $\mathcal{D}(A)$ whenever $\mathcal{D}(A) \neq \mathcal{H}$. For a physics example with $a_0 = 1$ on $L^2(\mathbb{R}^3)$, Hardy's inequality shows $V(x) = -\frac{\gamma}{|x|^2}$ loses self-adjointness on $H^2(\mathbb{R}^3)$ once the coupling exceeds the critical threshold $\gamma = 1/4$ (fall to the center).

### Common mistake

Students sometimes check only $\|B\psi\| \le C\|\psi\|$ on a subspace or forget to verify symmetry of $B$, or else assume that a relative bound $a < 1$ implies $B$ is bounded. An unbounded singular potential like $-Z/|x|$ has $a_0 = 0$ relative to $-\Delta$ in 3D, so relative boundedness is vastly more general than boundedness, yet it still requires $\mathcal{D}(A) \subset \mathcal{D}(B)$ and $a < 1$.

## Related concepts

This lesson builds on Symmetric extensions and von Neumann deficiency indices and Sobolev spaces on domains. It provides the foundation for Friedrichs extension and semibounded quadratic forms and Discrete and essential spectrum of Schrodinger operators.
