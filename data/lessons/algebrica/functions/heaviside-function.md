## Introdução

A função degrau de Heaviside é 0 à esquerda da origem e 1 à direita. Com $H(0)=\frac{1}{2},$ sua definição por partes é:

$$
H(x) =
\begin{cases}
0 & \text{se } x < 0 \\[6pt]
\dfrac{1}{2} & \text{se } x = 0 \\[8pt]
1 & \text{se } x > 0
\end{cases}
\quad \forall \ x \in \mathbb{R}
$$

Por exemplo, a definição fornece:

$$
H(-3) = 0 \qquad H(0) = \frac{1}{2} \qquad H(5) = 1
$$

Quando $x$ representa o tempo, $H(x)$ modela uma grandeza que é 0 para $x<0$ e tem o valor constante 1 para $x>0,$ como a tensão normalizada de um circuito ligado no instante zero.

![](/diagrams/algebrica/heaviside-function-1.svg)

O gráfico tem duas semirretas horizontais, uma na altura 0 para $x<0$ e outra na altura 1 para $x>0,$ juntamente com o ponto isolado $\left(0, \frac{1}{2}\right)$ a meio caminho entre elas. Nenhuma das semirretas horizontais encontra o eixo $y$.

> O valor de $H(0)$ depende da convenção. A escolha $H(0)=0$ torna $H$ contínua à esquerda no salto, enquanto a escolha $H(0)=1$ a torna contínua à direita. O valor $\frac{1}{2}$ adotado aqui mantém válida a identidade $H(x)+H(-x)=1$ em toda a reta real e faz de $H$ o limite pontual da sigmoide reescalada $\sigma(kx)$ quando $k \to +\infty.$

## Propriedades

+ Domínio: $\mathbb{R}$
+ Imagem: $\left\{ 0,\ \dfrac{1}{2},\ 1 \right\}$
+ A função é limitada, pois $0 \leq H(x) \leq 1$ para todo $x \in \mathbb{R}.$
+ A função é não decrescente em $\mathbb{R}$ e é constante em cada um dos intervalos $(-\infty, 0)$ e $(0, +\infty).$
+ A função não é par nem ímpar; ela satisfaz $H(x)+H(-x)=1$ para todo $x \in \mathbb{R}.$
+ A função tem uma descontinuidade de salto de amplitude 1 em $x=0$ e é contínua em todos os outros pontos.
+ A derivada existe e é igual a zero em cada ponto das duas semirretas abertas. Na origem a derivada não existe.
+ A função é idempotente fora da origem, pois $H(x)^2 = H(x)$ sempre que $x \neq 0.$
+ A função é integrável à Riemann em todo intervalo limitado, pois é limitada e sua única descontinuidade está em $x=0.$

Os dois limites laterais na origem são:

$$
\begin{align}
\lim_{x \to 0^-} H(x) &= 0 \\[6pt]
\lim_{x \to 0^+} H(x) &= 1
\end{align}
$$

Seus valores são diferentes, então o limite bilateral $\lim_{x \to 0} H(x)$ não existe e $H$ tem uma descontinuidade de salto na origem. O salto tem amplitude $1-0=1.$

## Limites, derivadas e integrais

Como $H$ é constante em cada semirreta, seus limites no infinito são:

$$
\begin{align}
\lim_{x \to -\infty} H(x) &= 0 \\[6pt]
\lim_{x \to +\infty} H(x) &= 1
\end{align}
$$

As retas $y=0$ e $y=1$ são assíntotas horizontais. O gráfico coincide com $y=0$ em $(-\infty,0)$ e com $y=1$ em $(0,+\infty).$

- - -

Como $H$ é constante em cada semirreta aberta, sua derivada é:

$$
\frac{d}{dx} H(x) = 0 \quad \text{para } x \neq 0
$$

Em $x=0$ a derivada clássica não existe, pois uma função que não é contínua em um ponto não pode ser diferenciável nesse ponto. No sentido das distribuições, a derivada da função de Heaviside é a delta de Dirac:

$$
\frac{d}{dx} H(x) = \delta(x)
$$

A delta de Dirac tem suporte na origem e massa total 1, igual à amplitude do salto. De modo equivalente, $H$ é uma primitiva distribucional de $\delta.$ Essa identidade não determina o valor na origem, porque alterar uma função em um único ponto não altera a distribuição associada a ela.

A função sinal salta de $-1$ para 1 na origem. Seu salto tem amplitude 2, e sua derivada distribucional é $2\delta(x).$

- - -

