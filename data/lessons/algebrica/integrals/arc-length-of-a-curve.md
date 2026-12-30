> Conteúdo adaptado de [Algebrica](https://algebrica.org/arc-length-of-a-curve/), CC BY-NC 4.0

## De segmentos de reta a arcos curvos

A noção de comprimento é imediata para um segmento de reta, pois dois pontos no plano determinam uma única reta e a distância euclidiana fornece uma medida sem ambiguidade. Quando o caminho entre dois pontos não é reto, mas segue o gráfico de uma função, a mesma ideia intuitiva de medir um fio físico estendido ao longo da curva deve ser convertida em uma definição analítica precisa. A construção que atinge esse objetivo é a mesma que fundamenta a [integral definida](<../definite-integrals/>): aproxima-se a curva por objetos mais simples cujo comprimento já é conhecido e, em seguida, refina-se a aproximação por meio de um procedimento de limite.

Considere uma função \( f(x) \) definida e [continuamente diferenciável](<../continuous-functions/>) em um intervalo fechado \([a,b]\). O arco do gráfico entre os pontos de abscissa \( a \) e \( b \) é uma curva no plano, e a questão é como associar a ela um número real que quantifique seu comprimento. O procedimento que seguiremos consiste em inscrever uma linha poligonal na curva, calcular o comprimento dessa linha poligonal e, em seguida, refinar a construção adicionando vértices cujo espaçamento tende a zero.

## Aproximação poligonal e o elemento diferencial

Seja \( P = \\{x_0, x_1, \dots, x_n\\} \) uma [partição](<../riemann-integrability-criteria/>) do intervalo \([a,b]\) com:

\[a = x_0 < x_1 < \cdots < x_n = b \]

A cada ponto da subdivisão associamos o ponto \( (x_k, f(x_k)) \) no gráfico da função. Unindo pontos consecutivos por segmentos de reta, produz-se uma linha poligonal inscrita na curva, e seu comprimento total é a soma das distâncias euclidianas entre vértices consecutivos. O comprimento do \( k \)-ésimo segmento é dado por:

\[\ell_k = \sqrt{(x_k - x_{k-1})^2 + (f(x_k) - f(x_{k-1}))^2} \]

![arc-length-of-a-curve-1](/diagrams/algebrica/arc-length-of-a-curve-1.svg)

Como \( f \) é diferenciável em \([x_{k-1}, x_k]\), o [teorema do valor médio](<../definite-integrals/>) garante a existência de um ponto \( \xi_k \) no intervalo aberto \( (x_{k-1}, x_k) \) tal que:

\[f(x_k) - f(x_{k-1}) = f'(\xi_k)\,(x_k - x_{k-1}) \]

Substituindo essa identidade na expressão de \( \ell_k \) e fatorando \( (x_k - x_{k-1})^2 \) sob o radical, obtemos:

\[\ell_k = \sqrt{1 + [f'(\xi_k)]^2}\,(x_k - x_{k-1}) \]

O comprimento total da linha poligonal inscrita é, portanto, igual a uma [soma de Riemann](<../definite-integrals/>) da função \( \sqrt{1 + [f'(x)]^2} \) na partição \( P \). Quando a malha da partição tende a zero, essa soma de Riemann converge para uma integral definida, desde que o integrando seja ele próprio integrável à Riemann.

## Comprimento de arco na forma cartesiana

A construção acima leva à definição fundamental para curvas expressas como gráficos de funções no plano cartesiano. Seja \( f \) uma função com [derivada](<../derivatives/>) contínua no [intervalo](<../intervals/>) fechado \([a,b]\). O comprimento de arco do gráfico de \( f \) de \( x = a \) a \( x = b \) é definido por:

\[L = \int_a^b \sqrt{1 + [f'(x)]^2}\, dx \tag{1} \]

A hipótese de que \( f' \) seja contínua em \([a,b]\) é essencial, pois garante a continuidade do integrando e, portanto, sua [integrabilidade à Riemann](<../riemann-integrability-criteria/>). Uma função cuja derivada seja apenas limitada, mas não contínua, pode ainda admitir um comprimento de arco bem definido, mas a demonstração elementar apresentada acima deixa de se aplicar, e a discussão exige o arcabouço mais geral das curvas retificáveis.

> A expressão \( \sqrt{1 + [f'(x)]^2}\, dx \) é chamada de elemento de comprimento de arco e costuma ser denotada por \( ds \). Ela representa o comprimento infinitesimal da curva associado a um incremento infinitesimal \( dx \) da variável independente e satisfaz a identidade \( ds^2 = dx^2 + dy^2 \), que nada mais é do que o teorema de Pitágoras aplicado ao triângulo infinitesimal de catetos \( dx \) e \( dy = f'(x)\, dx \).

  * definição 1.  Seja \( f \) uma função com derivada contínua no intervalo fechado \( [a,b] \). O comprimento de arco do gráfico de \( f \) de \( x = a \) a \( x = b \) é definido por \( L = \int_a^b \sqrt{1 + [f'(x)]^2}\, dx \).
  * definição 2.  A expressão \( ds = \sqrt{1 + [f'(x)]^2}\, dx \) é o elemento de comprimento de arco. Ela representa o comprimento infinitesimal da curva correspondente a um incremento infinitesimal \( dx \) da variável independente e satisfaz a identidade \( ds^2 = dx^2 + dy^2 \).


## Exemplo 1

Calculamos o comprimento do arco parabólico descrito pela função \( f(x) = x^2 \) no intervalo \([0, 1]\). A derivada da função é dada por:

\[f'(x) = 2x \]

Substituindo na fórmula \((1)\), o comprimento de arco é expresso por:

\[L = \int_0^1 \sqrt{1 + 4x^2}\, dx \]

O integrando tem a estrutura \( \sqrt{1 + (2x)^2} \) e essa forma convida à substituição hiperbólica \( 2x = \sinh t \). O diferencial é transformado da seguinte maneira:

\[2\, dx = \cosh t\, dt \]

de modo que \( dx = \tfrac{1}{2}\cosh t\, dt \). Além disso, usando a [identidade hiperbólica](<../hyperbolic-sine-and-cosine/>) \( 1 + \sinh^2 t = \cosh^2 t \), o radical simplifica-se para \( \cosh t \). A integral torna-se, então:

\[L = \int_0^{\operatorname{arsinh} 2} \cosh t \cdot \frac{1}{2}\cosh t\, dt = \frac{1}{2}\int_0^{\operatorname{arsinh} 2} \cosh^2 t\, dt \]

Aplicando a identidade padrão \( \cosh^2 t = \frac{1}{2}(1 + \cosh 2t) \), a primitiva é obtida como:

\[\int \cosh^2 t\, dt = \frac{1}{2}t + \frac{1}{4}\sinh 2t + c \]

Calculando nos limites e usando \( \sinh 2t = 2\sinh t \cosh t \) juntamente com \( \sinh(\operatorname{arsinh} 2) = 2 \) e \( \cosh(\operatorname{arsinh} 2) = \sqrt{5} \), chegamos ao resultado em forma fechada:

\[L = \frac{1}{4}\operatorname{arsinh} 2 + \frac{\sqrt{5}}{2} \]

O comprimento do arco parabólico entre a origem e o ponto \( (1,1) \) é, portanto, igual a \( \tfrac{\sqrt{5}}{2} + \tfrac{1}{4}\ln(2 + \sqrt{5}) \), pois o arco-seno hiperbólico admite a representação logarítmica \( \operatorname{arsinh} u = \ln(u + \sqrt{1+u^2}) \).

## Comprimento de arco na forma paramétrica

Várias curvas que aparecem na geometria e na física, entre as quais círculos, elipses, cicloides e espirais, não podem ser escritas como gráficos de uma função unívoca. Para curvas desse tipo, introduz-se uma variável auxiliar, chamada de parâmetro, e descrevem-se as duas coordenadas do ponto móvel como funções dela. O ponto então traça a curva à medida que o parâmetro varia em um intervalo real, e a descrição cartesiana é recuperada como o caso particular em que o parâmetro coincide com a abscissa. Considere uma curva plana parametrizada por:

\[\begin{cases} x = x(t) \\\\[6pt] y = y(t) \end{cases} \quad t \in [\alpha, \beta] \]

onde \( x(t) \) e \( y(t) \) são funções continuamente diferenciáveis no intervalo \([\alpha, \beta]\). Repetindo a construção da aproximação poligonal em relação a uma partição do intervalo do parâmetro, a corda que une os pontos associados a valores consecutivos do parâmetro \( t_{k-1} \) e \( t_k \) tem comprimento:

\[\ell_k = \sqrt{[x(t_k) - x(t_{k-1})]^2 + [y(t_k) - y(t_{k-1})]^2} \]

Aplicando o teorema do valor médio separadamente a \( x \) e \( y \), e passando ao limite quando a malha da partição tende a zero, obtém-se a fórmula do comprimento de arco na forma paramétrica:

\[L = \int_\alpha^\beta \sqrt{[x'(t)]^2 + [y'(t)]^2}\, dt \tag{2} \]

Sob a raiz quadrada reconhece-se o módulo ao quadrado do vetor [velocidade](<../velocity/>) associado à parametrização, e essa observação sugere uma leitura cinemática da fórmula. Se o parâmetro \( t \) for interpretado como tempo, a quantidade \( \sqrt{[x'(t)]^2 + [y'(t)]^2} \) é a velocidade instantânea de um ponto que se move ao longo da curva, e integrá-la ao longo do intervalo de tempo fornece a distância percorrida.

> Uma curva admite, em geral, muitas parametrizações distintas, mas o comprimento de arco depende apenas da imagem geométrica da curva e do intervalo ao longo do qual ela é percorrida, desde que a parametrização seja regular e injetora. Essa invariância sob reparametrização é uma propriedade fundamental e reflete a natureza geométrica intrínseca do comprimento.

  * definição 3.  Seja uma curva plana parametrizada por \( x = x(t) \), \( y = y(t) \) para \( t \in [\alpha, \beta] \), onde \( x(t) \) e \( y(t) \) são continuamente diferenciáveis em \( [\alpha, \beta] \). O comprimento de arco da curva é definido por \( L = \int_\alpha^\beta \sqrt{[x'(t)]^2 + [y'(t)]^2}\, dt \).


## Relação entre as duas formulações

A fórmula cartesiana é um caso particular da paramétrica. Escolhendo o parâmetro \( t = x \), a parametrização reduz-se a:

\[\begin{cases} x(t) = t \\\\[6pt] y(t) = f(t) \end{cases} \]

de modo que \( x'(t) = 1 \) e \( y'(t) = f'(t) \). Substituindo essas expressões na fórmula \((2)\), obtém-se imediatamente a fórmula \((1)\). A representação paramétrica é, portanto, estritamente mais geral, e permanece aplicável quando a curva possui tangentes verticais ou autointerseções, situações em que a formulação cartesiana deixa de funcionar.

## Exemplo 2

Calculamos o comprimento da circunferência de um círculo de raio \( r \) centrado na origem, usando a representação paramétrica:

\[\begin{cases} x(t) = r\cos t \\\\[6pt] y(t) = r\sin t \end{cases} \quad t \in [0, 2\pi] \]

As derivadas das funções paramétricas são dadas por:

\[x'(t) = -r\sin t\] \[y'(t) = r\cos t\]

Substituindo na fórmula do comprimento de arco na forma paramétrica e usando a identidade trigonométrica fundamental \( \sin^2 t + \cos^2 t = 1 \), o integrando simplifica-se consideravelmente:

\[\sqrt{[x'(t)]^2 + [y'(t)]^2} = \sqrt{r^2\sin^2 t + r^2\cos^2 t} = r \]

A integral reduz-se, portanto, ao cálculo de uma função constante no intervalo \([0, 2\pi]\), e o resultado é obtido imediatamente:

\[L = \int_0^{2\pi} r\, dt = 2\pi r \]

> A fórmula paramétrica reproduz a expressão do comprimento da circunferência de um círculo, e essa concordância é uma verificação de coerência útil para a construção que elaboramos.

## Exemplo 3

Considere a cicloide gerada por um ponto na borda de um círculo de raio \( r \) que rola sem deslizar ao longo de uma reta. A parametrização padrão de um arco completo da cicloide é dada por:

\[\begin{cases} x(t) = r(t - \sin t) \\\\[6pt] y(t) = r(1 - \cos t) \end{cases} \quad t \in [0, 2\pi] \]

As derivadas das componentes paramétricas são:

\[x'(t) = r(1 - \cos t)\] \[y'(t) = r\sin t\]

Somando os quadrados dessas duas componentes e usando as identidades \( 1 - \cos t = 2\sin^2(t/2) \) e \( \sin t = 2\sin(t/2)\cos(t/2) \), o integrando pode ser reduzido a uma expressão muito mais simples. Um cálculo direto fornece:

\[\begin{align} [x'(t)]^2 + [y'(t)]^2 &= r^2(1 - \cos t)^2 + r^2\sin^2 t \\\\[6pt] &= 2r^2(1 - \cos t) \end{align} \]

Aplicando mais uma vez a identidade do arco metade, a expressão torna-se \( 4r^2\sin^2(t/2) \), e a raiz quadrada fornece \( 2r\,|\sin(t/2)| \). Como \( t/2 \in [0, \pi] \) ao longo do intervalo de integração, o seno é não negativo e o valor absoluto pode ser removido. A integral do comprimento de arco reduz-se, então, a:

\[L = \int_0^{2\pi} 2r\sin(t/2)\, dt \]

A primitiva de \( \sin(t/2) \) é \( -2\cos(t/2) \), e calculando nos limites obtém-se:

\[\begin{align} L &= 2r\bigl[-2\cos(t/2)\bigr]_0^{2\pi} \\\\[6pt] &= 2r\bigl(-2\cos\pi + 2\cos 0\bigr) \\\\[6pt] &= 2r(2 + 2) \\\\[6pt] &= 8r \end{align} \]

O comprimento de um arco completo da cicloide é, portanto, igual a oito vezes o raio do círculo que rola. O resultado foi estabelecido por Christopher Wren em 1658 e merece atenção por dois motivos: o comprimento é um múltiplo inteiro do raio, e uma curva transcendente produz aqui um valor perfeitamente algébrico.

## Condições e limitações

As fórmulas obtidas acima baseiam-se na hipótese de que as derivadas relevantes existem e são contínuas em todo o intervalo de integração. Se essa regularidade falha em pontos isolados, a integral pode frequentemente ser interpretada como uma [integral imprópria](<../improper-integrals/>), e o comprimento de arco ainda se revela finito. Existem, por outro lado, curvas contínuas cujo comprimento é infinito; os exemplos clássicos vêm da geometria fractal, sendo o floco de neve de Koch o mais familiar. Para curvas desse tipo, as fórmulas elementares perdem seu significado, e recorre-se à teoria geral das curvas retificáveis, na qual o comprimento é definido diretamente como o supremo dos comprimentos de todas as linhas poligonais inscritas.

> Diz-se que uma curva é retificável quando esse supremo é finito. Curvas continuamente diferenciáveis em um intervalo fechado e limitado são retificáveis, e para elas o supremo reduz-se ao valor calculado pelas fórmulas integrais. A classe das curvas retificáveis é estritamente maior que a das curvas de classe \( C^1 \) e fornece o ambiente adequado para a formulação mais geral da noção de comprimento.

  * definição 4.  Diz-se que uma curva é retificável quando o supremo dos comprimentos de todas as linhas poligonais inscritas é finito. Curvas continuamente diferenciáveis em um intervalo fechado e limitado são retificáveis, e para elas o supremo é igual ao valor calculado pelas fórmulas integrais de comprimento de arco.


Conceito

A estrutura do verbete é mostrada no mapa conceitual, onde cada ramo representa um componente central e os subnós destacam as noções específicas discutidas.

Avançado

4

Requer

0

Habilita

Os seguintes conceitos, [Funções Contínuas](https://algebrica.org/continuous-functions/), [Derivadas](https://algebrica.org/derivatives/), [Funções](https://algebrica.org/functions/), [Critérios de Integrabilidade de Riemann](https://algebrica.org/riemann-integrability-criteria/), são exigidos como pré-requisitos para este verbete.
