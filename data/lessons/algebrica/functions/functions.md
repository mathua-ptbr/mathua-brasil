> Conteúdo adaptado de [Algebrica](https://algebrica.org/functions/), CC BY-NC 4.0

## O que é uma função

Uma função é uma regra matemática que conecta dois [subconjuntos](<../sets/>) não vazios dos [números reais](<../real-numbers/>), tipicamente denotados por \( A \subseteq \mathbb{R} \) e \( B \subseteq \mathbb{R} \). Uma função \( f \) de \( A \) em \( B \) associa exatamente um número real em \( B \) a cada número real em \( A \). Essa relação é escrita como: \[f \colon A \to B \]

  * O conjunto \( A \) é chamado de [domínio](<#domain>) da função.
  * O conjunto \( B \) é o contradomínio.
  * Para cada \( x \in A \), a função produz um valor único \( f(x) \in B \).
  * A variável \( x \) é chamada de variável independente, enquanto \( y \) é a variável dependente.


![](/diagrams/algebrica/functions-5.png)

> Se tal regra vale, dizemos que a função está bem definida. Caso contrário, a relação não é uma função, pois ou não associa nenhum valor, ou associa mais de um valor a um elemento do domínio.


Uma função de um conjunto \( A \) (domínio) em um conjunto \( B \) (contradomínio), \( f : A \to B, \) pode ser classificada como:

  * Injetora: se todo elemento de \( B \) é imagem de no máximo um elemento de \( A \), isto é, se para quaisquer \(x_1, x_2 \in A\) com \(x_1 \neq x_2\), temos \(f(x_1) \neq f(x_2)\); equivalentemente, se para cada \(y \in B\) existe no máximo um \(x \in A\) tal que \(f(x) = y\).
  * Sobrejetora: se todo elemento de \( B \) é imagem de pelo menos um elemento de \( A \), isto é, se \(\forall \, y \in B\) existe pelo menos um \(x \in A\) tal que \(f(x) = y.\)
  * Bijetora: se a função é ao mesmo tempo injetora e sobrejetora, isto é, se para cada \(y \in B\) existe um único \(x \in A\) tal que \(f(x) = y\).


Uma definição alternativa afirma que uma função \(f : A \to B\) é bijetora se e somente se existe uma função \(g : B \to A\) tal que: \[(g \circ f)(x) = x, \; \forall \, x \in A\] \[(f \circ g)(y) = y, \; \forall y \in B\] Sempre que tal função \(g\) existe, ela é determinada de forma única. Nesse caso, \(g\) é chamada de [inversa](<../inverse-function/>) de \(f\) e é denotada por \(f^{-1}\).

> Um exemplo de função inversa é a [função logarítmica](<../logarithmic-function/>), que é a inversa da [função exponencial](<../exponential-function/>), e vice-versa.

## O que não é uma função

Para maior clareza, vamos ilustrar o caso em que nos deparamos com uma situação semelhante à mostrada na figura anterior, mas na qual não é possível definir uma função. Em termos formais, isso ocorre quando existem pelo menos dois pontos distintos \( (x, y_1) \) e \( (x, y_2) \) tais que \( y_1 \ne y_2 \). Nesse caso, a relação não satisfaz a definição de função, pois um único valor de \( x \) está associado a mais de um valor de \( y \).

![O que não é uma função.](/diagrams/algebrica/functions-4-1.png)

Na imagem, um único elemento do domínio, denotado por \( x_0 \), corresponde a dois valores distintos no contradomínio. Essa situação não é admissível de acordo com a própria definição de função. Formalmente, uma relação \( R \subseteq A \times B \) é uma função se e somente se:

\[\forall \, x \in A, \; \exists! \, y \in B \; : \; (x, y) \in R \]

Nesse caso, existem \( y_1, y_2 \in B \) com \( y_1 \ne y_2 \) tais que \((x_0, y_1) \in R\) e \((x_0, y_2) \in R\), o que viola a condição de unicidade exigida para que \( R \) seja uma função. Em termos mais simples, imagine uma situação em que certos valores de \(x\) estão associados a valores correspondentes de \(y\), como mostra a tabela a seguir.

X| -3| 1| -3| 5| 2  
---|---|---|---|---|---  
Y| 7| 4| 10| -2| 8  
  
Nesse caso, a relação não representa uma função porque, para o mesmo valor \( x = -3 \), há dois valores correspondentes diferentes de \( y \), a saber, \( y = 7 \) e \( y = 10 \). Isso viola a definição fundamental de função, que exige que cada elemento do domínio esteja associado a um e somente um elemento do contradomínio.


Um critério gráfico prático para decidir se uma curva no plano representa uma função é o teste da reta vertical. Trace qualquer reta vertical e conte quantas vezes ela intersecta a curva. Se toda reta vertical encontra a curva em no máximo um ponto, então a curva representa uma função.

  * Para cada valor de \( x \) existe no máximo um valor correspondente de \( y \).
  * Se alguma reta vertical cruza a curva em dois ou mais pontos, a curva não representa uma função, porque aquele valor de \( x \) estaria associado a múltiplas saídas.


![](/diagrams/algebrica/functions-10-1.png)

A figura mostra que a curva à esquerda (uma [parábola](<../parabola/>)) é uma função, pois cada \( x\ \) corresponde a exatamente um \( y \), enquanto a curva à direita não é, pois para \( x_2 \) há múltiplos valores possíveis de \( y \).

## Diferença entre contradomínio e imagem

  * O contradomínio é o conjunto que declaramos como alvo potencial das saídas de uma função. Ele é explicitamente indicado na definição da função. Por exemplo, em uma função escrita como \( f: A \to B \), o conjunto \( B \) é o contradomínio.

  * A imagem (ou conjunto imagem) é o conjunto efetivo de saídas que a função atinge quando avaliada sobre seu domínio. Ela inclui todos os valores \( f(x) \) para \( x \in A \). A imagem é sempre um subconjunto do contradomínio.


## Igualdade de funções e zeros

Duas funções \( y = f(x) \) e \( y = g(x) \) são consideradas iguais se compartilham o mesmo domínio \( D \) e satisfazem a condição:

\[f(x) = g(x) \quad \forall \, x \in D \]


Um número real \( a \in \mathbb{R} \) é chamado de zero da função \( y = f(x) \) se a função se anula nesse ponto, isto é:

\[f(a) = 0 \]

Isso significa que o gráfico da função intersecta o eixo x no ponto \( (a, 0) \). Identificar os zeros de uma função é crucial para analisar seu comportamento, resolver [equações](<../equations/>) e determinar onde a função muda de sinal.

## Funções simétricas

Ao estudar funções reais, muitas vezes é útil entender como uma função se comporta em relação a reflexões em torno da origem. Isso leva à distinção entre [funções pares e ímpares](<../even-and-odd-functions/>). Seja \(A \subseteq \mathbb{R}\) um domínio simétrico em relação à origem, ou seja, \(x \in A \Rightarrow -x \in A\). Uma função \(f : A \to \mathbb{R}\) é dita:

  * Par se \(f(-x) = f(x) \quad \forall \; x \in A. \)
  * Ímpar se \(f(-x) = -f(x) \quad \forall \; x \in A. \)


De modo mais geral, para a função \(f(x) = x^{n}\) com \(n \in \mathbb{N}\), a função é par exatamente quando o expoente \(n\) é par, e é ímpar exatamente quando \(n\) é ímpar.

## Funções limitadas

Antes de introduzir as definições formais, é útil refletir sobre como uma função real se comporta ao longo de todo o seu domínio. Em muitas situações, queremos saber se a função permanece dentro de certos limites, nunca ultrapassando um patamar fixo ou nunca caindo abaixo dele. Uma função \(f : A \subseteq \mathbb{R} \to \mathbb{R}\) é dita:

  * Limitada superiormente se existe um número real \(M \in \mathbb{R}\) tal que \(f(x) \leq M\) \( \forall \; x \in A.\)
  * Limitada inferiormente se existe um número real \(m \in \mathbb{R}\) tal que \(m \leq f(x) \forall \; x \in A.\)
  * Limitada se satisfaz ambas as condições acima, ou seja, se existem \(m, M \in \mathbb{R}\) para os quais vale \(m \leq f(x) \leq M\) \( \forall \; x \in A\).


É importante distinguir a noção de função limitada da existência de um [máximo ou mínimo](<../maximum-minimum-and-inflection-points/>). Dizer que uma função é limitada não implica que ela de fato atinja um valor máximo ou mínimo, seja global ou local. A exigência de limitação significa simplesmente que os valores da função permanecem confinados em um intervalo finito \([m, M]\).

Naturalmente, se uma função tem um máximo global, então ela é automaticamente limitada superiormente. De modo semelhante, a presença de um mínimo global garante que ela é limitada inferiormente. No entanto, a recíproca não é verdadeira: uma função pode ser limitada sem atingir nenhum máximo ou mínimo. Um exemplo típico é:

\[f(x) = \sin\\!\left(\frac{1}{x}\right) \quad x \neq 0  
\]

Essa função permanece sempre entre \(-1\) e 1, portanto é de fato limitada. Ainda assim, ela não tem máximo global nem mínimo global, porque à medida que \(x\) se aproxima de 0 as oscilações tornam-se arbitrariamente rápidas e a função nunca atinge seus valores extremos.

## Funções monótonas

Na análise de funções reais, entender se uma função cresce, decresce ou mantém um comportamento direcional consistente é essencial. Essas ideias são capturadas pelos conceitos de [funções crescentes, decrescentes e monótonas](<../increasing-and-decreasing-functions/>), que descrevem como os valores de saída evoluem à medida que a entrada cresce. Seja \(A \subseteq \mathbb{R}\) e sejam \(x_1, x_2 \in A\) com \(x_1 < x_2\). Uma função \(f : A \to \mathbb{R}\) é dita:

  * Crescente se \(f(x_1) \leq f(x_2).\)
  * Estritamente crescente se \(f(x_1) < f(x_2).\)
  * Decrescente se \(f(x_1) \geq f(x_2).\)
  * Estritamente decrescente se \(f(x_1) > f(x_2).\)
  * Monótona se satisfaz uma das condições acima em todo o seu domínio.


## Funções periódicas

Uma função é chamada de periódica quando seus valores se repetem após um deslocamento horizontal fixo. Mais formalmente, se \(X \subseteq \mathbb{R}\) e \(T > 0\) é tal que \(x + T \in X\) sempre que \(x \in X\), uma função: \[f : X \to \mathbb{R} \] é periódica de período \(T\) quando \(T\) é o menor número positivo para o qual  
\[f(x + T) = f(x) \] vale \(\forall \; x\) no domínio. Como ilustração simples, as funções [seno](<../sine-function/>) e [cosseno](<../cosine-function/>) são periódicas: ambas repetem todo o seu padrão após um intervalo de comprimento \(2\pi\).

## Classificação das funções

As funções são classificadas como algébricas ou transcendentes. Uma função é dita algébrica se sua expressão analítica \( y = f(x) \) envolve apenas um número finito de operações como adição, subtração, multiplicação, divisão, potenciação a um [expoente](<../powers/>) racional e [extração de raiz](<../radicals/>). As funções algébricas podem ser ainda categorizadas com base na estrutura de suas expressões:

  * [Funções polinomiais](<../polynomial-function/>) são definidas por uma expressão [polinomial](<../polynomials/>) envolvendo potências de \( x \) com coeficientes constantes.
  * Funções racionais são expressas como a [razão de dois polinômios](<../rational-equations/>).
  * Funções irracionais contêm a variável \( x \) sob um [símbolo de raiz](<../radicals/>), como \( \sqrt{x} \).


As funções transcendentes vão além das operações algébricas e incluem expressões que não podem ser escritas usando uma combinação finita de adição, subtração, multiplicação, divisão e extração de raiz. Exemplos comuns são as [funções exponenciais](<../exponential-function/>), as [funções logarítmicas](<../logarithmic-function/>) e as [funções trigonométricas](<../sine-function/>).

## Domínio das principais funções

A seguir, revisaremos os domínios das funções elementares mais comuns. Na prática, porém, muitas funções encontradas em problemas reais são consideravelmente mais intricadas, e seus domínios não podem ser identificados de imediato. Para todas essas situações em que a estrutura da expressão torna a análise menos imediata, remetemos a [este método](<../determining-the-domain-of-a-function/>), que fornece uma maneira sistemática de determinar o domínio de funções mais complexas.


As [funções polinomiais](<../polynomial-function/>) são definidas por expressões da forma:

\[y = a_0 x^n + a_1 x^{n-1} + \dots + a_n \]

onde \( a_0, a_1, \dots, a_n \) são coeficientes reais e \( n \in \mathbb{N} \). O domínio de uma função polinomial é todo o conjunto dos números reais, \( \mathbb{R} \), pois ela não envolve nenhuma operação que possa restringir sua definição. Um exemplo de função polinomial é:

\[y = 2x^3 - 5x^2 + 3x - 1 \]

Essa expressão pode ser vista como uma combinação linear de potências de \( x \), em que cada termo \( a_i x^i \) tem um coeficiente real \( a_i \). Funções polinomiais desse tipo são definidas para todo número real \( x \in \mathbb{R} \), pois nenhuma operação em sua forma impõe qualquer restrição ao domínio.


As [funções racionais](<../rational-functions/>) são expressas na forma:

\[y = \frac{N(x)}{D(x)} \]

onde \( N(x) \) e \( D(x) \) são polinômios. Essas funções são definidas para todos os números reais \( x \) tais que \( D(x) \neq 0 \). O domínio é, portanto, \( \mathbb{R} \) excluindo os valores que anulam o denominador. Um exemplo de função racional é:

\[y = \frac{x^2 - 4}{x - 2} \]

Essa expressão representa a razão de dois polinômios e pode ser interpretada como uma combinação linear de potências de \( x \) tanto no numerador quanto no denominador. Funções racionais desse tipo são definidas para todos os valores reais de \( x \), exceto aqueles que tornam o denominador igual a zero. Neste exemplo, a função não está definida em \( x = 2 \), pois isso anularia o denominador.


As funções irracionais são expressões da forma:

\[y = \sqrt[n]{f(x)} \]

O domínio depende da paridade do índice \( n \). Se \( n \) é par, a função é definida apenas quando \( f(x) \geq 0 \), então o domínio é:

\[{ x \in \mathbb{R} \mid f(x) \geq 0 } \]

Um exemplo de função irracional com índice par é:

\[y = \sqrt{x - 2} \]

Nesse caso, a expressão sob o radical deve ser não negativa, então o domínio é dado por \( x \ge 2 \). A função é, portanto, definida apenas para valores de \( x \) que tornam o radicando \( x - 2 \) maior ou igual a zero. Se \( n \) é ímpar, a função é definida para todo valor no domínio de \( f(x) \). Um exemplo com índice ímpar é:

\[y = \sqrt[3]{x - 2} \]

Aqui, a raiz cúbica é definida para todo valor real de \( x \), pois raízes de índice ímpar também podem ter argumentos negativos. Assim, o domínio da função é todo o conjunto dos números reais, \( \mathbb{R} \).


As [funções logarítmicas](<../logarithmic-function/>) são definidas como:

\[y = \log_a{f(x)} \quad \text{com} \quad a > 0,\; a \ne 1 \]

Elas são definidas apenas quando o argumento do [logaritmo](<../logarithms/>) é estritamente positivo. Portanto, seu domínio é:

\[{x \in \mathbb{R} \mid f(x) > 0 } \]

Um exemplo de função logarítmica é:

\[y = \log_2(x - 1) \]

Essa função é definida apenas quando o argumento do logaritmo, \( x - 1 \), é estritamente positivo. Portanto, o domínio é \( x > 1 \). Para qualquer valor de \( x \) menor ou igual a 1, a expressão torna-se indefinida porque o [logaritmo](<../logarithms/>) de um número não positivo não existe no domínio real. Outro exemplo é:

\[y = \ln(3x + 6) \]

Nesse caso, o argumento \( 3x + 6 \) também deve ser positivo, então o domínio é \( x > -2 \). O mesmo princípio se aplica a todas as funções logarítmicas: o argumento do logaritmo deve ser sempre maior que zero para que a função esteja definida.


As [funções exponenciais](<../exponential-function/>) da forma:

\[y = a^{f(x)} \quad \text{com} \quad a > 0,\; a \ne 1 \]

são definidas para todos os valores no domínio de \( f(x) \). Um exemplo de função exponencial é:

\[y = 2^x \]

Essa função é definida para todo valor real de \( x \), pois a base \( a = 2 \) é positiva e diferente de 1. Seu domínio é, portanto, todo o conjunto dos números reais, \( \mathbb{R} \), enquanto a imagem é estritamente positiva, \( y > 0 \).


As funções exponenciais da forma:

\[y = [f(x)]^{g(x)} \]

são definidas apenas quando a base \( f(x) > 0 \), pois a potenciação com valores reais exige uma base positiva. Portanto, seu domínio é a interseção de:

\[\\{ x \in \mathbb{R} \mid f(x) > 0 \\} \, \cap \, \text{domínio de } g(x) \]


As funções exponenciais da forma:

\[f(x)^{\alpha} \]

onde \( \alpha \in \mathbb{R} \setminus \mathbb{Q} \) são definidas sob as seguintes condições:

\[\\{ x \in \mathbb{R} \mid f(x) \geq 0 \\}, \quad \text{se } \alpha > 0 \] \[\\{ x \in \mathbb{R} \mid f(x) > 0 \\}, \quad \text{se } \alpha < 0 \]

Isso garante que o resultado da expressão permaneça dentro do conjunto dos números reais.


Para as funções trigonométricas, valem os seguintes domínios:

\( y = \sin x, \quad y = \cos x \)  
Domínio: \( \mathbb{R} \)

\( y = \tan x \)  
Domínio: \( \mathbb{R} \setminus \left\lbrace \dfrac{\pi}{2} + k\pi \right\rbrace, \quad k \in \mathbb{Z} \)

\( y = \cot x \)  
Domínio: \( \mathbb{R} \setminus \left\lbrace k\pi \right\rbrace, \quad k \in \mathbb{Z} \)

\( y = \arcsin x, \quad y = \arccos x \)  
Domínio: \( [-1, 1] \)

\( y = \arctan x, \quad y = \text{arccot}\,x \)  
Domínio: \( \mathbb{R} \)

> Entender o domínio de uma função é um passo crucial para resolver equações, inequações e para [analisar funções](<../analyzing-the-graphs-of-functions/>). Na maioria dos casos, identificar o domínio envolve reconhecer algumas situações fundamentais, resumidas a seguir.

## Operações entre funções

Quando duas funções reais estão definidas no mesmo domínio, é possível combiná-las por meio das operações algébricas usuais, obtendo novas funções derivadas das originais. Isso generaliza a aritmética básica dos números reais para o contexto das funções, em que cada operação é aplicada ponto a ponto para todo valor de \( x \) no domínio. Em termos formais, se

\[f : X_1 \subseteq \mathbb{R} \to \mathbb{R} \quad \text{e} \quad g : X_2 \subseteq \mathbb{R} \to \mathbb{R} \]

são duas funções, definimos: \(X = X_1 \cap X_2\) como o domínio comum no qual as seguintes operações podem ser realizadas.


A soma de duas funções \( f \) e \( g \) é definida por:

\[(f + g)(x) = f(x) + g(x) \]

A função resultante associa a cada \( x \in X \) a soma dos valores correspondentes de \( f \) e \( g \).


A diferença de duas funções é dada por:

\[(f - g)(x) = f(x) - g(x) \]


O produto de duas funções é definido como:

\[(f \cdot g)(x) = f(x) \, g(x) \]

A função resultante representa a multiplicação ponto a ponto dos dois valores.


O quociente de duas funções é expresso por

\[\left(\frac{f}{g}\right)(x) = \frac{f(x)}{g(x)} \]

mas é definido apenas para os valores de \( x \in X \) em que \( g(x) \neq 0 \). O domínio dessa função é, portanto, obtido excluindo de \( X \) todos os pontos que anulam o denominador.


A composição de duas funções, escrita \( (g \circ f)(x) = g(f(x)) \), é outra operação fundamental e é tratada em detalhe na página dedicada às [funções compostas](<../composite-functions/>).

Conceito
