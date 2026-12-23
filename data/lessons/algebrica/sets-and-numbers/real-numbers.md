# Números Reais

![Representação dos números reais na reta numérica](svg/number-line-real.svg)

## Estrutura de corpo e de ordem

Os números reais são introduzidos como uma estrutura caracterizada pela combinação de propriedades algébricas e de ordem. Essas propriedades determinam seu comportamento e a distinguem de todos os outros corpos numéricos. Os números reais formam um corpo em relação à adição e à multiplicação. Isso significa que ambas as operações são associativas e comutativas, a multiplicação é distributiva em relação à adição, e todo número real não nulo admite um inverso multiplicativo. O elemento neutro da adição é 0 e o elemento neutro da multiplicação é 1. Os axiomas algébricos que sustentam essa estrutura são discutidos em detalhe em Propriedades dos Números Reais. Além de sua estrutura algébrica, \(\mathbb{R}\) carrega uma relação de ordem total, denotada por \(<\): para quaisquer dois elementos \(x, y \in \mathbb{R}\), vale exatamente uma das três relações a seguir:

\[
x < y \qquad x = y \qquad y < x
\]

A ordem é compatível com as operações do corpo.

+ Se \(x < y\), então \(x + z < y + z\) para todo \(z \in \mathbb{R}\)
+ Se \(x < y\) e \(z > 0\), então \(xz < yz\)

Um corpo munido de uma ordem total que satisfaz essas condições de compatibilidade é um corpo ordenado. Tanto \(\mathbb{Q}\) quanto \(\mathbb{R}\) são corpos ordenados (o que separa os dois é a propriedade de completude introduzida a seguir).

## A reta real

Os números reais admitem uma interpretação geométrica que torna clara sua ordem e sua completude. Fixe um ponto arbitrário sobre uma reta e rotule-o com 0. Fixe um segundo ponto à sua direita e rotule-o com 1. Cada número real \(x\) corresponde então a um único ponto da reta: os números positivos ficam à direita do 0, os negativos à esquerda, a uma distância da origem igual ao valor absoluto \(|x|\). Essa correspondência é uma bijeção entre \(\mathbb{R}\) e os pontos da reta e preserva a ordem. Vale \(x < y\) se, e somente se, o ponto correspondente a \(x\) está à esquerda do ponto correspondente a \(y\).

## O axioma da completude

A propriedade que distingue \(\mathbb{R}\) de \(\mathbb{Q}\) é a completude. Ela expressa a ausência de lacunas. Toda posição da reta numérica que pudesse ser aproximada por uma sequência de números racionais é de fato ocupada por um número real. Os números racionais, em contrapartida, deixam a reta com infinitas lacunas, uma para cada valor irracional.

A formulação apoia-se na noção de cota superior. Diz-se que um subconjunto \(S \subseteq \mathbb{R}\) é limitado superiormente se existe um número real \(M\) tal que \(x \leq M\) para todo \(x \in S\). Um número \(M\) nessas condições é chamado de cota superior de \(S\). Quando existe a menor cota superior, ela é chamada de supremo de \(S\), ou menor cota superior, e é denotada por \(\sup S\).

O axioma da completude dos números reais pode ser enunciado assim: todo subconjunto não vazio de \(\mathbb{R}\) limitado superiormente tem supremo em \(\mathbb{R}\). Esse enunciado é conhecido como propriedade do supremo. Os números racionais não a satisfazem. Para ver por quê, considere o conjunto a seguir:

\[
S = \\{ q \in \mathbb{Q} : q^2 < 2 \\}
\]

Esse conjunto é não vazio e limitado superiormente em \(\mathbb{Q}\), mas não tem menor cota superior em \(\mathbb{Q}\). O valor \(\sqrt{2}\), que desempenha o papel de \(\sup S\), é irracional e, portanto, está ausente de \(\mathbb{Q}\). Em \(\mathbb{R}\), o número \(\sqrt{2}\) existe e tem-se \(\sup S = \sqrt{2}\).

Uma noção simétrica se aplica a conjuntos limitados inferiormente. Um subconjunto \(S \subseteq \mathbb{R}\) é limitado inferiormente se existe \(m \in \mathbb{R}\) tal que \(x \geq m\) para todo \(x \in S\). A maior cota inferior, ou ínfimo, é denotada por \(\inf S\). O axioma da completude implica que todo subconjunto não vazio de \(\mathbb{R}\) limitado inferiormente tem ínfimo em \(\mathbb{R}\).

