# Natural deduction

Natural deduction models mathematical reasoning as a disciplined bookkeeping of assumptions: a proof is a finite tree whose leaves are assumptions and whose internal nodes apply introduction or elimination rules for each logical connective and quantifier. Unlike Hilbert-style axiom systems, natural deduction has no axiom schemas beyond reflexivity of equality; every formula is introduced from assumptions and discharged by the matching rule. Gentzen designed the system so that each connective is characterized directly by what counts as a proof of it, making proof construction mirror informal mathematical argument.

## Assumptions, open contexts and discharge

A **derivation** in natural deduction is a finite rooted tree of formula occurrences (judgements $\Gamma \vdash \varphi$ when contexts are recorded). Each leaf is either an assumption $\varphi$ or an instance of a rule with no premises such as equality introduction $t = t$. An assumption may be **discharged** (closed) by an application of a rule such as implication introduction, negation introduction or existential elimination. At any node the **open assumptions** are those leaf occurrences that have not yet been discharged along the path to the root; a derivation of $\varphi$ is **closed** when no assumption remains open.

In sequent-style notation, $\Gamma \vdash \varphi$ means that $\varphi$ is derivable from the multiset or set $\Gamma$ of open assumptions, with the structural rule of **weakening** adding unused assumptions and **contraction** identifying repeated uses. The rule of **implication introduction** discharges one occurrence of the antecedent:
$$\frac{\Gamma, \varphi \vdash \psi}{\Gamma \vdash \varphi \to \psi}\;(\to I), \qquad \frac{\Gamma \vdash \varphi \to \psi \quad \Gamma \vdash \varphi}{\Gamma \vdash \psi}\;(\to E).$$
Conjunction has pair-style rules $(\land I)$ from $\varphi$ and $\psi$ and $(\land E_1)$, $(\land E_2)$ projecting each conjunct. Disjunction has introduction rules from either disjunct and the **case-split** elimination rule: from $\varphi \lor \psi$, a derivation of $\chi$ from $\varphi$ and a derivation of $\chi$ from $\psi$, conclude $\chi$. Negation is usually defined as $\varphi \to \bot$, with explosion $\bot \vdash \chi$ or explicit negation rules; classical logic adds double-negation elimination or the law of excluded middle.

## Normalization and the subformula property

A **maximal formula** in a derivation is a formula occurrence that is both the conclusion of an introduction rule and the major premise of the corresponding elimination rule, such as an implication introduced by $(\to I)$ and immediately used by $(\to E)$, or a conjunction introduced by $(\land I)$ and immediately projected by $(\land E_i)$. A derivation is **normal** if it contains no maximal formula. The normalization theorem states that every derivation in intuitionistic natural deduction can be transformed into a normal derivation of the same conclusion from a subset of the same open assumptions.

The proof proceeds by induction on the rank of the derivation or by a terminating rewriting relation on derivations. The key reduction for implication is the $\beta$-step
$$\frac{\frac{\mathcal{D}_1}{\varphi \to \psi}\;\frac{\mathcal{D}_0}{\varphi}}{\psi} \;\rightsquigarrow\; \mathcal{D}_1[\mathcal{D}_0/\varphi],$$
where every discharged assumption $\varphi$ in $\mathcal{D}_1$ is replaced by the derivation $\mathcal{D}_0$. Commuting conversions push an elimination rule past a case-split or existential elimination so that the major premise is eventually in canonical form. Termination is measured by a lexicographic pair of the maximum complexity of a cut formula and the number of maximal formulas; the normal form has the **subformula property**: every formula in it is a subformula of the conclusion or of an open assumption.

## Worked example and quantifier rules

Consider the intuitionistic proof of $\varphi \to (\psi \to \varphi)$. Start with assumption $\varphi$ and assumption $\psi$, apply $(\to I)$ to discharge $\psi$ and obtain $\psi \to \varphi$, then apply $(\to I)$ to discharge $\varphi$ and obtain $\varphi \to (\psi \to \varphi)$. The derivation is already normal because no elimination rule follows an introduction. Its two assumptions are discharged in reverse order, illustrating the stack discipline: each $(\to I)$ must discharge a leaf assumption still open at that point.

For the quantifiers, **universal introduction** requires that the eigenvariable $a$ is not free in any open assumption:
$$\frac{\Gamma \vdash \varphi(a)}{\Gamma \vdash \forall x\,\varphi(x)}\;(\forall I), \quad a \notin \mathrm{FV}(\Gamma),$$
and universal elimination substitutes an arbitrary term $t$ free for $x$: from $\forall x\,\varphi(x)$ infer $\varphi(t)$. Existential introduction goes from $\varphi(t)$ to $\exists x\,\varphi(x)$, while existential elimination has the eigenvariable condition $a \notin \mathrm{FV}(\Gamma)$ and $a \notin \mathrm{FV}(\chi)$:
$$\frac{\Gamma \vdash \exists x\,\varphi(x) \quad \Gamma, \varphi(a) \vdash \chi}{\Gamma \vdash \chi}\;(\exists E).$$

## Definition

