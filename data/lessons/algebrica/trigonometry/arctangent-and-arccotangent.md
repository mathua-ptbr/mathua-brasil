# Arco-tangente e arco-cotangente

![Gráficos das funções trigonométricas inversas](svg/inverse-trig-graphs.svg)

## Definição de arco-tangente

No círculo trigonométrico, a tangente de um ângulo \( \theta \) pode ser visualizada como o comprimento do segmento tangente à circunferência no ponto em que o lado terminal a encontra, medido ao longo da reta tangente vertical em \( (1, 0) \). O arco-tangente realiza o processo inverso: dado um número real \( x \), ele retorna o único ângulo \( \theta \) no intervalo \( \left(-\pi/2, \pi/2\right) \) cuja tangente é igual a \( x \). Essa relação geométrica ilustra como a tangente e o arco-tangente estão interligados como uma função e sua inversa, cada um invertendo o papel de ângulo e razão.

Relacionando o arco-tangente ao conceito de função, podemos expressar formalmente a relação entre tangente e arco-tangente da seguinte forma:

\[\arctan(x) = \theta \quad \iff \quad \tan(\theta) = x\]
\[ \theta \in \left(-\frac{\pi}{2}, \frac{\pi}{2}\right)\]

O arco-tangente estabelece uma correspondência entre um número real \( x \) e o único ângulo \( \theta \) no intervalo \( \left(-\pi/2, \pi/2\right) \) cuja tangente é igual a \( x \). A restrição a esse intervalo é necessária porque a função tangente é periódica e, portanto, não é injetora em todo o seu domínio. Ao confiná-la a \( \left(-\pi/2, \pi/2\right) \), obtém-se uma bijeção estritamente crescente, que admite uma inversa bem definida. Essa relação recíproca é resumida pela identidade:

\[
\tan(\arctan(x)) = x \quad \forall \\, x \in \mathbb{R}
\]

+ Quando o valor da tangente \( x \) é positivo, o ângulo correspondente \( \theta \) está no primeiro quadrante.

+ Quando \( x \) é negativo, o ângulo está no quarto quadrante; e quando \( x = 0 \), o ângulo é zero.

À medida que \( x \) cresce sem limite, o ângulo correspondente \( \theta \) se aproxima dos valores assintóticos:

\[\lim_{x \to +\infty} \arctan(x) = \frac{\pi}{2}\]
\[ \lim_{x \to -\infty} \arctan(x) = -\frac{\pi}{2}\]

Esses valores nunca são atingidos, pois nenhum valor finito de \( x \) tem tangente igual a \( \pm \pi/2 \). Eles correspondem às direções nas quais o lado terminal do ângulo se torna paralelo ao eixo y.

## Valores de referência do arco-tangente

A seguir estão alguns valores conhecidos de \( \arctan(x) \) para entradas selecionadas, úteis em diversas aplicações da trigonometria:

\[
\begin{align}
x &\to -\infty  &\quad& \arctan(x) \to -\pi/2 \\\\[6pt]
x &= -\sqrt{3} &\quad& \arctan(-\sqrt{3}) = -\pi/3 \\\\[6pt]
x &= -1 &\quad& \arctan(-1) = -\pi/4 \\\\[6pt]
x &= -1/\sqrt{3} &\quad& \arctan(-1/\sqrt{3}) = -\pi/6 \\\\[6pt]
x &= 0 &\quad& \arctan(0) = 0 \\\\[6pt]
x &= 1/\sqrt{3} &\quad& \arctan(1/\sqrt{3}) = \pi/6 \\\\[6pt]
x &= 1 &\quad& \arctan(1) = \pi/4 \\\\[6pt]
x &= \sqrt{3} &\quad& \arctan(\sqrt{3}) = \pi/3 \\\\[6pt]
x &\to +\infty &\quad& \arctan(x) \to \pi/2
\end{align}
\]

## Função arco-tangente