## A propriedade arquimediana

Uma consequência da completude é a propriedade arquimediana de \(\mathbb{R}\). Ela afirma que, para todo número real \(x\), existe um número natural \(n\) tal que \(n > x\). De modo equivalente, o conjunto dos números naturais \(\mathbb{N}\) não é limitado superiormente em \(\mathbb{R}\). O argumento é o seguinte.

+ Suponha, por contradição, que \(\mathbb{N}\) fosse limitado superiormente em \(\mathbb{R}\).
+ Pelo axioma da completude, \(\mathbb{N}\) teria então um supremo, que chamamos de \(s = \sup \mathbb{N}\).
+ Como \(s - 1 < s\), o número \(s - 1\) não é cota superior de \(\mathbb{N}\), logo existe \(n \in \mathbb{N}\) com \(n > s - 1\).
+ Segue que \(n + 1 > s\). Como \(n + 1 \in \mathbb{N}\), isso contradiz o fato de \(s\) ser cota superior de \(\mathbb{N}\).

Para ilustrar a propriedade concretamente, considere o número real \(x = 7,4\). A propriedade arquimediana garante a existência de um número natural maior que \(x\): como \(8 > 7,4\), o menor natural nessas condições é \(n = 8\). O resultado, elementar como parece, depende da completude de \(\mathbb{R}\) e falha em corpos ordenados que não a satisfazem.

## Cortes de Dedekind

Um corte de Dedekind é um subconjunto \(A \subseteq \mathbb{Q}\) que satisfaz três condições: \(A\) é não vazio e \(A \neq \mathbb{Q}\). Se \(q \in A\) e \(p < q\), então \(p \in A\), e \(A\) não tem elemento máximo. O conjunto \(\mathbb{R}\) é então definido como a coleção de todos os cortes de Dedekind de \(\mathbb{Q}\).

Para ilustrar, o número racional \(r \in \mathbb{Q}\) corresponde ao corte \(A_r = \\{ q \in \mathbb{Q} : q < r \\}\). Um número irracional como \(\sqrt{2}\) corresponde, em vez disso, ao corte:

\[
A = \\{ q \in \mathbb{Q} : q < 0 \\} \cup \\{ q \in \mathbb{Q} : q > 0 \text{ e } q^2 < 2 \\}.
\]

Esse conjunto satisfaz as três condições, mas não tem supremo racional em \(\mathbb{Q}\): o corte recorta uma posição na reta racional onde nenhum número racional se encontra, e é precisamente essa lacuna que a construção preenche ao declarar que o próprio \(A\) é um número real.


A estrutura algébrica de \(\mathbb{R}\) é então construída diretamente a partir de operações conjuntistas sobre os cortes. A adição é definida por:

\[
A + B = \\{ p + q : p \in A,\\, q \in B \\}
\]

A ordem é dada pela inclusão: \(A \leq B\) se, e somente se, \(A \subseteq B\). Verifica-se que essas definições tornam \(\mathbb{R}\) um corpo totalmente ordenado. A completude de \(\mathbb{R}\) nessa construção tem a seguinte demonstração: dada uma coleção não vazia \(S\) de cortes limitada superiormente, o supremo é a união \(\bigcup_{A \in S} A\), que é ela própria um corte e é, por construção, a menor cota superior de \(S\).

> A construção de Dedekind edifica os números reais apenas a partir da estrutura de ordem de \(\mathbb{Q}\). Sua principal contribuição é mostrar que a completude de \(\mathbb{R}\) é consequência de preencher todas as lacunas que a ordem racional deixa abertas.

## Construção por sequências de Cauchy

Uma segunda construção de \(\mathbb{R}\) parte de uma limitação de \(\mathbb{Q}\). Nem toda sequência de Cauchy de números racionais converge para um número racional. Uma sequência \((x_n)_{n \in \mathbb{N}}\) em \(\mathbb{Q}\) é uma sequência de Cauchy se, para todo \(\varepsilon \in \mathbb{Q}^+\), existe \(N \in \mathbb{N}\) tal que:

\[
m, n \geq N \implies |x_m - x_n| < \varepsilon
\]

Os termos da sequência se aglomeram sem que a sequência precise se referir a um limite, que pode ainda não existir em \(\mathbb{Q}\). A sequência de aproximações racionais de \(\sqrt{2}\) é um exemplo clássico:

\[
\left(1,\, \frac{3}{2},\, \frac{7}{5},\, \frac{17}{12},\, \ldots\right)
\]

