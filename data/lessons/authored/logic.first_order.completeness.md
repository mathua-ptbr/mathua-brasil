# Godel completeness theorem

Soundness assures us that formal derivations never produce semantic falsehoods, yet it leaves open a deeper question: are our finite syntactic rules strong enough to prove *every* semantic consequence? Kurt Godel proved in 1929 that for first-order logic the answer is yes—syntactic derivability $\Gamma \vdash \varphi$ coincides exactly with semantic consequence $\Gamma \models \varphi$. Leon Henkin's 1949 proof constructs a model directly out of syntax by adding witness constants, turning consistent theories into canonical term models.

## Model Existence Theorem and maximal consistent extensions

By the refutation equivalence, completeness ($\Gamma \models \varphi \implies \Gamma \vdash \varphi$) is equivalent to the **Model Existence Theorem**: every syntactically consistent set of first-order sentences $\Gamma$ has a model $\mathcal{M} \models \Gamma$. To build $\mathcal{M}$, one extends $\Gamma$ to a **maximally consistent** set $\Delta \supseteq \Gamma$ (for every sentence $\sigma$, either $\sigma \in \Delta$ or $\neg\sigma \in \Delta$). In a countable language, enumerating all sentences $\sigma_0, \sigma_1, \dots$ and greedily adding $\sigma_n$ whenever consistent produces $\Delta$ (Lindenbaum's lemma); in uncountable languages, Zorn's lemma replaces the enumeration.

## Henkin witnesses and canonical term structures

A maximally consistent set alone does not guarantee that every existential sentence $\exists x\,\varphi(x) \in \Delta$ has a named witness in the language. Henkin's construction enlarges the signature $\mathcal{L}$ by adding a fresh constant symbol $c_\varphi$ for each formula $\varphi(x)$ with one free variable and adjoining the **Henkin axiom** $\exists x\,\varphi(x) \to \varphi(c_\varphi)$. Iterating this across $\omega$ stages yields a witness-rich language $\mathcal{L}^*$ and a maximally consistent **Henkin theory** $\Delta^* \supseteq \Gamma$. On the set $T$ of closed $\mathcal{L}^*$-terms, the relation $t_1 \sim t_2 \iff (t_1 = t_2) \in \Delta^*$ is an equivalence relation compatible with all function and relation symbols.

## Truth Lemma and exact equivalence of syntax and semantics

The quotient $M = T/{\sim}$ becomes an $\mathcal{L}^*$-structure $\mathcal{M}$ by setting $c^{\mathcal{M}} = [c]$, $f^{\mathcal{M}}([t_1], \dots, [t_n]) = [f(t_1, \dots, t_n)]$ and $([t_1], \dots, [t_n]) \in R^{\mathcal{M}} \iff R(t_1, \dots, t_n) \in \Delta^*$. Because $\Delta^*$ is maximal consistent and has Henkin witnesses, induction on formula complexity proves the **Truth Lemma**: $\mathcal{M} \models \sigma \iff \sigma \in \Delta^*$ for every $\mathcal{L}^*$-sentence $\sigma$. Restricting $\mathcal{M}$ back to the original signature $\mathcal{L}$ yields a model of $\Gamma$ of cardinality at most $|\mathcal{L}| + \aleph_0$.

## Definition

Let $\mathcal{L}$ be a first-order language and $\Delta$ a set of $\mathcal{L}$-sentences.
1. $\Delta$ is **maximally consistent** if $\Delta$ is consistent and for every $\mathcal{L}$-sentence $\sigma$, either $\sigma \in \Delta$ or $\neg\sigma \in \Delta$.
2. $\Delta$ has the **Henkin (witness) property** if for every formula $\varphi(x)$ with at most $x$ free, there exists a closed term (or constant) $c$ of $\mathcal{L}$ such that $(\exists x\,\varphi(x) \to \varphi(c)) \in \Delta$.
3. The **canonical term structure** $\mathcal{M}(\Delta)$ has domain $\{[t] : t \text{ is a closed } \mathcal{L}\text{-term}\}$ modulo $(t_1 = t_2) \in \Delta$.

## Theorem

**Godel Completeness Theorem.** Let $\Gamma$ be a set of sentences and $\varphi$ a sentence in a first-order language $\mathcal{L}$. Then $\Gamma \models \varphi$ if and only if $\Gamma \vdash \varphi$. Equivalently, $\Gamma$ is syntactically consistent if and only if $\Gamma$ has a model.

## Proof

Soundness gives the reverse direction. For completeness, assume $\Gamma \not\vdash \varphi$; then $\Gamma_0 = \Gamma \cup \{\neg\varphi\}$ is syntactically consistent. Define an ascending chain of languages $\mathcal{L}_0 = \mathcal{L} \subseteq \mathcal{L}_1 \subseteq \dots$ where $\mathcal{L}_{k+1}$ adds a fresh constant $c_\psi$ for each $\mathcal{L}_k$-formula $\psi(x)$ with one free variable, and set $\Gamma_{k+1} = \Gamma_k \cup \{\exists x\,\psi(x) \to \psi(c_\psi)\}$. Each Henkin axiom is conservative: if $\Gamma_k \cup \{\exists x\,\psi(x) \to \psi(c_\psi)\} \vdash \bot$, then because $c_\psi$ is fresh, universal generalization gives $\Gamma_k \vdash \forall y\,\neg(\exists x\,\psi(x) \to \psi(y))$, whence $\Gamma_k \vdash \exists x\,\psi(x)$ and $\Gamma_k \vdash \forall y\,\neg\psi(y)$, contradicting consistency of $\Gamma_k$. Thus $\Gamma_\omega = \bigcup_k \Gamma_k$ is consistent in $\mathcal{L}^* = \bigcup_k \mathcal{L}_k$. By Lindenbaum's lemma, extend $\Gamma_\omega$ to a maximally consistent $\mathcal{L}^*$-theory $\Delta^*$, which automatically retains the Henkin property. Form the quotient term structure $\mathcal{M} = \mathcal{M}(\Delta^*)$. By induction on complexity of $\mathcal{L}^*$-sentences: atomic cases hold by definition of $\mathcal{M}$; negation and conjunction hold by maximal consistency; for $\exists x\,\psi(x)$, if $\mathcal{M} \models \exists x\,\psi(x)$ then $\mathcal{M} \models \psi([t])$ for some closed term $t$, so $\psi(t) \in \Delta^*$ by IH and $\exists x\,\psi(x) \in \Delta^*$ by existential introduction; conversely if $\exists x\,\psi(x) \in \Delta^*$, the Henkin axiom gives $\psi(c_\psi) \in \Delta^*$, so $\mathcal{M} \models \psi([c_\psi])$ by IH and hence $\mathcal{M} \models \exists x\,\psi(x)$. Since $\Gamma \cup \{\neg\varphi\} \subseteq \Delta^*$, the reduct $\mathcal{M}|_{\mathcal{L}}$ models $\Gamma$ and falsifies $\varphi$, so $\Gamma \not\models \varphi$.

## Worked example

Consider a finite propositional fragment with $n = 4$ atomic propositions and a consistent premise set fixing $P_1 \land (P_2 \to P_3)$. A maximally consistent extension chooses a truth value for every atom consistently with the premises: $P_1$ is forced true (1 choice), $(P_2, P_3)$ has 3 valid rows out of 4 ($(0, 0), (0, 1), (1, 1)$) and $P_4$ is unconstrained (2 choices), giving $1 \cdot 3 \cdot 2 = 6$ maximally consistent extensions (and equivalently 6 distinct truth-assignment models). In a first-order Henkin quotient with $m = 5$ closed terms partitioned into $k = 3$ equivalence classes by equality sentences in $\Delta^*$, the resulting canonical domain $T/{\sim}$ has exact cardinality 3.

## Counterexample

Completeness fails for **second-order logic** under standard semantics (where second-order quantifiers range over all subsets of the domain). Second-order Peano arithmetic is categorical—its unique model up to isomorphism is $(\mathbb{N}, 0, S, +, \cdot)$—so every true arithmetic sentence is a semantic consequence of those finitely many axioms. By Godel's First Incompleteness Theorem, the set of true arithmetic sentences is not recursively enumerable, hence no sound, effectively checkable proof system can be complete for standard second-order logic.

### Common mistake

Many students confuse **semantic completeness** of first-order logic (every logical consequence is provable: $\Gamma \models \varphi \implies \Gamma \vdash \varphi$) with **syntactic completeness** of a theory $T$ (for every sentence $\sigma$, either $T \vdash \sigma$ or $T \vdash \neg\sigma$). Godel's Completeness Theorem applies to first-order logic as a deductive framework; Godel's Incompleteness Theorem says specific theories like Peano arithmetic are syntactically incomplete, meaning some sentences are true in some models of PA and false in others.

## Related concepts

This lesson builds on Soundness of proof systems and Proof by contradiction. It provides the foundation for Compactness theorem and Decidable and complete theories.
