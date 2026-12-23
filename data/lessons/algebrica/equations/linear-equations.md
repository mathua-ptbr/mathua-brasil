# Equações Lineares

![Gráfico de uma equação linear](svg/linear-equation-graph.svg)

## Definição

Uma equação linear nas incógnitas \(x_1, x_2, \ldots, x_n\) é uma equação algébrica de grau um, na qual cada variável aparece com expoente igual a 1 e nunca multiplicada por outra variável. Sua forma padrão é:

\[
a_1x_1 + a_2x_2 + \ldots + a_nx_n = b
\]

+ \(x_1, x_2, \ldots, x_n \in \mathbb{R}\) são as incógnitas.
+ \(a_1, a_2, \ldots, a_n \in \mathbb{R}\) são os coeficientes, com pelo menos um \(a_i \neq 0\).
+ \(b \in \mathbb{R}\) é o termo constante.
+ Quando \(b = 0\), a equação é chamada de homogênea.

O adjetivo linear refere-se a uma propriedade algébrica precisa do lado esquerdo. Se o denotarmos por:

\[L(x_1, \ldots, x_n) = a_1x_1 + \ldots + a_nx_n\]

então \(L\) satisfaz as duas propriedades que definem a linearidade:

\[L(x + y) = L(x) + L(y)\]
\[L(\lambda x) = \lambda \\, L(x)\]

Essas duas identidades são a contrapartida algébrica daquilo que, geometricamente, faz com que o conjunto solução seja uma reta, um plano ou, mais geralmente, um hiperplano. A mesma noção de linearidade está na base dos espaços vetoriais e das transformações lineares, e explica por que as equações lineares ocupam um papel tão central na matemática.

Uma equação linear pode envolver qualquer número finito de incógnitas. A expressão \(ax + by + c = 0\), por exemplo, é uma equação linear nas duas variáveis \(x\) e \(y\), com termo constante \(-c\) quando escrita na forma padrão.

> As equações lineares são a base sobre a qual se constroem os sistemas de equações lineares e o cálculo matricial, e fornecem a linguagem na qual problemas envolvendo várias incógnitas podem ser formulados e resolvidos simultaneamente.

## Tipo de solução

A natureza geométrica do conjunto solução de uma equação linear depende do número de incógnitas e de a equação ser ou não homogênea. Em todos os casos, o conjunto solução é um subespaço afim de \(\mathbb{R}^n\), isto é, uma translação de um subespaço vetorial, e sua dimensão é igual a \(n - 1\) quando a equação é não degenerada.

+ Com uma incógnita, a solução reduz-se a um único ponto na reta real.
+ Com duas incógnitas, as soluções formam uma reta no plano, passando pela origem se a equação for homogênea.
+ Com três incógnitas, elas formam um plano no espaço, também passando pela origem no caso homogêneo.
+ Com \(n > 3\) incógnitas, o conjunto solução é um hiperplano de \(\mathbb{R}^n\), ou seja, um subespaço afim de dimensão \(n - 1\).

> A queda de dimensão em exatamente uma unidade reflete o fato de que uma única equação linear impõe uma restrição escalar sobre as \(n\) incógnitas. Impor outras condições lineares independentes corresponde a intersectar hiperplanos e conduz naturalmente à teoria dos sistemas de equações lineares.

## Equações lineares em uma variável

Uma equação linear em uma incógnita pode sempre ser reduzida, por meio de manipulações algébricas elementares, à forma padrão:

\[
ax = b
\]

O comportamento dessa equação depende inteiramente dos coeficientes \(a\) e \(b\). Três casos precisam ser distinguidos.

Quando \(a \neq 0\), a equação admite uma e somente uma solução, obtida dividindo ambos os lados por \(a\):

\[
x = \frac{b}{a}
\]

Essa é a situação contemplada pela definição padrão, que exige que pelo menos um coeficiente seja não nulo. Os dois casos restantes surgem apenas quando a equação original, após simplificação, colapsa na forma degenerada \(0 \cdot x = b\), e revelam a fronteira entre uma equação linear genuína e uma relação que já não depende da incógnita.

