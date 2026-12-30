# Lowenheim-Skolem theorem

Cantor proved that the real numbers and the power set of $\mathbb{N}$ are uncountable, so one might expect a first-order theory of real analysis or set theory to force all its models to be uncountable. The Lowenheim-Skolem theorem reveals a striking limitation of first-order expressiveness: any first-order theory in a countable language with an infinite model has models of *every* infinite cardinality, both countable and arbitrarily large uncountable. Thus first-order logic cannot pin down the cardinality of an infinite structure.

## Skolem functions and the Tarski-Vaught test

To carve a small elementary substructure $\mathcal{A} \preceq \mathcal{M}$ out of a large structure $\mathcal{M}$, we must ensure that every existential formula $\exists y\,\varphi(\bar{a}, y)$ true in $\mathcal{M}$ with parameters $\bar{a} \in A$ already has a witness inside $A$. The **Tarski-Vaught test** states that this witness condition is both necessary and sufficient for $A \subseteq M$ to form an elementary substructure. Using the Axiom of Choice, we pick for each formula $\varphi(x_1, \dots, x_n, y)$ a **Skolem function** $h_\varphi \colon M^n \to M$ returning a witness $y$ whenever one exists; closing a seed set $X \subseteq M$ under all Skolem functions produces the **Skolem hull** $\mathrm{SH}(X) \preceq \mathcal{M}$.

## Downward Lowenheim-Skolem theorem and cardinality bounds

Closing a set $X \subseteq M$ under $|\mathcal{L}| + \aleph_0$ finitary Skolem functions proceeds in $\omega$ stages: $X_0 = X$, and $X_{k+1}$ adds all images $h_\varphi(\bar{a})$ for $\bar{a} \in X_k^n$. On a finite toy closure step with $r$ unary functions applied to $s$ seeds, each stage adds at most $r \cdot s$ elements; in the transfinite case, $|X_k| \le \max(|X|, |\mathcal{L}|, \aleph_0)$ for every $k < \omega$, so the union $A = \bigcup_{k < \omega} X_k$ satisfies $|A| \le \max(|X|, |\mathcal{L}|, \aleph_0)$. When $\mathcal{L}$ is countable and $X$ is countable, $A$ is countable—even if $\mathcal{M}$ was $(\mathbb{R}, +, \cdot, <)$ or a model of ZFC!

## Upward Lowenheim-Skolem theorem and Skolem's paradox

Conversely, if $\mathcal{M}$ is an infinite $\mathcal{L}$-structure and $\kappa \ge \max(|M|, |\mathcal{L}|, \aleph_0)$, adjoining $\kappa$ fresh constants $\{c_\alpha : \alpha < \kappa\}$ and the distinctness axioms $\{c_\alpha \neq c_\beta : \alpha < \beta < \kappa\}$ to the elementary diagram $\mathrm{ElDiag}(\mathcal{M})$ is finitely satisfiable in $\mathcal{M}$ (since $M$ is infinite). Compactness yields an elementary extension $\mathcal{N} \succeq \mathcal{M}$ of size at least $\kappa$, and Downward Lowenheim-Skolem trims it to size *exactly* $\kappa$. Applying Downward Lowenheim-Skolem to ZFC yields a countable model of ZFC even though ZFC proves $\mathbb{R}$ is uncountable—**Skolem's paradox**, resolved by recognizing that "uncountable inside $M$" means only that no bijection $\mathbb{N}^M \to \mathbb{R}^M$ exists *as an element of $M$*.

## Definition

Let $\mathcal{M}$ be an $\mathcal{L}$-structure and $A \subseteq M$ a nonempty subset.
1. $A$ is an **elementary substructure** of $\mathcal{M}$ ($\mathcal{A} \preceq \mathcal{M}$) iff for every $\mathcal{L}$-formula $\varphi(x_1, \dots, x_n)$ and every tuple $\bar{a} \in A^n$, $\mathcal{A} \models \varphi(\bar{a}) \iff \mathcal{M} \models \varphi(\bar{a})$.
2. A **Skolem function** for $\varphi(\bar{x}, y)$ in $\mathcal{M}$ is a map $h_\varphi \colon M^n \to M$ such that for all $\bar{a} \in M^n$, if $\mathcal{M} \models \exists y\,\varphi(\bar{a}, y)$, then $\mathcal{M} \models \varphi(\bar{a}, h_\varphi(\bar{a}))$.

## Theorem

