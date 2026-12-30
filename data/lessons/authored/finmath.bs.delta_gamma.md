# Gregas de Opções: Delta e Gama

O delta mede a sensibilidade do preço de uma opção a uma variação no preço da ação subjacente e é a razão de hedge para uma replicação de primeira ordem. O gama mede a taxa com que o próprio delta varia com o preço da ação, capturando a curvatura do valor da opção e o risco remanescente de um hedge estático de delta.

## Delta e gama de opções: definição e hipóteses

Para uma opção europeia sobre uma ação que não paga dividendos, com preço $V(S,t)$, o delta e o gama são as derivadas parciais
$$\Delta=\frac{\partial V}{\partial S},\qquad \Gamma=\frac{\partial^2 V}{\partial S^2}.$$
No modelo de Black-Scholes, com $d_1$ e $d_2$ definidos como na fórmula fechada, os deltas da opção de compra e da opção de venda são
$$\Delta_{\text{call}}=N(d_1),\qquad \Delta_{\text{put}}=N(d_1)-1,$$
de modo que $\Delta_{\text{call}}-\Delta_{\text{put}}=1$. O gama é o mesmo para uma opção de compra e uma opção de venda com o mesmo preço de exercício e o mesmo vencimento:
$$\Gamma=\frac{N'(d_1)}{S\sigma\sqrt{T}}=\frac{\phi(d_1)}{S\sigma\sqrt{T}},$$
em que $\phi$ é a densidade normal padrão. As fórmulas pressupõem as hipóteses de Black-Scholes de movimento browniano geométrico com volatilidade e taxa constantes, exercício europeu e ausência de dividendos. O delta de uma opção de compra está em $(0,1)$ e o delta de uma opção de venda está em $(-1,0)$; opções de compra com preço de exercício muito abaixo do preço da ação (deep in-the-money) aproximam-se de delta um, opções de compra com preço de exercício muito acima do preço da ação (deep out-of-the-money) aproximam-se de zero, e o gama é positivo para posições compradas em opções e atinge seu máximo próximo ao preço de exercício e próximo ao vencimento. O delta não é a probabilidade neutra ao risco de que a opção seja exercida no vencimento; essa probabilidade é $N(d_2)$ para uma opção de compra.

## Delta e gama de opções: dedução e fórmulas centrais

Derive o preço da opção de compra $C=SN(d_1)-Ke^{-rT}N(d_2)$ em relação a $S$. Observe que
$$\frac{\partial d_1}{\partial S}=\frac{\partial d_2}{\partial S}=\frac{1}{S\sigma\sqrt{T}}.$$
Pela regra da cadeia,
$$\Delta=\frac{\partial C}{\partial S}=N(d_1)+S\phi(d_1)\frac{1}{S\sigma\sqrt{T}}-Ke^{-rT}\phi(d_2)\frac{1}{S\sigma\sqrt{T}}.$$
Os dois últimos termos se cancelam porque vale a identidade de Black-Scholes $S\phi(d_1)=Ke^{-rT}\phi(d_2)$; substituindo $d_1-d_2=\sigma\sqrt{T}$, verifica-se essa igualdade. Portanto, $\Delta_{\text{call}}=N(d_1)$. Para a opção de venda, derivando $P=Ke^{-rT}N(-d_2)-SN(-d_1)$ obtém-se $\Delta_{\text{put}}=-N(-d_1)=N(d_1)-1$, ou então obtenha-o a partir da paridade put-call derivando $C-P=S-Ke^{-rT}$ para obter $\Delta_{\text{call}}-\Delta_{\text{put}}=1$. O gama é a derivada do delta em relação a $S$:
$$\Gamma=\frac{\partial N(d_1)}{\partial S}=\phi(d_1)\frac{1}{S\sigma\sqrt{T}},$$
e a mesma expressão decorre para a opção de venda, pois derivar a constante $-1$ em $\Delta_{\text{put}}$ contribui com zero. O gama é sempre positivo para opções europeias simples (plain vanilla), o que torna seu preço convexo em relação ao ativo subjacente.

## Delta e gama de opções: exemplo resolvido e casos-limite

Para $S=100$, $K=100$, $r=5$ por cento, $\sigma=20$ por cento e $T=1$ ano, calculamos $d_1=0.35$ e $d_2=0.15$. Então
$$\Delta_{\text{call}}=N(0.35)=0.6368,\qquad \Delta_{\text{put}}=N(0.35)-1=-0.3632.$$
O gama é
$$\Gamma=\frac{\phi(0.35)}{100\times 0.20\times\sqrt{1}}=0.0188.$$
Assim, uma alta de um dólar no preço da ação aumenta o valor da opção de compra em cerca de 0,6368 dólares, e o próprio delta da opção de compra sobe cerca de 0,0188 para cada dólar de aumento no preço da ação. No caso-limite em que $S$ está muito acima de $K$, $N(d_1)\to 1$ e o gama tende a zero; quando $S$ está muito abaixo de $K$, $N(d_1)\to 0$ e o gama também tende a zero. O gama atinge seu máximo próximo ao preço de exercício (at-the-money) e cresce à medida que o vencimento se aproxima, razão pela qual o hedge próximo ao vencimento é sensível a pequenas variações no preço da ação.

## Contraexemplo e armadilhas comuns

A afirmação de que o delta da opção de compra é igual à probabilidade de que a opção de compra seja exercida no vencimento é falsa. No mesmo exemplo, o delta da opção de compra é $N(d_1)=0.6368$, enquanto a probabilidade neutra ao risco de terminar no dinheiro é $N(d_2)=0.5596$. Os dois números diferem porque o delta da opção de compra pondera o payoff descontado da ação na esperança neutra ao risco e surge do termo do preço da ação na integral de Black-Scholes, ao passo que $N(d_2)$ é a probabilidade do evento $S_T>K$. Ambos são quantidades válidas no mesmo modelo, de modo que tratar o delta como probabilidade distorce a razão de hedge e a probabilidade de exercício.

### Erro comum

Um erro comum é cotar o delta da opção de venda como positivo ou esquecer a relação $\Delta_{\text{call}}-\Delta_{\text{put}}=1$; o delta de uma opção de venda é negativo para uma ação sem dividendos, porque a opção de venda perde valor quando a ação sobe. Outro erro é ignorar o multiplicador de contrato de cem ações ao converter o delta por ação em ações de hedge, ou calcular o gama com a densidade normal sem o fator $S\sigma\sqrt{T}$. Por fim, delta e gama são sensibilidades locais que mudam conforme $S$ e o tempo variam, de modo que um hedge estático não permanece neutro em delta.

## Conceitos relacionados

Esta aula baseia-se na fórmula fechada de Black-Scholes e na dedução da EDP. Ela conduz ao hedge dinâmico de delta e ao hedge de delta-gama, às demais gregas vega, theta e rho, e ao trade-off entre gama e theta na formação de mercado de opções.
