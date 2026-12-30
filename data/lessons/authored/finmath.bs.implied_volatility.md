# Volatilidade implícita e o sorriso de volatilidade

A volatilidade implícita é a volatilidade de Black-Scholes que reproduz um preço de opção observado para um dado preço de exercício, vencimento, taxa e preço do ativo subjacente. Como o vega é positivo para opções europeias, o preço de Black-Scholes é crescente em relação à volatilidade e um valor implícito é único quando o preço de mercado está dentro dos limites de não arbitragem. Quando as volatilidades implícitas diferem entre preços de exercício e vencimentos, elas traçam um sorriso ou inclinação de volatilidade, em vez de um único parâmetro constante.

## Volatilidade implícita e o sorriso de volatilidade: definição e hipóteses

Seja $C^{\text{BS}}(S,K,T,r,\sigma)$ o preço de Black-Scholes de uma opção de compra europeia e $C^{\text{mkt}}$ um preço de mercado observado com os mesmos $S,K,T,r$. A volatilidade implícita $\sigma_{\text{imp}}>0$ resolve
$$C^{\text{BS}}(S,K,T,r,\sigma_{\text{imp}})=C^{\text{mkt}}.$$
Para uma opção de compra europeia com $S,K,T>0$ e $\sigma>0$, o vega é positivo, de modo que o preço de Black-Scholes é estritamente crescente em $\sigma$. Quando $\sigma\to 0$, o preço da opção de compra se aproxima do valor determinístico do payoff $\max(S-Ke^{-rT},0)$; quando $\sigma\to\infty$, aproxima-se de $S$. Portanto, uma volatilidade implícita existe e é única sempre que
$$\max(S-Ke^{-rT},0)<C^{\text{mkt}}<S,$$
e não existe solução se o preço de mercado violar esses limites. O método de Newton atualiza uma estimativa corrente $\sigma_0$ por
$$\sigma_{1}=\sigma_0-\frac{C^{\text{BS}}(\sigma_0)-C^{\text{mkt}}}{\nu(\sigma_0)},$$
onde $\nu=\partial C^{\text{BS}}/\partial\sigma=S\phi(d_1)\sqrt{T}$. O sorriso de volatilidade é o gráfico da volatilidade implícita em função do preço de exercício para um vencimento fixo, com a inclinação definida como a diferença entre as volatilidades implícitas de uma opção de venda e de uma opção de compra fora do dinheiro, e a borboleta como a média das volatilidades das asas menos a volatilidade no dinheiro. O método assume a estrutura da fórmula de Black-Scholes apenas como convenção de cotação; se o modelo verdadeiro tiver saltos, volatilidade estocástica ou fricções de negociação, a volatilidade implícita varia com o preço de exercício e o vencimento, em vez de ser constante.

## Volatilidade implícita e o sorriso de volatilidade: dedução e fórmulas centrais

Primeiro, mostre a monotonicidade. Derivar o preço da opção de compra em relação a $\sigma$ dá o vega $\nu=S\phi(d_1)\sqrt{T}>0$, de modo que, para $S,K,T,r$ fixos, o preço da opção de compra é estritamente crescente em $\sigma$. Seu limite quando $\sigma\downarrow0$ é o valor intrínseco descontado do payoff a termo, $e^{-rT}\max(Se^{rT}-K,0)=\max(S-Ke^{-rT},0)$, e seu limite quando $\sigma\to\infty$ é $S$, porque $N(d_1)\to1$ e $Ke^{-rT}N(d_2)\to0$. Por continuidade e monotonicidade estrita, todo preço de mercado estritamente entre esses limites tem exatamente uma volatilidade implícita. O método de Newton resolve $f(\sigma)=C^{\text{BS}}(\sigma)-C^{\text{mkt}}=0$ linearizando $f$ em torno de $\sigma_0$: $0\approx f(\sigma_0)+\nu(\sigma_0)(\sigma_1-\sigma_0)$, o que se rearranja para a fórmula de atualização. Repetir a atualização converge quadraticamente quando a estimativa inicial está próxima da raiz e o vega não é muito pequeno, embora opções muito fora do dinheiro com vega muito pequeno exijam delimitação ou salvaguardas de bissecção. Converter uma variação decimal de volatilidade para porcentagem multiplica por cem, de modo que uma atualização $\Delta\sigma$ em forma decimal corresponde a $100\Delta\sigma$ pontos percentuais.