Em cada semirreta aberta, $xH(x)+c$ é uma primitiva clássica de $H.$ Não existe primitiva clássica em nenhum intervalo aberto que contenha a origem, pois o teorema de Darboux garante que toda derivada tem a propriedade do valor intermediário, enquanto $H$ tem um salto. A integral acumulada a partir da origem é:

$$
\int_0^x H(t) \ dt = xH(x)
$$

A integral definida em um intervalo $[a,b]$ mede a parte desse intervalo situada à direita da origem. Para $a<b$ obtemos:

$$
\int_a^b H(x) \ dx =
\begin{cases}
0 & \text{se } b \leq 0 \\[6pt]
b & \text{se } a < 0 < b \\[6pt]
b-a & \text{se } 0 \leq a
\end{cases}
$$

No caso intermediário, $H$ é 0 em $[a,0)$ e 1 em $(0,b].$ Seu valor em 0 não afeta a integral, que é o comprimento de $[0,b],$ ou seja, $b.$

## A função rampa

A integral acumulada acima é a função rampa:

$$R(x) = xH(x)$$

![](/diagrams/algebrica/heaviside-function-2.svg)

O gráfico é a metade negativa do eixo $x$ unida à bissetriz $y=x$ no primeiro quadrante. Em modelos de circuitos, $R$ descreve uma tensão que cresce a uma taxa constante após o fechamento da chave, enquanto $H$ tem um salto instantâneo.

A função rampa é contínua na origem, pois ambos os limites laterais são zero e $R(0)=0.$ Derivando em cada semirreta obtemos $R'(x)=0$ para $x<0$ e $R'(x)=1$ para $x>0.$ As duas derivadas laterais na origem são diferentes, então $R$ tem um ponto anguloso ali. Assim, $R'(x)=H(x)$ para todo $x\neq 0.$

A função rampa tem uma expressão equivalente em termos do valor absoluto:

$$R(x) = \frac{x+|x|}{2}$$

Para $x>0$ o numerador é igual a $2x$ e o quociente é igual a $x.$ Para $x<0$ temos $|x|=-x,$ então o numerador é igual a $x-x=0.$ Na origem ambas as expressões se anulam, e as duas fórmulas coincidem em todo o $\mathbb{R}.$

## Relação com a função sinal e o valor absoluto

A função de Heaviside e a função sinal diferem por uma transformação afim de seus valores. Somando 1 a $\mathrm{sgn}(x)$ e dividindo o resultado por dois, obtemos:

$$H(x) = \frac{1+\mathrm{sgn}(x)}{2}$$

Resolvendo a relação para $\mathrm{sgn}(x)$ obtemos:

$$\mathrm{sgn}(x) = 2H(x)-1$$

Na origem, onde $H(0)=\frac{1}{2},$ as duas identidades se reduzem a $\frac{1}{2}=\frac{1+0}{2}$ e $0=2\cdot\frac{1}{2}-1.$

Substituindo a segunda identidade em $|x| = x\mathrm{sgn}(x)$ obtemos uma expressão para o valor absoluto em termos de $H:$

$$|x| = x\left(2H(x)-1\right)$$

Para $x>0$ o colchete é igual a 1 e o produto é igual a $x,$ enquanto para $x<0$ o colchete é igual a $-1$ e o produto é igual a $-x.$

## Transladar o degrau e escrever funções por partes de forma compacta

Substituir $x$ por $x-a$ desloca o salto da origem para o ponto $a:$

$$
H(x-a) =
\begin{cases}
0 & \text{se } x < a \\[6pt]
\dfrac{1}{2} & \text{se } x = a \\[8pt]
1 & \text{se } x > a
\end{cases}
$$

O degrau transladado é 0 para $x<a$ e 1 para $x>a.$ Multiplicar uma fórmula por $H(x-a)$ a mantém para $x>a$ e a torna zero para $x<a,$ o que fornece uma notação compacta para funções definidas por partes. Dadas duas fórmulas $f_1$ e $f_2$ unidas em $a,$ considere a expressão:

$$f(x) = f_1(x) + \left(f_2(x)-f_1(x)\right)H(x-a)$$

Ela é igual a $f_1(x)$ para $x<a$ e a $f_2(x)$ para $x>a,$ porque $H(x-a)=0$ no primeiro caso e $H(x-a)=1$ no segundo. Na junção, a expressão tem o valor $\frac{f_1(a)+f_2(a)}{2}.$ Considere a função definida por:

$$
f(x) =
\begin{cases}
2 & \text{se } x < 3 \\[6pt]
x^2 & \text{se } x > 3
\end{cases}
$$

