# Tarski satisfaction and truth

Syntax specifies which strings are well-formed formulas and structures interpret the non-logical symbols, yet we still need a rigorous definition of when a formula is true in a structure. Alfred Tarski solved this problem by defining the satisfaction relation $\mathcal{M} \models \varphi[s]$ by structural recursion on $\varphi$, reducing complex quantified statements to atomic checks and variable-assignment updates. Once satisfaction is defined, truth of a sentence becomes assignment-independent, unlocking semantic consequence, model theory and definability.

## Recursive Tarski clauses for atomic and Boolean formulas

Given an $\mathcal{L}$-structure $\mathcal{M}$ and assignment $s \colon \mathrm{Var} \to M$, satisfaction of atomic formulas is grounded directly in term denotation: $\mathcal{M} \models (t_1 = t_2)[s]$ iff $\bar{s}(t_1) = \bar{s}(t_2)$, and $\mathcal{M} \models R(t_1, \dots, t_n)[s]$ iff $(\bar{s}(t_1), \dots, \bar{s}(t_n)) \in R^{\mathcal{M}}$. Boolean connectives follow classical truth tables: $\mathcal{M} \models (\neg\varphi)[s]$ iff $\mathcal{M} \not\models \varphi[s]$, $\mathcal{M} \models (\varphi \land \psi)[s]$ iff both hold and $\mathcal{M} \models (\varphi \to \psi)[s]$ iff $\mathcal{M} \not\models \varphi[s]$ or $\mathcal{M} \models \psi[s]$.

## Quantifier clauses and truth of sentences

Quantifiers range over the entire domain $M$ via single-variable assignment updates:
$$\mathcal{M} \models (\forall x\,\varphi)[s] \iff \text{for every } a \in M,\ \mathcal{M} \models \varphi[s[x \mapsto a]],$$
$$\mathcal{M} \models (\exists x\,\varphi)[s] \iff \text{there exists } a \in M \text{ such that } \mathcal{M} \models \varphi[s[x \mapsto a]].$$
By the Coincidence Theorem, if $s$ and $s'$ agree on $\mathrm{FV}(\varphi)$, then $\mathcal{M} \models \varphi[s] \iff \mathcal{M} \models \varphi[s']$. In particular, for any **sentence** ($\mathrm{FV}(\sigma) = \emptyset$), satisfaction is independent of $s$: either every assignment satisfies $\sigma$ ($\mathcal{M} \models \sigma$, true in $\mathcal{M}$) or none does ($\mathcal{M} \models \neg\sigma$).

## Satisfaction sets and quantifier alternation on finite models

For a formula $\varphi(x_1, \dots, x_k)$, its **satisfaction set** in $\mathcal{M}$ is $\varphi^{\mathcal{M}} = \{\bar{a} \in M^k : \mathcal{M} \models \varphi[\bar{a}]\}$. On a finite model, $\forall x$ acts as a finite intersection over $M$ and $\exists x$ acts as a finite projection onto the remaining coordinates. Reversing quantifier order $\forall x\,\exists y$ versus $\exists y\,\forall x$ changes whether the witness $y$ may depend on $x$, producing sharply different satisfaction counts.

## Definition

Let $\mathcal{M}$ be an $\mathcal{L}$-structure with domain $M$. The **Tarski satisfaction relation** $\mathcal{M} \models \varphi[s]$ is the unique relation on $\mathrm{Form}(\sigma) \times M^{\mathrm{Var}}$ defined by recursion on $\varphi$ (valid by unique readability):
1. $\mathcal{M} \models (t_1 = t_2)[s] \iff \bar{s}(t_1) = \bar{s}(t_2)$;
2. $\mathcal{M} \models R(t_1, \dots, t_n)[s] \iff (\bar{s}(t_1), \dots, \bar{s}(t_n)) \in R^{\mathcal{M}}$;
3. $\mathcal{M} \models (\neg\varphi)[s] \iff \mathcal{M} \not\models \varphi[s]$, and $\mathcal{M} \models (\varphi \land \psi)[s] \iff \mathcal{M} \models \varphi[s]$ and $\mathcal{M} \models \psi[s]$;
4. $\mathcal{M} \models (\exists x\,\varphi)[s] \iff \exists a \in M\ (\mathcal{M} \models \varphi[s[x \mapsto a]])$, with $\forall x\,\varphi \equiv \neg\exists x\,\neg\varphi$.

