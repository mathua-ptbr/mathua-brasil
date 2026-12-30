# Dividendos contínuos e opções de câmbio de Garman-Kohlhagen

Um rendimento de dividendos contínuo reduz a taxa de crescimento ex-dividendos da ação e diminui o custo de carregamento do ativo subjacente. A fórmula de Merton ajusta o modelo de Black-Scholes descontando o preço da ação pelo rendimento de dividendos e deslocando a tendência em d1 e d2. Garman-Kohlhagen aplica a mesma estrutura ao câmbio, em que a taxa de juros estrangeira desempenha o papel de um rendimento de dividendos contínuo.

## Dividendos contínuos e opções de câmbio de Garman-Kohlhagen: definição e hipóteses

Seja $S>0$ o preço da ação, $q\ge0$ um rendimento de dividendos contínuo, $r\in\mathbb{R}$ a taxa livre de risco capitalizada continuamente, $\sigma>0$ a volatilidade, $T>0$ o vencimento e $K>0$ o preço de exercício. Os preços de compra (call) e de venda (put) europeus de Merton com rendimento de dividendos são
$$C=Se^{-qT}N(d_1)-Ke^{-rT}N(d_2),\qquad P=Ke^{-rT}N(-d_2)-Se^{-qT}N(-d_1),$$
em que
$$d_1=\frac{\ln(S/K)+(r-q+\frac{1}{2}\sigma^2)T}{\sigma\sqrt{T}},\qquad d_2=d_1-\sigma\sqrt{T}.$$
A relação de paridade put-call com dividendos é $C+Ke^{-rT}=P+Se^{-qT}$, que decorre somando as duas fórmulas e usando $N(x)+N(-x)=1$. Para as opções de câmbio de Garman-Kohlhagen, seja $S$ o preço em moeda doméstica de uma unidade de moeda estrangeira, $K$ o preço de exercício em moeda doméstica, $r_d$ a taxa livre de risco doméstica, $r_f$ a taxa livre de risco estrangeira e $\sigma$ a volatilidade da taxa de câmbio. Então o preço da call é
$$C_{\text{FX}}=Se^{-r_fT}N(d_1)-Ke^{-r_dT}N(d_2)$$
com $d_1=[\ln(S/K)+(r_d-r_f+\frac{1}{2}\sigma^2)T]/(\sigma\sqrt{T})$ e $d_2=d_1-\sigma\sqrt{T}$, e o preço da put é $Ke^{-r_dT}N(-d_2)-Se^{-r_fT}N(-d_1)$. Ambas as fórmulas supõem taxas e rendimento constantes, acumulação contínua de dividendos ou de juros estrangeiros, exercício europeu, movimento browniano geométrico sob a medida neutra ao risco e ausência de saltos ou custos de transação. Quando $q=0$, Merton se reduz a Black-Scholes; quando $q=r$, o termo de tendência se cancela em $d_1$; para câmbio, quando $r_d=r_f$, a fórmula se reduz a Black-Scholes com rendimento de dividendos nulo. Um rendimento de dividendos mais alto reduz os preços das calls e aumenta os preços das puts, porque diminui o valor ex-dividendos da ação, mas não o pagamento fixo do preço de exercício.

## Dividendos contínuos e opções de câmbio de Garman-Kohlhagen: dedução e fórmulas centrais

Sob a medida neutra ao risco, a ação com rendimento de dividendos contínuo segue $dS=(r-q)S\,dt+\sigma S\,dW^{\mathbb{Q}}$, de modo que seu preço descontado pelo risco é $e^{-qt}S_t$ em vez de $S_t$ propriamente dito. Integrando a EDE, obtém-se $S_T=S\exp((r-q-\frac{1}{2}\sigma^2)T+\sigma\sqrt{T}Z)$ com $Z\sim\mathcal{N}(0,1)$. O preço da call é a esperança descontada de $(S_T-K)^+$. Usando a mesma integral lognormal do Black-Scholes, mas com $r-q$ no lugar de $r$, e multiplicando o termo da ação por $e^{-qT}$, obtém-se a fórmula de Merton. De modo equivalente, defina o ativo subjacente ajustado por dividendos $\tilde S_t=e^{-q(T-t)}S_t$; ele tem tendência $r$ e a mesma volatilidade, então Black-Scholes se aplica a $\tilde S$ com preço de exercício $K$ e taxa $r$, produzindo $Se^{-qT}N(d_1)-Ke^{-rT}N(d_2)$. No caso do câmbio, a moeda estrangeira é um ativo que paga a taxa de juros estrangeira $r_f$ continuamente, como um rendimento de dividendos; a precificação com o numerário do mercado monetário doméstico fornece $Se^{-r_fT}N(d_1)-Ke^{-r_dT}N(d_2)$. A fórmula da put decorre da paridade put-call para taxas de câmbio ou da integração direta de $(K-S_T)^+$. Para dividendos discretos, o rendimento contínuo é uma aproximação conveniente entre as datas ex-dividendos; o tratamento exato exige subtrair o valor presente dos dividendos discretos conhecidos, como na lição anterior sobre dividendos discretos.

