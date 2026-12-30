# Tarski undefinability theorem

Tarski's undefinability theorem states that arithmetical truth cannot be defined by any formula of the language of arithmetic: no formula $\mathrm{Tr}(x)$ in the language of a sufficiently strong theory can satisfy the Tarski biconditionals $\mathrm{Tr}(\overline{\ulcorner\varphi\urcorner}) \leftrightarrow \varphi$ for every sentence $\varphi$. The theorem is the semantic counterpart of Gödel's first incompleteness theorem, and its proof is a compact diagonal argument. It explains why a formal theory has a definable provability predicate but no definable truth predicate, and why truth for a language must be defined in a richer metalanguage.

## Truth predicates and Tarski biconditionals

Let $T$ be a theory in a language $\mathcal{L}$ extending the language of arithmetic, with a Gödel numbering $\ulcorner\cdot\urcorner$ of $\mathcal{L}$-sentences. A **truth predicate** for a class $\mathcal{C}$ of $\mathcal{L}$-sentences is a formula $\mathrm{Tr}(x)$ of one free variable such that for every $\varphi \in \mathcal{C}$,
$$T \vdash \mathrm{Tr}(\overline{\ulcorner\varphi\urcorner}) \leftrightarrow \varphi.$$
These equivalences are the **Tarski biconditionals** for $\mathrm{Tr}$. If $\mathrm{Tr}(x)$ is a formula of $\mathcal{L}$ itself, then the right-hand side $\varphi$ of a biconditional is a sentence in the same language as the left-hand side, so the truth predicate applies to the codes of its own sentences. This self-applicability is exactly what the diagonal lemma exploits.

A **semantic** truth definition would instead be a satisfaction relation $\mathbb{N} \models \varphi$ defined externally in set theory by recursion on the syntactic complexity of formulas, with separate clauses for atomic formulas, connectives, quantifiers and substitution. Tarski showed that for any set-sized structure $\mathcal{M}$ there is a recursively defined satisfaction predicate in a sufficiently strong set theory, so truth for a structure is definable in the metatheory. Undefinability says that this satisfaction relation cannot be represented by a formula of the object language itself when the object language is rich enough to code its own syntax and has enough arithmetic.

## The diagonal argument and the liar sentence

Assume for contradiction that $\mathrm{Tr}(x)$ is a formula in $\mathcal{L}$ satisfying the Tarski biconditionals for all $\mathcal{L}$-sentences. Apply the diagonal lemma to the formula $\lambda(x) \equiv \neg\mathrm{Tr}(x)$, obtaining an $\mathcal{L}$-sentence $L$ such that
$$T \vdash L \leftrightarrow \neg\mathrm{Tr}(\overline{\ulcorner L\urcorner}).$$
By the Tarski biconditional for $L$ applied to $\mathrm{Tr}$, we also have
$$T \vdash \mathrm{Tr}(\overline{\ulcorner L\urcorner}) \leftrightarrow L.$$
Combining the two equivalences yields $T \vdash L \leftrightarrow \neg L$. In classical logic over a consistent theory $T$, that is impossible: from $L \leftrightarrow \neg L$ one derives both $L$ and $\neg L$ by propositional reasoning, so $T$ would prove $0 = 1$ and be inconsistent. Therefore no such truth predicate exists for a consistent theory that can represent the diagonal function. The sentence $L$ is the formal **liar sentence**; its role is to derive a contradiction inside $T$ rather than to be evaluated as a natural-language paradox.

The argument relies on $T$ being consistent and on the same arithmetic strength $T \supseteq Q$ needed for representability and the diagonal lemma. It also relies on the language $\mathcal{L}$ being able to express its own syntax and diagonalization; a language without arithmetic or without a definable substitution function does not support the construction. For a finite language with only finitely many sentences, a truth table row could define truth, so infinite syntax is another necessary ingredient.

## Truth, provability and the hierarchy of predicates

The contrast with provability is decisive. The formula $\mathrm{Prov}_T(x) \equiv \exists p\,\mathrm{Prf}_T(p, x)$ is $\Sigma_1$ and represents "$x$ is the code of a theorem of $T$," yet it satisfies only $\mathrm{Prov}_T(\overline{\ulcorner\varphi\urcorner}) \to \varphi$ when $T$ is sound, never the reverse biconditional needed for all sentences; for a Gödel sentence $G$ we have $\neg G \leftrightarrow \neg\mathrm{Prov}_T(\overline{\ulcorner G\urcorner})$ and $T \nvdash G$ but $T$ also cannot prove $\neg\mathrm{Prov}_T$, so the biconditionals fail. Truth is not definable at the arithmetical level, while provability is $\Sigma_1$. Tarski's undefinability motivates the **arithmetical hierarchy**: the class of $\Delta_0$ formulas is subject to unbounded quantifiers one layer at a time, and truth for $\Sigma_n$ formulas is definable by a $\Sigma_n$ truth predicate in a suitable metatheory, but truth for all formulas is not definable at any finite level.

## Definition

