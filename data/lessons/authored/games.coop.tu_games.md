# Transferable-utility coalitional games

A transferable-utility (TU) coalitional game assigns a real value to every coalition of players under the assumption that utility can be freely divided and transferred within a coalition. Unlike noncooperative games, the focus is on what groups can achieve together and how the surplus might be shared. The characteristic function and its values on coalitions determine core stability, the Shapley value and other cooperative solution concepts.

## Characteristic function values

A TU game is specified by its characteristic function $v\colon2^N\to\mathbb{R}$ with $v(\varnothing)=0$, where $v(S)$ is the total payoff coalition $S$ can guarantee its members. For a game with
$$v(S)=a|S|+b\binom{|S|}{2},$$
a coalition of $k$ players has $k$ members and $k(k-1)/2$ unordered pairs, so its value is $ak+bk(k-1)/2$. For example with $a=20$, $b=6$ and $k=4$, the value is $20(4)+6(6)=80+36=116$. The function encodes both individual contributions and synergies inside coalitions.

## Cost games and coalition cost savings

In a TU cost game a coalition $S$ incurs cost $c(S)=F+m|S|$, where $F$ is a fixed cost and $m$ is a constant marginal cost per member. If $k$ players act separately each pays $F+m$, for total $k(F+m)$, while a single coalition pays $F+mk$. The saving from cooperation is
$$k(F+m)-(F+mk)=(k-1)F.$$
For example with $F=100$, $m=15$ and $k=5$, separate costs total $5(115)=575$ while the coalition costs $100+75=175$, a saving of $400=(5-1)100$.

## Coalitions and the power set

An $n$-player game has $2^n$ subsets in its power set, including the empty set, and $2^n-1$ nonempty coalitions. If $k$ players are distinguished and must all be included, the remaining $n-k$ players each independently enter or leave, giving
$$2^{n-k}$$
coalitions containing all distinguished players. For example with $n=7$ players and $k=3$ distinguished players, there are $2^{7-3}=16$ coalitions containing all three. Coalition formation is therefore combinatorial before any stability condition is imposed.

## Definition

Let $N=\{1,\dots,n\}$ be a finite set of players. A transferable-utility coalitional game is a function $v\colon2^N\to\mathbb{R}$ with $v(\varnothing)=0$, where $v(S)$ is the total payoff available to coalition $S$ when its members cooperate. Imputations, the core, the Shapley value and the nucleolus are solution concepts defined from $v$. Transferable utility means that within $S$ the total $v(S)$ can be divided among members in arbitrary proportions.

## Derivation

The power set of $N$ contains $\sum_{j=0}^n\binom{n}{j}=2^n$ subsets by the binomial theorem. Removing the empty set leaves $2^n-1$ nonempty coalitions. If $K\subseteq N$ has size $k$ and every coalition counted must contain $K$, choose any subset of the remaining $n-k$ players; there are $2^{n-k}$ such subsets, and adding $K$ gives a distinct coalition containing all of $K$. For additive-plus-pairwise values, a coalition of size $k$ has $k$ singletons and $\binom{k}{2}=k(k-1)/2$ pairs, so summing the coefficients yields the stated evaluation formula.

## Worked example

A three-player TU game has $a=10$ and $b=4$, so $v(S)=10|S|+4\binom{|S|}{2}$. Then $v(\{1\})=10$, $v(\{1,2\})=20+4=24$, and $v(\{1,2,3\})=30+4(3)=42$. The game has $2^3=8$ subsets and 7 nonempty coalitions. If players 1 and 2 are distinguished, the coalitions containing both are $\{1,2\}$ and $\{1,2,3\}$, which is $2^{3-2}=2$ coalitions.

## Counterexample

Not every function on subsets is a transferable-utility game with the intended interpretation. A function with $v(\varnothing)>0$ does not assign zero to the empty coalition and is excluded by the definition. Also adding a player can reduce a coalition's value in a non-monotonic game, for example if $v(\{1,2\})=10$ but $v(\{1,2,3\})=4$; such negative synergy is allowed in general TU games but must be accounted for when checking core or Shapley properties.

### Common mistake

Students often count unordered pairs incorrectly as $\binom{k}{2}=k^2$ or forget to exclude the empty coalition when counting coalitions. Use $k(k-1)/2$ for unordered pairs and remember that coalition counts usually start from $2^n$ including empty or $2^n-1$ excluding it.

## Related concepts

This lesson builds on Normal-form games and payoff matrices and Power sets and counting subsets. It provides the foundation for Imputations and the core of a coalitional game, Shapley value and marginal contributions, Hedonic games and coalition structure stability and Vickrey-Clarke-Groves mechanisms.
