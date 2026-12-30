# Chemostat microbial growth and Monod kinetics

A chemostat is a well-mixed vessel with continuous inflow of fresh medium and outflow of culture. Microbes consume a limiting nutrient whose uptake follows Monod saturation kinetics. Washout occurs if the dilution rate exceeds the maximum specific growth rate; otherwise the vessel reaches a steady state with residual substrate and biomass determined by dilution, yield and kinetic parameters.

## Model assumptions

Let $S(t)\ge 0$ be limiting substrate concentration and $X(t)\ge 0$ be biomass concentration. Fresh medium enters at dilution rate $D>0$ with substrate concentration $S_0>0$, and culture leaves at the same rate so volume is constant. Growth uses Monod kinetics $\mu(S)=\mu_{\max}S/(K_s+S)$ with $\mu_{\max}>0$ and half-saturation constant $K_s>0$. Biomass yield $Y>0$ converts consumed substrate into biomass. The equations are $\dot S=D(S_0-S)-\frac{1}{Y}\mu(S)X$ and $\dot X=(\mu(S)-D)X$.

## Monod growth and chemostat balance

Microbial specific growth rate is $\mu(S)=\frac{\mu_{\max}S}{K_s+S}$. At $S=0$ growth is zero; at $S=K_s$ growth is $\mu_{\max}/2$; as $S\to\infty$ growth saturates at $\mu_{\max}$. Biomass changes according to $\dot X=(\mu(S)-D)X$, so at positive biomass steady state growth must equal dilution: $\mu(S^*)=D$. Substrate changes through inflow $DS_0$, outflow $DS$ and consumption $\mu(S)X/Y$. The nonnegative orthant is invariant because $S=0$ with $X>0$ gives $\dot S=DS_0>0$ and $X=0$ gives $\dot X=0$.

## Derivation

### Steady-state substrate and washout

Setting $\mu(S^*)=D$ gives $\frac{\mu_{\max}S^*}{K_s+S^*}=D$. Solving for $S^*$ yields $S^*=\frac{DK_s}{\mu_{\max}-D}$ when $D<\mu_{\max}$. As $D$ approaches $\mu_{\max}$ from below, residual substrate $S^*$ grows without bound, which means the dilution removes cells faster than they can grow and the culture washes out. For $D\ge\mu_{\max}$ the only nonnegative steady state has $X^*=0$ and $S^*=S_0$; this is the washout state. The residual substrate in the vessel is independent of inflow concentration $S_0$ when biomass is present, a useful experimental signature of chemostat control.

## Biomass yield and dilution rate

At positive steady state substitute $\mu(S^*)=D$ into the substrate equation: $0=D(S_0-S^*)-\frac{D}{Y}X^*$. Dividing by $D>0$ gives $X^*=Y(S_0-S^*)$. Thus biomass is proportional to substrate consumed with yield $Y$, and it decreases as dilution drives $S^*$ upward. If $S_0\le S^*$, the formula gives zero or negative biomass, which means no positive steady state is feasible at that dilution; in that case the culture washes out. Increasing dilution rate initially increases biomass production rate $DX^*$ but eventually lowers biomass concentration as cells are flushed. The maximum productivity occurs at an intermediate dilution rate below $\mu_{\max}$.

## Worked example

Let $\mu_{\max}=0.8$ per hour, $K_s=2$ mg/L, $D=0.4$ per hour, $S_0=20$ mg/L and $Y=0.5$. The residual substrate is $S^*=\frac{0.4\cdot 2}{0.8-0.4}=\frac{0.8}{0.4}=2$ mg/L. Biomass is $X^*=0.5(20-2)=9$ mg/L. The specific growth rate at $S=2$ is $\mu(2)=\frac{0.8\cdot 2}{2+2}=0.4$ per hour, matching $D$. If the dilution rate is raised to 0.6, then $S^*=\frac{0.6\cdot 2}{0.8-0.6}=6$ mg/L and $X^*=0.5(20-6)=7$ mg/L. At $D=0.8$ the denominator vanishes and washout occurs.

## Counterexample and limitations

At dilution rates at or above $\mu_{\max}$ the Monod equation $\mu(S)=D$ has no finite positive solution; using $S^*=DK_s/(\mu_{\max}-D)$ there gives a negative or infinite value that is meaningless. The model also ignores wall growth, multiple nutrients, maintenance energy and product inhibition. If $S_0<S^*$ the positive biomass formula becomes negative, so the physical steady state is washout at $X=0$ and $S=S_0$, not a negative concentration. Finally, a single limiting nutrient is assumed; co-limitation requires a different uptake law.

### Common mistake

Students often think higher dilution always means more biomass. In the model $X^*=Y(S_0-S^*)$ decreases as $D$ rises because residual substrate increases, though volumetric biomass production rate $DX^*$ can initially rise. Another mistake is to confuse Monod half-saturation $K_s$ with the residual substrate at $D=\mu_{\max}/2$: setting $D=\mu_{\max}/2$ gives $S^*=K_s$, which is a useful check but not a general identity. Finally, washout does not mean $S^*$ goes to zero; the vessel returns to feed concentration $S_0$ with no cells.

## Related concepts

This lesson builds on Holling Type II saturation and logistic-like resource dynamics. It connects to microbial ecology, bioprocess control and resource competition.
