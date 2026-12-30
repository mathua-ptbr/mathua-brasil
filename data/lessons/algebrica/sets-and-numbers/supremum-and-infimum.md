# Supremo e ínfimo


## O axioma da completude

Embora os números reais sejam frequentemente introduzidos por meio de suas propriedades algébricas, a distinção essencial entre \( \mathbb{R} \) e \( \mathbb{Q} \) está em sua estrutura de ordem, particularmente em uma propriedade única dessa ordem. Especificamente, todo subconjunto não vazio de \( \mathbb{R} \) que é limitado superiormente possui uma menor cota superior que permanece em \( \mathbb{R} \). Essa propriedade é conhecida como axioma da completude e serve como característica fundamental da reta real. As noções de supremo e ínfimo fornecem meios práticos de aplicar esse axioma.

## Cotas superiores e inferiores

Considere um conjunto não vazio \( A \subseteq \mathbb{R} \). Um número real \( M \) é definido como cota superior de \( A \) se:

\[ a \leq M \quad \forall \\, a \in A \]

Se tal número existe, o conjunto \( A \) é limitado superiormente. De modo semelhante, um número real \( m \) é cota inferior de \( A \) se:

\[ a \geq m \quad \forall \\, a \in A \]

Nesse caso, \( A \) é limitado inferiormente. Um conjunto é considerado limitado se for limitado superiormente e inferiormente, isto é, se existir \( K > 0 \) tal que:

\[ |a| \leq K \quad \forall \\, a \in A \]

As cotas superiores, quando existem, em geral não são únicas. Por exemplo, se \( M \) é cota superior de \( A \), então \( M + 1 \) e \( M + 100 \) também são cotas superiores. O mesmo vale, simetricamente, para as cotas inferiores. Se \( m \) é cota inferior de \( A \), então \( m - 1 \) também é. A menor cota superior é chamada de supremo, e a maior cota inferior é chamada de ínfimo.

![Img. 1](svg/supremum-and-infimum-1.svg)

+ Se \( A \) é não vazio, mas não é limitado superiormente, o supremo é convencionalmente definido como \(\sup A = +\infty \).

+ Se \( A \) não é limitado inferiormente, o ínfimo é definido como \( \inf A = -\infty \).

+ Para o conjunto vazio, empregam-se as convenções \( \sup \emptyset = -\infty \) e \( \inf \emptyset = +\infty \).
## Supremo

Considere um subconjunto não vazio \( A \subseteq \mathbb{R} \) que é limitado superiormente. O supremo de \( A \), denotado \( \sup A \), é definido como sua menor cota superior. Um número real \( s \) é igual a \( \sup A \) se, e somente se, ambas as condições a seguir forem satisfeitas. A primeira condição diz que \( s \) é cota superior de \( A \):
\[ a \leq s \quad \forall \\, a \in A \]

A segunda condição garante que qualquer número estritamente menor que \( s \) é ultrapassado por algum elemento de \( A \):
\[ \forall \\; \varepsilon > 0 \quad \exists \\, a \in A : a > s - \varepsilon \]

