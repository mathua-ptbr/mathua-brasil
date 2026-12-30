# Convexidade de títulos e imunização de carteiras

A convexidade mede como a inclinação da curva preço-taxa de juros muda conforme as taxas se movem, corrigindo a aproximação linear da duration. A imunização usa o casamento de duration e convexidade para proteger o valor de uma carteira de títulos contra variações das taxas de juros, ao mesmo tempo que satisfaz um cronograma de obrigações.

## Convexidade de títulos e imunização: definição e hipóteses

Para um título com cupom anual, preço $P>0$, taxa de juros $y>-1$ e fluxos de caixa $CF_t$, a convexidade é
$$C=\frac{1}{P}\sum_{t=1}^{n}\frac{t(t+1)CF_t}{(1+y)^{t+2}}.$$
A expansão de Taylor de segunda ordem da variação relativa de preço é
$$\frac{\Delta P}{P}\approx -D_{\text{mod}}\Delta y+\frac{1}{2}C(\Delta y)^2.$$
Para um título sem opções embutidas, a convexidade é positiva. Em uma imunização com dois títulos, com durations $D_1<D_L<D_2$ e pesos de carteira $w_1+w_2=1$, igualar a duration exige $w_1D_1+w_2D_2=D_L$, o que resulta em $w_1=(D_2-D_L)/(D_2-D_1)$. A imunização completa também iguala o valor presente e a convexidade dos ativos e das obrigações e pressupõe deslocamentos paralelos de uma curva plana; torções não paralelas, deterioração de crédito e opções embutidas permanecem fora do modelo.

## Convexidade de títulos e imunização: dedução e fórmulas centrais

Derive o preço do título duas vezes em relação a $y$:
$$\frac{d^2P}{dy^2}=\sum_{t=1}^{n} t(t+1)CF_t(1+y)^{-t-2}.$$
Dividindo por $P$, define-se a convexidade, de modo que o polinômio de Taylor de segunda ordem para $P(y+\Delta y)$ fornece $\Delta P/P\approx -D_{\text{mod}}\Delta y+\frac{1}{2}C(\Delta y)^2$. O termo positivo de convexidade explica por que os preços reais superam a reta tangente baseada apenas na duration tanto para deslocamentos positivos quanto negativos das taxas. Para a imunização, resolva as duas restrições lineares $w_1+w_2=1$ e $w_1D_1+w_2D_2=D_L$; apenas a restrição de duration fornece o peso em forma fechada, e igualar a convexidade com um terceiro ativo elimina a diferença residual de segunda ordem.

## Convexidade de títulos e imunização: exemplo resolvido e casos-limite

Para o título de três anos com valor de face de 1.000 dólares, taxa de cupom de 5 por cento e taxa de juros de 6 por cento, a convexidade é
$$C=\frac{1}{973.27(1.06)^2}\sum_{t=1}^{3} t(t+1)\frac{CF_t}{1.06^t}=10.00.$$
Um deslocamento de alta de 6 pontos percentuais na taxa de juros fornece uma estimativa por duration mais convexidade de
$$\frac{\Delta P}{P}\approx -2.70(0.06)+\frac{1}{2}10.00(0.06)^2,$$
que é $-14.37$ por cento. Para a imunização, uma obrigação com duration de 6 anos pode ser casada por títulos de durations 3 e 9 anos apenas se
$$w_1=\frac{9-6}{9-3}=0.50.$$
Assim, 50 por cento é alocado no título mais curto e 50 por cento no título mais longo. No caso-limite em que a duration da obrigação é igual a 3 anos, a solução aloca 100 por cento no primeiro título, e quando é igual a 9 anos, o peso no primeiro título é zero.

## Contraexemplo e armadilhas comuns

Igualar apenas a duration não garante imunidade contra deslocamentos grandes ou não paralelos. Suponha que uma obrigação seja um único pagamento de cupom zero em cinco anos, de modo que sua duration seja de cinco anos, e que seja casada com uma carteira de títulos com cupom cuja duration de Macaulay também seja de cinco anos. A carteira com cupom tem convexidade diferente da obrigação de cupom zero, então um grande deslocamento paralelo das taxas altera o excedente; uma torção que eleva as taxas curtas enquanto reduz as longas altera-o ainda mais. Assim, a afirmação de que o casamento de duration elimina todo o risco de taxa de juros é falsa sob deslocamentos que violam a hipótese de curva plana e paralela.

### Erro comum

Os estudantes frequentemente esquecem o fator $(1+y)^2$ no denominador da convexidade ou usam $t^2$ em vez de $t(t+1)$ para capitalização anual. Outro erro comum é supor que a convexidade sempre ajuda, independentemente da posição: para títulos resgatáveis antecipadamente ou títulos lastreados em hipotecas, a convexidade negativa significa que o preço sobe menos do que a duration prevê quando as taxas caem. Os pesos de imunização também devem ser rebalanceados à medida que as durations se desviam ao longo do tempo.

## Conceitos relacionados

Esta aula estende a duration de Macaulay e a duration modificada e usa a segunda derivada como aproximação de Taylor. Ela se conecta à gestão de risco de carteiras, à gestão de ativos e passivos e aos problemas de hedge de renda fixa que usam duration e convexidade simultaneamente.
