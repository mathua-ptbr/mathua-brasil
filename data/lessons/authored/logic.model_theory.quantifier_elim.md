# Quantifier elimination

Nested quantifiers make first-order formulas hard to evaluate and difficult to classify geometrically. A theory $T$ admits **quantifier elimination (QE)** when every formula $\varphi(\bar{x})$ is equivalent modulo $T$ to a quantifier-free formula $\psi(\bar{x})$ using the same free variables. When QE holds—as in dense linear orders without endpoints (DLO), algebraically closed fields (ACF) and real closed fields (RCF)—every definable set reduces to a finite Boolean combination of atomic conditions, making completeness, model-completeness and decidability vastly easier to establish.

## Quantifier-free equivalence and single-quantifier reduction

A theory $T$ has **quantifier elimination** if for every $\mathcal{L}$-formula $\varphi(\bar{x})$, there exists a quantifier-free $\mathcal{L}$-formula $\psi(\bar{x})$ such that $T \models \forall \bar{x}\,(\varphi(\bar{x}) \leftrightarrow \psi(\bar{x}))$. To prove QE, one does not need to eliminate arbitrary quantifier blocks at once: it suffices to eliminate a single existential quantifier applied to a conjunction of literals (atomic and negated atomic formulas), $\exists y\,\bigwedge_{i=1}^m \ell_i(\bar{x}, y)$. Applying that step innermost-outward removes all quantifiers inductively because $\forall y\,\theta \equiv \neg\exists y\,\neg\theta$ and every quantifier-free formula converts to disjunctive normal form.

## Classical QE examples: DLO, ACF and RCF

In **DLO** ($\mathcal{L} = \{<\}$), a conjunction of order literals in $y$ imposes lower bounds $x_i < y$, upper bounds $y < x_j$, equalities $y = x_k$ and inequalities $y \neq x_r$. Because the order is dense without endpoints, $\exists y\,(\bigwedge_i x_i < y \land \bigwedge_j y < x_j)$ holds iff every lower bound lies strictly below every upper bound: $\bigwedge_{i, j} (x_i < x_j)$. In **$\mathrm{ACF}_p$** ($\mathcal{L} = \{0, 1, +, -, \cdot\}$), Chevalley's theorem shows projections of constructible sets are constructible, yielding QE. In **RCF** ($\mathcal{L} = \{0, 1, +, -, \cdot, <\}$), Tarski-Seidenberg elimination reduces $\exists y$ on polynomial inequalities to quantifier-free semi-algebraic conditions, such as $\exists y\,(a y^2 + b y + c = 0) \iff (a \neq 0 \land b^2 - 4ac \ge 0) \lor (a = 0 \land (b \neq 0 \lor c = 0))$.

## Consequences: model-completeness, substructure test and completeness

Whenever $T$ has quantifier elimination, every embedding $j \colon \mathcal{M} \hookrightarrow \mathcal{N}$ between models of $T$ is automatically an **elementary embedding** ($T$ is **model-complete**), because quantifier-free truth is preserved by all embeddings. If additionally $T$ has a prime substructure embedding into every model of $T$ (for instance $\mathbb{F}_p$ in $\mathrm{ACF}_p$, or the empty substructure in DLO), then $T$ is **complete**: every sentence reduces to a quantifier-free sentence whose truth is fixed by that common substructure.

## Definition

Let $T$ be an $\mathcal{L}$-theory.
1. $T$ **admits quantifier elimination (QE)** iff for every $\mathcal{L}$-formula $\varphi(x_1, \dots, x_n)$ (including $n = 0$ if $\mathcal{L}$ has constants, or allowing $\top, \bot$), there exists a quantifier-free $\mathcal{L}$-formula $\psi(x_1, \dots, x_n)$ such that $T \models \forall x_1 \dots \forall x_n\,(\varphi(\bar{x}) \leftrightarrow \psi(\bar{x}))$.
2. A formula $\theta$ is **primitive existential** if it has the form $\exists y\,\bigwedge_{i=1}^m \ell_i(\bar{x}, y)$ where each $\ell_i$ is an atomic or negated atomic formula.