Quando \(a = 0\) e \(b = 0\), a equação torna-se \(0 = 0\), uma identidade satisfeita por todo número real. O conjunto solução é todo o \(\mathbb{R}\) e a equação é chamada de indeterminada.

Quando \(a = 0\) e \(b \neq 0\), a equação reduz-se a \(0 = b\), uma contradição sem solução. O conjunto solução é vazio e a equação é chamada de impossível.

Os três casos acima não são curiosidades abstratas. Eles aparecem sistematicamente quando os coeficientes dependem de um ou mais parâmetros reais, dando origem a equações lineares com parâmetros da forma \(a(k)\, x = b(k)\). Os valores de \(k\) para os quais \(a(k) = 0\) são precisamente aqueles que fazem a equação alternar entre os regimes determinado, indeterminado e impossível, e identificá-los é o problema central no contexto paramétrico.

## Exemplo 1

Considere a equação:

\[
2x + 3 = 11x
\]

A incógnita \(x\) percorre todo o conjunto dos números reais, sem restrições em seu domínio. Para resolver a equação, passamos todos os termos que contêm \(x\) para um lado e as constantes para o outro, reduzindo-a à forma padrão \(ax = b\):

\[
\begin{align}
2x + 3 &= 11x \\\\[6pt]
2x - 11x &= -3 \\\\[6pt]
-9x &= -3
\end{align}
\]

O coeficiente da incógnita é \(-9 \neq 0\), então a equação recai no caso determinado e admite uma e somente uma solução. Dividindo ambos os lados por \(-9\), obtemos:

\[
x = \frac{-3}{-9} = \frac{1}{3}
\]

Para verificar o resultado, substituímos \(x = 1/3\) na equação original e conferimos que ambos os lados fornecem o mesmo valor:

\[
\begin{align}
2 \left( \frac{1}{3} \right) + 3 &= 11 \left( \frac{1}{3} \right) \\\\[6pt]
\frac{2}{3} + \frac{9}{3} &= \frac{11}{3} \\\\[6pt]
\frac{11}{3} &= \frac{11}{3}
\end{align}
\]

A identidade está confirmada, e a solução única da equação é:

\[ x = \frac{1}{3} \]

- - --
## Equações lineares em duas variáveis

Uma equação linear em duas incógnitas tem a forma padrão:

\[
ax + by = c
\]

com \(a, b, c \in \mathbb{R}\) e pelo menos um entre \(a\) e \(b\) diferente de zero. Geometricamente, seu conjunto solução é uma reta no plano cartesiano, e a equação é a representação implícita dessa reta. O termo constante \(c\) determina a posição da reta: quando \(c \neq 0\) a reta não passa pela origem, enquanto quando \(c = 0\) a equação reduz-se à forma homogênea e a reta correspondente passa pela origem.

A solução geral pode ser obtida tratando uma das incógnitas como parâmetro livre. Supondo \(b \neq 0\) e fazendo \(x = \lambda\), a equação fornece:

\[
y = \frac{c - a \lambda}{b}, \qquad \lambda \in \mathbb{R}
\]

Cada valor do parâmetro \(\lambda\) produz um ponto do plano pertencente à reta, e à medida que \(\lambda\) varia sobre \(\mathbb{R}\) toda a reta é descrita. O papel de \(\lambda\) e o da incógnita escolhida como livre podem ser trocados, sem efeito sobre o conteúdo geométrico da solução.

> A mesma equação \(ax + by = c\) pode ser reescrita na forma explícita \(y = mx + q\) sempre que \(b \neq 0\), com coeficiente angular \(m = -a/b\) e coeficiente linear \(q = c/b\). A forma implícita é mais geral porque também acomoda retas verticais, aquelas com \(b = 0\), que não podem ser expressas na forma explícita.

Quando \(c = 0\), a equação torna-se:

\[
ax + by = 0
\]

e representa uma reta que passa pela origem. O conjunto de suas soluções é um subespaço vetorial unidimensional de \(\mathbb{R}^2\), gerado por qualquer vetor não nulo ortogonal ao vetor de coeficientes \((a, b)\). Uma parametrização particularmente simétrica, que torna a estrutura transparente, é:

