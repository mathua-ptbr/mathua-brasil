# Identidades trigonométricas

![Círculo trigonométrico com ângulos marcados](svg/unit-circle-labeled.svg)

## Introdução

Uma identidade trigonométrica é uma equação envolvendo funções trigonométricas que vale para todo valor admissível das variáveis. Diferentemente de uma equação trigonométrica, que é resolvida para um conjunto específico de ângulos, uma identidade é uma igualdade válida em todo o domínio comum das funções que ela relaciona. O estudo dessas identidades organiza as relações algébricas que ligam o seno e o cosseno, a tangente e a cotangente, e fornece as ferramentas necessárias para manipular expressões trigonométricas em formas equivalentes mais fáceis de calcular, derivar, integrar ou interpretar geometricamente.

As identidades apresentadas a seguir estão agrupadas em famílias de acordo com o tipo de transformação que realizam. Algumas expressam uma função de um ângulo modificado em termos do ângulo original, outras convertem produtos em somas ou somas em produtos, e outras ainda reduzem um ângulo geral a uma variável paramétrica. Cada grupo desempenha um papel distinto na resolução de equações trigonométricas, na simplificação de expressões e no aparato mais amplo do cálculo.

## Identidades fundamentais

Antes de examinar as transformações que relacionam funções trigonométricas de ângulos diferentes, é útil recordar as identidades elementares que conectam as seis funções trigonométricas em um único ângulo. Essas identidades decorrem diretamente das definições no círculo trigonométrico e do teorema de Pitágoras, e formam a base algébrica sobre a qual toda identidade subsequente é construída. A identidade fundamental expressa a restrição de que as coordenadas de qualquer ponto do círculo trigonométrico satisfazem a equação do próprio círculo:

\[
\sin^2(\theta) + \cos^2(\theta) = 1
\]

Dividindo ambos os lados dessa identidade por \(\cos^2(\theta)\), desde que \(\cos(\theta) \neq 0\), obtém-se a identidade correspondente envolvendo a tangente e a secante:

\[
1 + \tan^2(\theta) = \sec^2(\theta)
\]

Uma divisão análoga por \(\sin^2(\theta)\), sob a hipótese \(\sin(\theta) \neq 0\), produz a identidade envolvendo a cotangente e a cossecante:

\[
1 + \cot^2(\theta) = \csc^2(\theta)
\]

As identidades de quociente relacionam a tangente e a cotangente à razão entre seno e cosseno. Elas decorrem diretamente das definições das quatro funções no círculo trigonométrico:

\[
\begin{align}
&\tan(\theta) = \frac{\sin(\theta)}{\cos(\theta)} \\\\[6pt]
&\cot(\theta) = \frac{\cos(\theta)}{\sin(\theta)}
\end{align}
\]

> A primeira identidade é válida para \(\cos(\theta) \neq 0\), a segunda para \(\sin(\theta) \neq 0\). Juntas, as identidades fundamentais e de quociente são suficientes para reexpressar qualquer expressão trigonométrica apenas em termos de seno e cosseno, uma redução que costuma ser o primeiro passo na simplificação de fórmulas mais elaboradas.

## Ângulos de referência e reflexões

O método dos ângulos de referência, às vezes chamado de método das reflexões, é uma família de identidades que permite expressar uma função trigonométrica de um ângulo não agudo em termos do ângulo agudo correspondente no primeiro quadrante do plano cartesiano. Qualquer função trigonométrica, seja seno, cosseno, tangente ou cotangente, com argumento da forma:

\[
\frac{\pi}{2} \pm \alpha,\\, \quad \pi \pm \alpha,\\, \quad \frac{3\pi}{2} \pm \alpha,\\, \quad 2\pi - \alpha
\]

pode ser reescrita como função do ângulo agudo \(\alpha\), com o ajuste apropriado do sinal determinado pelo quadrante em que o ângulo se encontra. Considere o ângulo:

\[
\frac{\pi}{2} + \alpha
\]

