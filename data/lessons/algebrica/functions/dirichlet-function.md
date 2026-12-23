> Conteúdo adaptado de [Algebrica](https://algebrica.org/dirichlet-function/), CC BY-NC 4.0

Conceito

A estrutura do verbete é apresentada no mapa conceitual, em que cada ramo representa um componente central e os subnós destacam as noções específicas discutidas.

Avançado

4

Requer

0

Habilita

Os conceitos a seguir, [Descontinuidades de Funções Reais](https://algebrica.org/discontinuities-of-real-functions/), [Funções](https://algebrica.org/functions/), [Limites](https://algebrica.org/limits/), [Critérios de Integrabilidade de Riemann](https://algebrica.org/riemann-integrability-criteria/), são exigidos como pré-requisitos para este verbete.

## Definição

A função de Dirichlet é definida em \(\mathbb{R}\) pela seguinte regra:

\[D(x) = \begin{cases} 1 & \text{se } x \in \mathbb{Q} \\\\[6pt] 0 & \text{se } x \in \mathbb{R} \setminus \mathbb{Q} \end{cases} \]

À primeira vista, esta parece ser uma definição quase trivial, uma simples distinção entre racionais e irracionais. No entanto, é precisamente essa simplicidade que oculta um comportamento analítico extremamente irregular, o que tornou esta função um objeto de referência fundamental na teoria da [integração](<../definite-integrals/>) e na análise real.


Uma propriedade notável de \(D\) é a sua [descontinuidade](<../discontinuities-of-real-functions/>) em todos os pontos de \(\mathbb{R}\). Este resultado decorre da densidade mútua de \(\mathbb{Q}\) e \(\mathbb{R} \setminus \mathbb{Q}\) na reta real.

Para qualquer ponto fixo \(x_0 \in \mathbb{R}\) e qualquer \(\varepsilon > 0\), o [intervalo](<../intervals/>) \((x_0 - \varepsilon, x_0 + \varepsilon)\) contém tanto números racionais quanto irracionais. Portanto, não existe vizinhança de \(x_0\) na qual \(D\) seja constante, e qualquer sequência que convirja para \(x_0\) pode ser construída de modo que os valores de \(D\) alternem indefinidamente entre 0 e 1. Como resultado, o seguinte [limite](<../limits/>):

\[\lim_{x \to x_0} D(x)\]

não existe para nenhum \(x_0\), o que estabelece a descontinuidade em todos os pontos. Como uma função descontínua em todos os pontos não pode ser [integrável à Riemann](<../riemann-integrability-criteria/>) em nenhum intervalo não degenerado, isso pode ser confirmado observando que as somas de Darboux superior e inferior permanecem fixas em 1 e 0, respectivamente, para toda partição do intervalo.

###### As somas de Darboux são somas obtidas multiplicando o valor máximo ou mínimo de uma função em cada subintervalo de uma partição pela largura desse subintervalo. Essas somas são usadas para aproximar a integral por cima e por baixo.

## Não integrabilidade no sentido de Riemann

Considere um intervalo \([a, b]\) com \(a < b\) e qualquer partição \(\mathcal{P}\) tal que:

\[\mathcal{P} = {a = x_0 < x_1 < \cdots < x_n = b}\]

Em cada subintervalo \([x_{i-1}, x_i]\), o supremo de \(D\) é 1 devido à densidade dos racionais, enquanto o ínfimo é 0 devido à densidade dos irracionais. Portanto:

\[U(D, \mathcal{P}) = \sum_{i=1}^{n} 1 \cdot (x_i - x_{i-1}) = b - a\] \[L(D, \mathcal{P}) = \sum_{i=1}^{n} 0 \cdot (x_i - x_{i-1}) = 0\]

Como \(U(D, \mathcal{P}) - L(D, \mathcal{P}) = b - a > 0\) para toda partição \(\mathcal{P}\), o critério de Riemann não é satisfeito. Consequentemente, a função não é integrável no sentido clássico em nenhum intervalo não trivial.


A teoria da integração de Lebesgue introduz uma mudança significativa de perspectiva. O conjunto \(\mathbb{Q}\) é enumerável e, portanto, tem medida de Lebesgue nula: \(\lambda(\mathbb{Q}) = 0\). Segue-se que \(D(x) = 0\) quase em toda parte com respeito à medida de Lebesgue, e como uma função que é igual a zero quase em toda parte tem integral zero, obtém-se

\[\int_{a}^{b} D(x) \, d\lambda = 0 \]

para todo intervalo \([a, b]\). Esta é uma das ilustrações mais imediatas do maior alcance da teoria de Lebesgue em relação à de Riemann: por construção, ela não atribui peso a conjuntos de medida nula, mesmo quando esses conjuntos são densos na reta real.

## Diferenciabilidade

A questão de saber se \(D\) possui uma [derivada](<../derivatives/>) em algum ponto tem resposta definitiva: \(D\) não é diferenciável em nenhum ponto. A derivada de \(D\) em um ponto \(x_0\) é definida como o limite:

\[D'(x_0) = \lim_{h \to 0} \frac{D(x_0 + h) - D(x_0)}{h} \]

desde que esse limite exista. Como a diferenciabilidade implica [continuidade](<../continuous-functions/>) e \(D\) é descontínua em todos os pontos de \(\mathbb{R}\), segue imediatamente que \(D\) não pode ser diferenciável em nenhum ponto.

Esta conclusão também pode ser vista diretamente por meio de [quocientes de diferenças](<../difference-quotient/>). Fixe qualquer \(x_0\) e considere duas sequências \((r_n)\) e \((s_n)\) que convergem para \(x_0\), com \(r_n \in \mathbb{Q}\) e \(s_n \in \mathbb{R} \setminus \mathbb{Q}\) para todo \(n\). Se \(x_0 \in \mathbb{Q}\), então:

\[\frac{D(r_n) - D(x_0)}{r_n - x_0} = \frac{1 - 1}{r_n - x_0} = 0\] \[\frac{D(s_n) - D(x_0)}{s_n - x_0} = \frac{0 - 1}{s_n - x_0} = \frac{-1}{s_n - x_0}\]

A segunda expressão é ilimitada quando \(s_n \to x_0\). Se, em vez disso, \(x_0 \in \mathbb{R} \setminus \mathbb{Q}\), então:

\[\frac{D(r_n) - D(x_0)}{r_n - x_0} = \frac{1 - 0}{r_n - x_0} = \frac{1}{r_n - x_0}\] \[\frac{D(s_n) - D(x_0)}{s_n - x_0} = \frac{0 - 0}{s_n - x_0} = 0\]

Agora é a primeira expressão que cresce sem limite quando \(r_n \to x_0\). Em ambos os casos, o quociente de diferenças não admite limite finito, o que confirma que \(D'(x_0)\) não existe.

## A função de Thomae

Uma função intimamente relacionada à função de Dirichlet, conhecida como função de Thomae ou função pipoca, é definida da seguinte forma:

\[T(x) = \begin{cases} \dfrac{1}{q} & \text{se } x = \dfrac{p}{q} \\\\[6pt] 0 & \text{se } x \in \mathbb{R} \setminus \mathbb{Q} \end{cases} \]

Temos \(p \in \mathbb{Z}\), \(q \in \mathbb{N}_{>0}\) e \(\gcd(|p|, q) = 1\), ou seja, a fração \(p/q\) está na forma irredutível.

Em contraste com a função de Dirichlet, a função de Thomae é contínua em todos os pontos irracionais e descontínua em todos os pontos racionais. Esse comportamento exemplifica o caso-limite permitido pelo critério de Lebesgue para a integrabilidade de Riemann: uma função integrável à Riemann pode ser descontínua em um conjunto de medida nula, e os racionais, embora densos, constituem precisamente um conjunto desse tipo.

Consequentemente, a função de Thomae é integrável à Riemann, com integral igual a zero em todo intervalo, e serve como uma contraparte bem-comportada da função de Dirichlet.

## Recursos selecionados

  * **Universidade Harvard, C. T. McMullen**. [Notas de aula do curso Math 55b](https://people.math.harvard.edu/~ctm/home/text/class/harvard/55b/10/html/home/course/course.pdf)

  * **Universidade Harvard, A. Varilly**. [Função de Thomae e Integrabilidade de Riemann](https://people.math.harvard.edu/~ctm/home/text/class/harvard/112/02/html/home/solns/sol11.pdf)

  * **MIT, R. B. Melrose**. [Função de Dirichlet e Somas de Darboux](https://math.mit.edu/~rbm/18.100B/HW8-solved.pdf)

  * **Universidade de Princeton, J. Shapiro**. [Teorema de Lebesgue e a Função de Dirichlet](https://web.math.princeton.edu/~js129/PDFs/teaching/MAT425_spring_2025/MAT425_Lecture_Notes.pdf)

  * **UC Davis J. K. Hunter**. [A Integral de Riemann](https://www.math.ucdavis.edu/~hunter/m125b/ch1.pdf)
