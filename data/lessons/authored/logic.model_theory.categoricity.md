# Categoricity in cardinalities

By the Lowenheim-Skolem theorem, no first-order theory with an infinite model can have a unique model up to isomorphism across all cardinalities. The sharpest structural uniqueness first-order logic can achieve is **$\kappa$-categoricity**: having a unique model of cardinality $\kappa$ up to isomorphism. Categoricity tightly governs completeness (via the Los-Vaught test) and exhibits one of the deepest miracles of modern model theory—Morley's Categoricity Theorem, which shows that categoricity in a single uncountable cardinal forces categoricity in *every* uncountable cardinal.

## kappa-categoricity and the Los-Vaught completeness test

A theory $T$ is **$\kappa$-categorical** (for a cardinal $\kappa$) if all models of $T$ of cardinality $\kappa$ are isomorphic to one another. The **Los-Vaught test** turns categoricity into a completeness criterion: if $T$ is a theory in a countable language with no finite models and $T$ is $\kappa$-categorical for some infinite cardinal $\kappa$, then $T$ is **complete**. Intuitively, if some sentence $\sigma$ were independent of $T$, both $T \cup \{\sigma\}$ and $T \cup \{\neg\sigma\}$ would have infinite models, hence models of size $\kappa$ by Lowenheim-Skolem, contradicting $\kappa$-categoricity.

## Countable categoricity and Ryll-Nardzewski's theorem

