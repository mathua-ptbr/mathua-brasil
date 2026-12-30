# Arbitrage pricing theory and linear factor models

Arbitrage pricing theory prices assets through linear factor exposures rather than through a single market portfolio. If many assets are driven by a small number of common factors, then well-diversified portfolios with the same factor sensitivities must earn the same expected return, otherwise a zero-cost arbitrage portfolio can be constructed.

## Arbitrage pricing theory and factor models: definition and assumptions

A $K$-factor linear return model writes asset returns as
$$R_i=a_i+\sum_{k=1}^{K}\beta_{ik}F_k+\varepsilon_i,$$
where $F_k$ are common factor realizations, $\beta_{ik}$ are factor loadings and $\varepsilon_i$ is an idiosyncratic shock with $E[\varepsilon_i]=0$ and negligible exposure in a well-diversified portfolio. Arbitrage pricing theory implies that expected returns of well-diversified portfolios satisfy
$$E[R_i]=r_f+\sum_{k=1}^{K}\beta_{ik}\lambda_k,$$
where $\lambda_k$ is the risk premium per unit of factor $k$. For a portfolio with weights $w_i$, factor betas are linear, $\beta_{p,k}=\sum_i w_i\beta_{ik}$, and the expected return is the same weighted combination. A factor-neutral portfolio has $\sum_i w_i\beta_{ik}=0$ for every factor. The derivation assumes no arbitrage, a linear factor structure, a small number of factors relative to the number of assets and well-diversified portfolios; it does not require the single market factor of CAPM and it does not pin down the idiosyncratic intercept $a_i$ of an individual security.

## Arbitrage pricing theory and factor models: derivation and core formulas

Construct $K$ factor-mimicking portfolios that each have exposure one to one factor and zero to the others. Any well-diversified portfolio can be written as a combination of the risk-free asset and these $K$ factor portfolios using its beta vector. Suppose two such combinations had different expected returns but identical factor exposures. Short the expensive portfolio and buy the cheap one: the position has zero net cost, zero factor exposure, and idiosyncratic risk diversified to nearly zero across many assets, leaving a positive expected payoff with vanishing risk, which is an arbitrage. No-arbitrage therefore forces expected return to be linear in the beta vector, giving the APT pricing equation. For a two-asset factor-neutral position, solving $w_A\beta_A+(1-w_A)\beta_B=0$ gives $w_A=-\beta_B/(\beta_A-\beta_B)$.

## Arbitrage pricing theory and factor models: worked example and boundary cases

Suppose the risk-free rate is 2 percent and two factor risk premiums are 4 percent and 3 percent. An asset with exposures $\beta_1=1.2$ and $\beta_2=0.5$ has APT expected return
$$E[R]=2+1.2(4)+0.5(3)=8.30\text{ percent}.$$
For a factor-neutral portfolio using two assets with betas 1.5 and 0.5,
$$w_A(1.5)+(1-w_A)(0.5)=0,$$
so $w_A=-0.5/1.0=-0.50$. The investor shorts 50 percent of the portfolio in asset A and holds 150 percent in asset B, giving zero net factor exposure. As boundary checks, an asset with zero beta on all factors earns the risk-free rate, and a single-factor APT with the market as the only factor reduces to the CAPM expected return equation.

## Counterexample and common pitfalls

The claim that APT determines an expected return for every individual asset is false. APT constrains well-diversified portfolios whose idiosyncratic risk has been diversified away; an individual asset can have a nonzero idiosyncratic expected component $a_i$ not tied to its factor betas. For example, a stock with beta zero to all factors can have an expected return above the risk-free rate if its idiosyncratic news has positive mean, without creating an arbitrage because a single name still carries undiversifiable idiosyncratic risk. The example respects a linear factor model and shows why APT is weaker than a complete asset-pricing formula for arbitrary securities.

### Common mistake

A common misconception is that a factor model must have exactly one factor or that APT betas are the same as CAPM market beta. Multifactor models include terms such as size, value, momentum or credit factors, and the APT equation requires one risk premium per factor. Another mistake is to assume a factor-neutral portfolio has zero expected return; neutrality removes factor exposure but the risk-free and any mispricing components remain, and the weights must sum to one for a fully invested portfolio.

## Related concepts

This lesson builds on the capital asset pricing model, covariance and linear algebra rank. It underlies empirical multifactor models, factor-mimicking portfolios, performance attribution and factor-neutral hedging, and it connects to the portfolio variance decomposition in risk-parity analysis.
