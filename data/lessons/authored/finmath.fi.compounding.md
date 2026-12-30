# Convenções de capitalização discreta e contínua

A capitalização da taxa de juros converte uma taxa nominal cotada em um fator de crescimento ao longo de um horizonte declarado. A frequência de capitalização altera o retorno anual efetivo mesmo quando a taxa nominal cotada permanece inalterada, e a capitalização contínua é a convenção limite na qual a frequência cresce sem limite.

## Capitalização discreta e contínua: definição e hipóteses

Seja $P>0$ o capital inicial em reais e seja $r>-m$ a taxa nominal anual escrita como decimal. Para uma frequência de capitalização $m\in\mathbb{Z}_{m\ge 1}$ e um horizonte $t\ge 0$ em anos, a taxa periódica é $r/m$ e o número de períodos é $mt$. O valor futuro é
$$FV = P\left(1+\frac{r}{m}\right)^{mt}.$$
A taxa efetiva anual $EAR$ é a taxa capitalizada anualmente que produz o mesmo fator de crescimento de um ano, de modo que $1+EAR=(1+r/m)^m$ quando $r\ne 0$. Quando $m\to\infty$, a convenção torna-se capitalização contínua com $FV=Pe^{rt}$. Em $t=0$, toda convenção fornece $FV=P$, e uma taxa nominal negativa ainda deve satisfazer $r>-m$ para que $1+r/m>0$.

## Capitalização discreta e contínua: dedução e fórmulas centrais

Partindo de um período de acumulação, um real cresce para $1+r/m$. Repetir isso $mt$ vezes multiplica o capital inicial por $(1+r/m)^{mt}$, o que demonstra a fórmula do valor futuro discreto. Tomando $t=1$, obtém-se o fator efetivo anual $(1+r/m)^m$. Para passar ao limite, escreva
$$\left(1+\frac{r}{m}\right)^{mt}=\left[\left(1+\frac{r}{m}\right)^{m}\right]^t.$$
O colchete interno tende a $e^r$ quando $m\to\infty$, pois o limite de Euler é $\lim_{m\to\infty}(1+r/m)^m=e^r$. Portanto, $FV\to Pe^{rt}$ e a taxa efetiva anual contínua é $e^r-1$. A mesma álgebra converte qualquer taxa nominal cotada em uma taxa efetiva em outra frequência.

## Capitalização discreta e contínua: exemplo resolvido e casos-limite

Tome $P=1000$ reais, taxa nominal de 6 por cento, capitalização semestral ($m=2$) e $t=3$ anos. A taxa periódica é 0,03 e há 6 períodos, logo
$$FV=1000(1.03)^6=1194.05\text{ reais}.$$
A taxa efetiva anual é $EAR=(1.03)^2-1=0.0609$, ou 6,09 por cento. Em comparação, a capitalização contínua à mesma taxa nominal fornece $1000e^{0.18}=1197.22$ reais. Os casos-limite confirmam a fórmula: em $t=0$, as três convenções retornam 1000, e aumentar $m$ eleva o valor futuro de forma monótona em direção ao limite contínuo.

## Contraexemplo e armadilhas comuns

A afirmação de que duas contas que cotam a mesma taxa nominal devem crescer de forma idêntica é falsa. Compare 12 por cento capitalizados uma vez por ano com 12 por cento capitalizados mensalmente sobre 1000 reais durante um ano. A capitalização anual produz $1000(1.12)=1120$ reais, enquanto a capitalização mensal produz $1000(1.01)^{12}\approx 1126.83$ reais. Ambas as cotações são de 12 por cento nominal, mas as taxas efetivas anuais são 12,00 por cento e aproximadamente 12,68 por cento. O contraexemplo satisfaz todas as hipóteses da fórmula discreta e isola por que a frequência de capitalização pertence à cotação.

### Erro comum

Um erro frequente é usar $r t$ como expoente ou multiplicar $r$ por $t$ sem dividir por $m$ dentro dos parênteses. Outro erro é tratar uma taxa efetiva anual como taxa nominal e capitalizá-la novamente. Identifique sempre se a taxa cotada é nominal com frequência $m$ ou efetiva anual, e então escreva o fator de crescimento $(1+r/m)^{mt}$ antes de substituir os números.

## Conceitos relacionados

Esta aula baseia-se em derivadas de funções exponenciais e logarítmicas e no número de Euler como limite de uma sequência. Ela fornece a convenção de desconto para valor presente, anuidades e valor presente líquido, precificação de títulos, taxas à vista e os modelos de custo de carregamento em tempo contínuo na precificação de derivativos.
