# Acordos de taxa futura e convenções do Eurodólar

Um acordo de taxa futura fixa uma taxa de juros para um período de acumulação futuro, com liquidação financeira no início do período com base em uma taxa de referência. Os contratos futuros de Eurodólar cotam uma taxa implícita do mercado monetário usando a convenção de que a taxa é igual a cem menos o preço cotado, e ambos os instrumentos usam contagem de dias base ativo/360.

## Acordos de taxa futura e convenções do Eurodólar: definição e hipóteses

Um acordo de taxa futura sobre um valor nocional $N>0$ cobre um período de acumulação de $d$ dias na base ativo/360, com taxa contratada fixa $r_k$ e taxa de referência realizada $r_m$, ambas expressas em decimais. A posição comprada recebe a taxa flutuante e paga a fixa, de modo que sua liquidação financeira no início do período é
$$S=\frac{N(r_m-r_k)\frac{d}{360}}{1+r_m\frac{d}{360}}.$$
O numerador é o ganho do período de acumulação e o denominador o desconta do final do período de volta para a liquidação. Para um contrato futuro de Eurodólar com preço cotado $Q$, a taxa simples implícita é $(100-Q)/100$ por cento, e os juros implícitos de 90 dias sobre o valor nocional $N$ são
$$I=N\frac{100-Q}{100}\frac{90}{360}.$$
As convenções do mercado monetário assumem acumulação linear dentro de cada período, ausência de inadimplência, uma única curva de referência e, para comparar futuros com acordos a termo, a ausência de viés de convexidade. Uma taxa à vista de $t_2$ dias $s_2$ e uma taxa à vista de $t_1$ dias $s_1$ implicam a taxa a termo simples no intervalo $[t_1,t_2]$ igualando os fatores de crescimento.

## Acordos de taxa futura e convenções do Eurodólar: dedução e fórmulas centrais

Ao longo de um período de acumulação de $d$ dias, os juros simples acumulam como $r\,d/360$. A posição comprada no acordo de taxa futura recebe a diferença entre os juros flutuantes e os fixos, $N(r_m-r_k)d/360$, no final do período. Como o contrato é liquidado no início, esse valor é descontado por $1+r_m d/360$, o que fornece a fórmula de liquidação. Se a taxa de referência for igual à taxa contratada, a liquidação é zero, e se a posição comprada em vez disso pagasse a fixa e recebesse a flutuante, o sinal se inverteria. Para a taxa a termo implícita, igualar os fatores de crescimento à vista exige
$$\left(1+s_1\frac{d_1}{360}\right)\left(1+f\frac{d_2-d_1}{360}\right)=1+s_2\frac{d_2}{360},$$
o que resulta em $f=\left[\frac{1+s_2 d_2/360}{1+s_1 d_1/360}-1\right]\frac{360}{d_2-d_1}$. A fórmula dos juros do Eurodólar é a definição direta de acumulação linear com $r=(100-Q)/100$ e $d=90$.

## Acordos de taxa futura e convenções do Eurodólar: exemplo resolvido e casos-limite

Considere um acordo de taxa futura sobre $1{,}000{,}000$ de dólares com taxa contratada de 4 por cento, taxa de referência de mercado de 5 por cento e 180 dias na base ativo/360. O ganho não descontado da posição comprada é
$$1{,}000{,}000(0.05-0.04)\frac{180}{360}=5000.00\text{ dólares}.$$
Descontando para a liquidação à taxa de mercado, obtém-se
$$S=\frac{5000.00}{1+0.05\times 180/360}=4878.05\text{ dólares}.$$
Para um contrato futuro de Eurodólar cotado a 95 com valor nocional de $1{,}000{,}000$ de dólares, a taxa implícita é 5 por cento e os juros implícitos de 90 dias são $1{,}000{,}000\times 0.05\times 90/360=12500.00$ dólares. No caso-limite em que a cotação do futuro é igual a 100, a taxa implícita e os juros são zero; quando a taxa de mercado é igual à taxa contratada no acordo de taxa futura, a liquidação é zero independentemente da contagem de dias.

## Contraexemplo e armadilhas comuns

A afirmação de que a posição comprada em um acordo de taxa futura perde dinheiro quando as taxas de mercado sobem inverte a direção do fluxo de caixa. Com taxa contratada de 4 por cento e taxa de mercado de 5 por cento, a posição comprada recebe a flutuante e paga a fixa, de modo que a liquidação é de 4878.05 dólares a seu favor. Da mesma forma, deixar de descontar a liquidação do final do período para o início do período superestima o valor pelo fator $1+r_m d/360$. Ambos os exemplos satisfazem as convenções de acumulação e isolam um erro de sinal ou de momento, e não uma violação da fórmula de não arbitragem.

### Erro comum

Os estudantes frequentemente usam um ano de 365 dias para a acumulação do Eurodólar ou do acordo de taxa futura, embora as cotações sigam a base ativo/360, ou confundem a cotação do futuro $100-Q$ com um fator de desconto. Outro erro é ignorar o ajuste de convexidade ao tratar uma taxa de futuro como uma taxa a termo em um ambiente de taxas voláteis; os futuros são marcados a mercado diariamente e não são idênticos aos contratos a termo. Especifique sempre a contagem de dias, o momento da liquidação e qual perna o investidor recebe.

## Conceitos relacionados

Esta aula usa taxas a termo da curva à vista e desconto do mercado monetário. Ela se conecta ao hedge com futuros de Eurodólar, aos swaps de taxa de juros, às convenções de base em renda fixa e aos ajustes de convexidade que aparecem ao passar entre contratos a termo e futuros em modelos de estrutura a termo.
