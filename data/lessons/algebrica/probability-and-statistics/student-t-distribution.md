> Conteúdo adaptado de [Algebrica](https://algebrica.org/student-t-distribution/), CC BY-NC 4.0

## Introdução à distribuição \(t\) de Student

Na inferência estatística, quando o objetivo é tirar conclusões sobre a média de uma população com distribuição normal, mas a [variância](<../variance/>) é desconhecida e precisa ser estimada a partir da amostra, a [distribuição normal padrão](<../normal-distribution/>) \(\mathcal{N}(x; 0, 1) \) deixa de ser o modelo de referência correto. Nessas situações, utiliza-se a **distribuição \(t\) de Student**, pois ela incorpora a variabilidade adicional introduzida pela estimativa da variância populacional. A [variável aleatória contínua](<../continuous-random-variables/>) \(t\) de Student é definida como:

\[T = \frac{Z}{\sqrt{V/k}} \]

  * \( Z \) é uma variável aleatória normal padrão.
  * \( V \) é uma [variável aleatória qui-quadrado](<../chi-square-distribution/>) com \( k \) graus de liberdade, independente de \( Z \).
  * \( k \) denota os graus de liberdade e determina quão pesadas são as caudas da distribuição.


Para uma variável aleatória \(t\) de Student \( T \) com \( k \) graus de liberdade, a função densidade de probabilidade é:

\[f(t,k) = \frac{\Gamma\left(\frac{k+1}{2}\right)}{\Gamma\left(\frac{k}{2}\right)\sqrt{k\pi}} \left(1 + \frac{t^{2}}{k}\right)^{-\frac{k+1}{2}} \]

Essa expressão mostra como a forma da distribuição depende do parâmetro \( k \). Valores menores de \( k \) produzem caudas mais pesadas, refletindo a incerteza adicional associada à estimativa da variância populacional. Quando \( k \to \infty \), a densidade converge para a distribuição normal padrão \(\mathcal{N}(x; 0, 1). \)

![](/diagrams/algebrica/student-t-distribution.png)

##### O gráfico destaca visualmente como as curvas \(t\) se estreitam gradualmente em torno do centro à medida que os graus de liberdade aumentam, ilustrando a transição suave de uma distribuição de caudas mais pesadas para a conhecida forma de sino do modelo normal.

  * A área total sob a curva é igual a 1. Isso significa que a [integral](<../definite-integrals/>) de sua função densidade de probabilidade ao longo de toda a reta real, de \(-\infty\) a \(+\infty\), é igual a 1.

  * A curva é [simétrica](<../even-and-odd-functions/>) em torno da [média](<../introduction-to-the-mean/>) 0. Como a distribuição \(t\) de Student é centrada em zero e é simétrica, metade da probabilidade total está de cada lado da origem.

  * A curva tem dois [pontos de inflexão](<../maximum-minimum-and-inflection-points/>), cuja localização depende dos graus de liberdade \(k\). Para \(k\) pequeno, os pontos de inflexão ficam mais distantes do centro, refletindo as caudas mais pesadas; à medida que \(k\) aumenta, eles se aproximam de 0, aproximando-se dos da curva normal padrão.

  * A curva é [assintótica](<../algebrica.org/asymptotes/>) ao eixo x. À medida que \(t\) se afasta do centro, a densidade de probabilidade se aproxima de (0), mas mais lentamente do que a distribuição normal quando \(k\) é pequeno, devido às suas caudas mais pesadas.


## Características principais

  * \[\text{1. } \quad f(t; k) = \frac{\Gamma\left(\frac{k+1}{2}\right)} {\Gamma\left(\frac{k}{2}\right)\sqrt{k\pi}} \left(1 + \frac{t^{2}}{k}\right)^{-\frac{k+1}{2}} \]

  * \[\text{2. } \quad \mu = E(T) = 0 \quad \text{for } k > 1 \]

  * \[\text{3. } \quad \sigma^{2} = \mathrm{Var}(T) = \frac{k}{k-2} \quad \text{for } k > 2 \]


##### Cada expressão resume uma propriedade fundamental da distribuição \(t\) de Student, cujo centro é fixado em zero, enquanto sua dispersão e o comportamento das caudas dependem inteiramente dos graus de liberdade \(k\).

A média e a variância da distribuição \(t\) de Student existem apenas quando as integrais que as definem convergem. Para \(k \le 1\) a integral da média diverge, e para \(k \le 2\) a integral da variância diverge, porque a distribuição tem caudas pesadas, ou seja, a densidade diminui tão lentamente que observações distantes do centro contribuem o suficiente para tornar a integral infinita.

## Simetria da distribuição \(t\) de Student

A distribuição \(t\) de Student é simétrica em torno de zero, e essa propriedade estrutural tem consequências importantes para a interpretação de seus valores críticos. Como os lados esquerdo e direito da curva são imagens espelhadas um do outro, toda probabilidade localizada em uma cauda corresponde a uma probabilidade igual na cauda oposta. Essa simetria pode ser expressa pela relação

\[t_{1-\alpha} = -\,t_{\alpha} \]

que afirma que o valor \(t\) que deixa uma área de \(1 - \alpha\) na cauda direita é simplesmente o negativo do valor \(t\) que deixa uma área de \(\alpha\) nessa mesma cauda. De modo equivalente, o [quantil](<../median/>) à esquerda que captura a probabilidade \(\alpha\) está posicionado na mesma altura que seu correspondente na cauda direita, mas refletido em relação ao eixo vertical.

![](/diagrams/algebrica/student-t-distribution-2.png)

Supondo que a área à esquerda de \( t_{1-\alpha} \) seja aproximadamente 12%, a área à direita de \( t_{\alpha} \) é aproximadamente a mesma, cerca de 12%. Tomadas em conjunto, as duas caudas representam cerca de 24% da área total sob a curva.

##### Visualmente, o gráfico da densidade \(t\) torna esse comportamento imediato: a curva desce de seu pico em zero de maneira perfeitamente equilibrada, e as áreas sombreadas das caudas coincidem tanto em forma quanto em magnitude.


Ao calcular áreas sob a distribuição \(t\) de Student, o procedimento é semelhante ao usado para outras distribuições contínuas. Da mesma forma que a distribuição normal padrão se apoia em [tabelas z](<../standard-normal-z-table/>) para reportar probabilidades acumuladas e valores críticos, a distribuição \(t\) utiliza tabelas t dedicadas. Essas tabelas listam os valores críticos associados a áreas específicas de cauda, mas também levam em conta os graus de liberdade \( k \), que determinam a forma exata da distribuição.

A ideia é a mesma do caso normal: as tabelas z permitem encontrar tanto a probabilidade \( P(Z < z) \) quanto o valor z correspondente a uma área escolhida. As tabelas t servem ao mesmo propósito para a distribuição \(t\), com a única diferença de que cada linha corresponde a um valor diferente de \( k \). Como a distribuição muda com \( k \), os valores críticos também mudam.

##### Na prática, ambas as tabelas oferecem uma maneira conveniente de obter probabilidades e quantis sem realizar a integral da função densidade, com as tabelas t estendendo a lógica das tabelas z para situações em que a variância precisa ser estimada a partir da amostra.

## Exemplo 1

Suponha que queremos determinar o valor da estatística \(t\) com \( k = 12 \) graus de liberdade que deixa uma área de 0,01 na cauda esquerda da distribuição. Como a distribuição \(t\) de Student é simétrica em torno de zero, o valor \(t\) que deixa uma área de 0,01 na cauda esquerda corresponde ao negativo do valor \(t\) que deixa uma área de 0,01 na cauda direita. Em termos de quantis, isso significa:

\[t_{0{,}99} = -\,t_{0{,}01} \]

Para encontrar o valor necessário, usamos a tabela T e procuramos a linha correspondente a \( k = 12 \) e a coluna para uma probabilidade de cauda de 0,01. A interseção é mostrada abaixo:

\(k\)| 0,10| 0,05| 0,025| 0,01| …  
---|---|---|---|---|---  
10| 1,372| 1,812| 2,228| 2,764| …  
11| 1,363| 1,796| 2,201| 2,718| …  
12| 1,356| 1,782| 2,179| **2,681**|  …  
13| 1,350| 1,771| 2,160| 2,650| …  
…| …| …| …| …| …  
  
Da tabela obtemos:

\[-t_{0{,}01} = -2{,}681 \]

Assim, o valor \(t\) que deixa 1% da probabilidade total no lado esquerdo da distribuição é: \(t_{0{,}99} = 2{,}681\).

## Nota sobre probabilidades de cauda

Como a distribuição \(t\) de Student é simétrica em torno de zero, a probabilidade contida nas duas caudas é simplesmente o dobro da probabilidade em uma cauda. No exemplo 1, a área da cauda direita é 0,01, e a área da cauda esquerda é a mesma. Portanto, a probabilidade total fora do [intervalo](<../intervals/>) \([-t_{0{,}99}; t_{0{,}99}]\) é:

\[2 \times 0{,}01 = 0{,}02 \]

Consequentemente, a área central entre \(-t_{0{,}99}\) e \(t_{0{,}99}\) é igual a:

\[1 - 0{,}02 = 0{,}98 \]

Isso ilustra como valores críticos de uma única cauda permitem determinar tanto a probabilidade da cauda quanto a probabilidade central correspondente sob a distribuição \(t\).
