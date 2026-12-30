# Select-and-ultimate mortality tables

Select-and-ultimate mortality tables recognize that recently underwritten lives experience lower mortality than lives of the same age who were insured years earlier. A select table indexes mortality by both current age and policy duration for an initial select period, after which mortality depends only on attained age. This structure is central to pricing new policies because underwriting selection fades over time.

## Select mortality by policy duration

In a select-and-ultimate table with select period $r$, the one-year death probability is written $q_{[x]+s}$ for $0\le s<r$, where $[x]$ denotes the issue age and $s$ denotes duration since selection. After $r$ years the rate is $q_{x+r}$, the ultimate rate depending only on attained age $x+r$. For example with a two-year select period and selection age 50, the sequence for durations $s=0$ and $s=1$ uses $q_{[50]}$ and $q_{[50]+1}$, and from duration 2 onward the rate is $q_{52}$ regardless of when the life was selected. This duration dependence captures the effect of medical underwriting.

## Select period survival probability

Survival over the select period multiplies the select survival factors. With a two-year select period, the probability that a newly selected life aged 50 survives two years is $(1-q_{[50]})(1-q_{[50]+1})$. If the select period is shorter than the horizon, subsequent years use ultimate rates. For the three-year horizon, survival is $(1-q_{[50]})(1-q_{[50]+1})(1-q_{52})$. More generally, for a select period of $r$ years, survival to duration $t\le r$ is $\prod_{s=0}^{t-1}(1-q_{[x]+s})$, and survival beyond $r$ appends the ultimate factors $\prod_{j=r}^{t-1}(1-q_{x+j})$.

## Transition from select to ultimate mortality

Select mortality is usually lower than ultimate mortality at the same attained age, so ignoring the select period overstates early claims and premiums. Suppose $q_{[50]}=0.002$, $q_{[50]+1}=0.003$ and the ultimate rate at age 52 is $q_{52}=0.006$. A newly selected 50-year-old has first-year mortality 0.002, while a life who was selected earlier and attained age 50 would use $q_{50}$ from the ultimate column, typically higher. The difference between select and ultimate rates narrows as duration approaches $r$, and many tables set the final select rate equal to the ultimate rate at the attained age to avoid a jump.

## Definition and notation

A select-and-ultimate life table with select period $r\ge1$ assigns one-year death probabilities $q_{[x]+s}$ to a life selected at age $x$ at duration $s=0,1,\dots,r-1$, and assigns ultimate probabilities $q_{x+s}$ for duration $s\ge r$. Survival from selection over an integer number of years is the product of the applicable annual survival factors $(1-q)$ along the path of attained ages. The table is defined only when all listed probabilities lie in $[0,1]$, and the notation distinguishes $q_{[x]+s}$ from the ultimate $q_{x+s}$.

## Assumptions and scope

- The select period has a fixed integer length $r$, and all durations beyond $r$ use ultimate rates indexed only by attained age.
- Rates for different durations are annual probabilities conditional on survival to the start of that policy year.
- Underwriting selection affects mortality only through the duration-dependent rates; no separate frailty variable is carried.
- When $s=r$ the select designation ends, so $q_{[x]+r}$ is not used; the ultimate rate $q_{x+r}$ applies.

## Derivation

For each year of coverage, survival through duration $s$ means surviving a Bernoulli death probability $q_{[x]+s}$, independently in the sense of the annual conditional probabilities. Thus survival through $t$ durations is the product $\prod_{s=0}^{t-1}(1-q_{[x]+s})$ when $t\le r$. For $t>r$, split the product at duration $r$: the first $r$ factors use select rates and the remaining factors use the ultimate rates $q_{x+j}$ for attained ages $x+j$. Because the probabilities are conditional on being alive at each duration, the multiplication rule of conditional probability justifies multiplying the factors. The complement of the product gives the probability of dying within the horizon.

## Worked example

Use a two-year select table with $q_{[50]}=0.002$, $q_{[50]+1}=0.003$ and ultimate $q_{52}=0.006$. Survival through the two-year select period is $(1-0.002)(1-0.003)=0.998(0.997)=0.995006$. Survival for three years from selection is $0.995006(1-0.006)=0.995006(0.994)=0.989036$. Hence the three-year death probability is $1-0.989036=0.010964$. By comparison, if the life were priced with a constant rate equal to the ultimate $q_{52}=0.006$ for all three years, survival would be $0.994^3=0.982108$, understating survival by about 0.0069.

## Counterexample

Using the ultimate rate $q_x$ for a newly selected life ignores the effect of underwriting and violates the table's indexing rule. For example, if the ultimate rate at age 50 is $q_{50}=0.005$ while the select rate is $q_{[50]}=0.002$, then substituting the ultimate value overstates first-year mortality by a factor of 2.5. Conversely, treating the select rate as permanent beyond the select period understates later mortality: using $q_{[50]}=0.002$ for age 52 instead of $q_{52}=0.006$ would give three-year survival $0.998^3=0.994012$ instead of 0.989036. Both errors come from applying a rate outside the age and duration pair at which the table defines it.

## Common mistake

A common notation error is to write $q_{[x+1]}$ when one means $q_{[x]+1}$. Brackets around the issue age indicate that selection occurred at age $x$, while the duration $s$ sits outside the bracket; $q_{[x+1]}$ would mean a life selected at age $x+1$ with zero duration, a different cell of the table. A second mistake is to mix select and ultimate probabilities within the same year, for example using both $q_{[50]+1}$ and $q_{51}$ in the second year; exactly one rate applies to each policy year.

## Related concepts

This lesson builds on Life tables and radix survivorship counts. It supports later risk aggregation and capital applications in the domain.
