# Elementary embeddings and substructures

A plain substructure $\mathcal{A} \subseteq \mathcal{M}$ only agrees with its ambient structure $\mathcal{M}$ on quantifier-free formulas: an equation such as $\exists y\,(y^2 = 2)$ can fail in $\mathbb{Q}$ while holding in $\mathbb{R}$. An **elementary substructure** $\mathcal{A} \preceq \mathcal{M}$ demands far more—every first-order formula with parameters from $A$ must have the exact same truth value in $\mathcal{A}$ and in $\mathcal{M}$. Elementary embeddings generalize this inclusion to maps between structures, forming the morphisms of model theory and powering elementary chains and Tarski-Vaught constructions.

## Substructures versus elementary substructures

If $\mathcal{A} \subseteq \mathcal{M}$ is a substructure, every atomic formula—and therefore every quantifier-free formula—with parameters $\bar{a} \in A^n$ has identical truth in $\mathcal{A}$ and $\mathcal{M}$. Existential formulas transfer upward ($\mathcal{A} \models \exists y\,\varphi(\bar{a}, y) \implies \mathcal{M} \models \exists y\,\varphi(\bar{a}, y)$) and universal formulas transfer downward, but truth of arbitrary quantified formulas can change. A substructure $\mathcal{A} \subseteq \mathcal{M}$ is **elementary** ($\mathcal{A} \preceq \mathcal{M}$) when $\mathcal{A} \models \varphi(\bar{a}) \iff \mathcal{M} \models \varphi(\bar{a})$ holds for *all* $\mathcal{L}$-formulas $\varphi(\bar{x})$ and all $\bar{a} \in A^n$.

## Elementary embeddings and the elementary diagram

A map $j \colon M \to N$ is an **elementary embedding** ($j \colon \mathcal{M} \preceq \mathcal{N}$) if for every formula $\varphi(x_1, \dots, x_n)$ and every $\bar{a} \in M^n$, $\mathcal{M} \models \varphi(\bar{a}) \iff \mathcal{N} \models \varphi(j(\bar{a}))$. Testing on $x_1 = x_2$ forces $j$ to be injective, and testing on atomic formulas shows $j$ is an $\mathcal{L}$-embedding whose image $j(\mathcal{M})$ is an elementary substructure of $\mathcal{N}$. Equivalently, expanding $\mathcal{L}$ by constants $\{c_a : a \in M\}$ gives the **elementary diagram** $\mathrm{ElDiag}(\mathcal{M}) = \mathrm{Th}(\mathcal{M}_M)$; models of $\mathrm{ElDiag}(\mathcal{M})$ correspond precisely to elementary embeddings of $\mathcal{M}$.

## Tarski-Vaught test and unions of elementary chains

Checking every formula to verify $\mathcal{A} \preceq \mathcal{M}$ is impractical, so model theory relies on the **Tarski-Vaught test**: a nonempty subset $A \subseteq M$ is the universe of an elementary substructure iff for every formula $\varphi(\bar{x}, y)$ and every $\bar{a} \in A^n$, whenever $\mathcal{M} \models \exists y\,\varphi(\bar{a}, y)$, there exists a witness $b \in A$ with $\mathcal{M} \models \varphi(\bar{a}, b)$. Applying this test to an ascending chain $\mathcal{M}_0 \preceq \mathcal{M}_1 \preceq \dots$ proves **Tarski's Elementary Chain Theorem**: the union $\bigcup_\alpha \mathcal{M}_\alpha$ is an elementary extension of every $\mathcal{M}_\beta$ in the chain.

## Definition

Let $\mathcal{M}$ and $\mathcal{N}$ be $\mathcal{L}$-structures.
1. A function $j \colon M \to N$ is an **elementary embedding** ($j \colon \mathcal{M} \preceq \mathcal{N}$) iff for every $\mathcal{L}$-formula $\varphi(x_1, \dots, x_n)$ and every $(a_1, \dots, a_n) \in M^n$, $\mathcal{M} \models \varphi(a_1, \dots, a_n) \iff \mathcal{N} \models \varphi(j(a_1), \dots, j(a_n))$.
2. $\mathcal{A}$ is an **elementary substructure** of $\mathcal{M}$ ($\mathcal{A} \preceq \mathcal{M}$) iff $A \subseteq M$ and the inclusion map $\iota \colon A \hookrightarrow M$ is an elementary embedding.

## Theorem

**Tarski-Vaught Test.** Let $\mathcal{M}$ be an $\mathcal{L}$-structure and let $A \subseteq M$ be nonempty. Then $A$ is the domain of an elementary substructure $\mathcal{A} \preceq \mathcal{M}$ if and only if for every $\mathcal{L}$-formula $\varphi(\bar{x}, y)$ and every $\bar{a} \in A^n$,
$$\mathcal{M} \models \exists y\,\varphi(\bar{a}, y) \implies \exists b \in A\ \bigl(\mathcal{M} \models \varphi(\bar{a}, b)\bigr).$$

