> Conteúdo adaptado de [Algebrica](https://algebrica.org/geometric-mean/), CC BY-NC 4.0

## O que é a média geométrica?

A **média geométrica** pertence à família das médias de potência. Diferentemente da [média aritmética](<arithmetic-mean/>) simples, ela se baseia no produto dos elementos e não na sua soma, o que a torna especialmente útil para medir taxas médias de crescimento, retornos ao longo do tempo ou grandezas que variam de forma multiplicativa. Ela captura a tendência central de dados que evoluem por meio de variações proporcionais ou percentuais, oferecendo uma representação mais precisa do que a média aritmética quando se lida com razões, índices ou fenômenos compostos.


Na forma geral, a média geométrica é expressa como:

\[M_g = \left( \prod_{i=1}^{n} x_i \right)^{\frac{1}{n}} \]

em que \( x_1, x_2, \dots, x_n \) são valores positivos e \( n \) é o número total de elementos.

  * A média geométrica só pode ser aplicada a um conjunto de valores cujo produto total seja positivo, pois o cálculo envolve tanto a multiplicação quanto a extração de uma [raiz](<../radicals/>).
  * Como opera sobre produtos, a média geométrica está intimamente relacionada ao [crescimento exponencial](<../exponential-function/>).
  * A média geométrica é sempre menor ou igual à média aritmética.


## Forma logarítmica da média geométrica

Outra maneira útil de expressar a média geométrica é por meio da sua forma [logarítmica](<../logarithms/>). Nessa representação, a média geométrica de um conjunto de valores positivos \( x_1, x_2, \ldots, x_n \) pode ser escrita como:

\[M_g = \exp\left(\frac{1}{n} \sum_{i=1}^{n} \ln x_i \right) \]

  * Ao tomar logaritmos, os produtos se transformam em somas e os expoentes em multiplicadores, o que simplifica bastante tanto o cálculo quanto a interpretação.
  * Essa fórmula mostra que a média geométrica é a exponencial da [média aritmética](<../arithmetic-mean>) dos logaritmos dos valores dos dados.
  * A forma logarítmica é especialmente conveniente quando se lida com números que abrangem várias ordens de grandeza ou quando a multiplicação direta pode causar problemas computacionais.


## Exemplo 1

Vamos considerar o seguinte conjunto de dados de cinco valores positivos:

\(\mathbf{x_i}\)| Valores  
---|---  
\(x_1\)| 2,0  
\(x_2\)| 3,5  
\(x_3\)| 4,0  
\(x_4\)| 5,5  
\(x_5\)| 6,0  
  
Nesse caso, \( n = 5 \). Substituindo os valores, obtemos:

\[M_g = (2,0 \times 3,5 \times 4,0 \times 5,5 \times 6,0)^{\frac{1}{5}} \]

\[M_g = (924)^{\frac{1}{5}} \approx 3,93 \]

##### A média geométrica fornece uma noção do valor multiplicativo típico dentro de um conjunto de dados. Enquanto a média aritmética desses números é \( (2,0 + 3,5 + 4,0 + 5,5 + 6,0)/5 = 4,2 \), a média geométrica é um pouco menor (3,93) porque atribui menos peso aos valores mais altos e mais peso aos mais baixos.

Portanto, a média geométrica da série é aproximadamente:

\[M_g \approx 3,93\]

## Exemplo 2

Vamos ver como a média geométrica pode ser aplicada para determinar o retorno médio geral de uma ação ao longo de um determinado período. Em finanças, os retornos de investimento se combinam de forma multiplicativa e não aditiva: o desempenho de cada mês se acumula sobre os anteriores, influenciando o resultado total de maneira não linear. A média geométrica reflete naturalmente esse efeito de composição, oferecendo uma medida mais precisa da verdadeira taxa média de crescimento de um ativo do que a média aritmética.


No exemplo a seguir, calcularemos a média geométrica dos retornos mensais da Tesla nos cinco primeiros meses de 2025 para estimar seu desempenho médio mensal ao longo do período.

Mês (2025)| Retorno  
---|---  
Janeiro| +12,4%  
Fevereiro| –3,8%  
Março| +7,6%  
Abril| +2,1%  
Maio| +4,5%  
  
Ao lidar com retornos percentuais, a multiplicação direta pode rapidamente levar a valores muito pequenos ou enganosos, especialmente quando há retornos negativos envolvidos. Para tratar isso corretamente, cada retorno percentual \( x_i \) é primeiro convertido em um fator de crescimento somando 1 (ou seja, \( 1 + x_i \)). Esses fatores são então multiplicados entre si, extrai-se a raiz \( n \)-ésima e, por fim, subtrai-se 1 para trazer o resultado de volta à forma percentual.

\[M_g = \left[ \prod_{i=1}^{n} (1 + x_i) \right]^{\frac{1}{n}} - 1 \]


Considerando os valores dos cinco períodos, obtemos:

\[\begin{align} M_g &= \left[(1,124) \times (0,962) \times (1,076) \times (1,021) \times (1,045)\right]^{\tfrac{1}{5}} - 1 \\\\[3pt] &= 1,0442 - 1 \\\\[3pt] &= 0,0442 \\\\[3pt] &= 4,42\% \end{align} \]

Portanto, o retorno médio mensal da ação da Tesla nos cinco primeiros meses de 2025 foi de aproximadamente \(4,4\%\).

## Média geométrica ponderada

Em alguns casos, nem todos os pontos de dados contribuem igualmente para o resultado final. A média geométrica ponderada amplia a ideia da média geométrica padrão ao atribuir um peso \( w_i \) a cada observação \( x_i \), refletindo sua importância relativa ou frequência dentro do conjunto de dados. Ela é definida como:

\[M_{gw} = \left( \prod_{i=1}^{n} x_i^{w_i} \right)^{\frac{1}{\sum_{i=1}^{n} w_i}} \]

em que \( x_i > 0 \) são os valores observados e \( w_i > 0 \) são os pesos associados a eles.

  * A média geométrica ponderada generaliza a média geométrica simples ao introduzir fatores de importância \( w_i \).
  * Ela garante que observações maiores ou mais relevantes tenham uma influência mais forte sobre o resultado final.
  * Quando todos os pesos são iguais, a média geométrica ponderada se reduz à média geométrica padrão.


## Exemplo 3

Vamos considerar o mesmo exemplo da Tesla acima, desta vez aplicando um conjunto de pesos arbitrários escolhidos de acordo com a justificativa mostrada na nota.

Mês| Retorno| Peso  
---|---|---  
Janeiro| +12,4%| 3  
Fevereiro| –3,8%| 1  
Março| +7,6%| 2  
Abril| +2,1%| 1  
Maio| +4,5%| 3  
  
##### Janeiro, período de forte crescimento, maior importância. Fevereiro, mês negativo, menor importância. Março, recuperação parcial, peso médio. Abril, mês estável, impacto limitado. Maio, desempenho positivo, maior importância.


Agora calculamos a média geométrica ponderada, levando em conta os fatores de crescimento \((1 + x_i)\) e os pesos correspondentes \(w_i\) atribuídos a cada observação. Obtemos:

\[\begin{align} M_{gw} &= \left[(1,124)^3 \times (0,962)^1 \times (1,076)^2 \times (1,021)^1 \times (1,045)^3\right]^{\tfrac{1}{10}} - 1 \\\\[3pt] &= (1,8428)^{0,1} - 1 \\\\[3pt] &= 1,0630 - 1 \\\\[3pt] &= 0,0630 \\\\[3pt] &= 6,30\% \end{align} \]

##### Nesse caso, o expoente \( \tfrac{1}{10} \) é obtido como o inverso da soma de todos os pesos. Como os pesos atribuídos a cada mês são \( w_i = {3, 1, 2, 1, 3} \), o total é \( \sum w_i = 10 \).

Portanto, após aplicar os pesos escolhidos, o retorno médio mensal ponderado da Tesla nos cinco primeiros meses de 2025 foi de aproximadamente \(6,30\%\), um pouco superior ao valor não ponderado devido à maior influência dos meses com desempenho positivo.
