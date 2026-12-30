# Mixed strategies and expected payoffs

A mixed strategy assigns a probability distribution over a player's pure strategies. Mixing makes opponents indifferent, protects against exploitation and guarantees existence of equilibrium in finite games. Evaluating a mixed profile requires multiplying the probability of each pure profile by its payoff and summing, using the linearity of expectations.

## Expected payoff of a mixed strategy

If a row player chooses row 1 with probability $p/100$ and row 2 with probability $1-p/100$, and the payoffs against the opponent's chosen column are $a_1$ and $a_2$, the expected payoff is
$$E=\frac{p}{100}a_1+\left(1-\frac{p}{100}\right)a_2.$$
For example if $p=40$, $a_1=100$ and $a_2=50$, then $E=0.4(100)+0.6(50)=70$. Only payoffs in the chosen column matter because the opponent's action is fixed.

## Mixing against a mixed opponent

When both players mix, the row player's expected payoff is the sum over the four cells of the product of both probabilities and the cell payoff:
$$E=\frac{pq}{10^4}a_{11}+\frac{p(100-q)}{10^4}a_{12}+\frac{(100-p)q}{10^4}a_{21}+\frac{(100-p)(100-q)}{10^4}a_{22},$$
where $p$ and $q$ are percentages. For instance with $p=q=50$ and all four payoffs equal to 100, each cell has probability $1/4$ and the expected payoff is 100. The formula is the bilinear expectation of a two-player mixed profile.

## Uniform mixing and average payoffs

Uniform mixing over $n$ pure strategies places probability $1/n$ on each. If the payoffs of those strategies against a fixed opponent column form an arithmetic progression with first term $a$ and common difference $b$, the average is
$$E=a+\frac{b(n-1)}{2}.$$
For example with $a=10$, $b=4$ and $n=6$ the payoffs are 10,14,18,22,26,30 and the average is 20. Uniform mixing is often a security strategy in symmetric zero-sum games but it is not always optimal against a non-uniform opponent.

## Definition

For a finite strategy set $S_i$ with $|S_i|=m$, a mixed strategy of player $i$ is a vector $\sigma_i=(\sigma_i(s_i))_{s_i\in S_i}$ with $\sigma_i(s_i)\ge0$ and $\sum_{s_i}\sigma_i(s_i)=1$, an element of the simplex $\Delta(S_i)$. The support of $\sigma_i$ is $\{s_i:\sigma_i(s_i)>0\}$. Against a profile $\sigma=(\sigma_i)_{i\in N}$, player $i$'s expected payoff is
$$U_i(\sigma)=\sum_{s\in S}\left(\prod_{j\in N}\sigma_j(s_j)\right)u_i(s).$$

## Derivation

Independence of players' randomizations means the probability of a pure profile $s$ is the product $\prod_j\sigma_j(s_j)$. Grouping the sum over pure profiles by player $i$'s own pure strategy shows that $U_i(\sigma)=\sum_{s_i}\sigma_i(s_i)\sum_{s_{-i}}\sigma_{-i}(s_{-i})u_i(s_i,s_{-i})$. Thus the expected payoff of a mixed strategy is a weighted average of the pure-strategy expected payoffs, so a pure strategy with maximal expected payoff is always at least as good as any mixture.

## Worked example

A row player mixes between rows with payoff matrix
$$\begin{pmatrix}10&0\\2&6\end{pmatrix}.$$
If the column player plays column 1 with probability 30 percent, then row 1 yields $0.3(10)+0.7(0)=3$ and row 2 yields $0.3(2)+0.7(6)=4.8$, so row 2 earns more against this column mixture. If instead the row player mixes uniformly between the two rows against column 1, the expected payoff is $(10+2)/2=6$. Against column 2 by the same uniform mix it is $(0+6)/2=3$, so the overall expected payoff under a 50-50 column mix is $(6+3)/2=4.5$.

## Counterexample

Mixing does not always improve payoff against a fixed pure opponent. In the example above, against column 1 row 2 pure earns 2 which is less than row 1 pure's 10, and any mixture puts weight on the lower payoff and falls below 10. Mixing is valuable because it changes the opponent's incentives, not because averaging inherently increases payoffs.

### Common mistake

A common error is to average the row payoffs without weighting by the opponent's probabilities, or to use the percentage as a fraction of one without dividing by 100. Always write the mixing weights as probabilities summing to one and multiply independently for both players.

## Related concepts

This lesson builds on Pure-strategy Nash equilibrium and The law of total expectation. It provides the foundation for Indifference principle and support enumeration, Perfect recall and Kuhn's equivalence theorem, Bayesian games and private types and Replicator equation for evolutionary games.