Em coordenadas cartesianas, esse ângulo está no segundo quadrante. Uma análise geométrica direta do ponto correspondente no círculo trigonométrico fornece as duas identidades a seguir:

\[
\begin{align}
&\sin\left(\frac{\pi}{2} + \alpha\right) = \cos\alpha \\\\[6pt]
&\cos\left(\frac{\pi}{2} + \alpha\right) = -\sin\alpha
\end{align}
\]

O segmento vertical associado ao seno de \(\alpha\) no primeiro quadrante tem o mesmo comprimento que o segmento horizontal associado ao cosseno de \(\frac{\pi}{2} + \alpha\) no segundo quadrante, enquanto o sinal do cosseno se torna negativo porque o segundo quadrante está à esquerda do eixo vertical. O mesmo procedimento aplicado a cada ângulo da forma listada acima produz um catálogo completo de fórmulas de redução, discutidas em detalhe na página sobre fórmulas de redução e ângulos de referência.


## Soma e diferença

As fórmulas de soma e diferença expressam uma função trigonométrica da soma ou da diferença de dois ângulos como uma combinação das funções trigonométricas dos ângulos individuais. Para o seno e o cosseno valem as seguintes identidades:

\[
\begin{align}
&\sin(a + b) = \sin(a)\cos(b) + \cos(a)\sin(b) \\\\[6pt]
&\sin(a - b) = \sin(a)\cos(b) - \cos(a)\sin(b) \\\\[6pt]
&\cos(a + b) = \cos(a)\cos(b) - \sin(a)\sin(b) \\\\[6pt]
&\cos(a - b) = \cos(a)\cos(b) + \sin(a)\sin(b)
\end{align}
\]

As identidades análogas para a tangente e a cotangente decorrem da razão entre as fórmulas correspondentes de seno e cosseno, desde que os denominadores não se anulem:

\[
\begin{align}
&\tan(a + b) = \frac{\tan(a) + \tan(b)}{1 - \tan(a)\tan(b)} \\\\[6pt]
&\tan(a - b) = \frac{\tan(a) - \tan(b)}{1 + \tan(a)\tan(b)} \\\\[6pt]
&\cot(a + b) = \frac{\cot(a)\cot(b) - 1}{\cot(a) + \cot(b)} \\\\[6pt]
&\cot(a - b) = \frac{\cot(a)\cot(b) + 1}{\cot(b) - \cot(a)}
\end{align}
\]

> Essas identidades formam a espinha dorsal de todo o conjunto das identidades trigonométricas. As fórmulas do arco duplo, do arco metade e as fórmulas de prostaférese são todas derivadas delas por meio de substituições apropriadas ou manipulações algébricas.

## Arco duplo

As fórmulas do arco duplo expressam as funções trigonométricas de um ângulo \(2\theta\) em termos das funções trigonométricas de \(\theta\). Para o seno e o cosseno valem as seguintes identidades:

\[
\begin{align}
&\sin(2\theta) = 2\sin(\theta)\cos(\theta) \\\\[6pt]
&\cos(2\theta) = \cos^2(\theta) - \sin^2(\theta)
\end{align}
\]

A fórmula do arco duplo para o cosseno admite duas formas equivalentes obtidas aplicando a identidade fundamental \(\sin^2\theta + \cos^2\theta = 1\):

\[
\begin{align}
&\cos(2\theta) = 1 - 2\sin^2(\theta) \\\\[6pt]
&\cos(2\theta) = 2\cos^2(\theta) - 1
\end{align}
\]

As identidades correspondentes para a tangente e a cotangente são:

\[
\begin{align}
&\tan(2\theta) = \frac{2\tan(\theta)}{1 - \tan^2(\theta)} \\\\[6pt]
&\cot(2\theta) = \frac{\cot^2(\theta) - 1}{2\cot(\theta)}
\end{align}
\]


A dedução da fórmula do arco duplo para o seno parte da identidade de soma para o seno:

\[
\sin(a + b) = \sin(a)\cos(b) + \cos(a)\sin(b)
\]

