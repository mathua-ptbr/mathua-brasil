> Conteúdo adaptado de [Algebrica](https://algebrica.org/root-test-for-series-convergence/), CC BY-NC 4.0

## O que é o teste da raiz

O teste da raiz é um método usado para determinar se uma [série](<../series>) infinita converge ou diverge. Ele é particularmente útil quando cada termo da série envolve uma expressão elevada à \( n \)-ésima [potência](<../powers>), como [exponenciais](<../exponential-function>) ou [raízes](<../radicals>). Suponha que temos uma série de termos positivos da forma:

\[\sum_{n=1}^{+\infty} a_n \]

Suponha que o [limite](<../limits>) exista e seja finito:

\[\limsup_{n \to \infty} \sqrt[n]{|a_n|} = L \]

Usamos \( \limsup \) porque ele está sempre definido para sequências reais limitadas inferiormente. Isso torna o teste da raiz confiável mesmo quando o limite usual \( \lim_{n \to \infty} \sqrt[n]{|a_n|} \) não existe. Ao tomar o limite superior, o teste ainda consegue detectar o comportamento de longo prazo da sequência e determinar se a série converge ou diverge.

Se o limite \( L \) existe, três casos podem ocorrer:

  * Se \( L < 1 \), a série converge absolutamente.
  * Se \( L > 1 \) ou \( L = \infty \), a série diverge.
  * Se \( L = 1 \), o teste é inconclusivo.


##### Usamos o [valor absoluto](<../absolute-value>) \( |a_n| \) para aplicar o teste da raiz à convergência absoluta da série. Isso garante que o teste funcione mesmo se os termos \( a_n \) forem negativos ou alternarem de sinal, permitindo-nos concentrar apenas em seu módulo.

## Como reconhecer quando aplicar o teste da raiz

O teste da raiz é especialmente útil quando o termo geral de uma série é expresso na forma \( a_n = (b_n)^n \), ou seja, quando todo o termo está elevado à potência \( n \). Nesses casos, tomar a \( n \)-ésima raiz de \( a_n \) simplifica significativamente a expressão e frequentemente leva diretamente a um limite tratável.

Em contrapartida, outros testes podem se tornar mais complicados nesse contexto, especialmente quando a razão \( \frac{a_{n+1}}{a_n} \) não se simplifica facilmente ou quando fatoriais ou termos [exponenciais](<../exponential-function>) estão envolvidos de modo a tornar os limites mais difíceis de calcular.

Em resumo, o teste da raiz é particularmente eficaz nas seguintes situações:

  * Quando \( a_n = (f(n))^n \), com \( f(n) > 0 \)
  * Quando os termos envolvem crescimento ou decaimento do tipo exponencial
  * Quando o limite \( \sqrt[n]{|a_n|} \) é mais fácil de calcular do que \( \frac{a_{n+1}}{a_n} \)


Em todos os outros casos, se o termo geral não estiver elevado à \( n \)-ésima potência, outros testes podem ser mais adequados.

## Demonstração

Consideremos o caso de convergência absoluta em que \( L < 1 \). Como \( L < 1 \), existe um [número real](<../types-of-numbers>) \( r \) tal que:

\[L < r < 1 \]

Pela definição de \( \limsup \), existe um [inteiro](<../integers/>) \( N \) tal que, para todo \( n \geq N \):

\[\sqrt[n]{|a_n|} < r \quad \rightarrow \quad |a_n| < r^n \]

Assim, a cauda da série satisfaz:

\[\sum_{n=N}^{\infty} |a_n| < \sum_{n=N}^{\infty} r^n \]

Como \( 0 < r < 1 \), a [série geométrica](<../geometric-series>) \( \sum r^n \) converge. Portanto, pelo [teste da comparação](<../series-with-positive-terms/>), a cauda \( \sum_{n=N}^{\infty} |a_n| \) converge, e assim também converge a série inteira \( \sum |a_n| \).


Consideremos agora o caso em que a série diverge, supondo \( L > 1 \). Então, pela definição de \( \limsup \), para infinitos índices \( n \), temos:

\[\sqrt[n]{|a_n|} > r \quad \text{para algum } r > 1 \]

Assim, \( |a_n| > r^n \) infinitas vezes. Mas como \( r^n \to \infty \), sabemos que \( |a_n| \nrightarrow 0 \).

Portanto, a condição necessária para a convergência de \( \sum a_n \) falha. Logo, a série diverge.


Consideremos o caso final, em que nada pode ser concluído sobre a convergência da série, ou seja, quando \( L = 1 \). Se \( L = 1 \), então para todo \( \varepsilon > 0 \), podemos encontrar infinitos \( n \) tais que:

\[\sqrt[n]{|a_n|} > 1 - \varepsilon \quad \text{e} \quad \sqrt[n]{|a_n|} < 1 + \varepsilon \]

Esse intervalo inclui tanto comportamentos convergentes quanto divergentes. Por exemplo, a [série harmônica](<../harmonic-series>) \( a_n = \frac{1}{n} \) tem \( \sqrt[n]{|a_n|} \to 1 \) e diverge. A [série p](<../harmonic-series>) \( a_n = \\frac{1}{n^2} \) também tem \( \sqrt[n]{|a_n|} \to 1 \), mas converge. Assim, o teste é inconclusivo quando \( L = 1 \).

## Exemplo

Considere a série:

\[\sum_{n=1}^{\infty} \left( \frac{3n}{5n + 2} \right)^n \]

Queremos determinar se essa série converge ou diverge. Neste caso, escolhemos aplicar o teste da raiz porque cada termo da série é dado na forma \( a_n = (\text{expressão})^n \). Essa estrutura torna o teste da raiz especialmente eficaz e mais simples de usar do que outros métodos.


Definamos a [sequência](<../sequences>):

\[a_n = \left( \frac{3n}{5n + 2} \right)^n \]

Para aplicar o teste da raiz, calculamos o limite superior da \( n \)-ésima raiz de \( a_n \):

\[\limsup_{n \to \infty} \sqrt[n]{a_n} = \lim_{n \to \infty} \left( \frac{3n}{5n + 2} \right) \]

Como os termos são positivos, omitimos o valor absoluto. Agora simplificamos a expressão:

\[\frac{3n}{5n + 2} = \frac{3}{5 + \frac{2}{n}} \longrightarrow \frac{3}{5} \quad \text{quando } n \to \infty \]

Portanto, encontramos:

\[\limsup_{n \to \infty} \sqrt[n]{a_n} = \frac{3}{5} < 1 \]

Como o limite é menor que 1, o teste da raiz nos diz que a série converge absolutamente.

## Glossário

  * Série infinita: a soma de uma sequência infinita de números, tipicamente representada como \( \sum_{n=1}^{+\infty} a_n.\)

  * [Convergência de uma série](<../series>): uma série infinita converge se a sequência de suas somas parciais se aproxima de um limite finito.

  * Convergência absoluta: uma série \( \sum a_n \) converge absolutamente se a série dos valores absolutos de seus termos, \( \sum |a_n| \), converge. A convergência absoluta implica convergência.

  * Teste da raiz: um método para determinar a convergência ou divergência de uma série infinita analisando o limite da \( n \)-ésima raiz do valor absoluto de seus termos.

  * Limite superior: para uma sequência, o maior ponto de acumulação da sequência. Está sempre definido para sequências limitadas e fornece uma maneira de analisar o comportamento de longo prazo mesmo quando um limite usual não existe.

  * Termo geral \( a_n \): a fórmula ou expressão que define o \( n \)-ésimo termo de uma sequência ou série.

  * [Série geométrica](<../geometric-series>): uma série da forma \( \sum_{n=0}^{\infty} ar^n \), que converge se \( |r| < 1 \) e diverge se \( |r| \geq 1.\)

  * [Teste da comparação](<../series-with-positive-terms/>): um teste para a convergência ou divergência de uma série comparando-a com outra série cuja convergência ou divergência é conhecida.
