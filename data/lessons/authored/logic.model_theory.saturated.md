# Saturated models

Compactness guarantees that any single consistent type over $A \subseteq M$ can be realized in *some* elementary extension of $\mathcal{M}$, yet ordinary models like $(\mathbb{Q}, <)$ still omit countless types (such as irrational Dedekind cuts over $\mathbb{Q}$). A **$\kappa$-saturated model** is a richly populated structure that realizes *every* complete type over every parameter subset of size strictly less than $\kappa$. Saturated models unify universality and homogeneity, enabling back-and-forth uniqueness proofs and serving as "monster models" in modern stability theory.

## kappa-saturation and type realization over small parameter sets

An infinite $\mathcal{L}$-structure $\mathcal{M}$ is **$\kappa$-saturated** (for an infinite cardinal $\kappa$) if for every subset $A \subseteq M$ with $|A| < \kappa$ and every complete 1-type $p \in S_1^{\mathcal{M}}(A)$, $p$ is realized in $\mathcal{M}$. By induction on $n$, realizing all 1-types over sets of size $< \kappa$ automatically implies realizing all $n$-types over sets of size $< \kappa$. A structure $\mathcal{M}$ is simply called **saturated** if it is $|M|$-saturated. Thus $(\mathbb{Q}, <)$ is $\aleph_0$-saturated (saturated, since $|\mathbb{Q}| = \aleph_0$ and every type over a finite set $A \subset \mathbb{Q}$ is realized in $\mathbb{Q}$), whereas $(\mathbb{R}, <)$ is *not* $\aleph_1$-saturated because the countable set $\mathbb{N} \subset \mathbb{R}$ leaves the type $\{x > n : n \in \mathbb{N}\}$ unrealized.

## Universality, homogeneity and uniqueness of saturated models

Saturation yields two extraordinary structural symmetries. First, every $\kappa$-saturated model $\mathcal{M}$ is **$\kappa^+$-universal**: every model $\mathcal{N} \equiv \mathcal{M}$ of size at most $\kappa$ embeds elementarily into $\mathcal{M}$. Second, $\mathcal{M}$ is **$\kappa$-homogeneous**: every elementary partial map $f \colon A \to M$ with $|A| < \kappa$ extends to an elementary map covering any additional element $a \in M$ (and when $|M| = \kappa$, to a full automorphism of $\mathcal{M}$). Combining these via transfinite back-and-forth proves that any two saturated elementarily equivalent models of the *same* cardinality $\kappa$ are isomorphic.

## Existence bounds, continuum assumptions and countable saturation

Building a $\kappa$-saturated model of size $\kappa$ requires realizing all types in $\bigcup_{|A| < \kappa} S_1(A)$ along an elementary chain of length $\kappa$. For a countable theory $T$, an **$\aleph_0$-saturated countable model** exists if and only if $|S_n(T)| \le \aleph_0$ for every $n \ge 1$ ($T$ is **small**). For uncountable $\kappa$, a saturated model of size $\kappa$ always exists whenever $\kappa^{<\kappa} = \kappa$ (for instance $\kappa = \aleph_1$ under CH, or any inaccessible cardinal), or unconditionally when $T$ is $\kappa$-stable ($|S_1(A)| \le \kappa$ whenever $|A| \le \kappa$).

## Definition

Let $\mathcal{M}$ be an infinite $\mathcal{L}$-structure and $\kappa$ an infinite cardinal.
1. $\mathcal{M}$ is **$\kappa$-saturated** iff for every $A \subseteq M$ with $|A| < \kappa$, every $p \in S_1^{\mathcal{M}}(A)$ is realized in $\mathcal{M}$.
2. $\mathcal{M}$ is **saturated** iff $\mathcal{M}$ is $|M|$-saturated.
3. $\mathcal{M}$ is **$\kappa$-homogeneous** iff whenever $A \subseteq M$ has $|A| < \kappa$, $f \colon A \to M$ is a partial elementary map and $a \in M$, there exists $b \in M$ such that $f \cup \{(a, b)\}$ is partial elementary.

## Theorem

**Uniqueness of Saturated Models.** If $\mathcal{M}$ and $\mathcal{N}$ are elementarily equivalent saturated $\mathcal{L}$-structures of the same infinite cardinality $\kappa = |M| = |N|$, then $\mathcal{M} \cong \mathcal{N}$.

## Proof

