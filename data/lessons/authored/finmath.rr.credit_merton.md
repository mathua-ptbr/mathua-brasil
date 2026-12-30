# Risco de crédito estrutural e modelo de inadimplência de Merton

O modelo estrutural de Merton trata o patrimônio líquido de uma empresa como uma opção de compra sobre seus ativos, com o valor nominal da dívida como preço de exercício. A inadimplência ocorre no vencimento da dívida se o valor dos ativos cair abaixo do pagamento prometido. Essa interpretação de responsabilidade limitada vincula diretamente o valor do patrimônio líquido, o valor da dívida com risco, a distância até a inadimplência e a probabilidade de inadimplência ao arcabouço de precificação de Black-Scholes.

## Risco de crédito estrutural e modelo de inadimplência de Merton: definição e hipóteses

Seja o valor dos ativos da empresa $V_t$ seguindo um movimento browniano geométrico
$$dV_t=\mu V_t\,dt+\sigma V_t\,dW_t$$
com volatilidade dos ativos $\sigma>0$ e retorno esperado dos ativos $\mu$. A empresa possui uma única classe de dívida de cupom zero com valor nominal $D>0$ vencendo em $T$ e sem cupons intermediários. No vencimento, os detentores do patrimônio líquido recebem $\max(V_T-D,0)$, pois a responsabilidade limitada permite que eles deixem de pagar em vez de pagar mais do que a empresa vale. O valor do patrimônio líquido é, portanto, uma opção de compra europeia sobre os ativos da empresa, com ativo-objeto $V$, preço de exercício $D$, taxa $r$ e volatilidade $\sigma$:
$$E=V N(d_1)-De^{-rT}N(d_2),\qquad
d_1=\frac{\ln(V/D)+(r+\frac{1}{2}\sigma^2)T}{\sigma\sqrt{T}},\quad d_2=d_1-\sigma\sqrt{T}.$$
O valor da dívida com risco é $D_{\text{risky}}=V-E$, que equivale a um título livre de risco menos uma opção de venda sobre os ativos. Sob a medida neutra ao risco, a probabilidade de inadimplência no vencimento é
$$\mathbb{Q}(V_T<D)=N(-d_2).$$
A distância até a inadimplência física utiliza o retorno esperado dos ativos $\mu$:
$$DD=\frac{\ln(V/D)+(\mu-\frac{1}{2}\sigma^2)T}{\sigma\sqrt{T}},$$
e $N(-DD)$ fornece uma probabilidade de inadimplência física aproximada sob a distribuição lognormal dos ativos. O modelo pressupõe valor dos ativos seguindo um MBG contínuo, estrutura de dívida simples conhecida com inadimplência apenas no vencimento, prioridade absoluta, ausência de custos de falência, taxa e volatilidade constantes e mercados sem fricções. Ele não captura inadimplência intermediária, múltiplos vencimentos de dívida ou taxas de juros estocásticas; extensões adicionam barreiras de primeira passagem, risco de saltos ou intensidade de forma reduzida.

## Risco de crédito estrutural e modelo de inadimplência de Merton: dedução e fórmulas centrais

O pagamento do patrimônio líquido no vencimento é $(V_T-D)^+$, o mesmo pagamento de uma opção de compra europeia sobre um ativo com preço $V_T$ e preço de exercício $D$. Aplicando a fórmula de Black-Scholes, obtém-se $E=VN(d_1)-De^{-rT}N(d_2)$ com os $d_1,d_2$ indicados. Os detentores da dívida recebem $D$ se $V_T\ge D$ e $V_T$ se $V_T<D$, de modo que seu pagamento é $\min(V_T,D)=D-\max(D-V_T,0)$, o pagamento de um título de cupom zero livre de risco menos uma opção de venda europeia sobre os ativos da empresa. Pela paridade put-call, $D_{\text{risky}}=V-E=De^{-rT}-P$, o que mostra que o spread de crédito é o rendimento que compensa o valor da opção de venda. Sob a medida neutra ao risco, $\ln(V_T/V)$ é normal com média $(r-\frac{1}{2}\sigma^2)T$ e variância $\sigma^2T$, logo
$$\mathbb{Q}(V_T<D)=\mathbb{Q}\left(\frac{\ln(V_T/V)-(r-\frac{1}{2}\sigma^2)T}{\sigma\sqrt{T}}<\frac{\ln(D/V)-(r-\frac{1}{2}\sigma^2)T}{\sigma\sqrt{T}}\right)=N(-d_2),$$
pois o limiar padronizado é igual a $-d_2$ após substituir as definições de $d_1$ e $d_2$. A distância até a inadimplência usa a mesma padronização com o drift físico $\mu$, e os spreads de crédito podem ser calculados comparando o rendimento prometido da dívida com a taxa livre de risco. No limite $V\gg D$, o patrimônio líquido se aproxima de $V-De^{-rT}$ e a probabilidade de inadimplência tende a zero; à medida que $V/D$ cai, o patrimônio líquido tende a zero e a dívida se aproxima do valor da empresa menos a recuperação.

