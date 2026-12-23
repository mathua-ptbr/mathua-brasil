> Conteúdo adaptado de [Algebrica](https://algebrica.org/introduction-to-the-mean/), CC BY-NC 4.0

## O comportamento central de uma distribuição de dados

A média está entre as ferramentas mais fundamentais da estatística para descrever o comportamento central de uma distribuição de dados. Ela condensa um conjunto de observações em um único valor informativo que reflete o nível típico em torno do qual os dados se distribuem. Ao resumir o ponto de equilíbrio de um conjunto de dados, a média ajuda a revelar sua tendência geral e sustenta muitos métodos de análise descritiva e inferencial.


Uma formulação geral da média foi proposta por Oscar Chisini em 1929. Segundo sua definição, a média de um conjunto de valores numéricos é o valor \( M \) que, quando substituído por cada observação em uma [função](<../functions>) simétrica \( F \), deixa o resultado global inalterado:

\[F(x_1, x_2, \dots, x_n) = F(M, M, \dots, M) \]

##### Uma função é simétrica se a ordem dos dados não importa; a função depende apenas dos próprios valores, e não de como eles estão dispostos.

Essa definição abstrata unifica os diferentes tipos de médias, como a [média aritmética](<../arithmetic-mean>), a [média geométrica](<../geometric-mean>) e a [média harmônica](<../harmonic-mean>), dentro de um único arcabouço conceitual. Cada média específica pode ser obtida escolhendo-se uma função particular \( F \) que represente a relação entre os valores dos dados. Se a função \( F \) for escolhida como a soma de todos os valores dos dados, isto é:

\[F(x_1, x_2, \dots, x_n) = x_1 + x_2 + \dots + x_n \]

então a expressão geral se torna:

\[x_1 + x_2 + \dots + x_n = nM \]

A partir dessa relação obtemos a fórmula da [média aritmética](<../arithmetic-mean>):

\[M = \frac{x_1 + x_2 + \dots + x_n}{n} = \frac{1}{n} \sum_{i=1}^{n} x_i \]

## A média como o erro mínimo de substituição

Outra definição influente da média foi introduzida por Abraham Wald, que associou o conceito de média à ideia de erro de substituição. Segundo essa abordagem, a média é o valor que minimiza o erro total produzido quando todos os pontos de dados de um conjunto são substituídos por um único número representativo. Em essência, ela identifica o ponto que produz a menor discrepância possível entre os valores observados e seu substituto comum. Matematicamente, isso pode ser expresso como:

\[M = \arg\min_{\mu} \sum_{i=1}^{n} (x_i - \mu)^2 \]

O valor \( \mu \) que minimiza essa expressão corresponde à média aritmética, que equilibra os desvios quadráticos dos dados.

## Média de Hölder

A média de Hölder, também conhecida como média de potência ou média generalizada, define uma família de médias que inclui a média aritmética, a geométrica e a harmônica como casos especiais. Ela é definida para valores positivos \( x_1, x_2, \dots, x_n \) como:

\[M_s = \left( \frac{1}{n} \sum_{i=1}^{n} x_i^s \right)^{\frac{1}{s}} \]

Para diferentes valores de \( s \), a média de Hölder reproduz as principais médias clássicas.

  * Para \( s = 1 \) ela corresponde à média aritmética.
  * Para \( s = 0 \) ela se torna a média geométrica.
  * Para \( s = -1 \) ela fornece a média harmônica.
  * Para \( s = 2 \) ela representa a média quadrática.


## Lista das principais médias

  * \[\text{1. } \quad M_1 = \frac{1}{n} \sum_{i=1}^{n} x_i\] [mais](<../arithmetic-mean>)

  * \[\text{2. } \quad M_1 = \frac{\sum_{i=1}^{n} w_i x_i}{\sum_{i=1}^{n} w_i} \] [mais](<../arithmetic-mean>)

  * \[\text{3. } \quad M_0 = \left( \prod_{i=1}^{n} x_i \right)^{\frac{1}{n}} \] [mais](<../geometric-mean>)

  * \[\text{4. } \quad M_0 = \left( \prod_{i=1}^{n} x_i^{w_i} \right)^{\frac{1}{\sum_{i=1}^{n} w_i}} \] [mais](<../geometric-mean>)

  * \[\text{5. } \quad M_{-1} = \frac{n}{\sum_{i=1}^{n} \frac{1}{x_i}}\] [mais](<../harmonic-mean>)

  * \[\text{6. } \quad M_2 = \left( \frac{1}{n} \sum_{i=1}^{n} x_i^2 \right)^{\frac{1}{2}} \] [mais](<../root-mean-square>)


##### Cada fórmula representa uma maneira específica de resumir um conjunto de dados, dependendo de como os valores individuais contribuem para o resultado final. Embora todas as médias descrevam a tendência central, sua interpretação varia conforme a operação matemática que as define.

## Quando usar cada média

  * [Média aritmética](<../arithmetic-mean>) (\(M_1\)): usada quando os valores se combinam de forma aditiva, como em totais de quantidades como renda, comprimento ou temperatura. Ela expressa o ponto de equilíbrio de um conjunto de dados, em que cada observação contribui igualmente para o resultado.

  * [Média aritmética ponderada](<../arithmetic-mean>) (\(M_1\) ponderada): aplicada quando alguns pontos de dados têm mais relevância ou ocorrem com mais frequência do que outros. Cada observação é multiplicada por um peso que reflete sua importância antes de se calcular a média.

  * [Média geométrica](<../geometric-mean>) (\(M_0\)): adequada para quantidades que se combinam de forma multiplicativa, como fatores de crescimento, retornos ou índices. Ela descreve a taxa de variação representativa ao longo do tempo, mostrando como os valores variam proporcionalmente.

  * [Média geométrica ponderada](<../geometric-mean>) (\(M_0\) ponderada): usada quando dados multiplicativos têm diferentes níveis de importância. Comum em finanças ou análise de desempenho, em que certos elementos influenciam o resultado mais do que outros.

  * [Média harmônica](<../harmonic-mean>) (\(M_{-1}\)): apropriada para calcular a média de taxas, velocidades ou razões em que valores menores devem pesar mais. Ela reflete a taxa média verdadeira quando a distância, a quantidade ou a carga de trabalho total permanece constante.

  * [Média quadrática](<../root-mean-square>) (\(M_2\)): escolhida quando os valores se combinam de forma quadrática, como no caso de tensões, acelerações ou potência. Ela destaca a magnitude efetiva dos dados ao dar maior influência às variações maiores.


## Média ou valor esperado de uma variável aleatória

No caso de [variáveis aleatórias discretas](<../discrete-random-variables>), a média ou [valor esperado](<../mean-or-expected-value-of-a-random-variable/>) é calculada como a soma de todos os valores possíveis de \(X\) ponderados por suas probabilidades:

\[\mu = E(X) = \sum_x x f(x) \]

No caso de [variáveis aleatórias contínuas](<../continuous-random-variables>), a média é obtida integrando-se cada valor possível de \(X\) ponderado por sua densidade de probabilidade ao longo de todo o intervalo:

\[\mu = E(X) = \int_{-\infty}^{+\infty} x f(x)dx \]

##### Ambas as formas expressam a mesma ideia subjacente: a média reflete onde os valores de uma variável aleatória tendem a se concentrar. No caso discreto, ela é encontrada somando-se todos os resultados possíveis, enquanto no caso contínuo o mesmo princípio se estende de forma contínua por meio da integração.

## Média de uma distribuição amostral

A [média amostral](<../sampling-distributions/>) representa o valor médio das observações em uma amostra extraída de uma população e serve como estimativa da média populacional. Ela é definida como

\[\overline{X} = \frac{1}{n} \sum_{i=1}^{n} X_i \]

em que \( \overline{X} \) é a média amostral, \( n \) é o tamanho da amostra e \( X_i \) representa o valor da \( i \)-ésima observação na amostra.
