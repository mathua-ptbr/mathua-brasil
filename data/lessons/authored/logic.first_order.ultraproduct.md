# Ultraproducts and Los theorem

Given an indexed family of $\mathcal{L}$-structures $\{\mathcal{M}_i : i \in I\}$, the ordinary Cartesian product $\prod_{i \in I} \mathcal{M}_i$ rarely preserves disjunctions or negations: a field product $\mathbb{F}_p \times \mathbb{F}_q$ has zero divisors and is no longer a field. An **ultraproduct** fixes this by taking a quotient of the product modulo an **ultrafilter** $\mathcal{U}$ on $I$, which acts as a decisive voting system declaring every subset of indices either "large" ($\in \mathcal{U}$) or "small" ($\notin \mathcal{U}$). Los's Theorem shows that a first-order sentence holds in the ultraproduct if and only if the set of coordinates where it holds is large, yielding a purely algebraic proof of Compactness and concrete constructions of hyperreal numbers.

## Filters, ultrafilters and finite-index voting

A **filter** $\mathcal{F}$ on a nonempty index set $I$ is a family of subsets of $I$ such that $I \in \mathcal{F}$, $\emptyset \notin \mathcal{F}$, $\mathcal{F}$ is closed under finite intersections ($A, B \in \mathcal{F} \implies A \cap B \in \mathcal{F}$) and $\mathcal{F}$ is upward closed ($A \in \mathcal{F}$ and $A \subseteq B \implies B \in \mathcal{F}$). A filter $\mathcal{U}$ is an **ultrafilter** if for every $A \subseteq I$, exactly one of $A$ or $I \setminus A$ belongs to $\mathcal{U}$. On a finite set $I$ of size $m$, every ultrafilter is **principal** ($\mathcal{U}_i = \{A \subseteq I : i \in A\}$ for a unique $i \in I$), containing exactly $2^{m-1}$ subsets; on an infinite set $I$, Zorn's lemma extends the cofinite (Frechet) filter to a **non-principal** ultrafilter containing no finite sets.

## Reduced products and ultraproduct quotient structures

Given structures $\{\mathcal{M}_i : i \in I\}$ and an ultrafilter $\mathcal{U}$ on $I$, define an equivalence relation $\sim_{\mathcal{U}}$ on $\prod_{i \in I} M_i$ by
$$f \sim_{\mathcal{U}} g \iff \{i \in I : f(i) = g(i)\} \in \mathcal{U}.$$
The **ultraproduct** $\mathcal{M} = \prod_{i \in I} \mathcal{M}_i / \mathcal{U}$ has domain $(\prod_{i \in I} M_i)/{\sim_{\mathcal{U}}}$, constants $c^{\mathcal{M}} = [(c^{\mathcal{M}_i})_{i \in I}]$, functions $f^{\mathcal{M}}([g_1], \dots, [g_n]) = [(f^{\mathcal{M}_i}(g_1(i), \dots, g_n(i)))_{i \in I}]$ and relations $([g_1], \dots, [g_n]) \in R^{\mathcal{M}} \iff \{i \in I : (g_1(i), \dots, g_n(i)) \in R^{\mathcal{M}_i}\} \in \mathcal{U}$. When all $\mathcal{M}_i = \mathcal{N}$ are identical, the result is the **ultrapower** $\mathcal{N}^I / \mathcal{U}$.

## Los's Fundamental Theorem and compactness without syntax

Los's Theorem establishes that truth in the ultraproduct is decided coordinatewise by $\mathcal{U}$: for every formula $\varphi(x_1, \dots, x_k)$ and elements $[g_1], \dots, [g_k]$,
$$\prod_{i \in I} \mathcal{M}_i / \mathcal{U} \models \varphi([g_1], \dots, [g_k]) \iff \{i \in I : \mathcal{M}_i \models \varphi(g_1(i), \dots, g_k(i))\} \in \mathcal{U}.$$
In particular, the diagonal embedding $a \mapsto [(a)_{i \in I}]$ embeds any structure $\mathcal{N}$ elementarily into its ultrapower $\mathcal{N}^I / \mathcal{U}$. Furthermore, taking $I$ to be the set of finite subsets of a finitely satisfiable theory $\Gamma$ gives a purely semantic proof of the Compactness Theorem without mentioning formal proofs.

## Definition

Let $I$ be a nonempty set. An **ultrafilter** $\mathcal{U} \subseteq \mathcal{P}(I)$ is a collection of subsets of $I$ satisfying:
1. $\emptyset \notin \mathcal{U}$ and $I \in \mathcal{U}$;
2. $A, B \in \mathcal{U} \implies A \cap B \in \mathcal{U}$;
3. $A \in \mathcal{U}$ and $A \subseteq B \subseteq I \implies B \in \mathcal{U}$;
4. For every $A \subseteq I$, either $A \in \mathcal{U}$ or $I \setminus A \in \mathcal{U}$.
The **ultraproduct** $\prod_{i \in I} \mathcal{M}_i / \mathcal{U}$ is the quotient structure defined by $\sim_{\mathcal{U}}$ above.

## Theorem

