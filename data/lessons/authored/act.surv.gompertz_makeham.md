# Gompertz and Makeham mortality laws

Gompertz and Makeham laws are parametric mortality models that represent the exponential rise of mortality with age. Gompertz proposed a hazard proportional to an exponential function of age, and Makeham added a constant background hazard to capture accidental mortality. Their parameters can be estimated by linearizing log mortality, and their closed-form survival integrals make them useful for both pedagogy and actuarial modeling.

## Gompertz force of mortality B c to the x

The Gompertz law sets $\mu(y)=Bc^y$ with $B>0$ and $c>1$. The parameter $B$ controls the overall level of senescent mortality at age zero, while $c$ is the annual growth factor of the hazard. Because $\ln\mu(y)=\ln B+(\ln c)y$, a plot of log force against age is a straight line with intercept $\ln B$ and slope $\ln c$; two observed forces at distinct ages determine $B$ and $c$ exactly. For $B=0.0004$ and $c=1.1$, the hazard at age 50 is $0.0004(1.1^{50})\approx0.04696$ per year.

## Makeham force with constant background A

The Makeham law adds a constant background term, $\mu(y)=A+Bc^y$ with $A\ge0$, $B>0$ and $c>1$. The constant $A$ shifts the log-mortality curve upward without changing its slope, which improves fit at young and middle adult ages where accident and non-senescent causes contribute. To estimate Makeham parameters from three ages, subtract consecutive hazards to eliminate $A$: if $\mu(y_2)-\mu(y_1)=B c^{y_1}(c^{d}-1)$ and $\mu(y_3)-\mu(y_2)=B c^{y_2}(c^{d}-1)$ for equal spacing $d$, their ratio is $c^d$. Thus $c$ comes from hazard differences, $B$ from one difference and then $A$ from one level.

## Gompertz survival over an age interval

Integrating the hazard gives closed-form survival functions. For Gompertz, $\int_0^x Bc^y\,dy=B(c^x-1)/\ln c$, so $S(x)=\exp(-B(c^x-1)/\ln c)$. Survival from age $x$ for $t$ years is $\exp(-Bc^x(c^t-1)/\ln c)$, because the integral over $[x,x+t]$ is $Bc^x(c^t-1)/\ln c$. For Makeham the cumulative hazard adds $Ax$ to the Gompertz integral, giving $S(x)=\exp(-Ax-B(c^x-1)/\ln c)$. These expressions are valid for $c>1$ and $B\ge0$, and reduce to exponential survival when $B=0$ in the Makeham family.

## Definition and notation

The Gompertz force of mortality is $\mu(y)=Bc^y$ for constants $B>0$ and $c>1$ on ages $y\ge0$. The Makeham force is $\mu(y)=A+Bc^y$ with $A\ge0$ and the same restrictions on $B$ and $c$. Survival over an interval $[x,x+t]$ is $\exp(-\int_x^{x+t}\mu(y)\,dy)$, which for Gompertz equals $\exp(-Bc^x(c^t-1)/\ln c)$ and for Makeham multiplies this by $\exp(-At)$.

## Assumptions and scope

- The hazard is deterministic and continuous in age, with $c>1$ describing increasing senescent mortality.
- The parameters $A,B,c$ are constants on the modeled age range; no cohort, period or selection variation is represented.
- The survival function uses the cumulative hazard from birth, so applying $S(x)$ requires a boundary value consistent with the same parameters.
- The models are valid only while the hazard remains finite and the exponential growth does not create numerical overflow beyond the intended age range.

## Derivation

For Gompertz, $\int c^y\,dy=c^y/\ln c$, so $\int_0^x Bc^y\,dy=B(c^x-1)/\ln c$ and $S(x)=e^{-H(x)}$. Over an interval the same antiderivative gives $\int_x^{x+t}Bc^y\,dy=B(c^{x+t}-c^x)/\ln c=Bc^x(c^t-1)/\ln c$. Dividing $S(x+t)$ by $S(x)$ cancels the $B/\ln c$ term and leaves $\exp(-Bc^x(c^t-1)/\ln c)$. For Makeham, $\int_0^x(A+Bc^y)\,dy=Ax+B(c^x-1)/\ln c$, so survival is the Gompertz survival times $e^{-Ax}$, and interval survival similarly multiplies by $e^{-At}$.

## Worked example

Take a Gompertz law with $B=0.0004$ and $c=1.1$. First $1.1^{50}\approx117.39085$, so $\mu(50)=0.0004(117.39085)=0.046956$ per year. Over the next 10 years $1.1^{10}\approx2.593742$, so $c^{10}-1=1.593742$ and the cumulative hazard is $0.046956(1.593742)/\ln(1.1)=0.046956(16.7210)=0.7851$. Thus ${}_{10}p_{50}=e^{-0.7851}=0.4561$. If instead a Makeham law has $A=0.002$ with the same $B$ and $c$, then $\mu(50)=0.002+0.046956=0.048956$, and ten-year survival becomes $e^{-0.7851-0.002(10)}=e^{-0.8051}=0.4470$.

## Counterexample

Extrapolating a Gompertz fit to very old ages can produce hazards that exceed one or make survival numerically indistinguishable from zero, even though the formula remains algebraic. For example with $c=1.15$ and $B=0.001$, at age 90 the hazard is $0.001(1.15^{90})\approx0.001(292000)=292$ per year, which is absurd as a realistic annual risk and shows the model is a local empirical law rather than a universal biological description. Similarly, fitting Makeham with a negative $A$ to data at middle ages can produce a negative force at young ages, violating the nonnegativity required for a valid hazard.

## Common mistake

A common algebraic slip is to write $S(x)=\exp(-Bc^x/\ln c)$ and forget the $-B/\ln c$ term from integrating at the lower endpoint, which makes $S(0)\ne1$. Another frequent error is estimating $\ln c$ from the ratio of two hazards rather than from the log difference: $\mu(y_2)/\mu(y_1)=c^{y_2-y_1}$, so $\ln(\mu(y_2)/\mu(y_1))=(y_2-y_1)\ln c$. Confusing the growth factor $c$ with the slope $\ln c$ in the exponent of survival produces a hazard with the wrong growth rate.

## Related concepts

This lesson builds on Force of mortality and hazard integration. It provides the foundation for De Moivre and Weibull survival models.
