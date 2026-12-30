# SIR with births, deaths and damped endemic cycles

Adding births and deaths to the SIR model allows a pathogen to persist endemically rather than burning out after one wave. The demographic turnover replenishes susceptibles, sustaining a positive endemic equilibrium when $R_0>1$. Near that equilibrium the system approaches it through damped oscillations whose damping rate depends on demographic turnover and $R_0$.

## Model assumptions

Extend SIR to include births and deaths at equal per-capita rate $\mu>0$ so total population size $N$ stays constant. Susceptibles are born into $S$ at rate $\mu N$ and all classes die at per-capita rate $\mu$. Equations are $\dot S=\mu N-\beta SI/N-\mu S$, $\dot I=\beta SI/N-(\gamma+\mu)I$ and $\dot R=\gamma I-\mu R$ with $N=S+I+R$. Transmission is $\beta SI/N$, recovery rate is $\gamma$ and disease-induced mortality is ignored. All parameters are constant.

## SIR with births and deaths

The demographic SIR system is $\dot S=\mu N-\beta SI/N-\mu S$, $\dot I=\beta SI/N-(\gamma+\mu)I$ and $\dot R=\gamma I-\mu R$. The total derivative is $\dot S+\dot I+\dot R=\mu N-\mu(S+I+R)=0$, so $N$ is constant. The basic reproduction number becomes $R_0=\frac{\beta}{\gamma+\mu}$ because an infectious individual leaves the infectious class either by recovery at rate $\gamma$ or by death at rate $\mu$. At the disease-free equilibrium $S=N$, $I=0$ and $R=0$, the infected class grows if $\beta>\gamma+\mu$. Demographic turnover continually introduces susceptible newborns, which is why an endemic state can exist.

## Derivation

### Endemic equilibrium with demography

Set $\dot I=0$ with $I>0$ to get $S^*/N=1/R_0=(\gamma+\mu)/\beta$. Then $\dot S=0$ gives $\mu N-\beta S^* I^*/N-\mu S^*=0$, which rearranges to $\beta (S^*/N) I^*=\mu(N-S^*)$. Substitute $S^*/N=1/R_0$ to obtain the endemic fraction $i^*=I^*/N=\frac{\mu}{\beta}(R_0-1)$, so the count is $I^*=N\frac{\mu}{\beta}(R_0-1)$. Using $\beta=R_0(\gamma+\mu)$, this can also be read as $i^*=\frac{\mu}{R_0(\gamma+\mu)}(R_0-1)$. The endemic equilibrium exists for $R_0>1$ and has $I^*>0$. The removed fraction follows from $N=S^*+I^*+R^*$ and $\dot R=0$ giving $R^*=\frac{\gamma}{\mu}I^*$. For $R_0\le 1$ the only nonnegative equilibrium has $I=0$.

## Damped oscillations and damping rate

Linearize at the endemic equilibrium. The Jacobian in the $(S,I)$ subsystem has trace $T=-\mu-\beta I^* - (\gamma+\mu)+\beta S^*/N$. Since $\beta S^*/N=\gamma+\mu$, the second term cancels and $T=-\mu-\beta I^*=-\mu-\mu(R_0-1)=-\mu R_0$. The determinant is positive for $R_0>1$. When the discriminant is negative the eigenvalues are complex conjugates with real part $-\mu R_0/2$ and imaginary part $\omega=\sqrt{D-(\mu R_0/2)^2}$. The damping rate is $\frac{\mu R_0}{2}$, so oscillations decay on a time scale $2/(\mu R_0)$. Larger demographic turnover or larger $R_0$ damps recurrent epidemics faster. When $\mu\to 0$ the damping rate vanishes and the system approaches conservative SIR waves with no replenishment of susceptibles.

## Worked example

Take $\beta=0.5$ per day, $\gamma=0.1$ per day and $\mu=0.01$ per day. Then $\gamma+\mu=0.11$ and $R_0=0.5/0.11\approx 4.545$. The endemic susceptible fraction is $1/R_0=0.22$ and the endemic infected fraction is $I^*/N=\frac{\mu}{\beta}(R_0-1)=\frac{0.01}{0.5}(3.545)\approx 0.0709$, or 7.09 percent infected. The damping rate is $\mu R_0/2=0.01\cdot 4.545/2\approx 0.0227$ per day, corresponding to a damping time scale of about $1/0.0227\approx 44$ days.

## Counterexample and limitations

The simple SIR with equal births and deaths assumes newborn susceptibles enter immediately and immunity is lifelong. If immunity wanes, recovered individuals return to $S$ and can generate sustained oscillations or a different endemic level. If mortality varies by class, $R_0$ changes because infectious individuals leave faster. For $R_0\le 1$ there is no positive endemic equilibrium and using $I^*=(\mu/\beta)(R_0-1)$ gives a negative value that is not biologically meaningful. Finally, the damping formula assumes parameters are in the oscillatory regime; for some parameter values eigenvalues are real and the approach is monotone rather than oscillatory.

### Common mistake

Students often compute $R_0=\beta/\gamma$ and ignore demographic removal of infectious individuals; the correct denominator is $\gamma+\mu$. Another mistake is to think the endemic equilibrium infected fraction equals $1-1/R_0$; that is the susceptible fraction minus one relation, not the infected fraction, which depends on $\mu/\beta$. Finally, they may expect undamped oscillations forever, but with positive $\mu$ the linearization has negative real part and oscillations decay.

## Related concepts

This lesson builds on SIR and R0. It leads to endemic persistence, recurrent epidemics and phase-plane analysis of damped oscillations.
