# House allocation and top trading cycles

Top trading cycles (TTC) allocates indivisible houses among agents who each own one house and have strict preferences over all houses. Each agent points to a favorite remaining house and each house points to its owner, producing a directed graph with at least one cycle. Cycles are executed simultaneously and removed, and the procedure repeats until every house is allocated. TTC is strategy-proof, Pareto efficient and core-selecting.

## Trading cycles and algorithm rounds

In each round of TTC every remaining agent points to the most preferred remaining house and every remaining house points to its owner. Because each node has out-degree one in a finite directed graph, at least one directed cycle exists. Every agent in a cycle receives the house it points to, and all agents and houses in cycles are removed. If a market starts with $n$ agents and the first cycle contains $k$ agents, then
$$n-k$$
agents remain for the next round. For example with $n=12$ agents and a first cycle of length 4, 8 agents remain.

## Counting house assignments

A house allocation problem with $m$ houses and $n$ agents where each agent must receive a distinct house has
$$P(m,n)=m(m-1)\cdots(m-n+1)$$
possible assignments. For example with $m=7$ houses and $n=3$ agents the count is $7\cdot6\cdot5=210$. When $m=n$ the number of bijections is $n!$. The TTC outcome is one particular assignment determined by preferences, but the total number of feasible assignments depends only on the sizes of the sets.

## Preference lists and ordered choices

If a participant in a house allocation market ranks $k$ distinct houses out of $m$ available houses, the number of possible ordered lists is
$$P(m,k)=\frac{m!}{(m-k)!}.$$
For example with $m=6$ houses and a list of $k=3$ distinct houses, there are $6\cdot5\cdot4=120$ possible ordered lists. TTC requires each agent to rank remaining houses, so preference-list size is part of the input representation. Strict preferences make the top choice unique at every node.

## Definition

A house allocation problem with existing owners consists of a set of agents $N$, a set of houses $H$ with $|N|=|H|$, an initial ownership assignment assigning one house to each agent and a strict preference order $\succ_i$ over $H$ for each agent $i$. Top trading cycles proceeds in rounds: each remaining agent points to its most preferred remaining house, each remaining house points to its owner, cycles execute by assigning each agent in a cycle the house it points to, and cycle members and their houses leave the market. The algorithm terminates when all agents have received a house.

## Derivation

At each round the directed graph on remaining agents and houses gives every node out-degree one, where an agent points to a house and a house points to its owner. A finite functional graph contains a directed cycle: start at any node and follow pointers; because the node set is finite some node repeats, and the repeated segment is a cycle. Every cycle alternates agents and houses, so executing it assigns distinct houses to the agents in the cycle and removes equal numbers of agents and houses. Thus if $n$ agents are present initially and the first cycle has length $k$, the next round has $n-k$ agents. Counting assignments and ordered lists uses the multiplication principle: the first position has $m$ choices, the second $m-1$ and so on for $k$ positions, giving $P(m,k)$.

## Worked example

Three agents 1,2,3 own houses $A,B,C$ respectively with preferences $1:B\succ A\succ C$, $2:C\succ B\succ A$ and $3:A\succ C\succ B$. Agent 1 points to $B$, which points to its owner 2; agent 2 points to $C$, which points to owner 3; agent 3 points to $A$, which points to owner 1. All three form one cycle $1\to B\to2\to C\to3\to A\to1$, so the cycle is executed immediately: agent 1 gets $B$, agent 2 gets $C$ and agent 3 gets $A$. After removing the cycle of length 3, $3-3=0$ agents remain. The market has $3!=6$ possible assignments and no later rounds.

## Counterexample

TTC is not the same as serial dictatorship and can fail to be Pareto efficient if agents are prevented from trading cycles. Suppose agents are assigned by a fixed order where the first agent picks its favorite house and later agents choose from remaining houses. That serial rule may leave a cycle of mutually beneficial swaps unexploited, whereas TTC executes all cycles simultaneously. Also TTC requires strict preferences; with indifference the top choice need not be unique and the cycle construction requires a tie-breaking rule.

### Common mistake

Students sometimes remove only one agent from a cycle or forget to update house ownership after cycles are removed. Every agent and house in every cycle is removed simultaneously, and the remaining houses keep their remaining owners for the next round.

## Related concepts

This lesson builds on Two-sided matching and Gale-Shapley deferred acceptance.