A função arco-tangente \( f(x) = \arctan(x) \) associa a cada número real \( x \in \mathbb{R} \) o único ângulo \( \theta \in \left(-\pi/2, \pi/2\right) \) cuja tangente é igual a \( x \). Seu gráfico é uma curva contínua e estritamente crescente que admite duas assíntotas horizontais, a saber, \( y = -\pi/2 \) e \( y = \pi/2 \). A função é a inversa da tangente restrita ao seu domínio principal \( \left(-\pi/2, \pi/2\right) \), no qual a tangente é estritamente crescente e bijetora.

+ Domínio: \( x \in \mathbb{R} \)
+ Imagem: \( y \in \left(-\frac{\pi}{2},\\, \frac{\pi}{2}\right) \)
+ O arco-tangente é uma função ímpar, ou seja:
  \[
  \arctan(-x) = -\arctan(x) \quad \forall \\, x \in \mathbb{R}
  \] Isso decorre diretamente do fato de que a tangente também é uma função ímpar, e reflete a simetria do gráfico de \( \arctan \) em relação à origem.

> Uma função bijetora é ao mesmo tempo injetora e sobrejetora, isto é, se para todo \( y \in B \) existe um único \( x \in A \) tal que \( f(x) = y \).

## Expressão analítica do arco-tangente

O arco-tangente também pode ser escrito usando as funções seno e cosseno, o que evidencia sua base geométrica no círculo trigonométrico e sua conexão com as demais funções trigonométricas inversas. Partindo da identidade:
\[
\tan(\theta) = \frac{\sin(\theta)}{\cos(\theta)}
\]
pode-se considerar um triângulo retângulo no qual o ângulo \( \theta \) satisfaz \( \tan(\theta) = x \), isto é, a razão entre o cateto oposto e o cateto adjacente é igual a \( x \). Tomando o cateto adjacente igual a 1 e o cateto oposto igual a \( x \), a hipotenusa é \( \sqrt{1 + x^2} \) pelo teorema de Pitágoras, de modo que:

\[\sin(\theta) = \frac{x}{\sqrt{1 + x^2}}\]
\[ \cos(\theta) = \frac{1}{\sqrt{1 + x^2}}\]

Invertendo essas relações, obtêm-se duas expressões equivalentes para o arco-tangente:
\[
\arctan(x) = \arcsin\\!\left(\frac{x}{\sqrt{1 + x^2}}\right)
\]
\[
\arctan(x) = \arccos\\!\left(\frac{1}{\sqrt{1 + x^2}}\right)
\]

> Essa equivalência costuma ser útil no cálculo e em deduções analíticas, pois permite reescrever expressões que envolvem o arco-tangente em termos do arco-seno ou do arco-cosseno, dependendo de qual forma simplifica o cálculo.

## Fórmula de adição para o arco-tangente

O arco-tangente satisfaz uma identidade notável que expressa o arco-tangente de uma soma em termos dos arco-tangentes individuais. Para quaisquer dois números reais \( x \) e \( y \) que satisfazem \( xy < 1 \), vale a seguinte identidade:

\[
\arctan(x) + \arctan(y) = \arctan\\!\left(\frac{x + y}{1 - xy}\right)
\]

Essa fórmula decorre diretamente da fórmula de adição para a função tangente. Se \( \alpha = \arctan(x) \) e \( \beta = \arctan(y) \), então \( \tan(\alpha) = x \) e \( \tan(\beta) = y \), e a fórmula de adição da tangente fornece:

\[
\tan(\alpha + \beta) = \frac{\tan(\alpha) + \tan(\beta)}{1 - \tan(\alpha)\tan(\beta)} = \frac{x + y}{1 - xy}
\]

Aplicando o arco-tangente a ambos os lados, obtém-se a identidade. A condição \( xy < 1 \) garante que \( \alpha + \beta \in \left(-\pi/2, \pi/2\right) \), que é o intervalo principal do arco-tangente; quando \( xy > 1 \), deve-se adicionar um termo de correção de \( \pm\pi \) dependendo do sinal de \( x \).


