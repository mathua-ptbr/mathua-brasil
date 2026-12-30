# Arrow's impossibility theorem

Arrow's impossibility theorem states that no social welfare function can simultaneously satisfy unrestricted domain, non-dictatorship, Pareto efficiency and independence of irrelevant alternatives when there are at least three alternatives. The theorem reveals a fundamental tension between respecting individual preferences and producing a consistent collective ranking. Its axioms are the benchmark for evaluating social choice mechanisms.

## Independence of irrelevant alternatives

Independence of irrelevant alternatives (IIA) requires the social ranking of two alternatives $x$ and $y$ to depend only on how voters rank $x$ against $y$, not on their rankings of other alternatives. With $m$ alternatives, the number of ordered pairs of distinct alternatives is
$$m(m-1),$$
and with $m=5$ there are 20 ordered comparisons. Each pair's relative social ranking must be determined separately. This axiom blocks score-based rules such as Borda count because a third alternative can change the margin between two others.

## Rankings and positional restrictions

A strict ranking of $m$ alternatives is a permutation of the alternatives, so there are $m!$ strict rankings. If a designated alternative is fixed at rank $r$ counting from the top, the remaining $m-1$ alternatives can be arranged arbitrarily, giving
$$(m-1)!$$
rankings for that rank position. For example with $m=4$ alternatives there are $4!=24$ rankings in total, and for any fixed rank $r$ there are $3!=6$ rankings placing a chosen alternative there. This counting is useful for evaluating the size of preference profiles and the number of inputs to a social welfare function.

## Dictatorships and unrestricted domain

A dictatorial social welfare function always ranks alternatives according to one designated voter's ranking, regardless of the other voters. With $n$ voters and at least three alternatives, choosing one voter as dictator gives $n$ dictatorial social welfare functions, one for each possible dictator. Arrow's theorem says that if a social welfare function with at least three alternatives satisfies unrestricted domain, Pareto unanimity and IIA, then it must be one of these $n$ dictatorships. For example with $n=9$ voters there are 9 dictatorial social welfare functions.

## Definition

Let $X$ be a finite set of at least three alternatives and $N$ a finite set of voters. A social welfare function $F$ maps each profile of strict voter rankings to a social ranking of $X$. $F$ satisfies unrestricted domain if it is defined for every profile, Pareto efficiency if all voters ranking $x$ above $y$ implies society ranks $x$ above $y$, IIA if the social ranking of any pair $\{x,y\}$ depends only on voter rankings restricted to $\{x,y\}$ and dictatorship if there exists a voter $d$ such that $F$ always agrees with $d$'s ranking. Arrow's theorem states that no $F$ satisfies all four axioms when $|X|\ge3$ and $|N|\ge2$.

## Derivation

The standard proof proceeds in two lemmas. First, a pivotal voter exists for a pair of alternatives: varying voters one at a time from unanimously ranking $x$ above $y$ to unanimously ranking $y$ above $x$ must produce a social switch at some voter, and IIA lets this switch be identified with a decisive voter on that pair. Second, decisiveness on one pair extends to all pairs and all profiles using Pareto and IIA, showing that the pivotal voter is a dictator. Therefore the only social welfare functions satisfying unrestricted domain, Pareto and IIA are dictatorships, and there are exactly $n$ of them. Counting pairs and rankings is separate combinatorics: $m(m-1)$ ordered pairs and $m!$ strict rankings, with $(m-1)!$ rankings for each fixed position of a designated alternative.

## Worked example

An election has $m=4$ alternatives and $n=7$ voters. There are $4!=24$ possible strict rankings of the alternatives and $4(3)=12$ ordered pairs of distinct alternatives. Placing a fixed alternative at rank 2 leaves $3!=6$ rankings of the remaining alternatives. Arrow's theorem says that if the rule satisfies unrestricted domain, Pareto and IIA, society must follow one of the 7 voters as dictator. Thus among the 7 dictatorial rules there is no non-dictatorial rule maintaining all three axioms.

## Counterexample

Pairwise majority rule satisfies Pareto and unrestricted domain but violates transitivity, not IIA: the Condorcet cycle on three alternatives produces $A\succ B$, $B\succ C$ and $C\succ A$, so it is not a social welfare function producing a transitive ranking. Borda count produces a transitive ranking and satisfies Pareto but violates IIA because adding a third alternative can change the relative social ranking of the original two. These failures illustrate why Arrow's conditions cannot all coexist.

### Common mistake

Students sometimes claim Arrow's theorem says no social choice is possible at all, or forget that unrestricted domain and at least three alternatives are essential hypotheses. The theorem rules out non-dictatorial social welfare functions satisfying all axioms on unrestricted domains with three or more alternatives.

## Related concepts

This lesson builds on Social choice rules and Condorcet paradox. It provides the foundation for Strategy-proofness and Gibbard-Satterthwaite.
