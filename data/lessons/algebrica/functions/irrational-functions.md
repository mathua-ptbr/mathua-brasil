## Definição

Uma função irracional é uma função algébrica definida por uma expressão que, após simplificação, contém a variável independente sob um radical de índice maior que um. Uma potência racional com expoente não inteiro pode denotar um radical, mas a equivalência depende das convenções de domínio para bases negativas. Uma forma básica é uma raiz aplicada a uma expressão racional:

$$y = \sqrt[n]{f(x)} = f(x)^{1/n} \qquad n \in \mathbb{N}, \ n \geq 2$$

O radicando $f$ é uma função racional. Funções irracionais mais gerais combinam funções racionais com um número finito de extrações de raízes e mantêm pelo menos um radical contendo a variável após a simplificação. As seções seguintes focam na forma básica $\sqrt[n]{f(x)}.$ As fórmulas a seguir definem funções irracionais:

$$y = \sqrt{x^2 - 4} \qquad y = \sqrt[3]{\frac{x + 1}{x}} \qquad y = \sqrt[5]{x^3}$$

Se uma função é irracional depende de onde a variável ocorre após a simplificação, não dos números na fórmula. A função $y = \sqrt{2}x + 1$ é um polinômio de grau um com coeficiente irracional, enquanto $y = \sqrt{5}$ é constante. Em ambos os casos, a variável permanece fora de todos os radicais.

> Um radical pode desaparecer após a simplificação. Como $\sqrt{x^2} = |x|$ para todo $x$ real, a fórmula $y = \sqrt{x^2}$ define o valor absoluto em vez de uma função irracional.

## Funções irracionais e algébricas

Toda função da forma $\sqrt[n]{f(x)}$ com $f$ racional é algébrica, o que significa que satisfaz uma equação polinomial em duas variáveis. Para $y = \sqrt{x},$ elevar ambos os lados ao quadrado dá:

$$y^2 - x = 0$$

Para $y = \sqrt[3]{(x + 1)/x},$ elevar ambos os lados ao cubo dá $xy^3 - x - 1 = 0.$ Funções racionais também são algébricas porque $y = P(x)/Q(x)$ satisfaz $Q(x)y - P(x) = 0.$ Toda função irracional também é algébrica, mas sua expressão simplificada não é uma expressão racional.

As funções irracionais não esgotam as funções algébricas não racionais. Algumas funções algébricas não racionais não podem ser obtidas a partir de funções racionais por meio de um número finito de operações aritméticas e extrações de raízes, embora satisfaçam uma equação polinomial $P(x, y) = 0.$ As funções irracionais, portanto, formam uma subclasse própria das funções algébricas.

## Domínio

O domínio depende da paridade do índice. Quando $n$ é ímpar, todo número real tem exatamente uma raiz $n$-ésima real, e o radical não impõe condição alguma:

$$D = \mathrm{dom}(f) \qquad (n \ \text{ímpar})$$

Quando $n$ é par, a raiz é definida apenas para radicandos não negativos, o que restringe o domínio ao conjunto onde $f$ é não negativa:

$$D = \{\ x \in \mathrm{dom}(f) \mid f(x) \geq 0 \ \}$$

Determinar o domínio de um radical de índice par equivale, portanto, a resolver $f(x) \geq 0,$ geralmente por meio de uma análise de sinais do radicando. Considere a função

$$y = \sqrt{\frac{x - 3}{x + 1}}$$

O radicando é uma razão de dois polinômios do primeiro grau e é indefinido em $x = -1.$ O quociente é positivo quando o numerador e o denominador têm o mesmo sinal, ou seja, para $x < -1$ e $x > 3,$ e se anula em $x = 3.$ A função, portanto, tem domínio:

$$(-\infty, -1) \cup 3, +\infty)$$