Um caso especial particularmente útil surge ao tomar \( y = 1/x \) com \( x > 0 \), de modo que \( xy = 1 \). Nessa situação, a fórmula geral não se aplica diretamente, mas pode-se verificar o resultado observando que \( \arctan(x) \) e \( \arctan\\!\left(1/x\right) \) são ângulos complementares. A identidade assume a forma:

\[
\arctan(x) + \arctan\\!\left(\frac{1}{x}\right) = \frac{\pi}{2} \qquad (x > 0)
\]

Isso decorre do fato de que, para \( x > 0 \), tem-se \( \operatorname{arccot}(x) = \arctan\\!\left(1/x\right) \), e a relação de complementaridade \( \arctan(x) + \operatorname{arccot}(x) = \pi/2 \) vale para todo \( x \) positivo.

## Definição de arco-cotangente

No círculo trigonométrico, a cotangente de um ângulo \( \theta \) pode ser visualizada como o comprimento do segmento tangente à circunferência no ponto em que o lado terminal a encontra, medido ao longo da reta tangente horizontal em \( (0, 1) \). O arco-cotangente realiza o processo inverso: dado um número real \( x \), ele retorna o único ângulo \( \theta \) no intervalo \( (0, \pi) \) cuja cotangente é igual a \( x \). Essa relação geométrica ilustra como a cotangente e o arco-cotangente estão interligados como uma função e sua inversa, cada um invertendo o papel de ângulo e razão.

Relacionando o arco-cotangente ao conceito de função, podemos expressar formalmente a relação entre cotangente e arco-cotangente da seguinte forma:

\[\operatorname{arccot}(x) = \theta \quad \iff \quad \cot(\theta) = x\]
\[ \quad \theta \in (0, \pi)\]

O arco-cotangente estabelece uma correspondência entre um número real \( x \) e o único ângulo \( \theta \) no intervalo \( (0, \pi) \) cuja cotangente é igual a \( x \). A restrição a esse intervalo é necessária porque a função cotangente é periódica e, portanto, não é injetora em todo o seu domínio; ao confiná-la a \( (0, \pi) \), obtém-se uma bijeção estritamente decrescente, que admite uma inversa bem definida. Essa relação recíproca é resumida pela identidade:
\[
\cot(\operatorname{arccot}(x)) = x \quad \text{para todo } x \in \mathbb{R}
\]

+ Quando o valor da cotangente \( x \) é positivo, o ângulo correspondente \( \theta \) está no primeiro quadrante.
+ quando \( x \) é negativo, o ângulo está no segundo quadrante; e quando \( x = 0 \), o ângulo é igual a \( \frac{\pi}{2} \).

À medida que \( x \) cresce sem limite, o ângulo correspondente \( \theta \) se aproxima dos valores assintóticos:

  \[  \lim_{x \to +\infty} \operatorname{arccot}(x) = 0\]
\[ \qquad \lim_{x \to -\infty} \operatorname{arccot}(x) = \pi\]

  Esses valores nunca são atingidos, pois nenhum valor finito de \( x \) tem cotangente igual a 0 ou \( \pi \); eles correspondem às direções nas quais o lado terminal do ângulo se torna paralelo ao eixo x.

## Valores de referência do arco-cotangente