**Downward and Upward Lowenheim-Skolem Theorems.** Let $\mathcal{L}$ be a first-order language and $\mathcal{M}$ an infinite $\mathcal{L}$-structure.
1. *(Downward)* For every subset $X \subseteq M$ and every cardinal $\kappa$ with $\max(|X|, |\mathcal{L}|, \aleph_0) \le \kappa \le |M|$, there exists $\mathcal{A} \preceq \mathcal{M}$ with $X \subseteq A$ and $|A| = \kappa$.
2. *(Upward)* For every cardinal $\kappa \ge \max(|M|, |\mathcal{L}|, \aleph_0)$, there exists an elementary extension $\mathcal{N} \succeq \mathcal{M}$ with $|N| = \kappa$.

## Proof

For (1), enlarge $X$ inside $M$ to a subset $A_0$ of cardinality $\kappa$ (possible since $|X| \le \kappa \le |M|$). Using the Axiom of Choice, select one Skolem function $h_\varphi \colon M^n \to M$ for each $\mathcal{L}$-formula $\varphi(x_1, \dots, x_n, y)$. Define recursively $A_{k+1} = A_k \cup \{h_\varphi(\bar{a}) : \varphi \in \mathrm{Form}(\mathcal{L}),\ \bar{a} \in A_k^{<\omega}\}$ and set $A = \bigcup_{k < \omega} A_k$. Since $|\mathrm{Form}(\mathcal{L})| = |\mathcal{L}| + \aleph_0 \le \kappa$ and $|A_k^{<\omega}| = \kappa$ by infinite cardinal arithmetic, induction gives $|A_k| = \kappa$ for all $k < \omega$, hence $|A| = \aleph_0 \cdot \kappa = \kappa$. Closure under constants and function symbols holds because $\exists y\,(y = c)$ and $\exists y\,(y = f(\bar{x}))$ have Skolem witnesses in $A$. For any formula $\varphi(\bar{x}, y)$ and $\bar{a} \in A^n$, there exists $k$ with $\bar{a} \in A_k^n$; if $\mathcal{M} \models \exists y\,\varphi(\bar{a}, y)$, then $h_\varphi(\bar{a}) \in A_{k+1} \subseteq A$ witnesses $\varphi(\bar{a}, y)$ in $\mathcal{M}$. By the Tarski-Vaught test (structural induction on $\varphi$), $\mathcal{A} \preceq \mathcal{M}$. Part (2) follows by compactness on $\mathrm{ElDiag}(\mathcal{M}) \cup \{c_\alpha \neq c_\beta : \alpha < \beta < \kappa\}$ followed by (1) on the seed set $\{c_\alpha^{\mathcal{N}} : \alpha < \kappa\}$.

## Worked example

Model a finite Skolem-closure stage to see how witness closure grows before stabilizing. Suppose a finite seed set has $|X_0| = 3$ elements and we apply $r = 2$ unary Skolem functions $h_1, h_2$ with disjoint new outputs at each step for $k = 3$ stages. At stage 0 there are 3 elements; stage 1 adds at most $2 \cdot 3 = 6$ (total $3 \cdot 3 = 9$); stage 2 multiplies by $(1 + r) = 3$ to 27; stage 3 reaches $3 \cdot (1 + 2)^3 = 81$ elements. In the algebraic closure of $\mathbb{Q}$ inside $\mathbb{R}$, starting from $X = \emptyset$ in the countable signature $\{0, 1, +, \cdot, <\}$ produces the countable real algebraic field $\mathbb{R}_{\mathrm{alg}} \preceq (\mathbb{R}, +, \cdot, <)$, which is countable yet satisfies every first-order sentence true of $\mathbb{R}$.

## Counterexample

The infinity hypothesis on $\mathcal{M}$ is essential for Upward Lowenheim-Skolem. If $\mathcal{M}$ is a finite structure of size $n$ (say $M = \{0, 1, 2\}$), then $\mathcal{M}$ satisfies the first-order sentence $\exists x_1\,\exists x_2\,\exists x_3\,\forall y\,(y = x_1 \lor y = x_2 \lor y = x_3)$, which forces every elementarily equivalent structure—and every elementary extension—to have cardinality at most 3. Hence no finite structure has an infinite elementary extension.

### Common mistake

A widespread misconception is that Skolem's paradox proves ZFC is inconsistent because a countable model satisfies "$\mathbb{R}$ is uncountable." Uncountability is not absolute across transitive or non-transitive models: a bijection $f \colon \mathbb{N} \to \mathbb{R}^M$ exists in the outside universe $V$, but $f$ is simply not an element of $M$.

## Related concepts

This lesson builds on Tarski satisfaction and truth, Countable sets and Proof by cases.
