> Conteúdo adaptado de [Algebrica](https://algebrica.org/series-with-positive-terms/), CC BY-NC 4.0

## O que é uma série de termos positivos?

Uma série de termos positivos é aquela em que todo termo \( a_k \) satisfaz \( a_k > 0 \) para todo \( k \in \mathbb{N} \). Como consequência, a sequência das somas parciais:

\[S_n = \sum_{k=1}^{n} a_k \]

é estritamente crescente, pois cada novo termo contribui com uma quantidade positiva. Isso garante que a [série](<../series>) não pode oscilar nem diminuir. Uma série desse tipo tem apenas dois comportamentos possíveis: ou converge para um valor finito, se as somas parciais forem limitadas superiormente, ou diverge para o infinito, se não forem. Ela nunca é indeterminada nem condicionalmente convergente. De modo mais formal, para uma série da forma:

\[\sum_{k=1}^{\infty} a_k \quad \text{com } a_k > 0 \]

a série converge se, e somente se, a sequência das somas parciais \( (S_n) \) for limitada. Essa propriedade torna as séries de termos positivos especialmente adequadas para testes de convergência como o teste da comparação, o teste da integral e o teste da razão, todos os quais exigem termos não negativos.


A [série harmônica](<../harmonic-series/>) é um exemplo de série de termos positivos que diverge:

\[\sum_{k=1}^{\infty} \frac{1}{k} \]

De fato, apesar de os termos \( \frac{1}{k} \) tenderem a zero, a sequência das somas parciais cresce sem limite.

Em geral, chamamos de série de sinal constante aquela em que os termos da sequência \( {a_n} \) têm todos o mesmo sinal para todo \( n \in \mathbb{N} \); ou seja, são todos positivos ou todos negativos.

## Teste da comparação

O **teste da comparação** é um método usado para determinar se uma série converge ou diverge, comparando-a com outra série cujo comportamento já é conhecido. Ele é particularmente útil ao lidar com séries de termos positivos, nas quais a avaliação direta da convergência é difícil.

Sejam \( \sum a_k \) e \( \sum b_k \) duas séries de termos positivos. Suponha que exista um [número inteiro](<../integers/>) \( N \in \mathbb{N} \) tal que:

\[0 \leq a_k \leq b_k \quad \text{para todo } k \geq N \]

Em outras palavras, cada termo \( a_k \) é não negativo e é menor ou igual ao termo correspondente \( b_k \) (essa condição é essencial para aplicar corretamente o teste da comparação). Então:

  * Se \( \sum b_k \) converge, então \( \sum a_k \) também converge.
  * Se \( \sum a_k \) diverge, então \( \sum b_k \) também diverge.


Consideremos as somas parciais de cada série:

\[S_n = \sum_{k=1}^{n} a_k, \quad T_n = \sum_{k=1}^{n} b_k \]

Como ambas as sequências \( a_k \) e \( b_k \) são formadas por termos não negativos, tanto \( S_n \) quanto \( T_n \) são não decrescentes. Agora, como \( a_k \leq b_k \) para todo \( k \geq N \), temos:

\[S_n \leq T_n \quad \text{para todo } n \geq N \]

Se a série \( \sum b_k \) converge, isso significa que \( T_n \) tem um limite finito, ou seja, é limitada superiormente. Como \( S_n \leq T_n \), a sequência das somas parciais \( S_n \) também é limitada superiormente. E, como \( S_n \) é não decrescente e limitada, ela deve convergir. Portanto, \( \sum a_k \) também converge.

Se \( \sum a_k \) diverge, então \( S_n \to \infty \). Mas, como \( S_n \leq T_n \), a única forma de essa desigualdade se manter é que \( T_n \) também cresça sem limite. Portanto, \( \sum b_k \) também diverge.

## Exemplo

Usando o teste da comparação, determinamos a natureza da seguinte série:

\[\sum_{n=1}^{\infty} \frac{1}{n^2 + 2n + 1} \]

A série é uma série de termos positivos, pois o denominador é um polinômio e todos os termos são positivos. Portanto, sua natureza pode ser determinada usando o teste da comparação.

##### É importante verificar esse ponto, pois o teste da comparação só é válido para séries em que todos os termos são positivos.


Primeiro, verificamos se a condição necessária para a convergência é satisfeita:

\[\lim_{n \to +\infty} \frac{1}{n^2 + 2n + 1} = 0 \]

É evidente que o [limite](<../limits>) tem a forma \( \frac{1}{\infty} \), o que implica que ele é igual a zero. A condição necessária para a convergência é, portanto, satisfeita. Nesse ponto, usando o teste da comparação, podemos afirmar que:

\[\frac{1}{n^2 + 2n + 1} < \frac{1}{n^2} \]

pois o denominador na primeira expressão é maior que o denominador na segunda. Seja

\[a_n = \frac{1}{n^2 + 2n + 1} \quad \text{e} \quad b_n = \frac{1}{n^2} \]

usando o teste da comparação, observamos que

\[a_n < b_n \]

A série

\[\sum_{n=1}^{\infty} b_n = \sum_{n=1}^{\infty} \frac{1}{n^2} \]

é uma [série harmônica generalizada](<../harmonic-series>), que, como se sabe, converge quando o expoente no denominador satisfaz a condição \( p > 1 \).

Assim, pelo teste da comparação, como a série \( \sum b_n \) converge, a série \( \sum a_n \) também converge.

##### Determinar a natureza de uma série de termos positivos usando o teste da comparação é relativamente simples, mas exige bastante prática para escolher a comparação adequada e justificar corretamente a desigualdade.

## Glossário

  * Série de termos positivos: uma série em que todo termo \( a_k \) é maior que zero para todos os índices \( k \).

  * Sequência das somas parciais \( S_n \): a sequência formada pela soma dos primeiros \( n \) termos de uma série, \( S_n = \sum_{k=1}^{n} a_k \).

  * Sequência estritamente crescente: uma sequência em que cada termo é maior que o termo anterior.

  * Limitada superiormente: uma sequência é limitada superiormente se existe um número \( M \) tal que todo termo da sequência é menor ou igual a \( M \).

  * Série de sinal constante: uma série em que todos os termos têm o mesmo sinal (todos positivos ou todos negativos).

  * Teste da comparação: um método usado para determinar a convergência ou divergência de uma série, comparando-a termo a termo com outra série cujo comportamento já é conhecido.

  * Série harmônica: a série \( \sum_{k=1}^{\infty} \frac{1}{k} \), que é um exemplo conhecido de série de termos positivos que diverge.

  * Série harmônica generalizada: uma série da forma \( \sum_{n=1}^{\infty} \frac{1}{n^p} \), que converge se \( p > 1 \) e diverge se \( p \leq 1 \).

  * Condição necessária para a convergência: para que uma série \( \sum a_k \) convirja, é necessário que \( \lim_{k \to \infty} a_k = 0 \). No entanto, essa condição não é suficiente para a convergência.