A theory $T$ in a countable language is **$\aleph_0$-categorical** (countably categorical) when all its countable models are isomorphic. Examples include DLO (by Cantor's back-and-forth theorem), the theory of an infinite set with equality only, and the theory of infinite vector spaces over a finite field $\mathbb{F}_q$. The **Ryll-Nardzewski theorem** characterizes $\aleph_0$-categoricity completely: a complete theory $T$ with infinite models is $\aleph_0$-categorical iff for every $n \ge 1$, the number of $n$-types $|S_n(T)|$ is finite (equivalently, there are only finitely many inequivalent formulas in $n$ free variables modulo $T$).

## Uncountable categoricity and Morley's theorem

Uncountable categoricity behaves very differently from $\aleph_0$-categoricity. The theory $\mathrm{ACF}_0$ of algebraically closed fields of characteristic 0 is *not* $\aleph_0$-categorical (its countable models are classified by transcendence degree $0, 1, 2, \dots, \aleph_0$, giving $\aleph_0$ non-isomorphic countable models), yet it is **$\kappa$-categorical for every uncountable $\kappa$** because any uncountable model has transcendence degree $\kappa$. Michael Morley proved in 1965 that this dichotomy is universal: for any countable complete theory $T$, if $T$ is $\kappa$-categorical for *some* uncountable cardinal $\kappa$, then $T$ is $\lambda$-categorical for *every* uncountable cardinal $\lambda$.

## Definition

Let $T$ be a first-order theory in a language $\mathcal{L}$ and let $\kappa$ be a cardinal.
1. $T$ is **$\kappa$-categorical** iff $T$ has a model of cardinality $\kappa$ and whenever $\mathcal{M}, \mathcal{N} \models T$ satisfy $|M| = |N| = \kappa$, we have $\mathcal{M} \cong \mathcal{N}$.
2. The **spectrum function** $I(T, \kappa)$ is the number of isomorphism types of models of $T$ of cardinality $\kappa$; thus $T$ is $\kappa$-categorical iff $I(T, \kappa) = 1$.

## Theorem

**Los-Vaught Test.** Let $\mathcal{L}$ be a first-order language and $T$ a satisfiable $\mathcal{L}$-theory with no finite models. If $T$ is $\kappa$-categorical for some infinite cardinal $\kappa \ge |\mathcal{L}|$, then $T$ is complete.

## Proof

Suppose for contradiction that $T$ is not complete. Then there exists an $\mathcal{L}$-sentence $\sigma$ such that neither $T \models \sigma$ nor $T \models \neg\sigma$. Hence both $T_1 = T \cup \{\sigma\}$ and $T_2 = T \cup \{\neg\sigma\}$ are satisfiable; pick models $\mathcal{M}_1 \models T_1$ and $\mathcal{M}_2 \models T_2$. Because $T$ has no finite models, both $\mathcal{M}_1$ and $\mathcal{M}_2$ are infinite. Applying either the Downward or Upward Lowenheim-Skolem theorem (using $\kappa \ge |\mathcal{L}| + \aleph_0$) to each structure yields $\mathcal{N}_1 \equiv \mathcal{M}_1$ and $\mathcal{N}_2 \equiv \mathcal{M}_2$ with $|N_1| = |N_2| = \kappa$. Since $\mathcal{N}_1, \mathcal{N}_2 \models T$ both have cardinality $\kappa$, $\kappa$-categoricity gives $\mathcal{N}_1 \cong \mathcal{N}_2$, hence $\mathcal{N}_1 \equiv \mathcal{N}_2$. Yet $\mathcal{N}_1 \models \sigma$ while $\mathcal{N}_2 \models \neg\sigma$, a contradiction. Therefore $T$ is complete.

## Worked example

Analyze the four categoricity patterns of countable complete theories and compute finite $n$-type counts under Ryll-Nardzewski.
1. **Infinite pure set** ($\mathcal{L} = \emptyset$): categorical in $\aleph_0$ and all uncountable $\kappa$. Two $n$-tuples have the same type iff they share the same equality partition, so $|S_n(T)| = B_n$, the $n$-th Bell number (for $n = 3$, $B_3 = 5$: all equal, three 2+1 splits and all distinct).
2. **DLO** ($\mathcal{L} = \{<\}$): $\aleph_0$-categorical ($I(\mathrm{DLO}, \aleph_0) = 1$) but not $\aleph_1$-categorical ($I(\mathrm{DLO}, 2^{\aleph_0}) = 2^{2^{\aleph_0}}$). On $n$ variables, a complete $n$-type specifies an ordered partition (weak ordering), giving $F_n$ ordered Bell numbers ($F_2 = 3$: $x_1 < x_2$, $x_1 = x_2$, $x_2 < x_1$; $F_3 = 13$).
3. **$\mathrm{ACF}_0$**: not $\aleph_0$-categorical ($I(\mathrm{ACF}_0, \aleph_0) = \aleph_0$), but $\kappa$-categorical for every uncountable $\kappa$.
4. **$\mathrm{Th}(\mathbb{Z}, S)$** with successor only: not $\aleph_0$-categorical (counted by number of $\mathbb{Z}$-chains: $1, 2, \dots, \aleph_0$), yet $\kappa$-categorical for every uncountable $\kappa$ (every model of size $\kappa > \aleph_0$ is a union of $\kappa$ disjoint $\mathbb{Z}$-chains).

## Counterexample

The **"no finite models"** hypothesis in the Los-Vaught test is indispensable. Let $T$ be the theory of an equivalence relation in which every class has size 2, or even simpler, the empty theory $T = \emptyset$ in the empty language $\mathcal{L} = \emptyset$ with equality only. Every two models of $T$ of cardinality $\aleph_0$ are isomorphic (any bijection is an isomorphism), so $T$ is $\aleph_0$-categorical (and $\kappa$-categorical for every $\kappa$). Yet $T$ is *not* complete, because it has finite models of size 1, 2, 3 and so on—so $\exists x\,\exists y\,(x \neq y)$ is independent of $T$.

### Common mistake

Students often guess that $\aleph_0$-categoricity implies uncountable categoricity (or vice versa). In fact all four combinations occur: pure sets (both), DLO ($\aleph_0$ only), $\mathrm{ACF}_0$ (uncountable only) and $\mathrm{Th}(\mathbb{Z}, +, <)$ (neither).

## Related concepts

This lesson builds on Elementary equivalence and Countable and uncountable sets.
