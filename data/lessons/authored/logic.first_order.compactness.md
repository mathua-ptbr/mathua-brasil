# Compactness theorem

Infinite collections of axioms appear everywhere in mathematics, from defining torsion-free groups to constructing non-standard numbers infinitely larger than every integer. The Compactness Theorem reduces global satisfiability of an arbitrary set of first-order sentences to checking only its finite subsets. This bridge between the finite and the infinite follows immediately from the finiteness of formal proofs together with Godel's Completeness Theorem, and it imposes strict limits on what first-order logic can express.

## Finite satisfiability and the compactness principle

A set of first-order sentences $\Gamma$ is **finitely satisfiable** if every finite subset $\Gamma_0 \subseteq \Gamma$ has a model. The Compactness Theorem asserts that $\Gamma$ has a model if and only if $\Gamma$ is finitely satisfiable. Equivalently, in consequence form, $\Gamma \models \varphi$ holds if and only if there exists a finite subset $\Gamma_0 \subseteq \Gamma$ such that $\Gamma_0 \models \varphi$. On a finite premise pool of size $m$, testing all subsets of size at most $k$ examines $\sum_{j=0}^k \binom{m}{j}$ subsets.

## Constructing non-standard models and infinite models

Compactness immediately proves the **Upward Finiteness Principle**: if a first-order theory $T$ has arbitrarily large finite models (or an infinite model), then $T$ has an infinite model—and in fact models containing elements realizing arbitrary consistent infinite families of constraints. For instance, adjoining a new constant $c$ and the infinite axiom set $\{c > \underline{n} : n \in \mathbb{N}\}$ to the full first-order theory $\mathrm{Th}(\mathbb{N}, +, \cdot, <)$ is finitely satisfiable (interpret $c$ as $N + 1$ for any finite subset with max index $N$), yielding a **non-standard model of arithmetic** containing an infinite element $c^{\mathcal{M}}$ above every standard natural number.

## Expressive limitations of first-order logic

Because compactness forces arbitrarily large finite models to spill over into infinite models, several natural mathematical properties cannot be expressed by any single first-order sentence or even any set of first-order sentences. Neither **finiteness** of a domain, nor **graph connectivity** (existence of a finite path between two vertices), nor **Archimedean order**, nor **well-ordering** is first-order axiomatizable. Every such failure follows a uniform blueprint: add constants and an infinite set of axioms asserting the forbidden configuration, verify every finite subset holds in standard finite models and invoke compactness.

## Definition

Let $\mathcal{L}$ be a first-order language and $\Gamma$ a set of $\mathcal{L}$-sentences.
1. $\Gamma$ is **finitely satisfiable** iff for every finite subset $\Gamma_0 \subseteq \Gamma$, there exists an $\mathcal{L}$-structure $\mathcal{M}$ such that $\mathcal{M} \models \Gamma_0$.
2. A class $\mathcal{K}$ of $\mathcal{L}$-structures is **elementary** (axiomatizable) iff $\mathcal{K} = \mathrm{Mod}(T) = \{\mathcal{M} : \mathcal{M} \models T\}$ for some set of $\mathcal{L}$-sentences $T$; it is **finitely axiomatizable** if $T$ can be chosen finite.

## Theorem

**First-Order Compactness Theorem.** A set of first-order sentences $\Gamma$ has a model if and only if every finite subset $\Gamma_0 \subseteq \Gamma$ has a model.

## Proof

If $\mathcal{M} \models \Gamma$, then $\mathcal{M} \models \Gamma_0$ for every finite $\Gamma_0 \subseteq \Gamma$. Conversely, suppose every finite subset of $\Gamma$ has a model. If $\Gamma$ were syntactically inconsistent, there would exist a formal derivation $\Gamma \vdash \bot$. Because every formal proof is a finite sequence of formulas, only finitely many premises $\gamma_1, \dots, \gamma_k \in \Gamma$ appear in that derivation, so $\Gamma_0 = \{\gamma_1, \dots, \gamma_k\} \vdash \bot$. By the Soundness Theorem, $\Gamma_0 \models \bot$, contradicting the hypothesis that the finite subset $\Gamma_0$ has a model. Hence $\Gamma$ is syntactically consistent. By Godel's Completeness Theorem, $\Gamma$ has a model.

## Worked example

Show that the class of finite structures is not first-order axiomatizable, and evaluate the witness threshold for a finite subset of size-bound axioms. For each $n \ge 2$, let $\sigma_{\ge n}$ be the sentence
$$\exists x_1 \dots \exists x_n \bigwedge_{1 \le i < j \le n} (x_i \neq x_j),$$
which has $\binom{n}{2}$ pairwise distinctness conjuncts (for $n = 6$, $\binom{6}{2} = 15$ inequalities). Suppose for contradiction that a theory $T$ axiomatized all finite structures. Form $\Gamma = T \cup \{\sigma_{\ge n} : n \ge 2\}$. Any finite subset $\Gamma_0 \subseteq \Gamma$ involves only finitely many $\sigma_{\ge n}$, with largest index $N$; a finite domain of size $N$ models both $T$ and $\Gamma_0$. By Compactness, $\Gamma$ has a model $\mathcal{M}$, which satisfies every $\sigma_{\ge n}$ and is therefore infinite—contradicting $\mathcal{M} \models T$.

## Counterexample

Compactness fails in **infinitary logic** $\mathcal{L}_{\omega_1, \omega}$ (which permits countable disjunctions) and in **standard second-order logic**. In $\mathcal{L}_{\omega_1, \omega}$, take the set $\Gamma = \{c \neq \underline{n} : n \in \mathbb{N}\} \cup \{\bigvee_{n \in \mathbb{N}} (c = \underline{n})\}$ over the language of arithmetic. Every finite subset $\Gamma_0$ omits infinitely many equations $c \neq \underline{n}$, so interpreting $c$ as an omitted integer satisfies $\Gamma_0$; yet no structure can satisfy $\Gamma$ as a whole because the countable disjunction forces $c$ to equal some $\underline{n}$.

### Common mistake

A frequent mistake is concluding from compactness that if a sentence $\varphi$ holds in *some* finite model of size $n$ for every $n$, then $\varphi$ holds in *all* infinite models. Compactness only guarantees the existence of *at least one* infinite model satisfying $\varphi$ (for example, finite fields of prime order $p$ exist for arbitrarily large $p$, so the field axioms have an infinite model, yet $\exists x\,(x^2 = -1)$ fails in $\mathbb{R}$ despite holding in infinitely many finite fields $\mathbb{F}_p$ with $p \equiv 1 \pmod 4$).

## Related concepts

This lesson builds on Godel completeness theorem and The completeness axiom. It provides the foundation for Ultraproducts and Los theorem and Saturated models.
