# Hedonic games and coalition structure stability

Hedonic coalition formation models players who care only about the membership of their own coalition. A coalition structure partitions the players into disjoint coalitions, and stability notions such as Nash equilibrium, individual stability and core stability describe when no player or group wants to reorganize. Hedonic games are useful for modeling teams, alliances and jurisdictions.

## Coalition payoffs and per-member values

Suppose a coalition of size $k$ generates total value $v(k)=ak+bk^2$ that is shared equally among its members. Each member receives
$$\frac{v(k)}{k}=a+bk.$$
For example with $a=12$, $b=3$ and $k=4$, total value is $12(4)+3(16)=96$ and each of the four members receives $96/4=24$, which also equals $12+3(4)=24$. The per-member payoff is the object each player compares when deciding whether to leave or join a coalition.

## Individual deviation incentives

In a simple congestion hedonic game a player in a coalition of size $k$ receives payoff $B-Ck$, where $B$ is a benefit and $C>0$ is a congestion cost. If the player leaves and forms a singleton coalition of size 1, the payoff becomes $B-C$. The gain from leaving is
$$(B-C)-(B-Ck)=C(k-1).$$
For example with $B=100$, $C=8$ and $k=6$, the current payoff is $100-48=52$, the singleton payoff is 92, and the gain from leaving is $8(5)=40>0$. In this additive-cost specification players always prefer smaller coalitions, so singletons are stable.

## Coalition structure counts

A coalition structure partitions $n$ players into disjoint coalitions. If all coalitions have the same size $k$, the number of coalitions in the partition is
$$\frac{n}{k}.$$
For example partitioning 12 players into coalitions of size 3 yields $12/3=4$ coalitions. The total number of unrestricted partitions is given by Bell numbers, but equal-size structures have this immediate divisibility count. Stability can be assessed coalition by coalition once the structure is specified.

## Definition

A hedonic coalition formation game consists of a finite player set $N$ and for each player $i$ a preference relation over coalitions containing $i$. A coalition structure is a partition $\pi$ of $N$ into disjoint nonempty coalitions. A coalition structure is Nash stable if no player prefers another coalition (including the empty coalition representing singletons) to its current coalition, and core stable if no group of players can profitably deviate to form a new coalition. In a transferable-utility hedonic model, each coalition $C$ generates value $v(C)$ shared among members according to a specified rule.

## Derivation

For equal per-member sharing of $v(k)=ak+bk^2$, total value divided by coalition size is $(ak+bk^2)/k=a+bk$. For the congestion payoff $u_i(k)=B-Ck$, a unilateral move to a singleton changes the coalition size faced by the deviating player from $k$ to 1, so the payoff difference is $(B-C)-(B-Ck)=C(k-1)$, positive whenever $k>1$ and $C>0$. A partition of $n$ players into $q$ disjoint coalitions each of size $k$ must satisfy $qk=n$, so $q=n/k$ and such a partition exists only when $k$ divides $n$.

## Worked example

Five players form coalitions according to total value $v(k)=10k+2k^2$ shared equally. In a structure with coalitions of sizes 3 and 2, members of the size-3 coalition each receive $10+2(3)=16$, while members of the size-2 coalition each receive $10+2(2)=14$. A member of the size-2 coalition would like to join the size-3 coalition if allowed because membership size raises payoff by 2 per added member; whether such a merger is feasible depends on whether the size-3 coalition accepts. If all five players formed one coalition of size 5, each would receive $10+2(5)=20$ and no member would improve by moving to a singleton of payoff 12.

## Counterexample

A structure can be blocked by a group deviation even when no single player wants to leave. Suppose two small coalitions each give their members payoff 10, while merging them into one coalition would give each member 12. No player can improve unilaterally if unilateral movement is restricted or if moving alone yields only 11, but the pair of coalitions can jointly deviate to the larger coalition and raise every member's payoff. Thus Nash stability does not imply core stability in hedonic games.

### Common mistake

Students sometimes divide a coalition's total value by the number of coalitions instead of the number of members, or compare a player's current payoff with the total value of another coalition rather than with its per-member share. Always convert coalition value to the payoff an individual member would actually receive.

## Related concepts

This lesson builds on Transferable-utility coalitional games.
