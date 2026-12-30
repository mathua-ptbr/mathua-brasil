# Friedrichs extension and semibounded quadratic forms

Many physically singular potentials — such as the one-dimensional Dirac delta well $V(x) = -\alpha\delta(x)$ or highly singular inverse-power potentials — fail to map $H^2$ into $L^2$, so the Kato-Rellich operator perturbation theorem cannot even be stated for them. Yet their *energy expectation value* $\int (|\psi'|^2 + V|\psi|^2)\,dx$ remains completely well-defined on the larger Sobolev space $H^1$. Quadratic-form theory shifts focus from the operator $H\psi$ to the energy form $q(\psi, \psi)$, allowing the Riesz-Lax-Milgram representation theorem to manufacture a unique distinguished self-adjoint operator — the Friedrichs extension — for every densely defined semibounded symmetric operator.

## Semibounded closed quadratic forms

A sesquilinear form $q \colon \mathcal{Q}(q) \times \mathcal{Q}(q) \to \mathbb{C}$ (antilinear in the first slot, linear in the second) on a dense subspace $\mathcal{Q}(q) \subset \mathcal{H}$ is **symmetric** if $q(\phi, \psi) = \overline{q(\psi, \phi)}$ and **semibounded** (bounded below by $m \in \mathbb{R}$) if $q(\psi, \psi) \ge m\|\psi\|^2$ for all $\psi \in \mathcal{Q}(q)$. Setting $\gamma = 1 - m$, the shifted form defines an inner product $\langle \phi, \psi \rangle_{+1} = q(\phi, \psi) + \gamma\langle \phi, \psi \rangle$ on $\mathcal{Q}(q)$. The form $q$ is **closed** when $(\mathcal{Q}(q), \|\cdot\|_{+1})$ is a complete Hilbert space and **closable** when its completion embeds continuously into $\mathcal{H}$.

## First representation theorem and KLMN perturbations

The **first representation theorem** establishes a one-to-one correspondence between densely defined closed semibounded quadratic forms $q$ and semibounded self-adjoint operators $A$ via $q(\phi, \psi) = \langle \phi, A\psi \rangle$ for $\phi \in \mathcal{Q}(q)$ and $\psi \in \mathcal{D}(A) \subset \mathcal{Q}(q)$. As a corollary, the **KLMN theorem** (Kato-Lions-Lax-Milgram-Nelson) shows that if a symmetric form $\beta$ is relatively form-bounded by $q_0$ with form bound $a < 1$ ($|\beta(\psi, \psi)| \le a q_0(\psi, \psi) + b\|\psi\|^2$), then $q_0 + \beta$ is closed on $\mathcal{Q}(q_0)$ and defines a unique self-adjoint operator $H$ — even when $\beta$ is a distribution like $-\alpha\delta(x)$!

## Construction of the Friedrichs extension

Every densely defined symmetric operator $S$ satisfying $\langle \psi, S\psi \rangle \ge m\|\psi\|^2$ generates a closable quadratic form $q_S(\phi, \psi) = \langle \phi, S\psi \rangle$ on $\mathcal{D}(S)$. Taking the closure $\bar{q}_S$ yields a complete form domain $\mathcal{Q}(\bar{q}_S) \subset \mathcal{H}$ whose associated self-adjoint operator $S_F$ is the **Friedrichs extension** of $S$. Among all self-adjoint extensions of $S$, $S_F$ is uniquely characterized by $\mathcal{D}(S_F) \subset \mathcal{Q}(\bar{q}_S)$ and preserves the exact same lower bound $S_F \ge m I$.

## Definition

Let $S$ be a densely defined symmetric operator on $\mathcal{H}$ that is semibounded below: $\langle \psi, S\psi \rangle \ge m\|\psi\|^2$ for all $\psi \in \mathcal{D}(S)$. Let $\mathcal{H}_+ = \mathcal{Q}(\bar{q}_S)$ be the completion of $\mathcal{D}(S)$ in the norm $\|\psi\|_+ = \sqrt{\langle \psi, (S + (1 - m)I)\psi \rangle}$. The **Friedrichs extension** $S_F$ is the restriction of $S^{*}$ to $\mathcal{D}(S_F) = \mathcal{D}(S^{*}) \cap \mathcal{H}_+$.

## Theorem

**Friedrichs Extension Theorem.** Let $S$ be a densely defined symmetric operator on $\mathcal{H}$ with $\langle \psi, S\psi \rangle \ge m\|\psi\|^2$ for all $\psi \in \mathcal{D}(S)$. Then $S_F$ is a self-adjoint extension of $S$ having the same lower bound $m$:
$$\langle \psi, S_F\psi \rangle \ge m\|\psi\|^2 \qquad \text{for all }\psi \in \mathcal{D}(S_F).$$
Moreover, $S_F$ is the unique self-adjoint extension of $S$ whose domain is contained in the form closure $\mathcal{H}_+$.

## Proof

Shifting $S$ to $T = S + (1 - m)I$, we may assume without loss of generality that $\langle \psi, T\psi \rangle \ge \|\psi\|^2$ on $\mathcal{D}(T)$. Define the inner product $\langle \phi, \psi \rangle_+ = \langle \phi, T\psi \rangle$ on $\mathcal{D}(T)$. Because $\|\psi\|_+ \ge \|\psi\|$, the inclusion $j \colon \mathcal{D}(T) \hookrightarrow \mathcal{H}$ is bounded of norm $\le 1$ and extends continuously to $j \colon \mathcal{H}_+ \to \mathcal{H}$. Crucially, $j$ is injective (closability of $q_T$): if $\{\psi_n\} \subset \mathcal{D}(T)$ is Cauchy in $\|\cdot\|_+$ with $\|\psi_n\| \to 0$, then for every $k$,
$$\|\psi_k\|_+^2 = \lim_{n \to \infty} \langle \psi_k, \psi_n \rangle_+ = \lim_{n \to \infty} \langle T\psi_k, \psi_n \rangle = 0,$$
so $\psi_n \to 0$ in $\mathcal{H}_+$. Thus $\mathcal{H}_+$ embeds continuously and densely into $\mathcal{H}$.

For every $f \in \mathcal{H}$, the linear functional $\ell_f(\phi) = \langle \phi, f \rangle$ satisfies $|\ell_f(\phi)| \le \|f\|\,\|\phi\| \le \|f\|\,\|\phi\|_+$ on $\mathcal{H}_+$. By the Riesz representation theorem on $(\mathcal{H}_+, \langle \cdot, \cdot \rangle_+)$, there exists a unique $u = Rf \in \mathcal{H}_+$ such that
$$\langle \phi, u \rangle_+ = \langle \phi, f \rangle \qquad \text{for all }\phi \in \mathcal{H}_+.$$
Restricting $\phi$ to $\mathcal{D}(T)$ gives $\langle T\phi, u \rangle = \langle \phi, f \rangle$, meaning $u \in \mathcal{D}(T^{*})$ and $T^{*}u = f$. Hence $R \colon \mathcal{H} \to \mathcal{D}(T^{*}) \cap \mathcal{H}_+$ is a bounded symmetric injective inverse of $T_F = T^{*}|_{\mathcal{D}(T^{*})\cap\mathcal{H}_+}$ with $\operatorname{Ran}(T_F) = \mathcal{H}$. Because $T_F$ is symmetric and surjective onto $\mathcal{H}$, $T_F$ is self-adjoint with $T_F \ge I$. Shifting back by $(1 - m)I$ yields $S_F = T_F - (1 - m)I$, which is self-adjoint with $S_F \ge mI$.

## Worked example

Consider $S = -\frac{d^2}{dx^2}$ on $\mathcal{H} = L^2(0, L)$ with minimal domain $\mathcal{D}(S) = C_c^{\infty}(0, L)$ and length $L = \pi$. Integration by parts gives $q_S(\psi, \psi) = \int_0^\pi |\psi'(x)|^2\,dx \ge 0$ (so $m = 0$). The completion of $C_c^{\infty}(0, \pi)$ in the norm $\sqrt{\|\psi'\|_2^2 + \|\psi\|_2^2}$ is the Sobolev space $H_0^1(0, \pi) = \{\psi \in H^1(0, \pi) : \psi(0) = \psi(\pi) = 0\}$. Intersecting with $\mathcal{D}(S^{*}) = H^2(0, \pi)$ gives
$$\mathcal{D}(S_F) = H^2(0, \pi) \cap H_0^1(0, \pi),$$
which is the **Dirichlet Laplacian** with ground-state eigenvalue $\lambda_1 = (\pi/L)^2 = 1$ (satisfying $\lambda_1 \ge 0$). By contrast, the Neumann extension has form domain $H^1(0, \pi) \supsetneq H_0^1(0, \pi)$ and eigenvalues $k^2$ ($k \ge 0$). For a delta well $q(\psi, \psi) = \int_{\mathbb{R}} |\psi'|^2\,dx - \alpha|\psi(0)|^2$ on $H^1(\mathbb{R})$ with $\alpha = 6$, the unique bound-state energy is $E_0 = -\alpha^2/4 = -9$.

