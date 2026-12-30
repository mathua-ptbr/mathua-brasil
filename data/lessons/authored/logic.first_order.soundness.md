# Soundness of proof systems

A formal proof system manipulates formulas using purely syntactic axioms and inference rules, checking derivations mechanically without ever inspecting a mathematical model. Soundness guarantees that this symbolic machinery never lies: every formula derivable from premises $\Gamma$ ($\Gamma \vdash \varphi$) is genuinely a semantic consequence ($\Gamma \models \varphi$). Without soundness a proof system could derive contradictions from true axioms; with soundness, exhibiting a single model of $\Gamma$ immediately proves syntactic consistency of $\Gamma$.

## Syntactic derivations, axioms and inference rules

A **Hilbert-style** or **natural-deduction** proof system specifies logical axioms (propositional tautologies, quantifier axioms $\forall x\,\varphi \to \varphi[t/x]$ for $t$ free for $x$ and equality axioms) and inference rules such as modus ponens ($\varphi, \varphi \to \psi \vdash \psi$) and universal generalization. A **derivation** of $\varphi$ from $\Gamma$ is a finite sequence (or tree) of formulas ending in $\varphi$ where each step is an element of $\Gamma$, a logical axiom or the result of applying an inference rule to earlier steps. Because derivations are finite, $\Gamma \vdash \varphi$ always uses only a finite subset $\Gamma_0 \subseteq \Gamma$.

## Soundness by induction on derivation length

To prove a proof system is sound, one verifies two properties: every logical axiom is logically valid, and every inference rule is **truth-preserving** (if the premises are valid consequences of their active assumptions, so is the conclusion). Induction on the length or tree height of a derivation then establishes $\Gamma \vdash \varphi \implies \Gamma \models \varphi$ for all $\Gamma$ and $\varphi$. Careful side conditions—such as $x \notin \mathrm{FV}(\Gamma)$ in universal generalization and $t$ free for $x$ in universal instantiation—are essential to keep every inductive step valid.

## Independence proofs and consistency via models

The contrapositive of soundness is the primary method for proving **unprovability**: to show $\Gamma \not\vdash \varphi$, it suffices to construct a single structure $\mathcal{M}$ satisfying $\Gamma \cup \{\neg\varphi\}$. Likewise, if a theory $T$ admits at least one model $\mathcal{M} \models T$, then $T$ cannot derive $\bot$ (any contradiction $\psi \land \neg\psi$), so $T$ is syntactically consistent. Checking the axioms of a system against finite models or truth tables also exposes unsound candidate rules immediately.

## Definition

Let $\vdash$ be a formal derivability relation on $\mathrm{Form}(\sigma)$.
1. The proof system $\vdash$ is **sound** if for all $\Gamma \subseteq \mathrm{Form}(\sigma)$ and all $\varphi \in \mathrm{Form}(\sigma)$, $\Gamma \vdash \varphi$ implies $\Gamma \models \varphi$.
2. A set of formulas $\Gamma$ is **syntactically consistent** if there is no formula $\psi$ such that $\Gamma \vdash \psi$ and $\Gamma \vdash \neg\psi$.
3. An inference rule $\frac{\varphi_1, \dots, \varphi_k}{\psi}$ is **sound** (truth-preserving) if $\{\varphi_1, \dots, \varphi_k\} \models \psi$ (or, for rules with side conditions on active assumptions, preserves $\Gamma \models \cdot$).

## Theorem

**Soundness Theorem for First-Order Deduction.** If every logical axiom of $\vdash$ is logically valid and every inference rule preserves semantic consequence under its side conditions, then $\Gamma \vdash \varphi$ implies $\Gamma \models \varphi$. Consequently, every satisfiable set of formulas $\Gamma$ is syntactically consistent.

## Proof

