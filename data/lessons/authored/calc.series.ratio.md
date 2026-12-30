# O Teste da Razão

## O teste

Para \(\sum a_{n}\) com \(a_{n} \neq 0\), calcule

\[L = \lim_{n\to\infty}\left|\frac{a_{n+1}}{a_{n}}\right|\]

Então \(L < 1\) força convergência absoluta, \(L > 1\) (incluindo \(\infty\)) força divergência, e \(L = 1\) é inconclusivo, o teste não diz nada e é necessário um teste de comparação, da integral ou da raiz.

A razão é o fator de crescimento assintótico dos termos. Se \(|a_{n+1}|/|a_{n}|\) se estabiliza abaixo de algum \(q < 1\), cada termo é eventualmente menor que \(q\) vezes o anterior, então a cauda é dominada por uma série geométrica \(q^{N}(1 + q + q^{2} + \cdots)\). Essa comparação é a prova: \(L<1\) significa que os termos decaem geometricamente, e decaimento geométrico é o que a convergência absoluta é.

A outra direção não é uma comparação, mas um teste do termo geral. Se \(L>1\), a razão é eventualmente maior que 1, então os módulos aumentam e não podem tender a zero; uma série cujos termos não tendem a zero diverge. Em \(L=\infty\) o mesmo argumento vale sem necessidade de reforço.

## Exemplos resolvidos

Para \(\sum 1/n!\): \(|a_{n+1}/a_{n}| = 1/(n+1) \to 0 < 1\), então a série converge. Para \(\sum n!/n^{n}\): a razão tende a \(1/e < 1\), então também converge.

Vale a pena escrever a segunda razão, porque a álgebra é o método inteiro. Com \(a_{n} = n!/n^{n}\),

\[\frac{a_{n+1}}{a_{n}} = \frac{(n+1)!}{(n+1)^{n+1}}\cdot\frac{n^{n}}{n!} = \frac{n^{n}}{(n+1)^{n}} = \left(\frac{n}{n+1}\right)^{n} = \frac{1}{(1+1/n)^{n}} \to \frac{1}{e}.\]

O limite não é óbvio até o passo \(n^{n}/(n+1)^{n}\), que é a razão pela qual fatoriais e potências são os sujeitos naturais do teste: a razão cancela quase tudo.

Uma razão maior que 1 se parece com o mesmo cálculo. Para \(\sum n!/2^{n}\) a razão é \((n+1)/2 \to \infty\), então os termos crescem e a série diverge. Para \(\sum 2^{n}/n!\) a razão é \(2/(n+1) \to 0\), então converge, que é o mesmo par de termos com a fração invertida.

O teste é inútil para uma \(p\)-série. Com \(a_{n} = 1/n^{p}\),

\[\frac{a_{n+1}}{a_{n}} = \left(\frac{n}{n+1}\right)^{p} = \left(1+\frac{1}{n}\right)^{-p} \to 1,\]

então todo \(p\) dá \(L=1\) e o teste não consegue separar a série harmônica de \(\sum 1/n^{2}\). O mesmo colapso acontece para qualquer função racional de \(n\), porque a razão de dois polinômios de mesmo grau tende a 1.

## Quando é inconclusivo

O caso \(L=1\) não é uma lacuna na prova, mas uma afirmação sobre a fronteira: fatores de crescimento que tendem a 1 são exatamente os que uma comparação geométrica não consegue resolver, então a resposta depende de quão rápido ocorre a aproximação a 1. É por isso que a \(p\)-série fica na linha, convergindo para \(p>1\) e divergindo para \(p\le1\).

O teste da raiz resolve alguns dos mesmos casos e às vezes informa onde a razão não consegue: com \(L' = \limsup |a_{n}|^{1/n}\), as conclusões \(L'<1\) e \(L'>1\) são as mesmas da razão, mas o limite superior existe com mais frequência. Para séries cujos termos contêm potências \(n\)-ésimas, a raiz é o cálculo mais curto, porque \(|a_{n}|^{1/n}\) elimina a potência enquanto a razão a mantém.

O que resta depois de ambos é uma comparação genuinamente de fronteira. \(\sum 1/(n\log n)\) tem limite 1 tanto pela razão quanto pela raiz, e diverge apenas porque o teste da integral consegue enxergar o logaritmo; \(\sum 1/(n(\log n)^{2})\) converge pelo mesmo motivo. Nenhuma razão consegue separar esses dois, que é a leitura honesta de \(L=1\): o teste lhe disse que os termos decaem, e nada sobre quão rápido.
