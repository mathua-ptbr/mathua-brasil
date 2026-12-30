# Sequent calculus

Sequent calculus rewrites natural deduction into a symmetric calculus of **sequents** $\Gamma \vdash \Delta$, where $\Gamma$ is the multiset of formulas available as assumptions and $\Delta$ is the multiset of formulas that may be concluded. The symmetry between the left and right sides makes every connective's introduction rules look dual, and it exposes structural rules such as weakening, contraction and cut as first-class objects. Gentzen introduced the system to analyze the consistency and combinatorial structure of proofs through cut elimination.

## Sequents, structural rules and initial axioms

A **sequent** over a first-order language $\mathcal{L}$ is an expression $\Gamma \vdash \Delta$ where $\Gamma$ and $\Delta$ are finite multisets of $\mathcal{L}$-formulas. Its intended reading is that the conjunction of the formulas in $\Gamma$ entails the disjunction of the formulas in $\Delta$. In classical sequent calculus, the identity axioms are
$$\overline{\Gamma, A \vdash \Delta, A} \qquad \text{and} \qquad \overline{\Gamma, \bot \vdash \Delta},$$
with $A$ an atomic formula; the second axiom is sometimes replaced by a rule for negation. The **structural rules** are weakening (add a formula on either side), contraction (delete a duplicate occurrence on either side), exchange (reorder) and the cut rule
$$\frac{\Gamma \vdash \Delta, A \qquad A, \Pi \vdash \Sigma}{\Gamma, \Pi \vdash \Delta, \Sigma}\;(\mathrm{Cut}).$$
Cut expresses transitivity of entailment: a lemma $A$ proved on the right is used as an assumption on the left.

In the intuitionistic version only the right side has at most one formula, written $\Gamma \vdash A$ or $\Gamma \vdash\;\;$, and the structural rules are restricted accordingly. In a **cut-free** proof every non-axiom inference is a left or right introduction rule for a connective or quantifier; the cut rule is never used.

## Left and right introduction rules

The classical rules are symmetric between the two sides of the turnstile. For conjunction,
$$\frac{\Gamma, A, B \vdash \Delta}{\Gamma, A \land B \vdash \Delta}\;(\land L), \qquad
\frac{\Gamma \vdash \Delta, A \quad \Gamma \vdash \Delta, B}{\Gamma \vdash \Delta, A \land B}\;(\land R).$$
For disjunction,
$$\frac{\Gamma, A \vdash \Delta \quad \Gamma, B \vdash \Delta}{\Gamma, A \lor B \vdash \Delta}\;(\lor L), \qquad
\frac{\Gamma \vdash \Delta, A}{\Gamma \vdash \Delta, A \lor B}\;(\lor R_1), \qquad
\frac{\Gamma \vdash \Delta, B}{\Gamma \vdash \Delta, A \lor B}\;(\lor R_2).$$
Implication is left and right introduced by
$$\frac{\Gamma \vdash \Delta, A \quad \Gamma, B \vdash \Delta}{\Gamma, A \to B \vdash \Delta}\;(\to L), \qquad
\frac{\Gamma, A \vdash \Delta, B}{\Gamma \vdash \Delta, A \to B}\;(\to R).$$
Negation is primitive or defined as $A \to \bot$; the quantifier rules carry the usual eigenvariable side conditions, for example
$$\frac{\Gamma \vdash \Delta, A(a)}{\Gamma \vdash \Delta, \forall x\,A(x)}\;(\forall R), \quad a \notin \mathrm{FV}(\Gamma,\Delta),$$
and dually $(\forall L)$ substitutes an arbitrary term $t$ free for $x$ in $A(x)$.

## Proof trees, heights and cut-free derivations

A **proof** of $\Gamma \vdash \Delta$ is a finite rooted tree whose leaves are axioms and whose internal nodes are inference instances. The **height** of a proof is the maximum number of inference nodes on a branch from a leaf to the root, and the **size** is the total number of sequents in the tree. If every inference has at most $b$ premises, a complete tree of height $h$ has at most $b^h$ branches; in the binary case it has exactly $2^h$ leaves when every branch reaches height $h$.

A key property of a cut-free derivation is the **subformula property**: every formula appearing anywhere in the derivation is a subformula of some formula in the conclusion sequent. This fails for cut because the cut formula $A$ disappears at the cut; its proof can involve arbitrary detours. Cut elimination removes the detour and restores the subformula property, from which consistency and interpolation follow.

## Definition

