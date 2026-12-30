## Introdução

Nesta entrada examinamos os testes de convergência para integrais impróprias, uma classe de integrais em que um ou ambos os limites de integração são $\pm \infty$ ou o integrando é ilimitado próximo a um extremo finito. Lembre-se de que essas integrais não podem ser calculadas simplesmente subtraindo os valores de suas primitivas nos extremos, pois isso envolveria uma quantidade infinita. Por esse motivo, estudamos o limite correspondente, tipicamente na seguinte forma:

$$\int_a^{+\infty} f(x) \ dx := \lim_{t \to +\infty} \int_a^t f(x) \ dx \tag{1}$$

A entrada sobre integrais impróprias apresentou os testes da comparação direta e da comparação por limite, que estabelecem a convergência sem encontrar uma primitiva. Na forma ali enunciada, no entanto, esses testes exigem um integrando de sinal constante e não conseguem detectar a convergência condicional quando o integrando oscila, pois a convergência então depende do cancelamento entre contribuições positivas e negativas. Os testes reunidos nesta entrada tratam desse caso.

## O critério de Cauchy

O primeiro é o critério de Cauchy, que, como veremos, não exige que a função tenha sinal fixo e, mais importante, não fornece o valor da integral, mas apenas determina se ela converge. Seja $f$ integrável à Riemann em todo intervalo $[a,t]$ com $t\gt a,$ e seja $F$ sua função de acumulação:

$$F(t):=\int_a^t f(x) \ dx$$

Pela definição de convergência, a integral imprópria só pode convergir se $F$ tiver um limite finito quando $t\to+\infty.$ Considere a integral em $(1)$:

$$\int_a^{+\infty}f(x) \ dx$$ 

Essa integral converge se e somente se, para todo $\varepsilon\gt0$, existe $c\geq a$ tal que:

$$\left|\int_u^v f(x) \ dx\right|\lt\varepsilon \qquad v\gt u\gt c \tag{2}$$

Os extremos $u$ e $v$ são arbitrários, desde que ambos excedam o limiar $c,$ que depende de $\varepsilon.$


- - -

Um análogo de $(2)$ também vale em um único extremo finito. Suponha que $f$ seja integrável à Riemann em todo intervalo $[t,b]$ com $a\lt t\lt b$ e ilimitada em toda vizinhança à direita de $a.$ Considere a integral:

$$\int_a^b f(x) \ dx$$

Essa integral converge se e somente se, para todo $\varepsilon\gt0$, existe $\delta\gt0$ tal que:

$$\left|\int_u^v f(x) \ dx\right|\lt\varepsilon \qquad a\lt u\lt v\lt a+\delta \tag{3}$$

Uma consequência imediata de $(3)$ é que a convergência absoluta, ou seja, a convergência da integral do valor absoluto do integrando, implica a convergência. A desigualdade relevante é:

$$\left|\int_u^v f(x) \ dx\right|\leq\int_u^v|f(x)| \ dx$$

Segue que, se $|f|$ satisfaz a condição de Cauchy, então $f$ também a satisfaz.

## O teste de Dirichlet

Um segundo teste para a convergência de uma integral imprópria com integrando oscilatório é o teste de Dirichlet, que considera duas funções $f$ e $g$ definidas em um intervalo $[a,+\infty),$ com $f$ integrável à Riemann em todo intervalo $[a,t]$ e $g$ monótona. Considere a função de acumulação:

$$F(t)=\int_a^t f(x) \ dx \tag{4}$$ 
O teste exige duas hipóteses:

+ A primeira é que $F$ seja limitada, o que significa que $|F(t)|\leq K$ para todo $t\geq a.$
+ A segunda é que $g(x)\to0$ quando $x\to+\infty$

Agora considere a integral:

$$\int_a^{+\infty}f(x)g(x) \ dx \tag{5}$$

Se essas hipóteses forem satisfeitas, a integral converge.

- - - 

Para provar isso, suponha $K\gt0$ e fixe $v\gt u\geq a.$ O segundo teorema do valor médio para integrais fornece um ponto $\xi\in[u,v]$ para o qual vale a seguinte identidade:

$$\int_u^v f(x)g(x) \ dx=g(u)\int_u^{\xi}f(x) \ dx+g(v)\int_{\xi}^v f(x) \ dx \tag{6}$$

