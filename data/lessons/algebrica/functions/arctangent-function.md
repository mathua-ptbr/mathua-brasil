## Introdução

O verbete arco-tangente e arco-cotangente define o arco-tangente no círculo trigonométrico e lista seus valores de referência. Aqui o arco-tangente é uma função real de variável real, com ênfase em suas propriedades analíticas e em suas ligações com funções inversas.

A tangente tem período $\pi,$ portanto não é injetora em todo o seu domínio e não possui inversa nele. No intervalo aberto $\left(-\pi/2, \pi/2\right)$ ela é contínua, estritamente crescente e tem imagem $\mathbb{R},$ logo é bijetora. Sua função inversa nesse intervalo é o arco-tangente:

$$\arctan : \mathbb{R} \to \left(-\frac{\pi}{2}, \frac{\pi}{2}\right)$$

A função $f(x) = \arctan(x)$ leva um número real $x$ ao único ângulo em $\left(-\pi/2, \pi/2\right)$ cuja tangente é $x,$ com ângulos medidos em radianos. Refletir o ramo principal da tangente na reta $y = x$ produz o gráfico do arco-tangente.

![IMG. 1](/diagrams/algebrica/arctangent-function-1.svg)

A tangente e o arco-tangente são funções inversas entre o intervalo principal e $\mathbb{R}.$ Assim, a primeira composição abaixo é a identidade para todo $x$ real. Quando $\tan(\theta)$ está definida, a segunda composição retorna $\theta$ exatamente quando $\theta$ pertence ao intervalo principal:

$$
\begin{align}
\tan(\arctan(x)) &= x \\[6pt]
\arctan(\tan(\theta)) &= \theta \iff \theta \in \left(-\frac{\pi}{2}, \frac{\pi}{2}\right)
\end{align}
$$

> Quando $\theta$ está fora do intervalo principal e $\tan(\theta)$ está definida, o arco-tangente retorna $\theta - k\pi,$ em que $k$ é o único inteiro tal que $\theta - k\pi \in \left(-\pi/2, \pi/2\right).$ Para $\theta = \frac{5\pi}{6}$ temos $k = 1,$ logo $\arctan(\tan(5\pi/6)) = -\frac{\pi}{6}.$

## Propriedades

Como inversa da tangente restrita, o arco-tangente tem as seguintes propriedades.

+ Domínio: $x \in \mathbb{R}$
+ Imagem: $-\pi/2 < y < \pi/2$
+ Periodicidade: o arco-tangente não é periódico.
+ Paridade: ímpar, com $\arctan(-x) = -\arctan(x)$
+ Monotonicidade: estritamente crescente em todo o domínio
+ Raiz: $x = 0,$ o único ponto do domínio em que a função se anula
+ Pontos de máximo e de mínimo: nenhum, pois os dois limitantes não são atingidos

O arco-tangente é ímpar porque a tangente é ímpar e o intervalo principal é simétrico em relação à origem, logo seu gráfico é simétrico em relação à origem. A função é limitada e satisfaz a desigualdade de valor absoluto $\left|\arctan(x)\right| < \pi/2$ para todo $x$ real. Seu supremo $\pi/2$ e seu ínfimo $-\pi/2$ estão fora da imagem, portanto o arco-tangente não tem máximo nem mínimo.

O arco-tangente tem forma fechada em termos do logaritmo complexo. Faça $w = \arctan(x)$ e $u = e^{2iw}.$ A fórmula de Euler reescreve $\tan(w) = x$ como a equação:

$$-i\frac{u - 1}{u + 1} = x$$

Resolvendo para $u$ obtemos $u = \dfrac{1 + ix}{1 - ix}.$ O número $u$ tem módulo 1. Como $2w$ está em $(-\pi, \pi),$ ele é o argumento principal de $u,$ e $\mathrm{Log}(u) = 2iw.$ Substituindo a expressão de $u$ obtemos a fórmula:

$$\arctan(x) = -\frac{i}{2}\mathrm{Log}\left(\frac{1 + ix}{1 - ix}\right)$$

Aqui $\mathrm{Log}$ é o logaritmo principal em $\mathbb{C} \setminus (-\infty, 0],$ definido por $\mathrm{Log}(z) = \ln|z| + i\mathrm{Arg}(z)$ com $\mathrm{Arg}(z) \in (-\pi, \pi).$ Para $x$ real o quociente nunca está sobre o corte do ramo.

## Limites e assíntotas horizontais

A tangente tende a $+\infty$ quando seu argumento se aproxima de $\pi/2$ pela esquerda e a $-\infty$ quando seu argumento se aproxima de $-\pi/2$ pela direita. A relação inversa fornece os limites correspondentes no infinito:

$$
\begin{align}
\lim_{x \to +\infty} \arctan(x) &= \frac{\pi}{2} \\[6pt]
\lim_{x \to -\infty} \arctan(x) &= -\frac{\pi}{2}
\end{align}
$$

As retas $y = \pi/2$ e $y = -\pi/2$ são assíntotas horizontais do gráfico. Elas são as imagens das assíntotas verticais da tangente sob reflexão na reta $y = x.$ Perto da origem o gráfico é aproximado pela reta $y = x.$ Com $y = \arctan(x),$ temos $x = \tan(y)$ e $y \to 0$ quando $x \to 0.$ O limite padrão $\tan(y)/y \to 1$ fornece então o limite:

$$\lim_{x \to 0} \frac{\arctan(x)}{x} = 1$$

O mesmo limite descreve a aproximação à assíntota superior. Para $x > 0,$ a função arco-cotangente satisfaz $\mathrm{arccot}(x) = \arctan\left(\frac{1}{x}\right) = \pi/2 - \arctan(x).$ A substituição $t = 1/x$ fornece o limite:

$$\lim_{x \to +\infty} x\left(\frac{\pi}{2} - \arctan(x)\right) = 1$$

A distância vertical $\pi/2 - \arctan(x)$ é, portanto, assintótica a $1/x$ quando $x \to +\infty.$

## Derivada e integrais da função arco-tangente

O arco-tangente é contínuo em $\mathbb{R}.$ A tangente restrita tem derivada $1 + \tan^2(t) > 0$ no intervalo principal, logo a regra da derivada da função inversa se aplica em todos os pontos. Fixe um número real $x$ e faça $y = \arctan(x),$ de modo que $\tan(y) = x.$ Derivando essa identidade em relação a $x$ obtemos $\left(1 + \tan^2(y)\right)y' = 1.$ Como $\tan(y) = x,$ a derivada é:

$$\frac{d}{dx}\arctan(x) = \frac{1}{1 + x^2}$$

A derivada do arco-tangente é positiva e no máximo 1, com igualdade apenas na origem. O teorema de Lagrange mostra que o arco-tangente é lipschitziano com constante 1. Para todos $a, b \in \mathbb{R},$ vale a desigualdade:

$$\left|\arctan(a) - \arctan(b)\right| \leq |a - b|$$

Uma função lipschitziana é uniformemente contínua, logo o arco-tangente é uniformemente contínuo em toda a reta real. Como a derivada do arco-tangente é $\dfrac{1}{1 + x^2}$ e $\arctan(0) = 0,$ a função tem a representação integral:

$$\arctan(x) = \int_0^x \frac{dt}{1 + t^2}$$

A representação integral e os limites em $\pm\infty$ fornecem a integral imprópria. A primitiva elementar correspondente também aparece entre as integrais indefinidas usuais:

$$\int_{-\infty}^{+\infty} \frac{dx}{1 + x^2} = \pi$$

Na fórmula de integração por partes para essa integral indefinida, derivamos o arco-tangente e integramos o fator $1:$

$$\int \arctan(x) \ dx = x\arctan(x) - \int \frac{x}{1 + x^2} \ dx$$

O numerador do integrando restante é metade da derivada de $1 + x^2.$ Com $u = 1 + x^2,$ a integral restante se torna:

$$\frac{1}{2}\int \frac{1}{u} \ du$$
A primitiva é:

$$\int \arctan(x) \ dx = x\arctan(x) - \frac{1}{2}\ln\left(1 + x^2\right) + C$$

Em um intervalo simétrico em relação à origem a integral definida se anula, pois o arco-tangente é ímpar. No intervalo unitário a primitiva fornece o valor:

$$\int_0^1 \arctan(x) \ dx = \frac{\pi}{4} - \frac{\ln 2}{2}$$

## Monotonicidade e convexidade

A derivada $\dfrac{1}{1 + x^2}$ é positiva em todos os pontos, logo o arco-tangente é estritamente crescente em toda a reta real e não tem pontos estacionários nem extremos locais. Seus limitantes não são atingidos, portanto não tem máximo nem mínimo. O sinal da segunda derivada determina a convexidade e a concavidade:

$$\frac{d^2}{dx^2}\arctan(x) = -\frac{2x}{\left(1 + x^2\right)^2}$$

Como o denominador é positivo, o sinal da segunda derivada é o de $-x.$ O gráfico é convexo em $(-\infty, 0)$ e côncavo em $(0, +\infty).$ Na origem a segunda derivada se anula e muda de sinal, logo $(0, 0)$ é um ponto de inflexão.

## Série de Maclaurin

Para $|t| < 1,$ a derivada do arco-tangente tem expansão em série geométrica de razão $-t^2:$

$$\frac{1}{1 + t^2} = \sum_{n=0}^{\infty} (-1)^n t^{2n}$$

Dentro de seu intervalo de convergência uma série de potências pode ser integrada termo a termo. Integrando em $[0, x]$ e usando $\arctan(0) = 0$ obtemos a seguinte série para $|x| < 1:$

$$\arctan(x) = \sum_{n=0}^{\infty} (-1)^n \frac{x^{2n+1}}{2n+1} = x - \frac{x^3}{3} + \frac{x^5}{5} - \frac{x^7}{7} + \cdots$$

Só aparecem potências ímpares, e os coeficientes alternam de sinal. Truncando após o primeiro termo obtemos $\arctan(x) \approx x$ para $x$ pequeno. Em $x = 1$ a série da derivada diverge, mas a série do arco-tangente converge pelo critério de Leibniz, pois os valores absolutos de seus termos decrescem para zero e seus sinais se alternam. O teorema de Abel identifica sua soma com o limite de $\arctan(x)$ quando $x \to 1^-:$

$$\sum_{n=0}^{\infty} \frac{(-1)^n}{2n+1} = 1 - \frac{1}{3} + \frac{1}{5} - \frac{1}{7} + \cdots = \frac{\pi}{4}$$

Pela paridade ímpar, a série também converge em $x = -1,$ onde sua soma é $-\pi/4.$ Seu intervalo de convergência é, portanto, $[-1, 1].$ Pela estimativa da série alternada, o erro após o termo de índice $N$ é, em valor absoluto, menor que o primeiro termo omitido:

$$\dfrac{1}{2N+3}$$

Se

$$\pi_N = 4\sum_{n=0}^{N}\dfrac{(-1)^n}{2n+1}$$

então

$$|\pi - \pi_N| < \dfrac{4}{2N+3}$$
Essa estimativa garante um erro absoluto abaixo de $10^{-6}$ quando a soma contém pelo menos dois milhões de termos. A fórmula de adição do arco-tangente fornece uma identidade em que ambos os argumentos do arco-tangente têm valor absoluto menor que $1:$

$$\frac{\pi}{4} = 4\arctan\left(\frac{1}{5}\right) - \arctan\left(\frac{1}{239}\right)$$

As potências sucessivas nas duas séries têm razões $1/25$ e $1/239^2,$ logo truncar cada série após dez termos fornece uma aproximação de $\pi$ com erro menor que $1,6 \cdot 10^{-15}.$