Para $x\neq 3,$ ela pode ser escrita como $f(x) = 2 + (x^2-2)H(x-3).$ Em $x=3$ essa expressão tem o valor $\frac{11}{2},$ enquanto a definição por partes acima não especifica um valor.

- - -

Subtrair um degrau transladado de outro isola um intervalo limitado. Para $a<b,$ defina:

$$p(x) = H(x-a)-H(x-b)$$

A função $p$ é igual a 1 em $(a,b)$ e a 0 para $x<a$ ou $x>b.$

![](/diagrams/algebrica/heaviside-function-3.svg)

Como $H(0)=\frac{1}{2},$ temos $p(a)=p(b)=\frac{1}{2}.$ A função $p$ é o pulso retangular de altura unitária com suporte em $[a,b].$ Multiplicar uma fórmula por $p$ a preserva em $(a,b),$ a torna zero fora de $[a,b],$ e divide seus valores pela metade nos extremos. Fora das junções, uma função com fórmulas $f_1,$ $f_2$ e $f_3$ em $(-\infty,a),$ $(a,b)$ e $(b,+\infty)$ pode ser escrita como:

$$f(x) = f_1(x) + \left(f_2(x)-f_1(x)\right)H(x-a) + \left(f_3(x)-f_2(x)\right)H(x-b)$$

Em $a$ e $b,$ essa fórmula atribui as médias dos valores adjacentes. Quaisquer outros valores nas junções devem ser especificados separadamente.

- - -

Se $t$ representa o tempo, uma chave que muda uma tensão de 0 para 120 volts em $t=5$ é modelada por:

$$V(t) = 120H(t-5)$$

A tensão é 0 para $t<5,$ é 120 volts para $t>5,$ e é igual a 60 volts em $t=5$ sob a convenção adotada.

Uma tensão que cresce a uma taxa constante de 0 a 120 volts ao longo dos primeiros 60 segundos e depois permanece nesse valor é modelada por uma combinação linear de duas rampas:

$$V(t) = 2tH(t)-2(t-60)H(t-60)$$

Para $0<t<60$ o segundo termo é zero e $V(t)=2t,$ que atinge 120 em $t=60.$ Para $t>60$ ambos os fatores de Heaviside são iguais a 1, e a diferença é $2t-2(t-60)=120,$ então a tensão permanece constante em 120 volts.

## Transformada de Laplace da função de Heaviside

Para $s$ real, a transformada de Laplace de uma função $f$ definida para $t \geq 0$ é a integral imprópria abaixo, sempre que ela converge:

$$\mathcal{L}\{f(t)\}(s) = \int_0^{+\infty} f(t)e^{-st} \ dt$$

Para o degrau transladado com $a \geq 0,$ o fator $H(t-a)$ é 0 para $t<a$ e 1 para $t>a.$ Seu valor $\frac{1}{2}$ em $t=a$ não afeta a integral, então o limite inferior passa a ser $a:$

$$\mathcal{L}\{H(t-a)\}(s) = \int_a^{+\infty} e^{-st} \ dt$$

Integrando até um limite finito $M$ e fazendo $M \to +\infty$ obtemos, para $s>0:$

$$
\begin{align}
\int_a^{M} e^{-st} \ dt &= \frac{e^{-as}-e^{-Ms}}{s} \\[6pt]
\lim_{M \to +\infty} \frac{e^{-as}-e^{-Ms}}{s} &= \frac{e^{-as}}{s}
\end{align}
$$

A transformada do degrau transladado é, portanto:

$$\mathcal{L}\{H(t-a)\}(s) = \frac{e^{-as}}{s} \quad \text{para } s>0$$

Fazendo $a=0$ recuperamos a transformada do degrau na origem, $\mathcal{L}\{H(t)\}(s)=\frac{1}{s}.$ A restrição $s>0$ é necessária para que a integral imprópria convirja, pois $e^{-Ms}$ tende a zero apenas quando $s$ é positivo.

Para $a \geq 0,$ o mesmo cálculo aplicado a um produto fornece a regra do deslocamento. Se $F(s)=\mathcal{L}\{f(t)\}(s),$ a substituição $u=t-a$ na integral que define a transformada fornece:

$$\mathcal{L}\{H(t-a)f(t-a)\}(s) = e^{-as}F(s)$$

Assim, $H(t-a)f(t-a)$ é a entrada $f$ atrasada de $a,$ e sua transformada de Laplace é $e^{-as}F(s).$
