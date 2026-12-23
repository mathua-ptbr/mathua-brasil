> Conteúdo adaptado de [Algebrica](https://algebrica.org/homogeneous-trigonometric-equations/), CC BY-NC 4.0

## O que são equações trigonométricas homogêneas

Equações trigonométricas homogêneas são [equações](<../equations>) nas quais todos os termos envolvem funções trigonométricas, como [seno e cosseno](<../sine-and-cosine>), [elevadas](<../powers>) ao mesmo grau. Uma equação trigonométrica homogênea do primeiro grau é geralmente representada pela forma:

\[a \sin x + b \cos x = 0 \]

Cada termo da equação é de grau 1 e \( a \) e \( b \) são [coeficientes reais](<../types-of-numbers>). Uma forma geral de uma equação trigonométrica do primeiro grau é:

\[a \sin x + b \cos x + c = 0 \]

Essa equação é considerada homogênea quando o termo constante \( c = 0 \). Considerações semelhantes se aplicam às equações trigonométricas homogêneas do segundo grau, que incluem apenas termos de segundo grau. Essas equações são geralmente escritas na forma:

\[a \sin^2 x + b \sin x \cos x + c \cos^2 x = 0 \]

##### A definição pode ser generalizada para equações do terceiro, quarto, quinto grau e assim por diante. Nesses casos, todos os termos devem envolver [funções](<../functions>) trigonométricas elevadas ao mesmo grau, garantindo que a equação permaneça homogênea.

Equações homogêneas de grau \( n \) podem ser resolvidas dividindo cada termo da equação por \( \cos^n x \), transformando assim a equação em uma expressa em termos de \( \tan x \).

## Exemplo 1

Vamos resolver a equação trigonométrica homogênea do primeiro grau: \[\sin x - \sqrt{3} \cos x = 0 \]


Dividindo a equação por \( \cos x \), obtemos:

\[\frac{\sin x}{\cos x} - \sqrt{3} = 0\]

Como a razão entre seno e cosseno é igual à [tangente](<../tangent-and-cotangent>), podemos reescrever a equação em termos de \( \tan x. \)

\[\tan x = \sqrt{3}\]

Resolvendo a equação, obtemos o valor:

\[x = \arctan(\sqrt{3}) = \frac{\pi}{3} \]

Como a função tangente é periódica com período \( \pi \), a solução geral é:

\[x = \frac{\pi}{3} + k\pi, \quad k \in \mathbb{Z} \]

Sempre que as [identidades trigonométricas](<../trigonometric-identities/>) nos permitirem reescrever uma equação trigonométrica na forma homogênea, geralmente é preferível fazê-lo, pois isso pode simplificar os cálculos e tornar o processo de resolução mais fácil de gerenciar.

## Exemplo 2

Consideremos agora a equação trigonométrica do segundo grau:

\[\sin^2 x + \sin 2x - \cos^2 x = 0 \]

À primeira vista, esta não é uma equação homogênea, porque nem todos os termos são do mesmo grau. Em particular, \( \sin 2x \) é um termo de primeiro grau, enquanto \( \sin^2 x \) e \( \cos^2 x \) envolvem expressões de segundo grau. Em uma equação como essa, não podemos prosseguir dividindo todos os termos por \( \cos^2 x \), porque o termo de primeiro grau não se transforma em uma expressão útil para resolver a equação. De fato, esse método funciona apenas quando todos os termos são do mesmo grau, como em equações homogêneas.


No entanto, usando as [identidades trigonométricas](<../trigonometric-identities/>), especificamente a fórmula do arco duplo, podemos reescrever \( \sin(2x) \) como \( 2\sin(x)\cos(x) \). A equação então se torna:

\[\sin^2 x + 2\sin x \cos x - \cos^2 x = 0 \]

Dessa forma, transformamos a equação original em uma equação trigonométrica homogênea do segundo grau, que agora pode ser resolvida dividindo todos os termos por \( \cos^2 x \). A equação se torna:

\[\frac{\sin^2 x}{\cos^2 x} + \frac{2\sin x \cos x}{\cos^2 x} - \frac{\cos^2 x}{\cos^2 x} = 0 \]


Simplificando cada termo, obtemos:

\[\tan^2 x + 2\tan x - 1 = 0 \]

Esta é uma [equação do 2º grau](<../quadratic-equations>) em \( \tan x \), e agora pode ser resolvida usando a [fórmula de Bhaskara](<../quadratic-formula>). Vamos substituir \( t = \tan x \). A equação se torna:

\[t^2 + 2t - 1 = 0 \]

Usando a fórmula de Bhaskara, temos:

\[t = \frac{-2 \pm \sqrt{4 + 4}}{2} = \frac{-2 \pm 2\sqrt{2}}{2} = -1 \pm \sqrt{2} \]

As duas soluções são:

\[t_1 = -1 + \sqrt{2}, \quad t_2 = -1 - \sqrt{2} \]


Substituindo de volta \( t = \tan x \), obtemos as soluções:

\[\tan x = -1 + \sqrt{2} \quad \text{e} \quad \tan x = -1 - \sqrt{2} \]

As soluções gerais são:

\[x_1 = \arctan(-1 + \sqrt{2}) + k\pi \quad k \in \mathbb{Z} \] \[x_2 = \arctan(-1 - \sqrt{2}) + k\pi \quad k \in \mathbb{Z} \]
