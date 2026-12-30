# Elementary equivalence

Two mathematical structures can look quite different in size or set-theoretic construction yet satisfy the exact same first-order sentences. For example, the rational order $(\mathbb{Q}, <)$ is countable while the real order $(\mathbb{R}, <)$ is uncountable, yet no first-order sentence in the language $\{<\}$ can tell them apart. Elementary equivalence formalizes this first-order indistinguishability, separating isomorphism from complete theory agreement and providing the foundation for classifying models by quantifier rank and Ehrenfeucht-Fraisse games.

## Complete theories and elementary equivalence

For any $\mathcal{L}$-structure $\mathcal{M}$, its **complete theory** is $\mathrm{Th}(\mathcal{M}) = \{\sigma \in \mathrm{Sent}(\mathcal{L}) : \mathcal{M} \models \sigma\}$. Two $\mathcal{L}$-structures $\mathcal{M}$ and $\mathcal{N}$ are **elementarily equivalent**, written $\mathcal{M} \equiv \mathcal{N}$, if $\mathrm{Th}(\mathcal{M}) = \mathrm{Th}(\mathcal{N})$. Because $\mathrm{Th}(\mathcal{M})$ contains every sentence or its negation, $\mathcal{M} \equiv \mathcal{N}$ is an equivalence relation on the class of all $\mathcal{L}$-structures, strictly coarser than isomorphism $\mathcal{M} \cong \mathcal{N}$ on infinite structures.

## Finite structures: isomorphism equals elementary equivalence

On finite domains, first-order logic with equality can describe a structure completely up to isomorphism. If $\mathcal{M}$ has finite universe $M = \{a_1, \dots, a_n\}$ in a finite signature, a single **Scott-like character sentence** $\chi_{\mathcal{M}}$ asserts that there exist exactly $n$ distinct elements satisfying the complete atomic diagram (all constant identities, function tables and relation memberships) of $\mathcal{M}$. Consequently, for finite structures in a finite signature, $\mathcal{M} \equiv \mathcal{N}$ holds if and only if $\mathcal{M} \cong \mathcal{N}$.

## Quantifier rank and Ehrenfeucht-Fraisse equivalence

To analyze elementary equivalence incrementally, stratify formulas by **quantifier rank** $\mathrm{qr}(\varphi)$: atomic formulas have rank 0, Boolean connectives take the maximum rank of subformulas and each $\forall x$ or $\exists x$ increases rank by 1. Write $\mathcal{M} \equiv_k \mathcal{N}$ when $\mathcal{M}$ and $\mathcal{N}$ agree on all sentences of quantifier rank at most $k$. Two structures are elementarily equivalent iff $\mathcal{M} \equiv_k \mathcal{N}$ for every $k \in \mathbb{N}$, which in turn corresponds to Duplicator having a winning strategy in the $k$-round Ehrenfeucht-Fraisse game $\mathrm{EF}_k(\mathcal{M}, \mathcal{N})$.

## Definition

Let $\mathcal{M}$ and $\mathcal{N}$ be $\mathcal{L}$-structures.
1. $\mathcal{M}$ and $\mathcal{N}$ are **elementarily equivalent** ($\mathcal{M} \equiv \mathcal{N}$) iff for every $\mathcal{L}$-sentence $\sigma$, $\mathcal{M} \models \sigma \iff \mathcal{N} \models \sigma$.
2. The **quantifier rank** $\mathrm{qr} \colon \mathrm{Form}(\mathcal{L}) \to \mathbb{N}$ is defined by $\mathrm{qr}(\alpha) = 0$ for atomic $\alpha$, $\mathrm{qr}(\neg\varphi) = \mathrm{qr}(\varphi)$, $\mathrm{qr}(\varphi \circ \psi) = \max(\mathrm{qr}(\varphi), \mathrm{qr}(\psi))$ and $\mathrm{qr}(Qx\,\varphi) = \mathrm{qr}(\varphi) + 1$.
3. $\mathcal{M} \equiv_k \mathcal{N}$ iff $\mathcal{M} \models \sigma \iff \mathcal{N} \models \sigma$ for all $\mathcal{L}$-sentences $\sigma$ with $\mathrm{qr}(\sigma) \le k$.

## Theorem

