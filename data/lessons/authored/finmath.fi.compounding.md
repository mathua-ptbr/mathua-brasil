# Discrete and continuous compounding conventions

Interest-rate compounding converts a quoted nominal rate into a growth factor over a stated horizon. The compounding frequency changes the effective annual return even when the quoted nominal rate is unchanged, and continuous compounding is the limiting convention in which the frequency grows without bound.

## Discrete and continuous compounding: definition and assumptions

Let $P>0$ be the principal in dollars and let $r>-m$ be the nominal annual rate written as a decimal. For a compounding frequency $m\in\mathbb{Z}_{m\ge 1}$ and a horizon $t\ge 0$ in years, the periodic rate is $r/m$ and the number of periods is $mt$. The future value is
$$FV = P\left(1+\frac{r}{m}\right)^{mt}.$$
The effective annual rate $EAR$ is the annually compounded rate that produces the same one-year growth factor, so $1+EAR=(1+r/m)^m$ when $r\ne 0$. As $m\to\infty$ the convention becomes continuous compounding with $FV=Pe^{rt}$. At $t=0$ every convention gives $FV=P$, and a negative nominal rate must still satisfy $r>-m$ so that $1+r/m>0$.

## Discrete and continuous compounding: derivation and core formulas

Starting from one period of accumulation, one dollar grows to $1+r/m$. Repeating this $mt$ times multiplies the principal by $(1+r/m)^{mt}$, which proves the discrete future-value formula. Setting $t=1$ gives the effective annual factor $(1+r/m)^m$. To pass to the limit, write
$$\left(1+\frac{r}{m}\right)^{mt}=\left[\left(1+\frac{r}{m}\right)^{m}\right]^t.$$
The inner bracket tends to $e^r$ as $m\to\infty$, because the Euler limit is $\lim_{m\to\infty}(1+r/m)^m=e^r$. Therefore $FV\to Pe^{rt}$ and the continuous effective annual rate is $e^r-1$. The same algebra converts any quoted nominal rate to an effective rate at another frequency.

## Discrete and continuous compounding: worked example and boundary cases

Take $P=1000$ dollars, nominal rate 6 percent, semiannual compounding ($m=2$) and $t=3$ years. The periodic rate is 0.03 and there are 6 periods, so
$$FV=1000(1.03)^6=1194.05\text{ dollars}.$$
The effective annual rate is $EAR=(1.03)^2-1=0.0609$, or 6.09 percent. By comparison, continuous compounding at the same nominal rate gives $1000e^{0.18}=1197.22$ dollars. The boundary cases confirm the formula: at $t=0$ all three conventions return 1000, and increasing $m$ raises the future value monotonically toward the continuous limit.

## Counterexample and common pitfalls

The statement that two accounts quoting the same nominal rate must grow identically is false. Compare 12 percent compounded once per year with 12 percent compounded monthly on 1000 dollars for one year. Annual compounding yields $1000(1.12)=1120$ dollars, while monthly compounding yields $1000(1.01)^{12}\approx 1126.83$ dollars. Both quotes are 12 percent nominal, yet the effective annual rates are 12.00 percent and approximately 12.68 percent. The counterexample satisfies all hypotheses of the discrete formula and isolates why the compounding frequency belongs in the quote.

### Common mistake

A frequent error is to use $r t$ as the exponent or to multiply $r$ by $t$ without dividing by $m$ inside the parentheses. Another error is to treat an effective annual rate as a nominal rate and compound it again. Always identify whether the quoted rate is nominal with frequency $m$ or effective annual, then write the growth factor $(1+r/m)^{mt}$ before substituting numbers.

## Related concepts

This lesson builds on derivatives of exponential and logarithmic functions and on Euler's number as a sequence limit. It supplies the discounting convention for present value, annuities and net present value, bond pricing, spot rates and the continuous-time cost-of-carry models in derivatives pricing.