**Los's Theorem (Fundamental Theorem of Ultraproducts).** Let $\{\mathcal{M}_i : i \in I\}$ be $\mathcal{L}$-structures and $\mathcal{U}$ an ultrafilter on $I$. For every $\mathcal{L}$-formula $\varphi(x_1, \dots, x_k)$ and tuples $g_1, \dots, g_k \in \prod_{i \in I} M_i$,
$$\prod_{i \in I} \mathcal{M}_i / \mathcal{U} \models \varphi([g_1], \dots, [g_k]) \iff \bigl\{i \in I : \mathcal{M}_i \models \varphi(g_1(i), \dots, g_k(i))\bigr\} \in \mathcal{U}.$$

## Proof

Proceed by structural induction on $\varphi$. First, term induction shows $t^{\mathcal{M}}([g_1], \dots, [g_k]) = [(t^{\mathcal{M}_i}(g_1(i), \dots, g_k(i)))_{i \in I}]$, so atomic equality and relation formulas hold by definition of $\sim_{\mathcal{U}}$ and $R^{\mathcal{M}}$. For negation $\neg\psi$, let $S = \{i : \mathcal{M}_i \models \psi(\bar{g}(i))\}$; then $\{i : \mathcal{M}_i \models \neg\psi(\bar{g}(i))\} = I \setminus S$, which lies in $\mathcal{U}$ iff $S \notin \mathcal{U}$ by the ultrafilter dichotomy, matching $\mathcal{M} \not\models \psi([\bar{g}])$ by IH. For conjunction $\psi_1 \land \psi_2$, $\{i : \mathcal{M}_i \models (\psi_1 \land \psi_2)(\bar{g}(i))\} = S_1 \cap S_2$, which lies in $\mathcal{U}$ iff $S_1 \in \mathcal{U}$ and $S_2 \in \mathcal{U}$ by filter intersection and upward closure. For $\exists y\,\psi(\bar{x}, y)$, if $\mathcal{M} \models \exists y\,\psi([\bar{g}], y)$, pick $[h] \in M$ witnessing $\psi([\bar{g}], [h])$; by IH, $A = \{i : \mathcal{M}_i \models \psi(\bar{g}(i), h(i))\} \in \mathcal{U}$, and $A \subseteq B = \{i : \mathcal{M}_i \models \exists y\,\psi(\bar{g}(i), y)\}$ implies $B \in \mathcal{U}$. Conversely, if $B \in \mathcal{U}$, use the Axiom of Choice to pick $h(i) \in M_i$ satisfying $\psi(\bar{g}(i), h(i))$ for each $i \in B$ and arbitrary $h(i) \in M_i$ for $i \notin B$; then $B \subseteq \{i : \mathcal{M}_i \models \psi(\bar{g}(i), h(i))\} \in \mathcal{U}$, so $\mathcal{M} \models \psi([\bar{g}], [h])$ by IH.

## Worked example

Let $I = \{1, 2, 3, 4\}$ with structures of sizes $|M_1| = 2, |M_2| = 3, |M_3| = 5, |M_4| = 4$. The raw Cartesian product has $2 \cdot 3 \cdot 5 \cdot 4 = 120$ tuples. Any ultrafilter on the finite set $I$ is principal, say $\mathcal{U}_3 = \{A \subseteq I : 3 \in A\}$, which contains $2^{4-1} = 8$ subsets of $I$. Under $\sim_{\mathcal{U}_3}$, two tuples $f, g$ are equivalent iff $f(3) = g(3)$, so the ultraproduct collapses isomorphically to $\mathcal{M}_3$ of size 5! By contrast, over the infinite index set $I = \mathbb{N}$ with a non-principal ultrafilter $\mathcal{U}$, the ultraproduct $\prod_{p \text{ prime}} \mathbb{F}_p / \mathcal{U}$ is a field of characteristic 0 because for every prime $q$, the set $\{p : \mathbb{F}_p \models q \cdot 1 \neq 0\}$ is cofinite and hence lies in $\mathcal{U}$.

## Counterexample

Los's Theorem fails if $\mathcal{U}$ is merely a proper filter rather than an ultrafilter. Take $I = \{1, 2\}$, $\mathcal{M}_1 = \mathcal{M}_2 = (\mathbb{F}_2, +, \cdot, 0, 1)$ and the trivial filter $\mathcal{F} = \{I\}$. Then $\prod_i \mathcal{M}_i / \mathcal{F} \cong \mathbb{F}_2 \times \mathbb{F}_2$. Both coordinates satisfy the integral-domain sentence $\forall x\,\forall y\,(xy = 0 \to (x = 0 \lor y = 0))$, so its truth set is $I \in \mathcal{F}$, yet in $\mathbb{F}_2 \times \mathbb{F}_2$ the elements $(1, 0)$ and $(0, 1)$ are nonzero with product $(0, 0)$—disjunction fails to transfer without the ultrafilter property.

### Common mistake

Students often think an ultraproduct over a finite index set $I$ can produce a genuinely new "averaged" structure. Because every ultrafilter on a finite set is principal (if every singleton were outside $\mathcal{U}$, their finite union $I$ would also lie outside $\mathcal{U}$), a finite ultraproduct is always isomorphic to one single factor $\mathcal{M}_{i_0}$.

## Related concepts

This lesson builds on Compactness theorem and Zorn's lemma.
