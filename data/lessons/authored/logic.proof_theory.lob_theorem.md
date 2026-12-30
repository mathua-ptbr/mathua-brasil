# Löb's theorem

Löb's theorem is a surprising converse to the intuition behind the second incompleteness theorem. If a sufficiently strong theory $T$ proves the sentence "if $\varphi$ is provable, then $\varphi$ is true"—that is, $T \vdash \mathrm{Prov}_T(\overline{\ulcorner\varphi\urcorner}) \to \varphi$—then $T$ already proves $\varphi$ itself. Equivalently, the formalized version of Löb's theorem says $T \vdash \mathrm{Prov}_T(\overline{\ulcorner \mathrm{Prov}_T(\overline{\ulcorner\varphi\urcorner}) \to \varphi\urcorner}) \to \mathrm{Prov}_T(\overline{\ulcorner\varphi\urcorner})$, and the arithmetical version follows by the Tarski biconditional-like provability reasoning. The theorem is the basis of provability logic GL and yields the second incompleteness theorem as an immediate corollary by taking $\varphi = 0 = 1$.

## The modal logic GL and the transparent core

Provability logic replaces $\mathrm{Prov}_T(\ulcorner\varphi\urcorner)$ by a modal operator $\Box\varphi$. The **GL axioms** are all propositional tautologies, the distribution axiom $\Box(\varphi \to \psi) \to (\Box\varphi \to \Box\psi)$, the Löb axiom
$$\Box(\Box p \to p) \to \Box p,$$
and the rule of necessitation $\varphi / \Box\varphi$. The Kripke frames for GL are finite transitive irreflexive trees with the accessibility relation interpreted as "is a later node"; the Löb axiom is valid on exactly those frames that are transitive and converse-well-founded. Solovay's arithmetical completeness theorem shows that GL captures exactly the principles of provability provable in $T$ for every modal formula.

The arithmetical proof of Löb's theorem is short and uses the diagonal lemma together with the derivability conditions. For any sentence $\varphi$, it constructs a fixed point $L$ satisfying $T \vdash L \leftrightarrow (\mathrm{Prov}_T(\overline{\ulcorner L\urcorner}) \to \varphi)$, and then shows that the reflection hypothesis $T \vdash \mathrm{Prov}_T(\overline{\ulcorner\varphi\urcorner}) \to \varphi$ forces $T \vdash L$ and hence $T \vdash \varphi$. The derivation is carried out in the proof section below.

## Fixed points and the proof of Löb's theorem

The arithmetical proof of Löb's theorem illustrates why the diagonal lemma is stronger than a paradox machine. For any sentence $\varphi$, diagonalize the formula $\mathrm{Prov}_T(x) \to \varphi$ to obtain a sentence $L$ with
$$T \vdash L \leftrightarrow \bigl(\mathrm{Prov}_T(\overline{\ulcorner L\urcorner}) \to \varphi\bigr).$$
Assume the reflection instance $T \vdash \mathrm{Prov}_T(\overline{\ulcorner\varphi\urcorner}) \to \varphi$. Formalizing the derivation of $L$ inside $T$ using the derivability conditions shows $T \vdash \mathrm{Prov}_T(\overline{\ulcorner L\urcorner}) \to \mathrm{Prov}_T(\overline{\ulcorner\varphi\urcorner})$, so $T \vdash \mathrm{Prov}_T(\overline{\ulcorner L\urcorner}) \to \varphi$, hence $T \vdash L$ by the fixed-point equivalence. Then provable necessitation and the same inference yield $T \vdash \varphi$. The proof works because the fixed point $L$ is constructed so that its truth condition is exactly the reflection implication for $\varphi$, and the formalized modus ponens combines provability of $L$ with provability of the implication to produce a proof of $\varphi$. The argument gives a uniform effective construction of a proof of $\varphi$ from a proof of the reflection instance for $\varphi$.

## Reflection principles and iterated consistency

A **reflection principle** for $T$ is a schema asserting that theorems of $T$ are true, most simply $\mathrm{Prov}_T(\overline{\ulcorner\varphi\urcorner}) \to \varphi$ for each sentence $\varphi$. Löb's theorem says that if $T$ proves even one instance of reflection for a sentence $\varphi$, then $T$ already proves $\varphi$; in particular no consistent recursively axiomatized extension of $Q$ can prove the full reflection schema for its own provability predicate. For $\varphi = 0 = 1$, the reflection instance is equivalent to $\mathrm{Con}(T)$, so the second incompleteness theorem is the special case $\varphi = 0 = 1$. The hierarchy of reflection principles is strictly increasing: $T + \mathrm{RFN}(T)$ proves $\mathrm{Con}(T)$ and is consistent if $T$ is, while $T$ cannot prove even a single nontrivial instance without proving the sentence outright. In provability logic GL, reflection principles correspond to iterated consistency statements and to the finite Kripke frames of transitive irreflexive trees, and Solovay's arithmetical completeness theorem shows that GL proves exactly those modal principles whose arithmetical translations are provable in $T$ for all substitutions.

