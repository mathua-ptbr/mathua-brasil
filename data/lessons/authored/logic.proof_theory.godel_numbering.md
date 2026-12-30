# Gödel numbering and diagonalization

Gödel numbering turns syntax into arithmetic. Every symbol, formula and proof of a formal language is assigned a natural number in an effectively computable and uniquely decodable way, so that syntactic operations such as substitution, checking whether a sequence is a proof and forming the negation of a formula become primitive recursive numerical operations. Once syntax is represented by numbers, the diagonal lemma constructs a sentence that refers to its own code, and that self-reference is the mechanism behind the incompleteness theorems, Tarski's undefinability theorem and Löb's theorem.

## Coding finite sequences by prime powers

A **Gödel numbering** of a formal language with symbol alphabet $\Sigma$ is an injective computable function $\ulcorner \cdot \urcorner$ from finite strings over $\Sigma$ to $\mathbb{N}$ whose range and inverse are computable by primitive recursive functions. The classical choice fixes a prime for each symbol, say $p_0 = 2, p_1 = 3, p_2 = 5, \dots$, and codes a string $s_0 s_1 \cdots s_{k-1}$ by
$$\ulcorner s_0 \cdots s_{k-1} \urcorner = \prod_{i < k} p_{i}^{\ulcorner s_i \urcorner + 1},$$
with a leading exponent convention to distinguish strings of different lengths and empty strings. Unique factorization into primes recovers the length and each symbol exponent, so the decoding functions are primitive recursive. For example, assigning symbol codes $1, 2, 3$ to three symbols and using primes $2, 3, 5$, the string $(1, 2, 3)$ has code
$$2^{1+1} \cdot 3^{2+1} \cdot 5^{3+1} = 4 \cdot 27 \cdot 625 = 67500.$$
Because the exponent of each prime is positive, trailing zero exponents are absent and the length is the number of distinct prime factors in the code.

Prime-power coding is not the only option, but it has the two properties needed for arithmetization. First, the code of a syntactic object is computable by a primitive recursive function, and the predicate "$x$ is the code of a well-formed formula" is primitive recursive. Second, concatenation, substitution of a numeral into a formula and the proof predicate $\mathrm{Prf}_T(x, y)$ are primitive recursive because they operate on finitely many prime exponents bounded by the codes. The set of theorem codes of a recursively axiomatized theory $T$ is therefore recursively enumerable, since $T \vdash \varphi$ iff $\exists p\,\mathrm{Prf}_T(p, \ulcorner\varphi\urcorner)$.

## The diagonal lemma and self-reference

The **diagonal lemma** (also called the fixed-point lemma) states that for every formula $\psi(x)$ of arithmetic with one free variable, there is a sentence $\delta$ such that $T \vdash \delta \leftrightarrow \psi(\overline{\ulcorner\delta\urcorner})$. The proof uses a substitution function $\mathrm{sub}(u, v)$ that replaces the free variable of the formula coded by $u$ by the numeral for $v$, yielding the code of $\psi(\overline{v})$ when $u = \ulcorner\psi(x)\urcorner$. Define the **diagonal function** $d(u) = \mathrm{sub}(u, u)$. If $d$ is represented by a formula $\mathrm{Diag}(u, v)$ and $\psi(x)$ is given, let $\theta(x)$ be the formula
$$\exists y\,(\mathrm{Diag}(x, y) \land \psi(y)),$$
and let $k = \ulcorner\theta(x)\urcorner$. Set $\delta = \theta(\overline{k})$. Then the diagonal function applied to $k$ produces $\ulcorner\theta(\overline{k})\urcorner = \ulcorner\delta\urcorner$, so $T$ proves $d(\overline{k}) = \overline{\ulcorner\delta\urcorner}$ and hence $\delta \leftrightarrow \psi(\overline{\ulcorner\delta\urcorner})$.

The lemma is a syntactic theorem about representable functions, not a paradox. The sentence $\delta$ does not literally contain itself as a subformula; it contains a numeral $\overline{\ulcorner\delta\urcorner}$, and the theory proves that this numeral denotes the code of the sentence. This distinction avoids circularity while realizing the effect of self-reference within first-order arithmetic.

## Arithmetized proof and the provability predicate

Once syntax is coded, the relation $\mathrm{Prf}_T(x, y)$, meaning that $x$ is the Gödel number of a valid $T$-proof of the sentence with code $y$, is primitive recursive when the axioms of $T$ are recursively enumerable and the proof system is finitely checkable. A proof is a finite sequence of formulas, each of which is an axiom (checked by an effective enumeration) or follows from earlier lines by a finitely checkable rule; all of these checks are bounded loops over the code $x$ and use only $\Delta_0$ arithmetic. The **provability predicate** is then $\mathrm{Prov}_T(y) \equiv \exists x\,\mathrm{Prf}_T(x, y)$, a $\Sigma_1$ formula. The set of theorem codes $\{y : T \vdash y\}$ is recursively enumerable because one enumerates proof codes and records their conclusions, and it is not recursive for consistent strong theories by Gödel's first theorem. The proof predicate also satisfies the Hilbert-Bernays conditions in the metatheory, which is the bridge to the second incompleteness theorem and Löb's theorem.

## Definition

