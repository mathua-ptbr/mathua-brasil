## Definição

Uma função gaussiana de variável real é um múltiplo real da função exponencial com expoente quadrático negativo. Sua forma geral depende de três parâmetros:

$$f(x) = ae^{-\frac{(x-b)^{2}}{2c^{2}}}$$

Aqui $a$ e $b$ são reais e $c \neq 0.$ Substituir $c$ por $-c$ deixa a função inalterada, então tomamos $c > 0.$ Supomos $a > 0.$ Sob essas hipóteses, $a$ é o valor máximo, $b$ é o centro e $c$ controla a largura.

![](/diagrams/algebrica/gaussian-function-1.svg)

+ O domínio é $\mathbb{R},$ porque a fórmula está definida para todo $x$ real.
+ Como $a > 0$ e a exponencial é positiva, $f(x) > 0$ para todo $x,$ e a imagem é $(0, a].$
+ O gráfico é simétrico em relação a $x = b.$
+ Os limites no infinito são $\lim_{x \to -\infty} f(x) = 0$ e $\lim_{x \to +\infty} f(x) = 0,$ então o eixo horizontal é uma assíntota horizontal.

O expoente $-(x-b)^{2}/(2c^{2})$ tem máximo 0 em $x = b.$ Como a exponencial é estritamente crescente, $f$ tem valor máximo $a$ no mesmo ponto. Suas caudas satisfazem $\lim_{|x| \to +\infty}f(x)e^{k|x|} = 0$ para todo $k > 0.$

- - -

Dividindo por $a$ e fazendo $t = (x-b)/c$ obtemos a gaussiana reduzida:

$$g(t) = e^{-\frac{t^{2}}{2}}$$

Na identidade $f(x) = ag((x-b)/c),$ o parâmetro $b$ translada o gráfico horizontalmente, $c$ o escala horizontalmente e $a$ o escala verticalmente. As propriedades de $g$ se transferem para $f$ por essa mudança de variável.

## Derivada e monotonicidade

Derivando o expoente e aplicando a regra da cadeia obtemos uma derivada proporcional a $f:$

$$f'(x) = -\frac{a(x-b)}{c^{2}}e^{-\frac{(x-b)^{2}}{2c^{2}}} = -\frac{x-b}{c^{2}}f(x)$$

Como $f(x) > 0$ para todo $x,$ o sinal de $f'$ é oposto ao sinal de $x - b.$ A função é, portanto, estritamente crescente em $(-\infty, b)$ e estritamente decrescente em $(b, +\infty),$ com um único ponto estacionário em $x = b.$ Esse ponto é um máximo absoluto com valor $a,$ e a função não tem mínimo local.

> A identidade $f'(x) = -\dfrac{x-b}{c^{2}}f(x)$ mostra que $f$ resolve a equação diferencial separável $y' = -\dfrac{x-b}{c^{2}}y.$ Separando as variáveis e impondo $y(b) = a$ recuperamos $f$ de forma única. Sua taxa de variação relativa é $f'(x)/f(x) = -(x-b)/c^{2},$ uma função afim decrescente de $x.$

## Pontos de inflexão e concavidade

Derivando $f'(x) = -\dfrac{x-b}{c^{2}}f(x)$ com a regra do produto e substituindo a expressão de $f'$ obtemos a segunda derivada:

$$
\begin{align}
f''(x) &= -\frac{1}{c^{2}}f(x) - \frac{x-b}{c^{2}}f'(x) \\[6pt]
&= -\frac{1}{c^{2}}f(x) + \frac{(x-b)^{2}}{c^{4}}f(x) \\[6pt]
&= \frac{f(x)}{c^{2}}\left(\frac{(x-b)^{2}}{c^{2}} - 1\right)
\end{align}
$$

Como $f(x)/c^{2} > 0,$ $f''$ tem o sinal de $(x-b)^{2} - c^{2}.$ Essa expressão é negativa em $(b-c, b+c),$ positiva fora desse intervalo e nula em $x = b-c$ e $x = b+c.$ Logo a função é côncava para baixo em $(b-c, b+c)$ e côncava para cima fora desse intervalo, com pontos de inflexão em:

$$x = b - c \qquad x = b + c$$

A função tem o mesmo valor nos dois pontos de inflexão:

