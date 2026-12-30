## Reconhecendo a forma de um integrando

À primeira vista, a integração costuma parecer mais difícil que a derivação. A notação é desconhecida, a definição usa um limite de somas sobre partições, e um exercício geralmente exige uma escolha antes que o cálculo comece. A maioria das integrais em um curso de cálculo, no entanto, usa uma pequena tabela de primitivas, alguns métodos gerais e a capacidade de reconhecer a forma do integrando.

A derivação tem um procedimento fixo nesse nível. Para uma função elementar construída a partir de componentes deriváveis, as regras para somas, produtos, quocientes e composições produzem sua derivada em um número finito de passos. A integração não tem procedimento correspondente. Em particular, a primitiva de um produto ou quociente não pode ser obtida diretamente das primitivas de seus fatores. A forma do integrando determina qual reescrita ou método é apropriado.

O mesmo integrando pode ser calculado por substituição, integração por partes ou reescrita algébrica, e os cálculos resultantes podem ter comprimentos muito diferentes. Uma boa escolha torna a próxima integral mais simples. Uma escolha ruim pode torná-la mais longa ou iniciar uma repetição que não termina. Por exemplo, a integração por partes aplicada a $\int xe^x \ dx,$ com a exponencial derivada e a potência integrada, dá:

$$\int xe^x \ dx = \frac{x^2}{2}e^x - \int \frac{x^2}{2}e^x \ dx$$

Repetir essa escolha aumenta o grau do fator algébrico a cada passo. Com $u=x$ e $dv=e^x \ dx,$ a derivação diminui o grau do fator polinomial, e uma aplicação dá a primitiva. Uma substituição passa pelo mesmo teste apenas quando o novo integrando é mais simples que o original.

Dentro das famílias tratadas em um curso padrão de cálculo, o cálculo é em grande parte mecânico uma vez que a forma do integrando foi reconhecida. Mesmo um integrando complicado geralmente se reduz a uma sequência finita de reescritas algébricas e técnicas padrão. A experiência é necessária principalmente para escolher uma sequência curta e abandonar uma substituição ou integração por partes quando ela torna a expressão mais complicada.

A memorização faz parte desse processo. As primitivas básicas e um pequeno conjunto de identidades algébricas e trigonométricas devem ser memorizados. Quando essas fórmulas são lembradas imediatamente, um integrando complicado pode ser separado em partes familiares. Se cada fórmula tiver que ser deduzida ou consultada, o padrão subjacente é mais difícil de perceber.

A derivação verifica toda primitiva proposta. Se a derivada é o integrando original, o cálculo está correto, independentemente de como a primitiva foi encontrada.

Ao longo desta página, toda fórmula é entendida em um intervalo conexo onde todas as expressões envolvidas estão definidas.

## Primitivas básicas

Uma pequena tabela de primitivas básicas é o ponto de partida para cálculos mais longos. O caso mais simples é a integral da função nula:

$$\int 0 \ dx = c$$

Pelo teorema de Lagrange, uma função com derivada nula em um intervalo é constante. Assim, as primitivas da função nula são exatamente as funções constantes. Para a função constante igual a 1, o integrando muitas vezes é deixado implícito:

$$\int 1 \ dx = \int dx = x + c$$

A identidade vale porque $\frac{d}{dx}x=1.$

- - -

A regra da potência vale para todo expoente real exceto $-1,$ em cada intervalo onde a potência está definida:

$$\int x^n \ dx = \frac{x^{n+1}}{n+1} + c \qquad n \neq -1$$

Derivar o lado direito confirma isso:

$$\frac{d}{dx}\left(\frac{x^{n+1}}{n+1}\right) = \frac{(n+1)x^{n}}{n+1} = x^{n}$$

O expoente $n=-1$ é excluído porque faz o denominador se anular. Sua primitiva é logarítmica:

$$\int \frac{1}{x} \ dx = \ln|x| + c$$

O valor absoluto está presente porque $1/x$ está definida tanto em $(-\infty,0)$ quanto em $(0,+\infty),$ enquanto a função logarítmica aceita apenas argumentos positivos.

- - -

A tabela abaixo contém as fórmulas usadas com mais frequência. Cada uma é uma entrada na tabela de derivadas lida ao contrário.


|                     |                                                                        |
| ------------------- | ---------------------------------------------------------------------- |
| Função nula       | $$\int 0 \ dx = c$$                                                    |
| Constante            | $$\int dx = x + c$$                                                    |
| Regra da potência          | $$\int x^n \ dx = \dfrac{x^{n+1}}{n+1} + c \quad n \neq -1$$           |
| Caso logarítmico    | $$\int \dfrac{1}{x} \ dx = \ln \lvert x \rvert + c$$                   |
| Exponencial natural | $$\int e^x \ dx = e^x + c$$                                            |
| Exponencial geral | $$\int a^x \ dx = \dfrac{a^x}{\ln a} + c \quad a > 0, \ a \neq 1$$     |
| Seno                | $$\int \sin x \ dx = -\cos x + c$$                                     |
| Cosseno                | $$\int \cos x \ dx = \sin x + c$$                                      |
| Secante ao quadrado      | $$\int \dfrac{1}{\cos^2 x} \ dx = \tan x + c$$                         |
| Cossecante ao quadrado    | $$\int \dfrac{1}{\sin^2 x} \ dx = -\cot x + c$$                        |
| Arco-tangente          | $$\int \dfrac{1}{1 + x^2} \ dx = \arctan x + c$$                       |
| Arco-seno             | $$\int \dfrac{1}{\sqrt{1 - x^2}} \ dx = \arcsin x + c$$                |
| Seno hiperbólico | $$\int \sinh x \ dx = \cosh x + c$$                                    |
| Cosseno hiperbólico   | $$\int \cosh x \ dx = \sinh x + c$$                                    |


> A página sobre integrais indefinidas contém a lista completa e uma dedução de cada entrada. As demais funções circulares e hiperbólicas são tratadas em integral de funções trigonométricas, e os casos exponenciais em integral da função exponencial.

## Linearidade da integral

Se $F'=f$ e $G'=g,$ a integração é linear a menos da constante aditiva arbitrária:

$$\int [\alpha f(x) + \beta g(x)] \ dx = \alpha F(x) + \beta G(x) + c \qquad \alpha, \beta \in \mathbb{R}$$

Essa fórmula é a linearidade da derivação lida ao contrário. Ela separa uma soma em termos que podem ser combinados individualmente com a tabela de primitivas básicas.

Para o integrando abaixo, a linearidade separa três termos padrão:

$$\int \left(6x^5 - 4\sqrt[3]{x} + \frac{7}{x}\right) \ dx$$

