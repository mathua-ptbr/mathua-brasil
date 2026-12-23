## Introdução

O verbete arco-tangente e arco-cotangente define a arco-cotangente no círculo trigonométrico e lista seus valores de referência.

A cotangente tem período $\pi,$ portanto não é injetora em seu domínio e não possui inversa nele. No intervalo aberto $(0, \pi),$ ela é contínua, estritamente decrescente e sobrejetora sobre $\mathbb{R},$ logo é bijetora. Sua função inversa nesse intervalo é a arco-cotangente:

$$\mathrm{arccot} : \mathbb{R} \to (0, \pi)$$

A função $f(x) = \mathrm{arccot}(x)$ associa a cada número real $x$ o único ângulo em $(0, \pi)$ cuja cotangente é $x,$ com ângulos medidos em radianos. O gráfico da arco-cotangente é a reflexão do ramo restrito da cotangente em relação à reta $y = x.$

![IMG. 1](/diagrams/algebrica/arccotangent-function-1.svg)

A primeira identidade abaixo vale para todo $x$ real. Para $\theta \in \mathbb{R} \setminus \pi\mathbb{Z},$ a segunda vale exatamente quando $\theta$ está no intervalo principal:

$$
\begin{align}
\cot(\mathrm{arccot}(x)) &= x \quad \forall x \in \mathbb{R} \\[6pt]
\mathrm{arccot}(\cot(\theta)) &= \theta \quad \iff \quad \theta \in (0, \pi)
\end{align}
$$

Quando $\theta$ está fora do intervalo principal e a cotangente está definida em $\theta,$ temos $\mathrm{arccot}(\cot(\theta)) = \theta - k\pi,$ em que $k$ é o único inteiro tal que $\theta - k\pi \in (0, \pi).$ Para $\theta = -\pi/4,$ o inteiro é $k = -1$ e $\mathrm{arccot}(\cot(-\pi/4)) = 3\pi/4.$

> Uma convenção alternativa define $\mathrm{arccot}(x) = \arctan(1/x)$ para $x \neq 0$ e estabelece $\mathrm{arccot}(0) = \pi/2.$ A função resultante é ímpar em $\mathbb{R} \setminus \{0\},$ mas tem uma descontinuidade de salto em 0. O ramo usado aqui tem imagem $(0, \pi)$ e é contínuo em $\mathbb{R}.$

## Propriedades

Como inversa da cotangente restrita, a arco-cotangente tem as seguintes propriedades.

+ Domínio: $x \in \mathbb{R}$
+ Imagem: $0 < y < \pi$
+ Periodicidade: a arco-cotangente não é periódica.
+ Paridade: nem par nem ímpar, com $\mathrm{arccot}(-x) = \pi - \mathrm{arccot}(x)$
+ Monotonicidade: estritamente decrescente em seu domínio
+ Raízes: nenhuma, pois a função é positiva em todos os pontos do domínio
+ Pontos de máximo e mínimo: nenhum, pois os dois limitantes não são atingidos

A relação $\mathrm{arccot}(-x) = \pi - \mathrm{arccot}(x)$ mostra que o gráfico tem centro de simetria em $\left(0, \pi/2\right).$ Fazendo $x = 0,$ obtemos $\mathrm{arccot}(0) = \pi/2.$

A arco-cotangente tem forma fechada em termos do logaritmo complexo. Faça $w = \mathrm{arccot}(x)$ e $u = e^{2i\left(w - \pi/2\right)}.$ Usando a fórmula de Euler, a equação $\cot(w) = x$ torna-se:

$$i\frac{u - 1}{u + 1} = x$$

Resolvendo para $u,$ obtemos $u = (1 - ix)/(1 + ix).$ O número $u$ tem módulo 1. Como $2w - \pi$ está em $(-\pi, \pi),$ ele é o argumento principal de $u,$ e $\mathrm{Log}(u) = 2i\left(w - \pi/2\right).$ Isolando $w,$ obtemos:

$$\mathrm{arccot}(x) = \frac{\pi}{2} - \frac{i}{2}\mathrm{Log}\left(\frac{1 - ix}{1 + ix}\right)$$

