# Gregas de Opções: Vega, Theta e Rho

Vega, theta e rho medem a sensibilidade do preço da opção à volatilidade, ao tempo de calendário e à taxa livre de risco. Juntamente com delta e gama, elas formam o perfil de risco local de uma opção. Vega é maior para opções de longo prazo no dinheiro (at-the-money), theta captura a deterioração temporal e rho mede a sensibilidade à taxa de juros.

## Vega, theta e rho de opções: definição e hipóteses

Para uma opção europeia precificada pela fórmula de Black-Scholes com $d_1,d_2$ como antes, as gregas de primeira ordem restantes são
$$\nu=\frac{\partial V}{\partial \sigma}=S\phi(d_1)\sqrt{T},\qquad
\Theta=\frac{\partial V}{\partial t},\qquad
\rho=\frac{\partial V}{\partial r}.$$
Com $t$ medido como tempo de calendário e $T$ como tempo até o vencimento, $V$ decresce à medida que $T$ diminui, de modo que o theta da opção de compra é
$$\Theta_{\text{call}}=-\frac{S\phi(d_1)\sigma}{2\sqrt{T}}-rKe^{-rT}N(d_2),$$
e o theta da opção de venda é $-\frac{S\phi(d_1)\sigma}{2\sqrt{T}}+rKe^{-rT}N(-d_2)$. O rho da opção de compra é
$$\rho_{\text{call}}=KTe^{-rT}N(d_2),$$
enquanto o rho da opção de venda é $-KTe^{-rT}N(-d_2)$. Vega é positiva e idêntica para opções de compra e de venda com o mesmo preço de exercício e vencimento. Suas unidades são reais por unidade de volatilidade decimal; uma variação de um ponto percentual na volatilidade altera o preço em aproximadamente $\nu/100$. Theta é geralmente cotado por ano e frequentemente dividido por 365 ou 252 para a deterioração diária, enquanto rho é cotado por unidade de variação na taxa decimal. As fórmulas assumem o modelo de Black-Scholes com volatilidade e taxa constantes, exercício europeu e sem dividendos. Quando $T\to 0$, vega tende a zero para uma moneyness fixa afastada do preço de exercício, enquanto theta pode tornar-se muito grande em magnitude próximo ao preço de exercício; bem dentro ou fora do dinheiro, muitas gregas se aproximam de zero.

## Vega, theta e rho de opções: dedução e fórmulas centrais

Derive a fórmula da opção de compra $C=SN(d_1)-Ke^{-rT}N(d_2)$ em relação a $\sigma$. Tanto $d_1$ quanto $d_2$ dependem de $\sigma$ com derivadas $\partial d_1/\partial\sigma=\sqrt{T}-d_2/\sigma$ e $\partial d_2/\partial\sigma=\partial d_1/\partial\sigma-\sqrt{T}$. Usando $\partial C/\partial d_1=S\phi(d_1)\frac{\partial d_1}{\partial\sigma}$ e $\partial C/\partial d_2=-Ke^{-rT}\phi(d_2)\frac{\partial d_2}{\partial\sigma}$, a identidade $S\phi(d_1)=Ke^{-rT}\phi(d_2)$ cancela todos os termos exceto $S\phi(d_1)\sqrt{T}$, resultando em $\nu=S\phi(d_1)\sqrt{T}$. Derivando em relação a $r$ obtêm-se os dois termos em $Ke^{-rT}N(d_2)$: a derivada de $N(d_2)$ em relação a $r$ combina-se com a derivada de $d_1,d_2$ e cancela-se com o termo em $S$ pela mesma identidade, restando $\rho=KTe^{-rT}N(d_2)$. Para theta, observe que $\partial C/\partial t=-\partial C/\partial T$. Derivando o preço da opção de compra em relação a $T$ e simplificando com a mesma identidade, obtém-se $\Theta_{\text{call}}=-\frac{S\phi(d_1)\sigma}{2\sqrt{T}}-rKe^{-rT}N(d_2)$, com o primeiro termo proveniente da deterioração temporal da densidade de volatilidade da ação e o segundo do desconto do preço de exercício. As gregas da opção de venda decorrem da paridade put-call ou de derivação direta.

## Vega, theta e rho de opções: exemplo resolvido e casos-limite

Usando os dados no dinheiro $S=100$, $K=100$, $r=5$ por cento, $\sigma=20$ por cento, $T=1$, temos $d_1=0,35$, $d_2=0,15$, $\phi(0,35)\approx 0,3752$, $N(d_2)\approx 0,5596$. Então
$$\nu=100(0,3752)\sqrt{1}=37,52\text{ reais por unidade de volatilidade},$$
$$\Theta_{\text{call}}=-\frac{100(0,3752)(0,20)}{2}-0,05(100)e^{-0,05}(0,5596)=-6,41\text{ reais por ano},$$
$$\rho_{\text{call}}=(100)(1)e^{-0,05}(0,5596)=53,23\text{ reais por unidade de taxa}.$$
O theta anual corresponde a aproximadamente $-0,02$ reais por dia de calendário. Se a volatilidade subir um ponto percentual, de 20 por cento para 21 por cento, o preço da opção de compra aumenta em aproximadamente $37,52/100=0,38$ reais. No limite de tempo zero até o vencimento, vega se anula para $d_1$ fixo afastado de um payoff descontínuo; em $\sigma=0$ os termos probabilísticos colapsam para valores intrínsecos determinísticos e o theta proveniente do termo de volatilidade se anula.

## Contraexemplo e armadilhas comuns

A afirmação de que vega é negativa para uma opção de venda comprada é falsa. Uma opção de venda e uma opção de compra europeias com o mesmo preço de exercício e vencimento têm o mesmo vega $S\phi(d_1)\sqrt{T}>0$, porque o aumento da volatilidade eleva o valor tanto da opcionalidade de alta quanto de baixa. Nos dados do exemplo, ambas têm vega de 37,52 reais por unidade de volatilidade. Uma posição vendida em opção inverte o sinal para vega negativa, mas uma opção de venda comprada não. O contraexemplo satisfaz as hipóteses europeias de Black-Scholes e isola a distinção de sinal entre posições compradas e vendidas, e não entre opções de compra e de venda.

### Erro comum

Um erro comum é cotar theta por dia usando uma convenção de calendário diferente da usada para anualizar a volatilidade, ou deixar de dividir vega por cem ao reportar a sensibilidade a uma variação de um ponto percentual na volatilidade. Outro erro é atribuir rho negativo a uma opção de compra ou rho positivo a uma opção de venda; o rho da opção de compra é positivo porque taxas mais altas reduzem o valor descontado do preço de exercício, enquanto o rho da opção de venda é negativo. As gregas também assumem volatilidade e taxa constantes, de modo que, em um mercado com sorriso de volatilidade, o próprio vega muda com o preço de exercício e o vencimento, e um único vega de Black-Scholes subestima a exposição total à volatilidade.

## Conceitos relacionados

Esta aula baseia-se na fórmula fechada de Black-Scholes e nas gregas delta e gama. Ela conduz ao hedge delta-gama-vega, aos cálculos de volatilidade implícita, às relações theta-gama na EDP de Black-Scholes e à gestão de risco de carteiras de opções em cenários de volatilidade e taxa.