\[
x = \lambda b, \qquad y = -\lambda a, \qquad \lambda \in \mathbb{R}
\]

O par \((b, -a)\) é de fato uma solução da equação, pois \(a b + b(-a) = 0\), e toda outra solução é um múltiplo escalar dele. Esse é um primeiro exemplo concreto de um fenômeno que percorre toda a teoria: as soluções de uma equação linear homogênea formam um subespaço vetorial, enquanto as da equação não homogênea correspondente formam um subespaço afim obtido por translação.

## Exemplo 2

Considere a equação linear homogênea:

\[
2x - 3y = 0
\]

Os coeficientes são \(a = 2\) e \(b = -3\), então a equação representa uma reta que passa pela origem no plano cartesiano. Isolando \(y\), obtemos a forma explícita:

\[
y = \frac{2}{3} x
\]

o que mostra que a reta tem coeficiente angular \(2/3\). Toda solução \((x, y)\) da equação satisfaz essa relação, e o conjunto solução inteiro pode ser descrito introduzindo um parâmetro real \(\lambda\) e escrevendo:

\[
x = \lambda, \qquad y = \frac{2}{3} \lambda, \qquad \lambda \in \mathbb{R}
\]

A mesma reta admite a parametrização simétrica \(x = \lambda b = -3 \lambda\), \(y = -\lambda a = -2 \lambda\) introduzida na discussão geral. As duas descrições diferem apenas por uma reescala do parâmetro e produzem o mesmo conjunto de pontos: a substituição \(\lambda \mapsto -3 \lambda\) transforma a segunda parametrização na primeira.

Escolhendo valores arbitrários de \(\lambda\), por exemplo \(\lambda = 3\) e \(\lambda = -6\) (qualquer número real serviria), obtemos pontos específicos da reta:

+ para \(\lambda = 3\), o par \((x, y) = (3, 2)\);
+ para \(\lambda = -6\), o par \((x, y) = (-6, -4)\).

Uma substituição direta na equação original confirma que ambos os pares a satisfazem.

O diagrama mostra a reta de equação \(2x - 3y = 0\) juntamente com os dois pontos recém-calculados.

O conjunto solução da equação \(2x - 3y = 0\) é a reta que passa pela origem de equação:

\[y = \tfrac{2}{3} x\]

## Equações lineares em três variáveis

Uma equação linear em três incógnitas tem a forma padrão:

\[
ax + by + cz = d
\]

com \(a, b, c, d \in \mathbb{R}\) e pelo menos um entre \(a\), \(b\) e \(c\) diferente de zero. Geometricamente, seu conjunto solução é um plano no espaço tridimensional, e a equação é a representação implícita desse plano. O vetor de coeficientes \((a, b, c)\) é normal ao plano e determina sua orientação, enquanto o termo constante \(d\) controla sua distância da origem: quando \(d = 0\) o plano passa pela origem e a equação é homogênea; caso contrário, o plano é uma translação paralela do plano homogêneo.

A solução geral é obtida escolhendo duas incógnitas como parâmetros livres. Supondo \(c \neq 0\) e fazendo \(x = \lambda\), \(y = \mu\), a equação fornece:

\[
z = \frac{d - a \lambda - b \mu}{c}, \qquad \lambda, \mu \in \mathbb{R}
\]

Cada par \((\lambda, \mu)\) determina um ponto do plano, e à medida que os dois parâmetros variam independentemente sobre \(\mathbb{R}\) todo o plano é descrito. O número de parâmetros livres necessários, dois neste caso, é igual à dimensão do plano, em concordância com o princípio geral de que uma única equação linear em \(n\) incógnitas reduz a dimensão em uma unidade.

Quando \(d = 0\), a equação reduz-se a:

\[
ax + by + cz = 0
\]

e representa um plano que passa pela origem. O conjunto de suas soluções é um subespaço vetorial bidimensional de \(\mathbb{R}^3\), formado por todos os vetores ortogonais ao vetor de coeficientes \((a, b, c)\). A mesma descrição paramétrica usada acima se aplica, com \(d = 0\):

