# Cardinal arithmetic of sets

Cardinal numbers measure the size of a set by the existence of bijections, not by an ordering. Two sets have the same cardinality, written $|A| = |B|$, when there is a bijection $A \to B$. For finite sets this agrees with counting, while for infinite sets cardinal arithmetic has genuinely different laws: a countably infinite set can be bijected onto a proper subset of itself, so $\aleph_0 + \aleph_0 = \aleph_0$ and $\aleph_0 \cdot \aleph_0 = \aleph_0$. Cardinals are represented in ZFC by initial ordinals, that is ordinals not bijective to any smaller ordinal, and every set is equipotent to a unique cardinal by the Well-Ordering Principle.

## Equipotence, cardinal addition and cardinal product

The **cardinality** $|A|$ of a set $A$ is the least ordinal $\kappa$ for which there is a bijection $A \to \kappa$; such an ordinal exists by the Well-Ordering Principle. A cardinal is an ordinal $\kappa$ with no bijection onto any $\lambda < \kappa$. The **cardinal sum** of $\kappa$ and $\lambda$ is $|\kappa \times \{0\} \cup \lambda \times \{1\}|$, and the **cardinal product** is $|\kappa \times \lambda|$. For finite cardinal $n$, the power set has cardinal $2^n$, and the Cartesian product has cardinal $|A| \cdot |B|$. Inclusion-exclusion for finite sets states $|A \cup B| = |A| + |B| - |A \cap B|$, and for disjoint sets cardinal addition is ordinary addition.

For infinite cardinals, cardinal addition and multiplication collapse: if $\kappa$ and $\lambda$ are infinite cardinals with $\kappa \le \lambda$, then $\kappa + \lambda = \kappa \cdot \lambda = \lambda$. In particular $\aleph_0 + \aleph_0 = \aleph_0$ and $\aleph_0 \cdot \aleph_0 = \aleph_0$; the bijection $\mathbb{N} \times \mathbb{N} \to \mathbb{N}$ given by the diagonal enumeration $\langle i, j\rangle \mapsto \frac{1}{2}(i+j)(i+j+1) + j$ establishes the latter. Cardinal exponentiation is defined by
$$\kappa^\lambda = |\{f : f \colon \lambda \to \kappa\}|.$$
For finite cardinals this is the usual exponentiation $b^a$ counting functions, and for all cardinals $\kappa^\lambda \cdot \kappa^\mu = \kappa^{\lambda+\mu}$ and $(\kappa^\lambda)^\mu = \kappa^{\lambda \cdot \mu}$.

## Cantor's theorem and the continuum

**Cantor's theorem** states that for every cardinal $\kappa$, the power set has strictly larger cardinality: $\kappa < 2^\kappa$. For finite sets this is the familiar $n < 2^n$ for $n \ge 0$ except $0 < 1$. For infinite sets the proof is the diagonal argument: if $f \colon A \to \mathcal{P}(A)$ were surjective, define $D = \{a \in A : a \notin f(a)\}$. Since $D \subseteq A$, surjectivity gives $D = f(a_0)$ for some $a_0$, and then $a_0 \in D \leftrightarrow a_0 \notin f(a_0) = D$, a contradiction. Hence no set is equipotent to its power set.

The **continuum** is the cardinal $\mathfrak{c} = 2^{\aleph_0} = |\mathbb{R}| = |\mathcal{P}(\mathbb{N})|$, strictly larger than $\aleph_0$ by Cantor's theorem. The **Continuum Hypothesis** CH asserts $\mathfrak{c} = \aleph_1$, that is, there is no cardinal strictly between $\aleph_0$ and $\mathfrak{c}$. Its independence from ZFC is discussed in the lessons on constructibility and forcing. For finite analogues of the continuum, a set with $n$ elements has $2^n$ subsets, and the number of functions from an $n$-element set to a $b$-element set is $b^n$.

## Finite cardinal arithmetic and counting laws

