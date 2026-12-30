# Paridade put-call e limites de não arbitragem

A paridade put-call relaciona os preços de opções de compra (call) e de venda (put) europeias com o mesmo preço de exercício e vencimento ao preço da ação subjacente e a um título livre de risco. A relação é uma identidade de não arbitragem obtida ao comparar duas carteiras com pagamentos terminais idênticos, e implica limites inferior e superior para os preços das opções.

## Paridade put-call e limites de não arbitragem: definição e hipóteses

Sejam $c$ e $p$ os preços de uma opção de compra e de uma opção de venda europeias com preço de exercício $K>0$ e vencimento $T>0$, seja $S_0>0$ o preço atual da ação que não paga dividendos e seja $r>-1$ a taxa livre de risco anual com capitalização anual. A paridade put-call afirma que
$$c+\frac{K}{(1+r)^T}=p+S_0.$$
Com capitalização contínua, o fator de desconto é $e^{-rT}$. Os limites inferiores de não arbitragem são
$$c\ge\max\left(S_0-\frac{K}{(1+r)^T},0\right),\qquad p\ge\max\left(\frac{K}{(1+r)^T}-S_0,0\right).$$
A igualdade exige o mesmo preço de exercício, o mesmo vencimento, exercício europeu e ausência de dividendos ou outros rendimentos sobre o ativo subjacente; se a ação paga um dividendo conhecido com valor presente $PV(D)$, a paridade passa a ser $c+K/(1+r)^T=p+S_0+PV(D)$. Os limites decorrem da dominância de pagamentos e valem para qualquer preço de opção não negativo. No caso limite em que o preço da ação está muito abaixo do preço de exercício descontado, o limite inferior da call é zero; quando a ação está muito acima, o limite inferior da put é zero.

## Paridade put-call e limites de não arbitragem: dedução e fórmulas centrais

Considere a carteira A: uma posição comprada em uma opção de compra europeia mais um título de cupom zero que paga $K$ no vencimento, valendo hoje $c+K/(1+r)^T$. No vencimento, seu valor é $\max(S_T-K,0)+K=\max(S_T,K)$. Considere a carteira B: uma posição comprada em uma opção de venda europeia mais uma ação, valendo hoje $p+S_0$. No vencimento, seu valor é $\max(K-S_T,0)+S_T=\max(K,S_T)$. As duas carteiras têm pagamentos terminais idênticos em todos os estados, portanto, pela não arbitragem, devem ter o mesmo preço hoje, o que prova a equação de paridade. Para provar o limite inferior da call, compare uma posição comprada em uma call com uma carteira de uma ação financiada pelo empréstimo do valor presente do preço de exercício; o pagamento da call domina o pagamento da carteira $\max(S_T-K,0)$ e a call também não pode ter valor negativo. O limite da put é análogo, com o título do preço de exercício dominando a ação abaixo do preço de exercício.

## Paridade put-call e limites de não arbitragem: exemplo resolvido e casos limites

Suponha que uma ação que não paga dividendos seja negociada a 100 dólares, que uma opção de compra europeia com preço de exercício de 100 dólares e um ano até o vencimento seja negociada a 8 dólares e que a taxa anual seja de 5 por cento com capitalização anual. O fator de desconto é $1/1.05=0.9524$, então a paridade fornece
$$p=c+\frac{K}{1.05}-S_0=8+100(1.05)^{-1}-100=3.24\text{ dólares}.$$
O limite inferior da call é
$$c\ge\max\left(100-\frac{100}{1.05},0\right)=4.76\text{ dólares},$$
e o preço observado da call, 8 dólares, satisfaz o limite. No caso limite $S_0=K=100$ com taxa zero e volatilidade zero, ambos os preços das opções seriam zero, pois os pagamentos terminais são zero no único resultado possível; com uma taxa positiva, a call vale pelo menos o limite do preço de exercício descontado.

## Contraexemplo e armadilhas comuns

A afirmação de que a paridade put-call não exige ajuste quando o ativo subjacente paga dividendos é falsa. Se uma ação paga um dividendo antes do vencimento, a carteira B, composta pela ação, recebe o dividendo, enquanto o título e a call da carteira A não o recebem, de modo que os valores terminais deixam de coincidir, a menos que o dividendo seja adicionado ao lado direito como $+PV(D)$ ou subtraído do preço da ação. Usar a paridade sem ajuste nesse caso precificaria incorretamente a call e criaria uma aparente arbitragem que, na verdade, é o termo do dividendo ausente. O contraexemplo respeita o mesmo preço de exercício e vencimento e isola a hipótese do dividendo.

### Erro comum

Um erro comum é aplicar a paridade put-call europeia a opções americanas, nas quais o exercício antecipado altera a comparação dos pagamentos terminais e a igualdade se transforma em uma desigualdade. Outro erro é usar o preço de exercício à vista $K$ em vez do preço de exercício descontado $K/(1+r)^T$, ou esquecer o valor presente do dividendo quando a ação paga rendimento antes do vencimento. A paridade também exige o mesmo preço de exercício e vencimento; combinar preços de exercício ou vencimentos diferentes produz uma relação de spread, e não a identidade de paridade.

## Conceitos relacionados

Esta aula se baseia em pagamentos de opções e no desconto de termos futuros. Ela fornece os limites de não arbitragem usados em árvores binomiais, nas fórmulas de Black-Scholes para call e put e na precificação de opções europeias sobre ações que pagam dividendos e sobre câmbio.