## Theorem

**Primitive Existential Reduction Criterion for QE.** An $\mathcal{L}$-theory $T$ admits quantifier elimination if and only if every primitive existential formula $\exists y\,\bigwedge_{i=1}^m \ell_i(\bar{x}, y)$ is equivalent modulo $T$ to a quantifier-free formula $\psi(\bar{x})$.

## Proof

Necessity is immediate since primitive existential formulas are $\mathcal{L}$-formulas. For sufficiency, prove by structural induction on $\varphi$ that every $\mathcal{L}$-formula is $T$-equivalent to a quantifier-free formula. Atomic formulas are already quantifier-free, and Boolean combinations of quantifier-free formulas remain quantifier-free. Since $\forall y\,\theta \equiv \neg\exists y\,\neg\theta$, it suffices to treat $\varphi = \exists y\,\theta(\bar{x}, y)$. By the induction hypothesis, $\theta(\bar{x}, y)$ is $T$-equivalent to a quantifier-free formula $\theta'(\bar{x}, y)$. Put $\theta'(\bar{x}, y)$ into disjunctive normal form $\bigvee_{r=1}^k C_r(\bar{x}, y)$, where each $C_r$ is a conjunction of literals. Since $\exists y$ distributes over finite disjunctions,
$$T \models \exists y\,\theta(\bar{x}, y) \leftrightarrow \bigvee_{r=1}^k \exists y\,C_r(\bar{x}, y).$$
By hypothesis, each disjunct $\exists y\,C_r(\bar{x}, y)$ is $T$-equivalent to a quantifier-free formula $\psi_r(\bar{x})$, so $\bigvee_{r=1}^k \psi_r(\bar{x})$ is quantifier-free and $T$-equivalent to $\varphi$.

## Worked example

Eliminate the quantifier from $\varphi(x_1, x_2, x_3, y_1, y_2) \equiv \exists z\,\bigl(x_1 < z \land x_2 < z \land x_3 < z \land z < y_1 \land z < y_2\bigr)$ in DLO. A witness $z$ exists strictly between the maximum of $\{x_1, x_2, x_3\}$ and the minimum of $\{y_1, y_2\}$ iff every lower bound is strictly less than every upper bound:
$$\psi \equiv \bigwedge_{i=1}^3 \bigwedge_{j=1}^2 (x_i < y_j).$$
This quantifier-free conjunction has $3 \cdot 2 = 6$ atomic order inequalities. In general, eliminating $\exists z$ with $p$ strict lower bounds and $q$ strict upper bounds produces $p \cdot q$ atomic comparisons.

## Counterexample

Quantifier elimination depends sensitively on the chosen signature $\mathcal{L}$. The theory of the ordered field of real numbers $\mathrm{Th}(\mathbb{R}, 0, 1, +, -, \cdot)$ **without** the order symbol $<$ does *not* admit quantifier elimination: the formula $\varphi(x) \equiv \exists y\,(y \neq 0 \land x = y \cdot y)$ defines the positive half-line $(0, \infty)$. Every quantifier-free formula in $\{0, 1, +, -, \cdot\}$ in one variable $x$ defines a finite Boolean combination of polynomial zero-sets—hence either a finite set or a cofinite set of $\mathbb{R}$. Since $(0, \infty)$ is neither finite nor cofinite, $\varphi(x)$ has no quantifier-free equivalent until $<$ is added to the signature.

### Common mistake

Students often believe that if a theory fails quantifier elimination in a signature $\mathcal{L}$, its theory must be incomplete or undecidable. Failure of QE only means the signature lacks basic predicates for some definable sets: Presburger arithmetic $(\mathbb{Z}, 0, 1, +, <)$ lacks QE as written, yet becomes QE (and decidable) once the divisibility predicates $D_m(x) \equiv \exists y\,(m y = x)$ are added for all $m \ge 2$.

## Related concepts

This lesson builds on Validity and semantic consequence and Elementary equivalence. It provides the foundation for Definable sets, O-minimal structures and Types and type spaces.