$$
\begin{align}
\int \left(6x^5 - 4\sqrt[3]{x} + \frac{7}{x}\right) \ dx &= 6\int x^5 \ dx - 4\int x^{1/3} \ dx + 7\int \frac{dx}{x} \\[6pt]
&= 6 \cdot \frac{x^6}{6} - 4 \cdot \frac{x^{4/3}}{4/3} + 7\ln|x| + c \\[6pt]
&= x^6 - 3x^{4/3} + 7\ln|x| + c
\end{align}
$$

A primitiva é, portanto, $x^6-3x^{4/3}+7\ln|x|+c.$

- - -

A linearidade se aplica a somas, mas não tem contrapartida para produtos ou quocientes. Para ver a falha no caso de produtos, tome $f(x)=g(x)=x.$ A integral de seu produto é:

$$\int x^2 \ dx = \frac{x^3}{3} + c$$

O produto de uma primitiva de $f$ e uma primitiva de $g$ é:

$$\frac{x^2}{2} \cdot \frac{x^2}{2} = \frac{x^4}{4}$$

A derivada da segunda expressão é $x^3,$ não $x^2.$ Assim, a integral de um produto não é o produto das integrais. A mesma falha ocorre para quocientes. Um produto pode exigir integração por partes ou substituição, enquanto um quociente pode exigir reescrita algébrica ou decomposição em frações parciais.

- - -

A simplificação algébrica muitas vezes transforma o integrando em uma soma de termos padrão. Aqui, basta expandir o quadrado:

$$\int \frac{(x+1)^2}{x} \ dx$$

$$
\begin{align}
\int \frac{(x+1)^2}{x} \ dx &= \int \frac{x^2 + 2x + 1}{x} \ dx \\[6pt]
&= \int \left(x + 2 + \frac{1}{x}\right) \ dx \\[6pt]
&= \frac{x^2}{2} + 2x + \ln|x| + c
\end{align}
$$

A primitiva é $\frac{x^2}{2}+2x+\ln|x|+c.$

A próxima integral exige apenas a divisão termo a termo:

$$\int \frac{2x^4 - 3}{x^2} \ dx$$

$$
\begin{align}
\int \frac{2x^4 - 3}{x^2} \ dx &= \int \left(2x^2 - 3x^{-2}\right) \ dx \\[6pt]
&= \frac{2x^3}{3} + 3x^{-1} + c \\[6pt]
&= \frac{2x^3}{3} + \frac{3}{x} + c
\end{align}
$$

A primitiva é $\frac{2x^3}{3}+\frac{3}{x}+c.$

> Essa reescrita é álgebra comum e deve vir antes da escolha de um método de integração sempre que reduz o integrando a termos padrão.

## A regra da potência composta

A regra da potência se estende a uma potência de uma função derivável multiplicada por sua derivada:

$$\int [f(x)]^n f'(x) \ dx = \frac{[f(x)]^{n+1}}{n+1} + c \qquad n \neq -1$$

A regra da cadeia mostra que a derivada do lado direito é o integrando. A fórmula se aplica quando uma potência de $f(x)$ aparece junto com $f'(x),$ possivelmente a menos de um fator constante não nulo.

Com $f(x)=x^2+1,$ o fator $x$ é metade de $f'(x):$

$$\int x(x^2+1)^5 \ dx$$

$$
\begin{align}
\int x(x^2+1)^5 \ dx &= \frac{1}{2}\int (x^2+1)^5 \cdot 2x \ dx \\[6pt]
&= \frac{1}{2} \cdot \frac{(x^2+1)^6}{6} + c \\[6pt]
&= \frac{(x^2+1)^6}{12} + c
\end{align}
$$

O fator $1/2$ compensa a derivada de $x^2+1,$ então a primitiva é $\frac{(x^2+1)^6}{12}+c.$

- - -

Expoentes negativos e fracionários não exigem nova regra. Com $f(x)=x^3+8$ e $n=-1/2,$ temos:

$$\int \frac{x^2}{\sqrt{x^3+8}} \ dx$$

$$
\begin{align}
\int \frac{x^2}{\sqrt{x^3+8}} \ dx &= \frac{1}{3}\int (x^3+8)^{-1/2} \cdot 3x^2 \ dx \\[6pt]
&= \frac{1}{3} \cdot \frac{(x^3+8)^{1/2}}{1/2} + c \\[6pt]
&= \frac{2}{3}\sqrt{x^3+8} + c
\end{align}
$$

A primitiva é $\frac{2}{3}\sqrt{x^3+8}+c.$

- - -

A função interna também pode ser trigonométrica. Como $(\sin x)'=\cos x,$ temos:

$$\int \sin^3 x \cos x \ dx$$

$$
\begin{align}
\int \sin^3 x \cos x \ dx &= \int (\sin x)^3 (\sin x)' \ dx \\[6pt]
&= \frac{\sin^4 x}{4} + c
\end{align}
$$

A primitiva é $\frac{\sin^4 x}{4}+c.$

## A derivada logarítmica

Para o expoente excluído $n=-1,$ a fórmula composta é logarítmica. Seu numerador é a derivada de seu denominador:

$$\int \frac{f'(x)}{f(x)} \ dx = \ln|f(x)| + c$$

Essa é a regra da cadeia aplicada a $\ln|f(x)|.$ Um múltiplo constante de $f'(x)$ pode ser ajustado pela linearidade.

> Para aplicar essa fórmula diretamente, o numerador deve ser $f'(x),$ a menos de um fator constante não nulo. Em geral, a integral de $1/f(x)$ não é $\ln|f(x)|.$ Um denominador linear tem derivada constante, então $\int \frac{dx}{ax+b}$ tem primitiva logarítmica. Em contrapartida, $\int \frac{dx}{x^2+1}$ tem um arco-tangente como primitiva.

- - -

Para um denominador linear, a fórmula é:

$$\int \frac{dx}{ax+b} = \frac{1}{a}\ln|ax+b| + c \qquad a \neq 0$$

O fator $1/a$ compensa a derivada $a$ do denominador. Com o denominador $2x+7,$ o coeficiente é $1/2:$

$$\int \frac{dx}{2x+7}$$

$$
\begin{align}
\int \frac{dx}{2x+7} &= \frac{1}{2}\int \frac{2 \ dx}{2x+7} \\[6pt]
&= \frac{1}{2}\ln|2x+7| + c
\end{align}
$$

Assim, a primitiva é $\frac{1}{2}\ln|2x+7|+c.$

- - -

Quocientes trigonométricos muitas vezes têm a forma logarítmica porque a derivada do denominador já está presente no numerador. Como $(\cos x)'=-\sin x,$ a função tangente exige um sinal de menos:

$$\int \tan x \ dx$$

$$
\begin{align}
\int \tan x \ dx &= \int \frac{\sin x}{\cos x} \ dx \\[6pt]
&= -\int \frac{-\sin x}{\cos x} \ dx \\[6pt]
&= -\ln|\cos x| + c
\end{align}
$$

A forma logarítmica dá $\int \tan x \ dx=-\ln|\cos x|+c.$

- - -

Para $f(x)=1+\sin x,$ o numerador é exatamente $f'(x):$

$$\int \frac{\cos x}{1 + \sin x} \ dx$$

$$
\begin{align}
\int \frac{\cos x}{1 + \sin x} \ dx &= \int \frac{(1 + \sin x)'}{1 + \sin x} \ dx \\[6pt]
&= \ln|1 + \sin x| + c
\end{align}
$$

A primitiva é $\ln|1+\sin x|+c.$

- - -

Uma reescrita algébrica ou trigonométrica pode revelar a forma logarítmica. Dividir numerador e denominador por $\cos^2 x$ produz a derivada de $\tan x$ no numerador:

$$\int \frac{dx}{\sin x \cos x}$$

$$
\begin{align}
\int \frac{dx}{\sin x \cos x} &= \int \frac{1/\cos^2 x}{\sin x \cos x / \cos^2 x} \ dx \\[6pt]
&= \int \frac{1/\cos^2 x}{\tan x} \ dx \\[6pt]
&= \int \frac{(\tan x)'}{\tan x} \ dx \\[12pt]
&= \ln|\tan x| + c
\end{align}
$$

Portanto, a primitiva é $\ln|\tan x|+c$ em cada intervalo onde o integrando está definido.

## Primitivas de funções compostas

A regra da potência composta e a derivada logarítmica decorrem ambas da regra da cadeia. De modo mais geral, se $F'=g,$ então:

$$\int g(f(x))f'(x) \ dx=F(f(x))+c$$

Cada primitiva básica tem uma forma composta na qual a derivada da função interna também está presente. Quando essa forma é visível, nenhuma variável temporária é necessária.


|             |                                                                                       |
| ----------- | ------------------------------------------------------------------------------------- |
| Potência       | $$\int [f(x)]^n f'(x) \ dx = \dfrac{[f(x)]^{n+1}}{n+1} + c \quad n \neq -1$$           |
| Logaritmo   | $$\int \dfrac{f'(x)}{f(x)} \ dx = \ln \lvert f(x) \rvert + c$$                         |
| Exponencial | $$\int e^{f(x)} f'(x) \ dx = e^{f(x)} + c$$                                            |
| Seno        | $$\int \sin(f(x))f'(x) \ dx = -\cos(f(x)) + c$$                                          |
| Cosseno      | $$\int \cos(f(x))f'(x) \ dx = \sin(f(x)) + c$$                                           |
| Arco-tangente  | $$\int \dfrac{f'(x)}{1 + [f(x)]^2} \ dx = \arctan f(x) + c$$                           |
| Arco-seno     | $$\int \dfrac{f'(x)}{\sqrt{1 - [f(x)]^2}} \ dx = \arcsin f(x) + c$$                    |


Para a função interna $\arctan x,$ a derivada $1/(1+x^2)$ já está presente:

$$\int \frac{e^{\arctan x}}{1+x^2} \ dx$$

$$
\begin{align}
\int \frac{e^{\arctan x}}{1+x^2} \ dx &= \int e^{\arctan x}(\arctan x)' \ dx \\[6pt]
&= e^{\arctan x} + c
\end{align}
$$

Como $(\arctan x)'=1/(1+x^2),$ a primitiva é $e^{\arctan x}+c.$

## Substituição

A integração por substituição troca uma função interna por uma nova variável e reescreve a integral em termos dessa variável:

$$\int f(g(x)) g'(x) \ dx = \int f(u) \ du \qquad u = g(x), \quad du = g'(x) \ dx$$

O método tem quatro passos. Escolha $u=g(x),$ calcule $du=g'(x) \ dx,$ reescreva cada parte da integral em termos de $u,$ e substitua $g(x)$ de volta na primitiva. A regra da potência composta e a derivada logarítmica são os casos especiais em que o novo integrando é uma potência ou um recíproco.

Se a função interna é linear e $F$ é uma primitiva de $f,$ então:

$$\int f(ax+b) \ dx = \frac{1}{a}F(ax+b) + c \qquad a \neq 0$$

Cada entrada da tabela tem, portanto, uma versão com argumento linear, e seu coeficiente é $1/a.$

> Uma substituição deve tornar o integrando mais simples. Se a nova expressão for mais longa, ou se ambas as variáveis permanecerem sem uma relação simples entre elas, escolha uma substituição ou método diferente.

- - -

Uma substituição não precisa remover toda ocorrência de $x$ por cancelamento. Se $u=g(x)$ pode ser resolvida para $x,$ as ocorrências restantes de $x$ podem ser expressas em termos de $u.$ Com $u=x+4,$ temos também $x=u-4:$

$$\int \frac{x}{\sqrt{x+4}} \ dx$$

$$u = x + 4 \qquad x = u - 4 \qquad dx = du$$

$$
\begin{align}
\int \frac{x}{\sqrt{x+4}} \ dx &= \int \frac{u-4}{\sqrt{u}} \ du \\[6pt]
&= \int \left(u^{1/2} - 4u^{-1/2}\right) \ du \\[6pt]
&= \frac{2}{3}u^{3/2} - 8u^{1/2} + c \\[6pt]
&= \frac{2}{3}(x+4)^{3/2} - 8\sqrt{x+4} + c
\end{align}
$$

A substituição de volta na expressão final dá $\frac{2}{3}(x+4)^{3/2}-8\sqrt{x+4}+c.$

- - -

A escolha $u=e^x$ transforma a função exponencial no integrando abaixo em uma função racional:

$$\int \frac{dx}{e^x + 1}$$

$$u = e^x \qquad du = e^x \ dx \qquad dx = \frac{du}{u}$$

$$
\begin{align}
\int \frac{dx}{e^x + 1} &= \int \frac{du}{u(u+1)} \\[6pt]
&= \int \left(\frac{1}{u} - \frac{1}{u+1}\right) \ du \\[6pt]
&= \ln|u| - \ln|u+1| + c \\[6pt]
&= x - \ln(e^x + 1) + c
\end{align}
$$

A primitiva resultante é $x-\ln(e^x+1)+c.$

> A decomposição de $\frac{1}{u(u+1)}$ em duas frações mais simples é a decomposição em frações parciais, o método geral para integrais de funções racionais. Como $e^x>0$ e $e^x+1>0,$ a última linha não tem valores absolutos.

- - -

Para um integrando contendo $\sqrt{x},$ a escolha $u=\sqrt{x}$ remove o radical:

$$\int \frac{dx}{\sqrt{x}(1+x)}$$

$$u = \sqrt{x} \qquad x = u^2 \qquad dx = 2u \ du$$

$$
\begin{align}
\int \frac{dx}{\sqrt{x}(1+x)} &= \int \frac{2u \ du}{u(1+u^2)} \\[6pt]
&= 2\int \frac{du}{1+u^2} \\[6pt]
&= 2\arctan u + c \\[6pt]
&= 2\arctan \sqrt{x} + c
\end{align}
$$

A substituição dá a primitiva $2\arctan\sqrt{x}+c.$

- - -

Para cada família na tabela a seguir, a substituição indicada transforma o integrando em uma função racional. A divisão e a decomposição em frações parciais dão então uma primitiva elementar. Aqui $R$ denota uma expressão racional em seus argumentos. Os índices dos radicais são inteiros positivos. Na segunda linha, $\alpha\delta-\beta\gamma\neq0,$ e na linha exponencial, $a\neq0.$


|                                                       |                                                              |
| ----------------------------------------------------- | ------------------------------------------------------------ |
| $$\int R\left(x, \sqrt[n_1]{x}, \ldots, \sqrt[n_r]{x}\right) \ dx$$ | $$x = t^{\mu}, \quad \mu = \mathrm{lcm}(n_1, \ldots, n_r)$$ |
| $$\int R\left(x, \sqrt[n]{\frac{\alpha x + \beta}{\gamma x + \delta}}\right) \ dx$$ | $$\frac{\alpha x + \beta}{\gamma x + \delta} = t^n$$ |
| $$\int R\left(e^{ax}\right) \ dx$$                  | $$t = e^{ax}$$                                               |
| $$\int R(\cos x)\sin x \ dx$$                         | $$t = \cos x$$                                               |
| $$\int R(\sin x)\cos x \ dx$$                         | $$t = \sin x$$                                               |
| $$\int R\left(\sin^2 x, \cos^2 x, \tan x\right) \ dx$$ | $$t = \tan x$$                                              |
| $$\int R(\sin x, \cos x) \ dx$$                       | $$t = \tan\frac{x}{2}$$                                      |


As duas últimas linhas têm intervalos de aplicação diferentes. A substituição de Weierstrass $t=\tan\frac{x}{2}$ racionaliza toda expressão racional em $\sin x$ e $\cos x,$ mas pode produzir denominadores de grau elevado. Quando seno e cosseno aparecem apenas por meio de potências pares ou da tangente, $t=\tan x$ dá uma função racional de grau menor. As identidades necessárias são:

$$\sin^2 x = \frac{t^2}{1+t^2} \qquad \cos^2 x = \frac{1}{1+t^2} \qquad dx = \frac{dt}{1+t^2}$$

Elas reduzem a integral a seguir a uma integral racional:

$$\int \frac{dx}{1+\sin^2 x}$$

$$
\begin{align}
\int \frac{dx}{1+\sin^2 x} &= \int \frac{1}{1 + \frac{t^2}{1+t^2}} \cdot \frac{dt}{1+t^2} \\[6pt]
&= \int \frac{dt}{1+2t^2} \\[6pt]
&= \frac{1}{\sqrt{2}}\arctan\left(\sqrt{2}t\right) + c \\[6pt]
&= \frac{1}{\sqrt{2}}\arctan\left(\sqrt{2}\tan x\right) + c
\end{align}
$$

Em cada intervalo onde $\tan x$ é contínua, a primitiva é:

$$\frac{1}{\sqrt{2}}\arctan(\sqrt{2}\tan x)+c.$$

> A última fórmula é local porque $\tan x$ é indefinida em $x=\frac{\pi}{2}+k\pi,$ onde $k\in\mathbb{Z}.$ O integrando original está definido nesses pontos, então as constantes em intervalos adjacentes devem ser escolhidas de modo que as primitivas locais se juntem através deles. Para um integrando contendo $\sqrt{ax^2+bx+c},$ as substituições de Euler dão formas racionais, enquanto a substituição trigonométrica costuma ser mais simples.

## Integração por partes

A integração por partes costuma ser adequada quando um produto não tem derivada composta evidente. Sua fórmula transfere uma derivada de um fator para o outro:

$$\int f(x)g'(x) \ dx = f(x)g(x) - \int f'(x)g(x) \ dx + c$$

Em notação compacta, com $u=f(x)$ e $dv=g'(x) \ dx:$

$$\int u \ dv = uv - \int v \ du + c$$

A fórmula é um rearranjo da regra do produto. O fator escolhido como $u$ deve se tornar mais simples ao ser derivado, e o fator escolhido como $dv$ deve ter uma primitiva conhecida. A ordem LIATE, discutida na página dedicada, é uma heurística para escolher $u.$ Ela dá prioridade a fatores logarítmicos, trigonométricos inversos, algébricos, trigonométricos e exponenciais, nessa ordem.

- - -

Um integrando com um único fator também é um produto com a constante 1. Para $\arctan x,$ tome $u=\arctan x$ e $dv=dx:$

$$\int \arctan x \ dx$$

$$u = \arctan x \qquad du = \frac{dx}{1+x^2} \qquad dv = dx \qquad v = x$$

$$
\begin{align}
\int \arctan x \ dx &= x\arctan x - \int \frac{x}{1+x^2} \ dx \\[6pt]
&= x\arctan x - \frac{1}{2}\int \frac{2x}{1+x^2} \ dx \\[6pt]
&= x\arctan x - \frac{1}{2}\ln(1+x^2) + c
\end{align}
$$

A primitiva é $x\arctan x-\frac{1}{2}\ln(1+x^2)+c.$

> A escolha $dv=dx$ também se aplica a $\ln x$ e às demais funções trigonométricas inversas. O último logaritmo não tem valor absoluto porque $1+x^2>0$ para todo $x$ real.

- - -

Algumas integrais precisam de substituição seguida de integração por partes. Aqui a substituição remove a raiz quadrada do argumento, e a integração por partes trata o produto resultante:

$$\int \sin\sqrt{x} \ dx$$

$$t = \sqrt{x} \qquad x = t^2 \qquad dx = 2t \ dt$$

$$
\begin{align}
\int \sin\sqrt{x} \ dx &= 2\int t\sin t \ dt \\[6pt]
&= 2\left(-t\cos t + \int \cos t \ dt\right) \\[6pt]
&= 2\left(-t\cos t + \sin t\right) + c \\[12pt]
&= 2\sin\sqrt{x} - 2\sqrt{x}\cos\sqrt{x} + c
\end{align}
$$

Depois de substituir $t$ por $\sqrt{x},$ a primitiva é $2\sin\sqrt{x}-2\sqrt{x}\cos\sqrt{x}+c.$

> Na segunda linha, $u=t$ e $dv=\sin t \ dt,$ então $du=dt$ e $v=-\cos t.$ A integral restante é uma primitiva básica.

- - -

Para um produto de um polinômio com uma exponencial, seno ou cosseno, a integração por partes repetida pode ser registrada em uma tabela. Derive o polinômio até que ele se torne zero, integre o outro fator repetidamente, e combine os produtos com sinais alternados. Para $\int x^3e^x \ dx,$ a tabela é:

| Sinal | Derivada de $x^3$ | Primitiva de $e^x$ |
| ---- | ------------------- | ----------------------- |
| $+$  | $x^3$               | $e^x$                   |
| $-$  | $3x^2$              | $e^x$                   |
| $+$  | $6x$                | $e^x$                   |
| $-$  | 6                   | $e^x$                   |

A próxima derivada é 0, então o processo tabular para após a linha que contém 6. Combinar as quatro linhas dá:

$$\int x^3e^x \ dx=e^x(x^3-3x^2+6x-6)+c$$

A tabela é uma abreviação para quatro aplicações da integração por partes. Para $J_n=\int x^ne^{ax} \ dx,$ onde $n\geq1$ é um inteiro, o mesmo cálculo tem a fórmula de redução:

$$J_n=\frac{x^ne^{ax}}{a}-\frac{n}{a}J_{n-1}+c \qquad a\neq0$$

Cada aplicação diminui o grau do polinômio em uma unidade, então o processo termina em $J_0.$

- - -

A integração por partes repetida retorna à integral original quando as derivadas se repetem. Omitindo temporariamente as constantes arbitrárias, faça $I$ igual à integral:

$$I=\int e^x\cos x \ dx$$

Duas aplicações retornam à integral original:

$$
\begin{align}
I &= e^x\sin x-\int e^x\sin x \ dx \\[6pt]
  &= e^x\sin x+e^x\cos x-I
\end{align}
$$

Reunindo as duas ocorrências de $I$ e restaurando a constante arbitrária, obtemos:

$$I=\frac{e^x(\sin x+\cos x)}{2}+c$$

Esse cálculo cíclico funciona sempre que a derivação repetida retorna aos fatores originais. Depois de reunir as ocorrências da integral em um lado, seu coeficiente total deve ser não nulo. Se elas se cancelarem, o cálculo dá uma identidade em vez de uma primitiva.

## Denominadores quadráticos

Após a divisão de polinômios, uma função racional com denominador quadrático tem numerador de grau no máximo um. Escreva esse numerador como um múltiplo da derivada do denominador mais uma constante. A primeira parte dá um termo logarítmico. Para a parte constante, escreva o denominador como $ax^2+bx+c,$ onde $a\neq0.$ Seu discriminante $\Delta=b^2-4ac$ determina a primitiva. Como multiplicar o numerador e o denominador por $-1$ não altera a fração, podemos supor $a>0.$ Raízes reais distintas dão logaritmos, uma raiz dupla dá uma potência recíproca, e um quadrático sem raízes reais dá um arco-tangente.

Quando $\Delta>0,$ o denominador tem dois fatores lineares distintos, e a decomposição em frações parciais dá dois termos logarítmicos. Para o denominador $x^2-x-6=(x-3)(x+2),$ temos:

$$\int \frac{x+5}{x^2-x-6} \ dx$$

$$\frac{x+5}{(x-3)(x+2)} = \frac{A}{x-3} + \frac{B}{x+2} \qquad A = \frac{8}{5}, \quad B = -\frac{3}{5}$$

$$
\begin{align}
\int \frac{x+5}{x^2-x-6} \ dx &= \frac{8}{5}\int \frac{dx}{x-3} - \frac{3}{5}\int \frac{dx}{x+2} \\[6pt]
&= \frac{8}{5}\ln|x-3| - \frac{3}{5}\ln|x+2| + c
\end{align}
$$

A primitiva é $\frac{8}{5}\ln|x-3|-\frac{3}{5}\ln|x+2|+c.$

- - -

Quando $\Delta=0,$ o denominador tem a forma $a(x-x_0)^2.$ A substituição $u=x-x_0$ separa a fração em um termo $\alpha/u$ e um termo $\beta/u^2.$ Para o denominador $(x+3)^2,$ faça $u=x+3:$

$$\int \frac{2x+5}{x^2+6x+9} \ dx$$

$$u = x+3 \qquad x = u-3 \qquad dx = du$$

$$
\begin{align}
\int \frac{2x+5}{x^2+6x+9} \ dx &= \int \frac{2u-1}{u^2} \ du \\[6pt]
&= 2\int \frac{du}{u} - \int u^{-2} \ du \\[6pt]
&= 2\ln|u| + \frac{1}{u} + c \\[6pt]
&= 2\ln|x+3| + \frac{1}{x+3} + c
\end{align}
$$

Os dois termos dão $2\ln|x+3|+\frac{1}{x+3}+c.$

- - -

Quando $\Delta<0,$ o denominador não tem fatores lineares reais. Completar o quadrado dá um múltiplo positivo de um quadrado mais uma constante positiva, cujo recíproco tem um arco-tangente como primitiva. Para $x^2+4x+13,$ o quadrado completado é $(x+2)^2+9:$

$$\int \frac{dx}{x^2+4x+13}$$

$$
\begin{align}
\int \frac{dx}{x^2+4x+13} &= \int \frac{dx}{(x+2)^2 + 9} \\[6pt]
&= \frac{1}{9}\int \frac{dx}{\left(\frac{x+2}{3}\right)^2 + 1} \\[6pt]
&= \frac{1}{9} \cdot 3\int \frac{du}{u^2+1} \qquad u = \frac{x+2}{3} \\[6pt]
&= \frac{1}{3}\arctan\frac{x+2}{3} + c
\end{align}
$$

A primitiva é $\frac{1}{3}\arctan\frac{x+2}{3}+c.$

- - -

Para um numerador de primeiro grau, decomponha-o em um múltiplo da derivada do denominador e uma constante. Para o denominador $x^2+2x+5,$ escreva $x=\frac{1}{2}(2x+2)-1:$

$$\int \frac{x}{x^2+2x+5} \ dx$$

$$(x^2+2x+5)' = 2x+2 \qquad x = \frac{1}{2}(2x+2) - 1$$

$$
\begin{align}
\int \frac{x}{x^2+2x+5} \ dx &= \frac{1}{2}\int \frac{2x+2}{x^2+2x+5} \ dx - \int \frac{dx}{(x+1)^2+4} \\[6pt]
&= \frac{1}{2}\ln(x^2+2x+5) - \frac{1}{2}\arctan\frac{x+1}{2} + c
\end{align}
$$

A primitiva é $\frac{1}{2}\ln(x^2+2x+5)-\frac{1}{2}\arctan\frac{x+1}{2}+c.$

> O logaritmo não tem valor absoluto porque um quadrático com $\Delta<0$ e coeficiente líder positivo é positivo para todo $x$ real. A mesma decomposição se aplica a qualquer numerador de primeiro grau. Igualar o termo líder determina o coeficiente do logaritmo, e o numerador restante é constante.

- - -

Depois de completar o quadrado, um quadrático sob uma raiz quadrada se reduz a uma das seguintes formas:

$$
\begin{align}
\int \frac{dx}{\sqrt{a^2-x^2}} &= \arcsin\frac{x}{a} + c \qquad a>0 \\[6pt]
\int \frac{dx}{\sqrt{x^2+k}} &= \ln\left|x + \sqrt{x^2+k}\right| + c \qquad k\neq 0
\end{align}
$$

As fórmulas valem em cada intervalo onde seus integrandos estão definidos.

Para $5-4x-x^2=9-(x+2)^2,$ a primeira fórmula se aplica:

$$\int \frac{dx}{\sqrt{5-4x-x^2}}$$

$$
\begin{align}
\int \frac{dx}{\sqrt{5-4x-x^2}} &= \int \frac{dx}{\sqrt{9-(x+2)^2}} \\[6pt]
&= \arcsin\frac{x+2}{3} + c
\end{align}
$$

A primitiva é $\arcsin\frac{x+2}{3}+c.$

> Um numerador de primeiro grau sobre tal radical tem a mesma decomposição. Um múltiplo da derivada do radicando $g(x)$ dá um termo $\int [g(x)]^{-1/2}g'(x) \ dx,$ enquanto o numerador restante é constante. Se essa decomposição for insuficiente, a substituição trigonométrica é um método sistemático.

## Reduções algébricas e trigonométricas

Os exemplos restantes exigem uma reescrita algébrica ou trigonométrica antes que uma primitiva padrão apareça.

Se o numerador de um integrando racional tem grau pelo menos igual ao do denominador, a divisão de polinômios dá um polinômio e uma fração própria. Aqui, somar e subtrair 1 realiza a divisão diretamente:

$$\int \frac{x^2}{x^2+1} \ dx$$

$$
\begin{align}
\int \frac{x^2}{x^2+1} \ dx &= \int \frac{x^2 + 1 - 1}{x^2+1} \ dx \\[6pt]
&= \int \left(1 - \frac{1}{x^2+1}\right) \ dx \\[6pt]
&= x - \arctan x + c
\end{align}
$$

A decomposição dá a primitiva $x-\arctan x+c.$

- - -

Multiplicar o numerador e o denominador por um conjugado produz uma expressão que a identidade pitagórica pode simplificar. Para o denominador $1+\sin x,$ use o conjugado $1-\sin x:$

$$\int \frac{dx}{1+\sin x}$$

$$
\begin{align}
\int \frac{dx}{1+\sin x} &= \int \frac{1-\sin x}{(1+\sin x)(1-\sin x)} \ dx \\[6pt]
&= \int \frac{1-\sin x}{1-\sin^2 x} \ dx \\[6pt]
&= \int \frac{1-\sin x}{\cos^2 x} \ dx \\[6pt]
&= \int \frac{dx}{\cos^2 x} - \int \frac{\sin x}{\cos^2 x} \ dx \\[6pt]
&= \tan x - \frac{1}{\cos x} + c \\[6pt]
&= -\frac{\cos x}{1+\sin x} + c
\end{align}
$$

A primitiva é $-\frac{\cos x}{1+\sin x}+c$ em cada intervalo onde o integrando está definido. A reescrita intermediária supõe $\cos x\neq 0,$ mas a expressão final se estende pelos pontos onde $\sin x=1.$

> A primeira integral na quarta linha é $\tan x.$ A segunda usa a regra da potência composta com $f(x)=\cos x$ e $n=-2,$ pois $\int (\cos x)^{-2}\sin x \ dx=-\int (\cos x)^{-2}(\cos x)' \ dx=(\cos x)^{-1}.$ Para $\sec x,$ multiplique o numerador e o denominador por $\sec x+\tan x$ para obter $\int \sec x \ dx=\ln|\sec x+\tan x|+c.$

- - -

Um conjugado também remove uma soma ou diferença de radicais de um denominador. O produto do denominador a seguir e seu conjugado é igual a $1:$

$$\left(\sqrt{x+1}+\sqrt{x}\right)\left(\sqrt{x+1}-\sqrt{x}\right)=1$$

Portanto, a multiplicação pelo conjugado remove o denominador:

$$
\begin{align}
\int\frac{dx}{\sqrt{x+1}+\sqrt{x}} &= \int\left(\sqrt{x+1}-\sqrt{x}\right) \ dx \\[6pt]
&= \frac{2}{3}(x+1)^{3/2}-\frac{2}{3}x^{3/2}+c
\end{align}
$$

A fórmula vale para $x\geq0,$ que é o domínio real do integrando.

- - -

Para uma potência ímpar de seno ou cosseno, separe um fator e reescreva a potência par restante com $\sin^2 x+\cos^2 x=1.$ Para $\sin^3 x,$ isso dá:

$$\int \sin^3 x \ dx$$

$$
\begin{align}
\int \sin^3 x \ dx &= \int (1-\cos^2 x)\sin x \ dx \\[6pt]
&= \int \sin x \ dx - \int \cos^2 x \sin x \ dx \\[6pt]
&= -\cos x + \frac{\cos^3 x}{3} + c
\end{align}
$$

A primitiva é $-\cos x+\frac{\cos^3 x}{3}+c.$

As identidades de produto para soma convertem produtos de senos e cossenos com ângulos diferentes em somas. Aplicando $\sin(\alpha)\cos(\beta)=\frac{1}{2}[\sin(\alpha+\beta)+\sin(\alpha-\beta)]$ a $\sin 3x\cos x$ obtemos:

$$\int \sin 3x \cos x \ dx$$

$$
\begin{align}
\int \sin 3x \cos x \ dx &= \frac{1}{2}\int \left(\sin 4x + \sin 2x\right) \ dx \\[6pt]
&= -\frac{\cos 4x}{8} - \frac{\cos 2x}{4} + c
\end{align}
$$

As duas integrais de seno resultantes dão $-\frac{\cos 4x}{8}-\frac{\cos 2x}{4}+c.$

- - -

Para potências pares de um único seno ou cosseno, a identidade pitagórica não diminui o expoente. A fórmula de redução de potência $\cos^2 x=\frac{1+\cos 2x}{2}$ dá:

$$
\begin{align}
\int \cos^2 x \ dx &= \frac{1}{2}\int (1 + \cos 2x) \ dx \\[6pt]
&= \frac{x}{2} + \frac{\sin 2x}{4} + c
\end{align}
$$

Assim, $\int \cos^2 x \ dx=\frac{x}{2}+\frac{\sin 2x}{4}+c.$

A identidade de redução de potência acima trata o quadrado diretamente. Para um expoente inteiro arbitrário $n\geq2,$ a integração por partes dá as fórmulas de redução:

$$
\begin{align}
\int\sin^n x \ dx &= -\frac{\sin^{n-1}x\cos x}{n}+\frac{n-1}{n}\int\sin^{n-2}x \ dx+c \\[6pt]
\int\cos^n x \ dx &= \frac{\sin x\cos^{n-1}x}{n}+\frac{n-1}{n}\int\cos^{n-2}x \ dx+c
\end{align}
$$

Cada recorrência diminui o expoente em duas unidades. Ela termina com a integral de 1 quando $n$ é par e com a integral de $\sin x$ ou $\cos x$ quando $n$ é ímpar.

- - -

Para produtos $\tan^m x\sec^n x,$ onde $m$ e $n$ são inteiros não negativos, a paridade dos expoentes determina a substituição. Se $n$ é par e positivo, reserve um fator $\sec^2 x \ dx,$ reescreva as potências restantes da secante por meio de $\sec^2x=1+\tan^2x,$ e faça $u=\tan x.$ Se $m$ é ímpar e $n$ é positivo, reserve $\sec x\tan x \ dx,$ reescreva as potências restantes da tangente por meio de $\tan^2x=\sec^2x-1,$ e faça $u=\sec x.$ Por exemplo:

$$
\begin{align}
\int\tan^3x\sec x \ dx &= \int\tan^2x(\tan x\sec x) \ dx \\[6pt]
&= \int(u^2-1) \ du \qquad u=\sec x \\[6pt]
&= \frac{\sec^3x}{3}-\sec x+c
\end{align}
$$

As regras correspondentes para potências de cotangente e cossecante decorrem de $\csc^2x=1+\cot^2x,$ $(\cot x)'=-\csc^2x,$ e $(\csc x)'=-\csc x\cot x.$

- - -

Como $(e^xf(x))'=e^x[f(x)+f'(x)],$ a regra do produto dá:

$$\int e^x[f(x) + f'(x)] \ dx = e^x f(x) + c$$

Com $f(x)=\ln x,$ a identidade se torna:

$$\int e^x\left(\ln x + \frac{1}{x}\right) \ dx$$

$$
\begin{align}
\int e^x\left(\ln x + \frac{1}{x}\right) \ dx &= \int \left[e^x\ln x + e^x(\ln x)'\right] \ dx \\[6pt]
&= \int \left(e^x\ln x\right)' \ dx \\[6pt]
&= e^x\ln x + c
\end{align}
$$

A primitiva é $e^x\ln x+c.$

Quando o integrando é $e^{ax}P(x),$ com $a\neq0$ e $P$ um polinômio não nulo, sua primitiva tem a forma $e^{ax}Q(x),$ onde $Q$ tem o mesmo grau que $P.$ A derivada dessa expressão é:

$$\left(e^{ax}Q(x)\right)'=e^{ax}\left[Q'(x)+aQ(x)\right]$$

Os coeficientes de $Q$ são, portanto, determinados pela equação polinomial $Q'+aQ=P.$ Considere a integral:

$$\int e^x(x^2+1) \ dx$$

Faça $Q(x)=Ax^2+Bx+C.$ Sua derivada dá:

$$Q+Q'=Ax^2+(B+2A)x+(C+B)$$

A comparação com $x^2+1$ dá $A=1,$ $B=-2$ e $C=3.$ A primitiva é:

$$\int e^x(x^2+1) \ dx=e^x(x^2-2x+3)+c$$

Esse método dos coeficientes dá o mesmo resultado que a integração por partes repetida, sem escrever as integrais intermediárias.

A regra do quociente dá a identidade análoga:

$$\int \frac{f'(x)g(x)-f(x)g'(x)}{[g(x)]^2} \ dx=\frac{f(x)}{g(x)}+c$$

- - -

Para um integrando contendo um valor absoluto, seus zeros dividem o intervalo em partes nas quais o sinal é fixo. A definição por partes permite então remover o valor absoluto separadamente em cada parte. Por exemplo, $|x-1|=1-x$ quando $x\leq1$ e $|x-1|=x-1$ quando $x\geq1,$ então:

$$
\begin{align}
\int_{-1}^{2}|x-1| \ dx &= \int_{-1}^{1}(1-x) \ dx+\int_{1}^{2}(x-1) \ dx \\[6pt]
&= 2+\frac{1}{2} \\[6pt]
&= \frac{5}{2}
\end{align}
$$

Os pontos de divisão são os zeros das expressões dentro dos valores absolutos; com vários fatores, todos esses zeros devem ser ordenados antes que a integral seja dividida.

- - -

Para integrais definidas, a simetria pode determinar o valor sem uma primitiva. Uma função ímpar tem integral zero em um intervalo simétrico em relação à origem. Por exemplo:

$$\int_{-1}^{1} \frac{x^3\cos x}{1+x^2} \ dx = 0$$

O numerador é ímpar e o denominador é par, então o integrando é ímpar. Para um integrando par, a integral em $[-1,1]$ é o dobro da integral em $[0,1].$

- - -

Para uma função integrável $f$ em $[a,b],$ a substituição $x=a+b-t$ inverte os extremos e dá, após renomear a variável de integração:

$$
\begin{align}
\int_a^b f(x) \ dx &= \int_a^b f(a+b-x) \ dx \\[6pt]
&= \frac{1}{2}\int_a^b\left[f(x)+f(a+b-x)\right] \ dx
\end{align}
$$

A média na segunda linha é útil quando os dois termos se simplificam depois de somados. Por exemplo, defina a integral:

$$I=\int_0^1\frac{x}{x^2+(1-x)^2} \ dx$$

A reflexão em torno de $x=1/2$ substitui o numerador $x$ por $1-x$ e deixa o denominador inalterado. Somar as duas formas dá:

$$
\begin{align}
2I &= \int_0^1\frac{dx}{x^2+(1-x)^2} \\[6pt]
   &= \left[\arctan(2x-1)\right]_0^1 \\[6pt]
   &= \frac{\pi}{2}
\end{align}
$$

Portanto, $I=\pi/4.$

- - -

Para uma integral imprópria em $(0,+\infty),$ a substituição recíproca $x=1/t$ tem $dx=-dt/t^2$ e inverte os extremos. Restaurando sua ordem, obtemos, sempre que as integrais convergem:

$$\int_0^{+\infty}f(x) \ dx=\int_0^{+\infty}\frac{f(1/x)}{x^2} \ dx$$

A identidade é útil quando $f(1/x)/x^2$ é igual a $f(x)$ ou $-f(x),$ ou quando a soma das duas expressões é mais simples. Considere a integral absolutamente convergente:

$$I=\int_0^{+\infty}\frac{\ln x}{1+x^2} \ dx$$

A substituição recíproca dá:

$$
\begin{align}
I &= \int_0^{+\infty}\frac{\ln(1/x)}{1+1/x^2}\frac{dx}{x^2} \\[6pt]
  &= -\int_0^{+\infty}\frac{\ln x}{1+x^2} \ dx \\[12pt]
  &= -I
\end{align}
$$

A integral é absolutamente convergente, então $I=-I$ implica $I=0.$

- - -

A simetria também pode comparar um par de integrais definidas. Se as integrais são iguais e sua soma é elementar, cada uma é metade da soma. A substituição $x=t+\frac{\pi}{2}$ e a periodicidade dão:

$$\int_{0}^{2\pi} \sin^2 x \ dx = \int_{0}^{2\pi} \cos^2 x \ dx$$

Sua soma é determinada pela identidade pitagórica:

$$\int_{0}^{2\pi} \left(\sin^2 x + \cos^2 x\right) \ dx = \int_{0}^{2\pi} dx = 2\pi$$

As duas integrais iguais têm soma $2\pi,$ então cada uma é igual a $\pi.$ Em um intervalo onde as duas integrais não são iguais, a fórmula de redução de potência dá seus valores separadamente.

## Escolhendo um método de integração

Para um integrando desconhecido, percorra estas verificações em ordem. Se o integrando já corresponde a um dos casos posteriores, comece por esse caso.

+ Simplifique o integrando. Expanda produtos e quadrados quando isso revelar termos padrão, divida polinômios, separe frações, aplique identidades trigonométricas, escreva radicais como potências, e use um conjugado quando ele remover um radical ou simplificar um denominador. Para um valor absoluto, divida o intervalo em cada ponto onde seu argumento muda de sinal.
+ Verifique a tabela. Se o integrando é uma entrada da tabela, possivelmente com um argumento linear $\alpha x+\beta$ e $\alpha\neq0,$ escreva a resposta diretamente e divida por $\alpha.$
+ Procure uma função interna junto com sua derivada. As formas compostas incluem uma potência de $f$ vezes $f',$ um quociente $f'/f,$ e os análogos exponenciais e trigonométricos. A linearidade fornece um fator constante que falta.
+ Tente uma substituição. Escolhas comuns são o argumento de uma composição, a expressão sob um radical e o denominador de uma fração. A integral resultante deve estar inteiramente na nova variável e ser mais simples que a original.
+ Para um integrando racional, divida se o numerador tem grau pelo menos igual ao do denominador. Com um denominador quadrático, calcule $\Delta$ e siga o caso correspondente; com um denominador de grau maior, fatore-o e aplique a decomposição em frações parciais.
+ Para potências de seno e cosseno, use a paridade primeiro e uma fórmula de redução quando o expoente permanecer alto. Para produtos de tangente e secante, reserve $\sec^2x \ dx$ quando o expoente da secante é par ou $\sec x\tan x \ dx$ quando o expoente da tangente é ímpar e um fator secante está presente.
+ Para um produto de fatores de famílias diferentes, aplique a integração por partes com $u$ escolhido pela heurística LIATE. Use a forma tabular quando um polinômio é derivado repetidamente. Se a integral original retornar, reúna suas ocorrências e resolva a equação linear resultante.
+ Para um único fator como $\ln x$ ou uma função trigonométrica inversa, use integração por partes com $dv=dx.$
+ Para um integrando $e^{ax}P(x)$ com $a\neq0$ e $P$ um polinômio não nulo, procure uma primitiva $e^{ax}Q(x)$ do mesmo grau polinomial e determine os coeficientes a partir de $Q'+aQ=P.$
+ Para radicais da forma $\sqrt{a^2-x^2},$ $\sqrt{a^2+x^2}$ ou $\sqrt{x^2-a^2},$ use substituição trigonométrica. Para as outras famílias na tabela de substituições racionalizantes, use a substituição correspondente e integre a função racional resultante.
+ Para uma integral definida, teste paridade, reflexão em torno do ponto médio e periodicidade antes de encontrar uma primitiva. Em $(0,+\infty),$ teste também a substituição recíproca $x=1/t.$
+ Derive o resultado. Essa verificação detecta erros de sinal, coeficientes incorretos e regras mal aplicadas.

## Primitivas não elementares

Uma função elementar não precisa ter uma primitiva elementar. Nesse caso, nenhuma expressão finita formada por funções algébricas, exponenciais, logaritmos, funções trigonométricas, funções trigonométricas inversas e suas composições tem a derivada necessária. Três exemplos padrão são:

$$\int e^{-x^2} \ dx \qquad \int \frac{\sin x}{x} \ dx \qquad \int \frac{dx}{\ln x}$$

Cada integrando é contínuo em um intervalo adequado, então o Teorema Fundamental do Cálculo define uma primitiva como função integral. O obstáculo diz respeito a uma forma fechada elementar. O teorema de Liouville sobre integração em termos finitos caracteriza a forma possível de tal primitiva.

> O teorema de Chebyshev dá um critério completo para uma família. O diferencial binomial $\int x^q(a+bx^r)^s \ dx,$ onde $q,$ $r$ e $s$ são racionais e $a,b,r\neq 0,$ tem primitiva elementar se e somente se pelo menos um dos números $s,$ $\frac{q+1}{r}$ e $s+\frac{q+1}{r}$ for inteiro. Quando um desses números é inteiro, uma substituição reduz a integral a uma função racional. Caso contrário, a primitiva não é elementar.

- - -

Mesmo sem uma primitiva elementar, uma integral definida pode existir e ter um valor calculável. A integração numérica dá uma aproximação, uma série de potências pode ser integrada termo a termo, e um parâmetro auxiliar às vezes dá um valor exato.

Para a integral do seno, multiplique o integrando por $e^{-bx}$ e defina a família:

$$I(b) = \int_{0}^{+\infty} \frac{\sin x}{x}e^{-bx} \ dx \qquad b > 0$$

A derivada parcial em $b$ remove o fator $1/x,$ e a integral restante é elementar:

$$
\begin{align}
I'(b) &= \int_{0}^{+\infty} \frac{\partial}{\partial b}\left(\frac{\sin x}{x}e^{-bx}\right) \ dx \\[6pt]
&= -\int_{0}^{+\infty} e^{-bx}\sin x \ dx \\[6pt]
&= -\frac{1}{b^2+1}
\end{align}
$$

A integração em $b$ dá $I(b)=-\arctan b+k.$ Como $|\sin x|\leq x$ em $(0,+\infty),$ vale a estimativa $|I(b)|\leq\int_{0}^{+\infty}e^{-bx} \ dx=1/b.$ Logo $I(b)\to 0$ quando $b\to+\infty,$ e $k=\frac{\pi}{2}.$ O limite quando $b\to 0^+$ dá então:

$$\int_{0}^{+\infty} \frac{\sin x}{x} \ dx = \lim_{b \to 0^+} \left(\frac{\pi}{2} - \arctan b\right) = \frac{\pi}{2}$$

Ambas as operações exigem justificativa. Em cada semirreta $b\geq b_0>0,$ a derivada em $b$ é dominada pela função integrável $e^{-b_0x}.$ Para o limite $b\to 0^+,$ a convergência dominada se aplica em cada intervalo finito. Na cauda restante, a estimativa de Dirichlet é uniforme para $b\geq 0,$ o que dá continuidade em $b=0.$ A integral em $b=0$ é apenas condicionalmente convergente.

O fator $e^{-bx}$ funciona porque a derivação em $b$ remove $1/x,$ enquanto o decaimento exponencial controla a integral imprópria para $b>0.$ Um método de parâmetro exige uma família cuja derivada seja mais simples que o integrando original, então ele é menos sistemático que as estratégias anteriores.
