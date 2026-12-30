# Opções americanas e parada ótima em árvores

Uma opção americana pode ser exercida em qualquer data até o vencimento, de modo que seu valor é a solução de um problema de parada ótima. Em uma árvore binomial, o titular compara, em cada nó, o pagamento do exercício imediato com o valor de continuação descontado sob a medida neutra ao risco. Opções de compra americanas sobre ações que não pagam dividendos nunca se beneficiam do exercício antecipado, enquanto opções de venda americanas podem ser exercidas antecipadamente de forma ótima quando estão bem dentro do dinheiro.

## Opções americanas e parada ótima: definição e hipóteses

Seja $V_t$ o valor de uma opção americana em um nó da árvore no instante $t$ e seja $g(S_t)$ o pagamento do exercício imediato, igual a $\max(S_t-K,0)$ para uma opção de compra ou $\max(K-S_t,0)$ para uma opção de venda. No vencimento $T$, $V_T=g(S_T)$. Em um nó anterior, o titular escolhe entre exercer agora por $g(S_t)$ e continuar por mais um passo, cujo valor é a esperança descontada sob a medida neutra ao risco dos valores dos nós filhos. Portanto,
$$V_t=\max\left(g(S_t),\frac{qV_{t+1}^{u}+(1-q)V_{t+1}^{d}}{1+r\Delta t}\right),$$
em que $q$ é a probabilidade neutra ao risco de um passo. O tempo de parada é o primeiro nó em que o valor de exercício supera o valor de continuação. Para uma opção de compra sobre uma ação que não paga dividendos com $r\ge 0$, o exercício antecipado nunca é ótimo antes do vencimento, de modo que o valor da opção de compra americana é igual ao valor da opção de compra europeia. Para uma opção de venda, o exercício antecipado pode ser ótimo porque receber o preço de exercício antecipadamente rende juros e evita o risco de a ação subir. O modelo pressupõe negociação sem atritos, mercado binomial completo, taxa e volatilidade constantes e ausência de dividendos para a igualdade da opção de compra; impostos, dividendos e custos de transação podem alterar a decisão de exercício.

## Opções americanas e parada ótima: dedução e fórmulas centrais

A indução retroativa é uma solução de programação dinâmica da equação de Bellman acima. Partindo dos pagamentos de exercício no vencimento, cada nó toma o maior entre exercer agora e a continuação esperada descontada. Isso compara o valor intrínseco da opção com seu valor temporal. Para a igualdade da opção de compra americana, observe que adiar o exercício até o vencimento evita pagar $K$ antecipadamente, de modo que o titular da opção de compra ganha juros sobre $K$ e mantém o direito de escolher não exercer caso a ação caia. Formalmente, para $r>0$, o valor da opção de compra europeia domina $S_t-K e^{-r(T-t)}>S_t-K$ quando $S_t>K$, de modo que a opção de compra americana vale pelo menos o mesmo que a europeia e nunca é exercida antecipadamente de forma ótima. Para uma opção de venda, o exercício imediato rende $K-S_t$, que pode ser investido para render juros; adiar abre mão desses juros e deixa o pagamento exposto a um aumento no preço da ação, de modo que, quando $S_t$ é suficientemente baixo, o benefício dos juros supera o valor temporal restante e o exercício torna-se ótimo. A fronteira de exercício é o preço da ação no qual os dois termos do máximo se igualam.

## Opções americanas e parada ótima: exemplo resolvido e casos-limite

Considere uma árvore de um passo com $S_0=100$, $u=1,2$, $d=0,9$, $r=5$ por cento e uma opção de venda americana com preço de exercício $K=110$. A probabilidade neutra ao risco é $q=(1,05-0,9)/(1,2-0,9)=0,5$. O valor de continuação é
$$\frac{0,5\max(110-120,0)+0,5\max(110-90,0)}{1,05}=9,52\text{ dólares},$$
enquanto o exercício imediato paga $110-100=10,00$ dólares. Como $10>9,52$, o titular exerce imediatamente e o valor da opção de venda americana é 10,00 dólares, estritamente acima de seu valor de continuação. Se o preço de exercício fosse 100, o exercício imediato pagaria zero, enquanto a continuação seria positiva, de modo que a opção seria mantida. Para uma opção de compra americana com a mesma árvore e $K=100$, o exercício imediato paga 0 no instante zero e a continuação é igual ao preço da opção de compra europeia; a opção de compra nunca é exercida antecipadamente sobre uma ação que não paga dividendos.

## Contraexemplo e armadilhas comuns

A afirmação de que uma opção americana é sempre estritamente mais valiosa do que uma opção europeia idêntica é falsa. Para uma opção de compra sobre uma ação que não paga dividendos com taxas de juros positivas, o exercício antecipado nunca é ótimo, de modo que o valor da opção de compra americana é exatamente igual ao valor da opção de compra europeia, e não maior. Por exemplo, em uma árvore de um passo com $S_0=100$, $K=100$, $u=1,2$, $d=0,9$ e $r=5$ por cento, o exercício imediato na raiz paga zero e manter a opção de compra produz o mesmo valor que a opção de compra europeia. O exemplo satisfaz todas as hipóteses do teorema do exercício antecipado e mostra por que a desigualdade estrita falha para opções de compra.

### Erro comum

Um equívoco comum é que uma opção americana deve ser avaliada como $\max(\text{preço europeu},\text{valor intrínseco})$ apenas no instante zero. Em uma árvore de múltiplos passos, o titular pode exercer em datas intermediárias, de modo que a indução retroativa deve aplicar o máximo em cada nó, e não apenas na raiz. Outro erro é exercer antecipadamente uma opção de compra sobre uma ação que não paga dividendos para garantir um ganho, o que sacrifica o valor temporal de adiar o pagamento do preço de exercício e de manter a proteção contra quedas. Para opções de venda, o exercício antecipado não é automático mesmo quando estão dentro do dinheiro; a comparação entre os juros ganhos sobre o preço de exercício e o valor temporal restante e o potencial de alta deve ser verificada nó a nó.

## Conceitos relacionados

Esta aula baseia-se em árvores binomiais de múltiplos passos e na probabilidade neutra ao risco e introduz a formulação de parada ótima. Ela conduz à precificação de opções americanas com dividendos discretos, a métodos de fronteira livre em tempo contínuo, a swaptions bermudenses e à avaliação de opções reais com decisões de exercício.
