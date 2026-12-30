# Gödel second incompleteness theorem

The second incompleteness theorem sharpens the first: not only does a sufficiently strong consistent theory $T$ leave some sentence undecided, it cannot prove a formal statement expressing its own consistency. The result is stronger than the first theorem because the consistency statement $\mathrm{Con}(T)$ is a specific, syntactically definable sentence, and the proof shows that $T$ can carry out the reasoning "if I proved $\mathrm{Con}(T)$, then I would prove my Gödel sentence, which is impossible." The theorem requires that the provability predicate satisfy three derivability conditions due to Hilbert and Bernays, and it explains why any consistency proof of arithmetic must use methods not formalizable in arithmetic itself.

## The consistency statement and derivability conditions

For a recursively axiomatized theory $T$ extending $Q$ with a standard provability predicate $\mathrm{Prov}_T(y) \equiv \exists x\,\mathrm{Prf}_T(x, y)$, define the **consistency sentence**
$$\mathrm{Con}(T) \equiv \neg\mathrm{Prov}_T(\overline{\ulcorner 0 = 1\urcorner}),$$
where $\ulcorner 0 = 1\urcorner$ is the code of a fixed contradiction. Informally, $\mathrm{Con}(T)$ says that no $T$-proof of a falsehood exists. The **Hilbert-Bernays derivability conditions** state:
1. If $T \vdash \varphi$, then $T \vdash \mathrm{Prov}_T(\overline{\ulcorner\varphi\urcorner})$ (provable necessitation).
2. $T \vdash \mathrm{Prov}_T(\overline{\ulcorner\varphi\urcorner}) \to \mathrm{Prov}_T(\overline{\ulcorner \mathrm{Prov}_T(\overline{\ulcorner\varphi\urcorner})\urcorner})$ (positive introspection).
3. $T \vdash \mathrm{Prov}_T(\overline{\ulcorner\varphi\urcorner}) \land \mathrm{Prov}_T(\overline{\ulcorner(\varphi \to \psi)\urcorner}) \to \mathrm{Prov}_T(\overline{\ulcorner\psi\urcorner})$ (closure under modus ponens).
The first condition follows from $\Sigma_1$-completeness for proof codes. The second and third require that $T$ proves basic facts about concatenating proof codes, which holds for any standard representation using the $\beta$-function and primitive recursion. A theory that proves the second condition in the form $T \vdash \mathrm{Prov}_T(\varphi) \to \mathrm{Prov}_T(\mathrm{Prov}_T(\varphi))$ for all $\varphi$ is often called **$\Sigma_1$-sound** or said to satisfy the derivability conditions externally when the schema is restricted to $\Sigma_1$ sentences; for the theorem it suffices that the conditions hold for the specific formulas used in the argument.

The choice of provability predicate matters. If one uses a nonstandard formula with the same extension in $\mathbb{N}$ but different syntactic properties, the derivability conditions can fail and the consistency statement may become provable. Hilbert and Bernays conditions are therefore part of the theorem statement, not consequences of representing the same set.

## The formalized first incompleteness argument

Let $G$ be the Gödel sentence satisfying $T \vdash G \leftrightarrow \neg\mathrm{Prov}_T(\overline{\ulcorner G\urcorner})$. At the metatheorem level, if $T$ is consistent then $T \nvdash G$, and this argument can be formalized inside $T$ using the derivability conditions. Specifically, $T$ proves
$$\mathrm{Con}(T) \to G.$$
To see why, argue inside $T$: assume $\mathrm{Con}(T)$. If $\mathrm{Prov}_T(\overline{\ulcorner G\urcorner})$ held, then by the fixed-point equivalence we would obtain $\neg G$; but from $\mathrm{Prov}_T(\overline{\ulcorner G\urcorner})$ and the fact that $T$ proves $G \leftrightarrow \neg\mathrm{Prov}_T(\overline{\ulcorner G\urcorner})$, formalized via condition (3), $T$ could derive $\mathrm{Prov}_T(\overline{\ulcorner \neg G\urcorner})$ and hence $\mathrm{Prov}_T(\overline{\ulcorner 0 = 1\urcorner})$, contradicting $\mathrm{Con}(T)$. Therefore $T \vdash \mathrm{Con}(T) \to \neg\mathrm{Prov}_T(\overline{\ulcorner G\urcorner})$, and the equivalence defining $G$ yields $\mathrm{Con}(T) \to G$. Now suppose $T \vdash \mathrm{Con}(T)$. Then $T \vdash G$ follows by modus ponens, contradicting the first incompleteness theorem, which says $T \nvdash G$ under consistency. Hence $T \nvdash \mathrm{Con}(T)$.

