# Evolutionarily stable strategies

An evolutionarily stable strategy is a strategy that cannot be invaded by any rare mutant strategy under natural selection. For symmetric two-strategy games, a pure strategy is stable if it beats a mutant or ties and wins when rare. When no pure strategy is stable, a mixed strategy can be evolutionarily stable, as in the hawk-dove game where the stable hawk frequency balances the value of the resource against the cost of injury.

## Model assumptions

Consider a symmetric game with two pure strategies and fitness payoffs $W(J,I)$ for a player using strategy $J$ against an opponent using $I$. A strategy $I$ is an evolutionarily stable strategy (ESS) if for every mutant strategy $J\ne I$ either $W(I,I)>W(J,I)$ or $W(I,I)=W(J,I)$ and $W(I,J)>W(J,J)$. For a $2\times 2$ matrix $\begin{pmatrix}a&b\\c&d\end{pmatrix}$ where entry $a_{ij}$ is payoff to row strategy $i$ against column strategy $j$, strategy 1 is a pure ESS if $a>c$ or if $a=c$ and $b>d$. The population is infinite and well mixed with random pairwise encounters and strategy is inherited. Mixed strategies are interpreted as a polymorphic population in the replicator dynamics or as individual randomization with equal expected payoff.

## Definition of an evolutionarily stable strategy

A strategy is ESS if a rare mutant cannot invade a resident population using that strategy. For pure strategy $I$ and any mutant $J\ne I$, the resident earns $W(I,I)$ while a rare mutant earns $W(J,I)$ when rare. If $W(I,I)>W(J,I)$, the mutant loses and $I$ is stable against $J$. If the two payoffs are equal, the mutant's growth is neutral at first order and the second-order condition matters: when the mutant becomes slightly common it meets other mutants with frequency proportional to its rarity, and the relevant comparison is resident against mutant $W(I,J)$ versus mutant against mutant $W(J,J)$. If $W(I,J)>W(J,J)$, the mutant still does worse overall and $I$ is ESS. For strategy 1 in matrix $\begin{pmatrix}a&b\\c&d\end{pmatrix}$ this says $a>c$ or ($a=c$ and $b>d$).

## Derivation

### Hawk-dove mixed ESS

In the hawk-dove game two individuals contest a resource of value $V>0$. If both play hawk they fight and each gets expected payoff $(V-C)/2$ where $C>V$ is injury cost. If a hawk meets a dove, the hawk gets $V$ and the dove gets 0. If two doves meet they share the resource and each gets $V/2$. The payoff matrix is $\begin{pmatrix}(V-C)/2&V\\0&V/2\end{pmatrix}$. No pure strategy is an ESS when $C>V$: hawks can invade a dove population because $V>V/2$ and doves can invade a hawk population because $0>(V-C)/2$ when $C>V$. A mixed population with hawk frequency $p$ equalizes hawk and dove payoffs. Hawk payoff is $p(V-C)/2+(1-p)V$ and dove payoff is $p\cdot 0+(1-p)V/2$. Setting them equal gives $p(V-C)/2+V-pV=(1-p)V/2$. Solving yields $p^*=V/C$. At this frequency the two strategies have equal fitness and the mixed population is evolutionarily stable.

## Invasion fitness and stability

For a resident pure strategy $A$ with payoff $a$ against itself, a rare mutant $B$ earns payoff $c$ against resident $A$. The invasion fitness of the rare mutant is the payoff difference $c-a$. If $c-a>0$ the mutant can invade and $A$ is not an ESS; if $c-a<0$ the mutant cannot invade. When $c-a=0$ first-order selection is neutral and the second-order test compares $b$ (resident A against mutant B) with $d$ (mutant B against mutant B): resident is stable if $b>d$. In the interior mixed equilibrium of an anti-coordination game, stability is the same as the sign condition $a-b-c+d<0$ in the replicator dynamics. The frequency $x^*=(d-b)/(a-b-c+d)$ is then an ESS because no rare mutant can increase when the population plays the mixed equilibrium.

## Worked example

Take a hawk-dove game with resource value $V=6$ and injury cost $C=20$. The mixed ESS hawk frequency is $p^*=V/C=6/20=0.3$, or 30 percent hawks and 70 percent doves. At $p=0.3$, hawk payoff is $0.3(6-20)/2+0.7\cdot 6=0.3(-7)+4.2=-2.1+4.2=2.1$ and dove payoff is $0.7(6/2)=2.1$, equal as required. For a general matrix $\begin{pmatrix}2&10\\4&6\end{pmatrix}$ with resident strategy 1 and rare mutant strategy 2, the invasion fitness of the mutant is $c-a=4-2=2>0$, so mutant 2 can invade and strategy 1 is not an ESS. The interior equilibrium of this matrix is $x^*=(d-b)/(a-b-c+d)=(6-10)/(2-10-4+6)=(-4)/(-6)=2/3$ with $a-b-c+d=-6<0$, so the mixed state is stable.

## Counterexample and limitations

The ESS concept is defined for symmetric pairwise contests in a well-mixed infinite population; in finite populations or structured populations, fixation probabilities rather than ESS criteria determine invasion. The hawk-dove result assumes $C>V$; if $V>C$ then all-hawk becomes a pure ESS because fighting is profitable. A mixed ESS is not necessarily a single individual randomizing; it can be a stable polymorphism of pure-strategy individuals. The static ESS definition coincides with asymptotic stability in the replicator dynamics for many two-strategy games but need not coincide in multi-strategy or nonlinear payoff games. Finally, the second-order ESS condition is required only when first-order payoffs tie; checking only $a>c$ misses cases where $a=c$ and $b>d$.

### Common mistake

Students often think the mixed ESS hawk frequency is $C/V$ or $V/(V+C)$ instead of $V/C$. They also say a strategy is ESS whenever its payoff against itself exceeds the mutant's payoff against the resident, and forget the second-order condition when those are equal. In the invasion fitness test they may reverse the difference and write $a-c$; a mutant invades when its payoff against the resident exceeds the resident's payoff against itself, so the fitness is $c-a$. Finally, they may assume pure strategies are always ESS; in hawk-dove neither pure strategy is stable when $C>V$.

## Related concepts

This lesson builds on the replicator equation and mixed strategies in game theory. It connects to animal conflict, cooperation and evolutionary game theory in structured populations.