$$f(b \pm c) = ae^{-\frac{1}{2}} \approx 0{,}6065a$$

A distância horizontal do eixo de simetria a qualquer um dos pontos de inflexão é $c.$

## Largura à meia altura

Uma segunda medida da dispersão é a largura da curva na metade de sua altura. Fazendo $f(x) = a/2$ e dividindo por $a$ obtemos:

$$e^{-\frac{(x-b)^{2}}{2c^{2}}} = \frac{1}{2}$$

Tomando logaritmos de ambos os lados e usando $\ln(1/2) = -\ln 2$ obtemos $(x-b)^{2} = 2c^{2}\ln 2,$ então as duas soluções são:

$$x = b \pm c\sqrt{2\ln 2}$$

A distância entre elas é a largura total à meia altura:

$$\mathrm{FWHM} = 2c\sqrt{2\ln 2} \approx 2{,}3548c$$

A largura total à meia altura é independente de $a$ e $b.$ Multiplicar $c$ por um fator positivo $k$ multiplica a largura por $k$ e deixa o valor máximo $a$ inalterado.

## A integral gaussiana

A área sob a curva é finita apesar de seu domínio ilimitado. Primeiro calculamos a integral imprópria:

$$I = \int_{-\infty}^{+\infty} e^{-x^{2}} \ dx = \sqrt{\pi}$$

Como o integrando não tem primitiva elementar, calculamos $I^{2}.$ Escrevendo o segundo fator com uma variável de integração diferente, o quadrado é uma integral dupla sobre o plano:

$$I^{2} = \left(\int_{-\infty}^{+\infty} e^{-x^{2}} \ dx\right)\left(\int_{-\infty}^{+\infty} e^{-y^{2}} \ dy\right) = \iint_{\mathbb{R}^{2}} e^{-(x^{2}+y^{2})} \ dx \ dy$$

Como o integrando é não negativo, o teorema de Tonelli justifica a identidade da integral dupla.

- - -

O expoente depende de $x$ e $y$ apenas por meio de $x^{2} + y^{2},$ então usamos coordenadas polares. Com $x = r\cos\theta$ e $y = r\sin\theta,$ temos $x^{2} + y^{2} = r^{2},$ o elemento de área é $r \ dr \ d\theta,$ e $\mathbb{R}^{2}$ corresponde a $r \in [0, +\infty)$ e $\theta \in [0, 2\pi]:$

$$I^{2} = \int_{0}^{2\pi} \int_{0}^{+\infty} e^{-r^{2}} r \ dr \ d\theta$$

A substituição $u = r^{2},$ com $du = 2r \ dr,$ dá:

$$\int_{0}^{+\infty} e^{-r^{2}} r \ dr = \frac{1}{2}\int_{0}^{+\infty} e^{-u} \ du = \frac{1}{2}$$

Como a integral interna é igual a $1/2,$ a integral restante é:

$$I^{2} = \int_{0}^{2\pi} \frac{1}{2} \ d\theta = \pi$$

Como o integrando é positivo, $I > 0,$ então $I = \sqrt{\pi}.$

> A mudança para coordenadas polares funciona porque as curvas de nível de $e^{-(x^{2}+y^{2})}$ são circunferências centradas na origem.

## Área sob uma gaussiana geral

O valor de $I$ determina a área sob qualquer curva da forma $ae^{-(x-b)^{2}/(2c^{2})}.$ A substituição $t = (x-b)/(c\sqrt{2}),$ com $dx = c\sqrt{2} \ dt,$ transforma o expoente em $-t^{2}$ e deixa os limites em $\pm\infty$ inalterados:

$$
\begin{align}
\int_{-\infty}^{+\infty} ae^{-\frac{(x-b)^{2}}{2c^{2}}} \ dx &= ac\sqrt{2}\int_{-\infty}^{+\infty} e^{-t^{2}} \ dt \\[6pt]
&= ac\sqrt{2}\sqrt{\pi} \\[6pt]
&= ac\sqrt{2\pi}
\end{align}
$$

A área é proporcional à altura $a$ e ao parâmetro de largura $c,$ e é independente do centro $b,$ pois uma translação deixa a área inalterada.

![](/diagrams/algebrica/gaussian-function-2.svg)

Área unitária exige $ac\sqrt{2\pi} = 1,$ então $a = 1/(c\sqrt{2\pi}).$ A função normalizada é:

$$f(x) = \frac{1}{c\sqrt{2\pi}}e^{-\frac{(x-b)^{2}}{2c^{2}}}$$

Esta é a densidade da distribuição normal com média $b$ e desvio padrão $c.$ Ela é não negativa e tem integral total 1, os dois requisitos para uma densidade de probabilidade. Seu eixo de simetria é $x = b,$ e a distância horizontal dessa reta a qualquer um dos pontos de inflexão é o desvio padrão $c.$

## A função erro

A função $e^{-x^{2}}$ não tem primitiva elementar. A função erro é sua integral definida de 0 a $x,$ escalada de modo que seu limite em $+\infty$ seja $1:$

$$\mathrm{erf}(x) = \frac{2}{\sqrt{\pi}}\int_{0}^{x} e^{-t^{2}} \ dt$$

Como $I = \sqrt{\pi}$ e o integrando é par, $\int_{0}^{+\infty} e^{-t^{2}} \ dt = \sqrt{\pi}/2.$ Assim, o fator $2/\sqrt{\pi}$ faz $\mathrm{erf}(x)$ tender a 1 quando $x \to +\infty.$ A integral de uma função par de 0 a $x$ é ímpar, e o integrando positivo faz $\mathrm{erf}$ estritamente crescente. Pela imparidade, $\mathrm{erf}(x)$ tende a $-1$ quando $x \to -\infty,$ então sua imagem é $(-1, 1),$ e $\mathrm{erf}(0) = 0.$

A função de distribuição acumulada $\Phi$ da variável normal padrão é um reescalonamento de $\mathrm{erf}.$ Dividindo a integral que define $\Phi$ na origem e substituindo $t = u\sqrt{2}$ obtemos:

$$\Phi(z) = \frac{1}{2}\left(1 + \mathrm{erf}\left(\frac{z}{\sqrt{2}}\right)\right)$$

A tabela Z da normal padrão lista valores de $\Phi$ obtidos a partir dessa identidade ou da integração numérica da densidade.

## Momentos da gaussiana

Para $\lambda > 0,$ a integral gaussiana determina $\int_{-\infty}^{+\infty} x^{n}e^{-\lambda x^{2}} \ dx$ para todo inteiro não negativo $n.$ Quando $n = 0,$ a substituição $t = x\sqrt{\lambda}$ dá:

$$J(\lambda) = \int_{-\infty}^{+\infty} e^{-\lambda x^{2}} \ dx = \sqrt{\frac{\pi}{\lambda}}$$

Para $\lambda > 0,$ o decaimento exponencial justifica a derivação sob o sinal da integral. Derivar em relação a $\lambda$ traz um fator $-x^{2}:$

$$\int_{-\infty}^{+\infty} x^{2}e^{-\lambda x^{2}} \ dx = -J'(\lambda) = \frac{1}{2}\sqrt{\frac{\pi}{\lambda^{3}}}$$

Cada derivação em relação a $\lambda$ aumenta o expoente de $x$ em dois, então derivações repetidas dão todos os casos pares. Quando $n$ é ímpar, o integrando é ímpar e a integral se anula.

- - -

Aplicando o caso $n = 2$ com $\lambda = 1/2$ e dividindo pela constante de normalização $\sqrt{2\pi}$ obtemos a variância da variável normal padrão:

$$\frac{1}{\sqrt{2\pi}}\int_{-\infty}^{+\infty} x^{2}e^{-\frac{x^{2}}{2}} \ dx = \frac{1}{\sqrt{2\pi}}\sqrt{2\pi} = 1$$

Para a densidade geral, a substituição $x = b + ct$ reduz as integrais do valor esperado e da variância a integrais da normal padrão. Logo o valor esperado é $b$ e a variância é $c^{2}.$ Para $n \geq 1,$ os momentos pares da variável normal padrão são os produtos dos inteiros ímpares até $2n-1:$

$$E(X^{2n}) = (2n-1)!! = 1 \cdot 3 \cdot 5 \cdots (2n-1)$$

Os momentos ímpares são 0 por simetria. A substituição $t = u^{2}$ em $\Gamma(1/2) = \int_{0}^{+\infty} t^{-1/2}e^{-t} \ dt$ dá:

$$\Gamma\left(\frac{1}{2}\right) = 2\int_{0}^{+\infty} e^{-u^{2}} \ du = \sqrt{\pi}$$

