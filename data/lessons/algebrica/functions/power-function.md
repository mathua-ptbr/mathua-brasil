## Definição

Uma função potência é uma função da forma:

$$f(x) = x^a \qquad a \in \mathbb{R}$$

O expoente $a$ é um número real fixo e a variável é a base. Em uma função exponencial $g(x) = b^x,$ a base $b > 0$ é fixa e a variável $x$ é o expoente. A condição $b \neq 1$ exclui o caso constante. Para um expoente real arbitrário, a potência é definida por meio do logaritmo natural e da função exponencial:

$$x^a := e^{a\ln x} \qquad x > 0$$

Toda função potência está definida na semirreta $(0, +\infty),$ independentemente do expoente real. Se a definição se estende a $x \leq 0$ depende do valor de $a.$

Um fator constante dá a forma mais geral $f(x) = kx^a$ com $k \neq 0.$ Seu valor absoluto $|k|$ reescala as coordenadas verticais, e um valor negativo de $k$ também reflete o gráfico em relação ao eixo $x.$ O domínio permanece inalterado.

## Domínio

O domínio depende do tipo de expoente. Um expoente racional deve primeiro ser escrito na forma irredutível como $p/q,$ porque o denominador reduzido determina se bases negativas são admissíveis.

[class="table-1 -right"]

| Expoente $a$                                  | Domínio                       |
| :-------------------------------------------- | :--------------------------- |
| inteiro positivo                              | $\mathbb{R}$                 |
| inteiro negativo                              | $\mathbb{R} \setminus \{0\}$ |
| $p/q$ na forma irredutível, $q$ ímpar, $p > 0$       | $\mathbb{R}$                 |
| $p/q$ na forma irredutível, $q$ ímpar, $p < 0$       | $\mathbb{R} \setminus \{0\}$ |
| $p/q$ na forma irredutível, $q$ par, $p > 0$      | $0, +\infty)$               |
| $p/q$ na forma irredutível, $q$ par, $p < 0$      | $(0, +\infty)$               |
| [irracional, $a > 0$ | $[0, +\infty)$               |
| irracional, $a < 0$                           | $(0, +\infty)$               |
[/class]

A redução à forma irredutível não pode ser omitida. Os expoentes $2/6$ e $1/3$ denotam o mesmo número racional, e apenas a forma reduzida dá a potência em uma base negativa. Ler o expoente reduzido como uma raiz cúbica dá $(-8)^{1/3} = \sqrt[3]{-8} = -2,$ enquanto ler o não reduzido como $\sqrt[6]{(-8)^2}$ daria 2. As duas leituras coincidem para $x \geq 0,$ e a definição de uma potência real em uma base negativa usa a fração reduzida. A mesma cautela se aplica aos radicais tratados nas funções irracionais.

O expoente $a = 0$ é um caso separado. A identidade $x^0 = 1$ vale para todo $x \neq 0,$ então a função potência se reduz à constante 1 em $\mathbb{R} \setminus \{0\},$ e o valor na origem depende da convenção adotada para $0^0.$

## Expoentes naturais pares

Seja $f(x) = x^n$ com $n$ um inteiro positivo par. O domínio é $\mathbb{R}$ e a imagem é $0, +\infty),$ pois uma potência par de um número real nunca é negativa.

![Um expoente par dá um gráfico simétrico em relação ao eixo $y$, com mínimo na origem.](/diagrams/algebrica/power-function-1.svg)

+ Domínio: $\mathbb{R}$
+ Imagem: $0, +\infty)$
+ A função é [par, então seu gráfico é simétrico em relação ao eixo $y$.
+ Monotonicidade: estritamente decrescente em $(-\infty, 0]$ e estritamente crescente em $0, +\infty)$
+ A origem é o [ponto de mínimo, com $f(0) = 0.$
+ O gráfico é convexo em $\mathbb{R}.$
+ A função é contínua e diferenciável em $\mathbb{R}.$

Os limites nas duas extremidades do domínio coincidem:

$$\lim_{x \to -\infty} x^n = \lim_{x \to +\infty} x^n = +\infty$$

Todo gráfico dessa família passa por $(-1, 1),$ $(0, 0)$ e $(1, 1).$ Se $m > n$ são inteiros positivos pares, então $x^m < x^n$ para $0 < |x| < 1,$ enquanto $x^m > x^n$ para $|x| > 1.$ O caso $n = 2$ é a parábola $y = x^2.$

Uma potência par não é injetora em $\mathbb{R},$ porque $f(-x) = f(x).$ Restrita a $0, +\infty)$ ela se torna uma bijeção sobre $[0, +\infty),$ e sua [inversa ali é a raiz $y = \sqrt[n]{x}.$

## Expoentes naturais ímpares

Seja $f(x) = x^n$ com $n$ um inteiro ímpar maior que um. O expoente $n = 1$ dá a função identidade $y = x,$ cujo gráfico é a bissetriz do primeiro e do terceiro quadrantes.

![](/diagrams/algebrica/power-function-2.svg)

+ Domínio: $\mathbb{R}$
+ Imagem: $\mathbb{R}$
+ A função é ímpar, então seu gráfico é simétrico em relação à origem.
+ Monotonicidade: estritamente crescente em $\mathbb{R}$
+ A função é bijetora de $\mathbb{R}$ em $\mathbb{R}.$
+ O gráfico é côncavo em $(-\infty, 0]$ e convexo em $0, +\infty).$
+ A origem é um ponto de inflexão com tangente horizontal.

