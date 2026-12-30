# Ordinals and well-ordering

Ordinals generalize the natural numbers to measure the order type of any well-ordering. In ZFC a von Neumann ordinal is a transitive set well-ordered by $\in$, which makes every ordinal literally the set of all smaller ordinals. This coding gives a canonical representative for each order type, supports transfinite induction and recursion, and supplies the indexing for the cumulative hierarchy and cardinal arithmetic. The two major facts are that every well-ordering is isomorphic to a unique ordinal and that the class of ordinals is itself well-ordered by $\in$.

## Von Neumann ordinals and transitive sets

A set $A$ is **transitive** when every element of an element of $A$ is an element of $A$: $\forall x \in A\,\forall y \in x\,(y \in A)$. A **von Neumann ordinal** is a transitive set $A$ such that $\in$ restricted to $A$ is a strict well-ordering of $A$. The empty set $\emptyset$ is an ordinal, usually written 0; the successor of an ordinal $\alpha$ is $\alpha + 1 = \alpha \cup \{\alpha\}$, and a nonzero ordinal that is not a successor is a **limit ordinal**, such as $\omega = \{0, 1, 2, \dots\}$.

Every ordinal $\alpha$ equals the set of ordinals strictly smaller than it: $\alpha = \{\beta : \beta < \alpha\}$. Consequently:
- $0 = \emptyset$;
- $1 = \{0\} = \{\emptyset\}$;
- $2 = \{0, 1\}$;
- $\alpha < \beta$ holds iff $\alpha \in \beta$;
- the ordinals are linearly ordered by $\in$, and in fact well-ordered: every nonempty class of ordinals has a least element.

Finite ordinals coincide with the natural numbers, and the successor operation $n \mapsto n + 1$ gives the familiar arithmetic. The ordinal $\omega$ is the first infinite ordinal and contains exactly the finite ordinals as elements. Ordinals such as $\omega + 1 = \omega \cup \{\omega\}$, $\omega \cdot 2$ and $\omega^2$ measure the order types of infinite well-orderings; a well-ordering where every element has finitely many predecessors has order type at most $\omega$, whereas the order type of two copies of $\omega$ placed in sequence is $\omega + \omega = \omega \cdot 2$.

## Finite and transfinite ordinal arithmetic

Ordinal addition is defined by transfinite recursion on the right argument:
$$\alpha + 0 = \alpha, \qquad \alpha + (\beta + 1) = (\alpha + \beta) + 1, \qquad \alpha + \lambda = \sup_{\beta < \lambda}(\alpha + \beta) \text{ for limit } \lambda.$$
For finite ordinals $m$ and $n$, ordinary arithmetic agrees: $m + n$ is the usual sum and $m \cdot n$ is the usual product. For infinite ordinals addition is not commutative: $1 + \omega = \omega$ while $\omega + 1 > \omega$, and $\omega + 1$ has a largest element whereas $\omega$ does not. Ordinal multiplication satisfies
$$\alpha \cdot 0 = 0, \qquad \alpha \cdot (\beta + 1) = \alpha \cdot \beta + \alpha, \qquad \alpha \cdot \lambda = \sup_{\beta < \lambda}(\alpha \cdot \beta) \text{ for limit } \lambda.$$
Thus $2 \cdot \omega = \sup_{n < \omega} 2n = \omega$ while $\omega \cdot 2 = \omega + \omega$. Ordinal exponentiation sets $\alpha^0 = 1$, $\alpha^{\beta+1} = \alpha^\beta \cdot \alpha$ and $\alpha^\lambda = \sup_{\beta < \lambda}\alpha^\beta$ for limits; then $2^\omega = \sup_n 2^n = \omega$ as an ordinal, while the cardinal $2^{\aleph_0}$ is a different notion. Every ordinal has a unique **Cantor normal form** $\alpha = \omega^{\beta_1} c_1 + \cdots + \omega^{\beta_k} c_k$ with $\beta_1 > \cdots > \beta_k$ and positive finite coefficients $c_i$.

## Cantor normal form and limit ordinals