\[
x = \lambda, \qquad y = \mu, \qquad z = -\frac{a \lambda + b \mu}{c}, \qquad \lambda, \mu \in \mathbb{R}
\]

> O papel da incógnita escolhida como dependente é convencional. Se \(c = 0\) mas \(a \neq 0\) ou \(b \neq 0\), a mesma construção pode ser feita isolando \(x\) ou \(y\) em vez disso. O que não depende da escolha é o objeto geométrico obtido: o próprio plano, com sua orientação fixada pelo vetor normal \((a, b, c)\).

## Exemplo 3

Considere a equação linear homogênea:

\[
x + 2y - z = 0
\]

Os coeficientes são \(a = 1\), \(b = 2\), \(c = -1\), então a equação representa um plano que passa pela origem no espaço tridimensional, com vetor normal \((1, 2, -1)\). Para encontrar a solução geral, isolamos \(z\) e obtemos:

\[
z = x + 2y
\]

As duas incógnitas \(x\) e \(y\) podem ser escolhidas como parâmetros livres, fazendo \(x = \lambda\) e \(y = \mu\) com \(\lambda, \mu \in \mathbb{R}\). Substituindo de volta, a terceira coordenada fica determinada:

\[
z = \lambda + 2 \mu
\]

O conjunto solução da equação consiste em todas as triplas da forma:

\[
(x, y, z) = (\lambda, \\, \mu, \\, \lambda + 2 \mu), \qquad \lambda, \mu \in \mathbb{R}
\]

Pontos específicos do plano são obtidos atribuindo valores numéricos aos dois parâmetros.

+ Para \(\lambda = 1\), \(\mu = 0\) obtemos \((1, 0, 1)\)
+ Para \(\lambda = 0\), \(\mu = 1\) obtemos \((0, 1, 2)\)
+ Para \(\lambda = 2\), \(\mu = -1\) obtemos \((2, -1, 0)\).

Uma substituição direta confirma que as três triplas satisfazem a equação original.

As duas triplas \((1, 0, 1)\) e \((0, 1, 2)\) são linearmente independentes e geram todo o plano, no sentido de que toda solução pode ser escrita como a combinação linear \(\lambda (1, 0, 1) + \mu (0, 1, 2)\). Esse par de vetores constitui uma base do subespaço bidimensional de \(\mathbb{R}^3\) definido pela equação, e a parametrização escrita acima é precisamente a expressão de um vetor genérico do subespaço em termos dessa base.

O conjunto solução da equação \(x + 2y - z = 0\) é o plano que passa pela origem descrito por:

\[
(x, y, z) = (\lambda, \\, \mu, \\, \lambda + 2\mu), \qquad \lambda, \mu \in \mathbb{R}
\]

## Equações lineares com um parâmetro

Uma extensão natural da teoria desenvolvida até aqui consiste em permitir que os coeficientes dependam de um ou mais parâmetros reais, em vez de serem números fixos. Isso dá origem às equações lineares com um parâmetro, uma família de relações da forma:

\[
a(k)\\, x + b(k) = c(k)
\]

cujo comportamento varia com o valor atribuído a \(k\). Reduzindo a equação à forma padrão, obtém-se \(a(k)\\, x = c(k) - b(k)\), e os três regimes já encontrados na discussão do caso de uma variável aparecem aqui em seu contexto natural. Para valores de \(k\) tais que \(a(k) \neq 0\), a equação é determinada e admite a solução única \(x = (c(k) - b(k)) / a(k)\). Para valores tais que \(a(k) = 0\) e \(c(k) - b(k) = 0\), a equação torna-se a identidade \(0 = 0\), satisfeita por todo \(x\) real. Para valores tais que \(a(k) = 0\) e \(c(k) - b(k) \neq 0\), a equação é impossível e não admite solução.

> Estudar uma equação paramétrica equivale a identificar os valores de \(k\) que marcam as transições entre esses três regimes. Os pontos em que \(a(k)\) se anula são os críticos, pois são precisamente aqueles em que a equação pode perder seu caráter determinado e degenerar em uma identidade ou em uma contradição.
