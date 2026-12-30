# Supermodular convex cooperative games

Convex cooperative games satisfy increasing returns to cooperation: adding a player to a larger coalition contributes at least as much as adding the same player to a smaller coalition. Supermodularity implies that the core is nonempty and that the Shapley value lies in the core. Convex games therefore combine attractive stability properties with a computable allocation rule.

## Supermodularity and marginal contributions

A TU game is convex or supermodular if for all coalitions $S\subseteq T$ and players $i\notin T$,
$$v(S\cup\{i\})-v(S)\le v(T\cup\{i\})-v(T).$$
For the quadratic game $v(S)=a|S|+b|S|^2$ with $b\ge0$, adding a player to a coalition of size $k$ contributes
$$a+b\bigl((k+1)^2-k^2\bigr)=a+b(2k+1).$$
This increases with $k$, confirming convexity. For example with $a=5$, $b=3$ and $k=2$, the marginal contribution is $5+3(5)=20$; adding the same player to a coalition of size 3 would contribute $5+3(7)=26$.

## Shapley value of a convex quadratic game

In the $n$-player convex game $v(S)=a|S|+b|S|^2$ with $b\ge0$, the Shapley value of each player is
$$\phi_i=a+bn.$$
Because marginals increase with coalition size, the average of $a+b(2k+1)$ over $k=0,\dots,n-1$ is $a+bn$. For example with $a=8$, $b=2$ and $n=5$, each player receives $8+2(5)=18$. Summing over players gives $n(a+bn)=an+bn^2=v(N)$, consistent with efficiency. The Shapley value lies in the core of a convex game.

## Coalition surplus in the core

Under the Shapley allocation $x_i=a+bn$, a coalition $S$ of size $k$ receives $k(a+bn)$, while its own value is $a k+b k^2$. The surplus is
$$x(S)-v(S)=k(a+bn)-(ak+bk^2)=bk(n-k)\ge0.$$
For example with $b=3$, $n=7$ and $k=4$, the surplus is $3(4)(3)=36$. Nonnegative surplus for every coalition means the Shapley value lies in the core, which is a general property of convex games. Equality occurs only for the empty coalition, for the grand coalition or when $b=0$.

## Definition

A TU game $v$ is convex (supermodular) if for all $S,T\subseteq N$,
$$v(S\cup T)+v(S\cap T)\ge v(S)+v(T),$$
equivalently $v(S\cup\{i\})-v(S)\ge v(T\cup\{i\})-v(T)$ whenever $S\subseteq T$ and $i\notin T$ up to the appropriate subset. For convex games the marginal contribution of a player is nondecreasing as the coalition grows. A standard parametric example is $v(S)=a|S|+b|S|^2$ with $b\ge0$.

## Derivation

For $v(S)=a|S|+b|S|^2$, take $|S|=k$ and a player $i\notin S$. Then $|S\cup\{i\}|=k+1$, so
$$v(S\cup\{i\})-v(S)=a+b\bigl((k+1)^2-k^2\bigr)=a+b(2k+1).$$
If $S\subseteq T$ then $|S|\le|T|$, and with $b\ge0$ the expression $a+b(2|S|+1)\le a+b(2|T|+1)$ confirms supermodularity. In a random permutation the number of predecessors of player $i$ is uniformly distributed over $0,\dots,n-1$; the average of $2k+1$ over those values is $n$, so the Shapley value equals $a+bn$. For a coalition of size $k$ the difference between its Shapley receipts and its standalone value is $k(a+bn)-(ak+bk^2)=bk(n-k)$, which is nonnegative for $0\le k\le n$.

## Worked example

Consider the five-player game $v(S)=4|S|+3|S|^2$. The marginal contribution of a player joining a coalition of size 2 is $4+3(5)=19$, while joining a coalition of size 4 contributes $4+3(9)=31$, illustrating increasing returns. The Shapley value of each player is $4+3(5)=19$, and output $5(19)=95$ equals $v(N)=4(5)+3(25)=20+75=95$. A three-player coalition receives 57 under the Shapley allocation while its standalone value is $4(3)+3(9)=39$, leaving surplus $18=3(3)(5-3)$.

## Counterexample

A game with decreasing marginal contributions is not convex. Take a three-player cost-sharing game where $v(\{i\})=0$, each pair has value 10 and the grand coalition has value 15. Adding a player to a pair of size 2 contributes $15-10=5$, while adding a player to a singleton contributes $10-0=10$, so marginal contributions decrease and supermodularity fails. In such a non-convex game the Shapley value need not lie in the core if the core is even nonempty.

### Common mistake

Students sometimes check only $b\ge0$ without verifying the marginal inequality, or confuse the surplus formula $bk(n-k)$ with a coalition's total payoff. Keep standalone value and Shapley receipts separate when checking core constraints.

## Related concepts

This lesson builds on Shapley value and marginal contributions and Imputations and the core of a coalitional game.
