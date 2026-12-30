# Discrete-event simulation and event-calendar scheduling

Discrete-event simulation advances a clock from one event time to the next rather than stepping through fixed time increments. Events are stored in an event calendar ordered by scheduled time, often implemented as a priority queue or heap and the simulation processes the earliest event, updates state and schedules future events. This next-event architecture avoids discretization error and efficiently handles systems whose state changes only at event epochs.

## Definition and notation

A discrete-event simulation maintains a simulation clock $t$, system state variables, a set of event types and an event list (calendar) of records $(t_e, \text{type}, \text{attributes})$. The event scheduling routine inserts a new event at its scheduled time $t_e \ge t_\text{now}$. The main loop repeatedly removes the event with smallest $t_e$, sets the simulation clock to $t_e$, executes the event state update and schedules any newly generated events. Ties at equal times are resolved by a stated priority rule, such as arrivals before departures.

For deterministic arrivals with interarrival time $d > 0$ beginning at time $d$, arrival times are $d, 2d, 3d, \dots$ and the number by horizon $T$ is
$$\left\lfloor \frac{T}{d} \right\rfloor.$$
If two independent Poisson streams have rates $r_1$ and $r_2$ events per unit time, the superposed stream has rate $r_1 + r_2$ because Poisson processes superpose to a Poisson process; expected events over horizon $H$ is $(r_1+r_2)H$. For a single-server first-come-first-served system, if customer 1 arrives at $a_1$, customer 2 at $a_2 \ge a_1$ and each requires service time $s$, customer 1 finishes at $a_1 + s$, customer 2 starts at $\max(a_2, a_1+s)$ and completes at $\max(a_2, a_1+s)+s$.

## Assumptions and derivation

The event-calendar architecture assumes the system state changes only at discrete event epochs, event times are computable from current state and random draws and the event list can identify the minimum next time efficiently. It assumes simultaneous events can be ordered consistently without altering the modeled system or that tie effects are negligible. For deterministic arrival counting and merged Poisson rates, it assumes periodic deterministic interarrivals or independent Poisson streams respectively. For the FCFS formula, it assumes a single server, no service interruptions and deterministic service time $s$ with first-come-first-served discipline.

The next-event time advance is correct because between consecutive event times no state variable changes in a discrete-event model. Let $t_{k}$ be the next scheduled event time after current time $t$. For all times in $[t, t_k)$ no event occurs, so state stays constant and the clock can jump directly to $t_k$ without loss of accuracy. Processing events in nondecreasing time order preserves causality because any event generated at time $t$ has time at least $t$, so it is inserted after current time and will be ordered correctly. A binary heap supports insertion and extraction of minimum in $O(\log m)$ time where $m$ is the number of pending events.

For deterministic periodic arrivals starting at first-arrival time $d$, arrival times form an arithmetic progression; the largest multiple $kd \le T$ satisfies $k \le T/d$, so $k = \lfloor T/d \rfloor$. For Poisson streams, thinning and superposition properties imply independent counts over disjoint intervals with rate sum $r_1+r_2$, so expectation over length $H$ is linear. For the FCFS two-customer recursion, customer 2 cannot start before its own arrival $a_2$ and cannot start before the server finishes customer 1 at $a_1 + s$, hence start time is the maximum of those two times and completion adds $s$.

## Algorithm and worked example

Initialize clock, state, statistics and initial events. Loop while event calendar is nonempty and next event time does not exceed stop time: pop event with earliest time, advance clock, switch on event type, update state and statistics, schedule follow-up events (for example, an arrival schedules the next arrival and a departure schedules server idle or next service start). Use a stable priority queue with tie-breaking rule. At termination compute sample averages and confidence intervals.

Worked example. A deterministic arrival stream generates an arrival every $d = 5$ time units beginning at time 5. By simulation time $T = 60$, the number of arrivals not exceeding 60 is
$$\left\lfloor \frac{60}{5} \right\rfloor = 12,$$
occurring at times $5, 10, \dots, 60$.

If two independent Poisson streams have rates $r_1 = 7$ and $r_2 = 4$ events per hour over $H = 6$ hours, the merged stream has rate 11 per hour, so expected total events are
$$(7 + 4) \times 6 = 66 \text{ events}.$$

For a single-server FCFS queue, customer 1 arrives at $a_1 = 2$, customer 2 arrives at $a_2 = 5$ and each service takes $s = 4$ time units. Customer 1 finishes at $2 + 4 = 6$. Customer 2 starts at $\max(5, 6) = 6$ and completes at
$$6 + 4 = 10.$$

## Counterexample

Fixed-time-step simulation with increment $\Delta t$ can miss or misorder events that occur within a step. If two arrivals occur at times 1.2 and 1.7 and a step advances from time 0 to time 2, a naive time-step model records both at time 2, distorting queue admission order and waiting times. Event-driven simulation schedules both exactly and processes them in causal order. Even next-event simulation can fail if event ties are mishandled; for example processing a departure before an arrival at the same timestamp in a capacity-limited system can change blocking counts unless the tie rule matches the intended model.

A second counterexample is applying the deterministic floor arrival formula to random arrivals. In a Poisson process with rate $\lambda$, number of arrivals by time $T$ is random with mean $\lambda T$ and variance $\lambda T$, not deterministic $\lfloor T/d \rfloor$. Using floor spacing would remove arrival variability and understate queueing delays.

## Common mistakes

Students often include an arrival at time zero when the interarrival process begins at time $d$, off by one in counts. The formula floor(T/d) counts arrivals at d, 2d, ..., not at 0. Another mistake uses ceiling instead of floor, counting an arrival after the horizon.

When processing departure and arrival events at the same timestamp, a common error ignores tie-breaking and processes in arbitrary data-structure order. In FCFS computations, students forget that the second customer may have to wait for the first and simply add arrival plus service, ignoring max(a2, a1+s). Finally, merging Poisson streams by averaging rates rather than adding them underestimates event counts.

## Related concepts

Discrete-event simulation builds on queueing models such as Little's law and on data structures such as priority queues and heaps. It uses inverse-transform and acceptance-rejection sampling to generate event times and it requires output analysis through warm-up deletion, batch means and confidence intervals.