Se um radical de índice par está em um denominador, seu radicando deve ser estritamente positivo. Se um radical de índice ímpar está em um denominador, seu radicando deve ser não nulo. Se o radicando contém uma fração ou outra raiz, o [domínio é a interseção das condições impostas pelas expressões internas e pelo radical externo.

A paridade do índice também determina o sinal dos valores. Uma raiz de índice par é não negativa, então $\sqrt[n]{f(x)} \geq 0$ em todo o domínio e seu gráfico nunca cruza abaixo do eixo $x$. Uma raiz de índice ímpar tem o mesmo sinal do radicando, então a função é positiva, negativa ou nula exatamente onde $f$ é.

## A função raiz quadrada

A função irracional mais simples é $y = \sqrt{x},$ com domínio e imagem ambos iguais a $0, +\infty).$ Ela é a [inversa de $x \mapsto x^2$ em $0, +\infty),$ onde elevar ao quadrado é injetora. Seu gráfico é a reflexão da metade direita da [parábola $y = x^2$ em relação à reta $y = x.$

![](/diagrams/algebrica/irrational-functions-1.svg)

A função é estritamente crescente porque $0 \leq x_1 < x_2$ implica $\sqrt{x_1} < \sqrt{x_2}.$ Em $(0, +\infty),$ suas duas primeiras derivadas são:

$$y' = \frac{1}{2\sqrt{x}} \qquad y'' = -\frac{1}{4x^{3/2}}$$

A segunda derivada negativa mostra que o gráfico é côncavo em $(0, +\infty),$ enquanto a primeira derivada tende a zero quando $x \to +\infty.$ Quando $x \to 0^+,$ $y' \to +\infty,$ então o gráfico tem uma semirreta tangente vertical na origem. A função é contínua em 0, mas não é diferenciável ali, então a origem é um ponto de não diferenciabilidade.

Quando $x \to +\infty,$ a raiz quadrada tende a $+\infty,$ enquanto $\sqrt{x}/x$ tende a zero. Logo, o gráfico não tem assíntota horizontal nem oblíqua.

## Raízes de índice ímpar

A raiz cúbica $y = \sqrt[3]{x}$ é definida em todo o $\mathbb{R}$ e assume todos os valores reais. Ela é a inversa de $x \mapsto x^3$ em toda a reta. Ela também é uma função ímpar e é estritamente crescente. Para $x \neq 0,$ suas duas primeiras derivadas são:

$$y' = \frac{1}{3\sqrt[3]{x^2}} \qquad y'' = -\frac{2}{9\sqrt[3]{x^5}}$$

A primeira derivada é positiva para $x \neq 0$ e tende a $+\infty$ quando $x \to 0,$ então o gráfico tem uma tangente vertical na origem. A segunda derivada é positiva para $x < 0$ e negativa para $x > 0.$ Assim, a curva é convexa na semirreta negativa e côncava na semirreta positiva, e a origem é um ponto de inflexão.

A função $y = \sqrt[3]{x^2}$ tem o mesmo domínio, mas se comporta de maneira diferente na origem. Ela é igual a $|x|^{2/3}$ e é par. Para $x \neq 0,$ sua derivada é:

$$y' = \frac{2}{3\sqrt[3]{x}}$$

Essa derivada tende a $-\infty$ quando $x \to 0^-$ e a $+\infty$ quando $x \to 0^+.$ O gráfico tem uma cúspide na origem, com duas semirretas tangentes verticais em sentidos opostos. A função atinge seu valor mínimo 0 ali.

![](/diagrams/algebrica/irrational-functions-2.svg)

## Expoentes fracionários e redução do índice

Para inteiros positivos $p$ e $q,$ com $q \geq 2,$ as notações $\sqrt[q]{x^p}$ e $x^{p/q}$ coincidem para $x \geq 0.$ Para $x < 0,$ escreva $p/q = r/s$ na forma irredutível. A função potência com expoente $p/q$ assume o valor $\sqrt[s]{x^r}$ quando $s$ é ímpar; se $s$ é par, ela não é definida em $x.$

A redução de um radical a um índice menor exige o mesmo cuidado. Para inteiros positivos $m,$ $n,$ e $k,$ com $n \geq 2,$ as regras para potências dão a seguinte identidade quando $x \geq 0:$

$$\sqrt[nk]{x^{mk}} = \sqrt[n]{x^m}$$

Cancelar o fator comum no índice e no expoente para $x$ negativo pode alterar o domínio ou os valores. A função $y = \sqrt[4]{x^2}$ é definida para todo $x$ real e é igual a $\sqrt{|x|},$ enquanto cancelar o fator 2 dá $\sqrt{x},$ que é definida apenas para $x \geq 0.$ As expressões coincidem para $x \geq 0,$ enquanto apenas a expressão original é definida para $x < 0.$

> Simplificar um radical só é legítimo após determinar o domínio da expressão original. Uma expressão reduzida pode ter um domínio natural diferente ou valores diferentes em entradas negativas. O domínio original deve ser mantido, e a forma reduzida pode ser usada apenas onde as duas expressões coincidem.

## Continuidade e diferenciabilidade

Para todo índice $n$ a aplicação $t \mapsto \sqrt[n]{t}$ é contínua em seu domínio. Como funções racionais são contínuas onde quer que sejam definidas, a composição $x \mapsto \sqrt[n]{f(x)}$ é contínua em todo o seu domínio.

A regra da cadeia dá a fórmula geral da derivada:

$$\frac{d}{dx}\sqrt[n]{f(x)} = \frac{f'(x)}{n\sqrt[n]{f(x)^{n-1}}}$$

Essa fórmula é válida nos pontos onde $f$ é diferenciável e $f(x) \neq 0.$ Em um zero do radicando ela é indefinida, e a diferenciabilidade exige uma análise separada. Se $f(x_0) = 0$ e $f'(x_0) \neq 0,$ o quociente de diferenças é ilimitado. O gráfico tem uma tangente vertical quando $n$ é ímpar. Quando $n$ é par, apenas um lado de $x_0$ pertence ao domínio e o gráfico tem uma semirreta tangente vertical.

## Monotonicidade e extremos

A aplicação $t \mapsto \sqrt[n]{t}$ é estritamente crescente em seu domínio. Em cada intervalo contido no domínio, $\sqrt[n]{f(x)}$ tem a mesma monotonicidade que $f$ e atinge seu máximo e mínimo nos mesmos pontos. Sua monotonicidade pode, assim, ser determinada a partir do radicando, que é uma função racional e costuma ser mais fácil de analisar.

A concavidade não é herdada da mesma forma. O radicando $x$ é afim em $0, +\infty),$ então é tanto convexo quanto côncavo, enquanto sua raiz quadrada é estritamente côncava. O radicando $x^2 + 1$ é convexo, e $\sqrt{x^2 + 1}$ também é convexo, já que sua segunda derivada é igual a $(x^2 + 1)^{-3/2}.$ O sinal da segunda derivada deve ser calculado caso a caso.

## Assíntotas

Funções irracionais podem ter [assíntotas verticais, horizontais e oblíquas. Para uma função da forma básica, uma assíntota vertical ocorre em um ponto de fronteira finito onde o radicando tende a um valor infinito. Quando o índice é par, o radicando deve tender a $+\infty;$ quando é ímpar, o radicando pode tender a $+\infty$ ou a $-\infty.$ Se o radicando tende a um limite finito $L$ quando $x \to +\infty$ ou $x \to -\infty,$ a função tende a $\sqrt[n]{L}$ e tem a assíntota horizontal $y = \sqrt[n]{L}.$ Para $n$ par, isso exige $L \geq 0,$ enquanto para $n$ ímpar, qualquer $L$ real é admissível.

Raízes quadradas de polinômios do segundo grau podem ter assíntotas oblíquas. Para $a > 0,$ considere a função:

$$y = \sqrt{ax^2 + bx + c}$$

Suas duas assíntotas oblíquas são:

$$y = \pm\sqrt{a}\left(x + \frac{b}{2a}\right)$$

A reta com o sinal positivo é aproximada quando $x \to +\infty,$ e a reta com o sinal negativo é aproximada quando $x \to -\infty.$ O exemplo mais simples é $y = \sqrt{x^2 + 1},$ cujas assíntotas são as bissetrizes $y = x$ e $y = -x.$ A primeira assíntota segue racionalizando a diferença com seu conjugado.

$$
\begin{align}
\sqrt{x^2 + 1} - x &= \frac{(x^2 + 1) - x^2}{\sqrt{x^2 + 1} + x} \\[6pt]
&= \frac{1}{\sqrt{x^2 + 1} + x}
\end{align}
$$

O denominador tende a $+\infty$ quando $x \to +\infty,$ então a diferença tende a 0 e a reta $y = x$ é uma assíntota. Substituindo $x$ por $-x$ obtém-se a assíntota $y = -x$ quando $x \to -\infty.$

![](/diagrams/algebrica/irrational-functions-3.svg)

## Exemplo 1

Estudamos a função:

$$f(x) = \sqrt{\frac{x - 1}{x + 2}}$$

O índice é par, então o radicando deve ser não negativo e o denominador não pode se anular. O quociente $(x - 1)/(x + 2)$ é positivo quando o numerador e o denominador têm o mesmo sinal, e é zero em $x = 1.$ O domínio é:

$$D = (-\infty, -2) \cup 1, +\infty)$$

O ponto $x = -2$ é excluído porque o radicando é indefinido ali, enquanto $x = 1$ pertence ao domínio e dá $f(1) = 0,$ o único zero da função.

- - -

Quando $x \to \pm\infty,$ o radicando tende a 1. Ambos os limites são:

$$\lim_{x \to \pm\infty} f(x) = 1$$

Logo, a reta $y = 1$ é uma assíntota horizontal em ambas as direções. Quando $x \to -2^-,$ o numerador tende a $-3$ e o denominador tende a 0 por valores negativos, então o radicando tende a $+\infty.$ O limite lateral correspondente é

$$\lim_{x \to -2^-} f(x) = +\infty$$

Assim, $x = -2$ é uma assíntota vertical.

- - -

Para determinar a monotonicidade, derivamos o radicando $g(x) = (x - 1)/(x + 2)$ com a [regra do quociente.

$$g'(x) = \frac{(x + 2) - (x - 1)}{(x + 2)^2} = \frac{3}{(x + 2)^2}$$

A derivada de $g$ é positiva em todo ponto do domínio, então $g$ cresce em cada um dos dois intervalos. Como a função raiz quadrada é estritamente crescente, $f$ tem a mesma monotonicidade. A derivada de $f$ é:

$$f'(x) = \frac{g'(x)}{2\sqrt{g(x)}} = \frac{3}{2(x + 2)^2}\sqrt{\frac{x + 2}{x - 1}}$$

Essa derivada é positiva onde quer que seja definida. Quando $x \to 1^+,$ o radicando tende a zero e $f'(x) \to +\infty,$ então o gráfico tem uma semirreta tangente vertical no ponto extremo $(1, 0).$

- - -

A função $f$ cresce de 1 a $+\infty$ em $(-\infty, -2)$ e de 0 a 1 em $1, +\infty),$ sem atingir o valor 1 em nenhum dos intervalos. Sua imagem é:

$$[0, 1) \cup (1, +\infty)$$

![O domínio é $(-\infty, -2) \cup [1, +\infty)$. A função cresce em cada intervalo e se aproxima da assíntota horizontal $y = 1$ em ambas as direções.](/diagrams/algebrica/irrational-functions-4.svg)

## Exemplo 2

Estudamos a função:

$$f(x) = \sqrt{x^2 - 4x}$$

O radicando fatora como $x(x - 4)$ e é não negativo para $x \leq 0$ ou $x \geq 4.$ Assim, o domínio é:

$$D = (-\infty, 0] \cup 4, +\infty)$$

A função se anula em $x = 0$ e $x = 4.$ No intervalo excluído $(0, 4)$ o radicando é negativo, então sua raiz quadrada não é um [número real.

- - -

O radicando é um polinômio do segundo grau com $a = 1$ e $b = -4,$ então a fórmula da assíntota dá as retas $y = x - 2$ e $y = -(x - 2).$ Para o ramo da direita, racionalizar a diferença dá:

$$
\begin{align}
\sqrt{x^2 - 4x} - (x - 2) &= \frac{(x^2 - 4x) - (x - 2)^2}{\sqrt{x^2 - 4x} + x - 2} \\[6pt]
&= \frac{-4}{\sqrt{x^2 - 4x} + x - 2}
\end{align}
$$

A última expressão tende a 0 quando $x \to +\infty.$ O cálculo correspondente no ramo da esquerda confirma a assíntota $y = -(x - 2).$

- - -

A derivada é:

$$f'(x) = \frac{2x - 4}{2\sqrt{x^2 - 4x}} = \frac{x - 2}{\sqrt{x^2 - 4x}}$$

O numerador é negativo em $(-\infty, 0),$ então a função decresce ali. Ele é positivo em $(4, +\infty),$ então a função cresce ali. A derivada tende a $-\infty$ quando $x \to 0^-$ e a $+\infty$ quando $x \to 4^+,$ então o gráfico encontra o eixo $x$ com uma semirreta tangente vertical em cada ponto extremo. A função atinge seu valor mínimo 0 em ambos os pontos extremos, e sua imagem é $0, +\infty).$

## Funções irracionais em equações e inequações

Equações e inequações contendo funções irracionais exigem cuidado quando um radical é eliminado elevando ambos os lados a uma potência. Para $n$ par, essa operação não é reversível. Embora $u = v$ implique $u^n = v^n,$ a recíproca vale apenas quando $u$ e $v$ têm o mesmo sinal. A equação transformada pode, portanto, ter soluções que não satisfazem a equação original.

Antes de elevar ambos os lados a uma potência, deve-se registrar o domínio e as condições de sinal. Cada candidato deve então ser testado na equação original. Procedimentos detalhados são dados em [equações irracionais e inequações irracionais, enquanto perda de raízes descreve os efeitos de transformações não equivalentes.
