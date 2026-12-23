# Aproximação normal da binomial

Uma contagem binomial pode ser aproximada por uma distribuição normal quando o número esperado de sucessos e de fracassos é suficientemente grande. A aproximação transforma uma soma de muitas tentativas em um cálculo normal familiar.

## Quando uma binomial se parece com uma normal

Se $X$ é binomial com $n$ tentativas e probabilidade de sucesso $p$, então

$$\mu = np, \qquad \sigma^2 = np(1-p).$$

A aproximação normal é razoável quando $np$ e $n(1-p)$ são ambos pelo menos cerca de 10. Contagens esperadas pequenas produzem uma distribuição assimétrica que uma curva normal ajusta mal.

## A correção de continuidade

Uma contagem binomial assume valores inteiros, enquanto uma variável normal é contínua. Para aproximar $P(X \le k)$, use a fronteira $k + 0{,}5$:

$$z = \frac{k + 0{,}5 - np}{\sqrt{np(1-p)}}.$$

Para $P(X \ge k)$, use $k - 0{,}5$. O deslocamento de meia unidade é a correção de continuidade.

## Precisão da aproximação

A aproximação melhora à medida que $n$ cresce e que $p$ se afasta de 0 e de 1. Ela é mais fraca nas caudas, onde as probabilidades binomiais exatas podem diferir de forma perceptível.

Quando uma resposta exata é necessária, calcule a soma binomial diretamente. Use a aproximação normal pela rapidez e pela conexão com o teorema central do limite.
