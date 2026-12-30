# Opções asiáticas de média aritmética e geométrica

As opções asiáticas pagam com base no preço médio do ativo subjacente ao longo de um conjunto de datas de observação, em vez de um único preço no vencimento. A média geométrica tem uma distribuição lognormal tratável sob o movimento browniano geométrico e admite um preço em forma fechada, enquanto a média aritmética é uma soma de preços lognormais correlacionados e normalmente exige métodos numéricos. Pela desigualdade das médias aritmética e geométrica, a média aritmética é pelo menos igual à média geométrica para o mesmo caminho.

## Opções asiáticas de média aritmética e geométrica: definição e hipóteses

Sejam as datas de observação $0<t_1<\dots<t_n=T$ com pesos iguais e seja $S_{t_i}>0$ o preço do ativo subjacente na data $t_i$. A média aritmética é
$$A=\frac{1}{n}\sum_{i=1}^{n}S_{t_i}$$
e a média geométrica é
$$G=\left(\prod_{i=1}^{n}S_{t_i}\right)^{1/n}.$$
Uma opção asiática de compra aritmética com preço de exercício fixo paga $\max(A-K,0)$ no vencimento, enquanto uma opção asiática de compra geométrica paga $\max(G-K,0)$. Sob o movimento browniano geométrico neutro ao risco $dS=(r-q)S\,dt+\sigma S\,dW^{\mathbb{Q}}$, os logaritmos dos preços são conjuntamente normais e $\ln G=\frac{1}{n}\sum_i\ln S_{t_i}$ tem distribuição normal, de modo que $G$ é lognormal e seu preço de compra tem uma forma fechada análoga à de Black-Scholes com um preço a termo e uma variância ajustados. Para $n$ observações igualmente espaçadas ao longo do horizonte $T$ com o processo de preço começando em $t_0=0$, a variância do logaritmo do preço médio é
$$\operatorname{Var}\left(\frac{1}{n}\sum_{i=1}^{n}\ln S_{t_i}\right)=\sigma^2T\,\frac{(n+1)(2n+1)}{6n^2},$$
que tende a $\sigma^2T/3$ quando $n\to\infty$ e é igual a $\sigma^2T$ quando $n=1$ (com $t_1=T$). A média aritmética não tem uma distribuição normal-lognormal simples porque soma lognormais correlacionadas, de modo que os preços de opções asiáticas aritméticas são geralmente calculados por Monte Carlo, diferenças finitas ou ajuste de momentos. As fórmulas supõem negociação contínua, taxa e volatilidade constantes, ausência de saltos, mercados sem fricção e monitoramento contínuo ou discreto igualmente espaçado; quando todos os preços observados são iguais, $A=G$ e ambos os pagamentos coincidem com o pagamento vanilla correspondente àquele preço.

## Opções asiáticas de média aritmética e geométrica: dedução e fórmulas centrais

Para a média geométrica, tomamos logaritmos:
$$\ln G=\frac{1}{n}\sum_{i=1}^{n}\ln S_{t_i}.$$
Seja $X_i=\ln S_{t_i}$ com $t_i=iT/n$ e $X_0=\ln S_0$. Sob o MBG neutro ao risco, $X_i-X_{i-1}=(r-q-\frac{1}{2}\sigma^2)\Delta t+\sigma\sqrt{\Delta t}\,Z_i$ com $Z_i$ normais padrão independentes. Então
$$\frac{1}{n}\sum_{i=1}^{n}X_i=X_0+\left(r-q-\frac{1}{2}\sigma^2\right)T\frac{n+1}{2n}+\sigma\sqrt{\frac{T}{n}}\sum_{j=1}^{n}\frac{n-j+1}{n}Z_j,$$
cuja média é $\ln S_0+(r-q-\frac{1}{2}\sigma^2)T(n+1)/(2n)$ e cuja variância é $\sigma^2 T\frac{1}{n^3}\sum_{j=1}^{n}(n-j+1)^2=\sigma^2T\frac{(n+1)(2n+1)}{6n^2}$. Portanto, $G$ é lognormal com log-média explícita $m_G$ e log-variância $v_G$, e uma opção de compra sobre $G$ com preço de exercício $K$ é precificada por $e^{-rT}[e^{m_G+v_G/2}N(d_1)-KN(d_2)]$ com $d_1=(m_G-\ln K+v_G)/\sqrt{v_G}$ e $d_2=d_1-\sqrt{v_G}$. Quando $n\to\infty$, a soma dos quadrados converge para $\sigma^2T/3$, correspondendo à média geométrica contínua $\exp(\frac{1}{T}\int_0^T\ln S_t\,dt)$; para $n=1$, a fórmula se reduz à variância vanilla de Black-Scholes $\sigma^2T$. Para a média aritmética, a soma de lognormais impede essa redução lognormal simples; o ajuste de momentos aproxima $A$ por uma lognormal com os dois primeiros momentos exatos, e variáveis de controle usando o preço da opção asiática geométrica reduzem a variância de Monte Carlo. A desigualdade $A\ge G$ decorre da desigualdade das médias aritmética e geométrica aplicada às observações positivas, com igualdade se e somente se todos os preços observados forem idênticos.

