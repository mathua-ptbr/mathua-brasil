# Teste de Kruskal-Wallis

O teste de Kruskal-Wallis compara três ou mais grupos independentes sem assumir que os dados são normais. Ele trabalha com postos em vez dos valores originais, de modo que uma única observação extrema não pode dominar o resultado. A hipótese nula é que todos os grupos vêm da mesma distribuição, e a hipótese alternativa é que pelo menos um grupo tende a produzir valores maiores do que outro.

## Postos em vez de valores

O primeiro passo é reunir todas as observações de todos os grupos, ordenar a amostra agrupada e atribuir postos de 1 a \(N\), em que \(N\) é o número total de observações. Empates recebem a média dos postos que ocupariam. Os valores originais são então substituídos por seus postos, e toda a aritmética posterior usa os postos.

A ordenação por postos elimina as unidades e a forma da distribuição original. Um grupo com alguns valores muito grandes não recebe uma soma de postos enorme, a menos que esses valores sejam realmente os maiores, pois os postos são limitados pelo tamanho da amostra. Essa robustez é a principal razão para escolher este teste em vez de uma ANOVA de um fator.

O custo é uma perda de informação. Dois conjuntos de dados com a mesma ordenação têm os mesmos postos, mesmo que as diferenças entre os valores sejam muito distintas. Quando as suposições de normalidade valem, a ANOVA usa essa informação extra e tem mais poder. O teste de Kruskal-Wallis troca um pouco de poder por proteção contra valores atípicos e assimetria.

## A estatística H

A estatística de teste é

\[
H = \frac{12}{N(N+1)} \sum_{i=1}^{k} \frac{R_i^2}{n_i} - 3(N+1),
\]

em que \(k\) é o número de grupos, \(n_i\) é o tamanho do grupo \(i\), \(R_i\) é a soma dos postos no grupo \(i\) e \(N\) é o tamanho total da amostra. O primeiro termo mede quão desigualmente os postos estão distribuídos entre os grupos, e a subtração centraliza a estatística sob a hipótese nula.

Um \(H\) grande significa que as somas de postos estão distantes do que grupos de tamanhos iguais produziriam sob uma atribuição aleatória de postos. Um \(H\) pequeno significa que os grupos se parecem uma vez que os valores são ordenados por postos. A estatística é não negativa em aritmética exata, e um valor negativo sinaliza um erro de cálculo.

Quando há empates, uma correção divide \(H\) por um fator ligeiramente menor que um. A forma sem correção é a que as questões aqui usam, e os dados são escolhidos de modo que todas as observações sejam distintas. Essa escolha mantém a aritmética exata e a interpretação clara.

## Graus de liberdade e interpretação

Sob a hipótese nula e com grupos razoavelmente grandes, \(H\) tem distribuição aproximadamente qui-quadrado com

\[
df = k - 1
\]

graus de liberdade. Os graus de liberdade dependem do número de grupos, não do número de observações. Quatro grupos dão três graus de liberdade, e dez grupos dão nove.

Um resultado significativo diz que pelo menos um grupo difere dos outros. Ele não diz qual grupo, e não diz quão grande é a diferença. Uma comparação post-hoc é necessária para localizar a diferença, e uma medida de tamanho de efeito é necessária para descrever sua magnitude.

O teste é um análogo baseado em postos da ANOVA de um fator, então a mesma lógica de delineamento se aplica. Os grupos devem ser independentes, e as observações dentro de cada grupo devem ser permutáveis sob a hipótese nula. Se os dados forem pareados ou repetidos, um teste de postos diferente é necessário.
