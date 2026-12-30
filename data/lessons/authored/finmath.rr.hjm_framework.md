# Condição de deriva das taxas a termo de Heath-Jarrow-Morton

O arcabouço de Heath-Jarrow-Morton modela toda a curva de taxas a termo diretamente como um processo de difusão com uma curva inicial determinística. A ausência de arbitragem restringe a deriva de cada taxa a termo a ser uma função determinística de sua volatilidade ao longo dos vencimentos, eliminando a possibilidade de lucros sem risco pela negociação de títulos de diferentes vencimentos, ao mesmo tempo que preserva liberdade suficiente para ajustar a estrutura a termo inicial e a superfície de volatilidade.

## Arcabouço de taxas a termo de Heath-Jarrow-Morton: definição e hipóteses

Seja $f(t,T)$ a taxa a termo instantânea com capitalização contínua no instante $t$ para tomar ou conceder empréstimo na data $T\ge t$. Sob uma medida neutra ao risco, a dinâmica HJM de um fator é
$$df(t,T)=\alpha(t,T)\,dt+\sigma(t,T)\,dW_t,$$
com curva de taxas a termo inicial determinística $f(0,T)$ e função de volatilidade adaptada $\sigma(t,T)$. A ausência de arbitragem exige a restrição de deriva
$$\alpha(t,T)=\sigma(t,T)\int_t^T \sigma(t,s)\,ds.$$
Para $K$ fatores brownianos a deriva se generaliza para $\alpha(t,T)=\sum_{k=1}^{K}\sigma_k(t,T)\int_t^T \sigma_k(t,s)\,ds$. O preço do título de cupom zero é $B(t,T)=\exp(-\int_t^T f(t,s)\,ds)$, e sua volatilidade logarítmica é $-\int_t^T\sigma(t,s)\,ds$, de modo que a volatilidade do retorno do título é a volatilidade integrada da taxa a termo. Com volatilidade da taxa a termo constante $\sigma(t,T)=\sigma$, a deriva é $\alpha(t,T)=\sigma^2(T-t)$ e a volatilidade do título é $\sigma(T-t)$. O arcabouço pressupõe negociação sem atritos, negociação contínua em um contínuo de vencimentos, ausência de arbitragem, ausência de inadimplência e uma medida neutra ao risco com integrais estocásticas bem definidas. O HJM contém Vasicek e Hull-White como casos especiais com funções de volatilidade e curvas iniciais particulares. A condição de ausência de arbitragem é uma restrição sobre a deriva dada a volatilidade; especificar a volatilidade e uma curva inicial determina completamente a dinâmica neutra ao risco.

## Arcabouço de taxas a termo de Heath-Jarrow-Morton: dedução e fórmulas centrais

Comece pela equação do preço do título e pela definição da curva a termo. A taxa a termo instantânea satisfaz $f(t,T)=-\partial_T\ln B(t,T)$, e a taxa curta é $r_t=f(t,t)$. Ao longo de um pequeno intervalo $dt$, o retorno excedente de um título de vencimento $T$ em relação à taxa curta é uma integral estocástica de sua volatilidade:
$$\frac{dB(t,T)}{B(t,T)}=r_t\,dt-\left(\int_t^T\sigma(t,s)\,ds\right)dW_t^{\mathbb{Q}}$$
sob a medida neutra ao risco. Aplicando a fórmula de Ito a $\ln B(t,T)=-\int_t^T f(t,s)\,ds$ e comparando diferenciais, obtém-se
$$df(t,T)=\left[\sigma(t,T)\int_t^T\sigma(t,s)\,ds\right]dt-\sigma(t,T)\,dW_t^{\mathbb{Q}}$$
quando a deriva é nula na dinâmica do título sob a medida neutra ao risco. De modo mais geral, escrevendo $df=\alpha\,dt+\sigma\,dW$ e exigindo que o preço do título descontado pela conta do mercado monetário seja um martingal, impõe-se a condição de deriva acima: qualquer outra deriva permite a um investidor construir uma carteira autofinanciada de títulos com custo inicial nulo e retorno esperado positivo sem risco, o que viola a ausência de arbitragem. Reciprocamente, quando a restrição de deriva é satisfeita, os preços dos títulos são martingais após o desconto e o modelo é livre de arbitragem. Como a deriva é determinada por $\sigma$ através de uma integral, o modelador escolhe a curva de taxas a termo inicial e a função de volatilidade, em vez de uma deriva independente. A volatilidade do preço do título segue da integração de $\partial_T\ln B$ e é igual a $\int_t^T\sigma(t,s)ds$. Para um $\sigma$ constante a deriva se torna $\sigma^2(T-t)$ e a volatilidade do título $\sigma(T-t)$; para uma volatilidade linear $\sigma(t,T)=a(T-t)$ a integral é $a(T-t)^2/2$ e a deriva é $a^2(T-t)^3/2$.

