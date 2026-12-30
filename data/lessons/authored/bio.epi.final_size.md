# Epidemic peak and final-size relation

As an SIR epidemic runs its course, the final number infected satisfies an implicit balance between susceptible depletion and transmission. The relation links the final attack rate to $R_0$ without solving the time-dependent equations. An integral of the infected equation also gives the peak prevalence as a closed function of the initial susceptible fraction and $R_0$.

## Model assumptions

Use the SIR model $\dot S=-\beta SI/N$, $\dot I=\beta SI/N-\gamma I$ with $N$ constant and $R_0=\beta/\gamma$. Let $s=S/N$, $i=I/N$ and $z$ be the final infected fraction, assumed to start from $s(0)=s_0$ with negligible initial infected fraction and $i(0)\approx 0$. The epidemic ends with $I\to 0$ and $S\to S_\infty$. The equations are treated in the deterministic homogeneous-mixing limit and there is no vital dynamics.

## Derivation

### Final-size equation for SIR

Divide $dS/dt$ by $dI/dt$ or use $dI/dS$. From $dS/dt=-\beta S I/N$ and $dI/dt=\beta SI/N-\gamma I$ we obtain $\frac{dI}{dS}=\frac{\beta SI/N-\gamma I}{-\beta SI/N}=-1+\frac{\gamma N}{\beta S}=-1+\frac{1}{R_0 s}$. Integrating from $s_0$ to $s_\infty$ with $i(0)\approx 0$ and $i(\infty)=0$ gives $0=s_0-s_\infty+\frac{1}{R_0}\ln\frac{s_\infty}{s_0}$. Alternatively, $dS/dR=-\beta S/(\gamma N)=-R_0 S/N$ integrates to $S_\infty=S_0 e^{-R_0 R_\infty/N}$. With $R_\infty/N=s_0-s_\infty$, this is $s_\infty=s_0e^{-R_0(s_0-s_\infty)}$. The final infected fraction is $z=s_0-s_\infty$ and satisfies $z=s_0(1-e^{-R_0 z})$.

## Peak prevalence integral

Integrating $dI/ds=-1+1/(R_0 s)$ from $s_0$ to an arbitrary $s$ gives $i(s)=s_0-s+\frac{1}{R_0}\ln\frac{s}{s_0}$. The peak of $i$ occurs where $di/ds=0$, that is $s=1/R_0$, provided the epidemic grows initially so $s_0>1/R_0$. Substituting gives $i_{peak}=s_0-\frac{1}{R_0}-\frac{1}{R_0}\ln(R_0 s_0)$. If $s_0=1$ this simplifies to $i_{peak}=1-\frac{1+\ln R_0}{R_0}$. The peak is positive whenever $R_0 s_0>1$ and the final size exceeds the peak because infected individuals continue after the peak.

## Initial susceptible fraction and attack rate

For $s_0=1$ the final-size equation reduces to the classical $z=1-e^{-R_0 z}$, which has the trivial root $z=0$ and a unique positive root when $R_0>1$. When $s_0<1$, the threshold for a positive epidemic is $R_0 s_0>1$, so a partially immune population can prevent an outbreak even if $R_0>1$. The attack rate $z$ is the fraction of the whole population infected, while $z/s_0$ is the fraction of the initially susceptible group infected. For large $R_0$ the final size approaches $s_0$, meaning almost all initially susceptible people are infected; for $R_0$ just above $1/s_0$ the final size is small.

## Worked example

Consider an SIR epidemic with $R_0=2$ and $s_0=1$. The final-size equation is $z=1-e^{-2z}$, whose positive root is approximately $z\approx 0.797$, so about 79.7 percent of the population is infected. The peak prevalence is $i_{peak}=1-1/2-(1/2)\ln 2\approx 0.5-0.3466=0.1534$, or 15.34 percent of the population. If $s_0=0.6$, then $R_0 s_0=1.2>1$ and solving $z=0.6(1-e^{-2z})$ gives $z\approx 0.1882$, which is 31.37 percent of the initially susceptible group.

## Counterexample and limitations

The closed-form peak expression assumes $i(0)\approx 0$ and no vital dynamics; with small initial prevalence the formula is slightly low. The final-size equation always has the trivial root $z=0$; solving numerically requires selecting the positive root when $R_0s_0>1$ and reporting zero when $R_0s_0\le 1$. In a stochastic outbreak near threshold the deterministic final size can overstate the average outbreak size because some chains die out early. Heterogeneous mixing changes the final-size relation and typically reduces it relative to the homogeneous formula.

### Common mistake

Students often plug $z=0$ into the final-size equation, see that it solves the equation and report no epidemic even when $R_0>1$. The correct solution is the largest positive root. Another mistake is to use $R_0$ instead of $R_0 s_0$ as the threshold when the population is partially susceptible. Finally, they confuse peak prevalence with final size; the final infected fraction is larger because infections continue after the peak.

## Related concepts

This lesson builds on the SIR model and R0 threshold. It connects to herd immunity, epidemic forecasting and vaccination impact.
