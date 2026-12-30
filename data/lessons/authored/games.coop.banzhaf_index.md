# Weighted voting games and Banzhaf power index

Weighted voting games model a committee in which each player controls a number of votes and a proposal passes when the total weight meets a quota. Power is not proportional to weight because only pivotal votes matter. The Banzhaf index measures a player's power by counting coalitions in which that player's vote changes the outcome from failure to passage.

## Pivotal coalitions and raw Banzhaf counts

In a weighted voting game with weights $w_1,w_2,w_3$ and quota $q$, player 1 is pivotal for a coalition $S$ of the other players when
$$\sum_{j\in S}w_j<q\le\sum_{j\in S}w_j+w_1.$$
The raw Banzhaf count is the number of coalitions of other players satisfying this double inequality. For example with weights 4,2,2 and quota 5, the four coalitions of players 2 and 3 have weights 0,2,2,4; adding player 1 gives 4,6,6,8, and only the coalitions with sums 2, 2 and 4 cross quota 5. Player 1 has raw count 3.

## Total pivotal counts and normalization

The raw pivotal counts of all players sum to a total $T$. For weights 4,2,2 and quota 5, player 2 is pivotal only for the coalition consisting of player 1 alone or when adding player 2 to coalitions of others crosses quota: the four coalitions of players 1 and 3 have weights 0,4,2,6 and adding player 2 gives 2,6,4,8, so only the coalition of weight 4 crosses quota, giving raw count 1. By symmetry player 3 also has raw count 1, so $T=3+1+1=5$. The normalized Banzhaf index of player $i$ is its raw count divided by $T$.

## Banzhaf power percentages

Expressing the normalized index as a percentage gives
$$\text{BI}_i=\frac{100\cdot\text{raw}_i}{T}.$$
For the weights 4,2,2 with quota 5, player 1's raw count is 3 and total $T=5$, so player 1 has index 60 percent while players 2 and 3 each have 20 percent. The percentages sum to 100 percent by construction. If rounding is requested, round each percentage to the nearest whole percent and state that rounding convention explicitly.

## Definition

A weighted voting game is a simple game on player set $N$ with weights $w_i\ge0$ and quota $q>0$. A coalition $S$ wins if $w(S)=\sum_{i\in S}w_i\ge q$ and loses otherwise. Player $i$ is pivotal for coalition $S\subseteq N\setminus\{i\}$ if $w(S)<q\le w(S)+w_i$. The raw Banzhaf count is $\eta_i=\#\{S\subseteq N\setminus\{i\}:S\text{ is losing but }S\cup\{i\}\text{ is winning}\}$, the total is $\eta=\sum_{j\in N}\eta_j$ and the normalized Banzhaf index is $\beta_i=\eta_i/\eta$.

## Derivation

Fix a player $i$ and enumerate all $2^{n-1}$ coalitions of the other players. A coalition contributes to $\eta_i$ exactly when its weight is below $q$ and adding $w_i$ reaches or exceeds $q$. This is equivalent to checking whether player $i$'s swing changes the winning status of the coalition. The denominator $\eta$ normalizes the raw counts into shares summing to one because each raw count is nonnegative and the sum includes all players. In a three-player game the enumeration has only four coalitions per player, making raw counts easy to compute by hand.

## Worked example

Consider weights 5,3,2 and quota 6. For player 1, coalitions of players 2 and 3 have weights 0,3,2,5; adding 5 gives 5,8,7,10, so the coalitions with sums 3, 2 and 5 cross quota and player 1 has raw count 3. For player 2, coalitions of players 1 and 3 have weights 0,5,2,7; adding 3 gives 3,8,5,10, so only the coalition of weight 5 crosses quota and player 2 has raw count 1. For player 3, coalitions of players 1 and 2 have weights 0,5,3,8; adding 2 gives 2,7,5,10, so only the coalition of weight 5 crosses quota and player 3 has raw count 1. Total $T=5$, so player 1's index is $3/5=60$ percent and players 2 and 3 each have 20 percent.

## Counterexample

Weights can overstate power. In the game with weights 4,2,2 and quota 5, player 1 has weight 4 and the other two have weight 2 each. Player 1's Banzhaf index is 60 percent while its weight share is $4/8=50$ percent. Conversely a player with substantial weight can have zero raw count if its weight is never needed to cross quota, for example a small player in a game where one player alone already exceeds the quota.

### Common mistake

Students sometimes compute Banzhaf power by dividing a player's weight by total weight, or count a coalition where adding the player still fails to reach quota. Banzhaf power counts only pivotal swings where the coalition without the player loses and with the player wins.

## Related concepts

This lesson builds on Shapley value and marginal contributions.
