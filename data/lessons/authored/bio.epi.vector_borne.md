# Ross-Macdonald vector-borne disease dynamics

Malaria and other vector-borne infections cycle between human hosts and mosquito vectors. The Ross-Macdonald model tracks infected host and vector fractions and includes vector density, biting rate, transmission probabilities, vector mortality and an extrinsic incubation period. The resulting reproduction number is a square root of a product because transmission must complete a full host-vector-host cycle.

## Model assumptions

Let $h(t)\in[0,1]$ be infected host fraction and $z(t)\in[0,1]$ infectious vector fraction. Let $m$ be vectors per host, $a$ bites per vector per day, $b$ probability a bite transmits infection from vector to host and $c$ probability a bite transmits from host to vector. Vector mortality is $\mu>0$ per day, host recovery rate is $r>0$ per day and extrinsic incubation period is $\tau\ge 0$ days during which infected vectors may die at rate $\mu$. The model uses frequency-dependent biting and homogeneous mixing with no host mortality from infection and no vector immigration beyond constant $m$.

## Derivation

### Ross-Macdonald transmission equations

Incident host infections occur at rate $mab\,z(1-h)$ because $m$ vectors per host bite at rate $a$, transmit with probability $b$ and $z$ is the infectious vector fraction. Hosts recover at rate $r$. Vectors become infected at rate $ac\,h(1-z)$ and infectious vectors are culled by mortality $\mu$. With extrinsic incubation survival factor $e^{-\mu\tau}$ the infectious vector production term is weighted by survival through latency. Near the disease-free state $h,z\approx 0$ the linearized equations are $dh/dt=mab\,e^{-\mu\tau}z-rh$ and $dz/dt=ac\,h-\mu z$. The delay survival factor multiplies the vector-to-host transmission term because a vector infected today only becomes infectious after $\tau$ days if it survives.

## Vectorial capacity and R0

The linearized system has Jacobian $\begin{pmatrix}-r&mab e^{-\mu\tau}\\ ac&-\mu\end{pmatrix}$. Its next-generation matrix is obtained by moving removal rates to the denominator, giving $K=\begin{pmatrix}0&mab e^{-\mu\tau}/\mu\\ ac/r&0\end{pmatrix}$. Its spectral radius is $R_0=\sqrt{\frac{m a^2 b c e^{-\mu\tau}}{r\mu}}$. The quantity $C=\frac{m a^2 b c e^{-\mu\tau}}{\mu}$ is vectorial capacity, the expected number of infectious host bites per infectious host per day if all hosts were infectious. It excludes host recovery $1/r$; including host recovery via $r$ gives $R_0^2=C/r$. Because transmission alternates between host and vector, $R_0$ contains the square root of the product of the two transmission steps.

## Critical vector density and control

Setting $R_0=1$ gives the critical vector-to-host ratio $m_c=\frac{r\mu}{a^2 b c e^{-\mu\tau}}$. A vector control intervention can reduce $m$, lower biting rate $a$, shorten vector lifespan by increasing $\mu$ or reduce transmission probabilities $b$ and $c$. Because $R_0$ depends on $a^2$ and on $e^{-\mu\tau}/\mu$, increasing vector mortality attacks both vector density and survival through incubation. If $m<m_c$ then $R_0<1$ and sustained transmission is not possible at the disease-free state. If $m>m_c$ endemic transmission can persist. The formula shows why control targeting adult mosquitoes can be much more powerful than reducing only vector density at fixed mortality.

## Worked example

Take $m=10$, $a=0.5$ bites per vector per day, $b=0.3$, $c=0.4$, $\mu=0.1$ per day, $r=0.2$ per day and $\tau=10$ days. Then $e^{-\mu\tau}=e^{-1}\approx 0.3679$. The numerator of $R_0^2$ is $m a^2 b c e^{-\mu\tau}=10\cdot 0.25\cdot 0.3\cdot 0.4\cdot 0.3679\approx 0.1104$ and the denominator is $r\mu=0.2\cdot 0.1=0.02$. Thus $R_0^2\approx 5.52$ and $R_0\approx 2.35>1$. Vectorial capacity is $C=m a^2 b c e^{-\mu\tau}/\mu\approx 0.1104/0.1=1.104$ infectious bites per host per day. The critical vector ratio is $m_c=(r\mu)/(a^2 b c e^{-\mu\tau})=0.02/(0.25\cdot 0.3\cdot 0.4\cdot 0.3679)\approx 1.81$ vectors per host.

## Counterexample and limitations

The simple Ross-Macdonald model assumes constant vector density, homogeneous biting and no superinfection or immunity in hosts. In reality mosquito biting is heterogeneous, vectors may feed on multiple hosts and host infectiousness varies over time. The formula depends on whether biting rate is defined per vector or per host; doubling $a$ in the wrong place changes $R_0$ by a factor of 2 rather than 4. Also, extrinsic incubation is only incorporated approximately via $e^{-\mu\tau}$; if mortality during incubation is age dependent the survival factor differs. Finally, when $\mu=0$ the expression diverges because vectors never die and the steady-state linearization fails.

### Common mistake

Students often write $R_0=m a^2 b c e^{-\mu\tau}/(r\mu)$ without the square root. That quantity is $R_0^2$, the two-step product, and using it as $R_0$ misclassifies threshold behavior near one. Another mistake is to omit the $a^2$ factor and count biting only once; transmission requires one bite to infect the vector and another to infect the host. Finally, they may treat $e^{-\mu\tau}$ as increasing with $\mu$; survival through incubation decreases as mortality rises.

## Related concepts

This lesson builds on the next-generation matrix and R0. It connects to vector control, malaria modeling and multi-host transmission cycles.