Os limites nas duas extremidades do domínio têm sinais opostos:

$$\lim_{x \to -\infty} x^n = -\infty \qquad \lim_{x \to +\infty} x^n = +\infty$$

Como $n - 1$ é par e positivo, a derivada $nx^{n-1}$ é positiva em ambos os lados da origem e se anula na origem. Assim, a origem é um [ponto estacionário, mas não um extremo. Como a função é uma bijeção de $\mathbb{R}$ sobre $\mathbb{R},$ sua inversa $y = \sqrt[n]{x}$ está definida em toda a reta, ao contrário do caso par.

## Expoentes inteiros negativos

Seja $f(x) = x^{-n} = 1/x^n$ com $n$ um inteiro positivo. Como o denominador se anula na origem, o domínio é $\mathbb{R} \setminus \{0\}.$ A função não tem zeros porque seu numerador é 1.

![](/diagrams/algebrica/power-function-3.svg)

A função $x^{-n}$ tem a mesma paridade que $x^n,$ porque $(-x)^{-n} = (-1)^n x^{-n}.$ Quando $n$ é par, a função é par, sua imagem é $(0, +\infty),$ e os dois ramos ficam ambos acima do eixo $x.$ A função é crescente em $(-\infty, 0)$ e decrescente em $(0, +\infty),$ e ambos os ramos são convexos. Quando $n$ é ímpar, a função é ímpar, sua imagem é $\mathbb{R} \setminus \{0\},$ e os ramos ocupam quadrantes opostos. A função é decrescente em cada ramo, e é côncava em $(-\infty, 0)$ e convexa em $(0, +\infty).$

> Uma função que é decrescente em cada ramo não precisa ser decrescente em seu domínio desconexo. A função $f(x) = 1/x$ é decrescente em $(-\infty, 0)$ e em $(0, +\infty),$ mas $-1 < 1$ enquanto $f(-1) = -1 < 1 = f(1).$ Uma função decrescente deve inverter toda desigualdade entre pontos de seu domínio, mas $1/x$ não inverte essa desigualdade para pontos em ramos diferentes.

O caso $n = 1$ dá $y = 1/x,$ a hipérbole retangular de equação $xy = 1.$ Ela é o modelo básico de um polo simples no estudo das funções racionais.

Os limites que determinam as assíntotas são:

$$
\begin{align}
\lim_{x \to 0^{+}} x^{-n} &= +\infty \\[6pt]
\lim_{x \to \pm\infty} x^{-n} &= 0
\end{align}
$$

A reta $x = 0$ é uma assíntota vertical e a reta $y = 0$ é uma assíntota horizontal. O limite lateral na origem pela esquerda é igual a $+\infty$ quando $n$ é par e a $-\infty$ quando $n$ é ímpar.

## Expoentes racionais e reais

Na semirreta $(0, +\infty)$ a potência $x^a$ está definida para todo expoente real. Todos os gráficos passam por $(1, 1),$ pois $1^a = 1$ para todo $a.$

![](/diagrams/algebrica/power-function-4.svg)

O sinal do expoente controla a monotonicidade, e os limites nas duas extremidades da semirreta decorrem de $x^a = e^{a\ln x}$:

$$
\lim_{x \to 0^{+}} x^{a} =
\begin{cases}
0 & \text{se } a > 0 \\[6pt]
+\infty & \text{se } a < 0
\end{cases}
\qquad
\lim_{x \to +\infty} x^{a} =
\begin{cases}
+\infty & \text{se } a > 0 \\[6pt]
0 & \text{se } a < 0
\end{cases}
$$

Para $a > 0$ a função cresce de 0 a $+\infty$ e se estende continuamente a $x = 0$ definindo $0^a = 0.$ Para $a < 0$ ela decresce de $+\infty$ a 0. Para $a = 0$ ela é constante.

Dois expoentes podem ser comparados em uma base fixa. Se $a < b,$ então

$$x^{a} > x^{b} \quad \text{para } 0 < x < 1, \qquad x^{a} < x^{b} \quad \text{para } x > 1$$

A ordem se inverte quando $x$ passa por 1 porque $x^{b}/x^{a} = x^{b-a}$ com $b - a > 0,$ e uma potência positiva de $x$ é menor que 1 quando $0 < x < 1$ e maior que 1 quando $x > 1.$

Para $0 < a < 1,$ o gráfico é côncavo, enquanto para $a > 1$ ele é convexo. A raiz quadrada $y = x^{1/2}$ pertence ao primeiro grupo e $y = x^{2}$ ao segundo. As duas curvas são reflexões uma da outra em relação à bissetriz $y = x,$ pois são mutuamente inversas em $0, +\infty).$