Aqui $\mathrm{Log}$ é o logaritmo principal em $\mathbb{C} \setminus (-\infty, 0],$ definido por $\mathrm{Log}(z) = \ln|z| + i\mathrm{Arg}(z)$ com $\mathrm{Arg}(z) \in (-\pi, \pi).$ Para $x$ real, o quociente nunca está sobre o corte do ramo.

## Limites e assíntotas horizontais

A cotangente tende a $+\infty$ quando seu argumento se aproxima de 0 pela direita e a $-\infty$ quando seu argumento se aproxima de $\pi$ pela esquerda. A relação inversa fornece os limites correspondentes no infinito:

$$\lim_{x \to +\infty} \mathrm{arccot}(x) = 0 \qquad \lim_{x \to -\infty} \mathrm{arccot}(x) = \pi$$

O eixo $x$ e a reta $y = \pi$ são assíntotas horizontais. Elas são as reflexões em relação à reta $y = x$ das assíntotas verticais $x = 0$ e $x = \pi$ do ramo restrito da cotangente. Como a arco-cotangente é decrescente e limitada, seu ínfimo e seu supremo são 0 e $\pi,$ respectivamente.

Próximo à origem, o gráfico é aproximado pela reta $y = \pi/2 - x.$ Faça $y = \pi/2 - \mathrm{arccot}(x),$ de modo que $x = \tan(y)$ e $y \to 0$ quando $x \to 0.$ Como $\left(\mathrm{arccot}(x) - \pi/2\right)/x = -y/\tan(y),$ o limite padrão $\tan(y)/y \to 1$ fornece:

$$\lim_{x \to 0} \frac{\mathrm{arccot}(x) - \frac{\pi}{2}}{x} = -1$$

Para $x > 0,$ faça $t = 1/x.$ Como $\mathrm{arccot}(x) = \arctan(t),$ temos $x\mathrm{arccot}(x) = \arctan(t)/t,$ e $t \to 0^+$ quando $x \to +\infty:$

$$\lim_{x \to +\infty} x\mathrm{arccot}(x) = 1$$

Assim, $\mathrm{arccot}(x) \sim 1/x$ quando $x \to +\infty.$ A relação de simetria fornece $\pi - \mathrm{arccot}(x) \sim -1/x$ quando $x \to -\infty.$

## Derivada e integrais da função arco-cotangente

A arco-cotangente é contínua em $\mathbb{R}.$ Como a cotangente restrita é diferenciável com derivada que não se anula em nenhum ponto, a arco-cotangente é diferenciável em todos os pontos pela fórmula da derivada da função inversa. Fixe um número real $x$ e faça $y = \mathrm{arccot}(x),$ de modo que $\cot(y) = x.$ Derivando essa identidade, obtemos $-\left(1 + \cot^2(y)\right)y' = 1,$ e substituindo $\cot(y) = x,$ obtemos:

$$\frac{d}{dx}\mathrm{arccot}(x) = -\frac{1}{1 + x^2}$$

O ângulo $\pi/2 - \mathrm{arccot}(x)$ está em $(-\pi/2, \pi/2)$ e tem tangente $x.$ Pela definição da arco-tangente, $\arctan(x) + \mathrm{arccot}(x) = \pi/2.$ Como $\left|\mathrm{arccot}'(x)\right| = 1/(1 + x^2) \leq 1,$ com igualdade apenas na origem, o teorema de Lagrange mostra que a arco-cotangente é lipschitziana com constante $1:$

$$\left|\mathrm{arccot}(a) - \mathrm{arccot}(b)\right| \leq |a - b| \quad \forall a, b \in \mathbb{R}$$

Uma função lipschitziana é uniformemente contínua, logo a arco-cotangente é uniformemente contínua em $\mathbb{R}.$

Defina $F(x) := \int_x^{+\infty} 1/(1 + t^2) \ dt.$ A integral imprópria converge. Pelo Teorema Fundamental do Cálculo, $F'(x) = -1/(1 + x^2) = \mathrm{arccot}'(x),$ logo $F(x) - \mathrm{arccot}(x)$ é constante. Ambas as funções tendem a 0 quando $x \to +\infty,$ portanto a constante é zero:

$$\mathrm{arccot}(x) = \int_x^{+\infty} \frac{dt}{1 + t^2}$$

A área sob $1/(1 + t^2)$ à direita de $x$ é o ângulo $\mathrm{arccot}(x).$ Tomando o limite quando $x \to -\infty,$ obtemos a área total $\pi.$