## Theorem

**Formula Coincidence and Substitution Theorem.** Let $\mathcal{M}$ be an $\mathcal{L}$-structure and $\varphi \in \mathrm{Form}(\sigma)$.
1. If $s, s' \colon \mathrm{Var} \to M$ agree on $\mathrm{FV}(\varphi)$, then $\mathcal{M} \models \varphi[s] \iff \mathcal{M} \models \varphi[s']$.
2. If a term $u$ is free for $x$ in $\varphi$, then $\mathcal{M} \models \varphi[u/x][s] \iff \mathcal{M} \models \varphi[s[x \mapsto \bar{s}(u)]]$.

## Proof

Prove (1) by structural induction on $\varphi$. For atomic formulas, (1) follows from term coincidence. Boolean connectives preserve equivalence immediately since $\mathrm{FV}(\neg\psi) = \mathrm{FV}(\psi)$ and $\mathrm{FV}(\psi_1 \land \psi_2) = \mathrm{FV}(\psi_1) \cup \mathrm{FV}(\psi_2)$. For $\varphi = \exists x\,\psi$, assume $s$ and $s'$ agree on $\mathrm{FV}(\exists x\,\psi) = \mathrm{FV}(\psi) \setminus \{x\}$. Then for every $a \in M$, the updated maps $s[x \mapsto a]$ and $s'[x \mapsto a]$ agree on all of $\mathrm{FV}(\psi)$. By the induction hypothesis on $\psi$, $\mathcal{M} \models \psi[s[x \mapsto a]] \iff \mathcal{M} \models \psi[s'[x \mapsto a]]$ for every $a \in M$, so quantifying existentially over $a \in M$ yields $\mathcal{M} \models (\exists x\,\psi)[s] \iff \mathcal{M} \models (\exists x\,\psi)[s']$. Part (2) follows by the same induction, using the free-for hypothesis in the quantifier step $\exists y\,\psi$ (with $y \neq x$) to guarantee $y \notin \mathrm{Var}(u)$, so $\overline{s[y \mapsto b]}(u) = \bar{s}(u)$ and the two updates commute.

## Worked example

Consider the directed graph $\mathcal{M} = (\{0, 1, 2, 3, 4\}, E)$ where $(a, b) \in E$ iff $a < b$. Count how many pairs $(a, b) \in M^2$ satisfy $\varphi(x, y) \equiv E(x, y) \land \exists z\,(E(x, z) \land E(z, y))$. A pair $(a, b)$ satisfies $\varphi$ iff there is an integer $z \in M$ strictly between $a$ and $b$, which holds iff $b - a \ge 2$. The valid pairs $(a, b)$ are $(0, 2), (0, 3), (0, 4), (1, 3), (1, 4), (2, 4)$, so $|\varphi^{\mathcal{M}}| = \binom{4}{2} = 6$. In contrast, the sentence $\forall x\,\exists y\,E(x, y)$ is false in $\mathcal{M}$ because $x = 4$ has no outgoing edge, while $\exists x\,\forall y\,\neg E(x, y)$ is true via witness $x = 4$.

## Counterexample

For an open formula, truth is not a dichotomy in $\mathcal{M}$: it is possible that neither $\varphi$ nor $\neg\varphi$ holds for all assignments. In $(\mathbb{Z}, <)$, the open formula $x > 0$ satisfies neither $\forall s\,(\mathcal{M} \models (x > 0)[s])$ nor $\forall s\,(\mathcal{M} \models \neg(x > 0)[s])$, because $s(x) = 1$ satisfies $x > 0$ while $s'(x) = -1$ satisfies $\neg(x > 0)$. Only sentences satisfy the semantic law of excluded middle $\mathcal{M} \models \sigma$ or $\mathcal{M} \models \neg\sigma$.

### Common mistake

Students frequently treat $\mathcal{M} \not\models \varphi$ for an open formula as equivalent to $\mathcal{M} \models \neg\varphi$. If universal validity in $\mathcal{M}$ is written $\mathcal{M} \models \varphi$ (meaning true under every assignment), then $\mathcal{M} \not\models \varphi$ only means *some* assignment falsifies $\varphi$, not that *every* assignment does.

## Related concepts

This lesson builds on Variable assignments and Quantifiers: universal and existential. It provides the foundation for Validity and semantic consequence, Lowenheim-Skolem theorem, Definable sets and Elementary equivalence.
