# Árvores binomiais de múltiplos passos e indução retroativa

Uma árvore binomial de múltiplos passos estende a replicação de um passo para muitas datas de negociação. Em cada nó, o valor da opção é calculado a partir da expectativa neutra ao risco descontada de seus dois filhos, partindo dos pagamentos terminais nas folhas. A indução retroativa lida com dependência de trajetória e exercício antecipado, e a parametrização de Cox-Ross-Rubinstein liga a árvore à volatilidade em tempo contínuo.

## Árvores binomiais de múltiplos passos e indução retroativa: definição e hipóteses

Seja uma árvore binomial com $n\ge 1$ passos ao longo do horizonte $T$, cada um de comprimento $\Delta t=T/n$. A cada passo o preço da ação sobe por um fator $u>1$ ou desce por um fator $d<1$ com $u d=1$ sob a convenção recombinate de Cox-Ross-Rubinstein. Uma escolha comum é
$$u=e^{\sigma\sqrt{\Delta t}},\qquad d=\frac{1}{u}=e^{-\sigma\sqrt{\Delta t}},$$
com volatilidade anual $\sigma>0$. A probabilidade neutra ao risco de um passo é
$$q=\frac{e^{r\Delta t}-d}{u-d}$$
para taxa capitalizada continuamente $r$, ou $q=((1+r\Delta t)-d)/(u-d)$ sob capitalização periódica simples. No nó terminal $j$ após $n$ passos o preço é $S_0 u^j d^{n-j}$. Para um derivativo europeu com pagamento terminal $g(S)$, o preço é a expectativa neutra ao risco descontada sobre todos os nós terminais,
$$V_0=\frac{1}{(1+r)^n}\sum_{j=0}^{n}\binom{n}{j}q^j(1-q)^{n-j}g(S_0u^jd^{n-j}),$$
e, de forma equivalente, o valor em qualquer nó é $V=(qV_u+(1-q)V_d)/(1+r)$ por indução retroativa. O modelo assume negociação sem fricções, mercados completos, volatilidade e taxa constantes, ausência de dividendos e $0<q<1$. Em $n=1$ ele se reduz ao modelo de um passo; quando $\Delta t\to 0$ com $\sigma$ fixo, o preço converge para o preço de Black-Scholes sob condições adequadas.

## Árvores binomiais de múltiplos passos e indução retroativa: dedução e fórmulas centrais

A indução retroativa começa no passo $n$, onde o valor da opção é igual ao seu pagamento $g(S)$. Para um nó no passo $n-1$, o valor da opção é o valor presente do pagamento esperado sob a probabilidade neutra ao risco $q$: $V=(qV_u+(1-q)V_d)/(1+r\Delta t)$. Repetir essa recursão das folhas de volta até a raiz calcula o preço no tempo zero sem enumerar separadamente todos os $2^n$ caminhos, porque a árvore recombina: um caminho de subida e depois descida e um caminho de descida e depois subida terminam no mesmo preço $S_0ud$. O fator de desconto por passo é $1/(1+r\Delta t)$, e aplicá-lo $n$ vezes produz $(1+r\Delta t)^{-n}$. O somatório binomial surge porque o número de movimentos de subida $j$ segue uma distribuição binomial com parâmetro $n$ e $q$, e cada nó com $j$ movimentos de subida tem multiplicidade $\binom{n}{j}$. Os fatores CRR são escolhidos de modo que o log-retorno por passo tenha média e variância que coincidem com o movimento browniano geométrico em primeira ordem: $\ln u$ e $\ln d$ são simétricos em torno de zero com magnitude $\sigma\sqrt{\Delta t}$.

## Árvores binomiais de múltiplos passos e indução retroativa: exemplo resolvido e casos-limite

Tome $S_0=100$, $u=1,2$, $d=0,9$, $r=5$ por cento, $K=100$ e dois passos com desconto por passo de 1,05. A probabilidade neutra ao risco permanece $q=(1,05-0,9)/(1,2-0,9)=0,5$. Os preços terminais da ação são $S_0u^2=144$, $S_0ud=108$ e $S_0d^2=81$, dando pagamentos de compra de 44,00, 8,00 e 0 reais. A indução retroativa no nó de subida dá 24,76 reais e no nó de descida dá 3,81 reais, então o valor na raiz é
$$C_0=\frac{0,524,76+0,53,81}{1,05}=13,61\text{ reais}.$$
A fórmula binomial direta dá o mesmo resultado: $(0,25\times 44+0,5\times 8+0,25\times 0)/1,05^2=13,61$. No caso-limite $n=1$ o somatório se reduz à fórmula de um passo, e quando a opção está muito fora do dinheiro todos os pagamentos terminais são zero e a árvore retorna zero.

## Contraexemplo e armadilhas comuns

Escolher parâmetros que violam os limites de não arbitragem quebra a interpretação de $q$ como probabilidade. Para $u=1,2$, $d=0,9$ e $r=25$ por cento por passo, $1+r=1,25>u$, então $q=(1,25-0,9)/(1,2-0,9)=1,1667>1$. A árvore atribuiria um peso de probabilidade negativo $1-q$ ao estado de descida e produziria preços sem sentido. Os parâmetros satisfazem $0<d<u$ e taxa positiva, mas falham $d<1+r<u$; um investidor pode investir no título de renda fixa financiado por uma venda a descoberto da ação para obter lucro garantido, porque o título supera a ação mesmo em seu melhor estado.

### Erro comum

Um erro comum é descontar cada pagamento terminal por $(1+r)^n$ sem multiplicar pelos pesos de probabilidade binomial, ou usar a mesma probabilidade para movimentos de subida e descida quando $q$ não é 0,5. Outro erro é esquecer que a árvore CRR recombina, o que reduz drasticamente a computação e produz o somatório binomial, ou alterar a volatilidade entre passos sem recalibrar $u$ e $d$ e $q$ de forma consistente. Para opções americanas, a indução retroativa também deve comparar o valor de continuação com o exercício imediato em cada nó, não apenas na raiz.

## Conceitos relacionados

Esta aula se apoia no modelo binomial de um passo e na probabilidade neutra ao risco. Ela leva à parada ótima de opções americanas, a métodos de árvore para barreira e lookback, à convergência para a fórmula de Black-Scholes e à precificação numérica de opções na prática.
