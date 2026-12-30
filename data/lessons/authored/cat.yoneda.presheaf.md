# Pré-feixes

Um pré-feixe sobre uma categoria é um funtor contravariante em conjuntos, de modo que associa um conjunto de seções a cada objeto e aplicações de restrição a cada morfismo. Pré-feixes aparecem como feixes, como os valores do mergulho de Yoneda e como os objetos da categoria de funtores que realiza qualquer categoria concretamente. Esta lição define pré-feixes, conta-os em categorias discretas e finas e estuda transformações naturais entre eles.

## Definição e notação

Um **pré-feixe** sobre uma categoria pequena $\mathcal{C}$ com valores em uma categoria $\mathcal{D}$ é um funtor $F:\mathcal{C}^{\mathrm{op}}\to\mathcal{D}$. Quando $\mathcal{D}=\mathbf{Set}$, ele associa a cada objeto $c$ um conjunto $F(c)$ e a cada morfismo $f:c\to d$ uma aplicação de restrição $F(f):F(d)\to F(c)$ satisfazendo $F(1_c)=1_{F(c)}$ e $F(g\circ f)=F(f)\circ F(g)$.

## Pré-feixes como funtores contravariantes

Se $\mathcal{C}$ é uma categoria discreta sobre $n$ objetos, não há morfismos além das identidades, de modo que um pré-feixe em conjuntos é apenas uma escolha de um conjunto para cada objeto. Se cada objeto escolhe um subconjunto de um conjunto fixo de $k$ elementos, então cada objeto tem $2^k$ escolhas e a independência sobre os $n$ objetos dá $(2^k)^n=2^{nk}$ pré-feixes. De modo mais geral, um pré-feixe em uma categoria discreta sobre $m$ objetos tem $m^n$ objetos.

## Pré-feixes com valores em um poset

Um pré-feixe de uma categoria fina $\mathcal{C}$ para uma categoria em cadeia $\mathcal{D}$ é um funtor contravariante entre categorias finas, portanto uma aplicação que inverte a ordem. Para uma cadeia com $n$ elementos como fonte e uma cadeia com $m$ elementos como alvo, as aplicações que invertem a ordem estão em bijeção com as aplicações que preservam a ordem ao inverter o alvo. O número é, portanto, $\binom{n+m-1}{n}$.

## Transformações naturais de pré-feixes

Um morfismo de pré-feixes é uma transformação natural. Na categoria discreta com $n$ objetos, suponha que $F$ associe um conjunto de $k$ elementos a cada objeto e $G$ associe um conjunto de $m$ elementos a cada objeto. Uma transformação natural tem uma função componente $F(i)\to G(i)$ em cada objeto, dando $m^k$ escolhas por objeto, e a fonte discreta não tem restrições de naturalidade. Logo, há $(m^k)^n=m^{kn}$ transformações naturais de $F$ para $G$.

## Teorema e esboço de prova

**Proposição.** Os pré-feixes sobre $\mathcal{C}$ com valores em $\mathcal{D}$ formam uma categoria com transformações naturais como morfismos, e o mergulho de Yoneda envia cada objeto a um pré-feixe representável.

- Prova. A composição de transformações naturais é a composição componente a componente dos morfismos em $\mathcal{D}$, de modo que a associatividade e as identidades decorrem das de $\mathcal{D}$. Para um objeto $A$ de $\mathcal{C}$, a atribuição $x\mapsto\operatorname{Hom}_{\mathcal{C}}(x,A)$ é funtorial porque a pré-composição inverte as flechas e preserva composição e identidades. Assim, é um pré-feixe, e um morfismo $A\to B$ dá uma transformação natural por pós-composição.

## Exemplo resolvido

Para uma categoria discreta sobre 3 objetos, escolher um subconjunto de um conjunto fixo de 2 elementos em cada objeto dá $(2^2)^3=4^3=64$ pré-feixes. O número de pré-feixes de uma cadeia de 3 elementos para uma cadeia de 4 elementos é $\binom{3+4-1}{3}=\binom{6}{3}=20$. Em uma categoria discreta sobre 2 objetos, pré-feixes com valores de 2 elementos e valores de 3 elementos têm $(3^2)^2=81$ transformações naturais entre eles.

## Contraexemplo e erro comum

Nem todo pré-feixe é representável. O pré-feixe constante com valor o conjunto vazio sobre uma categoria não vazia não é representável porque qualquer pré-feixe representável tem uma seção $1_A$ em $A$, de modo que seu valor em $A$ é não vazio. Os pré-feixes representáveis formam uma subcategoria plena da categoria de pré-feixes, mas não a esgotam.

### Erro comum

Um erro comum é chamar os pré-feixes de funtores covariantes sobre $\mathcal{C}$. Por convenção, um pré-feixe é contravariante, $F:\mathcal{C}^{\mathrm{op}}\to\mathbf{Set}$, de modo que as aplicações de restrição vão no sentido contrário ao dos morfismos. Confundir pré-feixes com funtores covariantes inverte a ordem da composição em toda equação de restrição.

## Conceitos relacionados

Esta lição se apoia em funtores contravariantes e categorias de funtores. Ela leva a categorias de pré-feixes, feixes sobre espaços topológicos, o mergulho de Yoneda e a categoria de elementos.