Ela é de Cauchy em \(\mathbb{Q}\), mas seu limite está fora de \(\mathbb{Q}\). Duas sequências de Cauchy \((x_n)\) e \((y_n)\) em \(\mathbb{Q}\) são declaradas equivalentes se sua diferença tende a zero:

\[
(x_n) \sim (y_n) \iff \lim_{n \to \infty} |x_n - y_n| = 0
\]

Verifica-se que \(\sim\) é uma relação de equivalência. Os números reais são então definidos como o conjunto das classes de equivalência:

\[
\mathbb{R} := C/{\sim}
\]

\(C\) denota a coleção de todas as sequências de Cauchy em \(\mathbb{Q}\). A adição e a multiplicação são definidas termo a termo:

\[[(x_n)] + [(y_n)] = [(x_n + y_n)]\]
\[ [(x_n)] \cdot [(y_n)] = [(x_n y_n)]\]

Essas operações estão bem definidas, ou seja, não dependem da escolha do representante. A ordem é dada por \([(x_n)] \leq [(y_n)]\) quando \((x_n) \sim (y_n)\) ou existe \(N \in \mathbb{N}\) tal que \(x_n < y_n\) para todo \(n \geq N\). Os números racionais se imergem em \(\mathbb{R}\) por meio de \(q \mapsto [(q, q, q, \ldots)]\), preservando tanto as operações quanto a ordem.

O número real \(\sqrt{2}\), por exemplo, é a classe de equivalência de qualquer sequência de Cauchy de racionais que converge para ele, como \((1, 1,4, 1,41, 1,414, \ldots)\). Duas sequências assim satisfazem \((x_n) \sim (y_n)\) e, portanto, definem o mesmo número real. A completude nessa construção significa que toda sequência de Cauchy de números reais converge para um número real. As construções de Dedekind e de Cauchy são isomorfas como corpos ordenados completos (elas descrevem exatamente o mesmo objeto matemático).

## Consequências da completude

Os números racionais são densos em \(\mathbb{R}\): entre quaisquer dois números reais distintos existe um número racional. Em termos mais formais, para todo \(x, y \in \mathbb{R}\) com \(x < y\), existe \(q \in \mathbb{Q}\) tal que \(x < q < y\). Isso decorre da propriedade arquimediana. Dados \(x < y\), encontra-se um número natural \(n\) que satisfaz \(n(y - x) > 1\) e, entre os inteiros \(m\) com \(m > nx\), pode-se identificar um para o qual vale \(x < m/n < y\).

Apesar da densidade de \(\mathbb{Q}\) em \(\mathbb{R}\), os dois conjuntos diferem em cardinalidade. Os números racionais são enumeráveis, ou seja, seus elementos podem ser colocados em correspondência biunívoca com os números naturais. Os números reais são não enumeráveis, pois tal correspondência não existe. Esse resultado implica que os números irracionais, que formam o conjunto \(\mathbb{R} \setminus \mathbb{Q}\), constituem a esmagadora maioria da reta real.

O teorema de Bolzano-Weierstrass é outra consequência da completude. Ele afirma que toda sequência limitada de números reais tem uma subsequência convergente. Esse resultado garante que conjuntos infinitos limitados não podem se espalhar indefinidamente sem se acumular em algum ponto, e sustenta a teoria dos limites, das funções contínuas e da compacidade em \(\mathbb{R}\).

## Unicidade de \(\mathbb{R}\)

O sistema dos números reais é o único corpo ordenado completo. Quaisquer dois corpos ordenados completos são isomorfos como corpos ordenados, e o isomorfismo entre eles é único. Isso significa que \(\mathbb{R}\) não é apenas uma entre muitas completações possíveis de \(\mathbb{Q}\), mas a única, a menos de uma bijeção que preserva a estrutura.

## Intervalos

Entre os subconjuntos de \(\mathbb{R}\), os intervalos ocupam um papel central. Um intervalo é um subconjunto \(I \subseteq \mathbb{R}\) com a propriedade de que, sempre que dois pontos pertencem a ele, todo ponto situado entre eles também pertence a ele. Os intervalos podem ser limitados, como o intervalo aberto \((a, b)\) ou o intervalo fechado \([a, b]\), ou ilimitados, como \([a, +\infty)\) ou \((-\infty, b)\). A reta real inteira é ela própria um intervalo, denotado por \((-\infty, +\infty)\).
