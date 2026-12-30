# Definable sets

Every first-order formula $\varphi(x_1, \dots, x_n)$ carves out a subset of $M^n$ inside a structure $\mathcal{M}$: the tuples that make $\varphi$ true. Studying the collection $\mathrm{Def}(\mathcal{M})$ of definable sets translates logic into geometry and algebra—Boolean connectives become set operations, quantifiers become coordinate projections and automorphisms reveal hard limits on what can ever be defined without parameters. Determining whether a subset is definable (or proving it is not) is a central technique across model theory, algebra and computer science.

## Parameter-free versus parametrically definable subsets

Let $\mathcal{M}$ be an $\mathcal{L}$-structure and $A \subseteq M$ a parameter set. A subset $X \subseteq M^n$ is **$A$-definable** if there exist an $\mathcal{L}$-formula $\varphi(x_1, \dots, x_n, y_1, \dots, y_m)$ and a parameter tuple $\bar{b} \in A^m$ such that
$$X = \varphi(\mathcal{M}, \bar{b}) = \bigl\{\bar{a} \in M^n : \mathcal{M} \models \varphi(\bar{a}, \bar{b})\bigr\}.$$
When $A = \emptyset$, $X$ is **$\emptyset$-definable** (definable without parameters); when $A = M$, $X$ is simply **definable** (with parameters). For every $n \ge 1$, the family $\mathrm{Def}_n(\mathcal{M}, A)$ of $A$-definable subsets of $M^n$ forms a Boolean algebra closed under finite unions, intersections and complements, and the graded family $\{\mathrm{Def}_n(\mathcal{M}, A)\}_{n \ge 1}$ is closed under Cartesian products and coordinate projections $\pi \colon M^{n+1} \to M^n$ (corresponding to $\exists x_{n+1}$).

## Automorphism invariance test for undefinability

Because every automorphism $\sigma \in \mathrm{Aut}(\mathcal{M})$ preserves truth of all $\mathcal{L}$-formulas, any $A$-definable set $X \subseteq M^n$ must be setwise invariant under every automorphism $\sigma \in \mathrm{Aut}(\mathcal{M}/A)$ that fixes $A$ pointwise: $\bar{a} \in X \iff \sigma(\bar{a}) \in X$. Equivalently, every $A$-definable subset is a union of orbits of $\mathrm{Aut}(\mathcal{M}/A)$ on $M^n$. This gives a crisp, purely algebraic method to prove undefinability: to show $X$ is not $A$-definable, exhibit a single automorphism $\sigma \in \mathrm{Aut}(\mathcal{M}/A)$ moving some $\bar{a} \in X$ outside $X$.

## Definable sets on finite models and orbit algebras

On a finite structure $\mathcal{M}$ of size $d$ in a finite signature, every singleton $\{a\}$ is $M$-definable via $x = a$, so *every* subset of $M^n$ is $M$-definable ($2^{d^n}$ sets). Without parameters ($A = \emptyset$), however, the situation is far tighter: by finite-model theory, a subset $X \subseteq M^n$ is $\emptyset$-definable **if and only if** $X$ is a union of $\mathrm{Aut}(\mathcal{M})$-orbits on $M^n$. Thus if $\mathrm{Aut}(\mathcal{M})$ partitions $M^n$ into $r$ orbits, there are exactly $2^r$ $\emptyset$-definable subsets of $M^n$.

## Definition

Let $\mathcal{M}$ be an $\mathcal{L}$-structure and $A \subseteq M$.
1. $X \subseteq M^n$ is **$A$-definable** in $\mathcal{M}$ iff $X = \{\bar{a} \in M^n : \mathcal{M} \models \varphi(\bar{a}, \bar{b})\}$ for some $\mathcal{L}$-formula $\varphi(\bar{x}, \bar{y})$ and $\bar{b} \in A^m$.
2. $\mathrm{Aut}(\mathcal{M}/A) = \{\sigma \in \mathrm{Aut}(\mathcal{M}) : \forall a \in A,\ \sigma(a) = a\}$ is the pointwise stabilizer of $A$.
3. An element $a \in M$ is **definable over $A$** ($a \in \mathrm{dcl}(A)$) iff the singleton $\{a\}$ is $A$-definable; $a$ is **algebraic over $A$** ($a \in \mathrm{acl}(A)$) iff $a$ belongs to some finite $A$-definable subset.

## Theorem