Every ordinal $\alpha > 0$ has a unique **Cantor normal form** $\alpha = \omega^{\beta_1} c_1 + \cdots + \omega^{\beta_k} c_k$ with ordinals $\beta_1 > \cdots > \beta_k \ge 0$ and positive natural coefficients $c_i$, which makes ordinal arithmetic computationally transparent: the leading term dominates addition, so adding $\omega^\gamma$ with $\gamma < \beta_k$ appends a new lower term on the right, while putting $\omega^\gamma$ with $\gamma > \beta_1$ on the left absorbs the whole expression. A nonzero ordinal is a **successor ordinal** if it has the form $\alpha + 1$ and a **limit ordinal** if it is neither 0 nor a successor; equivalently $\lambda = \bigcup_{\beta < \lambda} \beta$ and $\operatorname{cf}(\lambda) \le \lambda$. The first infinite limit ordinal is $\omega$, followed by $\omega + \omega = \omega \cdot 2$, $\omega^2$ and $\omega^\omega$; the supremum of the tower $\omega, \omega^\omega, \omega^{\omega^\omega}, \dots$ is the ordinal $\varepsilon_0$, the least fixed point of $\alpha \mapsto \omega^\alpha$, which is the proof-theoretic ordinal of Peano arithmetic. Limit ordinals are the successors of no ordinal and are handled by the limit clause in transfinite induction and recursion.

## Definition

A **transitive set** $A$ satisfies $\forall x \in A\,(x \subseteq A)$. A **von Neumann ordinal** is a transitive set $A$ such that the relation $\in$ restricted to $A$ is a strict well-ordering of $A$. The **order type** of a well-ordering $(W, <)$ is the unique ordinal $\alpha$ for which there exists an order isomorphism $(W, <) \cong (\alpha, \in)$. A **limit ordinal** is an ordinal $\alpha \neq 0$ such that $\beta < \alpha$ implies $\beta + 1 < \alpha$, equivalently $\alpha = \bigcup \alpha$ and $\alpha$ is not a successor. The **successor** of $\alpha$ is $\alpha + 1 = \alpha \cup \{\alpha\}$.

## Theorem

**Ordinal representation and well-ordering.** (1) The class of ordinals is linearly ordered by $\in$, and every nonempty subclass has a least element. (2) Every well-ordering $(W, <)$ is isomorphic to a unique von Neumann ordinal, its order type. (3) The successor of every ordinal is an ordinal, the supremum of a nonempty set of ordinals is an ordinal, and the finite ordinals can be defined recursively by $0 = \emptyset$ and $n + 1 = n \cup \{n\}$.

## Proof

For (1), transitivity of ordinals means that if $\alpha \in \beta$ then every element of $\alpha$ belongs to $\beta$, so $\alpha \subseteq \beta$; if $\alpha \neq \beta$ then $\alpha$ is a proper initial segment of $\beta$. To show any two ordinals are comparable, let $\alpha$ and $\beta$ be ordinals and suppose $\alpha \not\subseteq \beta$. Since $\alpha$ is well-ordered by $\in$, choose the least $\delta \in \alpha$ with $\delta \notin \beta$. For every $\xi \in \beta$ we claim $\xi \in \delta$: otherwise, since $\xi$ and $\delta$ are ordinals, either $\delta \in \xi$ or $\xi = \delta$; the case $\xi = \delta$ contradicts $\delta \notin \beta$, and $\delta \in \xi \in \beta$ contradicts $\delta \notin \beta$ by transitivity of $\beta$. Thus $\beta \subseteq \delta$, and every element of $\delta$ lies in $\alpha$ and, by minimality of $\delta$, in $\beta$; hence $\beta = \delta \in \alpha$. Therefore either $\alpha \subseteq \beta$ or $\beta \in \alpha$, and applying the same argument symmetrically yields $\alpha \in \beta$, $\alpha = \beta$ or $\beta \in \alpha$. For well-ordering, if a nonempty class $C$ of ordinals had no least element, then every $\alpha \in C$ would contain some $\beta \in C$; the axiom of dependent choice builds an infinite descending $\in$-chain $\alpha_0 \ni \alpha_1 \ni \cdots$, contradicting Foundation (equivalently, transfinite induction on a fixed ordinal in $C$ already rules out such a chain).