Fazendo \(a = b = \theta\), o lado esquerdo se torna \(\sin(2\theta)\) e o lado direito se reduz a dois termos idênticos:

\[
\sin(2\theta) = \sin(\theta)\cos(\theta) + \cos(\theta)\sin(\theta)
\]

Combinando os dois termos idênticos do lado direito, obtém-se o resultado final:

\[
\sin(2\theta) = 2\sin(\theta)\cos(\theta)
\]

O mesmo raciocínio aplicado à identidade de soma para o cosseno, com \(a = b = \theta\), fornece a fórmula do arco duplo para o cosseno.

## Exemplo

Considere a integral:

\[
\int \frac{1 - \cos(2\theta)}{2}\\,d\theta
\]

O integrando contém um cosseno de um ângulo duplicado, o que torna o cálculo direto complicado. A identidade do arco duplo \(\cos(2\theta) = 1 - 2\sin^2(\theta)\) permite reescrever o numerador como:

\[
1 - \cos(2\theta) = 1 - \left(1 - 2\sin^2(\theta)\right) = 2\sin^2(\theta)
\]

Substituindo esse resultado na expressão original, o integrando se transforma em uma única potência do seno:

\[
\int \frac{2\sin^2(\theta)}{2}\\,d\theta = \int \sin^2(\theta)\\,d\theta
\]

A identidade reduziu o problema à integração de \(\sin^2(\theta)\), que é uma forma padrão. A mesma identidade do arco duplo pode agora ser aplicada no sentido oposto para linearizar o quadrado, escrevendo:

\[\sin^2(\theta) = \frac{1 - \cos(2\theta)}{2}\]

A integral se torna elementar:

\[\int \sin^2(\theta)\\,d\theta = \frac{\theta}{2} - \frac{\sin(2\theta)}{4} + c\]

> A integral, que à primeira vista exigia uma técnica não trivial, foi reduzida a uma soma de primitivas elementares por meio de uma única identidade trigonométrica.

## Fórmulas do arco metade

As fórmulas do arco metade expressam as funções trigonométricas de \(\frac{\theta}{2}\) em termos das funções trigonométricas de \(\theta\). Para o seno e o cosseno valem as seguintes identidades:

\[
\begin{align}
&\sin\left(\frac{\theta}{2}\right) = \pm\sqrt{\frac{1 - \cos(\theta)}{2}} \\\\[6pt]
&\cos\left(\frac{\theta}{2}\right) = \pm\sqrt{\frac{1 + \cos(\theta)}{2}}
\end{align}
\]

O sinal do lado direito é determinado pelo quadrante em que se encontra o arco metade \(\frac{\theta}{2}\), e deve ser escolhido de acordo com a posição geométrica do ângulo no círculo trigonométrico.

As fórmulas do arco metade para a tangente e a cotangente podem ser escritas tanto na forma com radicais quanto na forma racional. A forma racional é geralmente preferida porque evita a ambiguidade do sinal:

\[
\begin{align}
&\tan\left(\frac{\theta}{2}\right) = \frac{\sin(\theta)}{1 + \cos(\theta)} = \frac{1 - \cos(\theta)}{\sin(\theta)} \\\\[6pt]
&\cot\left(\frac{\theta}{2}\right) = \frac{1 + \cos(\theta)}{\sin(\theta)} = \frac{\sin(\theta)}{1 - \cos(\theta)}
\end{align}
\]

> A dedução das fórmulas do arco metade parte das duas formas alternativas da identidade do arco duplo para o cosseno. Escrevendo \(\cos(\theta) = 1 - 2\sin^2(\theta/2)\) e resolvendo para \(\sin(\theta/2)\), obtém-se a fórmula do arco metade para o seno; a manipulação análoga em \(\cos(\theta) = 2\cos^2(\theta/2) - 1\) produz a fórmula do arco metade para o cosseno.

## Fórmulas paramétricas

