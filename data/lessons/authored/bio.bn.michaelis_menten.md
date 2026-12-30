# Michaelis-Menten enzyme kinetics and QSSA

Enzyme-catalyzed reactions often show a hyperbolic velocity that is first order in substrate at low concentration and saturates at high concentration. Michaelis and Menten explained this with an enzyme-substrate complex and the quasi-steady-state approximation. The resulting velocity law introduces two parameters: maximum velocity and the Michaelis constant.

## Model assumptions

Let $E$ be free enzyme, $S$ substrate, $ES$ enzyme-substrate complex and $P$ product. The mechanism is $E+S\rightleftharpoons ES$ with association $k_1$ and dissociation $k_{-1}$, followed by $ES\to E+P$ with catalytic rate $k_2$. Total enzyme $E_T=E+ES$ is conserved. The quasi-steady-state approximation assumes $d[ES]/dt\approx 0$ because the complex turns over much faster than substrate concentration changes, and product formation is irreversible. Substrate is in large excess over enzyme so $[S]$ can be treated as a parameter during complex formation.

## Derivation

### Michaelis-Menten mechanism and QSSA

The mass-action equations are $d[ES]/dt=k_1[E][S]-(k_{-1}+k_2)[ES]$ and $d[P]/dt=k_2[ES]$. With $[E]=E_T-[ES]$, the QSSA sets $d[ES]/dt=0$: $k_1(E_T-[ES])[S]=(k_{-1}+k_2)[ES]$. Solving gives $[ES]=\frac{E_T[S]}{(k_{-1}+k_2)/k_1+[S]}$. Define $K_m=\frac{k_{-1}+k_2}{k_1}$ and $V_{\max}=k_2E_T$. Then $[ES]=\frac{E_T[S]}{K_m+[S]}$ and velocity is $v=k_2[ES]=\frac{V_{\max}[S]}{K_m+[S]}$. The QSSA is valid when $E_T\ll [S]+K_m$, a standard enzyme excess condition.

## Velocity law and substrate saturation

The Michaelis-Menten velocity is $v(S)=\frac{V_{\max}S}{K_m+S}$ for $S\ge 0$. At $S=0$ velocity is zero. As $S\to\infty$ the denominator is dominated by $S$ and $v\to V_{\max}$, so the reaction saturates because all enzyme is in the complex form. At $S=K_m$ velocity is $V_{\max}/2$, which defines the Michaelis constant operationally. When $S\ll K_m$, $v\approx \frac{V_{\max}}{K_m}S$, first-order in substrate; when $S\gg K_m$, $v\approx V_{\max}$, zero-order in substrate. The initial slope at low substrate is $V_{\max}/K_m$, a measure of catalytic efficiency.

## Inverting the velocity law for Km

Given a measured velocity $v$ at known substrate $S$ and known $V_{\max}$, solve $v=\frac{V_{\max}S}{K_m+S}$ for $K_m$. Multiplying gives $vK_m+vS=V_{\max}S$, so $vK_m=(V_{\max}-v)S$ and $K_m=S\left(\frac{V_{\max}}{v}-1\right)$. This inversion requires $0<v<V_{\max}$: if $v=V_{\max}$ the measurement saturates and cannot identify $K_m$, while if $v>V_{\max}$ the data are inconsistent with the model. For a desired fraction $f=v/V_{\max}\in(0,1)$ the required substrate is $S=K_m\frac{f}{1-f}$, which diverges as $f\to 1$.

## Worked example

Suppose $V_{\max}=120$ units per minute, $K_m=4$ mM and $S=12$ mM. Then $v=\frac{120\cdot 12}{4+12}=\frac{1440}{16}=90$ units per minute, which is 75 percent of $V_{\max}$. Conversely, to operate at 60 percent of $V_{\max}$ the required substrate is $S=K_m\cdot\frac{0.6}{0.4}=4\cdot 1.5=6$ mM. If an experiment measures $v=80$ at $S=12$ with $V_{\max}=120$, the inferred $K_m=12(120/80-1)=12\cdot 0.5=6$ mM. At $S=0.4$ mM, well below $K_m=4$, the velocity is $120\cdot 0.4/4.4\approx 10.91$, close to the linear estimate $(V_{\max}/K_m)S=30\cdot 0.4=12$.

## Counterexample and limitations

The Michaelis-Menten law assumes a single substrate, no cooperativity, irreversible product formation and rapid QSSA. If substrate is depleted substantially during the measurement or enzyme concentration is comparable to substrate, the QSSA fails and the full mass-action system with $E_T$ must be solved. If an enzyme has multiple subunits with cooperative binding, the velocity curve is sigmoidal and a Hill function fits better than a hyperbola. Product inhibition or reversible product formation also requires additional terms. Finally, the initial velocity must be measured before product accumulates, because $v$ is not constant as substrate falls.

### Common mistake

Students often call $K_m$ the substrate concentration at which velocity is maximal; it is the concentration at half-maximal velocity $V_{\max}/2$. Another error is to write $v=V_{\max}S/(K_m+S)$ with $S$ as a percentage or with $K_m$ in mg instead of matching concentration units. When inverting for $K_m$, they may use $K_m=S(v/V_{\max}-1)$ and obtain a negative value from a sign error; the correct expression is $K_m=S(V_{\max}/v-1)$.

## Related concepts

This lesson builds on mass-action kinetics and the quasi-steady-state approximation. It leads to enzyme inhibition, Hill cooperativity and chemostat models.
