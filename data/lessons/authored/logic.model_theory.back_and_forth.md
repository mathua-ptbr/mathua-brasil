# Back-and-forth method

How can one prove that two countable infinite structures—such as $(\mathbb{Q}, <)$ and $(\mathbb{Q} \cap (0, 1), <)$—are isomorphic when no simple closed-form formula works in general? Georg Cantor introduced the **back-and-forth method**: construct an isomorphism incrementally by extending finite partial isomorphisms one element at a time, alternating between picking the next uncovered domain element ("forth") and the next uncovered codomain element ("back"). Roland Fraisse later generalized this idea into finite-round games that characterize elementary equivalence for any two structures, countable or uncountable.

## Partial isomorphisms and the forth-and-back extension properties

A **partial isomorphism** $p \colon \mathcal{M} \rightharpoonup \mathcal{N}$ is an isomorphism from a finitely generated substructure of $\mathcal{M}$ onto a substructure of $\mathcal{N}$; in a purely relational signature, it is simply a finite injective map $p \colon \mathrm{dom}(p) \to \mathrm{ran}(p)$ preserving and reflecting every relation. A nonempty family $\mathcal{I}$ of partial isomorphisms from $\mathcal{M}$ to $\mathcal{N}$ is a **back-and-forth system** if for every $p \in \mathcal{I}$:
- *(Forth)* for every $a \in M$, there exists $q \in \mathcal{I}$ extending $p$ with $a \in \mathrm{dom}(q)$;
- *(Back)* for every $b \in N$, there exists $q \in \mathcal{I}$ extending $p$ with $b \in \mathrm{ran}(q)$.

## Cantor's isomorphism theorem for countable structures

If $\mathcal{M}$ and $\mathcal{N}$ are **countable** $\mathcal{L}$-structures admitting a back-and-forth system $\mathcal{I}$, then $\mathcal{M} \cong \mathcal{N}$. Enumerate $M = \{a_0, a_1, \dots\}$ and $N = \{b_0, b_1, \dots\}$, start from any $p_0 \in \mathcal{I}$, and alternate: at even step $2n$, use Forth to extend $p_{2n}$ so $a_n \in \mathrm{dom}(p_{2n+1})$; at odd step $2n+1$, use Back to extend $p_{2n+1}$ so $b_n \in \mathrm{ran}(p_{2n+2})$. The union $h = \bigcup_{k=0}^\infty p_k$ is a total bijective isomorphism $\mathcal{M} \cong \mathcal{N}$. Without the Back step, $h$ would only be an injective embedding, not necessarily surjective.

## Ehrenfeucht-Fraisse games and elementary equivalence

Even when $\mathcal{M}$ and $\mathcal{N}$ are uncountable, a back-and-forth system $\mathcal{I}$ proves $\mathcal{M} \equiv \mathcal{N}$ (and indeed preserves truth of all $\mathcal{L}_{\infty, \omega}$ formulas). Truncating to $k$ rounds yields the **Ehrenfeucht-Fraisse game** $\mathrm{EF}_k(\mathcal{M}, \mathcal{N})$: in each round $r = 1, \dots, k$, Spoiler chooses an element in either $M$ or $N$, and Duplicator responds with an element in the other structure. Duplicator wins iff the resulting $k$-element correspondence $(a_1, \dots, a_k) \mapsto (b_1, \dots, b_k)$ is a partial isomorphism.

## Definition

Let $\mathcal{M}$ and $\mathcal{N}$ be $\mathcal{L}$-structures. A nonempty set $\mathcal{I}$ of partial isomorphisms from $\mathcal{M}$ to $\mathcal{N}$ is a **back-and-forth system** iff:
1. *(Forth)* $\forall p \in \mathcal{I}\ \forall a \in M\ \exists q \in \mathcal{I}\ (p \subseteq q \land a \in \mathrm{dom}(q))$;
2. *(Back)* $\forall p \in \mathcal{I}\ \forall b \in N\ \exists q \in \mathcal{I}\ (p \subseteq q \land b \in \mathrm{ran}(q))$.
For $k \in \mathbb{N}$, a **$k$-back-and-forth system** is a sequence $\mathcal{I}_0 \supseteq \mathcal{I}_1 \supseteq \dots \supseteq \mathcal{I}_k$ with $\mathcal{I}_k \neq \emptyset$ where every $p \in \mathcal{I}_{r+1}$ extends forth and back into $\mathcal{I}_r$.

## Theorem

