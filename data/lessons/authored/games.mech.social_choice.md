# Social choice rules and Condorcet paradox

Social choice theory studies how individual preferences are aggregated into a collective decision. A social welfare function ranks alternatives for every profile of individual rankings, while a social choice function selects a single alternative. Majority voting is intuitive but can cycle: the Condorcet paradox shows that pairwise majority preference may be intransitive even when every voter is perfectly rational.

## Pairwise majority contests

With $m$ alternatives there are $\binom{m}{2}=m(m-1)/2$ unordered pairs to compare by majority rule. For example with $m=4$ alternatives there are 6 pairwise contests: each of the four alternatives is compared with the other three but each comparison is counted once. A Condorcet winner is an alternative that beats every other alternative in pairwise majority voting. A Condorcet cycle occurs when the pairwise majority relation has a directed cycle such as $A\succ B\succ C\succ A$.

## Borda count and positional scoring

In a Borda count election with $m$ candidates, each voter awards $m-1$ points for first place, $m-2$ for second and so on down to 0 for last. The candidate ranked at position $r$ from the top receives
$$m-r$$
points from that voter. For example with $m=5$ candidates the ranks receive 4,3,2,1,0 points, so the candidate ranked $r=2$ receives $5-2=3$ points. Summing over voters gives each candidate a Borda score and the highest score wins. Borda can select a different winner from plurality or pairwise majority.

## Condorcet margins from a preference profile

Suppose a three-alternative profile has $a$ percent ranking $A\succ B\succ C$, $b$ percent ranking $B\succ C\succ A$ and $c$ percent ranking $C\succ A\succ B$, with $a+b+c=100$. In a pairwise contest between $A$ and $B$, voters of the first and third types prefer $A$ to $B$, while voters of the second type prefer $B$ to $A$. Thus $A$'s majority margin over $B$ is
$$(a+c)-b.$$
For example with $a=40$, $b=35$ and $c=25$, $A$ beats $B$ by $40+25-35=30$ percentage points. This profile is a Condorcet cycle: $A$ beats $B$, $B$ beats $C$ and $C$ beats $A$.

## Definition

Let $N$ be a finite set of voters and $X$ a finite set of at least two alternatives. Each voter $i$ has a strict preference relation $\succ_i$ on $X$. A profile is a tuple $(\succ_i)_{i\in N}$. A social welfare function maps each profile to a weak or strict ordering of $X$; a social choice function maps each profile to a winning alternative. Majority rule declares $x\succ_M y$ if more voters rank $x$ above $y$ than rank $y$ above $x$. A Condorcet winner is an alternative defeating every other alternative under majority rule.

## Derivation

For any pair of alternatives the voters split into those preferring the first, those preferring the second and possibly indifferent voters if weak preferences are allowed. With strict preferences and no ties in the count, the majority winner is the one with more than half the votes. In the three-type cyclic profile, count $A$ versus $B$: types 1 and 3 put $A$ above $B$ and type 2 puts $B$ above $A$, so support for $A$ is $a+c$ and support for $B$ is $b$, giving margin $a+c-b$. Doing the same for $B$ versus $C$ gives $b+a-c$ and for $C$ versus $A$ gives $c+b-a$. When each of $a,b,c$ is less than 50 and sums to 100, these margins can all be positive, producing the cycle $A\succ_M B\succ_M C\succ_M A$.

## Worked example

Voters divide into three types with percentages 40, 35 and 25 as in the cyclic profile. For $A$ versus $B$, supporters of $A$ are types 1 and 3 with total 65 percent and supporters of $B$ are type 2 with 35 percent, so the margin is 30 points. For $B$ versus $C$, types 2 and 1 support $B$ with 75 percent against $C$ with 25 percent, margin 50 points. For $C$ versus $A$, types 3 and 2 support $C$ with 60 percent against $A$ with 40 percent, margin 20 points. Thus $A$ beats $B$ by 30, $B$ beats $C$ by 50 and $C$ beats $A$ by 20: a Condorcet cycle.

## Counterexample

Majority rule need not be transitive, as the cyclic profile demonstrates. Pairwise majority can produce $A\succ_M B$, $B\succ_M C$ and $C\succ_M A$ with no Condorcet winner. A different voting rule, such as plurality or Borda count, can still select a unique alternative on the same profile, showing that the aggregation rule matters and cannot be reduced to pairwise majority without loss of information.

### Common mistake

Students sometimes count a pairwise comparison as two ordered contests or forget that cyclic voters can support a candidate in one pairwise race and its opponent in another. Count each unordered pair once and tally support for each side across all voter types carefully.

## Related concepts

This lesson builds on Normal-form games and payoff matrices. It provides the foundation for Arrow's impossibility theorem.
