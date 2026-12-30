# Two-sided matching and Gale-Shapley deferred acceptance

Two-sided matching models allocate partners such as students to schools or men to women based on preferences on both sides. A matching is stable if no unmatched pair prefers each other to their assigned partners. The Gale-Shapley deferred acceptance algorithm always produces a stable matching for strict preferences and is strategy-proof for the proposing side.

## Counting matchings in one-to-one markets

In a one-to-one market with $n$ men and $m$ women and $m\ge n$, a matching that pairs every man with a distinct woman is an injection from the set of men to the set of women. The number of such matchings is the falling factorial
$$P(m,n)=m(m-1)\cdots(m-n+1)=\frac{m!}{(m-n)!}.$$
For example with $n=3$ men and $m=5$ women, the first man has 5 choices, the second has 4 and the third has 3, giving $5\cdot4\cdot3=60$ matchings. If $m=n$, the count reduces to $n!$ perfect matchings.

## Blocking pairs and stability

Given a matching that pairs all $n$ men with $n$ women, there are $n^2$ ordered man-woman pairs in total. Exactly $n$ of these pairs are matched couples, so $n^2-n=n(n-1)$ pairs are unmatched and therefore possible candidates for blocking. A pair $(m,w)$ blocks the matching if both prefer each other to their current partners. Stable matchings are those with no blocking pair. For example with $n=4$, there are $16-4=12$ unmatched man-woman pairs that must fail to block for the matching to be stable.

## Deferred acceptance proposal bounds

In Gale-Shapley deferred acceptance each man proposes to women in order of preference. Once a man is rejected he never proposes to the same woman again, so each man can make at most $n$ proposals in an $n\times n$ market. Across all $n$ men the total number of proposals is therefore at most
$$n\cdot n=n^2.$$
For example with $n=5$ there can be at most 25 proposals across the whole market. This finite-proposal property guarantees termination because each round either matches a new pair permanently or eliminates a previously unmatched proposal.

## Definition

A one-to-one two-sided matching market consists of two finite sets $M$ and $W$ with strict preference orders on the opposite side for each participant. A matching is an injection $\mu\colon M\to W\cup\{\varnothing\}$ such that each woman is matched to at most one man. A pair $(m,w)$ blocks $\mu$ if $w$ is acceptable to $m$, $m$ is acceptable to $w$ and each prefers the other to its current assignment. A matching is stable if it is individually rational and no blocking pair exists. A matching is perfect if $|M|=|W|$ and every participant is matched.

## Derivation

Counting injections: choose a distinct partner for man 1 in $m$ ways, for man 2 in $m-1$ ways, and so on until man $n$ has $m-n+1$ remaining choices. The product is $m!/(m-n)!$. For the unmatched pair count in a perfect matching, the total $n^2$ man-woman pairs split into $n$ matched pairs and $n^2-n$ unmatched pairs; an unmatched pair is the only kind that can block because matched pairs are already together. For deferred acceptance, at each proposal step a man proposes to a woman he has not approached before; if rejected he removes her from his list. Since there are at most $n^2$ distinct proposals and each step either terminates or removes a pair, the algorithm terminates in finite time and produces a stable matching because any blocking pair would have proposed before final assignment.

## Worked example

Two men $m_1,m_2$ and two women $w_1,w_2$ have preferences $m_1:w_1\succ w_2$, $m_2:w_2\succ w_1$, $w_1:m_1\succ m_2$ and $w_2:m_2\succ m_1$. In deferred acceptance $m_1$ proposes to $w_1$ and $m_2$ proposes to $w_2$; both women hold the proposals. No man is free, so the algorithm terminates with matching $(m_1,w_1)$ and $(m_2,w_2)$. This matching is stable: the only unmatched pairs are $(m_1,w_2)$ and $(m_2,w_1)$, and each man prefers his current partner, so neither pair blocks. The market has $2!=2$ possible perfect matchings and $2^2-2=2$ unmatched pairs.

## Counterexample

Instability can occur when preferences conflict with the realized matching. In the two-by-two example with preferences $m_1:w_1\succ w_2$, $m_2:w_2\succ w_1$, $w_1:m_1\succ m_2$ and $w_2:m_2\succ m_1$, the matching $(m_1,w_2)$ and $(m_2,w_1)$ has blocking pair $(m_1,w_1)$ because both prefer each other to their assigned partners. Therefore that crossed matching is not stable even though it is a valid perfect matching. Deferred acceptance starting from the men's side would propose to top choices and produce the stable aligned matching instead.

### Common mistake

Students sometimes test stability by checking only whether a matched participant wants to leave without checking that the desired partner also prefers them. A blocking pair requires both sides to prefer each other to their current partners.

## Related concepts

This lesson builds on Imputations and the core of a coalitional game and Stable matching. It provides the foundation for House allocation and top trading cycles.
