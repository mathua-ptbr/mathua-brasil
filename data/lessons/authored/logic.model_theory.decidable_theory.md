# Decidable and complete theories

A central dream of twentieth-century logic—Hilbert's *Entscheidungsproblem*—was to build an algorithm deciding whether any given mathematical statement follows from a list of axioms. While Church and Turing proved first-order validity undecidable in general, many rich mathematical theories are **decidable**: an algorithm halts on every sentence $\sigma$ and correctly reports whether $T \models \sigma$. Completeness and recursive axiomatizability interact remarkably here: whenever a theory is both recursively enumerable and complete, completeness alone turns semi-decidability of proofs into a total decision procedure.

## Completeness, recursive axiomatizability and decidability

Let $T$ be a consistent first-order theory in a computable signature $\mathcal{L}$.
- $T$ is **complete** if for every $\mathcal{L}$-sentence $\sigma$, either $T \models \sigma$ or $T \models \neg\sigma$.
- $T$ is **recursively (computably) axiomatizable** if there exists a computable set of sentences $\Sigma$ having the same consequences as $T$ (equivalently, the set of theorems $\mathrm{Cn}(T) = \{\sigma : T \vdash \sigma\}$ is recursively enumerable).
- $T$ is **decidable** if $\mathrm{Cn}(T)$ is a computable (recursive) set of sentences: a halting algorithm decides membership $\sigma \in \mathrm{Cn}(T)$.

## Complete recursively axiomatizable theories are decidable

Godel's Completeness Theorem implies that for any recursively axiomatizable theory $T$, the theorem set $\mathrm{Cn}(T)$ is recursively enumerable: one systematically enumerates all finite derivations from $\Sigma$ and outputs their conclusions. If $T$ is also **complete**, then for every sentence $\sigma$, *either* $\sigma$ *or* $\neg\sigma$ eventually appears in that enumeration! Running the proof enumerator until the first occurrence of $\sigma$ or $\neg\sigma$ is guaranteed to halt, yielding a decision algorithm. Combining this with the Los-Vaught test immediately proves decidability of DLO, $\mathrm{ACF}_p$ and $\mathrm{ACF}_0$.

## Effective quantifier elimination and finite completion counts

Even without completeness, **effective quantifier elimination** decides a theory $T$ whenever atomic sentences are decidable: compute the quantifier-free equivalent $\psi$ of a sentence $\sigma$ and evaluate $\psi$ directly. For example, Presburger arithmetic $\mathrm{Th}(\mathbb{Z}, 0, 1, +, <)$ and Tarski's real closed fields $\mathrm{RCF}$ are decidable via effective QE. When a theory $T$ is *incomplete* with $k$ independent axiom choices (yielding $2^k$ consistent complete extensions), adding a finite number of deciding sentences can pass from an incomplete theory to each of its complete decidable completions.

## Definition

Let $T$ be a theory in a computable first-order language $\mathcal{L}$ (fixed under a standard Godel numbering of formulas).
1. $T$ is **recursively axiomatizable** iff there exists a computable set $\Sigma \subseteq \mathrm{Sent}(\mathcal{L})$ such that $\mathrm{Cn}(T) = \mathrm{Cn}(\Sigma)$.
2. $T$ is **decidable** iff $\mathrm{Cn}(T)$ is a computable set; otherwise $T$ is **undecidable**.
3. $T$ is **essentially undecidable** iff every consistent extension $T' \supseteq T$ in the same language is undecidable.

## Theorem

**Decidability of Complete Recursively Axiomatizable Theories.** If a consistent first-order theory $T$ in a computable language is both recursively axiomatizable and complete, then $T$ is decidable.

## Proof

Let $\Sigma$ be a computable axiom set with $\mathrm{Cn}(\Sigma) = \mathrm{Cn}(T)$. Since $\mathcal{L}$ is computable and the rules of first-order deduction are mechanically checkable, the predicate $\mathrm{Proof}_\Sigma(d, \varphi)$ ("$d$ encodes a valid first-order derivation of $\varphi$ from premises in $\Sigma$") is computable. Given any input $\mathcal{L}$-sentence $\sigma$, run the following algorithm: search through integers $d = 0, 1, 2, \dots$ in order; if $\mathrm{Proof}_\Sigma(d, \sigma)$ holds, halt and output YES; if $\mathrm{Proof}_\Sigma(d, \neg\sigma)$ holds, halt and output NO. Because $T$ is complete, either $T \models \sigma$ or $T \models \neg\sigma$. By Godel's Completeness Theorem, either $\Sigma \vdash \sigma$ or $\Sigma \vdash \neg\sigma$, so some $d \in \mathbb{N}$ witnesses one of the two predicates and the search always terminates. Because $T$ is consistent, $\sigma$ and $\neg\sigma$ cannot both be provable, so the output is uniquely YES iff $\sigma \in \mathrm{Cn}(T)$. Hence $\mathrm{Cn}(T)$ is computable.

## Worked example

Consider the theory $\mathrm{ACF}$ of all algebraically closed fields (with characteristic unspecified) versus $\mathrm{ACF}_p$ (characteristic $p$ fixed). Each $\mathrm{ACF}_p$ ($p = 0$ or prime) is recursively axiomatizable (field axioms, monic polynomial roots and characteristic axioms) and $\aleph_1$-categorical with no finite models, hence complete by Los-Vaught and therefore **decidable**! What about $\mathrm{ACF}$ itself? It is incomplete (the sentence $1 + 1 = 0$ is independent), yet it is still decidable: by Lefschetz's transfer principle, a sentence holds in $\mathrm{ACF}_0$ iff it holds in $\mathrm{ACF}_p$ for all sufficiently large primes $p$, and checking $\mathrm{ACF}_0$ plus the finitely many excluded primes decides $\mathrm{ACF}$. On a finite theory with $k = 4$ mutually independent sentences $\alpha_1, \dots, \alpha_4$, specifying a truth value for each yields $2^4 = 16$ distinct complete extensions.

## Counterexample

Completeness *without* recursive axiomatizability does not imply decidability. True arithmetic $T = \mathrm{Th}(\mathbb{N}, 0, S, +, \cdot)$ is trivially **complete** (every arithmetic sentence is either true or false in the standard model $\mathbb{N}$). Yet by Tarski's Undefinability Theorem (and Godel's First Incompleteness Theorem), $\mathrm{Th}(\mathbb{N})$ is not even recursively enumerable, let alone decidable. Dropping completeness also breaks the theorem: Robinson arithmetic $Q$ and Peano arithmetic $\mathrm{PA}$ are recursively axiomatizable (indeed $Q$ is finitely axiomatized), yet both are undecidable.

### Common mistake

Students often claim that "every decidable theory must be complete." That is false: the theory of all algebraically closed fields $\mathrm{ACF}$ and the theory of Boolean algebras are both *incomplete* yet *decidable* (for instance via effective quantifier elimination or finite invariants). Completeness plus recursive axiomatizability is a sufficient condition for decidability, not a necessary one.

## Related concepts

This lesson builds on Godel completeness theorem and Decidable and undecidable languages.
