# Precificação de títulos de taxa fixa e juros acumulados

Um título de taxa fixa promete um fluxo de pagamentos de cupom constantes e o reembolso do valor nominal no vencimento. Seu preço é o valor presente desses fluxos de caixa contratuais descontados pela taxa de retorno do título. Entre as datas de cupom, o vendedor também tem direito aos juros já acumulados, de modo que os preços limpos devem ser ajustados pelos juros acumulados para se obter o preço sujo.

## Precificação de títulos de taxa fixa: definição e hipóteses

Seja $F>0$ o valor nominal, $c>0$ a taxa de cupom anual em decimal, $n\in\mathbb{Z}_{n\ge 1}$ o número de períodos anuais até o vencimento e $y>-1$ a taxa de retorno anual até o vencimento. O cupom anual é $C=cF$. O preço do título é
$$P=\sum_{t=1}^{n}\frac{C}{(1+y)^t}+\frac{F}{(1+y)^n}
=C\frac{1-(1+y)^{-n}}{y}+\frac{F}{(1+y)^n}$$
quando $y\ne 0$. Para cupons semestrais, o cupom periódico é $cF/2$, a taxa periódica é $y/2$ e há $2n$ períodos. Quando um título é negociado entre datas de cupom, os juros acumulados são $AI=C\,d_{\text{elapsed}}/d_{\text{period}}$, e o preço sujo é igual ao preço limpo cotado mais $AI$. A fórmula pressupõe ausência de inadimplência, ausência de opções embutidas e uma única taxa de desconto constante.

## Precificação de títulos de taxa fixa: dedução e fórmulas principais

Desconte cada fluxo de caixa contratual pela taxa de retorno $y$ e some os valores presentes. O fluxo de cupons é uma anuidade ordinária com pagamento $C$, de modo que seu valor é $C[1-(1+y)^{-n}]/y$; o reembolso do principal é um único fluxo de caixa que vale $F(1+y)^{-n}$. Somando esses dois termos, obtém-se a fórmula do preço. Duas consequências úteis decorrem diretamente. Se $c=y$, então $C=cF=yF$ e o preço se simplifica para $F$, de modo que um título precificado ao par tem cupom igual à taxa de retorno. Se $c>y$, a anuidade de cupons vale mais do que $yF$ vezes seu fator, o que eleva o preço acima do par. Derivando o preço em relação a $y$, mostra-se que o preço cai à medida que a taxa de retorno sobe para $n\ge 1$.

## Precificação de títulos de taxa fixa: exemplo resolvido e casos-limite

Considere um título de cupom anual de três anos com valor nominal de 1.000 dólares, taxa de cupom de 5 por cento e taxa de retorno de 6 por cento. Cada cupom é de 50 dólares. O fator de anuidade é $(1-1.06^{-3})/0.06=2.67$ e o fator de desconto do valor nominal é $1.06^{-3}=0.84$. Portanto
$$P=50\times 2.67+1000\times 0.84=973.27\text{ dólares}.$$
Como a taxa de cupom está abaixo da taxa de retorno, o título é negociado com desconto. Para os juros acumulados, suponha que um título semestral com valor nominal de 1.000 dólares e taxa de cupom anual de 5 por cento tenha acumulado 90 dias em um período de cupom de 180 dias. O cupom semestral é de 25 dólares, logo $AI=25\times 90/180=25.00$ dólares. Na data do cupom, $d_{\text{elapsed}}=0$ resulta em juros acumulados nulos e, no fim do período, eles equivalem ao cupom integral.

## Contraexemplo e armadilhas comuns

A afirmação de que um título com taxa de cupom acima de sua taxa de retorno deve ser negociado abaixo do par é falsa. Tome um título anual de dois anos com valor nominal de 1.000 dólares, taxa de cupom de 7 por cento e taxa de retorno de 5 por cento. Seu preço é $70/1.05+1070/1.05^2\approx 1037.19$ dólares, que está acima do par. Tanto os fluxos de caixa quanto o desconto satisfazem a fórmula de precificação, de modo que o contraexemplo mostra por que a relação entre cupom e taxa de retorno determina a direção do ágio ou do desconto.

### Erro comum

Um erro comum é comparar a taxa de retorno corrente $C/P$ com a taxa de retorno até o vencimento e tratá-las como idênticas; a taxa de retorno corrente ignora o ganho ou a perda de capital à medida que o título converge para o valor nominal. Outro erro é cotar um preço limpo sem adicionar os juros acumulados ao liquidar uma negociação entre datas de cupom, ou descontar cupons semestrais com uma taxa de retorno anual sem dividir a taxa por dois.

## Conceitos relacionados

Esta aula aplica o valor presente e a avaliação de anuidades a fluxos de caixa contratuais. Ela conduz à taxa de retorno até o vencimento, à duration, à convexidade, à construção da curva de taxas à vista (bootstrapping) e aos modelos de risco de crédito que relaxam a hipótese de pagamento certo.
