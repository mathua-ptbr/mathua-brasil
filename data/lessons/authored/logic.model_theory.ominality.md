# O-minimal structures

Arbitrary definable subsets of $\mathbb{R}$ can be wildly pathological once $\mathbb{Z}$ is definable—as happens in $(\mathbb{R}, +, \cdot, \sin)$, where $\sin(\pi x) = 0$ encodes the integers and all of arithmetic complexity. **O-minimality** ("order-minimality") isolates tame expansions of dense linear orders where *every* parametrically definable subset of the line is simply a finite union of points and open intervals. This single one-dimensional axiom forces remarkable higher-dimensional geometric tameness, including the Monotonicity Theorem and finite cell decomposition, unifying real algebraic geometry with real analytic and exponential expansions.

## O-minimal axiom and one-dimensional definable sets

Let $\mathcal{M} = (M, <, \dots)$ be a densely linearly ordered structure without endpoints (possibly carrying extra functions and relations). $\mathcal{M}$ is **o-minimal** if every subset $X \subseteq M$ definable by a first-order formula $\varphi(x, \bar{b})$ with parameters $\bar{b} \in M^k$ is a finite union of singleton points $\{a\}$ and open intervals $(c, d)$ (where $c \in M \cup \{-\infty\}$ and $d \in M \cup \{+\infty\}$). For example, the ordered real field $(\mathbb{R}, +, \cdot, <)$ is o-minimal by Tarski-Seidenberg quantifier elimination, because every single-variable polynomial inequality $p(x) > 0$ holds on finitely many intervals separated by the roots of $p$.

## Monotonicity theorem and cell decomposition in $M^n$

O-minimality in dimension 1 propagates to all finite dimensions $M^n$. The **Monotonicity Theorem** asserts that for any definable function $f \colon (a, b) \to M$ in an o-minimal structure, there exist finitely many split points $a = c_0 < c_1 < \dots < c_m < c_{m+1} = b$ such that on each open subinterval $(c_i, c_{i+1})$, $f$ is continuous and either constant, strictly increasing or strictly decreasing. In $\mathbb{R}^n$, the **Cell Decomposition Theorem** partitions every definable set $X \subseteq M^n$ into finitely many definable **cells** (inductively built as graphs of continuous definable functions or open bands between two such functions), each homeomorphic to an open cube $(0, 1)^d$ for some $0 \le d \le n$.

## Euler characteristic, uniform finiteness and Wilkie's theorem

Because every definable set decomposes into finitely many cells, o-minimal structures enjoy **uniform finiteness**: for any definable family $\{X_{\bar{b}}\}_{\bar{b} \in M^k}$ of subsets of $M$, there is a single finite integer $N$ bounding the number of connected components (and finite cardinalities) across all parameters $\bar{b}$. Moreover, assigning $(-1)^d$ to each $d$-dimensional cell produces a well-defined additive **o-minimal Euler characteristic** $\chi(X) = \sum_{d=0}^n (-1)^d c_d$ invariant under definable bijections. Deeply, Alex Wilkie proved that $(\mathbb{R}, +, \cdot, <, \exp)$ is also o-minimal, extending tame geometry far beyond polynomials.

## Definition

Let $\mathcal{M} = (M, <, \dots)$ be a structure expanding a dense linear order without endpoints.
1. $\mathcal{M}$ is **o-minimal** iff every subset $X \subseteq M$ definable with parameters from $M$ is a finite union of points and open intervals $(a, b)$ with $a, b \in M \cup \{-\infty, +\infty\}$.
2. A **0-cell** in $M^1$ is a singleton $\{a\}$ and a **1-cell** is an open interval $(a, b)$. Inductively, over a cell $C \subseteq M^n$, a cell in $M^{n+1}$ is either the graph $\Gamma(f) = \{(\bar{x}, f(\bar{x})) : \bar{x} \in C\}$ of a continuous definable function $f \colon C \to M$, or an open band $(f, g)_C = \{(\bar{x}, y) : \bar{x} \in C,\ f(\bar{x}) < y < g(\bar{x})\}$ where $f, g$ are continuous definable functions (or $\pm\infty$) with $f < g$ on $C$.