Let $\mathcal{L}$ be a first-order language. A **natural deduction derivation** of $\varphi$ from a set $\Gamma$ of formulas is a finite tree whose root is labelled $\varphi$, whose leaves are labelled either by elements of $\Gamma$ or by instances of $t = t$, and such that every non-leaf node is obtained from its immediate predecessors by one of the introduction or elimination rules for $\to, \land, \lor, \bot, \forall, \exists$. A derivation is **closed** if every assumption leaf is discharged; then $\vdash \varphi$ is derivable. A **normal** derivation has no occurrence that is both the conclusion of an introduction rule and the major premise of the corresponding elimination rule.

## Theorem

**Soundness, normalization and the subformula property.** For every first-order structure $\mathcal{M}$ and formula $\varphi$, if $\vdash \varphi$ is derivable in classical natural deduction then $\mathcal{M} \models \varphi$, so the system is sound. For intuitionistic natural deduction, every derivation $\Gamma \vdash \varphi$ reduces to a normal derivation $\Gamma' \vdash \varphi$ with $\Gamma' \subseteq \Gamma$, and every formula occurring in a normal derivation is a subformula of $\varphi$ or of a formula in $\Gamma'$. Consequently intuitionistic natural deduction is consistent: $\vdash \bot$ has no closed normal derivation because $\bot$ has no introduction rule.

## Proof

Soundness is proved by induction over the height of the derivation. For $(\to I)$, assume $\mathcal{M} \models \Gamma$ and $\mathcal{M} \models \varphi$; the induction hypothesis applied to the subtree $\Gamma, \varphi \vdash \psi$ gives $\mathcal{M} \models \psi$, hence $\mathcal{M} \models \varphi \to \psi$. For $(\forall I)$, the eigenvariable condition $a \notin \mathrm{FV}(\Gamma)$ means that the induction hypothesis applies to every choice of an element $m \in M$ for $a$, so $\mathcal{M} \models \forall x\,\varphi(x)$. The remaining rules are checked the same way; the existential elimination uses the fact that $\mathcal{M} \models \exists x\,\varphi(x)$ supplies a witness $m$ to which the subderivation with $a \mapsto m$ applies.

For normalization, define the **cut rank** of a derivation as the maximum size of a maximal formula and let $N$ be the number of maximal formulas. A direct $\beta$-reduction replaces a maximal formula of size $r$ by derivations of strictly smaller cut rank, possibly increasing $N$ but decreasing the multiset of cut ranks in the standard Dershowitz-Manna ordering. Commuting conversions for $\lor$ and $\exists$ move the elimination above the case-split without increasing cut rank and strictly decrease $N$ at the same cut rank. Since sizes are finite and positive, the multiset order is well-founded, so reduction terminates in a normal derivation.

## Worked example

Apply the rules to derive $\vdash ((\varphi \to \psi) \land (\psi \to \chi)) \to (\varphi \to \chi)$.
1. Assume $(\varphi \to \psi) \land (\psi \to \chi)$.
2. Apply $(\land E_1)$ to obtain $\varphi \to \psi$ and $(\land E_2)$ to obtain $\psi \to \chi$.
3. Assume $\varphi$ and apply $(\to E)$ with $\varphi \to \psi$ to obtain $\psi$.
4. Apply $(\to E)$ with $\psi \to \chi$ to obtain $\chi$.
5. Apply $(\to I)$ discharging $\varphi$ to obtain $\varphi \to \chi$.
6. Apply $(\to I)$ discharging the conjunction to obtain the stated formula.

As a numerical check of tree bookkeeping, a full binary proof tree with 12 assumption leaves and 11 internal rule nodes has $12 + 11 = 23$ nodes in total, and if 7 of the leaves are discharged by $(\to I)$ then 5 assumptions remain open. Each internal node in a binary tree has exactly two children, so the count satisfies $L = I + 1$; thus $L = 12$ forces $I = 11$ and total nodes $2L - 1 = 23$.

## Counterexample

Dropping the eigenvariable condition on $(\forall I)$ makes the system unsound. From the assumption $P(a)$ one could apply $(\forall I)$ illegally to conclude $\forall x\,P(x)$ while $a$ is free in the open assumption. In the one-element structure $M = \{0\}$ with $P^{\mathcal{M}} = \emptyset$, the valuation with $a^{\mathcal{M}} = 0$ satisfies the assumption $P(a)$ but falsifies $\forall x\,P(x)$. The eigenvariable condition $a \notin \mathrm{FV}(\Gamma)$ is therefore necessary, not a mere convenience.

### Common mistake

A frequent student error is discharging an assumption that was never actually used, or discharging two occurrences with one $(\to I)$ when only one is open. Each $(\to I)$ discharges exactly one open assumption occurrence of the antecedent; in natural deduction as a tree, the cancelled leaf must lie in the subderivation above that inference and must not be cancelled twice. In sequent notation the same discipline is recorded by removing exactly one copy of $\varphi$ from the context $\Gamma, \varphi$.

## Related concepts

This lesson builds on Proof by cases. It provides the foundation for Sequent calculus and the Curry-Howard correspondence.
