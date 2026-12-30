# Hodgkin-Huxley conductance model of action potentials

The Hodgkin-Huxley model explains nerve action potentials with voltage-gated sodium and potassium conductances and a membrane capacitor. Each ion channel conductance is written as a maximal conductance times gating variables raised to powers, with gates obeying voltage-dependent first-order kinetics. The resulting system of nonlinear differential equations reproduces threshold, firing and refractory behavior.

## Model assumptions

Let $V(t)$ be membrane potential in mV relative to resting and $C$ membrane capacitance per area. The membrane current balance is $C\frac{dV}{dt}=I_{ext}-I_{ion}$ where $I_{ion}$ sums sodium, potassium and leak currents. Each ion current has Ohmic form $I_X=g_X(V-E_X)$ with reversal potential $E_X$. Sodium conductance is $g_{Na}=\bar g_{Na}m^3h$ and potassium is $g_K=\bar g_K n^4$; leak is constant $g_L$. Each gating variable $u$ obeys $\frac{du}{dt}=\alpha_u(V)(1-u)-\beta_u(V)u$. Temperature, ion concentrations and reversal potentials are treated as fixed parameters while channels gate.

## Hodgkin-Huxley conductance model

The total ionic current is $I_{ion}=g_{Na}(V-E_{Na})+g_K(V-E_K)+g_L(V-E_L)$ with $g_{Na}=\bar g_{Na}m^3h$ and $g_K=\bar g_K n^4$. The membrane equation is $C\frac{dV}{dt}=I_{ext}-I_{ion}$. The exponents three for $m$ and four for $n$ arise from independent subunit gating and make conductance a steep function of gating variables. Sodium activation $m$ opens quickly on depolarization while inactivation $h$ closes slower, producing a transient sodium current. Potassium activation $n$ opens more slowly and stays open during repolarization. The reversal potentials satisfy $E_{Na}>0>E_K$ relative to resting potential, so opening sodium channels depolarizes while opening potassium channels hyperpolarizes. At steady voltage the gating variables approach $m_\infty=\alpha_m/(\alpha_m+\beta_m)$ and similarly for $h$ and $n$.

## Derivation

### Gating variables and steady-state activation

Each gating variable obeys $\frac{du}{dt}=\alpha_u(V)(1-u)-\beta_u(V)u=[\alpha_u(V)(1-u)-\beta_u(V)u]$. With $V$ fixed the equation is linear: at steady state $u_\infty=\frac{\alpha_u}{\alpha_u+\beta_u}$ and the transition rate is $\tau_u=\frac{1}{\alpha_u+\beta_u}$. The solution from initial $u_0$ is $u(t)=u_\infty+(u_0-u_\infty)e^{-t/\tau_u}$. If opening rate $\alpha$ exceeds closing rate $\beta$ the steady activation is above one half; if they are equal it is one half. Voltage dependence of $\alpha$ and $\beta$ makes $u_\infty(V)$ sigmoidal and $\tau_u(V)$ bell-shaped in many channel models. Faster rates give smaller time constants and quicker gating response.

## Sodium current and gating time constant

The sodium current is $I_{Na}=\bar g_{Na}m^3(V-E_{Na})$ when inactivation is held at one, or more generally $I_{Na}=\bar g_{Na}m^3h(V-E_{Na})$. For fixed $m$ and $V$, current is linear in driving force $V-E_{Na}$ and reverses at $V=E_{Na}$. Because conductance is cubic in activation gate $m$, small changes in $m$ near 0.5 produce disproportionately large conductance changes: doubling $m$ from 0.5 to 1 multiplies $m^3$ by eight. The gating time constant $\tau=1/(\alpha+\beta)$ sets how quickly the gate responds to a voltage clamp step. For example with $\alpha=0.4$ per ms and $\beta=0.6$ per ms, $m_\infty=0.4/1.0=0.4$ and $\tau=1$ ms.

## Worked example

Take $\bar g_{Na}=120$ mS/cm$^2$, $m=0.5$, $V=-20$ mV and $E_{Na}=60$ mV. Then $I_{Na}=120\cdot(0.5)^3\cdot(-20-60)=120\cdot 0.125\cdot(-80)=-1200$ $\mu$A/cm$^2$, an inward negative current. With $\alpha=0.4$ per ms and $\beta=0.6$ per ms, $m_\infty=0.4/(0.4+0.6)=0.4$ and $\tau_m=1/(0.4+0.6)=1$ ms. Starting from $m=0$, after one time constant $m(1\text{ ms})=0.4(1-e^{-1})\approx 0.4\cdot 0.632=0.2528$. At $m=0.8$, the cubic term is 0.512, so the same driving force produces much larger current than at $m=0.5$.

## Counterexample and limitations

The full Hodgkin-Huxley model has many empirical voltage-dependent rate functions fitted to squid giant axon data at a specific temperature; those parameters should not be applied unchanged to other species or temperatures without scaling. The simplified cubic sodium current $\bar g_{Na}m^3(V-E_{Na})$ omits inactivation $h$ and applies only when $h$ is near one; actual sodium current inactivates during sustained depolarization, producing the refractory period. The model also treats the membrane as a single isopotential compartment and ignores spatial propagation along an axon. Finally, deterministic Hodgkin-Huxley equations neglect channel noise, which matters in small neurons and at threshold.

### Common mistake

Students often think the gating variables represent open channel probabilities directly with exponents ignored. The sodium conductance is proportional to $m^3h$, not $m$, so $m=0.5$ gives only one eighth of maximal activation before the $h$ factor. Another error is to write $I=g(V+E)$ instead of $I=g(V-E)$; the current reverses at $V=E$. Finally, they may compute steady activation as $\beta/(\alpha+\beta)$ instead of $\alpha/(\alpha+\beta)$, swapping opening and closing roles.

## Related concepts

This lesson builds on Nernst potentials and RC transients. It leads to FitzHugh-Nagumo reduction, integrate-and-fire models and neural excitability theory.