**Automorphism Invariance Theorem (and Finite Converse).**
1. If $X \subseteq M^n$ is $A$-definable in $\mathcal{M}$ and $\sigma \in \mathrm{Aut}(\mathcal{M}/A)$, then $\sigma(X) = X$.
2. If $\mathcal{M}$ is finite (in a finite signature), then $X \subseteq M^n$ is $\emptyset$-definable if and only if $\sigma(X) = X$ for all $\sigma \in \mathrm{Aut}(\mathcal{M})$.

## Proof

For (1), write $X = \varphi(\mathcal{M}, \bar{b})$ with $\bar{b} \in A^m$. Since $\sigma$ is an automorphism of $\mathcal{M}$ fixing $A$ pointwise, $\sigma(\bar{b}) = \bar{b}$. By isomorphism invariance of Tarski satisfaction, for every $\bar{a} \in M^n$,
$$\bar{a} \in X \iff \mathcal{M} \models \varphi(\bar{a}, \bar{b}) \iff \mathcal{M} \models \varphi(\sigma(\bar{a}), \sigma(\bar{b})) \iff \sigma(\bar{a}) \in X,$$
proving $\sigma(X) = X$. For (2), let $M = \{m_1, \dots, m_d\}$ and let $\Delta(z_1, \dots, z_d)$ be the conjunction of all atomic and negated atomic formulas satisfied by $(m_1, \dots, m_d)$ in $\mathcal{M}$ together with $\bigwedge_{i < j} (z_i \neq z_j)$. For any tuple $\bar{a} = (m_{i_1}, \dots, m_{i_n}) \in M^n$, the formula
$$\theta_{\bar{a}}(x_1, \dots, x_n) \equiv \exists z_1 \dots \exists z_d\,\Bigl(\Delta(z_1, \dots, z_d) \land \bigwedge_{r=1}^n (x_r = z_{i_r})\Bigr)$$
is satisfied by $\bar{c} \in M^n$ iff there exists a bijection $m_j \mapsto z_j$ preserving all structure (i.e. an automorphism $\sigma \in \mathrm{Aut}(\mathcal{M})$) sending $\bar{a}$ to $\bar{c}$. Hence $\theta_{\bar{a}}$ defines the exact $\mathrm{Aut}(\mathcal{M})$-orbit of $\bar{a}$, and taking the finite disjunction over all orbits contained in an $\mathrm{Aut}(\mathcal{M})$-invariant set $X$ defines $X$ without parameters.

## Worked example

Consider the finite directed cycle $\mathcal{M} = (\mathbb{Z}/6\mathbb{Z}, E)$ where $(u, v) \in E$ iff $v \equiv u + 1 \pmod 6$. Its automorphism group is the cyclic rotation group $\mathbb{Z}/6\mathbb{Z}$ of order 6. On $M^1$, rotations act transitively (1 orbit), so there are only $2^1 = 2$ $\emptyset$-definable subsets of $M$ ($\emptyset$ and $M$). On $M^2$, every pair $(u, v)$ is uniquely classified up to rotation by the cyclic offset $(v - u) \bmod 6 \in \{0, 1, 2, 3, 4, 5\}$, giving $r = 6$ orbits and therefore $2^6 = 64$ $\emptyset$-definable binary relations on $\mathcal{M}$ (far fewer than the $2^{36}$ parametrically definable binary relations).

## Counterexample

On an **infinite** structure, invariance under $\mathrm{Aut}(\mathcal{M})$ is *not* sufficient for $\emptyset$-definability. Take the standard model of arithmetic $\mathcal{M} = (\mathbb{N}, 0, S, +, \cdot)$. Every element $n \in \mathbb{N}$ is named by a closed term $S^n(0)$, so $\mathrm{Aut}(\mathcal{M}) = \{\mathrm{id}\}$ is trivial and *every* subset $X \subseteq \mathbb{N}$ ($2^{\aleph_0}$ of them) is $\mathrm{Aut}(\mathcal{M})$-invariant. Yet the language is countable, so there are only $\aleph_0$ first-order formulas and therefore only $\aleph_0$ definable subsets of $\mathbb{N}$—uncountably many $\mathrm{Aut}(\mathcal{M})$-invariant subsets are undefinable.

### Common mistake

Students frequently prove a subset is not $\emptyset$-definable by showing a non-trivial automorphism moves it, then mistakenly conclude it is not definable *with parameters* either. In $(\mathbb{C}, +, \cdot)$, complex conjugation swaps $i$ and $-i$, proving $\{i\}$ is not $\emptyset$-definable (though $i \in \mathrm{acl}(\emptyset)$ via $x^2 + 1 = 0$), whereas $\{i\}$ is trivially definable over parameter $A = \{i\}$ by $x = i$.

## Related concepts

This lesson builds on Tarski satisfaction and truth and Quantifier elimination.