As fórmulas paramétricas expressam as funções trigonométricas de um ângulo \(\theta\) em termos da única variável auxiliar:

\[
t = \tan\left(\frac{\theta}{2}\right)
\]

Usando essa substituição, o seno e o cosseno assumem a forma racional:

\[
\begin{align}
&\sin(\theta) = \frac{2t}{1 + t^2} \\\\[6pt]
&\cos(\theta) = \frac{1 - t^2}{1 + t^2}
\end{align}
\]

As expressões correspondentes para a tangente e a cotangente são:

\[
\begin{align}
&\tan(\theta) = \frac{2t}{1 - t^2} \\\\[6pt]
&\cot(\theta) = \frac{1 - t^2}{2t}
\end{align}
\]

A substituição é válida sempre que \(\theta \neq \pi + 2k\pi\) com \(k \in \mathbb{Z}\), pois nesses valores a tangente do arco metade não está definida. A importância prática das fórmulas paramétricas está na capacidade de reduzir uma expressão trigonométrica a uma função racional de uma única variável algébrica, propriedade amplamente explorada na integração de funções racionais de seno e cosseno por meio da substituição de Weierstrass.

## Fórmulas de Werner

As fórmulas de Werner transformam o produto de duas funções trigonométricas em uma soma ou diferença de funções trigonométricas. As três identidades são:

\[
\begin{align}
&\sin(\alpha)\sin(\beta) = \frac{1}{2}\\,[\cos(\alpha - \beta) - \cos(\alpha + \beta)] \\\\[6pt]
&\cos(\alpha)\cos(\beta) = \frac{1}{2}\\,[\cos(\alpha + \beta) + \cos(\alpha - \beta)] \\\\[6pt]
&\sin(\alpha)\cos(\beta) = \frac{1}{2}\\,[\sin(\alpha + \beta) + \sin(\alpha - \beta)]
\end{align}
\]

Cada identidade decorre da soma ou subtração do par apropriado de fórmulas de soma e diferença. Por exemplo, somando os desenvolvimentos de \(\cos(\alpha - \beta)\) e \(\cos(\alpha + \beta)\), os termos em seno se cancelam e resta o dobro do produto \(\cos(\alpha)\cos(\beta)\), do qual a segunda identidade é imediata. Essas fórmulas são particularmente úteis na integração de produtos de funções trigonométricas e na análise da interferência de ondas em física, em que o produto de dois sinais senoidais é naturalmente decomposto em componentes nas frequências de soma e de diferença.

## Fórmulas de prostaférese

As fórmulas de prostaférese realizam a transformação oposta à de Werner: reescrevem uma soma ou diferença de senos ou cossenos como um produto de funções trigonométricas. As quatro identidades são:

\[
\begin{align}
&\sin(p) + \sin(q) = 2\sin\left(\frac{p+q}{2}\right)\cos\left(\frac{p-q}{2}\right) \\\\[6pt]
&\sin(p) - \sin(q) = 2\cos\left(\frac{p+q}{2}\right)\sin\left(\frac{p-q}{2}\right) \\\\[6pt]
&\cos(p) + \cos(q) = 2\cos\left(\frac{p+q}{2}\right)\cos\left(\frac{p-q}{2}\right) \\\\[6pt]
&\cos(p) - \cos(q) = -2\sin\left(\frac{p+q}{2}\right)\sin\left(\frac{p-q}{2}\right)
\end{align}
\]

Essas identidades são obtidas a partir das fórmulas de Werner pela substituição:

\[
\alpha = \frac{p+q}{2},\quad \beta = \frac{p-q}{2}
\]

de modo que \(p = \alpha + \beta\) e \(q = \alpha - \beta\). Substituindo esses valores nas identidades de Werner e multiplicando ambos os lados por dois, obtêm-se as fórmulas de prostaférese. Seu nome deriva das palavras gregas para adição e subtração, e reflete o papel histórico que desempenharam na astronomia anterior aos logaritmos, em que eram usadas para converter multiplicações em adições e, assim, simplificar o cálculo numérico.
