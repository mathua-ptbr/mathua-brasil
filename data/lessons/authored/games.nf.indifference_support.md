# Indifference principle and support enumeration

In a Nash equilibrium in mixed strategies, every pure strategy in a player's support must yield the same expected payoff against the opponent's mixture, otherwise the player would shift probability to the better action. This indifference principle turns equilibrium conditions into linear equations. Support enumeration solves those equations for each candidate support and keeps the solutions that have nonnegative probabilities and satisfy best-response inequalities outside the support.

## Indifference principle for two-by-two games

Suppose the column player's payoffs are $A,B$ against row 1 and $C,D$ against row 2. If the row player chooses row 1 with probability $p$, the column player's expected payoff from column 1 is $pA+(1-p)C$ and from column 2 is $pB+(1-p)D$. Indifference requires
$$pA+(1-p)C=pB+(1-p)D,$$
so the percentage probability on row 1 is
$$100p=\frac{100(D-C)}{(A-C)+(D-B)}.$$
For $A=140$, $B=80$, $C=100$, $D=140$ this gives $100p=100(40)/(40+60)=40$ percent, and the denominator is positive because the two columns cross.

## Support enumeration for two-by-two games

A support pair $(S_1,S_2)$ consists of a nonempty subset $S_1$ of player 1's strategies and a nonempty subset $S_2$ of player 2's strategies. With $m$ and $n$ pure strategies there are $(2^m-1)(2^n-1)$ nonempty support pairs to inspect. For $m=n=2$ there are $3\cdot3=9$ pairs: four pure pairs, four mixed-pure pairs and one fully mixed pair. For $m=n=3$ there are $7\cdot7=49$ pairs, which is why full support enumeration is practical only for small games.

## Indifference payoff and value of a two-by-two game

In a zero-sum two-by-two game with row payoffs
$$A=\begin{pmatrix}a&b\\c&d\end{pmatrix}$$
and nonzero denominator $a-b-c+d$, the value of the game is
$$v=\frac{ad-bc}{a-b-c+d}.$$
The row player's equilibrium mixture is $(p,1-p)$ with $p=(d-c)/(a-b-c+d)$, and the column player's is $(q,1-q)$ with $q=(d-b)/(a-b-c+d)$. For example with $A=\begin{pmatrix}4&1\\2&3\end{pmatrix}$ the value is $(12-2)/(4-1-2+3)=10/4=2.5$, the row mixture puts probability $1/4$ on row 1, and the column mixture puts probability $1/2$ on column 1. The formula fails only when the denominator is zero, which is the degenerate case where rows or columns do not cross.

## Definition

For a mixed profile $\sigma$, the support of player $i$'s strategy is $\operatorname{supp}(\sigma_i)=\{s_i\in S_i:\sigma_i(s_i)>0\}$. The indifference principle states that in a Nash equilibrium every $s_i\in\operatorname{supp}(\sigma_i)$ maximizes $U_i(s_i,\sigma_{-i})$ over all $s_i\in S_i$, and every pure strategy receives the same payoff $U_i(\sigma)$. Support enumeration considers every pair of nonempty supports, solves the linear indifference equations on those supports and checks the resulting probabilities and outside-support inequalities.

## Derivation

Fix a fully mixed two-by-two zero-sum game. Let the row player mix $p$ on row 1 and the column player mix $q$ on column 1. The row player's expected payoff is
$$U(p,q)=pq\,a+p(1-q)b+(1-p)q\,c+(1-p)(1-q)d.$$
At an interior equilibrium each player is indifferent between pure actions, so $\partial U/\partial p=0$ and $\partial U/\partial q=0$. Solving the two linear equations gives $p=(d-b)/(a-b-c+d)$ and $q=(d-c)/(a-b-c+d)$ with value $v=(ad-bc)/(a-b-c+d)$. For boundary supports the same equations apply to the restricted submatrix and the outside action must have weakly lower expected payoff.

## Worked example

Consider the zero-sum game
$$\begin{pmatrix}4&1\\2&3\end{pmatrix}.$$
The denominator is $4-1-2+3=4$, so the value is $(4\cdot3-1\cdot2)/4=10/4=2.5$. The row player mixes $p=(d-c)/(a-b-c+d)=(3-2)/4=0.25$ on row 1, and the column player mixes $q=(d-b)/(a-b-c+d)=(3-1)/4=0.5$ on column 1. Against this column mix, row 1 pays $0.5(4)+0.5(1)=2.5$ and row 2 pays $0.5(2)+0.5(3)=2.5$, so the row player is indifferent. Against the row mix, column 1 pays $0.25(4)+0.75(2)=2.5$ and column 2 pays $0.25(1)+0.75(3)=2.5$, so the column player is indifferent as well.

## Counterexample

Not every solution of indifference equations is an equilibrium. In
$$\begin{pmatrix}5&0\\4&1\end{pmatrix}$$
row 1 strictly dominates row 2 against every column, so the game has no fully mixed equilibrium: the indifference equations for the column player cannot make both columns attractive or produce a valid interior mixture. Support enumeration rejects such candidates because either a probability leaves $[0,1]$ or the omitted action yields a strictly higher payoff.

### Common mistake

A frequent error is to mix over a player's strategies to make that same player indifferent, instead of making the opponent indifferent. Each player's mixing probabilities are determined by the opponent's payoff differences, not by the player's own payoffs in a zero-sum game.

## Related concepts

This lesson builds on Mixed strategies and expected payoffs. It provides the foundation for Nash's existence theorem for finite games.
