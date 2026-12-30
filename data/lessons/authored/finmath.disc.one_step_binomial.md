# Replicação binomial de um passo e ausência de arbitragem

Um modelo binomial de um passo reduz a precificação de opções à álgebra linear. Com dois estados futuros da ação e um título livre de risco, o pagamento de um derivativo pode ser replicado exatamente por uma carteira de ações e empréstimo. A ausência de arbitragem iguala o preço da opção ao custo dessa carteira replicante, o que também fornece uma fórmula de esperança neutra ao risco.

## Replicação binomial de um passo e ausência de arbitragem: definição e hipóteses

Seja $S_0>0$ o preço atual da ação e suponha que a ação se mova em um período para $S_u=S_0u$ ou $S_d=S_0d$ com $u>d>0$. A taxa livre de risco anual é $r>-1$, de modo que um real investido no título cresce para $1+r$. A ausência de arbitragem exige
$$d<1+r<u.$$
A probabilidade neutra ao risco do estado de alta é
$$q=\frac{1+r-d}{u-d}\in(0,1).$$
Para um derivativo com pagamento na alta $C_u$ e pagamento na baixa $C_d$, a carteira replicante mantém $\Delta$ ações e uma posição em título $B$ tal que
$$\Delta S_0u+B(1+r)=C_u,\qquad \Delta S_0d+B(1+r)=C_d.$$
Resolvendo, obtém-se
$$\Delta=\frac{C_u-C_d}{S_0(u-d)},\qquad B=\frac{C_u-\Delta S_0u}{1+r},$$
e o preço da opção por ausência de arbitragem é $C_0=\Delta S_0+B=[qC_u+(1-q)C_d]/(1+r)$. O modelo pressupõe um mercado completo de dois estados, negociação sem fricções, ausência de dividendos, taxa constante e ausência de inadimplência. Se $1+r\le d$ ou $1+r\ge u$, existe arbitragem e a probabilidade da fórmula sai do intervalo $(0,1)$.

## Replicação binomial de um passo e ausência de arbitragem: dedução e fórmulas centrais

A replicação resolve um sistema linear dois por dois. Subtraia a equação do estado de baixa da equação do estado de alta para eliminar $B$: $\Delta S_0(u-d)=C_u-C_d$, o que fornece a fórmula do delta. Substituindo $\Delta$ em qualquer uma das equações, obtém-se $B$. Como a carteira produz exatamente o pagamento da opção em ambos os estados, seu custo hoje deve ser igual ao preço da opção por ausência de arbitragem: se a opção fosse mais barata, compre a opção e venda a descoberto a carteira replicante; se fosse mais cara, faça o contrário. A fórmula neutra ao risco segue algebricamente reescrevendo
$$C_0=\frac{qC_u+(1-q)C_d}{1+r}$$
com $q$ definido como acima, pois os pesos sobre $C_u$ e $C_d$ são positivos e somam um após o desconto. Assim, a precificação neutra ao risco e a replicação produzem o mesmo número, e a probabilidade do estado de alta é um artifício de precificação, e não uma previsão física.

## Replicação binomial de um passo e ausência de arbitragem: exemplo resolvido e casos-limite

Tome $S_0=100$, $u=1,2$, $d=0,9$, $r=5$ por cento e uma opção de compra com preço de exercício $K=100$. A probabilidade neutra ao risco é
$$q=\frac{1,05-0,9}{1,2-0,9}=0,5.$$
Os pagamentos são $C_u=\max(120-100,0)=20,00$ reais e $C_d=\max(90-100,0)=0$ reais, logo
$$C_0=\frac{0,5(20)+0,5(0)}{1,05}=9,52\text{ reais}.$$
A carteira replicante tem $\Delta=20/(100\times 0,3)=0,67$ ações e posição em título
$$B=\frac{20-0,6667\times 120}{1,05}=-57,14\text{ reais}.$$
Seu custo é $\Delta S_0+B=66,67-57,14=9,52$ reais, coincidindo com o preço neutro ao risco. No caso-limite em que $1+r=d$, a probabilidade de alta é $q=0$ e a ação replica o título no estado de baixa; quando $1+r=u$, $q=1$ e o estado de alta carrega todo o peso da precificação.

## Contraexemplo e armadilhas comuns

Se os limites de ausência de arbitragem forem violados, a fórmula neutra ao risco produz uma probabilidade inválida. Tome $S_0=100$, $u=1,2$, $d=0,9$ e $r=25$ por cento, de modo que $1+r=1,25>u=1,2$. Então $q=(1,25-0,9)/(1,2-0,9)=1,1667$, que excede um. A violação corresponde a uma arbitragem: venda a descoberto uma ação por 100 reais e invista o produto no título a 25 por cento, que cresce para 125 reais. Recomprar a ação no vencimento custa 120 reais no estado de alta ou 90 reais no estado de baixa, de modo que a estratégia garante um lucro de pelo menos 5 reais em todos os estados. Assim, é falsa qualquer afirmação de que parâmetros arbitrários podem ser inseridos na fórmula binomial ignorando $d<1+r<u$.

### Erro comum

Um erro comum é usar a probabilidade física de alta em vez da probabilidade neutra ao risco, ou descontar o pagamento esperado pela taxa de retorno esperada da ação em vez da taxa livre de risco. Outro erro é esquecer de subtrair $\Delta S_0u$ de $C_u$ na posição em título, ou verificar apenas o estado de alta ao construir $\Delta$. Por fim, as desigualdades $d<1+r<u$ devem ser verificadas antes de usar a fórmula; quando falham, o mercado admite arbitragem e a probabilidade neutra ao risco não é uma probabilidade.

## Conceitos relacionados

Esta aula se apoia em pagamentos de opções e desconto e introduz o argumento de replicação por trás da precificação binomial. Ela conduz à precificação por martingal neutra ao risco, a árvores binomiais de múltiplos passos, à parada ótima americana e ao limite em tempo contínuo que produz a fórmula de Black-Scholes.