Juntas, essas condições determinam \( s \). Pode existir apenas uma menor cota superior. Se tanto \( s \) quanto \( s' \) satisfazem a definição, então temos:

\[ s \leq s' \\, \wedge \\, s' \leq s \\, \to s = s' \]

Uma caracterização equivalente afirma que \( s = \sup A \) se, e somente se, \( s \) é cota superior de \( A \) e existe uma sequência \( (a_n) \subseteq A \) tal que \( a_n \to s \).

> O axioma da completude garante que \( \sup A \) existe em \( \mathbb{R} \) sempre que \( A \) é não vazio e limitado superiormente. Essa propriedade não vale em \( \mathbb{Q} \). Por exemplo, o conjunto \( \{q \in \mathbb{Q} : q^2 < 2\} \) é limitado superiormente em \( \mathbb{Q} \), mas sua menor cota superior é \( \sqrt{2} \), que não é um número racional. Nesse caso, o supremo existe, mas não pertence ao espaço. Tal situação não pode ocorrer em \( \mathbb{R} \).

## Ínfimo

Considere um subconjunto não vazio \( A \subseteq \mathbb{R} \) que é limitado inferiormente. O ínfimo de \( A \), denotado \( \inf A \), é definido como sua maior cota inferior. Um número real \( i \) é igual a \( \inf A \) se, e somente se, ambas as condições a seguir forem satisfeitas. A primeira condição diz que \( i \) é cota inferior de \( A \):

\[ a \geq i \quad \forall \\, a \in A \]

A segunda condição garante que qualquer número estritamente maior que \( i \) é precedido por algum elemento de \( A \):

\[ \forall \\; \varepsilon > 0 \quad \exists \\, a \in A : a < i + \varepsilon \]

Juntas, essas condições determinam \( i \) de forma única. Pode existir apenas uma maior cota inferior. Se tanto \( i \) quanto \( i' \) satisfazem a definição, então temos

\[ i \geq i' \\, \wedge \\, i' \geq i \\, \to i = i' \]

Uma caracterização equivalente afirma que \( i = \inf A \) se, e somente se, \( i \) é cota inferior de \( A \) e existe uma sequência \( (a_n) \subseteq A \) tal que \( a_n \to i \).

## Supremo e máximo, ínfimo e mínimo

A relação entre supremo e máximo, bem como entre ínfimo e mínimo, é frequentemente mal compreendida. O máximo de um conjunto \( A \) é definido como um elemento de \( A \) que é maior ou igual a todos os outros elementos. Quando existe um máximo, temos:

\[ \max A = \sup A \]

O supremo não pertence necessariamente ao conjunto \( A \). Por exemplo, considere \( A = (0, 1) \). Todo elemento de \( A \) é estritamente menor que 1, logo \( \sup A = 1 \). Como \( 1 \notin A \), o conjunto \( A \) não possui máximo. O número 1 serve como menor cota superior, mas não é um elemento de \( A \). De modo semelhante, \( \inf A = 0 \), mas \( 0 \notin A \), então \( A \) não possui mínimo. Em contrapartida, para \( B = [0,1] \) temos:

\[ \sup B = \max B = 1 \qquad \inf B = \min B = 0 \]

pois os pontos de fronteira estão incluídos no conjunto.

![Img. 2](svg/supremum-and-infimum-2.svg)


Em geral, vale o seguinte:

\[ \max A \text{ existe} \to \max A = \sup A \]
\[ \min A \text{ existe} \to \min A = \inf A \]

A recíproca não vale em geral. Se uma função de fato atinge seu supremo é uma questão não trivial. O teorema de Weierstrass fornece uma condição suficiente: se uma função é contínua em um intervalo fechado e limitado, então o supremo e o ínfimo são atingidos, e o máximo e o mínimo existem. Fora dessas condições, a questão deve ser examinada caso a caso.

## Supremo e ínfimo de funções

Os conceitos de supremo e ínfimo se estendem naturalmente a funções. Para uma função \( f : D \to \mathbb{R} \), o supremo de \( f \) sobre \( D \) é definido como o supremo de sua imagem:

\[ \sup_{x \in D} f(x) = \sup \{ f(x) : x \in D \} \]

De modo semelhante, o ínfimo é definido como:

\[ \inf_{x \in D} f(x) = \inf \{ f(x) : x \in D \} \]

Essas quantidades representam a menor cota superior e a maior cota inferior dos valores assumidos por \( f \), sem exigir que essas cotas sejam de fato atingidas.

+ Um número real \( s \) é igual a \( \sup_{x \in D} f(x) \) se, e somente se, \( f(x) \leq s \) para todo \( x \in D \), e para todo \( \varepsilon > 0 \), existe \( x \in D \) tal que \( f(x) > s - \varepsilon \).

+ Simetricamente, um número real \( i \) é igual a \( \inf_{x \in D} f(x) \) se, e somente se, \( f(x) \geq i \) para todo \( x \in D \), e para todo \( \varepsilon > 0 \), existe \( x \in D \) tal que \( f(x) < i + \varepsilon \).

O supremo e o ínfimo de uma função não são necessariamente atingidos. Por exemplo, para \( f(x) = x \) definida no intervalo aberto \( (0, 1) \), \( \sup_{x \in (0,1)} f(x) = 1 \), mas não existe \( x \in (0, 1) \) tal que \( f(x) = 1 \). Se o supremo é atingido em algum ponto \( x_0 \in D \), ou seja, \( f(x_0) = \sup_{x \in D} f(x) \), ele coincide com o máximo de \( f \) sobre \( D \). A mesma relação vale entre o ínfimo e o mínimo.

> As definições de supremo e ínfimo para uma função levam a considerar sua distinção em relação aos valores máximo e mínimo. Supremo e ínfimo representam cotas que a função pode se aproximar, mas não necessariamente atingir, enquanto máximo e mínimo se referem a valores que a função de fato alcança em pontos específicos de \( D \).

## A propriedade de aproximação

A caracterização em \( \varepsilon \) do supremo e do ínfimo é mais do que um detalhe de definição; é a forma na qual esses conceitos aparecem com mais frequência em demonstrações. Essa caracterização é frequentemente apresentada como uma propriedade independente. Se \( s = \sup A \), então para todo \( \varepsilon > 0 \) existe um elemento \( a \in A \) tal que

\[ s - \varepsilon < a \leq s \]

De modo equivalente, nenhum número estritamente menor que \( s \) serve como cota superior para \( A \). O enunciado análogo vale para o ínfimo: se \( i = \inf A \), então para todo \( \varepsilon > 0 \) existe \( a \in A \) tal que:

\[ i \leq a < i + \varepsilon. \]

Essa propriedade é usada em toda a análise sempre que se precisa extrair elementos de um conjunto arbitrariamente próximos de seu supremo ou ínfimo, e aparece naturalmente em argumentos de existência, como a demonstração do teorema de Bolzano-Weierstrass e a construção da integral de Riemann.
