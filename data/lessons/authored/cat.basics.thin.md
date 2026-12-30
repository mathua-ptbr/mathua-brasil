# Categorias finas e monoides

Uma categoria fina tem no máximo um morfismo entre quaisquer dois objetos, de modo que seus objetos formam uma pré-ordem e sua composição é forçada pela transitividade. Uma categoria com um único objeto é um monoide, ligando a teoria das categorias à álgebra. Esta aula descreve ambos os casos especiais, conta morfismos em pré-ordens finitas e conta funtores entre categorias finas e monoides cíclicos.

## Definição e notação

Uma categoria é **fina** quando cada hom-conjunto $\operatorname{Hom}(x,y)$ tem no máximo um elemento. Uma categoria fina cujos objetos satisfazem $x\le y$ exatamente quando existe um morfismo $x\to y$ é uma pré-ordem; a identidade fornece a reflexividade e a composição fornece a transitividade. Um **monoide** é uma categoria com um único objeto. Seus morfismos formam um conjunto com uma operação binária associativa e um elemento neutro, e os funtores entre categorias com um único objeto são homomorfismos de monoides.

## Categorias finas como pré-ordens

Uma categoria fina finita proveniente de uma ordem parcial tem um morfismo $x\to y$ para cada par comparável $x\le y$, incluindo os pares de identidade $x\le x$. Para uma cadeia de $n$ elementos há $n(n+1)/2$ morfismos. Para um produto de uma cadeia com $a$ elementos e uma cadeia com $b$ elementos, a comparabilidade é coordenada a coordenada, de modo que o número de pares ordenados comparáveis é $\frac{a(a+1)}{2}\cdot\frac{b(b+1)}{2}$.

## Funtores entre categorias finas

Um funtor entre categorias finas preserva identidades e composição, o que é exatamente a condição de ser preservador de ordem. Uma aplicação que preserva a ordem de uma cadeia de $m$ elementos para uma cadeia de $n$ elementos é uma sequência não decrescente de comprimento $m$ com valores em $\{1,\dots,n\}$. A contagem por estrelas e barras fornece $\binom{m+n-1}{m}$ tais aplicações. Em particular, todo funtor entre categorias finas é fiel, pois cada hom-conjunto tem no máximo um elemento.

## Monoides como categorias com um único objeto

Ver um monoide ou grupo como uma categoria com um único objeto transforma homomorfismos de monoides em funtores. Para grupos cíclicos $C_m$ e $C_n$, um homomorfismo de grupos $C_m\to C_n$ envia o gerador a um elemento cuja ordem divide tanto $m$ quanto $n$. O número de tais elementos, e portanto o número de funtores, é $\gcd(m,n)$. Este exemplo mostra que as categorias de funtores e a linguagem categórica se aplicam à álgebra comum.

## Teorema e esboço de prova

**Proposição.** Uma categoria fina é uma pré-ordem e um funtor entre categorias finas é precisamente uma aplicação monótona.

- Prova. Defina $x\le y$ para significar que $\operatorname{Hom}(x,y)$ é não vazio. O morfismo identidade fornece $x\le x$ e a composição de um morfismo $x\to y$ com um $y\to z$ fornece $x\le z$, de modo que $\le$ é uma pré-ordem. Como cada hom-conjunto tem no máximo um elemento, não há nada a verificar quanto à igualdade de compostos além da associatividade, que é herdada dos axiomas de categoria e é automática para uma relação. Um funtor $F$ preserva identidades e compostos, de modo que $x\le y$ implica $F(x)\le F(y)$; reciprocamente, qualquer aplicação monótona se estende de modo único a um funtor enviando a única flecha à única flecha.

## Exemplo resolvido

Uma categoria fina proveniente de uma cadeia de 4 elementos tem $4\cdot5/2=10$ morfismos. O produto de uma cadeia de 3 elementos e uma cadeia de 2 elementos tem $(3\cdot4/2)(2\cdot3/2)=6\cdot3=18$ morfismos. O número de aplicações que preservam a ordem de uma cadeia de 3 elementos para uma cadeia de 4 elementos é $\binom{3+4-1}{3}=\binom{6}{3}=20$. Considere $C_6$ e $C_9$ como categorias com um único objeto; o número de funtores $C_6\to C_9$ é $\gcd(6,9)=3$.

## Contraexemplo e erro comum

Nem toda categoria com poucos morfismos é fina. A categoria com um único objeto cujos endomorfismos são o grupo cíclico de ordem 3 tem três morfismos do objeto para si mesmo, de modo que é um monoide, mas não uma categoria fina. Em uma categoria fina, o monoide de endomorfismos de cada objeto é trivial, contendo apenas a identidade.

### Erro comum

Um erro comum é pensar que uma pré-ordem e uma ordem parcial coincidem. A categoria fina associada a uma pré-ordem pode ter objetos distintos isomorfos quando $x\le y$ e $y\le x$ sem $x=y$; seu esqueleto é a ordem parcial correspondente. Confundir uma categoria fina com um poset antissimétrico causa contagens incorretas de morfismos e esqueletos.

## Conceitos relacionados

Esta aula se baseia em categorias e composição e em ordens parciais. Ela conduz a grupoides, esqueletos e ao mergulho de Yoneda, que recupera uma pré-ordem como uma categoria de pré-feixes sobre uma categoria pequena.
