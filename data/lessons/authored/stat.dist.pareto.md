# A distribuição de Pareto

Uma distribuição de Pareto descreve uma quantidade positiva cuja cauda decai como uma potência do valor, de modo que uma pequena parcela dos casos pode concentrar uma grande parcela do total.

## O índice de cauda

A função de sobrevivência é \(S(x) = (x_m/x)^\alpha\) para x pelo menos o mínimo \(x_m\), com índice de cauda \(\alpha\). Valores pequenos de \(\alpha\) significam caudas pesadas. Com \(x_m\) de 1000 e \(\alpha\) de 2, a sobrevivência além de 2000 é \((1/2)^2 = 0,25\), então um quarto dos casos ultrapassa o dobro do mínimo.

## A média

A média é \(\alpha x_m/(\alpha-1)\); ela existe apenas quando \(\alpha\) é maior que 1. Com \(\alpha\) de 2 e \(x_m\) de 1000, a média é 2000, o dobro do mínimo. À medida que \(\alpha\) se aproxima de 1, a média cresce sem limite; em 1 ou abaixo de 1 não há média finita alguma. Perto dessa fronteira, a média amostral vagueia sem se estabilizar.

## Um exemplo resolvido

Suponha que rendas acima de 20.000 sigam uma cauda de Pareto com \(\alpha=1,5\). A média da cauda é \(1,5 \times 20000/0,5 = 60000\). A parcela detida por aqueles acima de 80.000 é \(4^{1-1,5} = 4^{-0,5} = 0,5\), então metade da renda da cauda está com o quarto superior.

Uma cauda de lei de potência é uma afirmação sobre proporções relativas; ela permanece verdadeira quando as unidades mudam.