Proceed by strong induction on the length $n \ge 1$ of a derivation $\varphi_1, \dots, \varphi_n$ of $\varphi = \varphi_n$ from $\Gamma$. Let $\mathcal{M}$ be any $\mathcal{L}$-structure and $s \colon \mathrm{Var} \to M$ any assignment satisfying all formulas in $\Gamma$.
- If $\varphi_n \in \Gamma$, then $\mathcal{M} \models \varphi_n[s]$ by assumption on $(\mathcal{M}, s)$.
- If $\varphi_n$ is a logical axiom, then $\models \varphi_n$, so $\mathcal{M} \models \varphi_n[s]$. For example, if $\varphi_n$ is $\forall x\,\psi \to \psi[t/x]$ with $t$ free for $x$, then $\mathcal{M} \models (\forall x\,\psi)[s]$ implies $\mathcal{M} \models \psi[s[x \mapsto \bar{s}(t)]]$, which equals $\mathcal{M} \models \psi[t/x][s]$ by the Formula Substitution Theorem.
- If $\varphi_n$ follows by modus ponens from earlier lines $\varphi_i$ and $\varphi_j = (\varphi_i \to \varphi_n)$ ($i, j < n$), the induction hypothesis gives $\mathcal{M} \models \varphi_i[s]$ and $\mathcal{M} \models (\varphi_i \to \varphi_n)[s]$, so $\mathcal{M} \models \varphi_n[s]$.
- If $\varphi_n = \forall x\,\varphi_i$ follows by universal generalization with $x \notin \mathrm{FV}(\Gamma)$, then for any $a \in M$, $s[x \mapsto a]$ agrees with $s$ on $\mathrm{FV}(\Gamma)$ and hence satisfies $\Gamma$; by the induction hypothesis $\mathcal{M} \models \varphi_i[s[x \mapsto a]]$ for all $a \in M$, giving $\mathcal{M} \models (\forall x\,\varphi_i)[s]$.
Finally, if $\Gamma$ has a model $(\mathcal{M}, s)$ and were inconsistent, soundness would yield both $\mathcal{M} \models \psi[s]$ and $\mathcal{M} \models (\neg\psi)[s]$, impossible.

## Worked example

Consider a Hilbert derivation tree where every modus ponens node has 2 premises, every universal generalization node has 1 premise and leaves are axioms or hypotheses. Suppose a derivation tree uses $m = 5$ modus ponens steps and $u = 3$ universal generalization steps. Because each modus ponens step increases the leaf count by 1 (replacing 1 conclusion with 2 premises) while each unary generalization step leaves the leaf count unchanged, the tree has $m + 1 = 6$ leaves and $m + u + (m + 1) = 2m + u + 1 = 14$ total nodes. To verify soundness of an axiomatic independence claim—say showing that group axioms do not derive commutativity $\forall x\,\forall y\,(xy = yx)$—we exhibit the symmetric group $S_3$ of order 6: every group axiom holds in $S_3$, while $(12)(23) \neq (23)(12)$, so by soundness commutativity is unprovable from the group axioms.

## Counterexample

Dropping the eigenvariable side condition $x \notin \mathrm{FV}(\Gamma)$ in universal generalization destroys soundness immediately. Starting from the premise $\Gamma = \{P(x)\}$, unrestricted generalization would derive $\forall x\,P(x)$ in one step, asserting $P(x) \vdash \forall x\,P(x)$. Yet on $M = \{0, 1\}$ with $P^{\mathcal{M}} = \{0\}$ and $s(x) = 0$, we have $\mathcal{M} \models P(x)[s]$ and $\mathcal{M} \not\models (\forall x\,P(x))[s]$, refuting $P(x) \models \forall x\,P(x)$.

### Common mistake

Students sometimes confuse soundness ($\Gamma \vdash \varphi \implies \Gamma \models \varphi$) with completeness ($\Gamma \models \varphi \implies \Gamma \vdash \varphi$). A proof system with zero axioms and zero rules is trivially sound (it proves nothing false), yet wildly incomplete because it cannot even derive $P \to P$.

## Related concepts

This lesson builds on Validity and semantic consequence and Proof by cases. It provides the foundation for Godel completeness theorem.
