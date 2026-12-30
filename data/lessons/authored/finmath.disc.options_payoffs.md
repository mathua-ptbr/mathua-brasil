# Payoffs e combinações de opções de compra e de venda

O payoff de uma opção no vencimento é uma função linear por partes do preço do ativo subjacente. Uma opção de compra comprada (posição comprada) se beneficia de preços acima do preço de exercício, uma opção de venda comprada se beneficia de preços abaixo do preço de exercício, e combinações como straddles somam várias posições de opções para moldar o perfil de payoff. O lucro da opção subtrai o prêmio pago do payoff no vencimento.

## Payoffs de opções de compra e de venda: definição e hipóteses

Seja $S_T>0$ o preço do ativo subjacente no vencimento $T$ e $K>0$ o preço de exercício. O payoff de uma opção de compra europeia por unidade do ativo subjacente é
$$\Pi_{\text{call}}=\max(S_T-K,0),$$
e o payoff de uma opção de venda europeia é
$$\Pi_{\text{put}}=\max(K-S_T,0).$$
Um straddle comprado mantém uma opção de compra e uma opção de venda com o mesmo preço de exercício e vencimento, de modo que seu payoff é $|S_T-K|$. Uma posição vendida inverte o sinal do payoff e pode gerar payoffs negativos; uma opção de compra vendida tem perda ilimitada à medida que $S_T$ aumenta. O lucro difere do payoff pelo prêmio da opção: uma opção de compra comprada por um prêmio $c$ tem lucro $\max(S_T-K,0)-c$. As fórmulas se aplicam no vencimento, após a determinação de todos os pagamentos contratuais, antes de impostos e custos de transação, e supõem que a opção é europeia, de modo que não pode ser exercida antecipadamente. Em $S_T=K$, tanto a opção de compra quanto a de venda pagam zero; para $S_T>K$, a opção de venda está fora do dinheiro e, para $S_T<K$, a opção de compra está fora do dinheiro.

## Payoffs de opções de compra e de venda: dedução e fórmulas principais

Como o payoff de uma opção de compra é igual a zero abaixo de $K$ e $S_T-K$ acima de $K$, ele pode ser escrito como $(S_T-K)^+$ e é contínuo e linear por partes, com um vértice em $K$. O payoff da opção de venda é $(K-S_T)^+$, também não negativo e linear por partes. Somar uma opção de compra comprada e uma opção de venda comprada com o mesmo preço de exercício dá $(S_T-K)^++(K-S_T)^+=|S_T-K|$, um payoff em forma de V simétrico em torno do preço de exercício. Combinações mais complexas são construídas somando essas funções lineares por partes com sinais positivos ou negativos. Um payoff comprado é limitado inferiormente por zero, mas uma posição vendida tem o sinal invertido, de modo que o payoff de uma opção de compra vendida é $-(S_T-K)^+$ e tende a $-\infty$ à medida que $S_T$ cresce.

## Payoffs de opções de compra e de venda: exemplo resolvido e casos-limite

Suponha que, no vencimento, a ação seja negociada a 110 dólares e o preço de exercício da opção seja 100 dólares. O payoff da opção de compra é $\max(110-100,0)=10,00$ dólares e o payoff da opção de venda é $\max(100-110,0)=0$ dólares. Um straddle comprado com esse preço de exercício, portanto, paga $10,00+0=10,00$ dólares. Se o prêmio da opção de compra foi de 4 dólares, o lucro do comprador da opção de compra é $10,00-4=6,00$ dólares, enquanto o payoff exclui o prêmio. No caso-limite $S_T=K$, ambos os payoffs das opções são zero e um straddle comprado vence sem valor; quando $S_T=90$, a opção de compra paga zero e a opção de venda paga 10 dólares, de modo que o straddle ainda paga 10 dólares.

## Contraexemplo e armadilhas comuns

A afirmação de que o payoff de uma opção de compra comprada pode ser negativo é falsa. Como o payoff é $\max(S_T-K,0)$, ele nunca é inferior a zero para qualquer $S_T$; o que pode ser negativo é o lucro após subtrair um prêmio positivo, como quando $S_T=100$, $K=100$ e o prêmio foi de 4 dólares, resultando em payoff 0 e lucro $-4$ dólares. A distinção entre payoff e lucro resolve a confusão sem violar a característica de responsabilidade limitada e não negativa de uma posição comprada em opção.

### Erro comum

Um erro comum é calcular o payoff de uma opção como $S_T-K$ mesmo quando essa quantidade é negativa, o que transforma uma opção comprada em uma obrigação semelhante a um contrato a termo. Outro erro é confundir payoff com lucro e omitir o prêmio, ou esquecer que lançar uma opção inverte o sinal e cria obrigações de margem. Para combinações, verifique cada perna separadamente e depois some, atentando para se cada perna é comprada ou vendida e para se os preços de exercício são diferentes.

## Conceitos relacionados

Esta aula se baseia em contratos a termo e introduz as funções de payoff de opções necessárias para a paridade put-call, a precificação binomial e a fórmula de Black-Scholes. Ela também prepara para combinações de opções, como spreads, strangles e covered calls usadas em hedge.
