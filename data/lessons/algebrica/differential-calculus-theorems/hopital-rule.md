> Conteúdo adaptado de [Algebrica](https://algebrica.org/hopital-rule/), CC BY-NC 4.0

## Formas indeterminadas

A regra de L'Hôpital é um método para calcular certos [limites](<../limits>) que resultam em [formas indeterminadas](<../indeterminate-forms/>). O teorema estabelece um critério para resolver a forma indeterminada do limite de uma ou mais funções utilizando suas [derivadas](<../derivatives>). Por formas indeterminadas, referimo-nos a expressões de incerteza tais como: \[\frac{0}{0} \quad \text{e} \quad \frac{\infty}{\infty} \]

Essas formas impedem o cálculo direto de um limite, pois representam casos em que os teoremas usuais de limites, por si sós, são insuficientes para determinar o resultado e exigem técnicas analíticas adicionais.

## Enunciado

Segundo a regra de L'Hôpital, se duas [funções](<../functions/>), \( f(x) \) e \( g(x) \), estão definidas em uma vizinhança perfurada \( I \) de um ponto \( x_0 \), as seguintes condições devem ser satisfeitas:

  * \( f(x) \) e \( g(x) \) são diferenciáveis em \( I \), exceto possivelmente em \( x_0 \).
  * \( g'(x) \neq 0 \) para todo \( x \in I \), com \( x \neq x_0 \).
  * \( \displaystyle \lim_{x \to x_0} f(x) = \lim_{x \to x_0} g(x) = 0 \).
  * O seguinte limite existe (finito ou infinito): \[\lim\limits_{x \to x_0} \frac{f'(x)}{g'(x)} \]


Se as condições acima forem satisfeitas, então o seguinte limite existe: \[\lim\limits_{x \to x_0} \frac{f(x)}{g(x)} = \lim\limits_{x \to x_0} \frac{f'(x)}{g'(x)} \]

##### Em termos mais simples, se o quociente de duas funções resulta em uma forma indeterminada, seu limite pode ser determinado calculando-se o limite de suas derivadas quando \( x \to x_0 \), desde que este último limite exista.


A regra se aplica de modo semelhante à forma indeterminada \( \infty/\infty \). Suponha que \( f(x) \to \infty \) e \( g(x) \to \infty \) quando \( x \to x_0 \), e que ambas as funções sejam diferenciáveis em uma vizinhança de \( x_0 \) com \( g'(x) \neq 0 \). Se o limite do quociente das derivadas existir, então o limite original é igual a esse valor, como segue:

\[\lim_{x \to x_0} \frac{f(x)}{g(x)} = \lim_{x \to x_0} \frac{f'(x)}{g'(x)} \]

## Demonstração

Para demonstrar o teorema, consideremos um ponto arbitrário \( x \in I \) com \( x > x_0 \). Aplicamos o [teorema de Cauchy](<../cauchy-theorem/>) a \( f(x) \) e \( g(x) \). O teorema afirma que, sob certas condições, existe um ponto \( c \in ]x_0, x[ \) tal que:  
\[\frac{f'\left( c \right )}{g'\left( c \right)} = \frac{f(x) - f(x_0)}{g(x) - g(x_0)} \]


Por hipótese, temos \( f(x_0) = g(x_0) = 0 \). Portanto, \((1)\) torna-se:  
\[\frac{f'\left( c \right)}{g'\left( c \right)} = \frac{f(x)}{g(x)} \]


Neste ponto, o ponto \( c \) não é fixo: ele depende de \( x \). Mais precisamente, para cada \( x \neq x_0 \), o teorema de Cauchy garante a existência de um ponto \( c = c(x) \) tal que: \[x_0 < c(x) < x \quad \text{se } x > x_0\] \[x < c(x) < x_0 \quad \text{se } x < x_0\] Suponha, por exemplo, que \( x \to x_0^+ \). Então, temos \(0 < c(x) - x_0 < x - x_0.\) Como \( x - x_0 \to 0 \), pelo [teorema do confronto](<../squeeze-theorem/>) segue que \(c(x) - x_0 \to 0\) e, portanto, \(c(x) \to x_0\). Um argumento análogo vale quando \( x \to x_0^- \). Assim, concluímos que: \[\lim_{x \to x_0} \frac{f'(c(x))}{g'(c(x))} = \lim_{x \to x_0} \frac{f(x)}{g(x)} \]


Se \( f'(x) \) e \( g'(x) \) são contínuas em \( x_0 \), então seus limites nos pontos \( c \) e \( x \) coincidem. Portanto, vale a seguinte igualdade: \[\lim\limits_{x \to x_0} \frac{f' \left( c \right)}{g' \left(c \right)} = \lim\limits_{x \to x_0} \frac{f'(x)}{g'(x)} \]


Obtemos, então, o que queríamos demonstrar: \[\lim\limits_{x \to x_0} \frac{f(x)}{g(x)} = \lim\limits_{x \to x_0} \frac{f'(x)}{g'(x)} \]

## Exemplo 1

Vamos calcular o seguinte limite envolvendo a [função seno](<../sine-function>).

\[\lim_{x \to 0} \frac{\sin x}{x}\]


Este é um limite bastante simples, mas, à primeira vista, ele conduz a uma forma indeterminada. De fato, substituindo 0 por \(x\), obtemos:

\[\frac{\sin 0}{0} = \frac{0}{0} \]

Como as funções satisfazem as condições necessárias para a regra de L'Hôpital, o limite do quociente pode ser substituído pelo limite da razão de suas derivadas:

\[\lim_{x \to 0} \frac{\sin x}{x} = \lim_{x \to 0} \frac{(\sin x)'}{(x)'} = \lim_{x \to 0} \frac{\cos x}{1} \]

##### As condições do teorema são satisfeitas. De fato, temos que \(\sin(x)\) e \(x\) são [funções contínuas](<../continuous-functions/>) em \(x_0 = 0\), e \(\sin(0) = 0,\, x\big|_{x=0} = 0\). Além disso, ambas as funções são diferenciáveis em um intervalo \(I\) contendo 0, e a derivada do denominador \(g'(x)\), que neste caso é simplesmente 1, é diferente de zero.


Neste caso, calculando o limite e computando \(\cos(x)\), verificamos que o limite é igual a (1):

\[\lim_{x \to 0} \frac{\cos x}{1} = \frac{\cos(0)}{1} = \frac{1}{1} = 1 \]

Podemos, portanto, concluir que:

\[\lim_{x \to 0} \frac{\sin x}{x} = \lim_{x \to 0} \frac{\cos x}{1} = 1\]

## Exemplo 2

Consideremos agora um cenário mais complexo, no qual a expressão resulta em uma forma indeterminada do tipo \( -\infty + \infty \). Nessas situações, a abordagem recomendada é reescrever a diferença entre as duas funções como um produto ou um quociente. Essa transformação permite converter a expressão em uma das formas indeterminadas padrão às quais a regra de L'Hôpital se aplica, a saber:

\[\frac{0}{0} \quad \text{ou} \quad \frac{\infty}{\infty} \]


Consideremos o seguinte limite:

\[\lim_{x \to 0} \left(\frac{1}{\sin x} - \frac{2}{x}\right)\]

Este limite conduz a uma forma indeterminada do tipo \(-\infty + \infty\). Para aplicar a regra de L'Hôpital\(^*\), devemos primeiro reescrevê-lo como uma única fração, obtendo assim uma forma indeterminada do tipo \(\frac{0}{0}\) ou \(\frac{\infty}{\infty}\). Temos:

\[\lim_{x \to 0}\left(\frac{1}{\sin x} - \frac{2}{x}\right) = \lim_{x \to 0}\frac{x - 2\sin x}{x\sin x} \]

##### Antes de aplicar o teorema, é sempre necessário verificar se as condições iniciais são satisfeitas.


Calculando a derivada, o limite torna-se: \[\lim_{x \to 0} \frac{1 - 2\cos x}{\sin x + x\cos x}\]

Substituindo \( x = 0 \) na expressão resultante, obtemos \(-1/0\), o que significa que o limite diverge.

O resultado é:

\[\lim_{x \to 0} \frac{1 – 2\cos x}{\sin x + x\cos x} = -\infty\]

Em geral, se a aplicação da regra de L'Hôpital produz um limite que permanece uma [forma indeterminada](<../indeterminate-forms/>), a regra pode ser aplicada repetidamente, desde que as condições necessárias sejam satisfeitas em cada etapa. A cada iteração, é essencial confirmar que tanto o novo numerador quanto o novo denominador tendem a 0 ou a \(\infty\).

## Produtos indeterminados

O mesmo princípio ilustrado no Exemplo 2 pode ser aplicado ao encontrarmos formas indeterminadas do tipo \(0 \cdot \infty\), provenientes do produto de duas funções \(f(x)\cdot g(x)\). Neste caso, para reescrever a expressão em uma forma adequada à aplicação da regra de L'Hôpital, basta expressar o produto da seguinte maneira:

\[f(x)\cdot g(x) = \frac{f(x)}{\dfrac{1}{g(x)}} \quad\text{ou}\quad f(x)\cdot g(x) = \frac{g(x)}{\dfrac{1}{f(x)}} \]


Por exemplo, considere o seguinte limite:

\[\lim_{x \to 0^+} x \ln x \]

Esta expressão representa uma forma indeterminada do tipo \(0 \cdot \infty\). O produto pode ser reescrito como um quociente:

\[\lim_{x \to 0^+} x \ln x = \lim_{x \to 0^+} \frac{\ln x}{\dfrac{1}{x}} \]

A expressão resultante é agora uma forma indeterminada do tipo \(\dfrac{\infty}{\infty}\), adequada à aplicação da regra de L'Hôpital:

\[\lim_{x \to 0^+} \frac{\ln x}{\dfrac{1}{x}} = \lim_{x \to 0^+} \frac{(\ln x)'}{\left(\dfrac{1}{x}\right)'} = \lim_{x \to 0^+} \frac{\dfrac{1}{x}}{-\dfrac{1}{x^2}} = \lim_{x \to 0^+} (-x) = 0 \]

## Referências selecionadas

  * **MIT, E. Herman**. [Calculus Vol. 1, 4.8 L’Hôpital’s Rule](https://openstax.org/books/calculus-volume-1/pages/4-8-lhopitals-rule-introduction-to-improper-integrals)

  * **University of British Columbia (Feldman, Rechnitzer, Yeager)**. [L’Hôpital’s Rule](https://personal.math.ubc.ca/~CLP/CLP1/clp_1_dc/sec_4_7.html)

  * **MAA Convergence, (D. E. Otero, Xavier University)**. [L’Hôpital’s Rule](https://old.maa.org/press/periodicals/convergence/l-h-pital-s-rule-a-mini-primary-source-project-for-calculus-1-students)
