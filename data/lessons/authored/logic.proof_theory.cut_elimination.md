# Cut elimination

Cut elimination is the central structural theorem of sequent calculus: any derivation that uses the cut rule can be transformed into a cut-free derivation of the same sequent. A cut encodes the use of a previously proved lemma, so eliminating it shows that every valid sequent has a proof whose formulas are all subformulas of the conclusion. The theorem is the engine behind consistency proofs, interpolation, the midsequent theorem and the decidability of many propositional and fragmentary first-order theories.

## The cut rule and its direct consequences

In classical sequent calculus the cut rule has the form
$$\frac{\Gamma \vdash \Delta, A \qquad A, \Pi \vdash \Sigma}{\Gamma, \Pi \vdash \Delta, \Sigma}\;(\mathrm{Cut}),$$
where $A$ is the **cut formula**. In intuitionistic sequent calculus the right side has at most one formula, and the cut is written with $\Delta$ empty or a single formula. A proof is **cut-free** when no cut occurs. Since the identity axioms are atomic, a cut-free proof has the **subformula property**: every formula appearing in the proof is a subformula of some formula in the end sequent.

Two immediate corollaries make the strength of the theorem visible. First, **consistency** of classical and intuitionistic first-order logic follows: the empty sequent $\vdash\ $ cannot be the conclusion of a cut-free derivation because no introduction rule has $\vdash\ $ as its conclusion and the atomic axioms have a formula on at least one side. Second, if $\Gamma \vdash \Delta, A$ and $A, \Pi \vdash \Sigma$ are derivable, then so is $\Gamma, \Pi \vdash \Delta, \Sigma$ without cut, because the theorem applies to the derivation with one cut.

## Cut rank, proof height and termination measures

To prove elimination one measures the **rank** $|A|$ of a formula by the number of logical symbols (connectives and quantifiers) it contains, with $|A| = 0$ for atomic formulas. For a derivation $\mathcal{D}$ define its **cut rank** $r(\mathcal{D})$ as the maximum $|A|$ over all cut formulas occurring in $\mathcal{D}$, taking $r = 0$ if there are no cuts, and define its **cut height** $h(\mathcal{D})$ as the maximum number of cut inferences on a branch. A reduction step either lowers the rank of a topmost cut by decomposing principal formulas or keeps the rank and lowers a height measure.

The termination argument is by induction on the pair $(r, \nu)$ where $\nu$ is the multiset of heights or the size of the derivation above the highest cut. In the principal case $A = B \land C$, a left subderivation ending with $(\land R)$ on $B, C$ and a right subderivation beginning with $(\land L)$ on $B \land C$ are replaced by two cuts on the strictly smaller formulas $B$ and $C$, so the rank decreases. The cases for $\lor, \to, \neg, \forall, \exists$ follow the same pattern with substitution in the quantifier cases. Commuting conversions move a cut above an inference that is not principal for the cut formula; these keep the rank but move the cut closer to the axioms until either the rank drops or an axiom meets the cut and the cut disappears.

## Constructive content and bounds

For propositional logic, the reduction can be organized so that a proof with $n$ cuts and end-sequent size $s$ yields a cut-free proof whose size is bounded by a tower of exponentials in $n$; in general the complexity of cut elimination is not primitive recursive when quantifiers are present. The **midsequent theorem** for a first-order derivation with prenex end sequent produces a cut-free derivation in which all quantifier inferences occur below a propositional derivation of a midsequent. Each cut elimination step replaces one lemma application by copying its proof into all places where the cut formula was used; if a cut formula occurs $k$ times in the right subderivation and its proof has size $s$, that step produces roughly $k \cdot s$ sequents before any further reductions.

## Definition

Let $\mathcal{L}$ be a first-order language and consider a sequent calculus for $\mathcal{L}$. For a formula $A$, define its **logical size** $|A|$ recursively by $|A| = 0$ for atomic $A$, $|\neg A| = |A| + 1$, $|A \circ B| = |A| + |B| + 1$ for $\circ \in \{\land, \lor, \to\}$ and $|Qx\,A| = |A| + 1$ for $Q \in \{\forall, \exists\}$. A derivation is **cut-free** if it contains no instance of $(\mathrm{Cut})$. A cut is **principal** at an inference if the cut formula is the principal formula of that inference in both subderivations; a cut is **permutable** if it is not principal at the last inference of at least one subderivation.

## Theorem

**Gentzen's cut elimination theorem.** Every sequent derivable in classical or intuitionistic first-order sequent calculus has a cut-free derivation. More precisely, given a derivation $\mathcal{D}$ of $\Gamma \vdash \Delta$ with cut rank $r$ and a finite cut-height measure, there is a terminating sequence of reductions producing a cut-free derivation of $\Gamma \vdash \Delta$. In particular, a derivable sequent has a derivation in which every formula is a subformula of a formula in $\Gamma \cup \Delta$.

