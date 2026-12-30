# Valor presente, anuidades e valor presente líquido

Um dólar recebido mais tarde vale menos do que um dólar hoje porque pode ser investido a uma taxa positiva. O valor presente converte fluxos de caixa datados para uma base comum no tempo zero, uma anuidade soma um fluxo regular de pagamentos iguais, e o valor presente líquido compara o valor presente das entradas com o desembolso inicial.

## Valor presente e anuidades: definição e hipóteses

Seja $r>-1$ a taxa de desconto anual escrita como decimal e seja $t\ge 0$ uma data em anos. O fator de desconto na data $t$ é
$$d(t)=\frac{1}{(1+r)^t}.$$
Para fluxos de caixa datados $C_t$ em $t=0,1,\dots,n$, o valor presente é $PV=\sum_{t=0}^{n} C_t d(t)$ e o valor presente líquido de um investimento com desembolso inicial $C_0<0$ é $NPV=-C_0+\sum_{t=1}^{n} C_t d(t)$. Uma anuidade ordinária paga $C$ ao final de cada ano durante $n\ge 1$ anos, com $C$ constante e $r\ne 0$, e tem
$$PV_{\text{ann}}=C\frac{1-(1+r)^{-n}}{r}.$$
Em $r=0$ o valor da anuidade é a soma sem desconto $nC$. A fórmula exige um horizonte finito $n$ e pagamentos positivos; para uma perpetuidade o limite é $C/r$ quando $r>0$.

## Valor presente e anuidades: dedução e fórmulas centrais

Descontar um fluxo de caixa significa dividir pelo fator de crescimento $(1+r)^t$, que é o inverso da fórmula de capitalização. Para uma anuidade ordinária, descontar cada pagamento dá $C/(1+r)+C/(1+r)^2+\cdots+C/(1+r)^n$, uma série geométrica finita com primeiro termo $C/(1+r)$ e razão $1/(1+r)$. Somando a série geométrica, obtém-se
<!-- verify: nested bracketed fraction misparsed by the sampler; manual geometric-series algebra cancels the 1/(1+r) factor -->
$$C\frac{1/(1+r)\left[1-(1+r)^{-n}\right]}{1-1/(1+r)}=C\frac{1-(1+r)^{-n}}{r}.$$
Para um investimento, aceitar um projeto quando $NPV>0$ equivale a ganhar mais do que o custo de oportunidade $r$; rejeitar quando $NPV<0$ equivale a destruir valor a essa taxa de desconto.

## Valor presente e anuidades: exemplo resolvido e casos-limite

Um projeto custa 1.200 dólares hoje e paga 500 dólares após um ano e 700 dólares após dois anos a uma taxa de desconto de 5 por cento. O valor presente das entradas é
$$PV=\frac{500}{1,05}+\frac{700}{1,05^2}=1.111,11\text{ dólares},$$
então o valor presente líquido é $NPV=1.111,11-1.200=-88,89$ dólares, e o projeto destrói valor a uma taxa mínima de atratividade de 5 por cento. Como segunda verificação, uma anuidade ordinária que paga 200 dólares durante 5 anos a 4 por cento tem
$$PV_{\text{ann}}=200\frac{1-1,04^{-5}}{0,04}=890,36\text{ dólares}.$$
Quando a taxa é 0, o valor da anuidade se reduz a $5\times 200=1.000$ dólares; quando $n\to\infty$ com $r>0$, ele se aproxima de $200/0,04=5.000$ dólares.

## Contraexemplo e armadilhas comuns

A afirmação de que um superávit positivo sem desconto garante um valor presente líquido positivo é falsa. Considere um investimento que custa 1.000 dólares hoje e retorna 1.050 dólares em um ano, avaliado a uma taxa de desconto de 10 por cento. O superávit sem desconto é $+50$ dólares, mas o valor presente da entrada é $1050/1,10\approx 954,55$ dólares, então $NPV\approx -45,45$ dólares. O exemplo satisfaz todas as condições da fórmula do NPV e mostra que a distribuição temporal dos fluxos de caixa altera a decisão.

### Erro comum

Os estudantes frequentemente aplicam a fórmula da anuidade ordinária a uma anuidade antecipada que paga no início de cada período, o que omite um período de capitalização; tal fluxo de caixa vale $PV_{\text{ann}}(1+r)$. Outro erro comum é descontar o desembolso no tempo zero $C_0$ mesmo ele já estando em $t=0$, ou usar uma taxa nominal com períodos anuais sem ajustar a frequência.

## Conceitos relacionados

Esta aula usa as convenções de desconto da capitalização discreta e contínua. Ela é a base para a precificação de títulos, o yield até o vencimento, a duration, o orçamento de capital por valor presente líquido e as fórmulas de precificação sem arbitragem nas aulas de derivativos.