For finite sets cardinal arithmetic is ordinary counting, and the general laws restrict to familiar combinatorial identities. A set with $n$ elements has exactly $2^n$ subsets, and the number of subsets of size $k$ is the binomial coefficient $\binom{n}{k} = \frac{n!}{k!(n-k)!}$, which counts the $k$-element subsets, while the number of ordered $k$-tuples of distinct elements is the falling factorial $n(n-1)\cdots(n-k+1) = \frac{n!}{(n-k)!}$. The number of functions from an $n$-element set to a $b$-element set is $b^n$, the number of injections from a $k$-element set into an $n$-element set is the falling factorial, and the number of subsets of size at most $k$ is $\sum_{i=0}^k \binom{n}{i}$. Inclusion-exclusion generalizes $|A \cup B| = |A| + |B| - |A \cap B|$ to three sets: $|A \cup B \cup C| = |A|+|B|+|C| - |A \cap B| - |A \cap C| - |B \cap C| + |A \cap B \cap C|$. These finite formulas are the basis for the model-counting questions in computability and logic, and they remain valid in ZFC for finite cardinals without any Choice.

## Definition

Sets $A$ and $B$ are **equipotent** (have the same cardinality) if there exists a bijection $f \colon A \to B$. The **cardinal** $|A|$ is the least ordinal $\kappa$ such that $A$ is equipotent to $\kappa$. For cardinals $\kappa$ and $\lambda$, the cardinal operations are
$$\kappa + \lambda = |(\kappa \times \{0\}) \cup (\lambda \times \{1\})|, \qquad \kappa \cdot \lambda = |\kappa \times \lambda|, \qquad \kappa^\lambda = |\kappa^\lambda|,$$
where $\kappa^\lambda$ on the right denotes the set of functions from $\lambda$ to $\kappa$. An infinite cardinal $\kappa$ is **countable** if $\kappa \le \aleph_0$ and **uncountable** if $\kappa > \aleph_0$.

## Theorem

**Cardinal arithmetic laws and Cantor's theorem.** (1) For all cardinals $\kappa$ and $\lambda$, $\kappa + \lambda = \lambda + \kappa$ and $\kappa \cdot \lambda = \lambda \cdot \kappa$. (2) If $\kappa$ and $\lambda$ are infinite cardinals with $\kappa \le \lambda$, then $\kappa + \lambda = \kappa \cdot \lambda = \lambda$. (3) For every set $A$, $|A| < |\mathcal{P}(A)|$, so $2^{|A|} > |A|$; in particular $\aleph_0 < 2^{\aleph_0}$. (4) For any sets $A$ and $B$, $|A \cup B| = |A| + |B| - |A \cap B|$ when all three sets are finite.

## Proof

(1) The maps $(a, 0) \mapsto (a, 1)$ and $(b, 1) \mapsto (b, 0)$ give a bijection $(\kappa \times \{0\}) \cup (\lambda \times \{1\}) \to (\lambda \times \{0\}) \cup (\kappa \times \{1\})$, proving commutativity of cardinal addition. The coordinate-swap map $(x, y) \mapsto (y, x)$ is a bijection $\kappa \times \lambda \to \lambda \times \kappa$, proving commutativity of multiplication.

(2) Assume $\kappa$ and $\lambda$ are infinite with $\kappa \le \lambda$. First prove $\lambda \cdot \lambda = \lambda$. Well-order $\lambda \times \lambda$ by the **reverse lexicographic order**: set $(x, y) \prec (x', y')$ when $\max(x, y) < \max(x', y')$, or the maxima are equal and $x < x'$, or $x = x'$ and $y < y'$. This is a well-ordering because each fiber over a maximum $\alpha$ is the finite product $\alpha \times \alpha$ of ordinals below $\alpha$ ordered lexicographically, and the maximum function strictly decreases along any descending chain. For each $\alpha < \lambda$, the initial segment with maximum at most $\alpha$ has order type $\alpha \cdot \alpha + \cdots$ and cardinality at most $|\alpha| \cdot \aleph_0 < \lambda$: by transfinite induction on the infinite cardinal $\lambda$, every smaller cardinal $\alpha$ satisfies $\alpha \cdot \alpha = \alpha$, so the initial segment has cardinal at most $\alpha$ and is bounded by $\lambda$. Hence the order type of $\lambda \times \lambda$ is at most $\lambda$, while the diagonal $\{(\alpha, \alpha) : \alpha < \lambda\}$ shows it is at least $\lambda$. Therefore $|\lambda \times \lambda| = \lambda$. Now cardinal addition is the size of a disjoint union of copies, so $\lambda \le \kappa + \lambda \le \lambda + \lambda = |\lambda \times \{0, 1\}| \le |\lambda \times \lambda| = \lambda$, giving $\kappa + \lambda = \lambda$. Similarly $\lambda \le \kappa \cdot \lambda \le \lambda \cdot \lambda = \lambda$, so $\kappa \cdot \lambda = \lambda$.