## Proof

Proceed by induction on the cut rank $r$, with an inner induction on the height of the subderivations above an uppermost cut. Let the last cut in a chosen derivation be
$$\frac{\mathcal{D}_1}{\Gamma \vdash \Delta, A} \qquad \frac{\mathcal{D}_2}{A, \Pi \vdash \Sigma} \quad\Longrightarrow\quad \Gamma, \Pi \vdash \Delta, \Sigma.$$
If the last inference of $\mathcal{D}_1$ is not a right introduction of $A$, or the last inference of $\mathcal{D}_2$ is not a left introduction of $A$, push the cut upward past that inference using a commuting conversion; this preserves $r$ and strictly lowers the sum of the heights of the two subderivations above the cut, so the inner induction applies. Otherwise both inferences are principal for $A$. For example if $A = B \lor C$, then $\mathcal{D}_1$ ends with $(\lor R_1)$ or $(\lor R_2)$ and $\mathcal{D}_2$ ends with $(\lor L)$ from derivations of $B, \Pi \vdash \Sigma$ and $C, \Pi \vdash \Sigma$; replace the cut by one cut on $B$ or $C$ of rank strictly less than $r$, using the inner induction on the original subderivations to move the cut up and the outer induction to eliminate the smaller-rank cuts. The implication case with $A = B \to C$ combines $(\to R)$ and $(\to L)$: first cut the proof of $B$ into the subderivation of $B$ in the left premise of $(\to L)$, then cut the resulting proof of $C$ with the proof of $C$ from $(\to L)$, both of smaller rank. Quantifier cases substitute the term provided by $(\forall L)$ or $(\exists R)$ into the eigenvariable derivation and rename the eigenvariable to avoid capture, lowering the rank by one. All reductions terminate, so the induction yields a cut-free derivation.

## Worked example

Suppose a proof of $\Gamma \vdash \Delta, B \land C$ ends with $(\land R)$ from proofs of $\Gamma \vdash \Delta, B$ and $\Gamma \vdash \Delta, C$, and this sequent is used by a cut with a proof of $B \land C, \Pi \vdash \Sigma$ whose last step is $(\land L)$ from $B, C, \Pi \vdash \Sigma$. The rank of $B \land C$ is $|B| + |C| + 1$. Replacing the cut produces two smaller cuts: first cut $\Gamma \vdash \Delta, B$ with $B, C, \Pi \vdash \Sigma$ to obtain $\Gamma, C, \Pi \vdash \Delta, \Sigma$, then cut this with $\Gamma \vdash \Delta, C$ to obtain $\Gamma, \Pi \vdash \Delta, \Sigma$. Both new cut formulas have size $|B|$ or $|C|$, strictly below $|B| + |C| + 1$. If a proof tree contains $n$ binary cut nodes and after elimination each cut duplicates a subtree of $k$ sequents once, an initial count of $n \cdot k$ duplicated sequents is reduced step by step until the tree is cut-free; for a concrete full binary tree with 12 leaves, the number of internal nodes is $12 - 1 = 11$ and the total node count is $12 + 11 = 23$.

## Counterexample

Cut elimination does not preserve the exact shape of a derivation: a cut-free proof of the same sequent can be much larger than a proof with lemmas. For example the sequent $\vdash (P \lor Q) \to (P \lor Q)$ is proved in one step by $(\to R)$ on the axiom, whereas eliminating cuts in a highly compressed derivation of a propositional tautology can cause exponential blowup. More importantly, dropping the eigenvariable condition on quantifier rules breaks the theorem: in a calculus with unrestricted $(\forall R)$, a cut on $\forall x\,P(x)$ can be eliminated only by deriving the unsound sequent $P(a) \vdash \forall x\,P(x)$, as the invalid substitution $a \mapsto x$ violates capture avoidance. The elimination proof relies on the eigenvariable side conditions at exactly the quantifier cases.

### Common mistake

A common error is to treat a cut as a single inference that can simply be deleted from the proof tree. Deleting the cut would leave a gap: the conclusion of the right subderivation depends on the cut formula $A$ as an assumption, and that derivation must be reconnected to the proof of $A$ on the left. Cut elimination replaces the cut by substituting the left proof into every use of $A$ in the right proof, and the termination measure must track the rank of $A$ and the duplication of proofs.

## Related concepts

This lesson builds on Sequent calculus. It provides the foundation for consistency proofs of Peano arithmetic and the proof-theoretic analysis of first-order theories, including Gödel's incompleteness theorems.
