# Duração de Macaulay e duração modificada

A duração resume, em um único número, o momento e a sensibilidade às taxas de juros dos fluxos de caixa de um título. A duração de Macaulay é o tempo médio de espera dos fluxos de caixa ponderado pelo valor presente, enquanto a duração modificada a reescala para medir a variação percentual do preço para um pequeno deslocamento paralelo no rendimento.

## Duração de Macaulay e duração modificada: definição e hipóteses

Seja um título com preço $P>0$, rendimento $y>-1$ e fluxos de caixa $CF_t$ nas datas $t=1,\dots,n$. A duração de Macaulay é
$$D_{\text{Mac}}=\frac{1}{P}\sum_{t=1}^{n}\frac{t\,CF_t}{(1+y)^t}.$$
Para capitalização anual, a duração modificada é
$$D_{\text{mod}}=\frac{D_{\text{Mac}}}{1+y}.$$
Um título de cupom zero com vencimento $n$ tem $D_{\text{Mac}}=n$. Uma perpetuidade constante tem $D_{\text{Mac}}=(1+y)/y$, e um título com cupom tem $D_{\text{Mac}}<n$ sempre que os cupons são positivos. A sensibilidade de primeira ordem do preço é $\Delta P/P\approx -D_{\text{mod}}\Delta y$ para uma pequena variação $\Delta y$ no rendimento. A aproximação supõe um deslocamento paralelo de uma curva de rendimentos plana e fluxos de caixa inalterados, de modo que se enfraquece para grandes movimentos de taxa e para títulos com opções embutidas.

## Duração de Macaulay e duração modificada: dedução e fórmulas centrais

Derive o preço do título $P(y)=\sum CF_t(1+y)^{-t}$ em relação a $y$:
$$\frac{dP}{dy}=-\sum_{t=1}^{n} t\,CF_t(1+y)^{-t-1}
=-\frac{1}{1+y}\sum_{t=1}^{n}\frac{t\,CF_t}{(1+y)^t}
=-D_{\text{mod}}P.$$
Dividindo por $P$ e multiplicando por $\Delta y$, obtém-se a aproximação linear $\Delta P/P\approx -D_{\text{mod}}\Delta y$. A interpretação como média ponderada decorre do fato de que os pesos $w_t=(1/P)CF_t(1+y)^{-t}$ são positivos e somam um, de modo que $D_{\text{Mac}}=\sum t w_t$ é uma média das datas dos fluxos de caixa.

## Duração de Macaulay e duração modificada: exemplo resolvido e casos-limite

Para um título anual de três anos com valor de face de 1.000 dólares, taxa de cupom de 5 por cento e rendimento de 6 por cento, o preço é $P=973,27$ dólares. Os fluxos de caixa descontados são 47,17, 44,50 e 881,60 dólares nas datas 1, 2 e 3, de modo que a média ponderada é
$$D_{\text{Mac}}=\frac{1\times 47,17+2\times 44,50+3\times 881,60}{973,27}=2,86\text{ anos}.$$
A duração modificada é $D_{\text{mod}}=2,86/1,06=2,70$ anos. Um aumento de um ponto percentual no rendimento deve, portanto, reduzir o preço em cerca de 2,70 por cento. Para um título de cupom zero com o mesmo vencimento, a duração é exatamente 3 anos, e quando $y\to 0$ a duração modificada se aproxima da duração de Macaulay.

## Contraexemplo e armadilhas comuns

Usar apenas a duração linear para um grande movimento de rendimento falha de forma sistemática. Para o mesmo título precificado a 6 por cento, um aumento para 12 por cento dá um preço exato de 831,87 dólares, enquanto a aproximação pela duração prevê $P(1-D_{\text{mod}}\times 0,06)=815,86$ dólares. A aproximação exagera a perda porque a curva preço-rendimento do título é convexa, de modo que a reta tangente fica abaixo da curva verdadeira tanto para aumentos quanto para reduções de taxa.

### Erro comum

Um erro comum é tratar a duração modificada e a duração de Macaulay como intercambiáveis; elas diferem pelo fator $1+y$ e coincidem apenas quando $y=0$. Outro erro é aplicar a duração a um grande deslocamento não paralelo ou a um título com opção de resgate cujos fluxos de caixa mudam quando as taxas caem, pois a dedução mantém os fluxos de caixa fixos e desloca a curva de rendimentos de forma paralela.

## Conceitos relacionados

Esta aula se apoia no rendimento até o vencimento e na derivada como aproximação linear. Ela leva diretamente à convexidade de títulos, à imunização de passivos baseada em duração e às medidas de risco de taxa de juros usadas em carteiras de negociação e de renda fixa.
