# Critical path method and activity slack

Critical path method schedules a project made of precedence-constrained activities by computing earliest and latest event times on a directed acyclic activity network. The longest path from project start to finish determines the minimum possible makespan. Activities on that critical path have zero total slack, while other activities carry float that measures how long they can be delayed without delaying the project.

## Definition and notation

A project network is a directed acyclic graph $G = (V, A)$ whose nodes represent events and whose arcs represent activities. Each activity $a \in A$ has a deterministic duration $d_a \ge 0$. Precedence constraints require that an activity cannot start until all predecessor activities finish. For each activity define earliest start $ES_a$, earliest finish $EF_a = ES_a + d_a$, latest finish $LF_a$, latest start $LS_a = LF_a - d_a$ and total slack
$$\text{slack}_a = LS_a - ES_a = LF_a - EF_a.$$
The project completion time $T$ is the length of the longest directed path from source event to sink event.

## Assumptions and derivation

CPM assumes deterministic activity durations known in advance, precedence relations forming a DAG with no cycles, unlimited resources and no resource leveling. If the graph contains a cycle, no finite schedule satisfies all precedences. A path may have many activities or few activities; duration determines criticality, not activity count.

The forward pass propagates earliest times in topological order:
$$ES_a = \max_{p \in \operatorname{Pred}(a)} EF_p, \qquad EF_a = ES_a + d_a,$$
with $ES_a = 0$ for activities with no predecessors. The project duration is $T = \max_{a \in A} EF_a$. The backward pass sets $LF_a = T$ for terminal activities and otherwise
$$LF_a = \min_{s \in \operatorname{Succ}(a)} LS_s.$$
These recurrences are valid because every predecessor must finish before an activity can start and every successor must start after the activity finishes.

By induction along any path, the forward pass computes the earliest possible time of every event and the backward pass computes the latest time that keeps the project at $T$. An activity lies on a critical path exactly when total slack is zero. The critical path length equals the project duration because the forward recurrence is the max-plus dynamic programming recurrence for longest path in a DAG.

## Algorithm and worked example

The algorithm has three stages. First topologically sort the activity DAG. Second perform the forward pass to compute $ES$ and $EF$ and the project duration $T$. Third perform the backward pass to compute $LF$ and $LS$, then evaluate slack $LF - EF$ and mark zero-slack activities as critical.

Worked example. A project has two parallel paths from start to finish. The first path contains activities of durations 3 and 5, while the second path is a single activity of duration 6. The path lengths are
$$3 + 5 = 8, \qquad 6.$$
The project duration is therefore $\max(8,6) = 8$ and the single activity has slack $8 - 6 = 2$.

For a single activity with earliest start 2, duration 4 and latest finish 11, its earliest finish is $2 + 4 = 6$, so its total slack is
$$\text{slack} = LF - EF = 11 - 6 = 5.$$
Equivalently $LF - d - ES = 11 - 4 - 2 = 5$.

## Counterexample

If the precedence graph contains a directed cycle, the forward recurrence never reaches a well-defined ordering. For example, activity A must follow B and B must follow A, so each has earliest start at least the other's finish plus positive duration; the inequalities are inconsistent and no feasible schedule exists.

A second counterexample is treating the path with the most activities as critical. A path with five activities of duration 1 each has length 5, while a single activity of duration 9 has length 9 and determines the project duration. Counting activities rather than summing durations misidentifies the critical path.

## Common mistakes

Students often compute slack as $LS - LF$ instead of $LS - ES$ or $LF - EF$, mixing start and finish times. Another common error uses the earliest start of a successor as the latest finish of its predecessor without taking the minimum over all successors. Backward pass values must propagate backward through every successor, so a predecessor waits for the earliest latest start among successors.

A further mistake assumes the critical path is unique. Ties in path durations produce multiple critical paths and crashing one critical activity may expose another path as critical.

## Related concepts

CPM is a longest-path dynamic program on a DAG and builds on topological ordering and DAG path calculations. It is extended by PERT stochastic durations and by time-cost crashing once durations become tradeable decisions and it underlies project scheduling with resource constraints.
