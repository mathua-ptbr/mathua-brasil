# Subgame-perfect Nash equilibrium

Subgame perfection strengthens Nash equilibrium by requiring optimality after every possible history, not only on the equilibrium path. In finite perfect-information games it coincides with backward induction, while in games with imperfect information it constrains behavior at every proper subgame. The refinement eliminates equilibria supported by noncredible threats.

## Subgames and proper subgames

A subgame rooted at a node consists of that node together with all its successors, provided the node is a singleton information set so that no information set is cut. Every decision node except the root roots a proper subgame in a perfect-information tree. In a complete $b$-ary tree of depth $d$ the number of decision nodes is $(b^d-1)/(b-1)$, so the number of proper subgames is
$$\frac{b^d-1}{b-1}-1.$$
For $b=2$ and $d=3$ there are 7 decision nodes and 6 proper subgames.

## Subgame-perfect equilibrium via backward induction

A strategy profile is a subgame-perfect Nash equilibrium if its restriction to every subgame is a Nash equilibrium of that subgame. In a finite perfect-information game backward induction produces exactly such a profile. At a root with two branches each controlled by a minimizer, the value is
$$\max\bigl(\min(a,b),\min(c,d)\bigr),$$
where $a,b$ are the payoffs on the first branch and $c,d$ on the second. For $a=9$, $b=4$, $c=7$, $d=8$, the branch values are 4 and 7, so the root chooser selects the second branch and receives 7.

## Entry games and off-path rationality

In an entry game, credibility depends on payoffs at the post-entry node. Let the incumbent earn $f$ from fighting and $a$ from accommodating, and let the entrant earn $o$ from staying out, $e$ from entering when accommodated and negative payoff when fought. If $f\ge a$ the incumbent credibly fights, so the entrant stays out and earns $o$. If $f<a$ the incumbent accommodates, so the entrant enters and earns $e$ (assuming $e>o$). For example with $f=6$, $a=9$, $o=2$, $e=5$ the incumbent accommodates and the subgame-perfect entrant payoff is 5.

## Definition

Let $G$ be an extensive-form game with perfect recall. A subgame is a subset of the game tree that begins at a single decision node, contains all descendants of that node and does not break any information set. A strategy profile $\sigma$ is a subgame-perfect Nash equilibrium (SPNE) if for every subgame $G'$ the restriction of $\sigma$ to $G'$ is a Nash equilibrium of $G'$. Equivalently, no player has a profitable deviation conditional on any history that starts a subgame.

## Derivation

In a finite game of perfect information, backward induction constructs a strategy profile by choosing an optimal action at each decision node given the already-determined continuation strategies below. We check subgame perfection by induction on the depth of a subgame. The deepest decision nodes are optimal by construction. If every proper descendant subtree is solved subgame perfectly, then at the current node the prescribed action maximizes the player's payoff among continuations that are themselves equilibrium play, so the restriction is a Nash equilibrium of the current subgame. Repeating up to the root shows every subgame is in equilibrium.

## Worked example

Consider a tree where player 1 at the root chooses branch Left or Right. On Left player 2 chooses between payoffs 5 and 3 for player 1, so player 2's choice yields 3 to player 1. On Right player 2 chooses between payoffs 7 and 2, yielding 2 to player 1. Proper subgames are the two nodes of player 2; neither is omitted. Backward induction gives branch values 3 and 2, so player 1 chooses Left and receives 3. The subgame-perfect profile also specifies player 2's optimal action at the unreached Right node.

## Counterexample

In the entry game with entrant payoff $o=2$ from staying out, $e=5$ from entering if accommodated, and negative payoff if fought, suppose the incumbent's fight payoff is 6 and accommodate payoff is 9. The profile in which the entrant stays out and the incumbent fights after entry can be a Nash equilibrium if the entrant fears the fight, but it is not subgame perfect because at the post-entry node the incumbent strictly prefers 9 to 6. Subgame perfection forces the accommodation continuation and hence entry.

### Common mistake

Students often check only the equilibrium path and ignore decisions at unreached nodes, or count the whole game as a proper subgame. A proper subgame excludes the full game itself and must start at a singleton information set; actions at every proper subgame must be optimal.

## Related concepts

This lesson builds on Backward induction in perfect-information games and Pure-strategy Nash equilibrium. It provides the foundation for Commitment, credible threats and Stackelberg leadership, Finitely repeated games and unraveling and Perfect Bayesian equilibrium and belief updating.
