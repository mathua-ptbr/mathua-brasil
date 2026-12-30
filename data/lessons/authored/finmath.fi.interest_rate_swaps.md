# Swaps de taxa de juros e taxas de swap par

Um swap de taxa de juros troca um fluxo de pagamentos a taxa fixa por pagamentos a taxa flutuante sobre um principal nocional. A taxa de swap par é a taxa fixa que torna o swap com valor zero na data de início, e é determinada pelos mesmos fatores de desconto que precificam os fluxos de caixa de renda fixa.

## Swaps de taxa de juros e taxas de swap par: definição e hipóteses

Considere um swap sobre um nocional $N>0$ com datas de pagamento anuais $t=1,\dots,n$ e fatores de desconto $d_i=(1+s_i)^{-i}$ provenientes de uma curva de juros livre de risco de crédito. Uma das partes paga uma taxa fixa $c$ e recebe uma taxa de referência flutuante reajustada a cada período. O valor presente da perna fixa é $Nc\sum_{i=1}^{n}d_i$. Sob desconto de curva única, a perna flutuante, vista como uma nota de taxa flutuante ao par, tem valor $N(1-d_n)$ para o seu fluxo de cupons, de modo que o valor para o pagador da taxa fixa é
$$V_{\text{pagador}}=N\left(1-d_n-c\sum_{i=1}^{n}d_i\right).$$
A taxa de swap par iguala $V_{\text{pagador}}=0$, resultando em
$$c=\frac{1-d_n}{\sum_{i=1}^{n}d_i}.$$
Para um único período de liquidação, isso é igual à taxa a termo simples correspondente. A fórmula pressupõe uma única curva de desconto, ausência de spread de crédito ou de base, ausência de opção de rescisão e principal usado apenas para definir os pagamentos.

## Swaps de taxa de juros e taxas de swap par: dedução e fórmulas centrais

Uma nota de taxa flutuante ao par paga a taxa de referência de mercado e vale o seu valor nocional em uma data de reajuste; seu fluxo de cupons, portanto, tem valor $N-Nd_n$ uma vez que o reembolso do principal $Nd_n$ é separado. A perna de taxa fixa paga $Nc$ em cada data, de modo que seu valor presente é $Nc\sum d_i$ e não inclui o principal, pois o principal não é trocado em um swap plain vanilla. Subtraindo a perna fixa da flutuante, obtém-se a fórmula do valor para o pagador. Igualando o valor a zero e dividindo por $N\sum d_i$, obtém-se a taxa de swap par. De forma equivalente, avalie o swap como a diferença entre uma nota de taxa fixa e uma nota de taxa flutuante: ambas têm principal $N$, e os termos $Nd_n$ se cancelam entre as pernas.

## Swaps de taxa de juros e taxas de swap par: exemplo resolvido e casos-limite

Suponha que a taxa à vista de um ano seja 4 por cento e a taxa à vista de dois anos seja 5 por cento, ambas anuais. Os fatores de desconto são
$$d_1=\frac{1}{1.04}=0.96,\qquad d_2=\frac{1}{1.05^2}=0.91.$$
A taxa de swap par de dois anos é
$$c=\frac{1-d_2}{d_1+d_2}=4.98\text{ por cento}.$$
Se a taxa fixa fosse fixada em 6 por cento, o pagador da taxa fixa teria um valor negativo na data de início, pois os pagamentos fixos excedem a taxa par. No caso-limite em que ambas as taxas à vista são iguais a 5 por cento, os fatores de desconto satisfazem $1-d_2=0.05(d_1+d_2)$ para uma curva plana e a taxa de swap par é igual a 5 por cento; para $n=1$, a fórmula retorna a taxa à vista de um ano.

## Contraexemplo e armadilhas comuns

A afirmação de que a taxa de swap par é igual à média das taxas à vista é falsa. Para $s_1=4$ por cento e $s_2=5$ por cento, a média é 4,5 por cento, mas a taxa de swap par é aproximadamente 4,98 por cento. Entrar em um swap a 4,5 por cento quando a taxa par é 4,98 por cento dá ao pagador da taxa fixa um valor inicial positivo às custas do recebedor da taxa fixa, o que não é arbitragem, pois o recebedor rejeitaria a negociação fora do mercado. O exemplo satisfaz as hipóteses de curva única e mostra por que os fatores de desconto, e não médias simples, determinam a taxa par.

### Erro comum

Um erro comum é confundir o pagador da taxa fixa com o recebedor da taxa flutuante: o pagador da taxa fixa ganha quando as taxas flutuantes sobem acima da taxa fixa, de modo que o valor é flutuante menos fixo. Outro erro é incluir uma troca de principal na data de início e no vencimento em um swap plain, o que conta o principal em dobro. Após a data de início, um swap par não permanece com valor zero quando as taxas ou a curva se movem, de modo que seu valor deve ser recalculado a partir dos fatores de desconto correntes.

## Conceitos relacionados

Esta aula aplica fatores de desconto obtidos por bootstrapping e taxas a termo à avaliação de swaps. Ela se conecta a contratos a termo de taxa de juros, construção da curva de swap, hedge de duration em renda fixa e modelos de taxa curta que se calibram a preços de swaps ou swaptions.