## Definition

Let $T$ be a consistent recursively axiomatized extension of $Q$ with a standard provability predicate $\mathrm{Prov}_T(y)$ satisfying the Hilbert-Bernays derivability conditions (D1)-(D3). The **Löb sentence** for a sentence $\varphi$ is the sentence $\Box\varphi \to \varphi$, written arithmetically as $\mathrm{Prov}_T(\overline{\ulcorner\varphi\urcorner}) \to \varphi$. **Löb's theorem** states that if $T \vdash \mathrm{Prov}_T(\overline{\ulcorner\varphi\urcorner}) \to \varphi$, then $T \vdash \varphi$. The **provability logic GL** is the modal propositional logic with rules and axioms listed above, where $\Box$ is interpreted as $\mathrm{Prov}_T$.

## Theorem

**Löb's theorem (arithmetical and modal forms).** Let $T$ be a consistent recursively axiomatized extension of Robinson arithmetic $Q$ with a provability predicate satisfying (D1)-(D3). For every sentence $\varphi$ in the language of $T$:
1. If $T \vdash \mathrm{Prov}_T(\overline{\ulcorner\varphi\urcorner}) \to \varphi$, then $T \vdash \varphi$.
2. $T \vdash \mathrm{Prov}_T(\overline{\ulcorner \mathrm{Prov}_T(\overline{\ulcorner\varphi\urcorner}) \to \varphi\urcorner}) \to \mathrm{Prov}_T(\overline{\ulcorner\varphi\urcorner})$.
In particular, taking $\varphi = 0 = 1$ makes $\mathrm{Prov}_T(\overline{\ulcorner\varphi\urcorner}) \to \varphi$ equivalent over $T$ to $\mathrm{Con}(T) \equiv \neg\mathrm{Prov}_T(\overline{\ulcorner 0 = 1\urcorner})$. If $T$ proved $\mathrm{Con}(T)$, then Löb's theorem would give $T \vdash 0 = 1$, contradicting consistency; hence a consistent $T$ does not prove $\mathrm{Con}(T)$.

## Proof

For (1), assume $T \vdash \mathrm{Prov}_T(\overline{\ulcorner\varphi\urcorner}) \to \varphi$. Apply the diagonal lemma to the formula
$$\chi(x) \equiv \mathrm{Prov}_T(x) \to \varphi$$
to obtain a sentence $L$ such that
$$T \vdash L \leftrightarrow (\mathrm{Prov}_T(\overline{\ulcorner L\urcorner}) \to \varphi).$$
We first show $T \vdash L \to \varphi$. From the fixed point, $T \vdash L \to (\mathrm{Prov}_T(\overline{\ulcorner L\urcorner}) \to \varphi)$ and also $T \vdash \neg\mathrm{Prov}_T(\overline{\ulcorner L\urcorner}) \to L$. Better, use the derivability conditions: since $T \vdash L \to (\mathrm{Prov}_T(\overline{\ulcorner L\urcorner}) \to \varphi)$, condition (D1) gives
$$T \vdash \mathrm{Prov}_T(\overline{\ulcorner L \to (\mathrm{Prov}_T(\overline{\ulcorner L\urcorner}) \to \varphi)\urcorner}).$$
By (D3), $T \vdash \mathrm{Prov}_T(\overline{\ulcorner L\urcorner}) \to \mathrm{Prov}_T(\overline{\ulcorner \mathrm{Prov}_T(\overline{\ulcorner L\urcorner}) \to \varphi\urcorner})$. By (D2), $T \vdash \mathrm{Prov}_T(\overline{\ulcorner L\urcorner}) \to \mathrm{Prov}_T(\overline{\ulcorner \mathrm{Prov}_T(\overline{\ulcorner L\urcorner})\urcorner})$. Combining, the formalized modus ponens (D3) yields
$$T \vdash \mathrm{Prov}_T(\overline{\ulcorner L\urcorner}) \to \mathrm{Prov}_T(\overline{\ulcorner\varphi\urcorner}).$$
By the assumption $T \vdash \mathrm{Prov}_T(\overline{\ulcorner\varphi\urcorner}) \to \varphi$, we get $T \vdash \mathrm{Prov}_T(\overline{\ulcorner L\urcorner}) \to \varphi$, and the fixed-point equivalence gives $T \vdash L$. Applying (D1) gives $T \vdash \mathrm{Prov}_T(\overline{\ulcorner L\urcorner})$, and from the previous line $T \vdash \varphi$. That proves (1).