Podemos expressar as duas integrais do lado direito em termos de $F$ da seguinte forma:

$$\left|\int_u^{\xi}f(x) \ dx\right|=|F(\xi)-F(u)|\leq2K$$

$$\left|\int_{\xi}^v f(x) \ dx\right|=|F(v)-F(\xi)|\leq2K$$

Substituindo as relações anteriores em $(6)$, obtemos:

$$\left|\int_u^v f(x)g(x) \ dx\right|\leq2K\big(|g(u)|+|g(v)|\big)$$

Fixe $\varepsilon\gt0.$ Pela segunda hipótese, $g$ tende a zero, então existe $c\geq a$ tal que $|g(x)|\lt\varepsilon/(4K)$ para todo $x\geq c.$ Se $v\gt u\geq c,$ tanto $|g(u)|$ quanto $|g(v)|$ satisfazem essa desigualdade, e a cota anterior se torna:

$$\left|\int_u^v f(x)g(x) \ dx\right|\leq2K\left(|g(u)|+|g(v)|\right)\lt2K\left(\frac{\varepsilon}{4K}+\frac{\varepsilon}{4K}\right)=\varepsilon$$

O critério de Cauchy, portanto, prova a convergência da integral $(5)$.

## O teste de Abel

O teste de Abel modifica o teste de Dirichlet ao abandonar a hipótese de que a função $g$ tende a zero. Sejam $f$ e $g$ definidas em $[a,+\infty),$ com $f$ integrável à Riemann em todo intervalo $[a,t]$ e $g$ monótona e limitada. Suponha ainda que a seguinte integral converge:

$$\int_a^{+\infty}f(x) \ dx \tag{7}$$

Essas hipóteses implicam que a seguinte integral converge:

$$\int_a^{+\infty}f(x)g(x) \ dx$$

A prova não é particularmente difícil e reduz o enunciado ao teste de Dirichlet. Uma função monótona limitada tem um limite finito $L$ quando $x\to+\infty,$ então a função $h=g-L$ é monótona e tende a zero. A função de acumulação $F$ é contínua e tem um limite finito quando $t\to+\infty,$ sendo, portanto, limitada em $[a,+\infty).$ O teste de Dirichlet aplicado ao par $f$ e $h$ garante a convergência de:

$$\int_a^{+\infty}f(x)h(x) \ dx$$ 
A decomposição fornece:

$$f(x)g(x)=f(x)h(x)+Lf(x)$$

A convergência de $(7)$, portanto, prova a afirmação.

## Integrais envolvendo a função seno

Uma família familiar de integrais envolvendo a função seno é dada por:

$$\int_1^{+\infty}\frac{\sin x}{x^p} \ dx \tag{8}$$

Nesse caso, para todo $p\gt0$ o par $f(x)=\sin x$ e $g(x)=x^{-p}$ satisfaz as hipóteses do teste de Dirichlet. Além disso, a função de acumulação de $f$ é limitada, como mostra:

$$\left|\int_1^t\sin x \ dx\right|=|\cos1-\cos t|\leq2$$

A função $x^{-p}$ é decrescente e tende a zero. Segue que a integral $(8)$ converge para todo $p\gt0.$

- - -

A convergência absoluta de $(8)$ exige uma condição mais restritiva. Para $p\gt1$ consideramos a seguinte cota:

$$|\sin x|/x^p\leq1/x^p$$

Essa cota e o teste da $p$-integral estabelecem a convergência absoluta. Para $0\lt p\leq1$ a integral do valor absoluto diverge. A desigualdade $\sin^2x\leq|\sin x|$ e a identidade $\sin^2x=(1-\cos2x)/2$ fornecem:

$$\int_1^T\frac{|\sin x|}{x^p} \ dx\geq\frac{1}{2}\int_1^T\frac{dx}{x^p}-\frac{1}{2}\int_1^T\frac{\cos2x}{x^p} \ dx$$

A primeira integral do lado direito tende a $+\infty$ porque $p\leq1,$ enquanto a segunda converge pelo teste de Dirichlet, já que $\int_1^t\cos2x \ dx$ é limitada e $x^{-p}$ tende a zero. O lado direito, portanto, tende a $+\infty,$ e para $0\lt p\leq1$ a integral $(8)$ converge condicionalmente.

