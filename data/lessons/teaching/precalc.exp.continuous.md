# Capitalização contínua

**Capitalização contínua:** a uma taxa nominal anual $r$, um capital inicial $P$ cresce para $A = P e^{rt}$ após $t$ anos. É o limite de $P(1+r/n)^{nt}$ quando o número de períodos de capitalização $n$ cresce sem limite.

## O limite da capitalização mais frequente

Capitalizar com mais frequência aumenta a taxa efetiva, mas os aumentos diminuem: mensal é ligeiramente melhor que trimestral, diária ligeiramente melhor que mensal, e a sequência converge. O limite é a exponencial $e^{rt}$, em que $e$ é a base que faz a taxa de crescimento ser exatamente $r$ em cada instante.

## Resolvido: duplicação com capitalização contínua

1. Comece com $P = 1000$ e $r = 0{,}05$.
2. O montante é $A(t) = 1000 e^{0{,}05t}$.
3. Em $t = 0$ o montante é 1000; em $t = 10$ é $1000 e^{0{,}5} \approx 1648{,}72$.

## Por que o e aparece

O limite $\lim_{n\to\infty}(1+r/n)^n = e^r$ é a definição da exponencial disfarçada. Para a mesma taxa nominal, a capitalização contínua fornece o maior montante, então a capitalização anual é um limite inferior e a capitalização contínua é o limite superior. Na prática, a diferença é pequena para taxas modestas, mas é a fórmula limpa para o crescimento em cada instante.
