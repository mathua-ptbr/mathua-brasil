# Strategy-proofness and Gibbard-Satterthwaite

Gibbard-Satterthwaite is the incentive-compatibility counterpart of Arrow's theorem. It states that any onto strategy-proof social choice function with at least three outcomes is dictatorial. Strategy-proofness requires truthful reporting to be a weakly dominant strategy for every voter. The theorem explains why no non-dictatorial voting scheme can eliminate strategic manipulation in general unrestricted preference domains.

## Strategy-proofness and dictatorial rules

A social choice function is strategy-proof if no voter can obtain a more preferred outcome by misreporting preferences, regardless of others' reports. Gibbard-Satterthwaite says an onto strategy-proof rule with at least three outcomes must be dictatorial. With $n$ voters, choosing one voter whose top choice is always selected yields $n$ dictatorial social choice functions. For example with $n=12$ voters there are 12 dictatorial rules, one for each possible dictator. The result relies on unrestricted domain and at least three alternatives.

## Manipulating coalitions and reports

When a rule is not strategy-proof, one or more voters may profit by misreporting. A coalition of size $k$ among $n$ voters can be chosen in
$$\binom{n}{k}$$
ways. For example with $n=20$ voters and a manipulating coalition of size 3, there are $\binom{20}{3}=1140$ possible coordinating groups. Coalitions matter because manipulation may require several voters to coordinate a joint misreport in order to change the outcome. The revelation principle and mechanism-design literature studies when such manipulation can be eliminated by restricting preferences or outcomes.

## Manipulation gains and incentive measures

If a voter's truthful report yields outcome utility $u$ and a manipulative report yields utility $v$, the utility gain from manipulation is
$$v-u.$$
For example with truthful payoff 14 and manipulated payoff 25, the gain is 11, so the voter has a strict incentive to misreport. A rule is strategy-proof exactly when this gain is nonpositive for every voter, every profile and every available misreport. A voter changes a report only when the induced outcome improves, which keeps the manipulation check local to a single voter's deviation.

## Definition

Let $N$ be a finite set of voters with preferences over a finite outcome set $X$ with $|X|\ge3$. A social choice function $f$ maps each preference profile to an outcome in $X$. $f$ is onto if every outcome in $X$ is chosen for some profile. $f$ is strategy-proof if for every voter $i$, every profile of others' preferences and every pair of reports $\succ_i,\succ_i'$, $f(\succ_i,\succ_{-i})\succeq_i f(\succ_i',\succ_{-i})$. $f$ is dictatorial with dictator $d$ if $f$ always selects the most preferred outcome of voter $d$. The Gibbard-Satterthwaite theorem states that every onto strategy-proof social choice function with at least three outcomes on an unrestricted domain is dictatorial.

## Derivation

For a dictatorial rule with dictator $d$, voter $d$ always gets its top outcome under any report, so no misreport can improve its outcome; other voters cannot affect the outcome, so truthful reporting is optimal for them as well. Hence the $n$ dictatorial rules are strategy-proof and onto. The Gibbard-Satterthwaite theorem proves the converse by reducing an onto strategy-proof social choice function to a social welfare function satisfying Arrow's axioms and then applying Arrow's impossibility theorem: strategy-proofness implies a monotonicity and independence property akin to IIA, and non-dictatorship would contradict Arrow's result. Thus only the $n$ dictatorial rules survive among onto strategy-proof rules with at least three outcomes.

## Worked example

An election with $n=12$ voters and at least three outcomes must use a dictatorial rule if it is onto, strategy-proof and defined on all strict preferences. There are 12 possible choices of dictator, hence 12 such rules. A coalition of $k=3$ voters can be formed in $\binom{12}{3}=220$ ways. If a voter's truthful report gives utility 14 and a manipulated report gives utility 25, the gain is $11>0$, violating strategy-proofness for that rule.

## Counterexample

Majority voting over two alternatives is strategy-proof because misreporting can only fail to help if the voter's report is decisive, and the rule satisfies the Gibbard-Satterthwaite exceptions when there are only two outcomes. With three or more outcomes, however, plurality voting can be manipulated: a voter whose favorite candidate is unlikely to win may rank a compromise second candidate first to alter the winner. This demonstrates that non-dictatorial rules generally fail strategy-proofness.

### Common mistake

Students sometimes think strategy-proofness means voters always report honestly because reporting honestly is prescribed by law or habit. It is a strategic property: for every profile, truthful reporting must yield an outcome at least as good as any misreport. Also the theorem requires at least three outcomes and an onto rule, not arbitrary restrictions.

## Related concepts

This lesson builds on Arrow's impossibility theorem. It provides the foundation for Direct mechanisms and the revelation principle.
