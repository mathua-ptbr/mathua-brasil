# Cônicas e quádricas

Quádricas são variedades projetivas definidas por polinômios homogêneos de grau dois. Sobre um corpo algebricamente fechado de característica diferente de dois, toda forma quadrática pode ser diagonalizada e seu conjunto de zeros depende apenas do posto e do número de variáveis. Cônicas suaves no plano projetivo são todas isomorfas à reta projetiva, enquanto quádricas suaves de dimensão superior carregam uma geometria rica, acessada por meio de seu posto e de seus hiperplanos tangentes.

## Definições e hipóteses

Seja $k$ um corpo algebricamente fechado com $\operatorname{char} k\neq2$. Um polinômio quadrático homogêneo em $n+1$ variáveis é
$$Q(x)=\sum_{i,j=0}^{n} a_{ij}x_ix_j,$$
que determina uma matriz simétrica $A=(a_{ij})$ após agrupar os termos cruzados, com $Q(x)=x^T A x$. A quádrica projetiva é $Q_{\mathrm{pr}}=V_h(Q)\subset\mathbb{P}^n_k$.

**Definição.** O posto da quádrica é o posto da matriz simétrica $A$. A quádrica é suave quando $A$ é não singular, equivalentemente quando as derivadas parciais $\partial Q/\partial x_i$ não têm zero comum não nulo. Uma cônica é o caso $n=2$, em que uma forma quadrática não nula tem seis coeficientes monomiais antes da projetivização.

## Teorema e demonstração

**Teorema.** Sobre um corpo algebricamente fechado de característica diferente de dois, toda forma quadrática $Q$ em $n+1$ variáveis é equivalente, sob uma mudança linear de coordenadas, a uma soma de $r$ quadrados
$$Q\sim x_0^2+\dots+x_{r-1}^2,$$
onde $r=\operatorname{rank}(A)$. A quádrica $Q=0$ é suave se e somente se $r=n+1$. Se $r=n+1$, a quádrica projetiva é irredutível de dimensão $n-1$ e é suave em todos os pontos. Sobre o corpo finito $\mathbb{F}_q$ com $q$ ímpar, toda cônica suave em $\mathbb{P}^2_{\mathbb{F}_q}$ tem $q+1$ pontos racionais.

**Esboço da demonstração.** Formas bilineares simétricas sobre um corpo de característica diferente de dois são diagonalizáveis por operações congruentes, e sobre um corpo algebricamente fechado toda entrada diagonal não nula pode ser escalada para 1. Assim, apenas o número de entradas diagonais não nulas, o posto $r$, importa. As derivadas parciais da forma diagonal são $2x_i$ para $i<r$ e zero caso contrário, de modo que se anulam simultaneamente apenas quando $x_0=\dots=x_{r-1}=0$; um zero comum não nulo existe precisamente quando $r<n+1$, pois as variáveis restantes são livres. Quando $r=n+1$, a quádrica é uma hipersuperfície suave de grau dois em $\mathbb{P}^n$ e tem dimensão $n-1$ pelo teorema do ideal principal. Uma cônica suave tem gênero zero e é isomorfa a $\mathbb{P}^1$, o que fornece $q+1$ pontos sobre $\mathbb{F}_q$. Essa derivação reduz todas as quádricas a formas diagonais.

## Exemplo resolvido e modos de falha

**Exemplo resolvido.** Em $\mathbb{P}^2_{\mathbb{C}}$, tome $Q=x^2+y^2-z^2$. Sua matriz é diagonal com entradas $1,1,-1$ e posto 3, logo a cônica $C=V_h(Q)$ é suave. A reta $z=x$ intersecta $C$ onde $x^2+y^2-x^2=y^2=0$, dando o único ponto $[1:0:1]$ com multiplicidade 2. A reta $z=0$ intersecta $C$ nos dois pontos $[1:i:0]$ e $[1:-i:0]$, cada um com multiplicidade um. Sobre $\mathbb{F}_5$, a cônica suave tem $5+1=6$ pontos racionais.

**Contraexemplo.** A forma quadrática degenerada $Q=xy$ tem matriz de posto $2<3$, logo a cônica $V_h(xy)$ é singular. Ela se fatora como $V_h(x)\cup V_h(y)$, a união de duas retas projetivas que se encontram no ponto singular $[0:0:1]$. Sobre $\mathbb{R}$, a forma $x^2+y^2+z^2$ é não singular como cônica complexa, mas não tem pontos reais; a suavidade sobre o fecho algébrico não garante pontos reais na quádrica projetiva.

**Erro comum.** Um estudante pode identificar duas formas quadráticas sobre um corpo de característica diferente de dois comparando apenas o número de variáveis ou a não degenerescência, sem verificar o posto e o corpo base. Sobre um corpo algebricamente fechado de característica diferente de dois, o posto é o invariante completo para os conjuntos de zeros projetivos a menos de mudança linear. Sobre $\mathbb{R}$, a assinatura também importa: $x^2+y^2-z^2=0$ e $x^2+y^2+z^2=0$ têm ambas posto três, mas uma é vazia sobre $\mathbb{R}$ e a outra é uma cônica real.

## Conceitos relacionados

Esta aula se apoia em variedades projetivas, polinômios quadráticos homogêneos e suavidade. Ela conduz a quádricas de dimensão superior, cônicas de gênero zero e formas bilineares em geometria projetiva.