The theorem is only a statement about $T$'s inability to prove its consistency; a stronger theory $T'$, such as PA plus the axiom $\mathrm{Con}(\mathrm{PA})$, can prove $\mathrm{Con}(\mathrm{PA})$ while being consistent, but then $T'$ cannot prove $\mathrm{Con}(T')$. The hierarchy of iterated consistency statements is genuine and is studied in ordinal analysis and provability logic.

## Iterated consistency and the limits of self-verification

The second incompleteness theorem does not say that consistency is unprovable in any theory, only that $T$ cannot prove $\mathrm{Con}(T)$ from its own axioms. If $T$ is consistent, then $T + \mathrm{Con}(T)$ is consistent by the meaning of $\mathrm{Con}(T)$, and it can prove $\mathrm{Con}(T)$ as an axiom; but by the theorem applied to $T' = T + \mathrm{Con}(T)$, $T'$ cannot prove $\mathrm{Con}(T')$. Iterating this construction through finite stages $T_0 = \mathrm{PA}$, $T_{n+1} = T_n + \mathrm{Con}(T_n)$ gives a strictly increasing sequence of consistent theories, and transfinite iteration along a recursive ordinal notation produces stronger theories still, with the proviso that the iteration itself must be expressible in a sufficiently effective metatheory. Gentzen's consistency proof for PA uses transfinite induction up to $\varepsilon_0$ in a weak metatheory, showing that consistency can be established from outside by a principle not formalizable in PA; the theorem marks exactly the boundary of internal verification. The same phenomenon appears for any recursively axiomatized theory extending $Q$ with a standard provability predicate, including ZFC and its extensions.

## Definition

Let $T$ be a recursively axiomatized consistent extension of $Q$ with a fixed primitive recursive proof predicate $\mathrm{Prf}_T(x, y)$ and provability formula $\mathrm{Prov}_T(y) \equiv \exists x\,\mathrm{Prf}_T(x, y)$. The **consistency sentence** of $T$ is $\mathrm{Con}(T) \equiv \neg\mathrm{Prov}_T(\overline{\ulcorner 0 = 1\urcorner})$. The **Hilbert-Bernays derivability conditions** for $T$ are the three schemas (D1)-(D3) stated above: provable necessitation $\varphi \mapsto \mathrm{Prov}_T(\ulcorner\varphi\urcorner)$, positive introspection $\mathrm{Prov}_T(\varphi) \to \mathrm{Prov}_T(\mathrm{Prov}_T(\varphi))$ and distribution over implication. A **formalized consistency proof** of $T$ would be a derivation in $T$ of $\mathrm{Con}(T)$.

## Theorem

**Gödel's second incompleteness theorem.** Let $T$ be a consistent recursively axiomatized theory extending Robinson arithmetic $Q$ whose provability predicate satisfies the Hilbert-Bernays derivability conditions (D1)-(D3). Then $T \nvdash \mathrm{Con}(T)$. More precisely, if $G$ is the Gödel sentence for $T$ constructed from $\neg\mathrm{Prov}_T$, then $T \vdash \mathrm{Con}(T) \to G$, and hence any sufficiently strong consistent $T$ cannot prove its own consistency.

## Proof

First verify that $T$ proves $\mathrm{Con}(T) \to G$ using the derivability conditions. Since $G$ is a fixed point, $T \vdash G \leftrightarrow \neg\mathrm{Prov}_T(\overline{\ulcorner G\urcorner})$, hence $T \vdash G \to (\mathrm{Prov}_T(\overline{\ulcorner G\urcorner}) \to 0 = 1)$ by propositional logic. Applying (D1) gives
$$T \vdash \mathrm{Prov}_T(\overline{\ulcorner G \to (\mathrm{Prov}_T(\overline{\ulcorner G\urcorner}) \to 0 = 1)\urcorner}).$$
By (D3), $T \vdash \mathrm{Prov}_T(\overline{\ulcorner G\urcorner}) \to \mathrm{Prov}_T(\overline{\ulcorner \mathrm{Prov}_T(\overline{\ulcorner G\urcorner}) \to 0 = 1\urcorner})$. By (D2), $T \vdash \mathrm{Prov}_T(\overline{\ulcorner G\urcorner}) \to \mathrm{Prov}_T(\overline{\ulcorner \mathrm{Prov}_T(\overline{\ulcorner G\urcorner})\urcorner})$. Applying (D3) once more to the implication $\mathrm{Prov}_T(\overline{\ulcorner G\urcorner}) \to 0 = 1$ gives
$$T \vdash \mathrm{Prov}_T(\overline{\ulcorner G\urcorner}) \to \mathrm{Prov}_T(\overline{\ulcorner 0 = 1\urcorner}).$$
Taking contrapositives gives $\mathrm{Con}(T) \to \neg\mathrm{Prov}_T(\overline{\ulcorner G\urcorner})$, and by the fixed-point equivalence this is equivalent over $T$ to $\mathrm{Con}(T) \to G$.

Now suppose for contradiction that $T \vdash \mathrm{Con}(T)$. By the implication just proved and modus ponens, $T \vdash G$. The first incompleteness theorem shows that a consistent recursively axiomatized extension $T$ of $Q$ does not prove its Gödel sentence $G$: if $T \vdash G$, then there is an actual proof code $p$ with $\mathrm{Prf}_T(p, \ulcorner G\urcorner)$ true, so $Q \vdash \mathrm{Prov}_T(\overline{\ulcorner G\urcorner})$, and the fixed-point equivalence yields $T \vdash \neg G$, contradicting consistency. Therefore $T \nvdash \mathrm{Con}(T)$.

## Worked example

Consider a finite toy proof system whose axiom set is an $n$-element list and whose proof predicate enumerates proofs of length at most $d$. If $n = 6$ and each line chooses one of 4 rules, a sequence of $d = 5$ lines has $4^5 = 1024$ possible rule sequences, and the proof predicate checks each of them. The consistency sentence for such a finite system says no valid sequence derives $0 = 1$; for a genuinely arithmetic theory, the consistency statement quantifies over all proof codes, not a bounded list. In the derivability conditions, checking condition (D3) for a concrete implication $\varphi \to \psi$ with proof codes $p$ and $q$ involves concatenating a proof of $\varphi$ (length $\ell_1$) and a proof of $\varphi \to \psi$ (length $\ell_2$) into a proof of $\psi$ of length $\ell_1 + \ell_2 + 1$. If a formal proof tree has $b = 3$ branches at each of $h = 4$ levels, it has $3^4 = 81$ leaf obligations; the second incompleteness theorem says that among these finitely many symbolic obligations no proof yields $\mathrm{Con}(T)$ within $T$ itself.

## Counterexample

The Hilbert-Bernays conditions are essential. Let $T$ be a consistent extension of $Q$ and let $\mathrm{Prov}_T$ be the standard provability predicate. Define a modified predicate $\mathrm{Prov}^*(y) \equiv \mathrm{Prov}_T(y) \lor \neg\mathrm{Con}(T)$, which has the same extension as a sentence-level truth claim under metatheoretic consistency assumptions in some settings and can make a consistency-like statement trivial. More concretely, if one chooses the formula $\mathrm{Prov}^*(y) \equiv (y = y)$ as a provability predicate, then $\mathrm{Con}^*(T) \equiv \neg\mathrm{Prov}^*(\overline{\ulcorner 0 = 1\urcorner})$ is simply $0 \neq 0$ or its negation and is refuted or proved depending on conventions, while $\mathrm{Prov}^*$ does not satisfy (D1)-(D3) for a consistent $T$ because it proves every sentence's "provability" including false ones. This shows that simply having a formula with the right extension in $\mathbb{N}$ is insufficient; the syntactic derivability conditions are what make the formalized incompleteness argument go through.

### Common mistake

Students often conclude that the second incompleteness theorem shows consistency cannot be proved by any means. The theorem states only that $T$ cannot prove $\mathrm{Con}(T)$ within $T$ itself using its own axioms. Gentzen's ordinal analysis proves the consistency of PA in a weaker metatheory using transfinite induction up to the ordinal $\varepsilon_0$, which is not formalizable in PA. Likewise, ZFC proves $\mathrm{Con}(\mathrm{PA})$, since ZFC's axioms are stronger and PA is interpretable in ZFC; the result prevents a theory from bootstrapping its own consistency, not every mathematical proof of consistency from outside.

## Related concepts

This lesson builds on Gödel's first incompleteness theorem and Peano axioms. It provides the foundation for provability logic, Löb's theorem and ordinal analysis of arithmetic theories.
