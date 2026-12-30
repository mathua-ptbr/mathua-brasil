# Cooperative binding and the Hill function

When multiple ligand molecules bind to a macromolecule with positive cooperativity, binding becomes steeper than a simple hyperbola. The Hill function is a phenomenological rectangular hyperbola in ligand raised to a power. It describes the fraction of occupied sites as a function of ligand concentration and introduces the Hill coefficient as a measure of cooperativity and ultrasensitivity.

## Model assumptions

Let $S\ge 0$ be ligand or substrate concentration. The Hill binding function is $\theta(S)=\frac{S^n}{K_d^n+S^n}$ where $K_d>0$ is the apparent dissociation constant giving half saturation and $n>0$ is the Hill coefficient. For real cooperative binding $n$ is usually between one and the number of binding sites, but as a mathematical model any positive $n$ is allowed. The function is a normalized occupancy between zero and one, with $n=1$ recovering Michaelis-Menten-like hyperbolic binding. The model is equilibrium, assumes no binding-site heterogeneity beyond the Hill exponent and neglects finite-sample fluctuations.

## Hill binding function

For $S\ge 0$ the Hill occupancy is $\theta(S)=\frac{S^n}{K_d^n+S^n}$. At $S=0$ occupancy is zero; as $S\to\infty$ occupancy approaches one. At $S=K_d$ we have $S^n=K_d^n$ and $\theta=1/2$ for every $n>0$, so $K_d$ is the half-saturation constant. For $n=1$ the formula reduces to $\theta=S/(K_d+S)$, a rectangular hyperbola. For $n>1$ the curve is sigmoidal in a log-concentration plot: shallow at low $S$, steep around $K_d$ and saturating at high $S$. For $n<1$ the curve is flatter than hyperbolic and represents negative cooperativity or site heterogeneity. The denominator $K_d^n+S^n$ is never zero for $K_d>0$ and $S\ge 0$.

## Derivation

### Half-saturation and Hill coefficient

To find the substrate giving a fraction $f\in(0,1)$ of occupancy solve $f=\frac{S^n}{K_d^n+S^n}$. Rearranging gives $fK_d^n+fS^n=S^n$, so $S^n=fK_d^n/(1-f)$ and $S=K_d\left(\frac{f}{1-f}\right)^{1/n}$. This confirms $S=K_d$ at $f=1/2$. In a logarithmic plot define $x=\ln(S/K_d)$ and $y=\ln(\theta/(1-\theta))$. Since $\theta/(1-\theta)=(S/K_d)^n$, we get $y=nx$. The Hill coefficient $n$ is therefore the slope of the logit-log plot, and a steeper slope indicates sharper switching over a narrower concentration range. In practice apparent Hill coefficients can be fitted from data even when the underlying mechanism is not simple independent sites.

## Logarithmic sensitivity and ultrasensitivity

The local logarithmic sensitivity is $\frac{d\ln\theta}{d\ln S}$. Differentiate $\theta=\frac{S^n}{K_d^n+S^n}$ using the quotient rule: $\frac{d\theta}{dS}=\frac{n S^{n-1}K_d^n}{(K_d^n+S^n)^2}=\frac{n\theta(1-\theta)}{S}$. Multiplying by $S/\theta$ gives $\frac{d\ln\theta}{d\ln S}=n(1-\theta)$. At low occupancy $\theta\ll 1$ the sensitivity approaches $n$, meaning a fractional change in ligand produces an $n$-fold fractional change in occupancy. At half saturation $\theta=1/2$ the sensitivity is $n/2$. As occupancy saturates sensitivity falls to zero. This sensitivity amplification is the basis of ultrasensitive switches in signaling and gene regulation.

## Worked example

Take $S=9$, $K_d=3$ and $n=2$. Then $S^2=81$ and $K_d^2=9$, so $\theta=\frac{81}{9+81}=\frac{81}{90}=0.9$, or 90 percent occupancy. At $S=3=K_d$ occupancy is 50 percent. The sensitivity at $S=9$ is $\frac{d\ln\theta}{d\ln S}=n(1-\theta)=2(1-0.9)=0.2$, so near saturation occupancy responds weakly to further ligand. To achieve 80 percent occupancy with $K_d=3$ and $n=2$, solve $S=3\left(\frac{0.8}{0.2}\right)^{1/2}=3\sqrt{4}=6$. At 80 percent occupancy sensitivity is $2(0.2)=0.4$.

## Counterexample and limitations

The Hill function is a phenomenological fit; the Hill coefficient is not necessarily the number of binding sites. For a protein with four subunits the fitted exponent may be 1.5 or 3 depending on interactions. The model also assumes equilibrium and no dependence on time or ATP-driven transitions. For $n<1$ the formula still produces a curve with a well-defined $K_d$ but the apparent cooperativity is negative, which may arise from heterogeneous sites or multiple affinity states. Finally, the log-log slope $n$ applies to the Hill form only; a more detailed model with finite sites has a different exact binding polynomial, and fitting a Hill exponent over a limited concentration range can overestimate cooperativity.

### Common mistake

Students often think the Hill coefficient must equal the number of binding sites or call $K_d$ the ligand concentration at 90 percent occupancy. It is the half-saturation concentration for every $n$. Another error is to write $\theta=S^n/(K_d+S^n)$ without raising $K_d$ to the same power; that breaks the property $\theta(K_d)=1/2$. Finally, they may compute sensitivity as $n\theta$ instead of $n(1-\theta)$, which increases toward saturation rather than falling to zero.

## Related concepts

This lesson builds on Michaelis-Menten kinetics and logarithms. It leads to genetic switches, the repressilator and cooperative threshold responses in cell signaling.
