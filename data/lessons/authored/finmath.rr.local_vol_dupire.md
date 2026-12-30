# Volatilidade local e a equação de Dupire

Modelos de volatilidade local especificam o coeficiente de difusão instantâneo como uma função determinística do preço da ação e do tempo. A equação de Dupire extrai essa função de forma única a partir de uma superfície completa de preços de opções de compra europeias, enquanto a relação de Breeden-Litzenberger liga a convexidade em relação ao preço de exercício à densidade de probabilidade neutra ao risco. Juntas, elas mostram como o sorriso de volatilidade pode ser codificado em uma difusão de um fator.

## Volatilidade local e a equação de Dupire: definição e hipóteses

Seja $C(K,T)$ o preço de uma opção de compra europeia com preço de exercício $K>0$ e vencimento $T>0$ sobre uma ação que paga dividendo contínuo com rendimento $q\ge0$ e taxa livre de risco $r\in\mathbb{R}$. Em um modelo de volatilidade local, a ação segue
$$\frac{dS_t}{S_t}=(r-q)\,dt+\sigma_{\text{loc}}(S_t,t)\,dW_t^{\mathbb{Q}},$$
onde $\sigma_{\text{loc}}$ é uma função determinística do preço e do tempo. A equação de Dupire relaciona a variância local às derivadas do preço da opção de compra:
$$\frac{\partial C}{\partial T}=\frac{1}{2}\sigma_{\text{loc}}^2(K,T)K^2\frac{\partial^2 C}{\partial K^2}-(r-q)K\frac{\partial C}{\partial K}-qC.$$
Resolvendo para a variância local quando o denominador é não nulo, obtém-se
$$\sigma_{\text{loc}}^2(K,T)=\frac{\frac{\partial C}{\partial T}+(r-q)K\frac{\partial C}{\partial K}+qC}{\frac{1}{2}K^2\frac{\partial^2 C}{\partial K^2}}.$$
No caso de taxa e dividendo nulos, isso se simplifica para $\sigma_{\text{loc}}^2=2(\partial C/\partial T)/(K^2\partial^2C/\partial K^2)$. A relação de Breeden-Litzenberger fornece a densidade neutra ao risco de $S_T$ no preço de exercício $K$ como
$$\rho_T(K)=e^{rT}\frac{\partial^2 C}{\partial K^2}.$$
O sorriso de variância implícita total costuma ser escrito como $w(k)=\sigma_{\text{imp}}^2(k)T$ em log-dinheiro $k=\ln(K/F)$, com inclinação $dw/dk$ governando a assimetria da volatilidade local. As fórmulas exigem uma superfície de preços suave e livre de arbitragem, com convexidade em relação ao preço de exercício estritamente positiva $\partial^2C/\partial K^2>0$, derivadas regulares e condições de contorno adequadas; se a convexidade em relação ao preço de exercício for negativa, a densidade implícita e a variância local são inválidas e a superfície admite arbitragem. Quando a volatilidade implícita é constante entre preços de exercício e vencimentos, $\sigma_{\text{loc}}$ é constante e igual a essa volatilidade implícita; quando o sorriso varia, a volatilidade local geralmente difere da volatilidade implícita e depende tanto do preço de exercício quanto do vencimento.

## Volatilidade local e a equação de Dupire: dedução e fórmulas centrais

A relação de Breeden-Litzenberger decorre de derivar duas vezes o preço neutro ao risco da opção de compra $C(K,T)=e^{-rT}E^{\mathbb{Q}}[(S_T-K)^+]$ em relação a $K$. A primeira derivada é $-e^{-rT}\mathbb{Q}(S_T>K)$ e a segunda derivada é $e^{-rT}$ vezes a densidade $\rho_T(K)$ de $S_T$ em $K$ (para uma distribuição contínua), de modo que $\rho_T(K)=e^{rT}C_{KK}$. Para deduzir a equação de Dupire, escreve-se a representação martingal do preço da opção de compra e usa-se a fórmula de Tanaka-Meyer ou deriva-se a equação de Fokker-Planck para a densidade de transição. A densidade $\rho(t,S)$ da difusão de volatilidade local satisfaz a equação de Kolmogorov direta
$$\frac{\partial\rho}{\partial t}=-\frac{\partial}{\partial S}\left((r-q)S\rho\right)+\frac{1}{2}\frac{\partial^2}{\partial S^2}\left(\sigma_{\text{loc}}^2(S,t)S^2\rho\right).$$
Integrando essa equação contra $(S-K)^+$ em $S$ de $K$ até o infinito, integrando por partes usando as derivadas do payoff e os termos de contorno, obtém-se
$$C_T=\frac{1}{2}\sigma_{\text{loc}}^2(K,T)K^2C_{KK}-(r-q)KC_K-qC,$$
após usar a deriva neutra ao risco $r-q$ para cancelar o termo restante da opção de compra. Resolvendo para $\sigma_{\text{loc}}^2$, obtém-se a fórmula de Dupire. A relação de inclinação do sorriso para a variância total é obtida derivando $w(k)=\sigma_{\text{imp}}^2T$; em parametrizações polinomiais simples $w(k)=a+bk^2$, a derivada é $dw/dk=2bk$, que é zero no dinheiro e muda de sinal nas asas.