For (2), start from the fixed-point equivalence $T \vdash L \leftrightarrow (\mathrm{Prov}_T(\overline{\ulcorner L\urcorner}) \to \varphi)$ and reason inside $T$ under the assumption $\mathrm{Prov}_T(\overline{\ulcorner \mathrm{Prov}_T(\overline{\ulcorner\varphi\urcorner}) \to \varphi\urcorner})$. The first part of the proof above shows $T \vdash L \to \varphi$, hence $T \vdash \mathrm{Prov}_T(\overline{\ulcorner L\urcorner}) \to \mathrm{Prov}_T(\overline{\ulcorner\varphi\urcorner})$; combining with the assumed Löb sentence $\mathrm{Prov}_T(\varphi) \to \varphi$ gives $\mathrm{Prov}_T(\overline{\ulcorner L\urcorner}) \to \varphi$, so $L$ holds by the fixed point, and then $\varphi$ follows by the first part. Formalizing this derivation with (D1)-(D3) yields the arithmetical Löb axiom.

## Worked example

Consider a finite Kripke model for GL with a chain of 4 worlds $w_1 \to w_2 \to w_3 \to w_4$, where arrows follow the transitive irreflexive accessibility relation. A valuation making $\Box p \to p$ true at every world forces $p$ to hold at every world: at the final world $w_4$ the box $\Box p$ is vacuously true because no successor exists, so $\Box p \to p$ forces $p$ at $w_4$; then at $w_3$, since the only successor $w_4$ satisfies $p$, $\Box p$ is true and $p$ must hold at $w_3$; induction down the chain forces $p$ at all four worlds. In the chain of 4 worlds the accessibility relation has $\binom{4}{2} = 6$ ordered pairs $w_i R w_j$ with $i < j$. For a longer chain of $n = 10$ worlds, transitivity gives $\binom{10}{2} = 45$ accessible ordered pairs. If a proof tree has 12 leaves and is full binary, it has $12 - 1 = 11$ internal nodes and 23 nodes in total; applying the Löb rule to a proof of $\Box p \to p$ produces a proof of $p$ by a transformation of the same finite tree shape.

## Counterexample

The implication in Löb's theorem cannot be reversed or stripped of consistency. If $T$ is inconsistent, then $T$ proves $\Box\varphi \to \varphi$ and $\varphi$ for every sentence, so the theorem is vacuously true but useless. Conversely, a theory $T$ can prove $\mathrm{Prov}_T(\overline{\ulcorner\varphi\urcorner}) \to \varphi$ for some $\varphi$ without proving $\varphi$ if the provability predicate does not satisfy the derivability conditions. For example, the "provability" predicate $\mathrm{Prov}^*(x) \equiv (x = x)$ proves every sentence's provability; then $\mathrm{Prov}^*(\overline{\ulcorner\varphi\urcorner}) \to \varphi$ is equivalent to $\varphi$, so the premise already says $T \vdash \varphi$ and the implication is tautological rather than an instance of Löb. Likewise, in a non-transitive or non-well-founded modal frame, the Löb axiom $\Box(\Box p \to p) \to \Box p$ can fail: on a two-world cycle $w_1 R w_2 R w_1$, setting $p$ false at both worlds makes $\Box p$ false everywhere and $\Box p \to p$ true everywhere, so $\Box(\Box p \to p)$ is true while $\Box p$ is false.

### Common mistake

Students often read the premise of Löb's theorem as saying "$T$ proves that if $T$ proves $\varphi$ then $\varphi$ is true" and think this is a natural soundness assumption that a sound theory automatically satisfies. The formal sentence $\mathrm{Prov}_T(\overline{\ulcorner\varphi\urcorner}) \to \varphi$ is a schema of sentences inside $T$, not an external reflection principle, and for $\varphi = 0 = 1$ it is equivalent to $\mathrm{Con}(T)$; the second incompleteness theorem says $T$ cannot prove it for that $\varphi$. The theorem's content is that this reflection principle is not a weak additional assumption for any $\varphi$: proving it for even one $\varphi$ collapses to proving $\varphi$ outright.

## Related concepts

This lesson builds on Gödel's first and second incompleteness theorems and Modal logic. It provides the foundation for provability logic, reflection principles and the arithmetical completeness theorem of Solovay.