## Theorem

**Boundary Finiteness and Closure under Boolean Operations.** Let $\mathcal{M} = (M, <, \dots)$ be o-minimal.
1. A definable subset $X \subseteq M$ has finite boundary $\partial X = \overline{X} \setminus \operatorname{int}(X)$.
2. If $X \subseteq M$ is definable and infinite, then $X$ contains a nonempty open interval; in particular, no infinite discrete set (such as $\mathbb{Z}$ in $\mathbb{R}$) is definable in $\mathcal{M}$.

## Proof

Write $X = \bigcup_{i=1}^r I_i \cup \{p_1, \dots, p_s\}$ as a finite union of pairwise disjoint nonempty open intervals $I_i = (a_i, b_i)$ and isolated points $p_j$ not lying in the closure of any $I_i$ (merging overlapping or adjacent intervals if needed). For each open interval $I_i = (a_i, b_i)$, its interior is $I_i$ and its closure in the order topology is contained in $[a_i, b_i]$, so $\partial I_i \subseteq \{a_i, b_i\} \cap M$ has size at most 2. Each singleton $\{p_j\}$ is closed with empty interior (since $<$ is dense), so $\partial\{p_j\} = \{p_j\}$. Because the boundary of a finite union is contained in the union of boundaries,
$$\partial X \subseteq \{p_1, \dots, p_s\} \cup \bigcup_{i=1}^r (\{a_i, b_i\} \cap M),$$
which has size at most $s + 2r < \infty$. For (2), if $X$ is infinite, it cannot consist solely of finitely many points $\{p_1, \dots, p_s\}$, so at least one nonempty open interval $(a_1, b_1)$ must appear in its decomposition; hence $X$ cannot be discrete because every point of $(a_1, b_1)$ is a limit point of $X$ by density.

## Worked example

In the o-minimal structure $(\mathbb{R}, +, \cdot, <)$, consider a degree-$d$ polynomial $p(x)$ with $d = 5$ distinct real roots $r_1 < r_2 < r_3 < r_4 < r_5$. The roots partition $\mathbb{R}$ into $d = 5$ zero-dimensional cells $\{r_i\}$ and $d + 1 = 6$ open 1-cells $(-\infty, r_1), (r_1, r_2), \dots, (r_5, +\infty)$. The Euler characteristic of $\mathbb{R}$ from this decomposition is $\chi(\mathbb{R}) = 5 \cdot (-1)^0 + 6 \cdot (-1)^1 = 5 - 6 = -1$, matching the single open interval $(-\infty, +\infty)$ ($\chi = (-1)^1 = -1$). On the closed square $[0, 1]^2 \subset \mathbb{R}^2$, a standard cell decomposition uses 4 vertices (0-cells), 4 open edges (1-cells) and 1 open interior (2-cell), giving $\chi([0, 1]^2) = 4 - 4 + 1 = 1$.

## Counterexample

The structure $(\mathbb{R}, +, \cdot, <, \sin)$ is **not** o-minimal. The formula $\varphi(x) \equiv (\sin(x) = 0)$ defines the set $\pi\mathbb{Z} = \{k\pi : k \in \mathbb{Z}\}$, which is an infinite discrete subset of $\mathbb{R}$ containing no open interval and hence cannot be expressed as a finite union of points and open intervals. Similarly, $(\mathbb{Q}, +, \cdot, <)$ is not o-minimal: Julia Robinson proved that $\mathbb{Z}$ is first-order definable in $(\mathbb{Q}, +, \cdot)$, violating o-minimality (even though $(\mathbb{Q}, <)$ alone *is* o-minimal).

### Common mistake

Students often assume that if a structure $\mathcal{M}$ is o-minimal, then every *reduct* fails or every *expansion* stays o-minimal. In fact every reduct of an o-minimal structure containing $<$ remains o-minimal (fewer formulas mean fewer definable sets), whereas adding even one periodic function like $\sin(x)$ immediately destroys o-minimality.

## Related concepts

This lesson builds on Quantifier elimination and The completeness axiom.
