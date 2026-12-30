# Perfect recall and Kuhn's equivalence theorem

Behavioral strategies specify independent randomizations at each information set, whereas mixed strategies randomize over complete pure plans. When a player has perfect recall, Kuhn's theorem says the two representations induce the same set of outcome distributions. Behavioral strategies are more convenient for sequential play because they do not require correlating actions across distant nodes.

## Pure strategies versus behavior strategies

A pure strategy assigns one action to each information set. If a player with perfect recall has $h$ information sets and $a$ available actions at each, there are $a^h$ pure strategies. For example $h=4$ information sets with 2 actions each give $2^4=16$ pure strategies. A behavioral strategy instead specifies a probability distribution over actions separately at each information set, such as choosing action $A$ with probability 70 percent at each node independently.

## Path probabilities under behavioral play

Under a behavioral strategy, the probability of a path through several decision nodes is the product of the local action probabilities. If action probabilities along a path are $p,q,r$ percent, the path probability is
$$\frac{p}{100}\cdot\frac{q}{100}\cdot\frac{r}{100}.$$
Multiplying by $N$ independent playthroughs gives the expected number following the path. For example with $p=40$, $q=50$, $r=60$ percent and 1000 playthroughs, the expected count is $1000\cdot0.4\cdot0.5\cdot0.6=120$. Multiplying local probabilities is valid because the randomizations occur at distinct information sets.

## Expected payoff of a behavior strategy

In a small decision tree a player first randomizes between an immediate terminal payoff $u_1$ and a continuation node, choosing the immediate branch with probability $p$ percent. At the continuation node the player chooses between $u_2$ and $u_3$ with probability $q$ percent on $u_2$. The expected payoff is
$$E=\frac{p}{100}u_1+\left(1-\frac{p}{100}\right)\left[\frac{q}{100}u_2+\left(1-\frac{q}{100}\right)u_3\right].$$
For example with $p=50$, $q=40$, $u_1=100$, $u_2=200$, $u_3=0$, the continuation value is $0.4(200)=80$ and total expectation is $0.5(100)+0.5(80)=90$. Behavioral randomization keeps the payoffs and probabilities linear in the local choices.

## Definition

Let $I_i$ be the collection of information sets of player $i$. A behavioral strategy for player $i$ is a map $b_i$ assigning to each $I\in I_i$ a probability distribution $b_i(\cdot\mid I)$ over the actions available at $I$. A player has perfect recall if at every information set the player remembers all past information and all past own actions. Kuhn's theorem states that in a finite extensive-form game with perfect recall, the set of mixed-strategy outcome distributions equals the set of behavioral-strategy outcome distributions for each player.

## Derivation

For a single player with perfect recall, each pure strategy selects one action at every information set. A mixed strategy assigns a probability $\mu(s)$ to each pure strategy $s$, and the induced probability of a sequence of actions at visited information sets is the sum of $\mu(s)$ over all pure strategies consistent with those actions. A behavioral strategy induces the same path probability by multiplying the conditional probabilities at each visited information set. Conversely, given a mixed strategy one can define behavioral probabilities at each information set as the conditional probability of the prescribed action given that the information set is reached, which is well defined because perfect recall makes the past actions leading there independent of future choices. Equality of all terminal path probabilities gives equivalence of expected payoffs for every continuation.

## Worked example

A player acts at two information sets, each with actions Left and Right. The player has $2^2=4$ pure strategies: LL, LR, RL and RR. Suppose the player uses behavioral probabilities $p=60$ percent on Left at the first node and $q=80$ percent on Left at the second. The path probability of Left then Left is $0.6\cdot0.8=0.48$, of Left then Right is $0.6\cdot0.2=0.12$, of Right then Left is $0.4\cdot0.8=0.32$ and of Right then Right is $0.4\cdot0.2=0.08$. These sum to 1 and are exactly the probabilities induced by the equivalent mixed strategy placing probability 0.48 on LL, 0.12 on LR, 0.32 on RL and 0.08 on RR.

## Counterexample

Kuhn's equivalence fails without perfect recall. Suppose a player first chooses between Left and Right, later forgets which action was chosen and at a merged information set chooses between Stop and Continue. Under a behavioral strategy the later action is independent of the earlier one, so the player cannot condition later play on the earlier choice. A mixed strategy over complete plans can correlate the two choices, for example playing Continue only after Left, producing an outcome distribution no behavioral strategy can match.

### Common mistake

Students sometimes multiply probabilities associated with actions that occur in mutually exclusive branches, or treat behavioral probabilities at different information sets as dependent. In behavioral play each information set has its own local distribution, and path probabilities multiply only along the sequence of visited nodes.

## Related concepts

This lesson builds on Extensive-form games and information sets and Mixed strategies and expected payoffs.