Let $\mathcal{L}$ be a first-order language extending the language of arithmetic and let $T$ be a recursively axiomatized consistent theory in $\mathcal{L}$ containing Robinson arithmetic $Q$. A **truth predicate** for $\mathcal{L}$-sentences relative to $T$ is an $\mathcal{L}$-formula $\mathrm{Tr}(x)$ with one free variable $x$ such that for every $\mathcal{L}$-sentence $\varphi$ of the language, $T \vdash \mathrm{Tr}(\overline{\ulcorner\varphi\urcorner}) \leftrightarrow \varphi$, where $\ulcorner\varphi\urcorner$ is the Gödel number of $\varphi$ and $\overline{\ulcorner\varphi\urcorner}$ is its numeral. The theory has the **Tarski biconditionals** for $\mathrm{Tr}$ if these equivalences all hold.

## Theorem

**Tarski undefinability theorem.** No consistent recursively axiomatized extension $T$ of Robinson arithmetic $Q$ in a language $\mathcal{L}$ extending arithmetic has an $\mathcal{L}$-formula $\mathrm{Tr}(x)$ satisfying the Tarski biconditionals for all $\mathcal{L}$-sentences. Equivalently, the set $\mathrm{Th}(\mathbb{N})$ of codes of true arithmetical sentences is not definable in the standard model $\mathbb{N}$ by any formula of the language of arithmetic.

## Proof

Assume for contradiction that $\mathrm{Tr}(x)$ is a formula of $\mathcal{L}$ such that $T \vdash \mathrm{Tr}(\overline{\ulcorner\varphi\urcorner}) \leftrightarrow \varphi$ for every $\mathcal{L}$-sentence $\varphi$. Because $T \supseteq Q$, the diagonal lemma supplies a sentence $L$ in $\mathcal{L}$ such that
$$T \vdash L \leftrightarrow \neg\mathrm{Tr}(\overline{\ulcorner L\urcorner}).$$
Applying the Tarski biconditional to the sentence $L$ gives $T \vdash \mathrm{Tr}(\overline{\ulcorner L\urcorner}) \leftrightarrow L$. Substituting this equivalence into the first gives $T \vdash L \leftrightarrow \neg L$. From $L \leftrightarrow \neg L$, classical propositional logic derives $(L \to \neg L) \land (\neg L \to L)$; the first conditional with a case split on $L$ yields $\neg L$ and the second yields $L$, so $T \vdash L$ and $T \vdash \neg L$. In particular $T$ proves every sentence, including $\neg(0 = 0)$, contradicting consistency. Hence no such formula $\mathrm{Tr}$ exists. For the final equivalent statement, if a formula $\varphi(x)$ defined the set of codes of true arithmetical sentences in $\mathbb{N}$, then taking $\mathrm{Tr}(x)$ to be $\varphi(x)$ and $T$ to be $\mathrm{Th}(\mathbb{N})$ would satisfy each biconditional in the standard model and hence as a theorem of $\mathrm{Th}(\mathbb{N})$, contradicting the argument since $\mathrm{Th}(\mathbb{N})$ is complete, consistent and includes $Q$.

## Worked example

Suppose a language has $n$ well-formed sentences and one tried to code truth by a formula selecting a subset of the $n$ codes. The power set of the $n$ codes has $2^n$ possible truth sets; for $n = 4$ that is 16 candidates. A single formula with $p$ free parameters over an $n$-element structure can define at most $n^p$ subsets, so with $n = 4$ and $p = 1$ at most 4 of the 16 subsets are parameter-definable. In the infinite language, a formula $\mathrm{Tr}(x)$ would have to choose exactly one truth value for each of the infinitely many sentences, and the diagonal sentence $L$ evades every such choice by flipping the value assigned to its own code. For a finite syntactic count, if a formula has $b = 3$ binary connectives and $u = 2$ negations, its parse tree has $b + 1 = 4$ atomic leaves and $2b + u + 1 = 2(3) + 2 + 1 = 9$ nodes; the diagonal construction adds a numeral for the code rather than increasing the formula's depth recursively. If a finite fragment contains $n = 5$ sentences and $k = 2$ of them are diagonalized, the remaining $2^{5-2} = 8$ truth assignments are still constrained, illustrating how the diagonal sentence forces inconsistency rather than a consistent assignment.

## Counterexample

Undefinability fails if the theory is too weak to represent diagonalization or if the language is not expressive enough. Consider the structure $(\mathbb{N}, <)$ with only the order relation and no addition or multiplication. Its complete first-order theory in the language $\{<\}$ is decidable and admits quantifier elimination, and there is no definable diagonal function $\mathrm{sub}(u, v)$ because the language cannot express numerals coding formulas; a truth predicate for the quantifier-free fragment is definable after quantifier elimination by comparing intervals. Thus Tarski undefinability is not a universal prohibition on all languages; it requires at least the arithmetic strength needed for Gödel numbering, representability and the diagonal lemma.

### Common mistake

A common error is to think that Tarski's theorem says truth is not well-defined or that every sentence is neither true nor false. Truth for the standard model $\mathbb{N}$ is perfectly well defined in set theory and is used throughout model theory; what Tarski proves is that the set $\mathrm{Th}(\mathbb{N})$ is not **definable by a formula of the arithmetic language itself** and hence is not recursively axiomatizable. A related mistake is to confuse $\mathrm{Prov}_T(x)$ with a truth predicate: provability is $\Sigma_1$ and definable in arithmetic, while truth for all arithmetical sentences is not.

## Related concepts

This lesson builds on Gödel numbering and diagonalization and Tarski satisfaction and truth. It provides the foundation for the arithmetical hierarchy and the model theory of arithmetic, including nonstandard models and the satisfaction class construction.