Para calcular a integral indefinida, faça $u = \mathrm{arccot}(x)$ e $dv = dx$ na fórmula de integração por partes:

$$\int \mathrm{arccot}(x) \ dx = x\mathrm{arccot}(x) + \int \frac{x}{1 + x^2} \ dx$$

Na integral restante, o numerador é metade da derivada de $1 + x^2.$ Com a substituição $s = 1 + x^2,$ a integral torna-se $(1/2)\int 1/s \ ds,$ logo a primitiva é:

$$\int \mathrm{arccot}(x) \ dx = x\mathrm{arccot}(x) + \frac{1}{2}\ln\left(1 + x^2\right) + C$$

Como $\mathrm{arccot}(-x) + \mathrm{arccot}(x) = \pi,$ o valor médio em todo intervalo $[-a, a],$ com $a > 0,$ é $\pi/2.$ A primitiva fornece as seguintes integrais definidas:

$$\int_{-1}^{1} \mathrm{arccot}(x) \ dx = \pi \qquad \int_0^1 \mathrm{arccot}(x) \ dx = \frac{\pi}{4} + \frac{\ln 2}{2}$$

## Monotonicidade e convexidade

A derivada $-1/(1 + x^2)$ é negativa em todos os pontos, logo a arco-cotangente é estritamente decrescente em $\mathbb{R}$ e não tem pontos estacionários. A função é limitada, mas não atinge seus limitantes, portanto não tem extremos.

O sinal da segunda derivada determina a convexidade e a concavidade:

$$\frac{d^2}{dx^2}\mathrm{arccot}(x) = \frac{2x}{\left(1 + x^2\right)^2}$$

Como o denominador é positivo, a segunda derivada tem o sinal de $x.$ O gráfico é côncavo em $(-\infty, 0)$ e convexo em $(0, +\infty).$ A segunda derivada se anula em $x = 0$ e muda de sinal nesse ponto, logo $\left(0, \pi/2\right)$ é um ponto de inflexão. Em $x = 0,$ a tangente é $y = \pi/2 - x,$ e $\left|\mathrm{arccot}'(0)\right| = 1$ é o máximo de $\left|\mathrm{arccot}'\right|$ em $\mathbb{R}.$

## Série de Maclaurin

Para $|t| < 1,$ a derivada tem uma expansão em série geométrica de razão $-t^2:$

$$-\frac{1}{1 + t^2} = -\sum_{n=0}^{\infty} (-1)^n t^{2n}$$

Dentro de seu intervalo de convergência, uma série de potências pode ser integrada termo a termo. Para $|x| < 1,$ integrando de 0 a $x$ e usando $\mathrm{arccot}(0) = \pi/2,$ obtemos a série de Maclaurin, cujo raio de convergência é $1:$

$$\mathrm{arccot}(x) = \frac{\pi}{2} - \sum_{n=0}^{\infty} (-1)^n \frac{x^{2n+1}}{2n+1} = \frac{\pi}{2} - x + \frac{x^3}{3} - \frac{x^5}{5} + \cdots$$

Além do termo constante, a série contém apenas potências ímpares, pois $\mathrm{arccot}(x) - \pi/2$ é ímpar. Em $x = 1$ a série converge pelo critério de Leibniz. Pelo teorema de Abel, sua soma é $\lim_{x \to 1^-} \mathrm{arccot}(x) = \pi/4.$

Para $x \geq 1,$ a identidade $\mathrm{arccot}(x) = \arctan(1/x)$ fornece uma série em potências de $1/x:$

$$\mathrm{arccot}(x) = \frac{1}{x} - \frac{1}{3x^3} + \frac{1}{5x^5} - \frac{1}{7x^7} + \cdots$$

Para $x \geq 1,$ essa série converge, e o limitante de erro da série alternada para um truncamento fixo diminui à medida que $x$ aumenta. Para $x \leq -1,$ a relação $\mathrm{arccot}(-x) = \pi - \mathrm{arccot}(x)$ fornece a expansão correspondente:

$$\mathrm{arccot}(x) = \pi + \frac{1}{x} - \frac{1}{3x^3} + \frac{1}{5x^5} - \frac{1}{7x^7} + \cdots \quad (x \leq -1)$$
