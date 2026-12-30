# ZFC axioms

Zermelo-Fraenkel set theory with the Axiom of Choice, written ZFC, is the standard first-order theory in which almost all modern mathematics is formalized. Its language has a single binary relation symbol $\in$, and every mathematical object—numbers, functions, relations, spaces and structures—is coded as a set. The axioms are chosen to block the classic paradoxes of naive comprehension while retaining enough closure to build the set-theoretic universe through the cumulative hierarchy. ZFC is not categorical: by the Löwenheim-Skolem theorem it has countable models, and by forcing it has models with different cardinal arithmetic.

## Extensionality and naive comprehension avoided

The **Axiom of Extensionality** states that sets are determined by their elements:
$$\forall x\,\forall y\,\bigl(\forall z\,(z \in x \leftrightarrow z \in y) \to x = y\bigr).$$
It identifies coextensional sets and rules out urelements or multiple empty sets in the pure theory. Naive comprehension would instead assert that for every formula $\varphi(z)$ there is a set $y = \{z : \varphi(z)\}$, which leads to Russell's paradox with $\varphi(z) \equiv z \notin z$: if $R = \{z : z \notin z\}$, then $R \in R \leftrightarrow R \notin R$. ZFC replaces unrestricted comprehension by the Separation schema restricted to an existing set:
$$\forall a\,\exists b\,\forall z\,\bigl(z \in b \leftrightarrow (z \in a \land \varphi(z))\bigr),$$
for each formula $\varphi(z)$ not containing $b$ free. The restriction $z \in a$ is essential; it prevents constructing the universal set.

## Pairing, unions, power sets and replacement

The finite constructions come from four axioms. **Pairing** says for any $a, b$ there is a set $\{a, b\}$ containing exactly them, and with Separation one forms singletons and ordered pairs; the **Union axiom** says every set $a$ has a union $\bigcup a = \{z : \exists y\,(y \in a \land z \in y)\}$. The **Power Set axiom** gives $\mathcal{P}(a) = \{z : z \subseteq a\}$ for every set $a$. The **Replacement schema** says that for every formula $\varphi(x, y)$ defining a function on a set $a$, the image set $\{y : \exists x \in a\,\varphi(x, y)\}$ exists. Replacement is strictly stronger than Separation in the presence of the other axioms and is needed to show that every well-ordering is isomorphic to a von Neumann ordinal.

Combinatorially, for finite sets the power set has $2^n$ elements when $|a| = n$, and the Cartesian product $a \times b$ has $|a| \cdot |b|$ elements. For a finite union of two sets, $|a \cup b| = |a| + |b| - |a \cap b|$. These counting rules are the finite shadows of the general cardinal arithmetic studied later.

## Foundation, infinity and choice

The **Axiom of Infinity** asserts the existence of an inductive set containing $\emptyset$ and closed under $x \mapsto x \cup \{x\}$, yielding the set of von Neumann natural numbers $\omega$. The **Axiom of Foundation** (regularity) states that every nonempty set has an $\in$-minimal element:
$$\forall a\,\bigl(a \neq \emptyset \to \exists x \in a\,\forall y \in a\,(y \notin x)\bigr).$$
Together with Pairing this implies no set is an element of itself and there are no infinite descending $\in$-chains $x_0 \ni x_1 \ni x_2 \ni \cdots$, so the universe is stratified by the cumulative hierarchy $V_0 = \emptyset$, $V_{\alpha+1} = \mathcal{P}(V_\alpha)$ and $V_\lambda = \bigcup_{\alpha < \lambda} V_\alpha$ at limits. The **Axiom of Choice** states that every family of nonempty sets has a choice function, equivalently every set can be well-ordered, and it completes the list to ZFC. The axiom schema of Separation and Replacement, together with the fixed axioms of Extensionality, Pairing, Union, Power Set, Infinity and Foundation, are collectively called ZF; choosing AC adds the final axiom.

## Definition

The theory **ZFC** in the language $\{\in\}$ consists of: Extensionality; Pairing; Union; Power Set; Infinity; Foundation; the full schema of Separation for all formulas $\varphi$; the full schema of Replacement for all formulas $\varphi$; and the Axiom of Choice. A **model of ZFC** is a structure $(M, E)$ satisfying every axiom, where $E$ interprets $\in$. The **cumulative hierarchy** is defined by transfinite recursion as $V_0 = \emptyset$, $V_{\alpha+1} = \mathcal{P}(V_\alpha)$ and $V_\lambda = \bigcup_{\alpha < \lambda} V_\alpha$ for limit ordinals $\lambda$; a **set** in ZFC is an element of some $V_\alpha$.

## Theorem

**Basic consequences of ZFC.** In ZFC:
1. There is no universal set: $\neg\exists u\,\forall x\,(x \in u)$.
2. For every set $a$ there is a unique ordered pair set $\langle a, b\rangle$ and the Cartesian product $a \times b$ exists.
3. Every well-ordering is isomorphic to a unique von Neumann ordinal.
4. The Axiom of Choice is equivalent over ZF to Zorn's Lemma and to the Well-Ordering Principle.
5. The cumulative hierarchy exhausts the universe: every set belongs to some $V_\alpha$.

