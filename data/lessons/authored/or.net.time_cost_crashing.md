# Project crashing and time-cost tradeoffs

Project crashing buys shorter schedules by paying extra to reduce activity durations. In the linear crashing model each activity has a normal time and cost together with a crash time and cost and duration reductions cost a constant marginal amount per unit time up to a limit. Choosing which activities to crash turns project duration reduction into a cost minimization problem coupled with critical path analysis.

## Definition and notation

For activity $a$, let $n_a$ be normal time, $c^N_a$ normal cost, $t_a$ crash time and $c^C_a$ crash cost, with $t_a \le n_a$ and $c^C_a \ge c^N_a$. The maximum crash amount is $n_a - t_a$. The linear crash cost slope is
$$s_a = \frac{c^C_a - c^N_a}{n_a - t_a}.$$
If the activity is crashed by $x_a$ units with $0 \le x_a \le n_a - t_a$, its duration is $n_a - x_a$ and its direct cost is $c^N_a + s_a x_a$. The project duration $T(x)$ is the length of the longest path under crashed durations and the crashing problem minimizes total crash cost subject to $T(x) \le T_{\text{target}}$.

## Assumptions and derivation

The linear model assumes cost and duration trade off along a straight line between the normal and crash points, crash limits are hard bounds and activity costs are additive. It assumes precedence stays fixed and resources are unlimited. In a network, reducing duration on an activity that is not on any critical path does not shorten the project, because a longer critical path still sets the makespan.

For a chain of activities whose durations all add to project length, crashing one unit on activity $a$ shortens the chain by one unit at marginal cost $s_a$. To reduce total duration by $R$ units at minimum cost, sort activities by increasing slope and use the cheapest available crash capacity first, continuing until $R$ units of reduction have been purchased. This greedy exchange argument is optimal for a single chain because all reduction units on the chain are perfect substitutes: buying a more expensive unit while a cheaper unit with remaining capacity exists can be improved by swapping.

In a general network the marginal cost of shortening the project by one unit is the minimum cut capacity in a critical-path subnetwork whose arc capacities are crash slopes and whose bounds reflect remaining crash room. Repeatedly crashing the minimum-cost cut of critical activities yields the optimal time-cost curve. The derivation uses the max-flow min-cut theorem on the critical subnetwork: any project-duration reduction must shorten every currently longest path, so the crashed activities must intersect every critical path, which is exactly a cut.

## Algorithm and worked example

Trial-and-error crashing can be organized as follows. First compute normal critical paths and project duration. Second identify crashable activities on critical paths and their slopes. Third choose the cheapest feasible way to reduce duration by one unit, either a single critical activity or a cut of parallel critical paths. Fourth update durations, recompute critical paths and repeat until the target is reached or no reduction capacity remains.

Worked example. An activity has normal cost 200 and can be crashed by 3 time units at a linear crashing cost of 30 per unit. Its total cost after crashing the full 3 units is
$$200 + 30 \times 3 = 200 + 90 = 290.$$
For a slope calculation, suppose normal time is 12 at cost 100 and crash time is 4 at cost 340. The slope is
$$s = \frac{340 - 100}{12 - 4} = \frac{240}{8} = 30 \text{ per time unit}.$$

For a serial chain with three activities, activity 1 costs 10 per day and allows 2 crash days, activity 2 costs 25 per day and allows 3 crash days and activity 3 costs 15 per day and allows 4 crash days. To shorten the chain by 5 days, purchase the two cheapest days from activity 1 at 10 per day and three days from activity 3 at 15 per day. The minimum cost is
$$2 \times 10 + 3 \times 15 = 20 + 45 = 65.$$

## Counterexample

Crashing the globally cheapest activity in a network can be wasted if that activity lies only on a noncritical path. Suppose two parallel paths have durations 10 and 6. Crashing an activity on the 6-unit path by 2 days reduces its length to 4, but the project duration remains 10 because the other path is unchanged. Cost increases with no schedule benefit.

A second failure is crashing one critical activity beyond the point where a parallel path becomes critical. After that point further reduction on the first path does not reduce the project duration unless the newly critical path is also compressed. A linear model that ignores slack recomputation overspends.

## Common mistakes

Students often compute the crash slope as $(n_a - t_a)/(c^C_a - c^N_a)$, inverting cost and time. Another mistake assumes every crashable activity shortens the project by the amount crashed, ignoring criticality and newly critical parallel paths. A third mistake crashes beyond the available limit $n_a - t_a$ or forgets that crashing can never make duration negative.

In a chain greedy problem, choosing the largest crash capacity rather than the cheapest slope can overspend. The greedy proof relies on slopes and remaining capacities, not on starting from the largest activity.

## Related concepts

Crashing extends critical path method by treating durations as decision variables with linear costs. It connects to linear programming because the time-cost curve can be derived from a parametric or dual network flow formulation and it feeds into schedule compression and resource-constrained project scheduling.
