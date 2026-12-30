# Validity and semantic consequence

Mathematics asks not merely whether a statement happens to hold in one chosen structure, such as the integers, but whether it follows inevitably from a list of axioms in *every* structure satisfying those axioms. Semantic consequence ($\Gamma \models \varphi$) formalizes this model-theoretic entailment across all $\mathcal{L}$-structures and assignments, while validity ($\models \varphi$) isolates pure logical laws that hold regardless of how non-logical symbols are interpreted. Together they provide the semantic target that formal proof systems strive to capture.

## Logical validity, satisfiability and countermodels

A formula $\varphi$ is **valid** ($\models \varphi$) if $\mathcal{M} \models \varphi[s]$ holds for every $\mathcal{L}$-structure $\mathcal{M}$ and every assignment $s \colon \mathrm{Var} \to M$. A set of formulas $\Gamma$ is **satisfiable** if there exist $\mathcal{M}$ and $s$ such that $\mathcal{M} \models \gamma[s]$ for every $\gamma \in \Gamma$. Consequently, $\varphi$ is valid if and only if $\{\neg\varphi\}$ is unsatisfiable, and a single **countermodel** $(\mathcal{M}, s)$ with $\mathcal{M} \models \neg\varphi[s]$ refutes validity.

## Semantic consequence and the semantic deduction theorem

A formula $\varphi$ is a **semantic consequence** of a premise set $\Gamma$, written $\Gamma \models \varphi$, if for every structure $\mathcal{M}$ and assignment $s$, whenever $\mathcal{M} \models \gamma[s]$ for all $\gamma \in \Gamma$, we also have $\mathcal{M} \models \varphi[s]$. Semantic consequence is reflexive ($\Gamma \cup \{\varphi\} \models \varphi$), monotone ($\Gamma \subseteq \Delta$ and $\Gamma \models \varphi \implies \Delta \models \varphi$) and transitive (cut). Moreover, $\Gamma \cup \{\psi\} \models \varphi$ holds if and only if $\Gamma \models (\psi \to \varphi)$, which is the Semantic Deduction Theorem.

## Finite-domain spectrum and countermodel counting

Over a fixed finite universe $M$ of size $d$, we can count how many interpretations of a signature make all premises in $\Gamma$ true while falsifying $\varphi$. Every such interpretation is a finite countermodel demonstrating $\Gamma \not\models \varphi$. Conversely, semantic equivalence $\varphi \equiv \psi$ ($\varphi \models \psi$ and $\psi \models \varphi$) guarantees identical satisfaction sets in every structure, including all finite domains.

## Definition

Let $\Gamma \subseteq \mathrm{Form}(\sigma)$ and $\varphi \in \mathrm{Form}(\sigma)$.
1. $\Gamma$ **semantically entails** $\varphi$ ($\Gamma \models \varphi$) iff for every $\mathcal{L}(\sigma)$-structure $\mathcal{M}$ and every assignment $s \colon \mathrm{Var} \to M$, if $\mathcal{M} \models \gamma[s]$ for all $\gamma \in \Gamma$, then $\mathcal{M} \models \varphi[s]$.
2. $\varphi$ is **logically valid** ($\models \varphi$) iff $\emptyset \models \varphi$.
3. $\varphi$ and $\psi$ are **logically equivalent** ($\varphi \equiv \psi$) iff $\models (\varphi \leftrightarrow \psi)$.

## Theorem

**Semantic Deduction and Refutation Equivalence.** For any set of formulas $\Gamma$ and formulas $\varphi, \psi \in \mathrm{Form}(\sigma)$:
1. $\Gamma \cup \{\psi\} \models \varphi$ if and only if $\Gamma \models (\psi \to \varphi)$.
2. $\Gamma \models \varphi$ if and only if $\Gamma \cup \{\neg\varphi\}$ is unsatisfiable.

## Proof

For (1), suppose $\Gamma \cup \{\psi\} \models \varphi$ and let $(\mathcal{M}, s)$ satisfy every formula in $\Gamma$. Either $\mathcal{M} \not\models \psi[s]$, in which case $\mathcal{M} \models (\psi \to \varphi)[s]$ by the Tarski implication clause, or $\mathcal{M} \models \psi[s]$, in which case $(\mathcal{M}, s)$ satisfies $\Gamma \cup \{\psi\}$ and hence $\mathcal{M} \models \varphi[s]$, again giving $\mathcal{M} \models (\psi \to \varphi)[s]$. Conversely, suppose $\Gamma \models (\psi \to \varphi)$ and let $(\mathcal{M}, s)$ satisfy $\Gamma \cup \{\psi\}$. Then $\mathcal{M} \models (\psi \to \varphi)[s]$ and $\mathcal{M} \models \psi[s]$, which by the implication clause forces $\mathcal{M} \models \varphi[s]$. For (2), $\Gamma \not\models \varphi$ holds iff there exists $(\mathcal{M}, s)$ satisfying all of $\Gamma$ with $\mathcal{M} \not\models \varphi[s]$, which by the negation clause holds iff $(\mathcal{M}, s)$ satisfies $\Gamma \cup \{\neg\varphi\}$.

## Worked example

Test whether $\exists x\,P(x) \land \exists x\,Q(x) \models \exists x\,(P(x) \land Q(x))$ on a fixed domain $M$ of size $d = 3$. An interpretation chooses subsets $P^{\mathcal{M}}, Q^{\mathcal{M}} \subseteq M$ ($2^3 = 8$ choices each, 64 structures total). To satisfy the premise, both $P^{\mathcal{M}}$ and $Q^{\mathcal{M}}$ must be nonempty; to falsify the conclusion, they must be disjoint ($P^{\mathcal{M}} \cap Q^{\mathcal{M}} = \emptyset$). Each element $a \in M$ can be placed in $P$ only, $Q$ only or neither ($3^d = 27$ disjoint pairs), and subtracting pairs where $P = \emptyset$ ($2^d$), $Q = \emptyset$ ($2^d$) and adding back $P = Q = \emptyset$ (1) gives $3^3 - 2 \cdot 2^3 + 1 = 27 - 16 + 1 = 12$ countermodels on $M$. Since a countermodel exists, the entailment fails.

## Counterexample

A formula can be valid in every *finite* structure yet fail to be logically valid. Let $\sigma = \{<\}$ and let $\theta$ be the sentence asserting that $<$ is a strict linear order with no greatest element:
$$\theta \equiv \forall x\,\neg(x < x) \land \forall x\,\forall y\,\forall z\,((x < y \land y < z) \to x < z) \land \forall x\,\forall y\,(x < y \lor x = y \lor y < x) \land \forall x\,\exists y\,(x < y).$$
Every finite nonempty linear order has a maximum element, so $\neg\theta$ is true in every finite structure; yet $(\mathbb{N}, <) \models \theta$, so $\not\models \neg\theta$.

### Common mistake

Learners often conflate $\varphi \models \forall x\,\varphi$ for an open formula with the sentence-level universal closure rule. Under the assignment-preserving definition of $\Gamma \models \varphi$, $P(x) \not\models \forall x\,P(x)$ because a structure with $M = \{0, 1\}$, $P^{\mathcal{M}} = \{0\}$ and $s(x) = 0$ satisfies $P(x)[s]$ while falsifying $\forall x\,P(x)[s]$.

## Related concepts

This lesson builds on Tarski satisfaction and truth and Tautologies, contradictions and contingencies. It provides the foundation for Soundness of proof systems, Elementary equivalence and Quantifier elimination.
