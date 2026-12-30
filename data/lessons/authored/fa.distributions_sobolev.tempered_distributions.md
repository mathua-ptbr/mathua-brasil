# Distribuições temperadas

Distribuições temperadas são funcionais lineares contínuos sobre o espaço de Schwartz de funções suaves de decaimento rápido. Elas incluem todos os polinômios, funções localmente integráveis de crescimento polinomial e derivadas da delta, e são fechadas sob transformada de Fourier e derivação.

## Espaço de Schwartz e distribuições temperadas

O espaço de Schwartz $\mathcal{S}(\mathbb{R}^n)$ consiste em funções suaves $\varphi$ tais que $\sup_{x\in\mathbb{R}^n}|x^\alpha\partial^\beta\varphi(x)|<\infty$ para todos os multi-índices $\alpha,\beta$. É um espaço de Fréchet com a família enumerável de seminormas $p_{\alpha,\beta}(\varphi)=\sup_x|x^\alpha\partial^\beta\varphi(x)|$. Uma **distribuição temperada** é um funcional linear contínuo $T:\mathcal{S}(\mathbb{R}^n)\to\mathbb{C}$. Continuidade significa que existem finitamente muitos multi-índices e uma constante $C$ com $|T(\varphi)|\le C\sum p_{\alpha_i,\beta_i}(\varphi)$. Toda função de Schwartz é temperada, todo polinômio define uma distribuição temperada, e toda função localmente integrável $f$ que satisfaz uma cota de crescimento polinomial $|f(x)|\le C(1+|x|)^N$ é temperada. A distribuição delta e todas as suas derivadas são temperadas. O grau de escala da derivada $D^k\delta$ em $\mathbb{R}^n$ é $n+k$; com $n=4$ e $k=12$ isso dá 16. Sob dilatação, $\delta$ escala como $\lambda^{-n}$ e cada derivada acrescenta um ao grau de escala.

## Operações sobre distribuições temperadas

Distribuições temperadas são fechadas sob derivação, multiplicação por polinômios, dilatação e mudanças lineares de variáveis. A derivação é definida por $(\partial_jT)(\varphi)=-T(\partial_j\varphi)$ e preserva a temperabilidade porque $\partial_j\varphi$ é novamente de Schwartz. A multiplicação por um polinômio $p$ é definida por $(pT)(\varphi)=T(p\varphi)$ e preserva a temperabilidade porque a multiplicação por $p$ leva funções de Schwartz em funções de Schwartz; a estimativa resultante usa o crescimento polinomial de $p$ contra as seminormas de Schwartz. Multiplicadores suaves mais gerais devem satisfazer cotas de crescimento das derivadas para agir sobre $\mathcal{S}'$, de modo que nem toda função suave leva distribuições temperadas em distribuições temperadas. A transformada de Fourier de uma distribuição temperada é definida por dualidade e também é temperada, o que é a principal vantagem do espaço de Schwartz sobre $C_c^\infty$.

## Ordem de uma distribuição temperada

Para uma distribuição temperada $T$ define-se sua ordem a partir da menor ordem de derivada necessária em uma estimativa de continuidade contra seminormas de Schwartz com pesos; toda distribuição temperada tem ordem finita. A derivada $\delta^{(k)}$ tem ordem $k$, a própria delta tem ordem 0, e um polinômio $p$ como distribuição regular tem ordem 0 no sentido de derivadas, porque a seminorma com peso absorve o crescimento polinomial.

## Teorema

A ordem de uma soma $T+S$ é no máximo o máximo das ordens de $T$ e $S$: se ambas são limitadas por seminormas de derivadas até ordens $a$ e $b$ com pesos de certas ordens, então sobre funções com decaimento suficientemente rápido a soma é limitada pelo máximo das duas cotas.

## Exemplo resolvido

Com $a=4$ e $b=8$ a cota superior é 8.

### Esboço da prova

**Esboço da prova:** $|(T+S)(\varphi)|\le|T(\varphi)|+|S(\varphi)|\le(C_1+C_2)\max(p_a(\varphi),p_b(\varphi))$ após refinar para uma família comum de seminormas com pesos.

## Contraexemplo

A função $f(x)=e^{x^2}$ é localmente integrável em $\mathbb{R}$, mas não define uma distribuição temperada. A função de Schwartz $\varphi(x)=e^{-x^2}$ satisfaz $\int_{\mathbb{R}}e^{x^2}e^{-x^2}\,dx=\int_{\mathbb{R}}1\,dx=\infty$, de modo que o emparelhamento por integral diverge. Isso contradiz a afirmação de que toda função localmente integrável é temperada; o crescimento polinomial é necessário, e $e^{x^2}$ excede toda cota polinomial.

### Erro comum

Supor que toda distribuição é temperada, ou tratar o espaço de Schwartz como idêntico a $C_c^\infty$. A distribuição delta é tanto temperada quanto de suporte compacto, mas a distribuição $e^{x^2}$ não é temperada; por outro lado, toda distribuição de suporte compacto é temperada, enquanto muitas distribuições temperadas têm suporte ilimitado.

## Conceitos relacionados

Esta aula se apoia em Funções teste, Distribuições e Análise de Fourier no espaço de Schwartz. Ela prepara para Transformada de Fourier de distribuições temperadas, Espaços de Sobolev e Operadores pseudodiferenciais.
