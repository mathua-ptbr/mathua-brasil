# Backward induction in perfect-information games

Backward induction solves finite perfect-information games by starting at the last decision nodes and replacing each with the payoff of the mover's best continuation. Repeating this rollback toward the root yields a subgame-perfect equilibrium and a unique equilibrium payoff in generic games. The method captures sequential rationality because every decision is optimal given the continuation play that actually follows.

## Backward induction at terminal decision nodes

At a final decision node the mover has no future choices to anticipate and simply selects the largest available continuation payoff. If the two terminal payoffs at the node are $u$ and $v$, backward induction replaces the node with $\max(u,v)$. For example if the final mover can end with 30 or 47, the node value is 47. This replacement step is the base case of the rollback algorithm.

## Rollback across stages

Rolling back a two-stage game requires evaluating each subgame from the bottom up. Suppose player 1 can stop for payoff $u_1$ or move to a node where player 2 chooses between payoffs $u_2$ and $u_3$ for player 1 while player 2 minimizes player 1's payoff. Player 2 chooses $\min(u_2,u_3)$ at that node, and player 1 then chooses
$$\max\bigl(u_1,\min(u_2,u_3)\bigr).$$
For $u_1=5$, $u_2=8$, $u_3=3$ the continuation value is 3 and player 1 chooses 5. The order of operations matters: evaluate the later node first.

## Take-away games and winning positions

Backward induction also solves combinatorial games. In a take-away game where players alternately remove 1 or 2 tokens and the player taking the last token wins, a pile of 0 tokens is losing for the player to move because the opponent just took the last token. Working upward shows that multiples of 3 are losing positions: from a multiple of 3 any removal leaves a non-multiple, while from any non-multiple the mover can remove the remainder modulo 3 to leave a multiple of 3. For $n=14$ the first player removes 2 tokens to leave 12.

## Definition

A finite extensive-form game with perfect information has a tree in which every information set is a singleton and all terminal histories are finite. Backward induction assigns each terminal node its payoff vector and then works from the deepest decision nodes upward: at a node controlled by player $i$, keep the continuation whose payoff to player $i$ is maximal. The values assigned at the root are the backward-induction payoffs, and the selected actions form a subgame-perfect equilibrium.

## Derivation

Prove by induction on the height of a node that backward induction yields a subgame-perfect equilibrium in the subtree rooted there. At a terminal node the action set is empty and the statement is immediate. At a decision node of height $h>0$, by the induction hypothesis each child subtree has a subgame-perfect continuation. Player $i$'s best response at the node must choose a child whose continuation payoff is maximal; otherwise a unilateral deviation to a better child would raise payoff. Selecting such a child and combining it with the inductive continuations yields subgame perfection for the whole subtree, and the root case completes the proof.

## Worked example

In a market-entry tree, player 1 chooses Out for payoff 4 or In. After In, player 2 chooses Fight or Accommodate. Fight gives player 1 payoff 0 and player 2 payoff $-2$, while Accommodate gives player 1 payoff 6 and player 2 payoff 3. Working backward, player 2 prefers Accommodate because $3>-2$. Thus In leads to payoff 6 for player 1, and at the root player 1 compares Out's 4 with 6 and chooses In. The subgame-perfect outcome is $(6,3)$.

## Counterexample

A noncredible threat can change the normal-form Nash set but not the backward-induction outcome. Suppose player 2 announces that after In it will play Fight even though Accommodate gives 3 rather than $-2$. The profile (Out, Fight) can be a Nash equilibrium of the strategic form if player 2's fight threat deters entry, but it is not subgame perfect because at player 2's node Fighting is strictly worse than Accommodating. Backward induction rejects the threat.

### Common mistake

A common mistake is to evaluate a root decision before evaluating the deeper node that follows it, or to assume a player chooses an action that is optimal only conditional on a noncredible continuation. Always start from terminal nodes and move toward the root one decision at a time.

## Related concepts

This lesson builds on Extensive-form games and information sets. It provides the foundation for Subgame-perfect Nash equilibrium.
