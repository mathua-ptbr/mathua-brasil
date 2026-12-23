# A Distribuição Binomial

**A distribuição binomial** conta sucessos em um número fixo de tentativas independentes com a mesma probabilidade de sucesso.

## Ensaios de Bernoulli

Um ensaio de Bernoulli tem dois resultados, geralmente chamados de sucesso e fracasso. Repita o ensaio $n$ vezes, de forma independente, com probabilidade de sucesso $p$ em cada tentativa. A variável aleatória $X$ registra o número total de sucessos. Seus valores possíveis são os números inteiros de 0 a $n$.

A ordem dos sucessos não importa para a contagem, mas ordens diferentes são resultados diferentes. Por exemplo, com três tentativas as sequências $SFF$, $FSF$ e $FFS$ produzem todas um sucesso, então a probabilidade de exatamente um sucesso é três vezes a probabilidade de qualquer uma das sequências.

## A fórmula da probabilidade binomial

O número de sequências com exatamente $k$ sucessos é o coeficiente binomial
$$\binom{n}{k} = \frac{n!}{k!(n-k)!}.$$
Cada uma dessas sequências tem probabilidade $p^k(1-p)^{n-k}$, logo
$$P(X=k) = \binom{n}{k} p^k(1-p)^{n-k}.$$
Para cinco tentativas com probabilidade de sucesso 0,4, a chance de exatamente dois sucessos é
$$\binom{5}{2}(0,4)^2(0,6)^3 = 10 \cdot 0,16 \cdot 0,216 = 0,3456.$$
Os coeficientes binomiais contabilizam todos os ordenamentos e as potências contabilizam os sucessos e os fracassos.

## Média e variância

O número médio de sucessos é $np$. A variância é $np(1-p)$, e o desvio padrão é a sua raiz quadrada. Essas fórmulas vêm da soma de $n$ variáveis de Bernoulli independentes, cada uma com média $p$ e variância $p(1-p)$.

A variância é maior quando $p=0,5$ e diminui em direção a zero conforme $p$ se aproxima de 0 ou 1. Uma contagem binomial é, portanto, mais previsível quando as tentativas são fortemente enviesadas e menos previsível quando sucesso e fracasso são igualmente prováveis.