For (2), let $(W, <)$ be a well-ordering. By transfinite recursion define $f(\alpha)$ to be the least element of $W$ not in $\{f(\beta) : \beta < \alpha\}$ when such an element exists. Replacement produces the set of values $f(\beta)$, and because $W$ is a set, the recursion cannot continue through all ordinals without exhausting $W$; the first ordinal $\theta$ for which $W = \{f(\beta) : \beta < \theta\}$ gives an order isomorphism $\theta \to W$. Uniqueness: if two ordinals $\theta$ and $\theta'$ are both order-isomorphic to $W$, their composition is an automorphism of a well-ordering; the least moved element leads to a strictly smaller moved element, contradiction, so the isomorphism is the identity and $\theta = \theta'$.

For (3), if $\alpha$ is an ordinal then $\alpha + 1 = \alpha \cup \{\alpha\}$ is transitive: an element $x \in \alpha + 1$ is either $x \in \alpha$ (so $x \subseteq \alpha \subseteq \alpha+1$) or $x = \alpha$ (so $x \subseteq \alpha \subseteq \alpha+1$), and $\in$ is a well-ordering adding $\alpha$ as greatest element. If $S$ is a nonempty set of ordinals, $\bigcup S$ is an ordinal and is the least ordinal $\ge$ every element of $S$; if $S$ is a set of ordinals, $\bigcup S$ is a set by Union. The finite ordinals arise by induction: $0 = \emptyset$ is an ordinal, and if $n$ is a finite ordinal then $n + 1 = n \cup \{n\}$ has exactly $n + 1$ elements and is an ordinal.

## Worked example

Check finite ordinal arithmetic from the recursive definitions. The successor of 3 is $3 + 1 = 3 \cup \{3\} = \{0, 1, 2, 3\} = 4$; hence $3 + 1 = 4$. Using the recursion $\alpha + (\beta+1) = (\alpha+\beta)+1$, for $\alpha = 5$ and $\beta = 4$:
$$5 + 0 = 5,\quad 5 + 1 = 6,\quad 5 + 2 = 7,\quad 5 + 3 = 8,\quad 5 + 4 = 9,$$
so $5 + 4 = 9$. For multiplication with $\alpha = 4$ and $\beta = 3$: $4 \cdot 0 = 0$, $4 \cdot 1 = 4$, $4 \cdot 2 = 8$, $4 \cdot 3 = 12$. For a limit, $\omega + 1 = (\omega) + 1 = \omega \cup \{\omega\}$ has $\omega$ as its largest element, while $1 + \omega = \sup_{n < \omega}(1 + n) = \omega$. The order type of $b$ copies of a finite block of size $k$ placed in sequence is the finite ordinal $k \cdot b$; for $b = 7$ blocks of $k = 6$ elements the order type is 42. In the well-ordering of $n$ elements, the number of strict comparisons $x < y$ among distinct elements is $\binom{n}{2}$; for $n = 10$ this is 45.

## Counterexample

The usual arithmetic laws for finite ordinals fail for infinite ones. Commutativity of addition fails: $1 + \omega = \omega$ but $\omega + 1 > \omega$. For multiplication, $2 \cdot \omega = \sup_n 2n = \omega$, while $\omega \cdot 2 = \omega + \omega > \omega$. Also, a linearly ordered set need not be well-ordered: the rationals $(\mathbb{Q}, <)$ have no least element and contain infinite descending chains, so they are not order-isomorphic to any ordinal. The integers $(\mathbb{Z}, <)$ are not well-ordered either. Even a countable well-ordering can exceed $\omega$: the order on $\mathbb{N}$ with all odd numbers before all even numbers has order type $\omega + \omega$, not $\omega$, because the even numbers form a second copy of $\omega$ after the first.

### Common mistake

A common confusion is to treat ordinal exponentiation $2^\omega$ as the cardinality of the power set of $\omega$. As an ordinal, $2^\omega = \sup_{n < \omega} 2^n = \omega$, because the finite numbers $2^n$ are cofinal in $\omega$; as a cardinal, $2^{\aleph_0}$ denotes the cardinality of $\mathcal{P}(\omega)$ and is uncountable by Cantor's theorem. The two operations share notation but have different definitions and values. Similarly, $\alpha + \beta$ in ordinal arithmetic is not symmetric, and one must apply the recursion on the right argument $\beta$ rather than the left argument $\alpha$.

## Related concepts

This lesson builds on ZFC axioms and Partial orders. It provides the foundation for Transfinite induction and recursion, Cardinal arithmetic of sets and Cofinality and regular cardinals.