## Proof

(1) If a universal set $u$ existed, Separation with the formula $z \notin z$ would give $R = \{z \in u : z \notin z\}$. Since $u$ contains every set, $R$ is a set and $R \in u$; then $R \in R \leftrightarrow R \notin R$, a contradiction. Thus comprehension must be bounded by an existing set.

(2) The **Kuratowski ordered pair** is $\langle a, b\rangle = \{\{a\}, \{a, b\}\}$. Pairing builds the two inner sets and then the outer pair, and $a \times b = \{z \in \mathcal{P}(\mathcal{P}(a \cup b)) : \exists x \in a\,\exists y \in b\,z = \langle x, y\rangle\}$ exists by Separation and Power Set. The defining property $\langle a, b\rangle = \langle c, d\rangle \leftrightarrow (a = c \land b = d)$ follows from Extensionality by checking whether $a = b$.

(3) Let $(A, <)$ be a well-ordering. Define by transfinite recursion the function $f(\alpha)$ sending the ordinal $\alpha$ to the least element of $A$ not yet in the range; Replacement ensures the range is a set, and Foundation plus well-foundedness gives an ordinal $\theta$ where the recursion stabilizes, yielding an order isomorphism $f \colon \theta \to A$. Uniqueness follows because any two ordinals are comparable and an isomorphism between ordinals is the identity on the initial segment.

(4) To see AC implies Zorn's Lemma, let $(P, \le)$ be a poset in which every chain has an upper bound. Suppose $P$ has no maximal element. By AC fix a choice function $c$ assigning to each chain $C \in \mathcal{P}(P)$ an element of $P$ strictly above $C$ (using the upper bound and maximality). Transfinite recursion builds a strictly increasing chain $x_0 < x_1 < \cdots$ indexed by all ordinals, contradicting Replacement and Foundation (there is no injection from the proper class of ordinals into a set). Conversely, Zorn applied to the poset of partial choice functions ordered by extension, where chains have unions as upper bounds, yields a maximal partial choice function, which must have domain the whole family.

(5) Foundation gives the $\in$-rank of each set recursively; transfinite induction on rank shows $x \in V_{\mathrm{rank}(x)+1}$, so every set appears in some stage. The details use Replacement to form the rank function on the transitive closure of a set.

## Worked example

Build the first few von Neumann ordinals: $0 = \emptyset$, $1 = \{0\} = \{\emptyset\}$, $2 = \{0, 1\} = \{\emptyset, \{\emptyset\}\}$, $3 = \{0, 1, 2\}$. Each ordinal $n$ has exactly $n$ elements, and its power set satisfies $|\mathcal{P}(n)| = 2^n$; for $n = 4$ the power set has $2^4 = 16$ elements. If $a$ has 12 elements and $b$ has 9 elements with $|a \cap b| = 4$, then $|a \cup b| = 12 + 9 - 4 = 17$. The Cartesian product $a \times b$ has $12 \cdot 9 = 108$ ordered pairs. For an ordinal stage count, the von Neumann ordinals $0, 1, 2, \dots, n$ are $n + 1$ distinct ordinals and their union $\bigcup (n+1) = n$. These counts illustrate why Pairing, Union and Power Set produce finite sets with the expected sizes without invoking Choice.

## Counterexample

Without the restriction in Separation, or with an unrestricted Comprehension axiom, the theory is inconsistent by Russell's paradox: $R = \{x : x \notin x\}$ gives both $R \in R$ and $R \notin R$. A more subtle failure shows Foundation is not redundant for the consistency of the other axioms in the presence of Anti-Foundation: if a set $x$ satisfies $x = \{x\}$, then $\{x\}$ is a nonempty set with no $\in$-minimal element because $x \in x$. Models of ZFC minus Foundation such as Aczel's anti-foundation allow such self-membered sets, so Foundation genuinely excludes cyclic membership. Also, replacing Replacement by Separation alone produces weaker theories that cannot prove the isomorphism between an arbitrary well-ordering and a von Neumann ordinal, demonstrating that Replacement is not derivable from the remaining ZF axioms.

### Common mistake

A common error is to write Separation as $\exists b\,\forall z\,(z \in b \leftrightarrow \varphi(z))$ without the condition $z \in a$. This is unrestricted Comprehension and is inconsistent by Russell's paradox. In ZFC, Separation always takes a formula $\varphi$ and an already constructed set $a$ and outputs the subset $\{z \in a : \varphi(z)\}$; every use of "the set of all $x$ such that..." must be justified by a bounding set from an axiom such as Power Set, Union, Pairing or Replacement.

## Related concepts

This lesson builds on Set operations and Partial orders. It provides the foundation for Ordinals and well-ordering, Cardinal arithmetic of sets and the Axiom of Choice.
