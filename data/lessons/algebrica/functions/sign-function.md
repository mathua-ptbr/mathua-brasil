> Conteúdo adaptado de [Algebrica](https://algebrica.org/sign-function/), CC BY-NC 4.0

## Introdução

A função sinal associa a cada número real o seu sinal, desconsiderando o seu módulo. A função é definida da seguinte forma:

\[\operatorname{sgn}(x) = \begin{cases} -1 & \text{se } x < 0 \\\\[6pt] 0 & \text{se } x = 0 \\\\[6pt] 1 & \text{se } x > 0 \end{cases} \quad \forall \, x \in \mathbb{R} \]

Especificamente, \(\operatorname{sgn}(x)\) retorna \(-1\) para valores negativos, 0 quando \(x = 0\) e 1 para valores positivos. A função não quantifica o módulo de \(x\), mas indica apenas a posição de \(x\) em relação ao zero. Por exemplo, aplicando a definição, temos:

\[\operatorname{sgn}(-7) = -1 \qquad \operatorname{sgn}(0) = 0 \qquad \operatorname{sgn}(4) = 1 \]


O gráfico de \(y = \operatorname{sgn}(x)\) é formado por duas semirretas horizontais e um ponto isolado. A semirreta sobre \(y = -1\) se estende por todos os \(x < 0\), a semirreta sobre \(y = 1\) se estende por todos os \(x > 0\), e o ponto isolado na origem \((0, 0)\) está sobre \(y = 0\). As duas semirretas se aproximam, mas não intersectam o eixo y.

![Função sinal.](/diagrams/algebrica/sign-function-1.png)

A função sinal é classificada como uma [função ímpar](<../even-and-odd-functions/>) porque satisfaz a identidade:

\[\operatorname{sgn}(-x) = -\operatorname{sgn}(x) \quad \forall \, x \in \mathbb{R} \]

## Propriedades

  * [Domínio](<../determining-the-domain-of-a-function/>): \(\mathbb{R}\).
  * Imagem: \({-1,\, 0,\, 1}\).
  * A função é [ímpar](<../even-and-odd-functions/>), pois \(\operatorname{sgn}(-x) = -\operatorname{sgn}(x)\).
  * A função tem exatamente uma raiz em \(x = 0\), pois \(\operatorname{sgn}(x) = 0\) apenas quando \(x = 0\).
  * A função é constante em \((-\infty, 0)\) e em \((0, +\infty)\), portanto [crescente](<../increasing-and-decreasing-functions/>) no sentido de que é não decrescente em \(\mathbb{R}\).
  * A função tem uma [descontinuidade de salto](<../discontinuities-of-real-functions/>) em \(x = 0\); é [contínua](<../continuous-functions/>) em todos os outros pontos.
  * A função não é diferenciável em \(x = 0\). É diferenciável, com [derivada](<../derivatives/>) nula, em todos os outros pontos.
  * Limites aproximando-se de \(x = 0\) por qualquer um dos lados: \[\begin{align} \lim_{x \to 0^-} \operatorname{sgn}(x) &= -1 \\\\[0.5em] \lim_{x \to 0^+} \operatorname{sgn}(x) &= 1 \end{align} \]


Como os dois limites laterais são diferentes, o limite bilateral não existe: \[\lim_{x \to 0} \operatorname{sgn}(x)\]

## Limites no infinito

À medida que \(x\) se afasta da origem em qualquer direção, a função sinal se estabiliza em um valor constante:

\[\begin{align} \lim_{x \to -\infty} \operatorname{sgn}(x) &= -1 \\\\[6pt] \lim_{x \to +\infty} \operatorname{sgn}(x) &= 1 \end{align} \]

Esses resultados são simplesmente uma consequência do fato de que \(\operatorname{sgn}(x) = -1\) para todo \(x < 0\) e \(\operatorname{sgn}(x) = 1\) para todo \(x > 0\), de modo que o valor da função não muda à medida que \(x\) se afasta de zero.

## Derivada e integral

Em cada uma das duas semirretas abertas em que a função sinal é constante, sua [derivada](<../derivatives/>) é nula:

\[\frac{d}{dx} \operatorname{sgn}(x) = 0 \quad \text{para } x \neq 0 \]

Em \(x = 0\), a derivada não existe porque a função é descontínua nesse ponto. No sentido das distribuições, entretanto, a derivada da função sinal é:

\[\frac{d}{dx} \operatorname{sgn}(x) = 2\delta(x) \]

\(\delta(x)\) é a delta de Dirac, uma função generalizada que é nula em todos os pontos exceto na origem e cuja integral sobre toda a reta real é igual a um. Essa identidade distribucional demonstra que a função sinal apresenta uma descontinuidade de amplitude 2 na origem, pois:

\[\lim_{x \to 0^-} \operatorname{sgn}(x) = -1 \] \[\lim_{x \to 0^+} \operatorname{sgn}(x) = 1 \]

Essa amplitude explica a presença do fator 2 que precede a função delta de Dirac.


A [integral indefinida](<../indefinite-integrals/>) da função sinal, calculada fora da origem, retorna o [valor absoluto](<../absolute-value-function/>):

\[\int \operatorname{sgn}(x) \, dx = |x| + c \]

Isso é consistente com o fato de que a derivada de \(|x|\) é igual a \(\operatorname{sgn}(x)\) em todos os pontos em que a primeira é diferenciável.

## Relação com a função valor absoluto

Existe uma relação algébrica direta entre a função sinal e o [valor absoluto](<../absolute-value-function/>). Para qualquer \(x \neq 0\), vale a seguinte identidade:

\[\operatorname{sgn}(x) = \frac{x}{|x|} \]

Esse resultado é consistente com a definição: quando \(x > 0\), a razão \(x / |x| = x/x = 1\). Quando \(x < 0\), a razão \(x / |x| = x/(-x) = -1\). A fórmula não está definida em \(x = 0\), de modo que o valor \(\operatorname{sgn}(0) = 0\) é atribuído separadamente por convenção.

Reciprocamente, o valor absoluto pode ser expresso em termos da função sinal usando a seguinte identidade:

\[|x| = x \cdot \operatorname{sgn}(x) \]

Essa identidade vale para todo \(x \in \mathbb{R}\), incluindo \(x = 0\), em que ambos os lados são nulos. Juntas, essas duas identidades demonstram que \(|x|\) e \(\operatorname{sgn}(x)\) são complementares: o valor absoluto preserva o módulo e omite o sinal, enquanto a função sinal preserva o sinal e omite o módulo.


Duas identidades adicionais surgem da relação entre a função sinal e o valor absoluto. A primeira identidade é a seguinte:

\[x = |x| \cdot \operatorname{sgn}(x) \]

Essa identidade expressa qualquer número real como o produto de seu módulo e de seu sinal. A segunda identidade utiliza a igualdade \(|x| = \sqrt{x^2}\), que é válida para todo \(x \in \mathbb{R}\), e fornece uma representação alternativa da função sinal para \(x \neq 0\):

\[\operatorname{sgn}(x) = \frac{x}{\sqrt{x^2}} \]

## Relação com a função degrau de Heaviside

A [função degrau de Heaviside](<../heaviside-function/>) \(H(x)\) é definida como:

\[H(x) = \begin{cases} 0 & \text{se } x < 0 \\\\[6pt] \dfrac{1}{2} & \text{se } x = 0 \\\\[8pt] 1 & \text{se } x > 0 \end{cases} \]

![Função degrau de Heaviside.](/diagrams/algebrica/Heaviside-function-1.png)

A função sinal e a função degrau de Heaviside estão relacionadas por uma transformação linear simples. Especificamente:

\[\operatorname{sgn}(x) = 2H(x) - 1 \]

De forma equivalente, temos:

\[H(x) = \frac{1 + \operatorname{sgn}(x)}{2} \]

Essa relação é frequentemente utilizada, pois a conversão entre essas representações pode simplificar cálculos. A função de Heaviside leva \((-\infty, 0)\) em 0 e \((0, +\infty)\) em 1, e pode, portanto, ser interpretada como uma forma deslocada e reescalonada da função sinal.