**Cantor-Fraisse Theorem.**
1. If $\mathcal{M}$ and $\mathcal{N}$ are countable and admit a back-and-forth system $\mathcal{I}$, then $\mathcal{M} \cong \mathcal{N}$ (and every $p \in \mathcal{I}$ extends to a total isomorphism).
2. For arbitrary $\mathcal{M}, \mathcal{N}$ (any cardinality) in a finite relational signature, Duplicator has a winning strategy in $\mathrm{EF}_k(\mathcal{M}, \mathcal{N})$ if and only if $\mathcal{M} \equiv_k \mathcal{N}$.

## Proof

For (1), fix enumerations $M = \{a_n : n < \omega\}$ and $N = \{b_n : n < \omega\}$, and pick any $p_0 \in \mathcal{I}$. Construct a chain $p_0 \subseteq p_1 \subseteq p_2 \subseteq \dots$ in $\mathcal{I}$ inductively: given $p_{2n} \in \mathcal{I}$, apply the Forth condition to $a_n \in M$ to choose $p_{2n+1} \in \mathcal{I}$ extending $p_{2n}$ with $a_n \in \mathrm{dom}(p_{2n+1})$; given $p_{2n+1} \in \mathcal{I}$, apply the Back condition to $b_n \in N$ to choose $p_{2n+2} \in \mathcal{I}$ extending $p_{2n+1}$ with $b_n \in \mathrm{ran}(p_{2n+2})$. Define $h = \bigcup_{m=0}^\infty p_m$. Since the $p_m$ form a chain of functions, $h$ is a well-defined function; by construction $\mathrm{dom}(h) = M$ and $\mathrm{ran}(h) = N$. Any finite tuple $\bar{x} \in M^r$ lies in $\mathrm{dom}(p_m)$ for sufficiently large $m$, where $p_m$ is a partial isomorphism; hence $h$ is injective and preserves and reflects all constants, functions and relations, proving $h \colon \mathcal{M} \cong \mathcal{N}$. For the forward direction of (2), prove by induction on $r \le k$ that if Duplicator has a winning strategy from position $(\bar{a}, \bar{b})$ in $\mathrm{EF}_r$, then $\bar{a}$ and $\bar{b}$ satisfy the same formulas of quantifier rank $\le r$.

## Worked example

Verify the back-and-forth system between two countable dense linear orders without endpoints, $\mathcal{M} = (\mathbb{Q}, <)$ and $\mathcal{N} = (\mathbb{Q}, <)$, and count finite partial isomorphisms on finite suborders. Let $\mathcal{I}$ be the set of all finite order-preserving maps $p \colon \{u_1 < \dots < u_m\} \to \{v_1 < \dots < v_m\}$. Given any $a \in \mathbb{Q} \setminus \mathrm{dom}(p)$, either $a < u_1$ (pick $b < v_1$, no left endpoint), $u_i < a < u_{i+1}$ (pick $b$ between $v_i$ and $v_{i+1}$, density) or $u_m < a$ (pick $b > v_m$, no right endpoint), so Forth holds; symmetry gives Back. Notice that a finite partial isomorphism on $m$ elements divides the order into $m + 1$ open intervals (gaps). Between two finite linear orders of sizes $m = 4$ and $n = 7$, the number of order-preserving partial isomorphisms of domain size $k = 3$ is $\binom{4}{3}\binom{7}{3} = 4 \cdot 35 = 140$, because choosing any 3 elements in $M$ and any 3 elements in $N$ determines a unique increasing bijection between them.

## Counterexample

The **countability** hypothesis in Cantor's theorem cannot be omitted. Let $\mathcal{I}$ be the set of all finite order-preserving maps between $(\mathbb{Q}, <)$ and $(\mathbb{R}, <)$. Exactly the same density and no-endpoints argument verifies that $\mathcal{I}$ satisfies both Forth and Back! Thus $(\mathbb{Q}, <) \equiv (\mathbb{R}, <)$, yet no isomorphism can exist because $|\mathbb{Q}| = \aleph_0 \neq 2^{\aleph_0} = |\mathbb{R}|$—the $\omega$-stage alternation exhausts $\mathbb{Q}$ but can never exhaust uncountable $\mathbb{R}$.

### Common mistake

Students sometimes verify only the Forth property and declare $\mathcal{M} \cong \mathcal{N}$. Every finite order-preserving map from $(\mathbb{Q}, <)$ to $(\mathbb{Q} \cap [0, \infty), <)$ satisfies the Forth property (one can always embed any new rational above 0), yet the two orders are not isomorphic because the second has a least element 0—which immediately breaks the Back property when $b = 0$ is challenged after mapping some $a$ to 1.

## Related concepts

This lesson builds on Elementary embeddings and substructures and Relations, functions and partitions.