## Volatilidade implícita e o sorriso de volatilidade: exemplo resolvido e casos-limite

Suponha que uma opção europeia tenha uma volatilidade inicial de Black-Scholes de 30 por cento, o preço de mercado exceda o preço do modelo em 0,70 dólares e o vega na volatilidade corrente seja de 35 dólares por unidade de volatilidade. Um passo de Newton dá
$$\sigma_1=30-100\times\frac{0,70}{35}=30-2=28,00\text{ por cento},$$
porque a atualização decimal $-0,70/35=-0,02$ corresponde a $-2$ pontos percentuais. Para um sorriso de volatilidade com volatilidade implícita de uma opção de venda de delta 25 igual a 25 por cento, volatilidade implícita no dinheiro de 20 por cento e volatilidade implícita de uma opção de compra de delta 25 igual a 18 por cento, a inclinação é
$$25-18=7,00\text{ pontos percentuais},$$
e a borboleta é
$$\frac{25+18}{2}-20=1,50\text{ pontos percentuais}.$$
No limite em que o preço de mercado é igual ao limite inferior $\max(S-Ke^{-rT},0)$, a volatilidade implícita tende a zero; quando o preço de mercado é igual a $S$, a volatilidade implícita diverge para infinito e nenhuma volatilidade finita de Black-Scholes o iguala. Quando as volatilidades implícitas de opções de venda e de compra são iguais e planas entre preços de exercício, a inclinação e a borboleta do sorriso são ambas zero.

## Contraexemplo e armadilhas comuns

A afirmação de que todo preço observado de opção europeia tem uma volatilidade implícita finita é falsa. Tome $S=100$, $K=100$, $r=5$ por cento e $T=1$, de modo que o limite inferior de não arbitragem é $100-100e^{-0,05}\approx 4,76$ dólares. Suponha que uma opção de compra seja negociada a 2 dólares, abaixo desse limite inferior. Mesmo quando $\sigma\to0$, o preço de Black-Scholes da opção de compra se aproxima de 4,76 dólares e aumenta com $\sigma$, de modo que nunca pode ser igual a 2 dólares; o próprio preço de mercado viola a paridade de não arbitragem e não existe volatilidade implícita finita. O exemplo satisfaz $S,K,T$ positivos e uma taxa válida, e isola um preço de mercado abaixo do limite inferior, em vez de uma insuficiência do método de Newton.

### Erro comum

Um erro comum é tratar a volatilidade implícita como uma previsão da volatilidade realizada futura ou como uma propriedade fixa da ação; ela é a volatilidade de entrada que faz um preço de modelo coincidir com uma cotação específica de opção, e varia entre preços de exercício e vencimentos. Outro erro é atualizar a volatilidade em unidades decimais enquanto ela é cotada em porcentagem, sem o fator de cem, como visto no método de Newton. Aplicar Newton cegamente quando o vega está próximo de zero ou o preço está fora dos limites de não arbitragem pode produzir estimativas de volatilidade negativas ou explosivas; delimite a raiz e verifique os limites primeiro. Por fim, calcular a média das volatilidades implícitas de opções de venda e de compra em preços de exercício diferentes sem igualar vencimento e convenção de delta mistura pontos do sorriso.

## Conceitos relacionados

Esta lição se baseia na fórmula fechada de Black-Scholes e no vega. Ela conduz ao sorriso e à inclinação de volatilidade observados nos mercados de opções, à volatilidade local e à equação de Dupire, a modelos de volatilidade estocástica como o de Heston e à calibração de parâmetros do modelo aos preços de opções de mercado.
