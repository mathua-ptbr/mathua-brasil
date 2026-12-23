> Conteúdo adaptado de [Algebrica](https://algebrica.org/discrete-random-variables/), CC BY-NC 4.0

## Definição de uma variável aleatória discreta

Uma **variável aleatória discreta** é uma função que associa um número real a cada elemento de um espaço amostral discreto. Em outras palavras, ela mapeia os resultados possíveis de um experimento aleatório para valores numéricos que podem ser analisados estatisticamente. Formalmente, uma variável aleatória discreta é uma função:

\[X : \Omega \rightarrow \mathbb{R} \]

em que \(\Omega\) é um espaço amostral discreto.

##### Quando o espaço amostral é contínuo, composto por infinitos resultados infinitesimalmente próximos, falamos de [variáveis aleatórias contínuas](<../continuous-random-variables/>).


Para ilustrar o conceito de forma simples, considere um experimento em que um único dado é lançado duas vezes, e seja a variável aleatória \(X\) o número de vezes que sai a face seis. Os valores possíveis de \(X\) são 0, 1 e 2, em que 0 significa que nenhum seis aparece nos dois lançamentos, 1 significa que exatamente um seis aparece e 2 significa que os dois lançamentos mostram seis.

\(x\)| 0| 1| 2  
---|---|---|---  
\[f(x)\]| \[\frac{25}{36}\]| \[\frac{10}{36}\]| \[\frac{1}{36}\]  
  
em que \(x\) representa os resultados possíveis da variável aleatória \(X\) e \(f(x)\) representa a probabilidade associada a cada resultado. As probabilidades satisfazem:

\[\sum f(x) = 1 \]

Isso é consistente com a lei da probabilidade total, que afirma que a soma das probabilidades de todos os resultados mutuamente exclusivos de uma variável aleatória deve ser igual a 1. Isso garante que a distribuição de probabilidade contemple todos os eventos possíveis do experimento.


Como os cálculos de probabilidade podem ser complicados no início, a seguir mostramos como os valores de \(f(x)\) para 0, 1 e 2 são obtidos.

\[\begin{aligned} P(X = 0) &= \left(\frac{5}{6}\right)^2 = \frac{25}{36} \\\\[1em] P(X = 1) &= 2 \cdot \frac{1}{6} \cdot \frac{5}{6} = \frac{10}{36} \\\\[1em] P(X = 2) &= \left(\frac{1}{6}\right)^2 = \frac{1}{36} \end{aligned} \]

  * No caso de \(x = 0\), os dois dados mostram números diferentes de seis. Como a probabilidade de não sair seis em um único lançamento é \(\tfrac{5}{6}\), a probabilidade de isso acontecer duas vezes seguidas é \(\left(\tfrac{5}{6}\right)^2\).
  * No caso de \(x = 1\), exatamente um seis aparece nos dois lançamentos. Há duas maneiras possíveis de isso acontecer: o primeiro dado mostra seis e o segundo não,  
ou o primeiro não mostra seis e o segundo mostra. Cada evento tem probabilidade \(\tfrac{1}{6} \cdot \tfrac{5}{6}\), então a probabilidade total é \(2 \cdot \tfrac{1}{6} \cdot \tfrac{5}{6}\).
  * Por fim, no caso de \(x = 2\), os dois dados mostram seis. Como a probabilidade de sair seis em um único dado é \(\tfrac{1}{6}\), a probabilidade de isso ocorrer duas vezes seguidas é \(\left(\tfrac{1}{6}\right)^2\).


## Distribuição de probabilidade discreta

Uma variável aleatória discreta tem certa probabilidade de assumir cada um de seus valores possíveis.  
Essa probabilidade é descrita por uma função \(f(x)\), chamada de função de probabilidade ou **distribuição de probabilidade discreta**. Para tal distribuição, as seguintes condições devem valer:

\[\begin{aligned} & f(x) \ge 0 \\\\[8pt] & \sum_x f(x) = 1 \\\\[5pt] & P(X = x) = f(x) \end{aligned} \]

Essas condições garantem que todas as probabilidades sejam não negativas, que seu total seja igual a um  
e que a probabilidade de um valor específico \(x\) seja exatamente dada pelo \(f(x)\) correspondente.


Ao lidar com uma variável aleatória discreta \(X\), muitas vezes é útil descrever a probabilidade de que \(X\) assuma um valor até certo limite (x). Isso leva à definição da **função de distribuição acumulada**, denotada por \(F(x)\):

\[F(x) = P(X \le x) = \sum_{t \le x} f(t) \]

A função \(F(x)\) expressa a probabilidade total acumulada até \(x\). Ela é definida para todos os valores reais de \(x\) e aumenta passo a passo à medida que nova massa de probabilidade é adicionada. Por ser cumulativa por natureza, \(F(x)\) é sempre não decrescente e nunca ultrapassa 1. Para ilustrar melhor o conceito, voltemos ao exemplo do lançamento de dois dados e mostremos como a função de distribuição acumulada é construída. A variável aleatória \(X\) representa o número de vezes que sai a face seis. Sua função de probabilidade é:

\(x\)| 0| 1| 2  
---|---|---|---  
\[f(x)\]| \[\frac{25}{36}\]| \[\frac{10}{36}\]| \[\frac{1}{36}\]  
  
A função de distribuição acumulada (F(x)) é obtida somando as probabilidades  
até cada valor de \(x\):

\(x\)| 0| 1| 2  
---|---|---|---  
\[F(x)\]| \[\frac{25}{36}\]| \[\frac{35}{36}\]| \[1\]  
  
De fato, temos:

\[\begin{aligned} F(0) &= P(X \le 0) = f(0) = \tfrac{25}{36} \\\\[6pt] F(1) &= P(X \le 1) = f(0) + f(1) = \tfrac{25}{36} + \tfrac{10}{36} = \tfrac{35}{36} \\\\[6pt] F(2) &= P(X \le 2) = f(0) + f(1) + f(2) = 1 \end{aligned} \]

A função \(F(x)\) mostra como a probabilidade se acumula à medida que \(x\) aumenta. Ela começa em \(\tfrac{25}{36}\) quando nenhum seis é obtido e chega a 1 quando todos os resultados possíveis foram incluídos.

## Distribuições de probabilidade conjuntas

Nos casos em que o espaço amostral é multidimensional, ou seja, cada resultado depende de duas ou mais variáveis aleatórias, as probabilidades correspondentes são descritas por **distribuições de probabilidade conjuntas** para variáveis aleatórias discretas. Em alguns experimentos, duas variáveis aleatórias discretas podem ocorrer juntas, cada uma assumindo valores específicos dentro do mesmo resultado. A probabilidade dessa ocorrência combinada é descrita por uma função \(f(x, y)\), que associa uma probabilidade a cada par possível \((x, y)\). Temos:

\[f(x, y) = P(X = x; \quad Y = y) \]

Essa função expressa a probabilidade de que \(X\) assuma o valor \(x\) enquanto, ao mesmo tempo, \(Y\) assume o valor \(y\). Para distribuições de probabilidade conjuntas, as seguintes condições devem valer:

\[\begin{aligned} & f(x, y) \ge 0 \quad \forall \ (x, y) \\\\[8pt] & \sum_x \sum_y f(x, y) = 1 \\\\[5pt] & P(X = x; \ Y = y) = f(x, y) \end{aligned} \]

Essas condições afirmam que todas as probabilidades são não negativas, que sua soma total sobre todos os pares possíveis \((x, y)\) é igual a um e que cada probabilidade conjunta \(P(X = x, Y = y)\) é representada pelo valor de \(f(x, y)\).

## Exemplo 1

Para ilustrar melhor o conceito de distribuição de probabilidade conjunta para variáveis aleatórias discretas, considere o seguinte exemplo simples. Considere uma pequena caixa contendo 4 bolas, 2 brancas e 2 pretas. Duas bolas são retiradas ao acaso sem reposição. Seja:

  * \(X\) = o número de bolas pretas retiradas
  * \(Y\) = o número de bolas brancas retiradas


Os pares possíveis \((x, y)\) representam todas as combinações de bolas pretas e brancas que podem ser retiradas. Como apenas duas bolas são extraídas, \(x + y = 2\), e os pares possíveis são:

\[(0, 2),\ (1, 1),\ (2, 0) \]

A distribuição de probabilidade conjunta \(f(x, y)\) é dada por:

\[f(x, y) = \frac{\binom{2}{x}\binom{2}{y}}{\binom{4}{2}} \]

Representando os valores assumidos por cada par \((x, y)\), obtemos a seguinte tabela que mostra a distribuição de probabilidade conjunta \(f(x, y)\):

\[\begin{array}{c|ccc|c} f(x, y) & 0 & 1 & 2 & \text{Totais} \\\\[6pt] \hline 0 & \frac{0}{6} & \frac{0}{6} & \frac{1}{6} & \frac{1}{6} \\\\[6pt] 1 & \frac{0}{6} & \frac{4}{6} & \frac{0}{6} & \frac{4}{6} \\\\[6pt] 2 & \frac{1}{6} & \frac{0}{6} & \frac{0}{6} & \frac{1}{6} \\\\[6pt] \hline \text{Totais} & \tfrac{1}{6} & \tfrac{4}{6} & \tfrac{1}{6} & 1 \end{array} \]

Este exemplo ajuda a visualizar como as probabilidades podem ser distribuídas entre duas variáveis aleatórias discretas. Cada célula da tabela representa a probabilidade de uma combinação específica de bolas pretas e brancas ser retirada. Somando ao longo das linhas e colunas, obtemos as probabilidades marginais de \(X\) e \(Y\), confirmando que a probabilidade total de todos os resultados possíveis é igual a um.

##### É uma maneira simples, porém eficaz, de entender como as distribuições conjuntas organizam e relacionam probabilidades em um sistema de duas variáveis.