Para $p\leq0$ o critério de Cauchy falha. Seja $k$ um inteiro positivo e defina o seguinte intervalo:

$$I_k=[2k\pi+\pi/6,\ 2k\pi+5\pi/6]$$ 

Nesse intervalo $\sin x\geq1/2,$ e $p\leq0$ implica $x^{-p}\geq1$ para $x\geq1,$ então:

$$\int_{I_k}\frac{\sin x}{x^p} \ dx\geq\frac{1}{2}\cdot\frac{2\pi}{3}=\frac{\pi}{3}$$

Os extremos de $I_k$ tendem a $+\infty$ enquanto a integral sobre $I_k$ permanece afastada de zero, então a integral $(8)$ não converge. Podemos, portanto, resumir os casos na tabela:


|              |                          |
| ------------ | ------------------------ |
| $p\gt1$        | converge absolutamente     |
| $0\lt p\leq1$   | converge condicionalmente  |
| $p\leq0$     | não converge        |


## As integrais de Fresnel

O teste de Dirichlet também se aplica às integrais de Fresnel, cujos integrandos não tendem a zero. Essas integrais são da forma:

$$\int_0^{+\infty}\sin(x^2) \ dx=\int_0^{+\infty}\cos(x^2) \ dx=\frac{1}{2}\sqrt{\frac{\pi}{2}}$$

Considere o caso do seno:

$$\int_0^{+\infty}\sin(x^2) \ dx \tag{9}$$

No intervalo $[0,1]$ o integrando é contínuo e a integral é própria. No intervalo $[1,T]$ fazemos a substituição $t=x^2,$ com $x=\sqrt t$ e $dx=dt/(2\sqrt t),$ obtendo:

$$\int_1^T\sin(x^2) \ dx=\frac{1}{2}\int_1^{T^2}\frac{\sin t}{\sqrt t} \ dt$$

O lado direito tem um limite finito quando $T\to+\infty$ porque corresponde ao caso $p=1/2$ da família $(8).$ Somando a integral própria sobre $[0,1]$, mostra-se que $(9)$ converge. Como $p=1/2\lt1,$ a integral do valor absoluto diverge e a convergência é condicional. A mesma substituição pode ser aplicada a $\cos(x^2)$ e leva às mesmas conclusões.

As duas integrais são conhecidas como integrais de Fresnel e têm o mesmo valor:

$$\int_0^{+\infty}\sin(x^2) \ dx=\int_0^{+\infty}\cos(x^2) \ dx=\frac{1}{2}\sqrt{\frac{\pi}{2}}$$

Esse valor pode ser calculado usando métodos de análise complexa.

> Lembre-se de que a convergência de uma série $\sum a_n$ exige $a_n\to0,$ enquanto nenhuma condição análoga vale para integrais impróprias, e $\sin(x^2)$ é um contraexemplo: ela oscila entre $-1$ e 1 sem ter limite, mas sua integral converge. O comprimento de onda local é assintótico a $\pi/x,$ então as integrais sobre lóbulos consecutivos alternam de sinal e decrescem em valor absoluto até zero, e suas contribuições se comportam como os termos de uma série alternada.

## O valor principal de Cauchy

Para concluir, introduzimos o valor principal de Cauchy, que é o limite de integrais sobre intervalos simétricos em relação à origem e é definido por:

$$\mathrm{p.v.}\int_{-\infty}^{+\infty}f(x) \ dx:=\lim_{R\to+\infty}\int_{-R}^{R}f(x) \ dx$$

Considere a seguinte função ímpar:

$$f(x)=\frac{2x}{1+x^2}$$

Agora considere a integral imprópria sobre $\mathbb{R}$:

$$\int_{-\infty}^{+\infty}\frac{2x}{1+x^2} \ dx$$

Essa integral não converge, pois para todo $R$ temos

$$\int_0^R f(x) \ dx=\ln(1+R^2) \to +\infty$$

$$\int_{-R}^R f(x) \ dx=0$$

Assim, o valor principal é zero.

Se uma integral imprópria ordinária sobre $\mathbb{R}$ converge, seu valor principal existe e coincide com a integral imprópria, pois tomar limites simétricos é um caso particular de deixar os dois limites tenderem ao infinito independentemente. A recíproca, no entanto, é falsa, como mostra o exemplo anterior.
