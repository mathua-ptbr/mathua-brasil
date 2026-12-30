# Fórmula de precificação em forma fechada de Black-Scholes

A fórmula de Black-Scholes resolve a EDP de Black-Scholes para opções de compra e de venda europeias sobre uma ação que não paga dividendos. Ela expressa o preço da opção em termos do preço atual da ação, do preço de exercício, da taxa, da volatilidade e do tempo até o vencimento, por meio da função de distribuição acumulada normal padrão avaliada em d1 e d2.

## Fórmula de precificação em forma fechada de Black-Scholes: definição e hipóteses

Seja $S>0$ o preço atual da ação, $K>0$ o preço de exercício, $r\in\mathbb{R}$ a taxa livre de risco com capitalização contínua, $\sigma>0$ a volatilidade e $T>0$ o tempo até o vencimento. Defina
$$d_1=\frac{\ln(S/K)+(r+\frac{1}{2}\sigma^2)T}{\sigma\sqrt{T}},\qquad d_2=d_1-\sigma\sqrt{T}.$$
Seja $N(x)$ a função de distribuição acumulada normal padrão. Os preços de Black-Scholes de uma opção de compra e de uma opção de venda europeias são
$$C=SN(d_1)-Ke^{-rT}N(d_2),\qquad P=Ke^{-rT}N(-d_2)-SN(-d_1).$$
Aqui $N(d_2)$ é a probabilidade neutra ao risco de que a opção de compra termine dentro do dinheiro e não é o delta da opção de compra; o delta é $N(d_1)$. A fórmula supõe que a ação segue um movimento browniano geométrico com $\sigma$ e $r$ constantes, não paga dividendos, a opção é europeia, os mercados são sem fricção, a negociação é contínua, a venda a descoberto é permitida e não há saltos nem custos de transação. Quando $T\to 0$, o preço tende ao valor intrínseco descontado ou ao pagamento no vencimento; quando $\sigma\to 0$, a opção de compra tende a $e^{-rT}\max(S e^{rT}-K,0)$; os limites de opção profundamente dentro ou fora do dinheiro são governados por $N(d_1)$ e $N(d_2)$ próximos de zero ou de um. A relação de paridade put-call $C+K e^{-rT}=P+S$ vale identicamente para essas fórmulas.

## Fórmula de precificação em forma fechada de Black-Scholes: dedução e fórmulas centrais

Sob a medida neutra ao risco, o preço terminal é $S_T=S\exp((r-\frac{1}{2}\sigma^2)T+\sigma\sqrt{T}Z)$ com $Z\sim\mathcal{N}(0,1)$. O preço da opção de compra é a esperança neutra ao risco descontada
$$C=e^{-rT}E^{\mathbb{Q}}[(S_T-K)^+]=e^{-rT}\int_{Z>z^*}(S e^{(r-\frac{1}{2}\sigma^2)T+\sigma\sqrt{T}z}-K)\phi(z)\,dz,$$
onde $z^*=(\ln(K/S)-(r-\frac{1}{2}\sigma^2)T)/(\sigma\sqrt{T})=-d_2$. Separando a integral no termo da ação e no termo do preço de exercício e completando quadrados na exponencial, obtém-se $SN(d_1)-Ke^{-rT}N(d_2)$, com as duas integrais normais dando $N(d_2)$ e $N(d_1)$. Alternativamente, mudando as variáveis $y=\ln S_t$ e $t\to T-t$, transforma-se a EDP de Black-Scholes na equação do calor, cuja solução fundamental é a densidade normal; integrando contra o pagamento terminal, obtém-se a mesma fórmula. A fórmula da opção de venda decorre tanto repetindo a esperança com $(K-S_T)^+$ quanto substituindo a fórmula da opção de compra na paridade put-call.

## Fórmula de precificação em forma fechada de Black-Scholes: exemplo resolvido e casos-limite

Tome $S=100$, $K=100$, $r=5$ por cento, $\sigma=20$ por cento e $T=1$ ano. Então
$$d_1=\frac{\ln(1)+(0.05+0.02)}{0.20}=0.35,\qquad d_2=0.35-0.20=0.15.$$
Usando os valores da normal padrão $N(0.35)\approx 0.6368$ e $N(0.15)\approx 0.5596$, o preço da opção de compra é
$$C=100(0.6368)-100e^{-0.05}(0.5596)=10.45\text{ dólares}.$$
O preço da opção de venda é
$$P=100e^{-0.05}N(-0.15)-100N(-0.35)=5.57\text{ dólares},$$
e a paridade se confirma: $C-P=10.45-5.57=4.88\approx S-Ke^{-rT}=100-95.12=4.88$. No limite $\sigma\to 0$, o valor da opção de compra se aproxima de $\max(S-Ke^{-rT},0)$; quando $T\to 0$, aproxima-se de $\max(S-K,0)$; quando $S\to\infty$, a opção de compra se aproxima de $S-Ke^{-rT}$ e, quando $S\to 0$, aproxima-se de zero.

## Contraexemplo e armadilhas comuns

A afirmação de que a fórmula de Black-Scholes para a opção de venda europeia também fornece o preço de uma opção de venda americana é falsa. Considere uma opção de venda americana profundamente dentro do dinheiro com $K=110$, $S=100$, $r=5$ por cento e volatilidade pequena. O exercício imediato paga 10 dólares, enquanto esperar desconta o pagamento do preço de exercício e expõe o titular à recuperação da ação; em uma comparação de um passo, o valor americano pode ser estritamente maior que o valor europeu. Como a fórmula em forma fechada supõe exercício europeu e ausência de parada antecipada, ela pode subestimar a opção de venda americana. O exemplo satisfaz as próprias hipóteses da fórmula europeia, mas viola a restrição de exercício europeu, que é exatamente a hipótese que falha para a opção americana.

### Erro comum

Um erro comum é interpretar $N(d_2)$ como o delta da opção; o delta é $N(d_1)$ e $N(d_2)$ é a probabilidade de exercício neutra ao risco. Outros erros frequentes são usar o tempo em dias em vez de anos, dividir a taxa por 252 ou 365 quando a fórmula espera uma taxa anual com capitalização contínua, usar uma taxa discreta anual sem converter $Ke^{-rT}$, ou aplicar a fórmula a uma opção americana ou a uma ação com dividendos sem substituir $S$ por $Se^{-qT}$ e ajustar o drift. Verifique sempre a paridade put-call como conferência aritmética dos dois preços.

## Conceitos relacionados

Esta aula resolve a EDP de Black-Scholes-Merton e se conecta à avaliação neutra ao risco e à paridade put-call. Ela é a base para as gregas das opções, a volatilidade implícita, as variantes com dividendos e câmbio, a representação de Feynman-Kac, os modelos de volatilidade local e o limite binomial de múltiplos passos.