## Dividendos contínuos e opções de câmbio de Garman-Kohlhagen: exemplo resolvido e casos-limite

Tome $S=100$, $K=100$, $r=5$ por cento, $q=2$ por cento, $\sigma=20$ por cento e $T=1$ ano. Então
$$d_1=\frac{0+(0.05-0.02+0.02)}{0.20}=0.25,\qquad d_2=0.25-0.20=0.05.$$
Usando $N(0.25)\approx 0.5987$ e $N(0.05)\approx 0.5199$, o preço da call é
$$C=100e^{-0.02}(0.5987)-100e^{-0.05}(0.5199)=9.23\text{ dólares},$$
e o preço da put é
$$P=100e^{-0.05}N(-0.05)-100e^{-0.02}N(-0.25)=6.33\text{ dólares}.$$
Para comparação, com rendimento de dividendos nulo, os mesmos dados fornecem call de 10,45 dólares e put de 5,57 dólares, de modo que o rendimento de dividendos de 2 por cento reduz a call e aumenta a put em cerca de 1,22 dólares e 0,76 dólares, respectivamente, preservando a paridade ajustada $C-P=Se^{-qT}-Ke^{-rT}$. Para um exemplo de Garman-Kohlhagen com preço à vista $S=1.20$, preço de exercício $K=1.20$, taxa doméstica de 4 por cento, taxa estrangeira de 2 por cento, volatilidade de 10 por cento e um ano até o vencimento, $d_1=(0.04-0.02+0.005)/0.10=0.25$ e $d_2=0.15$, resultando em um preço de call de
$$C_{\text{FX}}=1.20e^{-0.02}N(0.25)-1.20e^{-0.04}N(0.15)=0.0590$$
em moeda doméstica por unidade de moeda estrangeira. No caso-limite $q=0$, a call de Merton é igual à call padrão de Black-Scholes, 10,45; quando $q=r$, o preço a termo é igual ao preço à vista e a call se torna uma call sobre um ativo com tendência nula.

## Contraexemplo e armadilhas comuns

A afirmação de que um rendimento de dividendos contínuo afeta calls e puts na mesma direção é falsa. Aumentar $q$ de 0 para 2 por cento reduz a call europeia de 10,45 para 9,23 dólares, porque o termo da ação $Se^{-qT}$ diminui enquanto o desconto do preço de exercício permanece inalterado, mas aumenta a put de 5,57 para 6,33 dólares, porque a put se beneficia do menor valor ex-dividendos da ação sob seu preço de exercício fixo. A paridade put-call com o termo $Se^{-qT}$ reflete ambos os movimentos de forma consistente. O exemplo usa preço de exercício e vencimento positivos, taxas constantes e um rendimento de dividendos válido, de modo que isola o efeito assimétrico dos dividendos sobre calls e puts.

### Erro comum

Um erro comum é omitir o rendimento de dividendos da tendência de $d_1$ mantendo $Se^{-qT}$, ou subtrair um dividendo discreto em dólares de $S$ e depois também descontar a um rendimento contínuo, o que conta a receita duas vezes. Em opções de câmbio, um erro frequente é inverter as taxas doméstica e estrangeira ou tratar a taxa estrangeira como taxa de desconto sobre o preço de exercício, em vez de como rendimento de dividendos sobre a taxa de câmbio à vista; a taxa doméstica desconta o preço de exercício doméstico e a taxa estrangeira desconta o ativo estrangeiro. Outro erro é aplicar a fórmula de Merton a opções americanas ou a dividendos discretos sem verificar os efeitos de exercício antecipado e de timing. Por fim, no modelo de ações o preço a termo é igual ao preço à vista quando $q=r$, e no modelo de câmbio é igual ao preço à vista quando $r_d=r_f$; essas são verificações úteis de fronteira para as convenções de sinal.

## Conceitos relacionados

Esta lição se baseia na fórmula de Black-Scholes, na paridade put-call e na precificação a termo pelo custo de carregamento. Ela conduz à precificação de opções sobre índices de ações com rendimento de dividendos, à precificação de opções de câmbio e aos modelos de volatilidade local e volatilidade estocástica que generalizam a hipótese de volatilidade constante, mantendo a estrutura de dividendos e taxas.