A seguir estão alguns valores conhecidos de \( \operatorname{arccot}(x) \) para entradas selecionadas, úteis em diversas aplicações da trigonometria:
\[
\begin{align}
x &\to -\infty  &\quad& \operatorname{arccot}(x) \to \pi \\\\[6pt]
x &= -\sqrt{3} &\quad& \operatorname{arccot}(-\sqrt{3}) = 2\pi/3 \\\\[6pt]
x &= -1 &\quad& \operatorname{arccot}(-1) = 3\pi/4 \\\\[6pt]
x &= -1/\sqrt{3} &\quad& \operatorname{arccot}(-1/\sqrt{3}) = 5\pi/6 \\\\[6pt]
x &= 0 &\quad& \operatorname{arccot}(0) = \pi/2 \\\\[6pt]
x &= 1/\sqrt{3} &\quad& \operatorname{arccot}(1/\sqrt{3}) = \pi/3 \\\\[6pt]
x &= 1 &\quad& \operatorname{arccot}(1) = \pi/4 \\\\[6pt]
x &= \sqrt{3} &\quad& \operatorname{arccot}(\sqrt{3}) = \pi/6 \\\\[6pt]
x &\to +\infty &\quad& \operatorname{arccot}(x) \to 0
\end{align}
\]

## Função arco-cotangente

A função arco-cotangente \( f(x) = \operatorname{arccot}(x) \) associa a cada número real \( x \in \mathbb{R} \) o único ângulo \( \theta \in (0, \pi) \) cuja cotangente é igual a \( x \). Seu gráfico é uma curva contínua e estritamente decrescente que admite duas assíntotas horizontais, a saber, \( y = 0 \) e \( y = \pi \). A função é a inversa da cotangente restrita ao seu domínio principal \( (0, \pi) \), no qual a cotangente é estritamente decrescente e bijetora.

+ Domínio: \( x \in \mathbb{R} \)
+ Imagem: \( y \in (0, \pi) \)

+ O arco-cotangente satisfaz a identidade:
  \[
  \operatorname{arccot}(-x) = \pi - \operatorname{arccot}(x) \quad \forall x \in \mathbb{R}
 \]
 Isso decorre do fato de que a cotangente é uma função ímpar, e reflete a simetria do gráfico de \( \operatorname{arccot} \) em relação ao ponto \( \left(0,\\, \pi/2\right) \).

## Expressão analítica do arco-cotangente

O arco-cotangente também pode ser expresso em relação às funções arco-tangente, seno e cosseno, evidenciando sua natureza complementar dentro da família das funções trigonométricas inversas. Partindo da identidade:

\[
\cot(\theta) = \frac{\cos(\theta)}{\sin(\theta)}
\]

pode-se considerar um triângulo retângulo no qual \( \cot(\theta) = x \), isto é, a razão entre o cateto adjacente e o cateto oposto é igual a \( x \). Tomando o cateto oposto igual a 1 e o cateto adjacente igual a \( x, \) a hipotenusa é \( \sqrt{1 + x^2} \) pelo teorema de Pitágoras, de modo que:

\[\sin(\theta) = \frac{1}{\sqrt{1 + x^2}}\]
\[ \cos(\theta) = \frac{x}{\sqrt{1 + x^2}}\]

Invertendo essas relações, obtêm-se duas expressões equivalentes para o arco-cotangente:
\[
\begin{align}
\operatorname{arccot}(x) &= \arcsin\\!\left(\frac{1}{\sqrt{1 + x^2}}\right) \\\\[6pt]
\operatorname{arccot}(x) &= \arccos\\!\left(\frac{x}{\sqrt{1 + x^2}}\right)
\end{align}
\]

Duas outras identidades conectam o arco-cotangente diretamente ao arco-tangente. Para valores positivos de \( x \), tem-se:

\[
\operatorname{arccot}(x) = \arctan\\!\left(\frac{1}{x}\right)
\]

pois a cotangente e a tangente de um mesmo ângulo são inversas uma da outra. Uma identidade mais geral, válida para todo \( x \in \mathbb{R} \), é:
\[
\operatorname{arccot}(x) = \frac{\pi}{2} - \arctan(x)
\]

que decorre da relação de complementaridade entre tangente e cotangente: para qualquer ângulo \( \theta \), tem-se \( \cot(\theta) = \tan\\!\left(\frac{\pi}{2} - \theta\right) \), de modo que inverter ambos os lados fornece a identidade diretamente.
