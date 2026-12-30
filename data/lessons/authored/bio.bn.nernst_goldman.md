# Membrane potential, Nernst and Goldman equations

Cell membranes separate charged ions and are selectively permeable. At equilibrium the electrical force balancing the chemical gradient of a single ion gives the Nernst potential. When several ions are permeable simultaneously, the steady membrane voltage is a permeability-weighted compromise given by the Goldman-Hodgkin-Katz equation. These equations relate concentration gradients and permeabilities to resting and action potentials.

## Model assumptions

Consider a membrane separating intracellular and extracellular compartments at absolute temperature $T$. Let $R$ be the gas constant and $F$ Faraday's constant, so $RT/F\approx 26.7$ mV at $T\approx 310$ K. For an ion of valence $z$ and concentrations $[X]_{out}$ and $[X]_{in}$ in the same units, the Nernst potential is $E_X=\frac{RT}{zF}\ln\frac{[X]_{out}}{[X]_{in}}$. The Goldman-Hodgkin-Katz voltage assumes a constant electric field across a thin membrane, independent ion movement and steady zero net current. Only monovalent ions are included in the simplest two-ion version: $V=\frac{RT}{F}\ln\frac{P_{Na}[Na]_{out}+P_K[K]_{out}}{P_{Na}[Na]_{in}+P_K[K]_{in}}$, where $P$ denotes membrane permeability.

## Derivation

### Nernst equilibrium potential

At electrochemical equilibrium the net flux of ion $X$ is zero. The chemical potential difference $RT\ln([X]_{out}/[X]_{in})$ is balanced by the electrical work $zFV$, giving $zFV=RT\ln([X]_{out}/[X]_{in})$ and $E_X=\frac{RT}{zF}\ln([X]_{out}/[X]_{in})$. For a monovalent cation with $z=1$ at 310 K, $E_X=26.7\ln([X]_{out}/[X]_{in})$ mV. If extracellular concentration exceeds intracellular, the logarithm is positive and the equilibrium potential is positive inside relative to outside. Equal concentrations give zero potential. For a divalent ion $z=2$ the denominator doubles, so the potential is half the monovalent value for the same concentration ratio. For an anion $z=-1$ the sign reverses and the same logarithm changes sign.

## Goldman-Hodgkin-Katz voltage

When sodium and potassium are both permeant the steady voltage is not either Nernst potential but a permeability-weighted average. The GHK equation for two monovalent cations is $V=\frac{RT}{F}\ln\frac{P_{Na}[Na]_{out}+P_K[K]_{out}}{P_{Na}[Na]_{in}+P_K[K]_{in}}$. At $T\approx 310$ K this is $V=26.7\ln\frac{P_{Na}[Na]_{out}+P_K[K]_{out}}{P_{Na}[Na]_{in}+P_K[K]_{in}}$ mV. If $P_{Na}=0$ the formula reduces to the potassium Nernst potential $\frac{RT}{F}\ln([K]_{out}/[K]_{in})$. If $P_K=0$ it reduces to sodium Nernst. If both permeabilities are equal the numerator and denominator are combined concentrations and the voltage is a log ratio of total weighted concentrations. Increasing potassium permeability pulls the voltage toward $E_K$; increasing sodium permeability pulls it toward $E_{Na}$.

## Divalent ions and resting membrane potential

The Nernst formula generalizes to any valence $z$ by dividing by $z$. For calcium $z=2$ and $E_{Ca}=\frac{RT}{2F}\ln([Ca]_{out}/[Ca]_{in})$. Because intracellular calcium is typically much lower than extracellular calcium, the logarithm is large and positive, giving a strongly positive calcium equilibrium potential. In the resting membrane of a typical neuron sodium permeability is small while potassium permeability dominates, so the resting potential lies near but not exactly at $E_K$, with a small depolarizing contribution from sodium. The GHK voltage is a steady-state zero-current condition, not an equilibrium for each ion separately; ions continue to leak and active pumps maintain the concentration gradients that the GHK formula treats as fixed.

## Worked example

At 310 K, if potassium is 5 mM outside and 150 mM inside, then $E_K=26.7\ln(5/150)=26.7\ln(0.03333)\approx 26.7(-3.401)=-90.81$ mV. If calcium is 2 mM outside and 0.0001 mM inside with $z=2$, then $E_{Ca}=(26.7/2)\ln(2/0.0001)=13.35\ln(20000)\approx 13.35\cdot 9.903=132.2$ mV. For sodium with $[Na]_{out}=145$ mM, $[Na]_{in}=12$ mM, $P_{Na}=1$, $P_K=20$ and $[K]_{out}=5$ mM, $[K]_{in}=150$ mM, the GHK numerator is $1\cdot 145+20\cdot 5=245$ and the denominator is $1\cdot 12+20\cdot 150=3012$, so $V=26.7\ln(245/3012)=26.7\ln(0.08134)\approx 26.7(-2.509)\approx -67.0$ mV.

## Counterexample and limitations

The Nernst equation applies to a single permeant ion when the membrane is at equilibrium for that ion; at a living resting potential many ions leak simultaneously so the membrane voltage is not equal to $E_K$ or $E_{Na}$. GHK assumes a constant electric field and independent ion fluxes, which fails for multi-ion channels and active transport. The validity range requires positive concentrations and a positive log argument in GHK because permeabilities and concentrations are nonnegative with at least one positive term. If active pumps are blocked, gradients run down and G-H-K predictions change with time. Finally, temperature appears through $RT/F$; using 26.7 mV without stating 310 K gives only an approximation at that temperature.

### Common mistake

Students often plug $[K]_{in}/[K]_{out}$ instead of out over in, reversing the sign of the Nernst potential. Another mistake is to use the Nernst equation with $z=1$ for calcium; divalent ions require dividing by 2. When applying GHK, they sometimes add permeabilities in the denominator incorrectly or multiply concentrations by permeabilities only in the numerator; both numerator and denominator are permeability-weighted sums. Finally, they may claim the resting potential is at equilibrium for every ion, but only the net current is zero in steady state.

## Related concepts

This lesson builds on chemical potential and electric potential. It leads to the Hodgkin-Huxley action potential, ion channel selectivity and membrane biophysics.
