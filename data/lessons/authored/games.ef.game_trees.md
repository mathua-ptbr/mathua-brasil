# Extensive-form games and information sets

Extensive-form games describe sequential moves, the order in which players act and what each player knows when acting. A game tree records nodes, branches, terminal histories and payoffs, while information sets collect decision nodes that a player cannot distinguish. Trees make timing, commitment and imperfect information explicit in a way a normal-form matrix cannot.

## Nodes, branches and terminal histories

A finite game tree has a root, decision nodes, terminal nodes and directed edges (branches). In a complete $b$-ary tree of depth $d$, each node at depth less than $d$ has exactly $b$ children, so the number of terminal histories is $b^d$. For $b=2$ and $d=3$ there are $2^3=8$ terminal histories. The root-to-leaf paths are precisely the complete histories at which payoffs are assigned.

## Information sets and player strategies

A player's pure strategy specifies one action at every information set at which that player moves, including information sets that are never reached under the strategy. If a player has perfect recall and acts at $h$ information sets with $a$ available actions at each, the player has $a^h$ pure strategies. For example a player moving at three nodes with two actions each has $2^3=8$ pure strategies. Even at a node that the player's own earlier action rules out, the strategy still assigns an action so that contingent plans are complete.

## Tree size and edge counts

A complete $b$-ary tree of depth $d$ has nodes at depths $0,1,\dots,d$ in numbers $1,b,b^2,\dots,b^d$. Its total number of edges is the sum over internal nodes of their children:
$$E=\sum_{j=0}^{d-1}b\cdot b^j=b\frac{b^d-1}{b-1}.$$
For $b=3$ and $d=2$ the tree has $1+3+9=13$ nodes and $3(3^2-1)/2=12$ edges. The count is useful for measuring tree size when evaluating backward induction.

## Definition

An extensive-form game with perfect recall is a tuple $(N,H,P,(I_i)_{i\in N},(u_i)_{i\in N})$ where $H$ is a finite set of histories with a root $\varnothing$, $P$ assigns each nonterminal history a player, the information sets $I_i$ partition player $i$'s decision histories with perfect recall and $u_i$ maps terminal histories to real payoffs. A terminal history is a maximal element of $H$. A pure strategy of player $i$ selects one action at every information set in $I_i$.

## Derivation

Start at the root with one history of length zero. At each step every history in the tree extends along one branch for each available action. In a complete $b$-ary tree with $d$ moves, the count of histories at depth $k$ satisfies $n_0=1$ and $n_{k+1}=b n_k$, hence $n_k=b^k$. Terminal histories are the $n_d=b^d$ histories at depth $d$. Summing nodes across depths gives the node count and summing edges from internal nodes gives $b(1+b+\dots+b^{d-1})=b(b^d-1)/(b-1)$.

## Worked example

A two-player entry game tree has a root where player 1 chooses Out or In. Out ends immediately with payoffs $(2,0)$. In leads to player 2's node where player 2 chooses Fight or Accommodate. Fight ends with $(0,-1)$ and Accommodate ends with $(1,1)$. The tree has three terminal histories, two decision nodes and four edges. If represented as a complete binary tree of depth 2, terminal histories would be $2^2=4$ and edges would be $2(2^2-1)/(2-1)=6$. Player 2 acts at one information set with two actions, so player 2 has $2^1=2$ pure strategies.

## Counterexample

A game tree is not the same object as its normal-form matrix when information sets merge nodes. If a player cannot distinguish two decision nodes, a pure strategy must prescribe the same action at both nodes; treating them as separate nodes would overcount strategies. For example two indistinguishable nodes with two actions each give only two pure strategies rather than $2^2=4$. Perfect recall is also essential for equating behavior and mixed strategies.

### Common mistake

Students often count only terminal histories that seem economically relevant and ignore branches that are never reached. A complete strategy must specify an action at every information set, and a tree includes every prescribed branch even if equilibrium play never reaches it.

## Related concepts

This lesson builds on Normal-form games and payoff matrices and Trees and spanning trees. It provides the foundation for Backward induction in perfect-information games, Perfect recall and Kuhn's equivalence theorem and Signaling games and Spence education.
