# Competitive and noncompetitive enzyme inhibition

Inhibitors slow enzyme-catalyzed reactions by binding either the free enzyme or the enzyme-substrate complex. Competitive inhibitors bind the active site and raise the apparent Michaelis constant without changing maximum velocity at saturating substrate. Pure noncompetitive inhibitors bind equally well to free enzyme and complex and lower maximum velocity without changing the apparent Michaelis constant. These signatures distinguish inhibition mechanisms in kinetic experiments.

## Model assumptions

Use the Michaelis-Menten mechanism $E+S\rightleftharpoons ES\to E+P$ with total enzyme $E_T$, $V_{\max}=k_2E_T$ and $K_m=(k_{-1}+k_2)/k_1$. An inhibitor $I$ with inhibition constant $K_i$ binds reversibly. In competitive inhibition $E+I\rightleftharpoons EI$ with dissociation constant $K_i$, and the complex $ES$ cannot bind inhibitor. In pure noncompetitive inhibition both $E+I\rightleftharpoons EI$ and $ES+I\rightleftharpoons ESI$ occur with the same dissociation constant $K_i$, and $ESI$ is catalytically inactive. The quasi-steady-state approximation for $ES$ and rapid inhibitor binding equilibrium are assumed.

## Competitive inhibition

Competitive inhibitor binds free enzyme so total enzyme is $E_T=E+ES+EI$. With $EI=E\cdot I/K_i$ the free enzyme is reduced by factor $1+I/K_i$. The QSSA equation becomes $k_1[E][S]=(k_{-1}+k_2)[ES]=(K_m k_1)[ES]$, so $[ES]=\frac{E_T S}{K_m(1+I/K_i)+S}$. Velocity is $v=\frac{V_{\max}S}{K_m(1+I/K_i)+S}$. The apparent Michaelis constant is $K_m^{app}=K_m(1+I/K_i)$ and $V_{\max}$ is unchanged. At saturating substrate the inhibitor is outcompeted and velocity approaches $V_{\max}$. At fixed $S$ velocity decreases with $I$ and with smaller $K_i$.

## Derivation

### Noncompetitive inhibition

In pure noncompetitive inhibition the inhibitor binds free enzyme and ES with the same affinity, $EI=E\cdot I/K_i$ and $ESI=ES\cdot I/K_i$. Total enzyme is $E_T=(E+ES)(1+I/K_i)$, so the amount of catalytically active enzyme is effectively reduced by factor $1/(1+I/K_i)$. The QSSA relation between $E$ and $ES$ is unchanged, giving $[ES]=\frac{E_T}{1+I/K_i}\cdot\frac{S}{K_m+S}$. Velocity is $v=\frac{V_{\max}}{1+I/K_i}\cdot\frac{S}{K_m+S}=\frac{V_{\max}S}{(1+I/K_i)(K_m+S)}$. The apparent maximum velocity is $V_{\max}^{app}=V_{\max}/(1+I/K_i)$ while $K_m$ is unchanged. Increasing substrate does not overcome the inhibitor because substrate affinity for the enzyme is unaffected.

## Apparent kinetic constants

From the inhibited velocity laws one reads apparent constants directly. For competitive inhibition $K_m^{app}=K_m(1+I/K_i)$ and $V_{\max}^{app}=V_{\max}$. For noncompetitive inhibition $K_m^{app}=K_m$ and $V_{\max}^{app}=V_{\max}/(1+I/K_i)$. The ratio $V_{\max}^{app}/K_m^{app}$ decreases in both cases, so catalytic efficiency at low substrate falls. A mixed inhibitor has different dissociation constants for $E$ and $ES$ and changes both apparent constants; pure noncompetitive is the special case of equal constants. These formulas let one distinguish mechanisms by measuring velocity at several substrate and inhibitor concentrations and inspecting whether high substrate restores $V_{\max}$.

## Worked example

Take $V_{\max}=200$, $K_m=5$, $S=10$, $I=4$ and $K_i=2$. For competitive inhibition, $K_m^{app}=5(1+4/2)=5\cdot 3=15$, so $v=\frac{200\cdot 10}{15+10}=\frac{2000}{25}=80$. For noncompetitive inhibition, $V_{\max}^{app}=200/(1+4/2)=200/3\approx 66.67$, so $v=\frac{200\cdot 10}{(1+2)(5+10)}=\frac{2000}{45}\approx 44.44$. At saturating substrate $S=1000$, competitive velocity is $\frac{200\cdot 1000}{15+1000}\approx 197.0$ close to $V_{\max}=200$, while noncompetitive velocity is $\frac{200\cdot 1000}{3\cdot 1005}\approx 66.3$ close to $V_{\max}^{app}=66.67$.

## Counterexample and limitations

The simple inhibition formulas assume rapid equilibrium binding and $I$ not depleted by binding, so $I$ must be much larger than total enzyme or the free inhibitor concentration must be used instead of total. They also assume pure mechanisms: a real inhibitor may show mixed kinetics, slow-binding irreversible inactivation or substrate inhibition. At $I=0$ both formulas reduce to Michaelis-Menten as required; plugging a negative $I$ or negative $K_i$ is invalid. Finally, competitive inhibition does not change $V_{\max}$ only when substrate concentration can be raised without limit; at finite $S$ the observed velocity at a practical substrate level can be far below $V_{\max}$.

### Common mistake

Students often say competitive inhibition lowers $V_{\max}$ because the reaction appears slower at the tested substrate concentration. At fixed $S$ both inhibitors lower observed velocity, but only noncompetitive lowers the saturating asymptote. Another mistake is to use $K_i$ and $I$ as percentages; both must be in the same concentration units. Finally, they may write the noncompetitive denominator as $(K_m+S)(1+I/K_i)$ with an extra factor in front of $S$ when the correct expression divides the whole Michaelis-Menten rate by $1+I/K_i$.

## Related concepts

This lesson builds on Michaelis-Menten kinetics. It leads to Hill regulation, metabolic control and drug-dose response modeling.
