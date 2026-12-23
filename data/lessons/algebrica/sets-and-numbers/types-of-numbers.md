# Tipos de Números

![Diagrama de Venn dos sistemas numéricos](svg/number-types-venn.svg)

## Introdução

Os números organizam-se em famílias aninhadas, cada uma estendendo a anterior para acomodar quantidades que a família menor não consegue representar. Os principais conjuntos numéricos, listados em ordem de inclusão, são os números naturais \(\mathbb{N},\) os números inteiros \(\mathbb{Z},\) os números racionais \(\mathbb{Q},\) os números reais \(\mathbb{R},\) e os números complexos \(\mathbb{C}\). Os números irracionais \(\mathbb{I}\) ocupam uma posição complementar dentro de \(\mathbb{R}\), em vez de formarem um degrau separado na hierarquia. As relações de inclusão entre esses conjuntos são as seguintes.

\[
\mathbb{N} \subset \mathbb{Z} \subset \mathbb{Q} \subset \mathbb{R} \subset \mathbb{C}, \qquad \mathbb{I} \subset \mathbb{R}
\]

A estrutura desses conjuntos reflete como cada extensão resolve uma limitação da anterior, até que se chega a \(\mathbb{C}\), dentro do qual toda equação polinomial tem solução.

## Números naturais

O conjunto dos números naturais, denotado por \(\mathbb{N}\), é a coleção dos números inteiros não negativos usados para contar quantidades discretas.

\[
\mathbb{N} = \\{0, 1, 2, 3, 4, \ldots\\}
\]

Cada elemento é obtido somando um ao anterior, começando de 0. Como os números naturais expressam quantos elementos uma coleção contém, eles também são chamados de números cardinais. Se o zero pertence a \(\mathbb{N}\) é uma questão de convenção que varia entre tradições; as duas escolhas mais comuns estão registradas abaixo:

\[\mathbb{N}_0 = \\{0, 1, 2, 3, \ldots\\}\]
\[ \mathbb{N}^+ = \\{1, 2, 3, \ldots\\}\]

Do ponto de vista dos fundamentos, \(\mathbb{N}\) é o menor conjunto indutivo contido em \(\mathbb{R}\): ele contém 0 e, sempre que contém um elemento \(n\), também contém \(n+1\). Essa propriedade é a base do princípio da indução matemática.

## Números inteiros

O conjunto dos números inteiros, denotado por \(\mathbb{Z}\), estende \(\mathbb{N}\) acrescentando um oposto negativo a cada número natural positivo:

\[
\mathbb{Z} = \\{\ldots, -3, -2, -1, 0, 1, 2, 3, \ldots\\}
\]

Todo número inteiro é positivo, negativo ou zero. O conjunto \(\mathbb{Z}\) pode ser expresso como a união dos números naturais e de seus opostos:

\[
\mathbb{Z} = \mathbb{N} \cup \\{-n : n \in \mathbb{N}^+\\}
\]

A passagem de \(\mathbb{N}\) para \(\mathbb{Z}\) faz com que a subtração esteja sempre bem definida: para quaisquer \(a, b \in \mathbb{Z}\), a diferença \(a - b\) é novamente um número inteiro. Um verbete dedicado aborda as propriedades dos números inteiros em detalhe.

## Números racionais

O conjunto dos números racionais, denotado por \(\mathbb{Q}\), consiste em todos os números que podem ser expressos como uma razão de dois números inteiros com denominador não nulo:

\[
\mathbb{Q} = \left\\{ \frac{p}{q} : p, q \in \mathbb{Z},\\; q \neq 0 \right\\}
\]

Todo número inteiro é racional, pois qualquer \(n \in \mathbb{Z}\) pode ser escrito como \(n/1\). A expansão decimal de um número racional é exata ou eventualmente periódica: por exemplo, \(1/4 = 0,25\) e \(1/3 = 0,333\ldots\) Os seguintes são mais exemplos de números racionais.

\[
\frac{-5}{4}, \quad \frac{12}{7}, \quad -8, \quad \frac{25}{19}
\]

A passagem de \(\mathbb{Z}\) para \(\mathbb{Q}\) faz com que a divisão por qualquer número inteiro não nulo esteja sempre bem definida.

## Números irracionais

Um número real é chamado de irracional se não pode ser expresso como uma razão de dois números inteiros. O conjunto dos números irracionais é denotado por \(\mathbb{I}\), e satisfaz \(\mathbb{R} = \mathbb{Q} \cup \mathbb{I}\) com \(\mathbb{Q} \cap \mathbb{I} = \emptyset\). A expansão decimal de um número irracional é não terminante e não periódica. Exemplos familiares incluem os seguintes.

\[
\sqrt{2}, \quad \sqrt{3}, \quad \pi, \quad e, \quad -\sqrt[3]{5}
\]

A irracionalidade de \(\sqrt{2}\) é um dos resultados mais antigos da matemática e admite uma prova concisa por contradição. Supondo \(\sqrt{2} = p/q\) na forma irredutível, chega-se à conclusão de que tanto \(p\) quanto \(q\) são pares, contradizendo a hipótese. Os números \(\pi\) e \(e\) são irracionais, mas pertencem a uma classe ainda mais distinta: são transcendentes, ou seja, não são raízes de nenhum polinômio não nulo com coeficientes racionais.

## Números reais

O conjunto dos números reais, denotado por \(\mathbb{R}\), é a união dos números racionais e irracionais.

\[
\mathbb{R} = \mathbb{Q} \cup \mathbb{I}
\]

