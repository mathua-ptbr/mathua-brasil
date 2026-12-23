> Conteúdo adaptado de [Algebrica](https://algebrica.org/median/), CC BY-NC 4.0

## A posição central em uma distribuição de dados

A mediana é uma medida fundamental de tendência central usada para descrever o valor típico dentro de um conjunto de dados. Enquanto a [média](<../introduction-to-the-mean>) expressa o equilíbrio numérico de todos os valores, a mediana concentra-se na posição: ela identifica o valor que divide os dados ordenados em dois grupos de tamanhos iguais. Metade das observações fica abaixo da mediana e metade fica acima dela. Como depende apenas da ordenação relativa dos dados, a mediana permanece estável na presença de valores extremos. Isso a torna especialmente útil quando a distribuição é assimétrica ou quando valores atípicos distorceriam a [média aritmética](<../arithmetic-mean>).


Uma definição formal da mediana pode ser expressa da seguinte forma: sejam \( n \) observações numéricas organizadas em ordem crescente:

\[x_{1} \leq x_{2} \leq \dots \leq x_{n} \]

Se \( n \) for ímpar, a mediana corresponde ao elemento central da sequência:

\[\tilde{M} = x_{\left(\frac{n+1}{2}\right)} \]

Se \( n \) for par, ela é definida como a média dos dois valores centrais:

\[\tilde{M} = \frac{x_{\left(\frac{n}{2}\right)} + x_{\left(\frac{n}{2}+1\right)}}{2} \]

##### Essa definição garante que o número de dados menores que a mediana seja igual ao número de dados maiores, proporcionando uma partição perfeitamente equilibrada do conjunto de dados.

## Exemplo 1

Para ilustrar como a mediana é calculada quando o número de observações é ímpar, vejamos um exemplo simples que mostra os salários mensais de sete funcionários que trabalham na mesma empresa:

Funcionário \(x_i\)| Salário (R$)  
---|---  
\(x_1\)| 1.200  
\(x_2\)| 1.300  
\(x_3\)| 1.400  
\(x_4\)| 1.500  
\(x_5\)| 3.000  
\(x_6\)| 3.200  
\(x_7\)| 4.000  
  
Como há \( n = 7 \) observações, a mediana é o valor que ocupa a posição central:

\[\tilde{M} = x_{\left(\frac{n+1}{2}\right)} = x_{4} \]

O quarto valor da lista ordenada é 1.500, então a mediana é \(\tilde{M} = 1.500\).

##### Isso significa que metade dos funcionários ganha menos de R$ 1.500, e a outra metade ganha mais.

## Uma definição da mediana baseada em distâncias

A mediana pode ser descrita como o ponto que minimiza o desvio absoluto total de todas as observações:

\[\tilde{M} = \arg \min_{m} \sum_{i=1}^{n} |x_i - m| \]

onde \(|x_i - m|\) é a soma dos desvios absolutos. Essa propriedade enfatiza que a mediana identifica o valor que melhor captura a localização central de uma distribuição quando o equilíbrio é definido em termos de distâncias em vez de médias. Como é menos afetada por valores extremos, a mediana costuma ser preferida quando os dados são assimétricos ou contêm valores atípicos.


Vamos aplicar essa propriedade aos dados do Exemplo 1, em que os salários (em reais) são:

\[1200,\ 1300,\ 1400,\ 1500,\ 3000,\ 3200,\ 4000 \]

Calculamos o desvio absoluto total para vários valores possíveis de \( m \).

Para \(m= 1200\) temos \(\sum_{i=1}^{n} |x_i - m|\): \[\begin{aligned} &= |1200 - 1200| + \\\ &+ |1300 - 1200| \\\ &+ |1400 - 1200| \\\ &+ |1500 - 1200| \\\ &+ |3000 - 1200| \\\ &+ |3200 - 1200| \\\ &+ |4000 - 1200| \\\ &= 7.100 \end{aligned} \]

Para \(m= 1300\) temos \(\sum_{i=1}^{n} |x_i - m|\): \[\begin{aligned} &= |1200 - 1300| + \\\ &+ |1300 - 1300| \\\ &+ |1400 - 1300| \\\ &+ |1500 - 1300| \\\ &+ |3000 - 1300| \\\ &+ |3200 - 1300| \\\ &+ |4000 - 1300| \\\ &= 6.700 \end{aligned} \]

Repetindo o mesmo procedimento para cada valor de \(m\), obtemos os seguintes resultados totais.

\(m\)| \(S(m) = \sum |x_i - m|\)  
---|---  
1200| 7.100  
1300| 6.700  
1400| 6.400  
1500| 6.300  
3000| 7.800  
3200| 8.400  
4000| 12.400  
  
A mediana é, portanto, 1500, pois esse valor minimiza a soma total dos desvios absolutos, com \(S(m) = 6300\) sendo o menor entre todos os calculados.

## Exemplo 2

Consideremos agora outro exemplo, desta vez com um número par de observações. O conjunto de dados mostra os preços de venda de seis casas vendidas recentemente no mesmo bairro:

Casa \(x_i\)| Preço R$  
---|---  
\(x_1\)| 180.000  
\(x_2\)| 190.000  
\(x_3\)| 200.000  
\(x_4\)| 220.000  
\(x_5\)| 300.000  
\(x_6\)| 450.000  
  
Como há \( n = 6 \) observações, a mediana é dada pela média dos dois valores centrais:

\[\tilde{M} = \frac{x_{\left(\frac{n}{2}\right)} + x_{\left(\frac{n}{2}+1\right)}}{2} = \frac{x_{3} + x_{4}}{2} \]

Substituindo os valores correspondentes:

\[\tilde{M} = \frac{200.000 + 220.000}{2} = 210.000 \]

A mediana do preço das casas é R$ 210.000.

##### Isso significa que metade das casas foi vendida por menos de R$ 210.000 e a outra metade por mais.

## Exemplo 3

Consideremos agora um caso um pouco mais complexo, em que os dados estão organizados em classes de frequência. Quando os dados são agrupados em classes, a mediana é obtida por interpolação dentro da classe mediana, fornecendo uma medida estimada da tendência central da distribuição. A tabela a seguir mostra o consumo mensal de energia elétrica residencial (em kWh) de um grupo de famílias, agrupado em quatro classes:

Intervalo de classe (kWh)| Frequência (\(f_i\))  
---|---  
(100, 200]| 5  
(200, 300]| 8  
(300, 400]| 12  
(400, 500]| 5  
  
O número total de observações é:

\[n = \sum f_i = 5 + 8 + 12 + 5 = 30 \]

Para encontrar a mediana, primeiro determinamos a classe que contém a observação central. Como \( n = 30 \), a posição central é:

\[\frac{n}{2} = \frac{30}{2} = 15 \]

Determinamos agora as frequências acumuladas, que representam o total progressivo de observações até cada classe. Neste exemplo, a frequência acumulada permite localizar a classe que contém a observação central (ou seja, a classe mediana), a partir da qual o valor da mediana será calculado.

Intervalo de classe (kWh)| Frequência (\(f_i\))| Frequência acumulada  
---|---|---  
(100, 200]| 5| 5  
(200, 300]| 8| 13  
(300, 400]| 12| 25  
(400, 500]| 5| 30  
  
A 15ª observação cai na classe (300, 400], que é, portanto, a classe mediana. A mediana para dados agrupados é dada por:

\[\tilde{M} = L + \left( \frac{\frac{n}{2} - F}{f_m} \right) \times c \]

onde:

  * \(L\) = limite inferior da classe mediana
  * \(F\) = frequência acumulada antes da classe mediana
  * \(f_m\) = frequência da classe mediana
  * \(c\) = amplitude da classe


Substituindo os valores, obtemos:

\[L = 300, \quad F = 13, \quad f_m = 12, \quad c = 100 \]

\[\tilde{M} = 300 + \left( \frac{15 - 13}{12} \right) \times 100 = 300 + \left( \frac{2}{12} \times 100 \right) = 316,7 \]

A mediana do consumo de energia elétrica é aproximadamente 317 kWh.

##### Isso significa que metade das famílias consome menos de 317 kWh por mês, e a outra metade consome mais.

## Mediana e quantis

A mediana é um caso particular dos **quantis**, medidas estatísticas que dividem uma distribuição em partes iguais. Especificamente, a mediana corresponde ao quantil que separa os 50% inferiores das observações dos 50% superiores e, portanto, é denotada como o quantil \(x_{0{,}5}\).

Para introduzir o conceito de quantil, começamos considerando um número real \(p\) tal que \(0 < p < 1\). Esse parâmetro identifica a proporção de observações que ficam abaixo de um determinado limiar dentro de uma distribuição. O valor correspondente, denotado por \(x_p\), é chamado de quantil de ordem \(p\) e representa o ponto que divide os dados de modo que uma fração \(p\) das observações seja menor ou igual a ele, e as \(1 - p\) restantes sejam maiores.

De uma perspectiva analítica, o quantil \(x_p\) também pode ser definido como o valor que minimiza uma função de perda global obtida a partir da soma de desvios assimétricos:

\[g(x_i, \bar{x}) = \begin{cases} (1 - p)\, |x_i - \bar{x}| & \text{if } x_i \le \bar{x} \\\\[6pt] p\, |x_i - \bar{x}| & \text{if } x_i > \bar{x} \end{cases} \]

Os quantis comumente usados incluem:

  * \(x_{0{,}25}\), primeiro quartil, que identifica o valor abaixo do qual está \(1/4\) da distribuição.
  * \(x_{0{,}50}\), mediana, que divide os dados em duas metades iguais \(1/2\).
  * \(x_{0{,}75}\), terceiro quartil, que marca o valor abaixo do qual estão \(3/4\) das observações.


O **intervalo interquantílico** é uma medida de dispersão estatística que expressa a propagação da porção central de uma distribuição. Ele é definido como a diferença entre dois quantis de ordem \(p_1\) e \(p_2\) \((0 < p_1 < p_2 < 1)\):

\[IQR = x_{p_2} - x_{p_1} \]

Quando os dois quantis correspondem ao primeiro e ao terceiro quartis, ou seja, \(p_1 = 0{,}25\) e \(p_2 = 0{,}75\), o intervalo interquantílico torna-se:

\[IQR = x_{0{,}75} - x_{0{,}25} \]

Esse intervalo contém os 50% centrais das observações e é particularmente útil para descrever a variabilidade de um conjunto de dados de forma robusta a valores atípicos, pois ignora os valores extremos localizados nas caudas da distribuição.

## Exemplo 4

Consideremos um pequeno conjunto de dados que representa os salários mensais de dez funcionários de uma empresa:

\(i\)| \(x_i\) (Salário em R$)  
---|---  
1| 2.200  
2| 2.400  
3| 2.600  
4| 2.700  
5| 2.800  
6| 2.900  
7| 3.100  
8| 3.300  
9| 3.400  
10| 3.700  
  
Como há \(n = 10\) observações, podemos calcular as posições do primeiro e do terceiro quartis como:

\[Q_1 = x_{0{,}25} = x_{(n+1)\times0{,}25} = x_{2{,}75} \] \[Q_3 = x_{0{,}75} = x_{(n+1)\times0{,}75} = x_{8{,}25} \]

Essas posições correspondem a postos fracionários, então interpolamos entre as observações mais próximas.

\(x_{2{,}75}\) fica entre o 2º e o 3º valores:  
\[x_{0{,}25} = 2400 + 0{,}75 \times (2600 - 2400) = 2400 + 150 = 2550 \]

\(x_{8{,}25}\) fica entre o 8º e o 9º valores:  
\[x_{0{,}75} = 3300 + 0{,}25 \times (3400 - 3300) = 3300 + 25 = 3325 \]

Calculamos agora o intervalo interquantílico entre o terceiro e o primeiro quantil. Obtemos:

\[IQR = x_{0{,}75} - x_{0{,}25} = 3325 - 2550 = 775 \]

O intervalo interquantílico é de 775 reais.

##### Isso significa que os 50% centrais dos funcionários têm salários que ficam dentro de um intervalo de 775 reais.
