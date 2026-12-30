# Peano axioms

The Peano axioms give a first-order characterization of the natural numbers with zero, successor and addition and multiplication. In modern mathematical logic they are usually presented in a second-order formulation or as the first-order theory PA whose induction principle is an axiom schema, one induction axiom for each formula of the language. The distinction matters: second-order Peano arithmetic is categorical and pins down the standard model up to isomorphism, while first-order PA has nonstandard models by compactness and cannot prove its own consistency.

## The axioms and the induction schema

The signature of first-order arithmetic is $\sigma_{\mathrm{PA}} = \{0, S, +, \cdot\}$ with constant 0, unary successor $S$ and binary operations $+$ and $\cdot$. The basic axioms are:
1. $\forall x\;(S(x) \neq 0)$ (zero is not a successor).
2. $\forall x\,\forall y\;(S(x) = S(y) \to x = y)$ (successor is injective).
3. $\forall x\;(x + 0 = x)$.
4. $\forall x\,\forall y\;(x + S(y) = S(x + y))$.
5. $\forall x\;(x \cdot 0 = 0)$.
6. $\forall x\,\forall y\;(x \cdot S(y) = x \cdot y + x)$.
Some presentations include the order axioms defining $x \le y$ as $\exists z\,(x + z = y)$, and the induction schema is
$$[\varphi(0) \land \forall x\,(\varphi(x) \to \varphi(S(x)))] \to \forall x\,\varphi(x)$$
for every formula $\varphi(x)$ of the language, with parameters allowed. In a finite fragment the schema is not a single universal statement; each choice of $\varphi$ contributes one axiom.

The numerals are defined recursively by $\overline{0} = 0$ and $\overline{n+1} = S(\overline{n})$. The Peano axioms prove $\overline{m} + \overline{n} = \overline{m+n}$ and $\overline{m} \cdot \overline{n} = \overline{m \cdot n}$ by induction on $n$, and the first two axioms imply $\overline{m} = \overline{n}$ only when $m = n$. Thus the map $n \mapsto \overline{n}$ embeds the metatheoretic natural numbers into every model of PA as an initial segment, though a nonstandard model has additional elements not denoted by any numeral.

## Standard and nonstandard models

An $\mathcal{L}_{\mathrm{PA}}$-structure $\mathcal{M}$ satisfying PA is called a **model of arithmetic**. In the standard model $\mathbb{N} = (\mathbb{N}, 0, S, +, \cdot)$ induction holds for all subsets, hence for all definable sets, and every element is a numeral. A **nonstandard model** of PA contains an element $c$ that is larger than every numeral $\overline{n}$; the **order type** of the standard system segment followed by nonstandard elements is $\mathbb{N} + \mathbb{Z} \cdot q$ for a dense linear order of copies of $\mathbb{Z}$ with endpoints omitted. Such models exist by the compactness theorem: add a fresh constant $c$ and the sentences $c > \overline{n}$ for every numeral $n$; every finite subset is satisfied in $\mathbb{N}$, so the whole set has a model, and that model cannot satisfy $c = \overline{n}$ for any standard $n$.

Induction in a nonstandard model applies only to sets definable by a first-order formula with parameters from the model. A subset $X$ of the domain that contains 0 and is closed under $S$ need not contain all elements unless $X$ is definable; this is why the schema does not collapse nonstandard models. The **overspill lemma** shows that if a definable set contains arbitrarily large standard numerals, then it contains a nonstandard element.

## Recursive arithmetic and finite verification

The recursive definitions of addition and multiplication make PA a natural setting for primitive recursive computation. In the standard model one verifies $\overline{3} + \overline{4} = \overline{7}$ by four applications of the successor recursion, and $\overline{3} \cdot \overline{4} = \overline{12}$ by distributing four copies of 3. In a finite inspection of an induction argument that holds at 0 and is preserved by successor, the property holds at every numeral $\overline{0}, \overline{1}, \dots, \overline{N}$, which is $N + 1$ instances. Because induction is a schema rather than one axiom, a finite proof uses only finitely many induction instances; this finiteness is what allows Gödel numbering to represent the proof relation inside PA.

## Definition

Let $\mathcal{L}_{\mathrm{PA}} = \{0, S, +, \cdot\}$. The **Peano axioms** are the basic axioms (1)-(6) above together with, for every formula $\varphi(x, \bar{p})$ in $\mathcal{L}_{\mathrm{PA}}$, the induction axiom
$$\bigl(\varphi(0, \bar{p}) \land \forall x\,(\varphi(x, \bar{p}) \to \varphi(S(x), \bar{p}))\bigr) \to \forall x\,\varphi(x, \bar{p}).$$
The first-order theory $\mathrm{PA}$ is the set of all sentences in the language that are logical consequences of this axiom set. An **$\omega$-nonstandard model** is a model of PA that is not isomorphic to the standard model $\mathbb{N}$.