Let $\mathcal{L}$ be a first-order language. A **sequent calculus derivation** is a finite tree of sequents in which every leaf is an axiom $\Gamma, A \vdash \Delta, A$ (with $A$ atomic) or $\Gamma, \bot \vdash \Delta$ and every internal node is obtained by one of the structural rules, the cut rule or the left and right introduction rules for the connectives and quantifiers, with eigenvariable conditions enforced for $(\forall R)$ and $(\exists L)$. A derivation is **cut-free** if no internal node uses $(\mathrm{Cut})$.

## Theorem

**Cut elimination for first-order sequent calculus.** If a sequent $\Gamma \vdash \Delta$ has a derivation in classical first-order sequent calculus, then it has a cut-free derivation. The same statement holds for intuitionistic sequent calculus with at most one formula on the right. Moreover the cut-free proof can be taken to have the subformula property, and the calculus without cut proves exactly the same sequents as the calculus with cut.

## Proof

The standard proof assigns to each derivation a finite **cut rank** equal to the maximum size (number of connectives and quantifiers) of a cut formula, and proves the statement by double induction on the cut rank and on the sum of the heights of the subderivations above the uppermost cut. Suppose a derivation ends with a cut on $A$:
$$\frac{\Gamma \vdash \Delta, A \qquad A, \Pi \vdash \Sigma}{\Gamma, \Pi \vdash \Delta, \Sigma}.$$
If $A$ is not principal in the left subderivation, permute the cut upward past the last inference of that subderivation, producing cuts on the same formula with strictly smaller height sums. If $A$ is principal in both subderivations, for example $A = B \land C$, the left conclusion came from $(\land R)$ on $B$ and $C$ while the right used $(\land L)$; replace the cut by cuts on the strictly smaller formulas $B$ and $C$. For $A = B \to C$ the key case uses cuts on $B$ and $C$ after combining the right introduction of $B \to C$ with the left implication rule. Quantifier cases lower the rank by substituting the witnessing term and applying the eigenvariable condition to rename bound variables. Every case strictly lowers the lexicographic pair of cut rank and height sum, which are natural numbers, so induction terminates.

## Worked example

Derive the sequent $A \lor B \vdash B \lor A$ in a cut-free way. Start with the two identity axioms $A \vdash A$ and $B \vdash B$. Apply weakening to get $B \vdash A, B$ and $A \vdash A, B$ as needed. Apply $(\lor R_2)$ to $A \vdash A, B$ to obtain $A \vdash A, B \lor A$, and apply $(\lor R_1)$ to $B \vdash A, B$ to obtain $B \vdash A, B \lor A$. Now apply $(\lor L)$ to these two derivations with principal formula $A \lor B$ to conclude $A \lor B \vdash A, B \lor A$. Finally apply contraction on the right if $A$ is unwanted, or take the more direct derivation yielding $A \lor B \vdash B \lor A$ by keeping only $B \lor A$ on the right after weakening away $A$. Counting the binary tree: a complete cut-free proof tree of height 3 with two premises per inference has $2^3 = 8$ leaves and $1 + 2 + 4 = 7$ internal inference nodes, so it contains 15 sequents in total. A proof with 9 axiom leaves has 8 internal nodes and 17 sequents by the full binary tree identity.

## Counterexample

Cut elimination fails if the contraction rule is dropped while the cut rule is kept, or if the eigenvariable condition is omitted. For a simple demonstration of the eigenvariable issue, dropping $a \notin \mathrm{FV}(\Gamma,\Delta)$ in $(\forall R)$ proves the invalid sequent $P(a) \vdash \forall x\,P(x)$: apply $(\forall R)$ to the axiom $P(a) \vdash P(a)$ and displace the free $a$ under the quantifier. In the structure with domain $\{0, 1\}$ where $P$ holds only at 0, the assignment $a = 0$ satisfies the premise $P(a)$ while $\forall x\,P(x)$ is false. The side condition prevents both this unsound inference and the corresponding collapse of the cut-elimination argument.

### Common mistake

Students often write the cut rule with the two middle formulas $A$ in mismatched positions, or apply a right rule to a formula on the left side of the turnstile. In $\frac{\Gamma \vdash \Delta, A \quad A, \Pi \vdash \Sigma}{\Gamma, \Pi \vdash \Delta, \Sigma}$, the principal formula $A$ must be on the right in the first premise and on the left in the second, and the contexts must be combined rather than identified. Keeping track of which side of the turnstile each occurrence occupies is the main bookkeeping discipline of the calculus.

## Related concepts

This lesson builds on Natural deduction. It provides the foundation for Cut elimination and Gödel's incompleteness theorems through the analysis of formal proofs.