## Counterexample

Dropping semiboundedness breaks the construction, and dropping closability prevents a form from representing an operator. First, on $L^2(\mathbb{R})$, the point-evaluation form $q(\phi, \psi) = \overline{\phi(0)}\psi(0)$ defined on $C_c^{\infty}(\mathbb{R})$ is nonnegative ($q(\psi, \psi) \ge 0$), yet it is **not closable** in $L^2(\mathbb{R})$: take smooth bump functions $\psi_n$ supported on $[-1/n, 1/n]$ with $\psi_n(0) = 1$ and $0 \le \psi_n \le 1$; then $\|\psi_n\|_{L^2} \to 0$ while $q(\psi_n, \psi_n) = 1 \not\to 0$. Thus $q$ corresponds to no self-adjoint operator on $L^2(\mathbb{R})$ (only after adding the kinetic term $\int |\psi'|^2\,dx$ does Sobolev embedding control $|\psi(0)|^2$ and restore closability).

### Common mistake

Students often assume that the Friedrichs extension is the *only* self-adjoint extension of a semibounded operator, or that all self-adjoint extensions share the same lower bound $m$. In fact, $S = -\frac{d^2}{dx^2}$ on $C_c^{\infty}(0, \infty)$ is strictly positive ($m = 0$), yet its Robin extensions $\psi'(0) = -\gamma\psi(0)$ ($\gamma > 0$) each have a strictly negative bound-state eigenvalue $-\gamma^2 < 0$; the Friedrichs extension (Dirichlet, $\psi(0) = 0$) is simply the *hardest* extension maximizing the lower bound.

## Related concepts

This lesson builds on Relative boundedness and the Kato-Rellich theorem and Lax-Milgram theorem. It provides the rigorous backbone for point interactions and singular boundary value problems in quantum mechanics.
