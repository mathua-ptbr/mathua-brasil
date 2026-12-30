> Conteúdo adaptado de [Algebrica](https://algebrica.org/trigonometric-substitution-for-integrals/), CC BY-NC 4.0

## Como funciona a substituição trigonométrica

A substituição trigonométrica é um método para calcular [integrais](<../indefinite-integrals/>) que contêm [raízes quadradas](<../radicals/>) de expressões quadráticas. Certas formas algébricas tornam-se consideravelmente mais fáceis de manipular quando são reescritas usando as [identidades pitagóricas](<../pythagorean-identity/>) da trigonometria. O método consiste em uma mudança de variável \(x=\phi(\theta)\) escolhida de modo que a expressão quadrática sob o radical seja transformada no quadrado de uma função trigonométrica na nova variável.

Após uma manipulação algébrica adequada, muitas integrais do cálculo elementar podem ser reduzidas a uma das seguintes formas canônicas, com \(a > 0\):

\[\sqrt{a^2-x^2} \] \[\sqrt{x^2+a^2} \] \[\sqrt{x^2-a^2} \]

Para que o radical seja real, a variável \( x \) deve pertencer ao domínio correspondente:

  * \(\sqrt{a^2 - x^2}\; \) exige \(x \in [-a, a]\)
  * \(\sqrt{x^2 + a^2}\, \) está definida \(\forall \, x \in \mathbb{R}\)
  * \(\sqrt{x^2 - a^2}\, \) exige \(x \in (-\infty, -a] \cup [a, \infty)\)


Essas restrições são essenciais, pois determinam não apenas onde o integrando está definido, mas também o intervalo admissível do ângulo auxiliar \( \theta \) introduzido na substituição. Em particular, a escolha do [intervalo](<../intervals/>) para \( \theta \) garante que as funções trigonométricas inversas estejam bem definidas e que os valores absolutos decorrentes das raízes quadradas possam ser tratados de forma consistente. Cada uma dessas expressões está naturalmente ligada a uma [identidade pitagórica](<../pythagorean-identity/>):

\[1-\sin^2\theta=\cos^2\theta \] \[1+\tan^2\theta=\sec^2\theta \] \[\sec^2\theta-1=\tan^2\theta\]

> A substituição em cada caso é escolhida de modo que o termo dentro da raiz quadrada coincida com o lado esquerdo de uma dessas identidades, o que transforma o radical em uma expressão sem radicais. Integrais envolvendo funções racionais de \( \sin x \) e \( \cos x \) são, em vez disso, geralmente tratadas pela [substituição de Weierstrass](<../the-weierstrass-substitution/>), que transforma expressões trigonométricas em funções racionais de uma nova variável.


Na prática, a expressão sob a raiz quadrada raramente é apresentada imediatamente em uma das três formas canônicas. Um passo preliminar comum é reescrever uma quadrática geral \(ax^2+bx+c\) em uma forma que corresponda a um dos padrões padrão, [completando o quadrado](<../completing-the-square/>). Por exemplo, \(x^2+4x+5\) torna-se \((x+2)^2+1\) após completar o quadrado, que é da forma \(u^2+a^2\) com \(u=x+2\) e \(a=1\). Uma vez que a quadrática tenha sido reescrita dessa forma, uma substituição simples \(u=x+k\) reduz a integral a um dos três casos descritos abaixo, e a substituição trigonométrica apropriada pode então ser aplicada.

> Reconhecer esse passo preliminar frequentemente determina qual substituição é necessária. Quando o integrando não corresponde imediatamente a um padrão familiar, a reescrita por completamento de quadrados é o que torna o caso correto visível.

  * definição 1.  Um método para calcular integrais que contêm raízes quadradas de expressões quadráticas. Consiste em uma mudança de variável \( x = \phi(\theta) \) escolhida de modo que a expressão quadrática sob o radical seja transformada no quadrado de uma função trigonométrica na nova variável, permitindo que o radical seja removido por meio de uma identidade pitagórica.


## Das substituições à geometria

Do ponto de vista geométrico, essas substituições podem ser interpretadas como parametrizações de cônicas. A lista abaixo introduz a correspondência entre cada identidade pitagórica e a curva que ela descreve:

  * A identidade \(\sin^2\theta + \cos^2\theta = 1\) corresponde à [circunferência unitária](<../unit-circle/>) e fundamenta o caso \(\sqrt{a^2 - x^2}\).
  * As identidades \(1 + \tan^2\theta = \sec^2\theta\) e \(\sec^2\theta - 1 = \tan^2\theta\) estão relacionadas à geometria da [hipérbole](<../hyperbola/>) \(x^2 - y^2 = a^2\), e fundamentam as formas \(\sqrt{x^2 + a^2}\) e \(\sqrt{x^2 - a^2}\).


A substituição trigonométrica pode, portanto, ser entendida como uma reparametrização geométrica de curvas quadráticas, e não apenas como um artifício algébrico.

## A forma \(\sqrt{a^2-x^2}\)

Quando o integrando contém uma expressão da forma \( \sqrt{a^2 - x^2} \), é apropriado introduzir uma substituição trigonométrica que reflita a [identidade pitagórica](<../pythagorean-identity/>) \( 1 - \sin^2\theta = \cos^2\theta \), que por sua vez decorre da relação fundamental entre [seno e cosseno](<../sine-and-cosine/>). Por esse motivo, fazemos:

\[x = a \sin\theta \]

de modo que a quantidade algébrica sob a raiz quadrada possa ser reescrita em termos de uma [função](<../functions/>) trigonométrica. Derivando ambos os lados da substituição em relação a \( \theta \), obtemos:

\[dx = a \cos\theta \, d\theta \]

Substituindo \( x = a \sin\theta \) na expressão do radical, podemos reescrever a raiz quadrada da seguinte forma:

\[\sqrt{a^2 - x^2} = \sqrt{a^2 - a^2 \sin^2\theta} \]

Colocando \( a^2 \) em evidência na expressão dentro do radical, obtemos:

\[\sqrt{a^2(1 - \sin^2\theta)} \]

Usando a identidade \( 1 - \sin^2\theta = \cos^2\theta \), isso se torna:

\[\sqrt{a^2 \cos^2\theta} = a \sqrt{\cos^2\theta} = a |\cos\theta| \]

Para evitar a ambiguidade relacionada ao valor absoluto, costuma-se restringir o ângulo \( \theta \) ao intervalo:

\[\theta \in \left[-\frac{\pi}{2}, \frac{\pi}{2}\right] \]

pois nesse intervalo temos \( \cos\theta \ge 0 \). Sob essa restrição, o valor absoluto deixa de ser necessário, e o radical simplifica-se para:

\[\sqrt{a^2 - x^2} = a \cos\theta \]

Finalmente, retornando à variável original \( x \), as relações implícitas na substituição podem ser escritas explicitamente como:

\[\sin\theta = \frac{x}{a} \]

\[\cos\theta = \frac{\sqrt{a^2 - x^2}}{a} \]

e, portanto, o ângulo pode ser expresso por meio do [arco-seno](<../arcsine-and-arccosine/>):

\[\theta = \arcsin\left(\frac{x}{a}\right) \]

Essas relações permitem expressar o resultado final da integração inteiramente em termos da variável original.

> Uma interpretação geométrica costuma ser útil. Se \(\sin\theta=x/a\), pode-se usar um [triângulo retângulo](<../right-triangle-trigonometry/>) com hipotenusa \(a\), cateto oposto \(x\) e cateto adjacente \(\sqrt{a^2-x^2}\).


As correspondências padrão para \(\sqrt{a^2-x^2}\) podem ser resumidas da seguinte forma:

  * Forma do radical: \(\sqrt{a^2-x^2}\)
  * Substituição: \(x=a\sin\theta\)
  * Identidade usada: \(1-\sin^2\theta=\cos^2\theta\)


  * definição 2.  A forma canônica do radical tratada pela substituição \( x = a\sin\theta \), com \( \theta \in \left[-\frac{\pi}{2}, \frac{\pi}{2}\right] \). Baseia-se na identidade pitagórica \( 1 - \sin^2\theta = \cos^2\theta \), que reduz o radical a \( a\cos\theta \) no intervalo escolhido. A substituição inversa usa \( \sin\theta = \frac{x}{a} \) e \( \cos\theta = \frac{\sqrt{a^2 - x^2}}{a} \), com \( \theta = \arcsin\left(\frac{x}{a}\right) \).


## Interpretação geométrica

Ao trabalhar com substituições trigonométricas, costuma ser útil visualizar a relação entre \(\theta\) e \(x\) por meio de um triângulo retângulo. Ler os valores das funções trigonométricas diretamente dos lados do triângulo elimina a necessidade de resolver explicitamente para \(\theta\).

![trigonometric-substitution-for-integrals](/diagrams/algebrica/trigonometric-substitution-for-integrals-1.svg)

A partir de \(x = a\sin\theta\), construímos um triângulo retângulo em que:

  * a hipotenusa é \(a\)
  * o cateto oposto é \(x\)
  * o cateto adjacente é \(\sqrt{a^2 - x^2}\)


Como \(\sin\theta = \frac{x}{a}\), segue que \(\cos\theta = \frac{\sqrt{a^2 - x^2}}{a}\). Essa representação geométrica permite que todas as funções trigonométricas de \(\theta\) sejam reescritas diretamente em termos de \(x\).

> A mesma construção se aplica às outras duas formas padrão. Para \(\sqrt{x^2+a^2}\) desenha-se um triângulo com cateto oposto \(x\), cateto adjacente \(a\) e hipotenusa \(\sqrt{x^2+a^2}\); para \(\sqrt{x^2-a^2}\) a hipotenusa torna-se \(x\), o cateto adjacente \(a\) e o cateto oposto \(\sqrt{x^2-a^2}\). Em cada caso o triângulo é construído diretamente a partir da substituição e serve como guia para o passo de substituição inversa.

## Exemplo 1

Vamos calcular a seguinte integral:

\[\int \sqrt{a^2 - x^2}\,dx \quad (a>0) \]

Como o integrando contém a expressão \( \sqrt{a^2 - x^2} \), introduzimos a substituição trigonométrica:

\[x = a\sin\theta \quad \theta \in \left[-\frac{\pi}{2},\frac{\pi}{2}\right]\]

de modo que possamos usar a identidade \( 1 - \sin^2\theta = \cos^2\theta \) com \( \cos\theta \ge 0 \) nesse intervalo. Derivando a substituição, obtemos:

\[dx = a\cos\theta\,d\theta \]

Reescrevemos agora o radical:

\[\sqrt{a^2 - x^2} = \sqrt{a^2 - a^2\sin^2\theta} = a\sqrt{1 - \sin^2\theta} = a\cos\theta \]

Substituindo tudo na integral, obtemos:

\[\begin{align} \int \sqrt{a^2 - x^2}\,dx &= \int (a\cos\theta)(a\cos\theta\,d\theta) \\\\[6pt] &= a^2\int \cos^2\theta\,d\theta \end{align} \]

Para integrar \( \cos^2\theta \), usamos a [identidade do arco duplo](<../reduction-formulas-and-reference-angles/>):

\[\cos^2\theta = \frac{1+\cos 2\theta}{2} \]

Portanto:

\[a^2\int \cos^2\theta\,d\theta = \frac{a^2}{2}\int (1+\cos 2\theta)\,d\theta \]

Integrando termo a termo, temos:

\[\frac{a^2}{2}\theta + \frac{a^2}{4}\sin 2\theta + c \]

Retornando à variável \(x\), da substituição \( x = a\sin\theta \), temos:

\[\theta = \arcsin\left(\frac{x}{a}\right) \]

Para reescrever \( \sin 2\theta \), usamos:

\[\sin 2\theta = 2\sin\theta\cos\theta \]

Como a substituição fornece:

\[\sin\theta=\frac{x}{a} \qquad \cos\theta=\frac{\sqrt{a^2-x^2}}{a} \]

obtemos:

\[\sin 2\theta = 2\cdot \frac{x}{a}\cdot \frac{\sqrt{a^2-x^2}}{a} = \frac{2x\sqrt{a^2-x^2}}{a^2} \]

Substituindo de volta:

\[\frac{a^2}{2}\theta + \frac{a^2}{4}\sin 2\theta = \frac{a^2}{2}\arcsin\left(\frac{x}{a}\right) + \frac{x}{2}\sqrt{a^2-x^2} \]

O resultado é:

\[\int \sqrt{a^2 - x^2}\,dx = \frac{x}{2}\sqrt{a^2-x^2} + \frac{a^2}{2}\arcsin\left(\frac{x}{a}\right) + c \]

> Isso conclui o cálculo. A integral foi reduzida a uma forma trigonométrica, calculada usando identidades padrão e, por fim, reescrita inteiramente em termos da variável original \(x\).

## A forma \(\sqrt{x^2+a^2}\)

Quando o integrando contém uma expressão da forma \( \sqrt{x^2 + a^2} \), é conveniente introduzir uma substituição baseada na [identidade pitagórica](<../pythagorean-identity/>):

\[1 + \tan^2\theta = \sec^2\theta \]

que relaciona a [tangente](<../tangent-and-cotangent/>) e a [secante](<../secant-and-cosecant/>). Por esse motivo, fazemos \(x = a \tan\theta\) de modo que a expressão quadrática dentro da raiz quadrada possa ser reescrita em termos de uma função trigonométrica. Derivando ambos os lados em relação a \( \theta \), obtemos:

\[dx = a \sec^2\theta \, d\theta \]

Substituindo \( x = a \tan\theta \) na expressão do radical, obtemos:

\[\sqrt{x^2 + a^2} = \sqrt{a^2 \tan^2\theta + a^2} \]

Colocando \( a^2 \) em evidência na expressão dentro da raiz quadrada, obtemos:

\[\sqrt{a^2(\tan^2\theta + 1)} \]

Usando a identidade \( 1 + \tan^2\theta = \sec^2\theta \), isso se torna:

\[\sqrt{a^2 \sec^2\theta} = a \sqrt{\sec^2\theta} = a |\sec\theta| \]

Para eliminar a ambiguidade introduzida pelo valor absoluto, é padrão restringir o ângulo \( \theta \) ao seguinte intervalo:

\[\theta \in \left(-\frac{\pi}{2}, \frac{\pi}{2}\right) \]

pois nesse intervalo \( \cos\theta > 0 \) e, portanto, \( \sec\theta > 0 \). Sob essa restrição, o radical simplifica-se para:

\[\sqrt{x^2 + a^2} = a \sec\theta \]

Retornando à variável original \( x \), as relações implícitas na substituição podem ser escritas explicitamente como:

\[\tan\theta = \frac{x}{a}\] \[\sec\theta = \frac{\sqrt{x^2 + a^2}}{a}\] \[\theta = \arctan\left(\frac{x}{a}\right)\]

> A interpretação geométrica correspondente é imediata. A partir da relação \( \tan\theta = \frac{x}{a} \), pode-se construir um triângulo retângulo em que o cateto adjacente tem comprimento \( a \), o cateto oposto tem comprimento \( x \) e a hipotenusa, pelo [teorema de Pitágoras](<../pythagorean-theorem/>), tem comprimento \( \sqrt{x^2 + a^2} \). Esse triângulo fornece uma imagem geométrica da substituição e ajuda a visualizar por que a expressão do radical se torna uma função trigonométrica.


As correspondências padrão para \(\sqrt{x^2+a^2}\) podem ser resumidas da seguinte forma:

  * Forma do radical: \(\sqrt{x^2+a^2}\)
  * Substituição: \(x=a\tan\theta\)
  * Identidade usada: \(1+\tan^2\theta=\sec^2\theta\)


  * definição 3.  A forma canônica do radical tratada pela substituição \( x = a\tan\theta \), com \( \theta \in \left(-\frac{\pi}{2}, \frac{\pi}{2}\right) \). Baseia-se na identidade pitagórica \( 1 + \tan^2\theta = \sec^2\theta \), que reduz o radical a \( a\sec\theta \) no intervalo escolhido. A substituição inversa usa \( \tan\theta = \frac{x}{a} \) e \( \sec\theta = \frac{\sqrt{x^2 + a^2}}{a} \), com \( \theta = \arctan\left(\frac{x}{a}\right) \).


## Exemplo 2

Vamos calcular a seguinte integral:

\[\int \frac{dx}{\sqrt{x^2+a^2}} \quad (a>0) \]

Como o integrando contém a expressão \(\sqrt{x^2+a^2}\), introduzimos a substituição trigonométrica:

\[x = a\tan\theta \quad \theta \in \left(-\frac{\pi}{2},\frac{\pi}{2}\right)\]

de modo que possamos usar a identidade \(1+\tan^2\theta=\sec^2\theta\) com \(\sec\theta > 0\) nesse intervalo. Derivando a substituição, obtemos:

\[dx = a\sec^2\theta\,d\theta \]

Reescrevemos agora o radical:

\[\begin{align} \sqrt{x^2+a^2} &= \sqrt{a^2\tan^2\theta+a^2} \\\\[6pt] &= a\sqrt{\tan^2\theta+1} \\\\[11pt] &= a\sec\theta \end{align} \]

Substituindo tudo na integral, obtemos:

\[\int \frac{dx}{\sqrt{x^2+a^2}} = \int \frac{a\sec^2\theta}{a\sec\theta}\,d\theta = \int \sec\theta\,d\theta \]

Para calcular \(\int\sec\theta\,d\theta\), multiplicamos o numerador e o denominador por \(\sec\theta+\tan\theta\):

\[\begin{align} \int \sec\theta\,d\theta &= \int \frac{\sec\theta(\sec\theta+\tan\theta)}{\sec\theta+\tan\theta}\,d\theta \\\\[6pt] &= \int \frac{\sec^2\theta+\sec\theta\tan\theta}{\sec\theta+\tan\theta}\,d\theta \end{align} \]

Fazendo \( u = \sec\theta+\tan\theta \), temos \( du = (\sec^2\theta+\sec\theta\tan\theta)\,d\theta \), de modo que o numerador é exatamente \( du \) e a integral se reduz a:

\[\int \frac{du}{u} = \ln|u|+c = \ln|\sec\theta+\tan\theta|+c \]

Retornando à variável \(x\), como:

\[\tan\theta = \frac{x}{a} \qquad \sec\theta = \frac{\sqrt{x^2+a^2}}{a} \]

obtemos:

\[\ln|\sec\theta+\tan\theta|+c = \ln\left|\frac{\sqrt{x^2+a^2}+x}{a}\right|+c \]

Como \(\sqrt{x^2+a^2} > |x|\) para todo \(x \in \mathbb{R}\), a quantidade \(\sqrt{x^2+a^2}+x\) é estritamente positiva, e o valor absoluto pode ser removido. Além disso:

\[\ln\left|\frac{\sqrt{x^2+a^2}+x}{a}\right| = \ln \\! \left(\sqrt{x^2+a^2}+x\right)-\ln a \]

e \(\ln a\) é uma constante que pode ser absorvida em \(c\).

O resultado é:

\[\int \frac{dx}{\sqrt{x^2+a^2}} = \ln \\! \left(\sqrt{x^2+a^2}+x\right)+c \]

> Isso conclui o cálculo. A integral foi reduzida a uma forma trigonométrica, calculada por uma manipulação padrão da secante e, por fim, reescrita inteiramente em termos da variável original \(x\).

## A forma \( \sqrt{x^2 - a^2} \)

Quando o integrando contém uma expressão da forma \( \sqrt{x^2 - a^2} \), é natural introduzir uma substituição baseada na [identidade pitagórica](<../pythagorean-identity/>):

\[\sec^2\theta - 1 = \tan^2\theta \]

que é equivalente à relação fundamental \( 1 + \tan^2\theta = \sec^2\theta \). Por esse motivo, fazemos:

\[x = a \sec\theta \]

de modo que a expressão quadrática dentro da raiz quadrada possa ser reescrita em termos de funções trigonométricas. Derivando ambos os lados em relação a \( \theta \), obtemos:

\[dx = a \sec\theta \tan\theta \, d\theta \]

Substituindo \( x = a \sec\theta \) na expressão do radical, obtemos:

\[\sqrt{x^2 - a^2} = \sqrt{a^2 \sec^2\theta - a^2} \]

Colocando \( a^2 \) em evidência dentro da raiz quadrada, obtemos:

\[\sqrt{a^2(\sec^2\theta - 1)} \]

Usando a identidade \( \sec^2\theta - 1 = \tan^2\theta \), isso se torna:

\[\sqrt{a^2 \tan^2\theta} = a \sqrt{\tan^2\theta} = a |\tan\theta| \]

A presença do valor absoluto reflete o fato de que o sinal de \( \tan\theta \) depende do domínio escolhido para \( \theta \). Por exemplo, se estivermos trabalhando sob a hipótese \( x \ge a \), uma restrição conveniente é:

\[\theta \in \left[0, \frac{\pi}{2}\right) \]

pois nesse intervalo temos \( \sec\theta \ge 1 \) e \( \tan\theta \ge 0 \). Sob essa restrição, o radical simplifica-se para:

\[\sqrt{x^2 - a^2} = a \tan\theta \]

> Quando \(x \leq -a\), restringe-se em vez disso \(\theta \in \left(\frac{\pi}{2}, \pi\right]\), de modo que \(\sec\theta \leq -1\) e \(\tan\theta \leq 0\); nesse caso \(|\tan\theta| = -\tan\theta\). Para a maioria dos problemas de livros-texto, basta supor \(x \geq a\) e trabalhar com o intervalo \(\left[0,\frac{\pi}{2}\right)\).


Retornando à variável original \( x \), as relações implícitas na substituição podem ser escritas explicitamente como:

\[\sec\theta = \frac{x}{a}\] \[\tan\theta = \frac{\sqrt{x^2 - a^2}}{a}\]

Equivalentemente, pode-se expressar o próprio ângulo por meio de uma função trigonométrica inversa, escrevendo:

\[\theta = \operatorname{arcsec}\left(\frac{x}{a}\right) \]

em um domínio adequado. Em muitas situações práticas, no entanto, basta reescrever \( \tan\theta \) e \( \sec\theta \) diretamente em termos de \( x \) e \( \sqrt{x^2 - a^2} \), sem resolver explicitamente para \( \theta \).

> A interpretação geométrica correspondente decorre diretamente da relação \(\sec\theta = x/a\). Pode-se construir um [triângulo retângulo](<../right-triangle-trigonometry/>) em que a hipotenusa tem comprimento \(x\), o cateto adjacente tem comprimento \(a\) e o cateto oposto, pelo [teorema de Pitágoras](<../pythagorean-theorem/>), tem comprimento \(\sqrt{x^2-a^2}\). Esse triângulo torna a substituição geometricamente transparente e fornece uma maneira de ler os valores de \(\sec\theta\) e \(\tan\theta\) diretamente dos lados, sem resolver explicitamente para \(\theta\).

  * definição 4.  A forma canônica do radical tratada pela substituição \( x = a\sec\theta \), com \( \theta \in \left[0, \frac{\pi}{2}\right) \) sob a hipótese \( x \ge a \). Baseia-se na identidade pitagórica \( \sec^2\theta - 1 = \tan^2\theta \), que reduz o radical a \( a\tan\theta \) no intervalo escolhido. A substituição inversa usa \( \sec\theta = \frac{x}{a} \) e \( \tan\theta = \frac{\sqrt{x^2 - a^2}}{a} \).


## Exemplo 3

Vamos calcular a seguinte integral:

\[\int \frac{dx}{\sqrt{x^2-a^2}} \quad (a>0, \; x>a) \]

Como o integrando contém a expressão \(\sqrt{x^2-a^2}\), introduzimos a substituição trigonométrica:

\[x = a\sec\theta \quad \theta \in \left[0,\frac{\pi}{2}\right)\]

de modo que possamos usar a identidade \(\sec^2\theta-1=\tan^2\theta\) com \(\tan\theta \ge 0\) nesse intervalo. Derivando a substituição, obtemos:

\[dx = a\sec\theta\tan\theta\,d\theta \]

Reescrevemos agora o radical:

\[\begin{align} \sqrt{x^2-a^2} &= \sqrt{a^2\sec^2\theta-a^2} \\\\[6pt] &= a\sqrt{\sec^2\theta-1} \\\\[6pt] &= a\tan\theta \end{align} \]

Substituindo tudo na integral, obtemos:

\[\int \frac{dx}{\sqrt{x^2-a^2}} = \int \frac{a\sec\theta\tan\theta}{a\tan\theta}\,d\theta = \int \sec\theta\,d\theta \]

Para calcular \(\int\sec\theta\,d\theta\), multiplicamos o numerador e o denominador por \(\sec\theta+\tan\theta\):

\[\begin{align} \int \sec\theta\,d\theta &= \int \frac{\sec\theta(\sec\theta+\tan\theta)}{\sec\theta+\tan\theta}\,d\theta \\\\[6pt] &= \int \frac{\sec^2\theta+\sec\theta\tan\theta}{\sec\theta+\tan\theta}\,d\theta \end{align} \]

Fazendo \( u = \sec\theta+\tan\theta \), temos \( du = (\sec^2\theta+\sec\theta\tan\theta)\,d\theta \), de modo que o numerador é exatamente \( du \) e a integral se reduz a:

\[\int \frac{du}{u} = \ln|u|+c = \ln|\sec\theta+\tan\theta|+c \]

Retornando à variável \(x\), como:

\[\sec\theta = \frac{x}{a} \quad \tan\theta = \frac{\sqrt{x^2-a^2}}{a} \]

obtemos:

\[\ln|\sec\theta+\tan\theta|+c = \ln \\! \left|\frac{x+\sqrt{x^2-a^2}}{a}\right|+c \]

Como \(x > a > 0\) e \(\sqrt{x^2-a^2} \ge 0\), a quantidade \(x+\sqrt{x^2-a^2}\) é estritamente positiva, e o valor absoluto pode ser removido. Além disso:

\[\ln \\! \left(\frac{x+\sqrt{x^2-a^2}}{a}\right) = \ln \\! \left(x+\sqrt{x^2-a^2}\right)-\ln a \]

e \(\ln a\) é uma constante que pode ser absorvida em \(c\).

O resultado é:

\[\int \frac{dx}{\sqrt{x^2-a^2}} = \ln \\! \left(x+\sqrt{x^2-a^2}\right)+c \]

> Isso conclui o cálculo. A estrutura da dedução espelha de perto a do Exemplo 2. Em ambos os casos a substituição reduz a integral a \(\int\sec\theta\,d\theta\), e a diferença está inteiramente no passo de substituição inversa, em que as expressões de \(\sec\theta\) e \(\tan\theta\) em termos de \(x\) refletem a geometria das duas formas distintas de radical.

## Exemplo 4

Os exemplos anteriores começaram todos com um radical já escrito em uma das três formas canônicas. Na prática, a quadrática sob a raiz quadrada é frequentemente um trinômio geral, e a substituição torna-se visível apenas após completar o quadrado. Considere a seguinte integral:

\[\int \frac{dx}{\sqrt{x^2+4x+5}} \]

A expressão sob o radical ainda não está em forma canônica, então primeiro completamos o quadrado na quadrática:

\[x^2+4x+5 = (x+2)^2+1 \]

Essa reescrita mostra que o radical tem a forma \(\sqrt{u^2+a^2}\) com \(u=x+2\) e \(a=1\). Introduzimos, portanto, a substituição auxiliar:

\[u = x+2 \qquad du = dx \]

que transforma a integral em:

\[\int \frac{dx}{\sqrt{x^2+4x+5}} = \int \frac{du}{\sqrt{u^2+1}} \]

A integral à direita é exatamente a forma canônica tratada no Exemplo 2, com \(a=1\). Aplicando a substituição trigonométrica \(u=\tan\theta\) com \(\theta \in \left(-\frac{\pi}{2},\frac{\pi}{2}\right)\), a mesma dedução fornece:

\[\int \frac{du}{\sqrt{u^2+1}} = \ln \\! \left(\sqrt{u^2+1}+u\right)+c \]

Resta retornar à variável original. Substituindo \(u=x+2\) de volta no resultado, obtemos:

\[\int \frac{dx}{\sqrt{x^2+4x+5}} = \ln \\! \left(\sqrt{x^2+4x+5}+x+2\right)+c \]

> Isso conclui o cálculo. O passo decisivo é o completamento de quadrados inicial, que revela a forma canônica escondida dentro da quadrática geral. Uma vez que o radical tenha sido reescrito como \(\sqrt{u^2+a^2}\), o problema se reduz a um caso já resolvido, e a substituição trigonométrica prossegue exatamente como antes.

## Fluxograma

  * `Radical de uma quadrática a integrar`
    * **SE** a quadrática não estiver em forma canônica
      *  _complete o quadrado_ reescreva \( ax^2+bx+c \) como \( u^2 \pm a^2 \) e substitua \( u = x+k \)
    * _identifique a forma canônica e escolha a substituição_ \[\begin{align} \sqrt{a^2 - x^2} &\rightarrow x = a\sin\theta \\\\[3pt] \sqrt{x^2 + a^2} &\rightarrow x = a\tan\theta \\\\[3pt] \sqrt{x^2 - a^2} &\rightarrow x = a\sec\theta \end{align}\]
    * _derive a substituição_ obtenha \( dx \) em termos de \( \theta \), por exemplo \( x = a\sin\theta \rightarrow dx = a\cos\theta\,d\theta \)
    * _aplique a identidade pitagórica_ o radical colapsa em uma única função trigonométrica no intervalo escolhido para \( \theta \)
    * _integre em \( \theta \)_ o problema agora é uma integral trigonométrica padrão
    *  _faça a substituição inversa_ use o triângulo retângulo, ou a função inversa, para retornar à variável \( x \)


# JSON Mappa Concettuale

Definiscimi il JSON per la pagina corrente, mantenendo una struttura simile. Mantieni la dichiarazione dello shortcode. Usa se possibile etichette brevi, ma non troncate. Usa solo 3 nodi principali.

Technique

The structure of the entry is shown in the conceptual map, where each branch represents a core component and the sub-nodes highlight the specific notions discussed.

Advanced

3

Requires

0

Enables

The following concepts, [Indefinite Integrals](https://algebrica.org/indefinite-integrals/), [Integration by Substitution](https://algebrica.org/integration-by-substitution/), [Pythagorean Identity](https://algebrica.org/pythagorean-identity/), are required as prerequisites for this entry.