## Simetria

Para um expoente inteiro $n,$ temos

$$(-x)^{n} = (-1)^{n}x^{n}$$

O fator $(-1)^n$ é igual a 1 para $n$ par e a $-1$ para $n$ ímpar, então $x^n$ é uma [função par exatamente quando $n$ é par e uma função ímpar exatamente quando $n$ é ímpar.

Um expoente racional $p/q$ na forma irredutível com $q$ ímpar admite bases negativas, e o mesmo cálculo se aplica com $(-1)^{p/q} = (-1)^{p}.$ A função é par quando $p$ é par e ímpar quando $p$ é ímpar. Quando $q$ é par, ou quando o expoente é irracional, o domínio não contém nenhum número negativo e a questão da simetria não se coloca.

## Derivada

Em $(0, +\infty)$ a fórmula da derivada vale para todo expoente real. Escrevendo $x^a = e^{a\ln x}$ e aplicando a regra da cadeia, obtemos

$$
\begin{align}
\frac{d}{dx}x^{a} &= e^{a\ln x}\frac{a}{x} \\[6pt]
&= x^{a}\frac{a}{x} \\[6pt]
&= ax^{a-1}
\end{align}
$$

Para expoentes inteiros positivos a fórmula vale em $\mathbb{R},$ enquanto para expoentes inteiros negativos ela vale em $\mathbb{R} \setminus \{0\}.$ Para $a = 0,$ a derivada é zero onde quer que a função esteja definida. Para $a \neq 0,$ a derivada é um múltiplo constante da função potência com expoente $a - 1.$

A segunda derivada determina a concavidade na semirreta:

$$\frac{d^{2}}{dx^{2}}x^{a} = a(a-1)x^{a-2}$$

Como $x^{a-2} > 0$ para $x > 0,$ o sinal da segunda derivada é o sinal de $a(a-1).$ O produto é positivo para $a < 0$ e para $a > 1,$ onde o gráfico é convexo, e negativo para $0 < a < 1,$ onde o gráfico é côncavo. Os expoentes $a = 0$ e $a = 1$ dão retas, cuja segunda derivada se anula.

A primeira derivada também descreve o gráfico próximo da origem quando $a > 0.$ Quando $x \to 0^{+},$ a quantidade $ax^{a-1}$ tende a 0 para $a > 1$ e a $+\infty$ para $0 < a < 1.$ O gráfico, portanto, encontra a origem com tangente horizontal no primeiro caso e com semirreta tangente vertical no segundo. No segundo caso, o quociente de diferenças à direita diverge, então a extensão contínua tem um ponto de não diferenciabilidade na origem.

## Integral

Para $a \neq -1,$ derivar $x^{a+1}/(a+1)$ dá $x^a.$ Logo, a integral indefinida em $(0, +\infty)$ é:

$$\int x^{a} \ dx = \frac{x^{a+1}}{a+1} + c \qquad a \neq -1$$

Quando $a = -1,$ o denominador na expressão anterior se anula. A primitiva nesse caso é o logaritmo:

$$\int \frac{1}{x} \ dx = \ln|x| + c$$

## Comparação de taxas de crescimento

Duas funções potência com expoentes positivos divergem ambas no infinito, e a função com o maior expoente cresce mais rápido. Para $0 < a < b$:

$$\lim_{x \to +\infty}\frac{x^{a}}{x^{b}} = \lim_{x \to +\infty}x^{a-b} = 0$$

O quociente é uma potência com expoente negativo, então tende a zero, o que significa que $x^a$ é desprezível em relação a $x^b.$ Potências positivas também podem ser comparadas com funções logarítmicas e exponenciais. Para todo $a > 0$ e todo $c > 1$:

$$\ln x = o(x^{a}) \qquad x^{a} = o(c^{x}) \qquad x \to +\infty$$

Um logaritmo cresce mais lentamente que toda potência positiva, e toda potência positiva cresce mais lentamente que toda exponencial com base maior que um.

## Função potência e função exponencial

Funções potência e funções exponenciais têm leis de escala diferentes. Para uma função potência em $(0, +\infty),$ multiplicar a entrada por um fator $\lambda > 0$ multiplica a saída por um fator que depende apenas de $\lambda$:

$$f(\lambda x) = (\lambda x)^{a} = \lambda^{a}f(x)$$

Para uma função exponencial $g(x) = c^x$ com $c > 0$ e $c \neq 1,$ somar $h$ à entrada multiplica a saída por $c^h$:

$$g(x + h) = c^{x+h} = c^{h}g(x)$$

Uma função potência transforma uma razão fixa de entradas em uma razão fixa de saídas, enquanto uma função exponencial transforma uma diferença fixa de entradas em uma razão fixa de saídas. A área de um quadrado em função do comprimento de seu lado é uma lei de potência, enquanto uma população que se multiplica por um fator fixo em intervalos iguais obedece a uma lei exponencial.

## Exemplo

Estudamos a função

$$f(x) = x^{5/3} = \sqrt[3]{x^{5}}$$

O expoente $5/3$ está na forma irredutível com denominador ímpar e numerador positivo, então o domínio é $\mathbb{R}.$ O numerador é ímpar, logo $f$ é uma função ímpar e seu gráfico é simétrico em relação à origem. O único zero é $x = 0.$

- - -

Para $x \neq 0,$ temos $f(x) = x\sqrt[3]{x^2},$ e a regra do produto e a regra da cadeia dão

$$
\begin{align}
f'(x) &= \sqrt[3]{x^2} + \frac{2x^2}{3(x^2)^{2/3}} \\[6pt]
&= \frac{5}{3}x^{2/3} \\[6pt]
&= \frac{5}{3}\sqrt[3]{x^2}
\end{align}
$$

A raiz cúbica de um quadrado é positiva para todo $x \neq 0,$ então $f'$ é positiva em ambas as semirretas. Na origem, o quociente de diferenças é

$$f'(0) = \lim_{h \to 0}\frac{h^{5/3}}{h} = \lim_{h \to 0}h^{2/3} = 0$$

O gráfico, portanto, tem tangente horizontal na origem. A função é estritamente crescente em cada semirreta, e $f(x) < 0$ para $x < 0,$ enquanto $f(0) = 0$ e $f(x) > 0$ para $x > 0.$ Esses fatos mostram que $f$ é estritamente crescente em $\mathbb{R}.$ Como a derivada não muda de sinal, a origem é um ponto estacionário, mas não um extremo.

- - -

Para $x \neq 0,$ a segunda derivada é

$$f''(x) = \frac{10}{9}x^{-1/3} = \frac{10}{9\sqrt[3]{x}}$$

Ela é negativa para $x < 0$ e positiva para $x > 0,$ então o gráfico é côncavo em $(-\infty, 0)$ e convexo em $(0, +\infty).$ A segunda derivada não está definida em $x = 0,$ mas seu sinal muda ali, então a origem é um ponto de inflexão com tangente horizontal.

- - -

Os limites nas extremidades do domínio são

$$\lim_{x \to -\infty}f(x) = -\infty \qquad \lim_{x \to +\infty}f(x) = +\infty$$

Como $f$ é contínua, esses limites e o teorema do valor intermediário mostram que sua imagem é $\mathbb{R}.$ A função é estritamente crescente, então é uma bijeção de $\mathbb{R}$ sobre $\mathbb{R}.$ Sua inversa é a função potência com expoente recíproco:

$$f^{-1}(x) = x^{3/5}$$

Como $x^{5/3}/x = x^{2/3}$ tende a $+\infty$ quando $x \to \pm\infty,$ o gráfico não tem assíntota oblíqua. Os limites nas extremidades acima também descartam assíntotas horizontais.