## Arcabouço de taxas a termo de Heath-Jarrow-Morton: exemplo resolvido e casos-limite

Suponha que um modelo HJM de um fator tenha volatilidade da taxa a termo constante $\sigma=10$ por cento ao ano e curva de taxas a termo inicial arbitrária. No instante zero, para o vencimento $T=5$ anos, a deriva de ausência de arbitragem é
$$\alpha(0,5)=\sigma^2 T=(0.10)^2(5)=0.05,$$
ou 5,00 por cento ao ano. A volatilidade logarítmica do título de cupom zero de cinco anos é
$$\int_0^5\sigma\,ds=\sigma T=0.50,$$
ou 50,00 por cento. Se, em vez disso, a volatilidade for linear, $\sigma(t,T)=a(T-t)$ com $a=10$ por cento ao ano, então para $T=2$ anos
$$\alpha(0,2)=\frac{a^2T^3}{2}=\frac{(0.10)^2(2)^3}{2}=0.04,$$
ou 4,00 por cento ao ano. No caso-limite $\sigma=0$ a deriva de ausência de arbitragem é nula e a curva a termo é determinística, igual ao seu valor inicial; quando $T\to0$ a deriva com volatilidade constante se anula porque o intervalo de integração se reduz a zero. Para volatilidade linear a deriva se anula cubicamente quando $T\to0$, refletindo o decaimento ainda mais rápido da volatilidade próximo ao vencimento.

## Contraexemplo e armadilhas comuns

A afirmação de que escolhas arbitrárias de volatilidade da taxa a termo e deriva da taxa a termo produzem um modelo de taxa de juros livre de arbitragem é falsa. Fixe a volatilidade da taxa a termo em $\sigma=10$ por cento e o vencimento $T=5$, de modo que a deriva de ausência de arbitragem seja 5,00 por cento ao ano, mas escolha a deriva $\alpha=0$. Então os preços de títulos de vencimento longo carregam uma exposição ao risco $\sigma T$ a choques brownianos, enquanto sua deriva é menor do que a exigida pela condição de ausência de arbitragem; tomando posições compradas e vendidas em diferentes vencimentos, um investidor pode construir uma carteira com retorno excedente esperado positivo e sem custo inicial nem risco, o que é uma arbitragem. O contraexemplo satisfaz a forma de difusão e uma curva de taxas a termo inicial, e isola por que o HJM impõe a condição integral de deriva em vez de permitir que a deriva seja escolhida independentemente.

### Erro comum

Um erro comum é escolher livremente a deriva da taxa a termo em uma simulação HJM e depois precificar títulos sem impor $\alpha(t,T)=\sigma(t,T)\int_t^T\sigma(t,s)ds$. Outro erro é confundir a volatilidade da taxa a termo com a volatilidade do preço do título: a volatilidade do título é a integral das volatilidades das taxas a termo ao longo dos vencimentos, e não a volatilidade pontual da taxa a termo em $T$. Para múltiplos fatores, a deriva envolve a soma, sobre os fatores, de cada volatilidade multiplicada por sua própria integral, de modo que ignorar a correlação entre fatores quebra a condição de ausência de arbitragem. Por fim, o HJM exige uma curva de taxas a termo inicial suave e integrabilidade suficiente; uma discretização ingênua pode introduzir níveis negativos de variância das taxas a termo ou arbitragem na curva simulada.

## Conceitos relacionados

Esta aula se apoia em taxas a termo, taxas à vista e modelos de taxa curta como o de Hull-White. Ela conduz ao modelo de mercado BGM/LIBOR, a métodos de árvore e simulação HJM, a preços de opções sobre títulos em forma fechada no HJM gaussiano e aos modelos de volatilidade local e volatilidade estocástica para sorrisos de taxa de juros.