## Risco de crédito estrutural e modelo de inadimplência de Merton: exemplo resolvido e casos-limite

Suponha que uma empresa tenha valor de ativos $V=150$ dólares, valor nominal da dívida $D=100$ dólares vencendo em um ano, taxa livre de risco $r=5$ por cento e volatilidade dos ativos $\sigma=30$ por cento. Então
$$d_1=\frac{\ln(150/100)+(0,05+\frac{1}{2}(0,30)^2)}{0,30}=\frac{0,4055+0,095}{0,30}=1,668,$$
e $d_2=1,668-0,30=1,368$. Com $N(d_1)\approx 0,9524$ e $N(d_2)\approx 0,9144$, o valor do patrimônio líquido é
$$E=150(0,9524)-100e^{-0,05}(0,9144)=55,88\text{ dólares}.$$
A probabilidade de inadimplência neutra ao risco é $N(-d_2)=1-N(d_2)\approx 8,56$ por cento. Se o retorno esperado dos ativos for $\mu=10$ por cento, a distância até a inadimplência física é
$$DD=\frac{\ln(1,5)+(0,10-\frac{1}{2}(0,30)^2)}{0,30}=1,53,$$
o que corresponde a uma probabilidade de inadimplência física $N(-DD)$ menor que a probabilidade neutra ao risco quando o retorno esperado dos ativos excede a taxa livre de risco. No limite $D\to0$, o patrimônio líquido se aproxima do valor total dos ativos $V$, a dívida com risco se aproxima de $De^{-rT}$ e a probabilidade de inadimplência tende a zero; quando $V$ cai muito abaixo de $D$, o patrimônio líquido tende a zero e a probabilidade de inadimplência tende a um.

## Contraexemplo e armadilhas comuns

A afirmação de que a probabilidade de inadimplência neutra ao risco $N(-d_2)$ de Merton é igual à frequência de inadimplência do mundo real para qualquer drift dos ativos é falsa. Duas empresas com os mesmos $V,D,\sigma,T,r$ têm o mesmo valor de patrimônio líquido e a mesma probabilidade neutra ao risco $N(-d_2)$, independentemente de seus drifts físicos dos ativos, mas uma empresa com retorno esperado dos ativos $\mu=10$ por cento tem distância até a inadimplência física 1,53 e probabilidade de inadimplência física $N(-1,53)$, enquanto outra com $\mu=2$ por cento tem distância até a inadimplência menor e probabilidade de inadimplência física maior. Ambas satisfazem o modelo de MBG para o valor dos ativos; a diferença está na medida usada para tomar a esperança. Probabilidades neutras ao risco são apropriadas para precificar derivativos e spreads de crédito, enquanto probabilidades físicas exigem o drift físico e podem diferir materialmente.

### Erro comum

Um erro comum é usar o retorno esperado físico $\mu$ na fórmula de Black-Scholes para o valor do patrimônio líquido, o que contaria o prêmio de risco duas vezes; a precificação de opções usa a taxa livre de risco $r$ em $d_1,d_2$, enquanto a distância até a inadimplência como estatística de gestão de risco pode usar o drift físico $\mu$. Outro erro é confundir volatilidade dos ativos com volatilidade do patrimônio líquido; a volatilidade do patrimônio líquido é uma função não linear da volatilidade dos ativos e da alavancagem, tipicamente maior que a volatilidade dos ativos devido ao efeito de alavancagem da opção de compra. O modelo também pressupõe um único título de cupom zero e inadimplência apenas no vencimento, de modo que aplicá-lo a empresas com cupons, múltiplos vencimentos, dividendos ou inadimplência intermediária exige extensões estruturais ou modelos de intensidade de forma reduzida.

## Conceitos relacionados

Esta aula baseia-se na fórmula de Black-Scholes, na paridade put-call e na avaliação de dívida de cupom zero. Ela conduz a modelos de intensidade de crédito de forma reduzida e credit default swaps, à pontuação de crédito por distância até a inadimplência, a modelos estruturais de primeira passagem com barreiras de inadimplência e à precificação de títulos corporativos com risco e derivativos de crédito.
