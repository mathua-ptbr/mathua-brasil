# Variable assignments

An open formula such as $x + y = z$ has no truth value in a structure $\mathcal{M}$ until values in the domain $M$ are assigned to its free variables. Variable assignments supply this link between syntactic variable symbols and semantic domain elements, and their single-point modifications make it possible to define universal and existential quantification inductively. Understanding how assignments evaluate terms and when two assignments agree on a formula is essential for Tarski's truth definition and the substitution lemma.

## Assignment maps and term denotation

Given an $\mathcal{L}$-structure $\mathcal{M}$ with domain $M$, a **variable assignment** is a function $s \colon \mathrm{Var} \to M$. Every assignment $s$ extends uniquely to a **term valuation** $\bar{s} \colon \mathrm{Term}(\sigma) \to M$ defined recursively by $\bar{s}(x) = s(x)$ for $x \in \mathrm{Var}$, $\bar{s}(c) = c^{\mathcal{M}}$ for $c \in \mathcal{C}$ and
$$\bar{s}\bigl(f(t_1, \dots, t_n)\bigr) = f^{\mathcal{M}}\bigl(\bar{s}(t_1), \dots, \bar{s}(t_n)\bigr).$$
When a term or formula uses only $k$ distinct free variables over a finite domain of size $d$, there are $d^k$ relevant restricted assignments to inspect.

## Single-variable updates and quantifier semantics

To interpret quantifiers over a variable $x$, we modify an assignment at a single coordinate. For $s \colon \mathrm{Var} \to M$, a variable $x \in \mathrm{Var}$ and an element $a \in M$, the **updated assignment** $s[x \mapsto a]$ maps $x$ to $a$ and agrees with $s$ on every $y \neq x$. Updating the same variable twice overwrites the first update: $(s[x \mapsto a])[x \mapsto b] = s[x \mapsto b]$. Updating distinct variables commutes: $(s[x \mapsto a])[y \mapsto b] = (s[y \mapsto b])[x \mapsto a]$ whenever $x \neq y$.

## Coincidence on free variables and term substitution

The value of a term $t$ under $s$ depends solely on the restriction of $s$ to $\mathrm{Var}(t)$. Consequently, substituting a term $u$ for a variable $x$ inside $t$ corresponds semantically to evaluating $t$ under the modified assignment $s[x \mapsto \bar{s}(u)]$. This semantic-syntactic bridge is the Term Substitution Lemma, which lifts directly to formulas whenever $u$ is free for $x$.

## Definition

Let $\mathcal{M}$ be an $\mathcal{L}(\sigma)$-structure with domain $M$. A **variable assignment** in $\mathcal{M}$ is any function $s \colon \mathrm{Var} \to M$. For $x \in \mathrm{Var}$ and $a \in M$, the **$x$-variant** $s[x \mapsto a] \colon \mathrm{Var} \to M$ is defined by
$$s[x \mapsto a](v) = \begin{cases} a & \text{if } v = x, \\ s(v) & \text{if } v \neq x. \end{cases}$$
The unique extension $\bar{s} \colon \mathrm{Term}(\sigma) \to M$ satisfying $\bar{s}(x) = s(x)$, $\bar{s}(c) = c^{\mathcal{M}}$ and $\bar{s}(f(t_1, \dots, t_n)) = f^{\mathcal{M}}(\bar{s}(t_1), \dots, \bar{s}(t_n))$ is the **term denotation** under $s$.

## Theorem

**Coincidence and Term Substitution Lemma.** Let $\mathcal{M}$ be an $\mathcal{L}$-structure, $s, s' \colon \mathrm{Var} \to M$ be variable assignments and $t, u \in \mathrm{Term}(\sigma)$.
1. If $s(v) = s'(v)$ for all $v \in \mathrm{Var}(t)$, then $\bar{s}(t) = \bar{s'}(t)$.
2. For every variable $x \in \mathrm{Var}$, letting $a = \bar{s}(u)$ gives $\bar{s}(t[u/x]) = \overline{s[x \mapsto a]}(t)$.

## Proof

Prove (1) and (2) by structural induction on $t$. For (2), if $t = c \in \mathcal{C}$, then $c[u/x] = c$ and both sides equal $c^{\mathcal{M}}$. If $t = y \in \mathrm{Var}$ with $y \neq x$, then $y[u/x] = y$ and $\bar{s}(y) = s(y) = s[x \mapsto a](y)$. If $t = x$, then $x[u/x] = u$ and $\bar{s}(u) = a = s[x \mapsto a](x)$. Now assume $t = f(t_1, \dots, t_n)$ and (2) holds for each $t_i$. Since substitution distributes over function symbols, $t[u/x] = f(t_1[u/x], \dots, t_n[u/x])$, so
$$\bar{s}(t[u/x]) = f^{\mathcal{M}}\bigl(\bar{s}(t_1[u/x]), \dots, \bar{s}(t_n[u/x])\bigr) = f^{\mathcal{M}}\bigl(\overline{s[x \mapsto a]}(t_1), \dots, \overline{s[x \mapsto a]}(t_n)\bigr) = \overline{s[x \mapsto a]}(t).$$
Part (1) follows by the same three-case induction, since $\mathrm{Var}(f(t_1, \dots, t_n)) = \bigcup_{i=1}^n \mathrm{Var}(t_i)$.

## Worked example

Work in the modular structure $\mathcal{M} = (\mathbb{Z}/7\mathbb{Z}, +, \cdot, 0, 1)$ with assignment $s(x) = 3$, $s(y) = 5$ and $s(z) = 2$. Consider the term $t = x \cdot (y + 1)$ and the substituted term $u = y + z$. Under $s$, $\bar{s}(u) = (5 + 2) \bmod 7 = 0$. Updating $s$ at $x$ gives $s' = s[x \mapsto 0]$, under which $\bar{s'}(t) = 0 \cdot (5 + 1) \equiv 0 \pmod{7}$. Directly forming $t[u/x] = (y + z) \cdot (y + 1)$ and evaluating under $s$ yields $(5 + 2)(5 + 1) = 42 \equiv 0 \pmod{7}$, verifying the Term Substitution Lemma. On this domain of size 7, a formula with 3 free variables has $7^3 = 343$ distinct restricted assignments, and updating one variable visits 7 variants.

## Counterexample

The commutativity identity $(s[x \mapsto a])[y \mapsto b] = (s[y \mapsto b])[x \mapsto a]$ fails when $x = y$ and $a \neq b$. For $M = \{0, 1, 2\}$ with $s(x) = 0$, we have $(s[x \mapsto 1])[x \mapsto 2](x) = 2$ whereas $(s[x \mapsto 2])[x \mapsto 1](x) = 1$. In nested quantifiers such as $\forall x\,\exists x\,(x = c)$, the inner update $s[x \mapsto a][x \mapsto b]$ completely shadows the outer $a$, which is why the outer quantifier $\forall x$ becomes vacuous.

### Common mistake

A common error is thinking a variable assignment is fixed by the structure $\mathcal{M}$ itself, like a constant symbol. Constants are part of the structure and never vary under quantification, whereas assignments are external evaluation environments that change at every quantifier step while $\mathcal{M}$ stays fixed.

## Related concepts

This lesson builds on Structures and interpretations. It provides the foundation for Tarski satisfaction and truth.
