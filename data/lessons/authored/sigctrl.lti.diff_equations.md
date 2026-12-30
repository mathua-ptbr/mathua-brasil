# Linear constant-coefficient difference equations

Linear constant-coefficient difference equations describe recursive discrete-time systems using past outputs and present or past inputs. With zero initial rest they define causal LTI systems whose impulse responses follow homogeneous recurrences after the first sample. First and second-order cases reveal the roles of feedback coefficients and initial conditions.

## Definition

A linear constant-coefficient difference equation of order $N$ is $\sum_{k=0}^{N}a_k y[n-k]=\sum_{j=0}^{M}b_j x[n-j]$ with $a_0\neq0$, normalized to a monic recurrence $y[n]=-\sum_{k=1}^{N}(a_k/a_0)y[n-k]+\sum_{j=0}^{M}(b_j/a_0)x[n-j]$. A causal solution with initial rest assumes $y[n]=0$ for all $n$ before the first input arrives. The equation may contain both recursive feedback terms and feedforward input terms.

## First-order step response

For $y[n]=ay[n-1]+bx[n]$ with $|a|<1$, zero rest and unit step input $x[n]=u[n]$, the first samples are $y[0]=b$, $y[1]=b(1+a)$ and in general $y[N]=b(1-a^{N+1})/(1-a)$. The response rises from zero and approaches the steady value $b/(1-a)$. The formula fails for $a=1$, where the sum grows linearly as $b(N+1)$.

## Homogeneous decay

With zero input the recurrence is $y[n]=ay[n-1]$ and $y[0]$ is set by the initial condition or by the first impulse sample. Unrolling gives $y[N]=y[0]a^N$. For $|a|<1$ the output decays toward zero; for $a<-1$ it alternates with growing magnitude; for $a=1$ it holds its initial value. The sign of $a$ controls alternation while $|a|$ controls decay.

## Second-order impulse response

For $y[n]=ay[n-1]+by[n-2]+x[n]$ with rest, the unit impulse $x[n]=\delta[n]$ gives $y[0]=1$, $y[1]=a$, $y[2]=a^2+b$ and $y[3]=a^3+2ab$. Each new sample combines the two previous outputs until the forcing impulse has passed. Stability depends on whether the characteristic roots of $r^2-ar-b=0$ lie inside the unit circle.

## Derivation

For the first-order step response, iterate $y[n]=a y[n-1]+b$ starting from $y[-1]=0$: $y[n]=b(1+a+\cdots+a^n)$. Multiply by $1-a$ to telescope the finite sum, obtaining $b(1-a^{n+1})/(1-a)$ for $a\neq1$. For the homogeneous case, induction gives $y[n]=a^n y[0]$. For the second-order impulse response, apply the recurrence with $x[0]=1$ and $x[n]=0$ for $n\ge1$, then substitute the two previous values at each step.

## Worked example

For $y[n]=0.5y[n-1]+4x[n]$ at rest with $x[n]=u[n]$, the value at $n=3$ is $4(1-0.5^4)/(1-0.5)=4(0.9375)/0.5=7.5$. For the homogeneous equation $y[n]=0.8y[n-1]$ with $y[0]=10$, the value at $n=4$ is $10(0.8)^4=10(0.4096)=4.096\approx4.10$. For $y[n]=2y[n-1]-y[n-2]+\delta[n]$ at rest, $y[0]=1$, $y[1]=2$, $y[2]=2(2)-1=3$ and $y[3]=2(3)-2=4$, matching $a^3+2ab=8-4=4$.

## Counterexample

One might assume every recursive equation decays toward zero. The equation $y[n]=2y[n-1]$ with $y[0]=1$ instead gives $y[n]=2^n$, which grows without bound. Even the bounded coefficient $a=-1$ gives $y[n]=(-1)^n$, which never decays and has no limit. Stability requires the characteristic roots, not merely a finite coefficient list.

### Common mistake

A frequent mistake is to impose initial rest at $n=0$ instead of before the first input, shifting every sample. Another is to substitute $y[-1]=0$ into a recurrence whose input arrived earlier, or to use the step-response geometric formula at $a=1$ where the denominator vanishes. Always write the first two or three samples explicitly before generalizing.

## Related concepts

This lesson builds on Discrete-time convolution sums and Linear recurrences. It prepares Z-transform and discrete regions of convergence and Inverse Z-transform via partial fractions and residues.
