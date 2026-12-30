> Conteúdo adaptado de [Algebrica](https://algebrica.org/leibniz-criterion/), CC BY-NC 4.0

## Para que serve o critério de Leibniz

O critério de Leibniz é usado para estudar a convergência de [séries](<../series>) alternadas, aquelas compostas por uma sequência infinita de termos positivos e negativos que se alternam em sinal. Considere a série alternada \[\sum_{n=1}^{+\infty} (-1)^n a_n \]

em que \( a_n \geq 0 \forall n \in \mathbb{N} \). O critério de Leibniz afirma que a série converge se as seguintes condições forem satisfeitas:

  * A [sequência](<../sequence>) \( {a_n} \) é infinitesimal, isto é, o [limite](<../limits>) existe e é finito: \[\lim_{n \to +\infty} a_n = 0 \]

  * \( {a_n} \) é eventualmente não crescente, isto é, existe um índice \( n_0 \) tal que, para todo \( n \geq n_0 \), vale: \[a_{n+1} \leq a_n \]


Na prática, o critério de Leibniz permite estabelecer imediatamente a convergência de uma série apenas com a verificação das condições acima. No entanto, o teste não é generalizável e se aplica somente a séries alternadas.


Se a série

\[\sum_{n=1}^{+\infty} (-1)^k a_k \]

é convergente e \( S \) é a sua soma, então, para todo \( n \in \mathbb{N} \), o erro cometido ao truncar a série no \( n \)-ésimo termo é no máximo igual ao termo seguinte \( a_{n+1} \):

\[\left| S - \sum_{k=1}^{n} (-1)^k a_k \right| \leq a_{n+1}. \]

Isso significa que, se você está somando a [série harmônica](<../harmonic-series>) alternada:

\[\sum_{n=1}^{+\infty} \frac{(-1)^n}{n} \]

e para no termo \( n = 10 \), então o erro máximo que você está cometendo é:

\[\left| S - \sum_{k=1}^{10} \frac{(-1)^k}{k} \right| \leq \frac{1}{11} \]

O critério de Leibniz apenas nos diz se uma série alternada converge; ele não fornece nenhuma informação sobre a soma real da série. Para calcular a soma, é preciso usar outras ferramentas, como expansões em séries de Taylor ou de Maclaurin, quando disponíveis.

## Demonstração

Seja \( {a_n} \) uma sequência de [números reais positivos](<../series-with-positive-terms/>) tal que \( a_n \geq a_{n+1} \forall \, n \), e \( \lim_{n \to \infty} a_n = 0 \). Consideramos a série alternada:

\[\sum_{n=1}^{\infty} (-1)^{n+1} a_n \]

e pretendemos provar que ela converge.


Para isso, examinamos a sequência de somas parciais:

\[S_n = \sum_{k=1}^{n} (-1)^{k+1} a_k \]

Analisamos essa sequência distinguindo entre as somas parciais pares e ímpares. Quando \( n \) é par, digamos \( n = 2m \), a soma se torna:

\[S_{2m} = a_1 - a_2 + a_3 - a_4 + \cdots + a_{2m-1} - a_{2m}. \]

Agrupando os termos em pares, obtemos:

\[S_{2m} = (a_1 - a_2) + (a_3 - a_4) + \cdots + (a_{2m-1} - a_{2m}). \]

Como a sequência \( {a_n} \) é decrescente, cada diferença \( a_{k} - a_{k+1} \) é não negativa. Portanto, cada termo da soma agrupada é positivo, e a sequência \( \lbrace S_{2m} \rbrace \) é crescente. Além disso, como cada \( a_n > 0 \), a soma total é limitada superiormente por \( a_1 \). Assim, a subsequência \( \lbrace S_{2m} \rbrace \) converge.


Em seguida, observamos que as somas parciais ímpares podem ser escritas como

\[S_{2m+1} = S_{2m} + a_{2m+1}. \]

Como \( \lim_{n \to \infty} a_n = 0 \), a diferença entre \( S_{2m+1} \) e \( S_{2m} \) tende a zero quando \( m \to \infty \). Portanto, ambas as subsequências \( \lbrace S_{2m} \rbrace \) e \( \lbrace S_{2m+1} \rbrace \) convergem para o mesmo limite.

Segue que a sequência completa \( \lbrace S_n \rbrace \) de somas parciais converge e, portanto, a série alternada é convergente.

## Exemplo

Consideremos a seguinte série alternada:

\[\sum_{n=1}^{+\infty} \frac{(-1)^n}{n!} \]

Definimos \( a_n = \frac{1}{n!} \), dessa forma focamos em analisar o comportamento dos [valores absolutos](<../absolute-value>) dos termos, o que é essencial ao aplicar o critério de Leibniz.


Para aplicar o critério de Leibniz, precisamos verificar três condições. Primeiro, os termos \( a_n \) são todos positivos para todo \( n \in \mathbb{N} \). Segundo, a sequência \( {a_n} \) é decrescente. De fato, como a função [fatorial](<../factorial>) cresce rapidamente, temos:

\[a_{n+1} = \frac{1}{(n+1)!} < \frac{1}{n!} = a_n \]

Isso confirma que a sequência é estritamente decrescente. Terceiro, o limite do termo geral é zero:

\[\lim_{n \to +\infty} \frac{1}{n!} = 0 \]

Como as três condições são satisfeitas, o critério de Leibniz garante que a série

\[\sum_{n=1}^{+\infty} \frac{(-1)^n}{n!} \]

converge.

## Determine a natureza das seguintes séries.

  * \[\text{1. } \quad \sum_{n=3}^{\infty} (-1)^n \frac{1}{\log n}\] [solução](<#>)

  * \[\text{2. } \quad \sum_{n=1}^{\infty} (-1)^n \sin\left(\frac{1}{n}\right) \] [solução](<#>)

  * \[\text{3. } \quad \sum_{n=1}^{\infty} (-1)^n \frac{\log n}{n e^n} \] [solução](<#>)


##### As séries alternadas propostas foram selecionadas para ajudá-lo a fortalecer sua compreensão da convergência usando o critério de Leibniz. Tente analisar cada série para determinar se as condições são satisfeitas antes de verificar as soluções fornecidas.

## Glossário

  * Série alternada: uma série em que os termos se alternam em sinal.

  * Convergência: a propriedade de uma série infinita cujas somas parciais se aproximam de um limite finito à medida que o número de termos aumenta indefinidamente.

  * Critério de Leibniz: um teste usado para determinar a convergência de séries alternadas com base nas propriedades da sequência dos valores absolutos dos termos.

  * Sequência infinitesimal: uma sequência cujo limite, quando o índice tende ao infinito, é zero.

  * Soma de uma série: o limite finito para o qual as somas parciais de uma série convergente se aproximam. Soma parcial: a soma dos primeiros n termos de uma série infinita.
