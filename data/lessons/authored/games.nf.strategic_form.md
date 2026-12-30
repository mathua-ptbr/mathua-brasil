# Normal-form games and payoff matrices

A normal-form game describes strategic interaction in one shot: a finite set of players, each player's set of available strategies and a payoff function that assigns a real number to every strategy profile. Because the payoff of each player can depend on the entire profile, a normal-form game is a compact encoding of incentives rather than a sequence of moves. Payoff matrices are the standard display for two-player games and make dominance, best responses and equilibrium easy to read.

## Payoff matrices and strategy profiles

For a two-player game with row strategies $s_i$ and column strategies $t_j$, the entry $(u_1(s_i,t_j),u_2(s_i,t_j))$ records both players' payoffs at the profile $(s_i,t_j)$. With $m$ rows and $n$ columns the matrix has $mn$ cells and $2mn$ payoff numbers. For example, the matrix
$$\begin{pmatrix}(3,1)&(0,0)\\(1,3)&(2,2)\end{pmatrix}$$
has four pure profiles: $(R_1,C_1)$, $(R_1,C_2)$, $(R_2,C_1)$ and $(R_2,C_2)$, with payoffs read directly from the corresponding cell.

## Zero-sum payoff matrices and security levels

A zero-sum game satisfies $u_2(s,t)=-u_1(s,t)$ for every profile, so only the row player's payoff matrix $A=(a_{ij})$ is needed. The row player's security level is the maximin value $v_-=\max_i\min_j a_{ij}$: playing row $i$ guarantees at least $\min_j a_{ij}$ regardless of the column player. Dually the column player can hold the row player to the minimax value $v_+=\min_j\max_i a_{ij}$. Always $v_-\le v_+$, and equality holds exactly when a pure saddle point exists.

## Payoff transformations and strategic equivalence

A positive affine transformation $u_i'(s)=a\,u_i(s)+b$ with $a>0$ leaves every player's ordering of outcomes unchanged, so it does not change best responses, dominated strategies or Nash equilibria. If a payoff is $u$ then its transformed value is $au+b$, for instance multiplying 12 by 4 and adding 7 gives 55. Monotone transformations that are not affine can change mixed-strategy equilibria even when they preserve pure best responses, because expected payoffs combine payoffs linearly.

## Definition

A finite $n$-player normal-form game is a triple $G=(N,(S_i)_{i\in N},(u_i)_{i\in N})$ where $N=\{1,\dots,n\}$ is a finite player set, each $S_i$ is a finite nonempty strategy set and $u_i\colon\prod_{j\in N}S_j\to\mathbb{R}$ is player $i$'s payoff function. A profile is an element $s=(s_1,\dots,s_n)$ of the product set $S=\prod_i S_i$. The number of pure profiles is $\prod_i |S_i|$.

## Derivation

For a two-player game, list the row strategies along the rows and the column strategies along the columns. Each cell $(i,j)$ receives the pair $(u_1(s_i,t_j),u_2(s_i,t_j))$. For a zero-sum game set $u_2=-u_1$, so the row player's maximin guarantee is obtained by first taking the minimum entry in each row and then the maximum over rows, while the column player's minimax bound takes the maximum of each column and then the minimum over columns. Since every row minimum is at most every column maximum compared through the same entry, $\max_i\min_j a_{ij}\le \min_j\max_i a_{ij}$.

## Worked example

Consider the zero-sum matrix
$$A=\begin{pmatrix}4&-1\\2&3\end{pmatrix}.$$
Row minima are $\min(4,-1)=-1$ and $\min(2,3)=2$, so the maximin value is $\max(-1,2)=2$. Column maxima are $\max(4,2)=4$ and $\max(-1,3)=3$, so the minimax value is $\min(4,3)=3$. Since $2<3$ there is no pure saddle point and mixed play is needed. Applying the transformation $u'=4u+7$ to the entry 2 gives $4(2)+7=15$.

## Counterexample

The game
$$\begin{pmatrix}(1,1)&(0,0)\\(0,0)&(1,1)\end{pmatrix}$$
shows that the number of pure profiles is not the same as the number of equilibria: it has four profile cells but two pure Nash equilibria. Likewise the transformation $u\mapsto u^3$ is strictly increasing yet not affine, and in a $2\times2$ matching-pennies game replacing payoffs $(1,-1)$ by $(1,-1)$ while transforming other entries nonlinearly can change the mixing probability even though the ordinal ranking of each player's payoffs is unchanged.

### Common mistake

A frequent error is to read the row player's payoff from the second coordinate of each cell, or to compute the maximin value by taking a column minimum. Fix the convention before any calculation: in this course the first coordinate belongs to the row player, the row guarantee uses row minima and the column guarantee uses column maxima.

## Related concepts

This lesson builds on Zero-sum games and The law of total expectation. It provides the foundation for Strict dominance and dominant-strategy equilibria, Best-response correspondences, Extensive-form games and information sets, Transferable-utility coalitional games and Social choice rules and Condorcet paradox.
