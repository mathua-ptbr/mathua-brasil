# Life tables and radix survivorship counts

Life tables summarize mortality as a sequence of survivorship counts from a convenient radix, such as $l_0=100{,}000$. The tabulated columns $l_x$, $d_x$, $p_x$ and $q_x$ are linked by exact identities, and they provide the discrete data from which premiums and reserves are computed. Understanding the radix scaling and the relations among columns prevents common mistakes in reading or constructing table entries.

## Radix, deaths and one-year mortality probability

A life table starts from a radix $l_0$ and records $l_x$, the number of survivors to exact age $x$, together with the one-year decrement $d_x=l_x-l_{x+1}$. The exact identities are $p_x=l_{x+1}/l_x$, $q_x=d_x/l_x=1-p_x$ and $d_x=l_x q_x$. Because all counts are proportional to the radix, choosing a different radix rescales every $l_x$ and $d_x$ by the same factor without changing $p_x$, $q_x$ or any survival ratio. For example, with radix $100{,}000$ and $d_{40}=1200$, the one-year death probability is $q_{40}=1200/100000=0.012$ and $l_{41}=98{,}800$.

## Deferred deaths and temporary survivorship

Multi-year quantities are ratios of survivorship counts: ${}_t p_x=l_{x+t}/l_x$, ${}_t q_x=(l_x-l_{x+t})/l_x$, and the deferred probability of dying between ages $x+t$ and $x+t+u$ is ${}_{t|u}q_x=(l_{x+t}-l_{x+t+u})/l_x$. Expected deaths between those ages among $l_x$ lives equal $l_{x+t}-l_{x+t+u}$ directly, which is one reason actuaries work with counts. For instance if $l_{40}=100{,}000$, $l_{45}=94{,}000$ and $l_{48}=91{,}000$, then ${}_5 q_{40}=0.06$ and ${}_{5|3}q_{40}=(94000-91000)/100000=0.03$.

## Central death rate from life table exposure

The central death rate $m_x$ divides deaths during the year by average exposure to risk rather than by the initial count. Under the uniform distribution of deaths assumption the average number alive during the year is $L_x=l_x-d_x/2$, so $m_x=d_x/(l_x-d_x/2)=q_x/(1-q_x/2)$. The corresponding probability relation is $q_x=2m_x/(2+m_x)$. Central rates are convenient when mortality is estimated from population exposure data because they align deaths with person-years, while $q_x$ is the probability needed for a life aged exactly $x$.

## Definition and notation

A life table of age $x$ records a radix $l_0>0$ and a nonincreasing sequence of survivorship counts $l_x\ge0$ with $l_{x+1}\le l_x$. The one-year death count is $d_x=l_x-l_{x+1}$, the annual death probability is $q_x=d_x/l_x$ for $l_x>0$, the survival probability is $p_x=1-q_x=l_{x+1}/l_x$, and the central death rate under uniform deaths is $m_x=d_x/(l_x-d_x/2)$. All probabilities are invariant under rescaling the radix, while counts scale linearly.

## Assumptions and scope

- The table is constructed at integer ages and assumes no migration or new entrants after the radix cohort is established.
- The relations $q_x=d_x/l_x$ and ${}_t p_x=l_{x+t}/l_x$ require $l_x>0$; entries at or beyond the limiting age where $l_x=0$ are left undefined.
- The central-rate relation $m_x=q_x/(1-q_x/2)$ uses uniform distribution of deaths within each year unless an exposure column $L_x$ is supplied directly.
- A radix choice is arbitrary for probabilities but fixes the scale of counts and expected deaths.

## Derivation

Since $d_x$ deaths occur among $l_x$ lives alive at exact age $x$ and no other exits are modeled, $q_x=d_x/l_x$ and $p_x=1-q_x=(l_x-d_x)/l_x=l_{x+1}/l_x$. Telescoping products gives ${}_t p_x=\prod_{j=0}^{t-1}p_{x+j}=l_{x+t}/l_x$. Summing deaths from age $x+t$ to $x+t+u$ gives $l_{x+t}-l_{x+t+u}$ survivors lost, and dividing by $l_x$ gives ${}_{t|u}q_x$. Under uniform deaths the exposure is $\int_0^1(l_x-s d_x)\,ds=l_x-d_x/2$, so $m_x=d_x/(l_x-d_x/2)$. Substituting $d_x=l_x q_x$ yields $m_x=q_x/(1-q_x/2)$ and solving for $q_x$ gives $q_x=2m_x/(2+m_x)$.

## Worked example

Take a life table with $l_{40}=100{,}000$ and $d_{40}=1{,}200$. Then $q_{40}=1{,}200/100{,}000=0.012$, $p_{40}=0.988$ and $l_{41}=98{,}800$. If further entries give $l_{45}=94{,}000$ and $l_{48}=91{,}000$, then five-year survival from age 40 is $l_{45}/l_{40}=0.94$, five-year death probability is 0.06, and ${}_{5|3}q_{40}=(94{,}000-91{,}000)/100{,}000=0.03$. Under uniform deaths the central rate at age 40 is $m_{40}=1{,}200/(100{,}000-600)=1{,}200/99{,}400=0.012072$. Using the shortcut $m_{40}=q_{40}/(1-q_{40}/2)=0.012/0.994=0.012072$ gives the same result.

## Counterexample

Suppose someone computes $q_{40}$ by dividing $d_{40}$ by $l_{41}=98{,}800$ instead of $l_{40}=100{,}000$. The resulting $1{,}200/98{,}800=0.012146$ does not equal the probability that a life aged 40 dies before 41 because the denominator must be the number alive at the start of the year. Another invalid shortcut is applying the UDD central-rate formula to a table where deaths are concentrated in the first month of the year; the exposure is then closer to $l_x$ than to $l_x-d_x/2$, so the UDD approximation systematically overstates the average exposure and understates $m_x$.

## Common mistake

A common mistake is to treat the radix as a probability denominator in every ratio, or to assume that changing the radix from $100{,}000$ to $10{,}000$ changes $q_x$. Both $l_x$ and $d_x$ scale by the same factor, so ratios are unchanged. Another frequent error is mixing up $q_x$ and $m_x$: $q_x$ is a probability bounded above by one, while $m_x$ is a rate that can exceed one when mortality is very high; the two coincide only in the limit of small mortality.

## Related concepts

This lesson builds on Curtate future lifetime and life expectancy. It provides the foundation for Uniform distribution of deaths fractional-age assumption, Select-and-ultimate mortality tables and Central death rate and exposure estimation.