Junto com $\Gamma(s+1) = s\Gamma(s),$ essa identidade determina $\Gamma(n+1/2)$ para todo inteiro não negativo $n.$ Esses valores aparecem nas constantes de normalização de distribuições gama com parâmetros de forma semi-inteiros e de distribuições qui-quadrado com graus de liberdade ímpares. Uma variável qui-quadrado com $k$ graus de liberdade é a soma dos quadrados de $k$ variáveis normais padrão independentes.

## Produtos e convoluções

O produto de duas funções gaussianas é novamente uma função gaussiana. Multiplicar $e^{-(x-b_1)^{2}/(2c_1^{2})}$ e $e^{-(x-b_2)^{2}/(2c_2^{2})}$ soma os expoentes, e a soma é um polinômio quadrático em $x$ com coeficiente líder negativo. Depois de completar o quadrado, esse polinômio tem a forma $-(x-b_3)^{2}/(2c_3^{2}) + k,$ em que $k$ é independente de $x.$ Os parâmetros satisfazem:

$$\frac{1}{c_3^{2}} = \frac{1}{c_1^{2}} + \frac{1}{c_2^{2}} \qquad b_3 = c_3^{2}\left(\frac{b_1}{c_1^{2}} + \frac{b_2}{c_2^{2}}\right)$$

O fator $e^{k}$ multiplica os dois fatores de altura. O produto tem centro $b_3$ e parâmetro de largura $c_3.$ Os inversos das larguras ao quadrado se somam, então o produto é mais estreito que qualquer um dos fatores.

A convolução de duas gaussianas normalizadas é uma gaussiana normalizada. Se $f_1$ e $f_2$ têm parâmetros $(b_1, c_1)$ e $(b_2, c_2),$ completar o quadrado na integral de convolução e usar a integral gaussiana mostra que a convolução tem parâmetros:

$$b = b_1 + b_2 \qquad c = \sqrt{c_1^{2} + c_2^{2}}$$

Os centros se somam, e as larguras ao quadrado se somam. A convolução de duas densidades é a densidade da soma de duas variáveis independentes. Logo, uma soma de variáveis normais independentes é normal. Sua média e sua variância são as somas das médias e das variâncias das componentes. Entre as distribuições não degeneradas estáveis sob somas a menos de uma mudança de locação e escala, a distribuição normal é a única com variância finita. Para variáveis aleatórias independentes e identicamente distribuídas com variância finita não nula, o teorema central do limite afirma que suas somas centradas e escaladas convergem em distribuição para uma lei normal.

## Exemplo

Considere a função:

$$f(x) = 5e^{-2(x-3)^{2}}$$

Igualando o expoente à forma geral obtemos $b = 3$ e $\dfrac{1}{2c^{2}} = 2.$ Como $c > 0,$ a equação $c^{2} = \dfrac{1}{4}$ dá $c = \dfrac{1}{2}.$ O coeficiente da exponencial dá $a = 5.$

O máximo é $f(3) = 5,$ atingido em $x = 3,$ e a curva é simétrica em relação à reta $x = 3.$ Os pontos de inflexão estão à distância $c$ do centro:

$$x = 3 - \frac{1}{2} = 2{,}5 \qquad x = 3 + \frac{1}{2} = 3{,}5$$

Nos dois pontos a função tem valor $5e^{-1/2} \approx 3{,}033.$ A largura total à meia altura é:

$$\mathrm{FWHM} = 2c\sqrt{2\ln 2} = \sqrt{2\ln 2} \approx 1{,}177$$

A área sob a curva é $ac\sqrt{2\pi}:$

$$\int_{-\infty}^{+\infty} 5e^{-2(x-3)^{2}} \ dx = 5 \cdot \frac{1}{2} \cdot \sqrt{2\pi} = \frac{5\sqrt{2\pi}}{2} \approx 6{,}267$$

Dividindo $f$ por essa área obtemos uma função com integral unitária:

$$\frac{2}{5\sqrt{2\pi}}f(x) = \frac{2}{\sqrt{2\pi}}e^{-2(x-3)^{2}}$$

Essa função é a densidade de uma distribuição normal com média 3, desvio padrão $\dfrac{1}{2},$ e variância $\dfrac{1}{4}.$
