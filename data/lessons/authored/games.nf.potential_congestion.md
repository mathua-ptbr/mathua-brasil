# Potential games and congestion equilibria

Congestion games model crowds choosing shared resources where each user's cost depends on how many users share the resource. They admit an exact potential function whose change under a unilateral move equals the mover's change in cost. Because every improvement move increases the finite potential, congestion games always have pure Nash equilibria and better-response dynamics converge.

## Exact potential and unilateral deviations

In a congestion game with resource latency functions $c_r(k)$, Rosenthal's exact potential is
$$\Phi(s)=\sum_{r}\sum_{m=1}^{k_r(s)}c_r(m),$$
where $k_r(s)$ is the number of users of resource $r$ in profile $s$. A player currently on resource $r$ with $k$ users who moves to resource $r'$ with $j$ users changes cost by $c_{r'}(j+1)-c_r(k)$. For linear latency $c_r(m)=a_r m$ the change is $a_{r'}(j+1)-a_r k$, which equals the change in $\Phi$. For example with $a=4$, $k=3$ and $j=1$, moving changes cost by $4(2)-4(3)=-4$.

## Congestion equilibria and social cost

On a resource with latency $a m$ used by $k$ players, each player pays $ak$ and the total social cost is $k\cdot ak=ak^2$. With two resources the total latency cost is
$$\text{SC}=a k_1^2+b k_2^2.$$
For example if resource 1 has $k_1=2$ users with slope 3 and resource 2 has $k_2=4$ users with slope 1, total cost is $3(2^2)+1(4^2)=12+16=28$. A pure Nash equilibrium of the congestion game is a profile in which no player can lower its own cost by unilaterally changing resources.

## Rosenthal's potential value

For linear latencies $c_r(m)=a_r m$, Rosenthal's potential sums the integer latency increments:
$$\Phi(k_1,k_2)=a\sum_{m=1}^{k_1}m+b\sum_{m=1}^{k_2}m=\frac{a k_1(k_1+1)}2+\frac{b k_2(k_2+1)}2.$$
For $a=2$, $k_1=3$, $b=5$, $k_2=2$, the value is $2(3)(4)/2+5(2)(3)/2=12+15=27$. The potential is not the same as social cost; it accumulates marginal costs and is designed so that unilateral moves align with potential differences.

## Definition

A congestion game has a finite set of players $N$, a finite set of resources $R$ and nondecreasing latency functions $c_r\colon\{0,1,\dots,|N|\}\to\mathbb{R}$ for each $r\in R$. Strategy $s_i\subseteq R$ is a subset of resources chosen by player $i$, and the cost of player $i$ is
$$u_i^{\text{cost}}(s)=\sum_{r\in s_i}c_r(k_r(s)),\qquad k_r(s)=\#\{j\in N:r\in s_j\}.$$
A potential function $\Phi\colon\prod_i S_i\to\mathbb{R}$ is exact if for every unilateral move from $s$ to $s'$ changing only player $i$'s strategy, $\Phi(s')-\Phi(s)=u_i^{\text{cost}}(s')-u_i^{\text{cost}}(s)$.

## Derivation

Consider moving a player from resource $r$ with $k$ users to resource $r'$ with $j$ users. Let $s$ be before the move and $s'$ after. In $\Phi$, the sum on resource $r$ loses its $k$-th term $c_r(k)$ and the sum on $r'$ gains its $(j+1)$-th term $c_{r'}(j+1)$; all other resources are unchanged. Hence
$$\Phi(s')-\Phi(s)=c_{r'}(j+1)-c_r(k)=u_i^{\text{cost}}(s')-u_i^{\text{cost}}(s).$$
For linear latencies $c_r(m)=a_r m$ this gives the closed form $\Phi=\sum_r a_r k_r(k_r+1)/2$ and the move change $a_{r'}(j+1)-a_r k$.

## Worked example

Two resources have latencies $4m$ and $m$, meaning $a=4$ and $b=1$. Suppose resource 1 currently has $k_1=3$ users and resource 2 has $k_2=1$ user. A player on resource 1 pays $4(3)=12$ and considers moving to resource 2, where joining makes 2 users and the cost becomes $1(2)=2$, a change of $2-12=-10$. The total social cost before the move is $4(9)+1(1)=37$; the potential is $4(3)(4)/2+1(1)(2)/2=24+1=25$. After the move the social cost becomes $4(2^2)+1(2^2)=16+4=20$ and the potential becomes $4(2)(3)/2+1(2)(3)/2=12+3=15$, a potential decrease of 10 that matches the mover's cost decrease.

## Counterexample

Not every game has an exact potential. In a two-player matching-pennies game the payoff differences around the four possible unilateral moves form a cycle: moving right then down increases payoff while moving down then right decreases it, so no scalar function can reproduce all changes. Congestion games avoid this because each resource's contribution depends only on the number of users and marginal costs are symmetric across users.

### Common mistake

Students sometimes evaluate social cost by summing only the marginal cost of the last user instead of every user's latency, or treat the potential as equal to social cost. Social cost is $a k^2$ on one linear resource while the potential is $a k(k+1)/2$; they coincide only for $k=1$.

## Related concepts

This lesson builds on Pure-strategy Nash equilibrium.