## Theorem

**Categoricity of second-order arithmetic and non-standard models of first-order PA.** (a) Every model of the second-order Peano axioms with the full induction axiom $\forall X\subseteq M\,(0 \in X \land \forall x\,(x \in X \to S(x) \in X) \to X = M)$ is isomorphic to $\mathbb{N}$. (b) Every consistent recursively axiomatized extension $T$ of first-order PA has a countable nonstandard model, and no first-order theory with an infinite model is categorical in all infinite cardinalities.

## Proof

For (a), let $\mathcal{M}$ satisfy the second-order Peano axioms. Define the standard copy $N \subseteq M$ as the intersection of all subsets $X \subseteq M$ containing $0^{\mathcal{M}}$ and closed under $S^{\mathcal{M}}$, which is a set because second-order induction quantifies over all subsets. Then $N$ satisfies induction and contains no element other than the interpretations of numerals: if $c \in M \setminus N$, the set $N$ is nonempty, contains 0 and is closed under $S$, yet $N \neq M$, contradicting full induction. The recursion theorem gives an isomorphism $n \mapsto 0^{\mathcal{M}}$ followed by $n$ applications of $S^{\mathcal{M}}$, and injectivity plus the absence of other elements makes it bijective.

For (b), let $c$ be a new constant and let $T' = T \cup \{c > \overline{n} : n \in \mathbb{N}\}$. Every finite subset $F \subseteq T'$ mentions only finitely many numerals, so choosing $c$ to be a numeral larger than all of them satisfies $F$ in the standard model $\mathbb{N}$. By compactness $T'$ has a model $\mathcal{M}$; the element $c^{\mathcal{M}}$ is not a numeral because $c > \overline{n}$ for every standard $n$, so $\mathcal{M}$ is nonstandard. Applying downward Löwenheim-Skolem gives a countable such model. The final statement follows because for any infinite cardinal $\kappa \ge \aleph_0$, compactness with $\kappa$ fresh constants and distinctness axioms produces models of cardinality at least $\kappa$, so no first-order theory can have a unique model in every infinite cardinal.

## Worked example

Verify in PA that $2 + 3 = 5$ using the recursion axioms. Write $\overline{0} = 0$, $\overline{1} = S(0)$, $\overline{2} = S(S(0))$, $\overline{3} = S(S(S(0)))$ and $\overline{5} = S^5(0)$. By axiom (4), $x + S(y) = S(x + y)$. Then
$$\overline{2} + \overline{3} = \overline{2} + S(\overline{2}) = S(\overline{2} + \overline{2}) = S^2(\overline{2} + \overline{1}) = S^3(\overline{2} + \overline{0}) = S^3(\overline{2}) = \overline{5}.$$
Each step uses one instance of (3) or (4), and the final numerical value is $2 + 3 = 5$. For a schema counting check, suppose a finite fragment has $p = 4$ predicate symbols and $q = 6$ formulas used to instantiate induction, with 5 basic axioms; adding one induction axiom for each of the $p \cdot q = 24$ predicate-formula pairs gives $5 + 24 = 29$ axioms in total. In the standard model the property "is among the first $N$ natural numbers" holds at 0 and under successor only up to $N$, which shows why the induction hypothesis must quantify over all $x$ rather than over a bounded range.

## Counterexample

The first-order schema does not imply the second-order induction principle. Let $\mathcal{L}_{\mathrm{PA}}$ be the arithmetic language and add a fresh constant $c$; consider a model with domain $\mathbb{N} \cup \{c\}$ where $c$ behaves like a nonstandard successor chain element above all numerals and all operations are extended recursively. The subset $X = \mathbb{N}$ contains 0 and is closed under the model's successor, yet $X \neq M$ because $c \notin X$. This does not violate the first-order induction schema because $X$ is not definable by any first-order formula of PA; indeed every formula true of a numeral is also true of $c$ in a suitable elementary extension. Thus the failure of induction for $X$ is consistent with every first-order induction instance.

### Common mistake

Students often say that PA is categorical because the induction axiom determines the natural numbers. Only the second-order formulation with the full induction axiom over all subsets is categorical. In first-order PA, induction is restricted to definable subsets, and compactness produces nonstandard models containing elements larger than every numeral. Confusing the two formulations leads to false claims such as "PA proves all true arithmetic sentences" or "every model of PA is the standard model."

## Related concepts

This lesson builds on Proof by induction. It provides the foundation for Representability of recursive functions and Gödel's incompleteness theorems.
