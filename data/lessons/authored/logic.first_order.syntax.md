# Syntax of first-order logic

Informal mathematical proofs mix object names, operations, relations and quantifiers in English prose, which obscures the boundary between grammatical assertions and ill-formed strings. First-order syntax replaces prose with an inductively defined formal language $\mathcal{L}$ whose terms name domain elements and whose formulas express statements about them. Fixing this grammar with unique readability lets recursion on formula complexity define semantics, substitution and formal deduction without ambiguity.

## Signatures, terms and atomic formulas

A first-order signature $\sigma = (\mathcal{C}, \mathcal{F}, \mathcal{R}, \operatorname{ar})$ specifies sets of constant symbols $\mathcal{C}$, function symbols $\mathcal{F}$ and relation symbols $\mathcal{R}$ together with an arity map $\operatorname{ar} \colon \mathcal{F} \cup \mathcal{R} \to \mathbb{Z}_{\ge 1}$. Logical symbols consist of a countably infinite set of variables $\mathrm{Var} = \{v_0, v_1, \dots\}$, equality $=$, Boolean connectives $\neg, \land, \lor, \to, \leftrightarrow$, quantifiers $\forall, \exists$ and parentheses. Terms are built inductively from variables and constants by applying $n$-ary function symbols to $n$-tuples of terms; atomic formulas have the form $t_1 = t_2$ or $R(t_1, \dots, t_n)$ for an $n$-ary relation symbol $R \in \mathcal{R}$.

## Inductive formulas, parse trees and unique readability

Formulas of $\mathcal{L}(\sigma)$ are generated from atomic formulas by closure under negation, binary connectives and quantification $\forall x\,\varphi$ or $\exists x\,\varphi$. Because parentheses delimit every binary compound, every well-formed term or formula has a unique parse tree whose leaves are variables, constants or atomic formulas and whose internal nodes carry connectives or quantifiers. For a binary formula built from $m$ binary connectives and no unary operators, the parse tree is a full binary tree with $m + 1$ atomic leaves and $2m + 1$ total nodes.

## Free variables, bound occurrences and capture-avoiding substitution

An occurrence of a variable $x$ inside a formula $\varphi$ is **bound** if it lies within the scope of a quantifier $\forall x$ or $\exists x$, and **free** otherwise. The set $\mathrm{FV}(\varphi)$ of free variables is defined recursively: $\mathrm{FV}(\forall x\,\psi) = \mathrm{FV}(\psi) \setminus \{x\}$. A formula with $\mathrm{FV}(\varphi) = \emptyset$ is a **sentence**. A term $t$ is **free for $x$ in $\varphi$** when no free occurrence of $x$ in $\varphi$ lies inside the scope of a quantifier $\forall y$ or $\exists y$ for any variable $y \in \mathrm{Var}(t)$; this condition prevents variable capture during substitution $\varphi[t/x]$.

## Definition

Given a signature $\sigma = (\mathcal{C}, \mathcal{F}, \mathcal{R}, \operatorname{ar})$, the set $\mathrm{Term}(\sigma)$ is the smallest set of finite strings containing $\mathrm{Var} \cup \mathcal{C}$ such that if $f \in \mathcal{F}$ has arity $n \ge 1$ and $t_1, \dots, t_n \in \mathrm{Term}(\sigma)$, then $f(t_1, \dots, t_n) \in \mathrm{Term}(\sigma)$. The set $\mathrm{Form}(\sigma)$ is the smallest set containing all atomic formulas $t_1 = t_2$ and $R(t_1, \dots, t_n)$ (for $R \in \mathcal{R}$ of arity $n$) that is closed under $\neg\varphi$, $(\varphi \land \psi)$, $(\varphi \lor \psi)$, $(\varphi \to \psi)$, $\forall x\,\varphi$ and $\exists x\,\varphi$ for $x \in \mathrm{Var}$.

## Theorem

**Unique Readability for First-Order Formulas.** Every $\varphi \in \mathrm{Form}(\sigma)$ is either atomic, or has a unique main operator: either $\varphi = \neg\psi$ for a unique $\psi$, or $\varphi = Qx\,\psi$ for a unique quantifier $Q \in \{\forall, \exists\}$, variable $x$ and formula $\psi$, or $\varphi = (\psi_1 \circ \psi_2)$ for a unique binary connective $\circ$ and unique formulas $\psi_1, \psi_2$.

## Proof

Call a non-empty string balanced if it contains equal numbers of `(` and `)` and every proper prefix has strictly more `(` than `)` whenever the string starts with `(`. By structural induction on $\mathrm{Form}(\sigma)$, every formula starting with `(` has this strict-excess property on every proper prefix, while formulas starting with $\neg$, $\forall$, $\exists$ or an atomic symbol cannot begin with `(`. Suppose $(\psi_1 \circ \psi_2) = (\chi_1 \bullet \chi_2)$. Removing the leading `(` leaves $\psi_1 \circ \psi_2) = \chi_1 \bullet \chi_2)$. If $\psi_1$ were a proper prefix of $\chi_1$, then $\psi_1$ would have equal left and right parentheses, contradicting the strict-excess property of $\chi_1$ if $\chi_1$ starts with `(`, or contradicting unique prefix length for atomic/unary prefixes by the induction hypothesis. By symmetry $\psi_1 = \chi_1$, whence the next symbol gives $\circ = \bullet$ and the remaining suffix gives $\psi_2 = \chi_2$.

## Worked example

Consider the signature of ordered rings $\sigma = \{0, 1, +, \cdot, <\}$ and the formula
$$\varphi(x, y) \equiv \bigl((x < y) \to \exists z\,(x + z = y \land 0 < z)\bigr).$$
Its parse tree has root $\to$, left child atomic $x < y$ and right child $\exists z$ applied to a conjunction of two atoms $x + z = y$ and $0 < z$. There are 2 binary connectives ($\to$ and $\land$), 1 unary quantifier node ($\exists z$) and 3 atomic leaves, giving $2 + 1 + 3 = 6$ formula nodes. The variable $z$ is bound by $\exists z$, while $x$ and $y$ occur outside any quantifier scope, so $\mathrm{FV}(\varphi) = \{x, y\}$ and $|\mathrm{FV}(\varphi)| = 2$. Substituting $t = z + 1$ for $x$ would capture $z$ inside $\exists z$, so $z + 1$ is not free for $x$ in $\varphi$; renaming the bound variable $z$ to $w$ first yields a capture-free substitution.

## Counterexample

If outer parentheses are omitted from binary formulas, unique readability fails immediately. The string $P(x) \to Q(x) \to R(x)$ can be parsed either as $(P(x) \to Q(x)) \to R(x)$ or as $P(x) \to (Q(x) \to R(x))$, which are not logically equivalent: when $P(x)$ and $R(x)$ are false and $Q(x)$ is true, the first parse evaluates to false while the second evaluates to true. Likewise, substituting $y$ for $x$ in $\exists y\,(x \neq y)$ without checking freeness yields $\exists y\,(y \neq y)$, turning a formula satisfiable on any domain of size at least 2 into an unsatisfiable contradiction.

### Common mistake

A frequent mistake is treating a variable symbol as globally free or globally bound in a formula. In $P(x) \land \exists x\,Q(x)$, the first occurrence of $x$ is free while the second is bound, so $x \in \mathrm{FV}(P(x) \land \exists x\,Q(x))$ and only the free occurrence is replaced when forming $\varphi[t/x]$.

## Related concepts

This lesson builds on Nested quantifiers and their negations. It provides the foundation for Structures and interpretations.
