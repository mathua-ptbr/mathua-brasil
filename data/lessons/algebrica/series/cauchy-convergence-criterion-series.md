> Conteúdo adaptado de [Algebrica](https://algebrica.org/cauchy-convergence-criterion-series/), CC BY-NC 4.0

# Critério de convergência de Cauchy

## Introdução

O **critério de Cauchy** é uma ferramenta útil para provar que uma [série](<../series>) converge sem precisar conhecer sua soma. Em vez de calcular o valor exato da série, o critério verifica se as somas parciais acabam se tornando arbitrariamente próximas umas das outras. Se essa condição for satisfeita, podemos concluir que a série converge mesmo que o [limite](<../limits>) propriamente dito permaneça desconhecido.

Esse critério se baseia no [critério de convergência de Cauchy](<../cauchy-sequence/>) para [sequências](<../sequences>), que afirma que uma sequência \( a_n \) é convergente se e somente se:

\[\forall \, \varepsilon > 0 \ \exists \, \nu \in \mathbb{N} \, : \, |a_n - a_m| < \varepsilon \quad \forall\, n, m > \nu \]

##### Um aspecto interessante da abordagem de Cauchy é que ela nos permite compreender uma série observando apenas como suas somas parciais se comportam, sem perseguir o valor real para o qual elas poderiam tender. Essa perspectiva é especialmente útil em demonstrações, nas quais o que importa é a estrutura do argumento e não o resultado numérico final.

## Critério de convergência de Cauchy

Seja \( \sum_{k=1}^{\infty} a_k \) uma série. Segundo o critério de Cauchy, a série é convergente se e somente se a seguinte condição for satisfeita:

\[\forall \, \varepsilon > 0 \ \exists \, \nu \in \mathbb{N}\, : \ \left| \sum_{k=\nu+1}^{\nu+p} a_k \right| < \varepsilon \quad \forall \, p \in \mathbb{N} \]

Em palavras simples, a soma de qualquer cauda da série, a partir de algum índice suficientemente grande, deve ser arbitrariamente pequena. Isso garante que as somas parciais se tornem cada vez mais próximas, o que implica a convergência.


Para provar isso, aplicamos o critério de convergência de Cauchy para sequências à série dada.

  * Lembre-se de que uma série \( \sum a_k \) converge se e somente se a sequência de suas somas parciais \( s_n = \sum_{k=1}^{n} a_k \) converge.
  * Portanto, a série converge se e somente se a sequência \( (s_n) \) é uma sequência de Cauchy.


No caso de uma série, a diferença entre duas somas parciais pode ser escrita como:

\[s_{n+p} - s_n = \sum_{k=n+1}^{n+p} a_k \]

Tomando o valor absoluto, obtemos:

\[|s_{n+p} - s_n| = \left| \sum_{k=n+1}^{n+p} a_k \right| \]

Em termos mais simples, o critério de Cauchy para sequências exige que:

\[|s_{n+p} - s_n| < \varepsilon \]

para todo \( p \in \mathbb{N} \), desde que \( n \) seja suficientemente grande. No nosso caso, a expressão:

\[\left| \sum_{k=n+1}^{n+p} a_k \right| \]

representa uma cauda da série. Se essa cauda se torna pequena quando \( n \) é suficientemente grande, então ela se comporta exatamente como o \( \varepsilon \) na condição de Cauchy para sequências. Em outras palavras, a cauda desempenha o papel da diferença que queremos tornar arbitrariamente pequena. Por essa razão, o critério está provado.

## Exemplo 1

Vamos usar o critério de Cauchy para provar que a [série geométrica](<../geometric-series/>):

\[\sum_{k=0}^{\infty} x^k \]

converge quando \( |x| < 1 \). Consideramos a cauda da série a partir do índice \( n+1 \):

\[\left| \sum_{k=n+1}^{n+p} x^k \right| = \left| x^{n+1} + x^{n+2} + \dots + x^{n+p} \right| \]

Esta é uma soma geométrica finita, que podemos calcular explicitamente:

\[\left| \sum_{k=n+1}^{n+p} x^k \right| = \left| x^{n+1} \cdot \frac{1 - x^p}{1 - x} \right| = \frac{|x|^{n+1} \cdot |1 - x^p|}{|1 - x|} \]

Como \( |x| < 1 \), temos \( |x|^{n+1} \to 0 \) quando \( n \to \infty \), e os outros fatores permanecem limitados. Portanto, para qualquer \( \varepsilon > 0 \), podemos encontrar \( n \) suficientemente grande para que toda a expressão seja menor que \( \varepsilon .\)

##### Isso funciona precisamente porque \( x^k \) é o termo geral de uma [progressão geométrica](<../geometric-sequence/>).

Isso mostra que a cauda se torna arbitrariamente pequena, o que satisfaz o critério de Cauchy.

## Exemplo 2

Vamos agora provar que a série geométrica:

\[\sum_{k=0}^{\infty} x^k \]

converge para um valor específico, por exemplo \( x = 0,5 \). Como \( |x| < 1 \), esperamos que a série convirja. Para aplicar o critério de convergência de Cauchy, examinamos o tamanho da cauda:

\[\left| \sum_{k=n+1}^{n+p} x^k \right| \]


Podemos calcular a soma usando a fórmula:

\[\sum_{k=n+1}^{n+p} x^k = x^{n+1} \cdot \frac{1 - x^p}{1 - x} \]

Tomando o valor absoluto, obtemos:

\[\left| \sum_{k=n+1}^{n+p} x^k \right| = \frac{(0,5)^{n+1} \cdot |1 - (0,5)^p|}{|1 - 0,5|} = 2 \cdot (0,5)^{n+1} \cdot |1 - (0,5)^p| \]


Agora observe:

  * \( (0,5)^{n+1} \to 0 \) quando \( n \to \infty \)
  * \( |1 - (0,5)^p| \leq 1 \) para todo \( p \in \mathbb{N} \)


Portanto:

\[\left| \sum_{k=n+1}^{n+p} x^k \right| \leq 2 \cdot (0,5)^{n+1} \]


Como o lado direito tende a zero quando \( n \to \infty \), para qualquer \( \varepsilon > 0 \), podemos encontrar \( n \) suficientemente grande para que:

\[\left| \sum_{k=n+1}^{n+p} x^k \right| < \varepsilon \quad \text{para todo } p \in \mathbb{N} \]


Esse comportamento é ilustrado no gráfico a seguir, que mostra como as somas parciais \( s_n \) se aproximam rapidamente do valor exato da série, que é 2 quando \( x = 0,5 \).

![](/diagrams/algebrica/series-cauchy-1.png)

Isso satisfaz o critério de convergência de Cauchy. Logo, a série converge para \( x = 0,5 \).

## Glossário

  * Critério de Cauchy: um teste matemático usado para determinar a convergência de sequências e séries sem necessariamente encontrar o limite ou a soma.

  * Série convergente: uma série cuja sequência de somas parciais se aproxima de um limite finito.

  * Somas parciais \( s_n \): a soma dos primeiros \( n \) termos de uma série, \( s_n = \sum_{k=1}^{n} a_k \).

  * Sequência de Cauchy: uma sequência na qual os termos se tornam arbitrariamente próximos uns dos outros à medida que a sequência avança.

  * Épsilon \( \varepsilon \): um número positivo pequeno, tipicamente usado em definições de limites e continuidade para representar uma distância arbitrariamente pequena.

  * Nu \( \nu \): um índice (geralmente um [número inteiro](<../integers/>)) suficientemente grande para satisfazer uma dada condição em uma definição de convergência.

  * Cauda de uma série: a soma dos termos de uma série a partir de um índice específico, frequentemente representada como \( \sum_{k=\nu+1}^{\infty} a_k \) ou, no contexto do critério, uma porção finita da cauda \( \sum_{k=\nu+1}^{\nu+p} a_k \).
