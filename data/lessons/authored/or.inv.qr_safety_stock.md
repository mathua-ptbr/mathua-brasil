# Políticas de revisão contínua (Q, R) e estoque de segurança

Uma política de revisão contínua $(Q,R)$ monitora a posição de estoque após cada transação de demanda. Quando a posição de estoque cai até o ponto de pedido $R$, o sistema faz um pedido de quantidade fixa $Q$. O ponto de pedido deve cobrir a demanda esperada durante o lead time mais o estoque de segurança que amortece as flutuações aleatórias da demanda, enquanto $Q$ controla o estoque de ciclo e a frequência dos pedidos.

## Definição e notação

Sob uma política de revisão contínua $(Q,R)$, um pedido de tamanho fixo $Q$ é disparado sempre que a posição de estoque atinge ou cai abaixo do ponto de pedido $R$. Seja a demanda média $d$ por período, o desvio padrão da demanda por período $\sigma$, o lead time $L$ períodos e o fator de segurança $z \ge 0$. O estoque de segurança é
$$SS = z \sigma \sqrt{L},$$
o ponto de pedido é
$$R = dL + z\sigma\sqrt{L},$$
e o estoque médio, incluindo estoque de ciclo e estoque de segurança, é
$$I_{\text{avg}} = \frac{Q}{2} + z\sigma\sqrt{L}.$$
O fator de segurança $z$ corresponde a um nível de serviço de ciclo $\Pr(D_L \le R) = \Phi(z)$ quando a demanda durante o lead time $D_L$ é aproximadamente normal.

## Hipóteses e dedução

O modelo assume monitoramento contínuo da posição de estoque, lead time determinístico, demanda independente e identicamente distribuída entre os períodos com desvio padrão finito, ausência de restrição de capacidade no tamanho do pedido e ausência de descontos por quantidade na versão básica. A demanda durante o lead time tem média $dL$ e variância $\sigma^2 L$, pois as variâncias de $L$ períodos independentes se somam. Seu desvio padrão é, portanto, $\sigma\sqrt{L}$. Se a demanda é normalmente distribuída por período, a soma de $L$ períodos é normal com esses parâmetros.

Definir $R = dL + z\sigma\sqrt{L}$ faz com que o limiar padronizado da demanda durante o lead time seja $z = (R - dL)/(\sigma\sqrt{L})$. A probabilidade de que a demanda durante o lead time não exceda $R$ é igual a $\Phi(z)$, de modo que escolher $z$ implementa um nível de serviço de ciclo desejado. O estoque de segurança $SS = R - dL = z\sigma\sqrt{L}$ é a folga acima da demanda esperada durante o lead time.

O estoque médio é igual ao estoque de ciclo $Q/2$ mais o estoque de segurança, pois a posição de estoque oscila entre $R$ e $R+Q$, com o estoque disponível diminuindo à taxa $d$ e o reabastecimento o restaurando. O estoque de segurança é mantido como um piso que só é consumido quando a demanda durante o lead time excede sua média. A quantidade do pedido $Q$ pode ser aproximada pelo LEC (EOQ) quando a demanda e os custos são suficientemente determinísticos, mas $Q$ e $R$ desempenham papéis diferentes: $Q$ equilibra o custo de pedido e o custo de manutenção, enquanto $R$ determina o nível de serviço.

## Algoritmo e exemplo resolvido

A cada evento de demanda, atualize o estoque disponível e o estoque em trânsito, calcule a posição de estoque e verifique se ela está em ou abaixo de $R$. Se estiver, faça um pedido de $Q$ unidades. Para definir os parâmetros, estime $d$, $\sigma$ e $L$, escolha $z$ a partir do nível de serviço desejado, calcule o estoque de segurança $z\sigma\sqrt{L}$ e o ponto de pedido $dL + z\sigma\sqrt{L}$ e escolha separadamente $Q$ a partir do equilíbrio de custos ou de um lote prescrito.

Exemplo resolvido. Um sistema de revisão contínua tem fator de segurança $z = 2$, desvio padrão da demanda por período $\sigma = 9$ e lead time $L = 4$ períodos. O estoque de segurança é
$$SS = 2 \times 9 \times \sqrt{4} = 2 \times 9 \times 2 = 36 \text{ unidades}.$$
Se a demanda média é $d = 50$ unidades por período, o ponto de pedido é
$$R = 50 \times 4 + 36 = 200 + 36 = 236 \text{ unidades}.$$
Se a quantidade do pedido é $Q = 400$ unidades, o estoque médio é
<!-- verify: unit suffix and subscripted average-inventory symbol confuse the parser; manual arithmetic gives 236 units -->
$$I_{\text{avg}} = \frac{400}{2} + 36 = 236 \text{ unidades}.$$
A coincidência com o valor numérico do ponto de pedido é incidental para esses números; $R$ e o estoque médio são grandezas distintas.

## Contraexemplo

Usar a fórmula sem a raiz quadrada do lead time subestima o estoque de segurança quando o lead time é longo. Com $\sigma = 9$, $L = 4$ e $z = 2$, o estoque de segurança correto é 36, enquanto usar $z\sigma = 18$ ignora a acumulação de variância ao longo de quatro períodos e dobra o risco de falta de estoque em relação ao nível de serviço declarado.

Uma segunda falha ocorre quando os lead times são aleatórios ou correlacionados com a demanda. Se o próprio lead time do fornecedor tem grande variância, a variância da demanda durante o lead time inclui tanto a variabilidade da demanda ao longo do lead time realizado quanto a variabilidade do próprio lead time. Simplesmente usar $\sigma\sqrt{L}$ com $L$ determinístico subestima o risco. De modo semelhante, se períodos consecutivos de demanda são positivamente correlacionados, a variância da soma ao longo de $L$ períodos excede $L\sigma^2$, de modo que a hipótese de independência falha.

## Erros comuns

Os estudantes frequentemente misturam unidades de tempo, usando um desvio padrão de demanda diária com um lead time anual ou vice-versa. Converta ambos para o mesmo período antes de aplicar $\sigma\sqrt{L}$. Outro erro comum coloca $z\sigma\sqrt{L}$ em $R$, mas esquece de incluí-lo no estoque médio, reportando apenas $Q/2$.

Um erro conceitual frequente confunde nível de serviço de ciclo com taxa de atendimento. O nível de serviço de ciclo controla a probabilidade de não haver falta de estoque por ciclo de reabastecimento, enquanto a taxa de atendimento mede a fração de longo prazo da demanda atendida imediatamente; as duas estão ligadas pela falta esperada, mas não são idênticas. Por fim, esquecer que $R$ inclui a demanda durante o lead time, em vez de ser apenas o estoque de segurança, dispara pedidos sistematicamente cedo ou tarde demais.

## Conceitos relacionados

Políticas de revisão contínua $(Q,R)$ combinam quantidades de pedido do LEC (EOQ) com níveis de serviço inspirados no modelo do jornaleiro e estoque de segurança. A fórmula do estoque de segurança com raiz quadrada é a base do compartilhamento de risco de estoque entre locais e aparece em simulações de estoque multi-echelon e de eventos discretos.