Let $T$ be a recursively axiomatizable theory in the language of arithmetic. (1) A **Gödel numbering** is an injective computable map $\ulcorner \cdot \urcorner$ from formulas and finite sequences of formulas to $\mathbb{N}$ such that the range and the basic syntactic operations (length, concatenation, substitution, negation, proof checking) are primitive recursive. (2) A formula $\psi(x)$ is a **truth predicate** for a class $\mathcal{C}$ of sentences if for every $\varphi \in \mathcal{C}$, $T$ proves $\psi(\overline{\ulcorner\varphi\urcorner}) \leftrightarrow \varphi$. (3) The **diagonal lemma** asserts that for each formula $\psi(x)$ with at most one free variable $x$, there is a sentence $\delta$ with $T \vdash \delta \leftrightarrow \psi(\overline{\ulcorner\delta\urcorner})$.

## Theorem

**Diagonal lemma and the fixed-point property.** Let $T$ be a consistent recursively axiomatized extension of Robinson arithmetic $Q$ in the language of arithmetic, and fix a Gödel numbering with a representable diagonal function. For every formula $\psi(x)$ in the language of $T$, there exists a sentence $\delta$ of $T$ such that $T \vdash \delta \leftrightarrow \psi(\overline{\ulcorner\delta\urcorner})$. Moreover $\delta$ can be constructed effectively from the code of $\psi$.

## Proof

Choose a fixed-point-free primitive recursive pairing function and a Gödel numbering such that the substitution function $\mathrm{sub}(u, v)$ is primitive recursive: $\mathrm{sub}(\ulcorner\varphi(x)\urcorner, m) = \ulcorner\varphi(\overline{m})\urcorner$ for each formula $\varphi(x)$ and numeral $m$. By the representability theorem, $\mathrm{sub}$ is represented in $Q$ by a formula $\mathrm{Sub}(u, v, w)$ satisfying for all $u, v \in \mathbb{N}$:
$$Q \vdash \forall w\,\bigl(\mathrm{Sub}(\overline{u}, \overline{v}, w) \leftrightarrow w = \overline{\mathrm{sub}(u, v)}\bigr).$$
Define the diagonal function $d(u) = \mathrm{sub}(u, u)$, represented by $\mathrm{Diag}(u, w) \equiv \mathrm{Sub}(u, u, w)$. Given $\psi(x)$, let $\theta(x)$ be $\exists w\,(\mathrm{Diag}(x, w) \land \psi(w))$ and let $k = \ulcorner\theta(x)\urcorner$. Let $\delta = \theta(\overline{k})$. In the standard model, $\mathrm{Diag}(\overline{k}, w)$ holds only for $w = \overline{d(k)} = \overline{\mathrm{sub}(k, k)}$. Since $\mathrm{sub}(k, k)$ substitutes the numeral $k$ for the free variable $x$ in $\theta(x)$, it equals $\ulcorner\theta(\overline{k})\urcorner = \ulcorner\delta\urcorner$. Because $Q$ proves the corresponding numeral identity for $\mathrm{Diag}$ and $Q$ proves that numeral equality implies substitutivity, $T$ derives
$$\delta \leftrightarrow \exists w\,(\mathrm{Diag}(\overline{k}, w) \land \psi(w)) \leftrightarrow \psi(\overline{\ulcorner\delta\urcorner}).$$
All steps use only representability in $Q$ and the finitary rules of first-order logic, so the proof is effective and yields the fixed point directly.

## Worked example

Use the symbol codes $1, 2, 3$ and primes $2, 3, 5$ to encode the length-three string $(1, 2, 3)$. Its code is $2^2 \cdot 3^3 \cdot 5^4 = 4 \cdot 27 \cdot 625 = 67500$. Decode 67500: divide by 2 twice to get 16875, divide by 3 three times to get $625 = 5^4$. The positive exponents are $2, 3, 4$, so the original symbol codes are $2 - 1 = 1$, $3 - 1 = 2$ and $4 - 1 = 3$, recovering the string $(1, 2, 3)$ uniquely. For a second check, if a numeral $\overline{\ulcorner\delta\urcorner}$ is built from the code 42, its successor is 43 and the code of the pair $(\ulcorner\delta\urcorner, 1)$ under the pairing $\langle a, b\rangle = 2^a(2b+1)$ has 2-adic valuation 42, which illustrates that coding preserves the information needed for primitive recursive decoding. A formula with $b = 3$ binary connectives and $u = 2$ unary connectives has $2b + u + 1 = 2(3) + 2 + 1 = 9$ nodes in its syntax tree, one of the quantities a Gödel numbering must traverse.

## Counterexample

Diagonalization is not available in every theory or every coding. If one tries to apply the diagonal lemma to a weak theory such as the theory of pure equality with no arithmetic, there is no representable substitution function $d(u)$ because the language cannot express numeral arithmetic or primitive recursion. Likewise, if the numbering is not injective, two different formulas can receive the same code, and the sentence $\delta$ obtained by diagonalizing may refer to a formula other than itself; the equivalence $T \vdash \delta \leftrightarrow \psi(\overline{\ulcorner\delta\urcorner})$ then no longer expresses the intended self-reference. Injectivity and effective decoding are therefore hypotheses of the lemma, not cosmetic conventions.

### Common mistake

A standard error is to think that the diagonal sentence $\delta$ is obtained by substituting the sentence itself into its own free variable, producing an infinite syntactic object. In fact $\delta = \theta(\overline{k})$ contains only the finite numeral $\overline{k} = \overline{\ulcorner\theta(x)\urcorner}$, and the self-reference happens semantically because the theory proves that this numeral denotes the code of $\delta$. Keeping syntax and metatheoretic coding separate avoids the impression that the diagonal lemma is circular or paradoxical.

## Related concepts

This lesson builds on Representability of recursive functions and Proof by diagonalization. It provides the foundation for the first and second Gödel incompleteness theorems and Tarski's undefinability theorem.