## Proof

Necessity is immediate: if $\mathcal{A} \preceq \mathcal{M}$ and $\mathcal{M} \models \exists y\,\varphi(\bar{a}, y)$, then $\mathcal{A} \models \exists y\,\varphi(\bar{a}, y)$, so some $b \in A$ satisfies $\mathcal{A} \models \varphi(\bar{a}, b)$ and hence $\mathcal{M} \models \varphi(\bar{a}, b)$. For sufficiency, first note $A$ is closed under constants and functions: for any $c \in \mathcal{C}$, $\mathcal{M} \models \exists y\,(y = c)$ forces a witness $b \in A$ with $b = c^{\mathcal{M}}$; for any $f \in \mathcal{F}$ and $\bar{a} \in A^k$, $\mathcal{M} \models \exists y\,(y = f(\bar{a}))$ forces $f^{\mathcal{M}}(\bar{a}) \in A$. Thus $A$ defines a substructure $\mathcal{A} \subseteq \mathcal{M}$. Now prove $\mathcal{A} \models \psi(\bar{a}) \iff \mathcal{M} \models \psi(\bar{a})$ by structural induction on $\psi$. Atomic formulas agree because $\mathcal{A} \subseteq \mathcal{M}$; negation and conjunction pass directly. For $\psi = \exists y\,\theta(\bar{x}, y)$, if $\mathcal{A} \models \exists y\,\theta(\bar{a}, y)$, pick $b \in A$ with $\mathcal{A} \models \theta(\bar{a}, b)$, giving $\mathcal{M} \models \theta(\bar{a}, b)$ by IH and hence $\mathcal{M} \models \exists y\,\theta(\bar{a}, y)$. Conversely, if $\mathcal{M} \models \exists y\,\theta(\bar{a}, y)$, the Tarski-Vaught hypothesis yields $b \in A$ with $\mathcal{M} \models \theta(\bar{a}, b)$, so $\mathcal{A} \models \theta(\bar{a}, b)$ by IH and therefore $\mathcal{A} \models \exists y\,\theta(\bar{a}, y)$.

## Worked example

Consider $(\mathbb{Q}, <) \subseteq (\mathbb{R}, <)$. Because DLO has quantifier elimination, every formula $\varphi(\bar{a}, y)$ in $\{<\}$ with $\bar{a} \in \mathbb{Q}^n$ defines a finite Boolean combination of open intervals and points with endpoints in $\mathbb{Q}$. Any nonempty open interval $(a_i, a_j)$ in $\mathbb{R}$ with rational endpoints contains a rational witness $b = (a_i + a_j)/2 \in \mathbb{Q}$. Thus the Tarski-Vaught test passes and $(\mathbb{Q}, <) \preceq (\mathbb{R}, <)$. For a finite relational check, consider the complete graph $K_n$ on $n$ vertices: the number of embeddings from $K_k$ into $K_n$ is the falling factorial $n(n-1)\cdots(n-k+1)$, while only when $k = n$ can an embedding be elementary (since $K_n \models \sigma_{=n}$).

## Counterexample

A substructure $\mathcal{A} \subseteq \mathcal{M}$ can satisfy $\mathcal{A} \cong \mathcal{M}$ (and thus $\mathcal{A} \equiv \mathcal{M}$) yet fail to be an *elementary* substructure. Let $\mathcal{M} = (\mathbb{N}, <)$ and let $\mathcal{A} = (\mathbb{N} \setminus \{0\}, <)$. The shift $n \mapsto n + 1$ is an isomorphism $\mathcal{M} \cong \mathcal{A}$, so $\mathcal{A} \equiv \mathcal{M}$. However, the formula $\varphi(x) \equiv \exists y\,(y < x)$ with parameter $a = 1 \in A$ holds in $\mathcal{M}$ (witnessed by $0 < 1$) while failing in $\mathcal{A}$ (where 1 is the minimum element). Hence $\mathcal{A} \not\preceq \mathcal{M}$.

### Common mistake

Learners frequently assume that $\mathcal{A} \subseteq \mathcal{M}$ and $\mathcal{A} \equiv \mathcal{M}$ together imply $\mathcal{A} \preceq \mathcal{M}$. Elementary equivalence checks only parameter-free sentences, whereas $\mathcal{A} \preceq \mathcal{M}$ requires agreement on all formulas with *parameters* from $A$, as the counterexample $(\mathbb{N} \setminus \{0\}, <) \subseteq (\mathbb{N}, <)$ proves.

## Related concepts

This lesson builds on Structures and interpretations and Elementary equivalence. It provides the foundation for Back-and-forth method.