(3) The map $a \mapsto \{a\}$ injects $A$ into $\mathcal{P}(A)$, so $|A| \le |\mathcal{P}(A)|$. If $f \colon A \to \mathcal{P}(A)$ were surjective, the set $D = \{a \in A : a \notin f(a)\}$ would be a subset of $A$ with $D = f(a_0)$ for some $a_0 \in A$. Then $a_0 \in D$ iff $a_0 \notin f(a_0) = D$, a contradiction. Hence no surjection exists, so $|A| < |\mathcal{P}(A)|$, and $\mathcal{P}(A)$ is equipotent to the set $2^A$ of characteristic functions, giving $|\mathcal{P}(A)| = 2^{|A|}$.

(4) For finite sets, $A \cup B$ is the disjoint union of $A \setminus B$, $B \setminus A$ and $A \cap B$, so $|A \cup B| = |A \setminus B| + |B \setminus A| + |A \cap B| = (|A| - |A \cap B|) + (|B| - |A \cap B|) + |A \cap B| = |A| + |B| - |A \cap B|$.

## Worked example

Compute several finite and infinite cardinal quantities. If $|A| = 14$, $|B| = 11$ and $|A \cap B| = 5$, then $|A \cup B| = 14 + 11 - 5 = 20$, the product $|A \times B| = 14 \cdot 11 = 154$, and the set of functions from a 3-element set to a 5-element set has cardinal $5^3 = 125$. If a set has $n = 6$ elements, its power set has $2^6 = 64$ elements. For an infinite check, $\aleph_0 + \aleph_0 = \aleph_0$ because the even numbers form a copy of $\aleph_0$ and the odd numbers another, and $\mathbb{N} \times \mathbb{N}$ is countable via the diagonal enumeration: for $(i, j)$ with $i + j = 2$ the pairs are $(0,2), (1,1), (2,0)$ enumerated at indices $4, 5, 6$ under the formula $\frac{1}{2}(i+j)(i+j+1) + j$, and summing over finite diagonals gives a bijection. The number of subsets of an 8-element set of size at most 2 is $\binom{8}{0} + \binom{8}{1} + \binom{8}{2} = 1 + 8 + 28 = 37$.

## Counterexample

The identity $|A \cup B| = |A| + |B|$ fails without disjointness: for $A = B = \{1, 2, 3\}$ the left side is 3 while the right side is 6. Likewise, for infinite cardinals, naive subtraction does not make sense: $\aleph_0 - \aleph_0$ is not defined because subtracting a countably infinite subset from a countably infinite set can leave 0 elements (remove all of $\mathbb{N}$), a finite nonempty number of elements (remove all but one) or a countably infinite set (remove the even numbers). Cardinal arithmetic has no subtraction operation. Another failed inference is that every infinite cardinal must be either $\aleph_0$ or $2^{\aleph_0}$; that assertion is the Continuum Hypothesis and is independent rather than a theorem of ZFC.

### Common mistake

A frequent mistake is to conclude from Cantor's theorem that there are no infinite cardinals between $\aleph_0$ and $2^{\aleph_0}$ because the interval of real numbers is dense. Cardinality is about bijections, not order density; the real interval $(0,1)$ has cardinality $2^{\aleph_0}$ and can be partitioned into countably many sets such as $[1/(n+1), 1/n)$, each of cardinality $2^{\aleph_0}$, which does not produce a cardinal between $\aleph_0$ and $2^{\aleph_0}$. Whether such a cardinal exists is precisely the Continuum Hypothesis, which is independent of ZFC.

## Related concepts

This lesson builds on Ordinals and well-ordering and Set cardinality. It provides the foundation for Cofinality and regular cardinals, the Continuum Hypothesis and the Axiom of Choice.