## Opções asiáticas de média aritmética e geométrica: exemplo resolvido e casos-limite

Suponha que uma ação seja observada em quatro datas com preços de 100, 110, 90 e 120 dólares. A média aritmética é
$$A=\frac{100+110+90+120}{4}=105{,}00\text{ dólares},$$
enquanto a média geométrica é
$$G=(100\times 110\times 90\times 120)^{1/4}=104{,}40\text{ dólares}.$$
A média aritmética excede a média geométrica, como garante a desigualdade das médias aritmética e geométrica, com uma diferença de cerca de 0,17 dólares. Para uma opção asiática geométrica com $\sigma=20$ por cento, horizonte $T=1$ ano e $n=4$ observações igualmente espaçadas, o desvio padrão do logaritmo do preço médio é
$$\sigma\sqrt{T}\sqrt{\frac{(4+1)(2\cdot4+1)}{6\cdot4^2}}
=20(1)\sqrt{\frac{45}{96}}=13{,}69\text{ por cento}.$$
À medida que o número de observações cresce indefinidamente, isso se aproxima de $20/\sqrt{3}\approx 11{,}55$ por cento, o limite da média contínua; quando $n=1$, retorna 20 por cento, a volatilidade terminal vanilla. Se todas as quatro observações fossem iguais a 105 dólares, ambas as médias seriam iguais a 105 dólares e a diferença seria zero.

## Contraexemplo e armadilhas comuns

A afirmação de que as médias aritmética e geométrica do mesmo caminho de preço são intercambiáveis na precificação de opções é falsa. Para as observações 100, 110, 90 e 120, a média aritmética é 105,00 dólares e a média geométrica é 104,40 dólares; para um preço de exercício de 105 dólares, a opção asiática de compra aritmética paga $\max(105-105,0)=0$, enquanto a opção asiática de compra geométrica também paga zero, mas para um preço de exercício de 104 dólares a opção de compra aritmética paga cerca de 1,00 dólar, enquanto a opção de compra geométrica paga cerca de 0,82 dólares. De modo mais geral, como $A\ge G$ em todos os caminhos, o pagamento de uma opção asiática de compra aritmética é pelo menos o pagamento da opção asiática de compra geométrica para o mesmo preço de exercício, e eles são iguais apenas quando todas as observações são idênticas. O exemplo usa preços positivos e a convenção padrão de média com pesos iguais, de modo que isola a desigualdade estrita MA-MG em vez de um problema com a construção do caminho.

### Erro comum

Um erro comum é supor que a média aritmética de preços lognormais é ela própria lognormal e aplicar a fórmula de Black-Scholes a ela, o que fornece uma aproximação e não um preço exato. Outro erro é usar a volatilidade vanilla $\sigma$ para a média geométrica; a média reduz a log-variância por um fator que depende do número e do espaçamento das observações, variando de um para uma única observação até um terço no limite contínuo. Para monitoramento discreto, também é errado supor observações de preço independentes com variância $\sigma^2T$; os logaritmos dos preços são correlacionados porque compartilham incrementos anteriores. Por fim, opções asiáticas com preço de exercício fixo e flutuante têm convenções de pagamento diferentes e exigem que o tratamento do preço de exercício seja compatível na fórmula de precificação.

## Conceitos relacionados

Esta aula se baseia no movimento browniano geométrico, na fórmula de Black-Scholes e em esperanças neutras ao risco. Ela conduz à precificação de opções dependentes da trajetória por Monte Carlo e diferenças finitas, a variáveis de controle usando médias geométricas e a aproximações de swaps de volatilidade e variância que usam médias realizadas de log-retornos.
