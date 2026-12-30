# Genetic toggle switch and transcriptional bistability

A genetic toggle switch consists of two genes that repress each other. Each gene produces a repressor of the other promoter, and each protein degrades linearly. For strong enough cooperativity and production, the symmetric state where both proteins are equal becomes unstable and two stable asymmetric states appear, giving a memory device that can settle into either high-low state.

## Model assumptions

Let $m_1(t),m_2(t)\ge 0$ be concentrations of two repressor proteins. Each gene is transcribed at rate $\alpha/(1+(m_j/K)^n)$ where $\alpha>0$ is maximal production, $K>0$ is the repression threshold, $n>0$ is the Hill coefficient and $j$ is the opposite gene. Both proteins degrade at the same first-order rate $\delta>0$, so $dm_1/dt=\frac{\alpha}{1+(m_2/K)^n}-\delta m_1$ and $dm_2/dt=\frac{\alpha}{1+(m_1/K)^n}-\delta m_2$. Transcription and translation are lumped into a single production rate, degradation is linear and no delays, noise or activator binding are included.

## Genetic toggle switch equations

The toggle switch equations are $\dot m_1=\frac{\alpha}{1+(m_2/K)^n}-\delta m_1$ and $\dot m_2=\frac{\alpha}{1+(m_1/K)^n}-\delta m_2$. The nullcline of $m_1$ is $m_1=f(m_2)=\frac{\alpha/\delta}{1+(m_2/K)^n}$, a decreasing sigmoidal curve. The nullcline of $m_2$ is the mirror image $m_2=f(m_1)$. Steady states are intersections of the two nullclines. The symmetric state $m_1=m_2=m^*$ always satisfies $m^*=\frac{\alpha/\delta}{1+(m^*/K)^n}$. Define dimensionless $x=m^*/K$ and $A=\frac{\alpha}{\delta K}$. Then the symmetric fixed point satisfies $x(1+x^n)=A$. Because the left side is strictly increasing in $x\ge 0$, there is a unique symmetric fixed point for every $A>0$.

## Symmetric steady states and stability

Linearize around the symmetric fixed point $m_1=m_2=m^*$. The Jacobian is $\begin{pmatrix}-\delta&f'(m^*)\\f'(m^*)&-\delta\end{pmatrix}$ where $f'(m^*)<0$. The eigenvalues are $-\delta+f'(m^*)$ and $-\delta-f'(m^*)$; the second is always negative because $f'<0$. The symmetric state is stable if $-\delta+f'(m^*)<0$, that is $|f'(m^*)|<\delta$, and unstable if $|f'(m^*)|>\delta$. Differentiating $f$ using $\alpha/\delta=m^*(1+x^n)$ gives $|f'(m^*)|=\delta\frac{n x^n}{1+x^n}$. Therefore the symmetric state is unstable exactly when $\frac{n x^n}{1+x^n}>1$. The derivative magnitude is the magnitude of the nullcline slope in protein concentration units.

## Derivation

### Bistability threshold

The onset of bistability occurs when the symmetric fixed point loses stability at $\frac{n x^n}{1+x^n}=1$. Solving gives $(n-1)x^n=1$ and $x_*=(1/(n-1))^{1/n}$ for $n>1$. Substituting into $A=x(1+x^n)$ gives the critical dimensionless production $A_c=\frac{n}{n-1}\left(\frac{1}{n-1}\right)^{1/n}$. For $n=2$ this simplifies to $A_c=2\cdot 1^{1/2}=2$. Since $A=\alpha/(\delta K)$, the critical production is $\alpha_c=A_c\delta K$. For $A<A_c$ the symmetric state is stable and there is one stable equilibrium. For $A>A_c$ the symmetric state is unstable and two asymmetric stable states appear, corresponding to gene 1 high and gene 2 low or the reverse. Larger Hill cooperativity $n$ lowers $A_c$ slightly and makes switching sharper.

## Worked example

Take $\delta=1$ per hour, $K=50$ and $n=2$. The critical dimensionless production is $A_c=2$, so the critical production rate is $\alpha_c=2\cdot 1\cdot 50=100$ per hour. If $\alpha=200>100$ the symmetric state is unstable and the toggle is bistable. At the symmetric state for $\alpha=200$, solving $x(1+x^2)=200/(1\cdot 50)=4$ gives $x\approx 1.3797$ (since $1.3797(1+1.9036)\approx 4.006$), so $m^*=Kx\approx 69.0$. The slope magnitude at this state is $2x^2/(1+x^2)=2(1.9036)/(2.9036)\approx 1.311>1$, confirming instability of the symmetric state. Production at $x=1$ is $\frac{200}{1+1}=100$ per hour.

## Counterexample and limitations

The simple toggle ignores mRNA dynamics, which add delay and can cause oscillations rather than stable bistability. It also assumes identical genes and equal degradation rates; asymmetric production or degradation shifts the threshold and can eliminate one of the two stable states. Noise near the unstable symmetric state can switch the system between states, so deterministic bistability does not imply permanent memory in a small cell. For $n=1$ there is no positive threshold because $n/(n-1)$ diverges; a non-cooperative mutual repressor system cannot produce bistability in this model. Finally, the threshold formula depends on lumping transcription and translation into one rate; separating them changes the effective Hill coefficient and timing.

### Common mistake

Students often assume any mutual repression gives bistability. For $n=1$ or small $A$ the symmetric state remains stable and there is only one steady state. Another mistake is to evaluate the derivative of the production function without the factor $1/K$ or to compare $|f'|$ against $\alpha$ instead of the degradation rate $\delta$, which have different units. Finally, they may call the symmetric state unstable whenever $A>0$; the threshold is $A>A_c$.

## Related concepts

This lesson builds on Hill cooperativity and one-dimensional stability. It leads to the repressilator, synthetic gene circuits and cell-fate bistability.