A passagem de \(\mathbb{Q}\) para \(\mathbb{R}\) preenche as lacunas deixadas pelos racionais,
garantindo que toda sequência convergente tenha um limite dentro do conjunto. Todo número real admite uma representação decimal da seguinte forma.

\[
\left\\{ p,\alpha\_0\alpha_1\alpha\_2\alpha\_3\ldots : p \in \mathbb{Z},\\; \alpha\_k \in \\{0,1,2,\ldots,9\\},\\; \forall\\,k \in \mathbb{N} \right\\}
\]

Nessa representação, os componentes são interpretados da seguinte forma:

- \(p \in \mathbb{Z}\) é a parte inteira, que pode ser positiva, negativa ou zero.
- \(\alpha_0, \alpha_1, \alpha_2, \ldots\) são os algarismos decimais, cada um pertencendo a \(\{0, 1, \ldots, 9\}\).
- O índice \(k \in \mathbb{N}\) percorre todos os números naturais, de modo que a expansão decimal continua indefinidamente.

Para os números racionais, a expansão decimal é eventualmente periódica. Para os números irracionais, ela é não terminante e não periódica.


Geometricamente, \(\mathbb{R}\) corresponde aos pontos de uma reta contínua, a reta real, sem lacunas.

A completude é o que distingue \(\mathbb{R}\) de \(\mathbb{Q}\): a sequência de aproximações racionais de \(\sqrt{2}\), por exemplo, não tem limite dentro de \(\mathbb{Q}\), mas seu limite existe em \(\mathbb{R}\). O tópico dos supremos é tratado no verbete sobre supremo e ínfimo.

O conjunto \(\mathbb{R}\) também é totalmente ordenado: para quaisquer dois números reais \(x\) e \(y\), exatamente uma das relações \(x < y\), \(x = y\) ou \(x > y\) é válida. Além disso, \(\mathbb{R}\) satisfaz a propriedade arquimediana: para todo número real \(x\) existe um número natural \(n\) tal que \(n > x\). Isso descarta a existência de elementos infinitamente grandes ou infinitamente pequenos dentro de \(\mathbb{R}\).

Uma outra distinção estrutural separa \(\mathbb{Q}\) de \(\mathbb{R}\) no nível da cardinalidade. Os números racionais formam um conjunto enumerável, ou seja, seus elementos podem ser colocados em correspondência biunívoca com \(\mathbb{N}\). Os números reais, por outro lado, são não enumeráveis: tal correspondência não existe, como mostra o argumento diagonal de Cantor. Nesse sentido preciso, os números irracionais constituem a vasta maioria da reta real. As propriedades do sistema dos números reais são discutidas mais adiante no verbete sobre propriedades dos números reais.

Como o zero não carrega sinal, ele não pertence nem aos reais positivos nem aos negativos. Por esse motivo, a seguinte terminologia é padrão: um número real não negativo satisfaz \(x \geq 0\), enquanto um número real não positivo satisfaz \(x \leq 0\).

## Números algébricos e transcendentes

Um número real é chamado de algébrico se é raiz de algum polinômio não nulo com coeficientes racionais, e transcendente caso contrário. O conjunto dos números algébricos é denotado por \(\mathbb{A}\), e todo número real pertence a exatamente uma das duas classes:

\[\mathbb{R} = \mathbb{A} \cup (\mathbb{R} \setminus \mathbb{A})\]
\[ \mathbb{A} \cap (\mathbb{R} \setminus \mathbb{A}) = \emptyset\]

Todo número racional \(p/q\) é algébrico, pois é raiz do polinômio linear \(qx - p\). Vários números irracionais familiares também são algébricos: \(\sqrt{2}\) é raiz de \(x^2 - 2\), e \(\sqrt[3]{5}\) é raiz de \(x^3 - 5\). A classificação em números algébricos e transcendentes é, portanto, independente da classificação em racionais e irracionais, e produz uma partição mais fina de \(\mathbb{R}\):

\[
\mathbb{Q} \subset \mathbb{A}, \qquad \mathbb{A} \setminus \mathbb{Q} \subset \mathbb{I}
\]

Os números transcendentes são os números reais que estão fora de \(\mathbb{A}\). Os dois exemplos mais importantes são \(\pi\) e \(e.\)

> O conjunto \(\mathbb{A}\) é enumerável, porque os polinômios com coeficientes racionais formam uma família enumerável e cada polinômio tem um número finito de raízes. Como \(\mathbb{R}\) é não enumerável, os números transcendentes formam um conjunto não enumerável e, nesse sentido, quase todo número real é transcendente, ainda que exemplos explícitos sejam comparativamente raros.

## Números complexos

O conjunto dos números complexos, denotado por \(\mathbb{C}\), estende \(\mathbb{R}\) introduzindo um elemento \(i\) que satisfaz \(i^2 = -1\). Todo número complexo tem a forma

\[
z = a + bi
\]

onde \(a\) e \(b\) são números reais, chamados respectivamente de parte real e parte imaginária de \(z\). Quando \(b = 0\), o número se reduz a um número real, de modo que \(\mathbb{R} \subset \mathbb{C}\). Quando \(a = 0\) e \(b \neq 0\), o número é chamado de puramente imaginário.

A passagem para \(\mathbb{C}\) torna possível extrair raízes quadradas de números negativos e, mais geralmente, fatorar completamente todo polinômio: pelo teorema fundamental da álgebra, todo polinômio não constante com coeficientes complexos tem pelo menos uma raiz em \(\mathbb{C}\). Essa propriedade de fechamento não é compartilhada por \(\mathbb{R}\): o polinômio \(x^2 + 1\), por exemplo, não tem raízes reais. Um tratamento completo dos números complexos é dado no verbete sobre números complexos.