**Isomorphism Implies Elementary Equivalence; Converse on Finite Structures.**
1. If $h \colon \mathcal{M} \to \mathcal{N}$ is an isomorphism of $\mathcal{L}$-structures, then for every formula $\varphi(x_1, \dots, x_m)$ and tuple $\bar{a} \in M^m$, $\mathcal{M} \models \varphi(\bar{a}) \iff \mathcal{N} \models \varphi(h(\bar{a}))$; in particular $\mathcal{M} \equiv \mathcal{N}$.
2. If $\mathcal{M}$ is finite and $\mathcal{M} \equiv \mathcal{N}$, then $\mathcal{M} \cong \mathcal{N}$.

## Proof

Prove (1) by structural induction on $\varphi$. Term equivariance gives $h(t^{\mathcal{M}}(\bar{a})) = t^{\mathcal{N}}(h(\bar{a}))$, so atomic equalities and relations match because $h$ is a bijection preserving and reflecting every relation. Boolean clauses pass through directly. For $\exists y\,\psi(\bar{x}, y)$, $\mathcal{M} \models \exists y\,\psi(\bar{a}, y)$ iff some $b \in M$ satisfies $\mathcal{M} \models \psi(\bar{a}, b)$, which by IH and surjectivity of $h$ holds iff some $b' = h(b) \in N$ satisfies $\mathcal{N} \models \psi(h(\bar{a}), b')$. For (2), let $|M| = n$. Since $\mathcal{M} \models \sigma_{=n}$ (the sentence asserting exact cardinality $n$) and $\mathcal{M} \equiv \mathcal{N}$, we get $|N| = n$. Suppose for contradiction no bijection $h \colon M \to N$ is an isomorphism. For each of the $n!$ bijections $h_i \colon M \to N$, pick a single atomic or negated atomic formula $\theta_i(a_1, \dots, a_n)$ true in $\mathcal{M}$ whose image $\theta_i(h_i(a_1), \dots, h_i(a_n))$ fails in $\mathcal{N}$. Then $\mathcal{M} \models \exists x_1 \dots \exists x_n \bigl(\bigwedge_{r < s} x_r \neq x_s \land \bigwedge_{i=1}^{n!} \theta_i(x_1, \dots, x_n)\bigr)$, whereas $\mathcal{N}$ falsifies this sentence because every $n$-tuple of distinct elements in $N$ defines some bijection $h_i$—contradicting $\mathcal{M} \equiv \mathcal{N}$.

## Worked example

Compare two finite linear orders $L_m = (\{1, \dots, m\}, <)$ and $L_n = (\{1, \dots, n\}, <)$ under quantifier rank $k$. By Ehrenfeucht-Fraisse analysis on linear orders, $L_m \equiv_k L_n$ holds iff either $m = n$ or both $m, n \ge 2^k - 1$. For $k = 3$, the threshold is $2^3 - 1 = 7$: therefore $L_7 \equiv_3 L_{10}$ (no sentence of quantifier rank $\le 3$ distinguishes a 7-element chain from a 10-element chain), whereas $L_6 \not\equiv_3 L_7$ because a rank-3 sentence can split the chain at its midpoint element 4 and assert at least 3 elements on each side.

## Counterexample

For infinite structures, elementary equivalence does not imply isomorphism. The ordered sets $(\mathbb{Q}, <)$ and $(\mathbb{R}, <)$ both model the complete theory DLO of dense linear orders without endpoints, so $(\mathbb{Q}, <) \equiv (\mathbb{R}, <)$. Yet $|\mathbb{Q}| = \aleph_0 < 2^{\aleph_0} = |\mathbb{R}|$, so no bijection—and hence no isomorphism—exists between them. Even among countable models, $(\mathbb{Z}, +, 0)$ and $(\mathbb{Z} \oplus \mathbb{Q}, +, 0)$ are not isomorphic yet can be matched in larger theories; more starkly, any countable non-standard model of $\mathrm{Th}(\mathbb{N}, +, \cdot, <)$ is elementarily equivalent to $\mathbb{N}$ without being isomorphic to it.

### Common mistake

Students often assume that two structures with the same cardinality and same universal sentences are elementarily equivalent. Universal sentences only determine isomorphic finite substructures (the *age* of the structure); for example $(\mathbb{N}, <)$ and $(\mathbb{Q}, <)$ have identical finite substructures (all finite linear orders) yet disagree on the $\forall\exists$ density sentence $\forall x\,\forall y\,(x < y \to \exists z\,(x < z \land z < y))$.

## Related concepts

This lesson builds on Tarski satisfaction and truth and Validity and semantic consequence. It provides the foundation for Categoricity in cardinalities, Elementary embeddings and substructures and Quantifier elimination.