## Volatilidade local e a equação de Dupire: exemplo resolvido e casos de contorno

Suponha que uma superfície de opções de compra com taxa e dividendo nulos tenha preço de exercício $K=100$ dólares, derivada temporal $\partial C/\partial T=2,00$ dólares por ano e convexidade em relação ao preço de exercício $\partial^2 C/\partial K^2=0,02$ por dólar. A fórmula simplificada de Dupire fornece
$$\sigma_{\text{loc}}^2=\frac{2(2)}{100^2(0,02)}=0,02,$$
de modo que a volatilidade local é $\sigma_{\text{loc}}=\sqrt{0,02}=14,14$ por cento. Se o sorriso de variância implícita total for parametrizado como $w(k)=a+0,50k^2$, então em log-dinheiro $k=0,20$ a inclinação é
$$\frac{dw}{dk}=2(0,50)(0,20)=0,20.$$
Para a relação de densidade, se $r=5$ por cento, $T=1$ e a segunda derivada em relação ao preço de exercício for 0,01 por dólar, Breeden-Litzenberger fornece
$$\rho_1(K)=e^{0,05}(0,01)=0,01,$$
uma densidade neutra ao risco positiva. No caso limite de uma superfície de volatilidade implícita plana com $\sigma$ constante, Dupire retorna $\sigma_{\text{loc}}=\sigma$; à medida que a convexidade em relação ao preço de exercício tende a zero, a fórmula da variância local torna-se singular porque a densidade implícita se anula, de modo que a superfície deve ser tratada com cuidado nas asas.

## Contraexemplo e armadilhas comuns

A afirmação de que qualquer função suave $C(K,T)$ pode servir como superfície de preços de opções de compra com uma volatilidade local real é falsa. A relação de Breeden-Litzenberger exige $\partial^2C/\partial K^2\ge0$, pois ela é igual a $e^{-rT}$ vezes uma densidade de probabilidade. Se uma superfície proposta tiver uma região em que os preços das opções de compra são côncavos em relação ao preço de exercício, então $\partial^2C/\partial K^2<0$, a densidade neutra ao risco implícita é negativa e a fórmula de Dupire produziria uma variância local negativa $\sigma_{\text{loc}}^2<0$, que não pode corresponder a nenhuma difusão real. Tal superfície viola a não arbitragem estática (spreads borboleta com custo negativo) antes mesmo de se considerar a volatilidade local. O contraexemplo satisfaz a diferenciabilidade da superfície, mas falha na convexidade, isolando a restrição de arbitragem de que o denominador de Dupire deve ser positivo.

### Erro comum

Um erro comum é igualar a volatilidade local à volatilidade implícita no mesmo preço de exercício e vencimento. A fórmula de Dupire deriva os preços das opções de compra em relação tanto ao vencimento quanto ao preço de exercício, de modo que um sorriso com estrutura a termo não nula produz uma superfície de volatilidade local que difere da superfície de volatilidade implícita, especialmente próximo do dinheiro e nas asas. Outro erro é omitir os termos $(r-q)KC_K+qC$ quando as taxas ou os dividendos são não nulos, o que enviesa a variância local; de forma semelhante, usar o log-dinheiro $k$ como se fosse o preço de exercício $K$ sem converter as derivadas introduz erros. Por fim, interpolar volatilidades implícitas sem impor convexidade em relação ao preço de exercício ou arbitragem de calendário pode gerar variância local negativa e hedges instáveis, de modo que suavização e verificações de arbitragem são essenciais antes de aplicar a equação de Dupire.

## Conceitos relacionados

Esta aula se baseia em volatilidade implícita, na fórmula de Black-Scholes e em densidades neutras ao risco. Ela se conecta ao sorriso e à assimetria observados nos mercados de opções, a modelos de volatilidade estocástica como o de Heston que geram sorrisos, e à precificação por Monte Carlo e diferenças finitas com volatilidade local usada para opções exóticas e americanas.