Enumerate $M = \{a_\alpha : \alpha < \kappa\}$ and $N = \{b_\alpha : \alpha < \kappa\}$. Construct by transfinite recursion a continuous ascending chain of partial elementary maps $\{f_\alpha : \alpha < \kappa\}$ from $\mathcal{M}$ to $\mathcal{N}$ with $|\mathrm{dom}(f_\alpha)| < \kappa$. At $\alpha = 0$, set $f_0 = \emptyset$, which is partial elementary because $\mathcal{M} \equiv \mathcal{N}$. At a limit $\lambda < \kappa$, set $f_\lambda = \bigcup_{\alpha < \lambda} f_\alpha$; a union of a chain of partial elementary maps is partial elementary, and its domain has size at most $\max(|\lambda|, \aleph_0) < \kappa$ (for $\kappa = \aleph_0$ there is no nonzero limit ordinal below $\kappa$, while for uncountable $\kappa$ both $|\lambda| < \kappa$ and $\aleph_0 < \kappa$ hold). At successor step $\alpha + 1$, first perform the **Forth** move on $a_\alpha$: let $p(x) = \mathrm{tp}^{\mathcal{M}}(a_\alpha / \mathrm{dom}(f_\alpha))$ and push its parameters forward via $f_\alpha$ to obtain a complete type $f_\alpha(p) \in S_1^{\mathcal{N}}(\mathrm{ran}(f_\alpha))$. Since $|\mathrm{ran}(f_\alpha)| < \kappa$ and $\mathcal{N}$ is $\kappa$-saturated, some $c \in N$ realizes $f_\alpha(p)$, making $g_\alpha = f_\alpha \cup \{(a_\alpha, c)\}$ partial elementary. Next perform the **Back** move symmetrically on $b_\alpha$ using $\kappa$-saturation of $\mathcal{M}$ to obtain $f_{\alpha+1} \supseteq g_\alpha$ with $b_\alpha \in \mathrm{ran}(f_{\alpha+1})$. Finally $f = \bigcup_{\alpha < \kappa} f_\alpha$ is a total surjective elementary embedding, hence an isomorphism $\mathcal{M} \cong \mathcal{N}$.

## Worked example

Verify $\aleph_0$-saturation of $(\mathbb{Q}, <)$ and examine finite parameter-subset counts that drive saturation checks. In $(\mathbb{Q}, <)$, take any finite parameter set $A = \{a_1 < \dots < a_m\} \subset \mathbb{Q}$. Every complete 1-type over $A$ is either $x = a_i$ (already realized by $a_i$), $x < a_1$ (realized by $a_1 - 1$), $a_i < x < a_{i+1}$ (realized by $(a_i + a_{i+1})/2$) or $a_m < x$ (realized by $a_m + 1$). Thus all $2m + 1$ types over $A$ are realized, proving $(\mathbb{Q}, <)$ is $\aleph_0$-saturated. Inside a finite sample of $n$ elements, the number of parameter subsets of size strictly less than $k$ is $\sum_{j=0}^{k-1} \binom{n}{j}$ (for $n = 6, k = 3$: $1 + 6 + 15 = 22$).

## Counterexample

Completeness and uncountability do not make a model $\aleph_1$-saturated. Take $\mathcal{M} = (\mathbb{R}, <)$, which has cardinality $2^{\aleph_0} \ge \aleph_1$ and is even Dedekind-complete! Let $A = \mathbb{N} \subset \mathbb{R}$, so $|A| = \aleph_0 < \aleph_1$. The partial type $p(x) = \{x > n : n \in \mathbb{N}\}$ is finitely satisfiable in $\mathbb{R}$ (every finite subset is bounded above by $\max(n_i) + 1$), yet no real number exceeds every natural number. Hence $(\mathbb{R}, <)$ omits $p$ and is not $\aleph_1$-saturated (even though it is $\aleph_0$-saturated).

### Common mistake

A common mistake is equating Dedekind completeness of $(\mathbb{R}, <)$ with model-theoretic saturation. Dedekind completeness fills bounded cuts, but $\aleph_1$-saturation requires filling *all* cuts over countable sets—including unbounded cuts above $\mathbb{N}$ and infinitesimal cuts $\{0 < x < 1/n : n \ge 1\}$—which only non-Archimedean ordered extensions can realize.

## Related concepts

This lesson builds on Types and type spaces and Compactness theorem.
