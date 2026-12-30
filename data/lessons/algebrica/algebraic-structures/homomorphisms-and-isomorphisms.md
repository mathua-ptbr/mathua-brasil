## A ideia geral

Toda estrutura algébrica considerada aqui tem um conjunto subjacente, uma ou mais operações como adição, multiplicação ou multiplicação por escalar e, às vezes, elementos distinguidos como uma identidade ou um zero.

Um homomorfismo é uma função entre duas estruturas algébricas do mesmo tipo. Ele comuta com cada operação e preserva cada elemento distinguido exigido pela definição. As condições precisas dependem de as estruturas serem grupos, anéis, módulos ou espaços vetoriais. A injetividade e a sobrejetividade são propriedades separadas e não fazem parte da definição.

> Na teoria das categorias, as estruturas algébricas são objetos e seus homomorfismos são morfismos. Nessa linguagem, núcleos, imagens e quocientes têm definições comuns sempre que a categoria possui as construções necessárias.

## Homomorfismos para estruturas algébricas padrão

Um grupo é um conjunto com uma operação. Um homomorfismo de grupos $\varphi : (G, \cdot) \to (H, \star)$ é uma função tal que:

$$\varphi(a \cdot b) = \varphi(a) \star \varphi(b)$$

para todos $a, b \in G.$ Essa equação implica $\varphi(e_G) = e_H$ e $\varphi(a^{-1}) = \varphi(a)^{-1},$ de modo que não são necessárias condições separadas para identidades e inversos. De fato, $\varphi(e_G) = \varphi(e_G) \star \varphi(e_G),$ e o cancelamento em $H$ dá $\varphi(e_G) = e_H.$ Segue que $e_H = \varphi(a \cdot a^{-1}) = \varphi(a) \star \varphi(a^{-1}),$ o que dá $\varphi(a^{-1}) = \varphi(a)^{-1}.$

Um anel é um conjunto com duas operações. Um homomorfismo de anéis $\varphi : R \to S$ é uma função que satisfaz ambas:

$$\varphi(a + b) = \varphi(a) + \varphi(b)$$

$$\varphi(a \cdot b) = \varphi(a) \cdot \varphi(b)$$

para todos $a, b \in R.$ Para anéis com unidade, costuma-se acrescentar a condição $\varphi(1_R) = 1_S,$ que não é consequência das duas anteriores.

Um corpo é um anel comutativo com unidade no qual todo elemento não nulo é invertível. Um homomorfismo de corpos é um homomorfismo de anéis entre corpos que preserva a unidade. Todo homomorfismo de corpos é injetivo. Seu núcleo é um ideal do corpo de partida, logo é o ideal nulo ou o corpo inteiro. Como o homomorfismo preserva a unidade, seu núcleo não pode ser o corpo inteiro.

Um módulo sobre um anel $R$ é um grupo abeliano com uma multiplicação por escalar compatível por elementos de $R.$ Um homomorfismo de módulos $\varphi : M \to N,$ também chamado de aplicação $R$-linear, satisfaz:

$$\varphi(\mathbf{u} + \mathbf{v}) = \varphi(\mathbf{u}) + \varphi(\mathbf{v})$$

$$\varphi(r \cdot \mathbf{v}) = r \cdot \varphi(\mathbf{v})$$

para todos $\mathbf{u}, \mathbf{v} \in M$ e todos $r \in R.$ Uma aplicação linear entre espaços vetoriais é um homomorfismo de módulos cujo anel de escalares é um corpo.

> A definição para cada estrutura tem uma condição para cada operação que deve ser preservada. Um homomorfismo de grupos preserva a operação do grupo, um homomorfismo de anéis preserva a adição e a multiplicação, e um homomorfismo de módulos preserva a adição e a multiplicação por escalar.

## Ações de grupo e homomorfismos cíclicos

Suponha que um grupo $G$ aja sobre um conjunto $X.$ Cada elemento $g \in G$ define uma permutação $\rho(g)$ de $X$ por $\rho(g)(x) = g \cdot x.$ A atribuição $\rho : G \to \mathrm{Sym}(X)$ é um homomorfismo porque:

$$\rho(gh)(x) = (gh) \cdot x = g \cdot (h \cdot x) = \rho(g)(\rho(h)(x))$$

Assim $\rho(gh) = \rho(g) \circ \rho(h).$ Seu núcleo consiste nos elementos de $G$ que fixam todo ponto de $X.$ A ação é fiel se e somente se esse núcleo é $\{\ e_G \ \}.$

Seja $D_4$ o grupo de simetrias de um quadrado. Sua ação sobre os quatro vértices define um homomorfismo $\rho_V : D_4 \to S_4.$ Esse homomorfismo é injetivo porque uma simetria que fixa todos os quatro vértices é a identidade. Ele não é sobrejetivo porque $D_4$ tem 8 elementos, enquanto $S_4$ tem 24. A ação sobre as duas diagonais define um homomorfismo sobrejetivo $\rho_D : D_4 \to S_2.$ Seu núcleo tem quatro elementos: a identidade, o meio giro e as duas reflexões em relação às diagonais.

Todo elemento $a$ de um grupo $G$ define um homomorfismo $\eta_a : \mathbb{Z} \to G$ por $\eta_a(k) = a^k.$ A identidade $a^{k+l} = a^ka^l$ prova a propriedade de homomorfismo, e a imagem é o subgrupo cíclico $\langle a \rangle.$ Se $a$ tem ordem finita $m,$ então $\ker(\eta_a) = m\mathbb{Z}.$ Se $a$ tem ordem infinita, então $\ker(\eta_a) = \{\ 0 \ \}.$

Para um inteiro positivo $n,$ a aplicação de redução $q_n : \mathbb{Z} \to \mathbb{Z}/n\mathbb{Z}$ é definida por $q_n(k) = [k].$ Ela é um homomorfismo sobrejetivo com núcleo $n\mathbb{Z}.$ Para $G = \mathbb{Z}/n\mathbb{Z}$ e $a = [1],$ essa aplicação é $\eta_a.$

Se $G$ é abeliano e $n \in \mathbb{Z},$ a aplicação de potência $P_n : G \to G$ definida por $P_n(g) = g^n$ é um endomorfismo porque $(gh)^n = g^nh^n.$ Seu núcleo é $\{\ g \in G : g^n = e_G \ \}.$ Quando $n \neq 0,$ todo elemento desse núcleo tem ordem finita que divide $|n|,$ e todo elemento com tal ordem pertence ao núcleo. Quando $n = 0,$ o núcleo é todo o $G.$ Se $G$ é finito, $n > 0$ e $\gcd(n, |G|) = 1,$ então $P_n$ é um isomorfismo. Um elemento em seu núcleo tem ordem que divide tanto $n$ quanto $|G|,$ logo é a identidade. A aplicação é, portanto, injetiva, e uma aplicação injetiva de um conjunto finito nele mesmo é sobrejetiva. Consequentemente, cada $g \in G$ tem uma única raiz $n$-ésima em $G.$

## Núcleo e imagem

Para um homomorfismo de grupos, o núcleo é a pré-imagem da identidade no contradomínio. Para um homomorfismo de anéis, módulos ou espaços vetoriais, é a pré-imagem do zero. Se $e_B$ denota o elemento neutro relevante de $B,$ então:

$$\ker(\varphi) = \{\ a \in A : \varphi(a) = e_B \ \}$$

A imagem de $\varphi$ é:

$$\mathrm{im}(\varphi) = \{\ \varphi(a) : a \in A \ \}$$

O núcleo é um subgrupo normal quando $A$ é um grupo, um ideal quando $A$ é um anel e um submódulo quando $A$ é um módulo. A imagem é uma subestrutura de $B$ do mesmo tipo que $B.$ Para essas estruturas, $\varphi$ é injetiva se e somente se seu núcleo é trivial, ou seja, o subgrupo que contém apenas a identidade, o ideal nulo ou o submódulo nulo.

Para um homomorfismo de grupos $\varphi : (G, \cdot) \to (H, \star),$ imagens e pré-imagens de subgrupos são subgrupos. Se $A \leq G,$ então $\varphi(A)$ é um subgrupo de $H,$ pois produtos e inversos de elementos em $\varphi(A)$ permanecem em $\varphi(A).$ Se $B \leq H,$ então $\varphi^{-1}(B) = \{\ g \in G : \varphi(g) \in B \ \}$ é um subgrupo de $G,$ seja ou não $\varphi$ invertível. De fato, se $x, y \in \varphi^{-1}(B),$ então $\varphi(x \cdot y^{-1}) = \varphi(x) \star \varphi(y)^{-1} \in B,$ de modo que o critério de subgrupo se aplica. Tomando $A = G$ obtém-se $\mathrm{im}(\varphi),$ enquanto tomar $B = \{\ e_H \ \}$ dá $\ker(\varphi).$

Se $A$ é normal em $G$ e $\varphi$ é sobrejetiva, então $\varphi(A)$ é normal em $H.$ Dado $h \in H,$ escolha $g \in G$ com $\varphi(g) = h.$ Para todo $a \in A,$ temos $h\varphi(a)h^{-1} = \varphi(gag^{-1}) \in \varphi(A),$ pois $gag^{-1} \in A.$

O núcleo de um homomorfismo de grupos é normal. Se $x \in \ker(\varphi)$ e $g \in G,$ então:

$$\varphi(g \cdot x \cdot g^{-1}) = \varphi(g) \star \varphi(x) \star \varphi(g)^{-1} = e_H$$

Assim $g \ker(\varphi) g^{-1} \subseteq \ker(\varphi)$ para todo $g \in G.$ Substituindo $g$ por $g^{-1}$ obtém-se $g^{-1}\ker(\varphi)g \subseteq \ker(\varphi).$ Conjugando essa inclusão por $g$ obtém-se a inclusão reversa, logo $g\ker(\varphi)g^{-1} = \ker(\varphi).$ Reciprocamente, todo subgrupo normal $N \trianglelefteq G$ é um núcleo. A aplicação quociente $\pi : G \to G/N,$ definida por $\pi(g) = gN,$ tem núcleo $N.$

Para um corpo $F$ e um inteiro positivo $n,$ o determinante $\det : \mathrm{GL}(n, F) \to F^{\times}$ é um homomorfismo de grupos porque $\det(AB) = \det(A)\det(B).$ Ele é sobrejetivo, pois $\mathrm{diag}(a, 1, \ldots, 1)$ tem determinante $a$ para todo $a \in F^{\times}.$ Seu núcleo é o grupo linear especial $\mathrm{SL}(n, F),$ cujos elementos são as matrizes invertíveis com determinante 1. Portanto, $\mathrm{SL}(n, F)$ é um subgrupo normal de $\mathrm{GL}(n, F).$

> Em uma estrutura aditiva, $\varphi(a) = \varphi(a')$ se e somente se $a - a' \in \ker(\varphi).$ Em um grupo escrito multiplicativamente, a mesma igualdade vale se e somente se $a^{-1}a' \in \ker(\varphi).$ Se $N = \ker(\varphi),$ essas condições também são equivalentes a $aN = a'N.$ Assim o núcleo registra exatamente quais elementos têm a mesma imagem.

## O homomorfismo de sinal

Para $\sigma$ no grupo simétrico $S_n,$ seja $P_\sigma$ a matriz de permutação definida por $P_\sigma\mathbf{e}_i = \mathbf{e}_{\sigma(i)}.$ Como $P_{\sigma\tau} = P_\sigma P_\tau,$ o determinante define um homomorfismo de grupos:

$$\mathrm{sgn} : S_n \to \{\ 1, -1 \ \}$$

Seu valor em $\sigma$ é $\mathrm{sgn}(\sigma) = \det(P_\sigma).$

A matriz de permutação de uma transposição é obtida da matriz identidade trocando duas colunas, logo seu determinante é $-1.$ Se $\sigma$ é um produto de $r$ transposições, então $\mathrm{sgn}(\sigma) = (-1)^r.$ Como o sinal é definido sem escolher tal produto, a paridade de $r$ é independente da decomposição escolhida.

Uma permutação é par quando seu sinal é 1 e ímpar quando seu sinal é $-1.$ As permutações pares formam o grupo alternado:

$$A_n = \ker(\mathrm{sgn})$$

O grupo $A_n$ é normal em $S_n.$ Para $n \geq 2,$ o homomorfismo de sinal é sobrejetivo, logo $A_n$ tem índice 2. Se $\tau$ é uma transposição qualquer, o conjunto das permutações ímpares é a classe lateral $\tau A_n.$

Todo $k$-ciclo tem a decomposição:

$$(a_1, a_2, \ldots, a_k) = (a_1, a_k)(a_1, a_{k-1})\cdots(a_1, a_2)$$

Segue que o sinal de um $k$-ciclo é $(-1)^{k-1}.$ Portanto, um $k$-ciclo é par quando $k$ é ímpar e ímpar quando $k$ é par.

## Monomorfismos, epimorfismos, isomorfismos

Usamos a seguinte terminologia:

+ Um monomorfismo é um homomorfismo injetivo.
+ Um epimorfismo é um homomorfismo sobrejetivo.
+ Um isomorfismo é um homomorfismo bijetivo.
+ Um endomorfismo é um homomorfismo de uma estrutura nela mesma.
+ Um automorfismo é um endomorfismo bijetivo, isto é, um isomorfismo de uma estrutura nela mesma.

Quando existe um isomorfismo $\varphi : A \to B,$ as estruturas $A$ e $B$ são isomorfas, escrito $A \cong B.$ Elas têm as mesmas propriedades expressáveis na linguagem da estrutura algébrica relevante.

> Na teoria das categorias, monomorfismos e epimorfismos são definidos por propriedades de cancelamento. Para grupos, anéis, módulos e espaços vetoriais, os monomorfismos são precisamente os homomorfismos injetivos, e os isomorfismos são precisamente os homomorfismos bijetivos. Um epimorfismo não precisa ser sobrejetivo. Por exemplo, a inclusão $\mathbb{Z} \hookrightarrow \mathbb{Q}$ é um epimorfismo na categoria dos anéis com unidade, embora não seja sobrejetiva. Quaisquer dois homomorfismos de anéis de $\mathbb{Q}$ que coincidem em $\mathbb{Z}$ coincidem em todo número racional.

## Composição e o grupo de automorfismos

Se $\varphi : A \to B$ e $\psi : B \to C$ são homomorfismos entre estruturas do mesmo tipo, sua composta $\psi \circ \varphi : A \to C$ é um homomorfismo. Cada aplicação preserva as operações dadas, logo sua composta as preserva. A aplicação identidade é um automorfismo. A composta de dois isomorfismos é um isomorfismo, e a inversa de um isomorfismo é um isomorfismo. O isomorfismo é, portanto, uma relação de equivalência, e suas classes de equivalência são as classes de isomorfismo.

Para uma estrutura fixada $A,$ o conjunto $\mathrm{End}(A)$ de todos os endomorfismos de $A$ é fechado sob composição e contém a aplicação identidade $\mathrm{id}_A.$ Ele é um monóide, pois a composição é associativa e um endomorfismo não precisa ter inversa.

Os endomorfismos bijetivos de $A$ são seus automorfismos. Seu conjunto $\mathrm{Aut}(A)$ é fechado sob composição e inversão, logo $(\mathrm{Aut}(A), \circ)$ é um grupo chamado grupo de automorfismos de $A.$

Cada elemento $g$ de um grupo $G$ define uma aplicação $c_g : G \to G$ por $c_g(x) = gxg^{-1}.$ Para todos $x, y \in G,$ temos $c_g(xy) = c_g(x)c_g(y),$ e $c_{g^{-1}}$ é a inversa de $c_g.$ Logo $c_g$ é um automorfismo, chamado automorfismo interno. Dois elementos $x$ e $y$ são conjugados quando $y = c_g(x)$ para algum $g \in G.$ Em $S_n,$ duas permutações são conjugadas se e somente se, para cada $\ell \in \{\ 1, 2, \ldots, n \ \},$ suas decomposições em ciclos disjuntos contêm a mesma quantidade de $\ell$-ciclos.

Considere o grupo aditivo $(\mathbb{Z}, +).$ Um endomorfismo $\varphi : \mathbb{Z} \to \mathbb{Z}$ é determinado por $\varphi(1).$ Para todo inteiro positivo $n,$ a aditividade dá:

$$\varphi(n) = \varphi(\underbrace{1 + 1 + \cdots + 1}_{n \text{ parcelas}}) = n\varphi(1)$$

A identidade também vale para inteiros negativos e zero, logo $\varphi(n) = n\varphi(1)$ para todo $n \in \mathbb{Z}.$ O endomorfismo $\varphi$ é bijetivo se e somente se $\varphi(1)$ é um gerador de $\mathbb{Z},$ o que significa que $\varphi(1) = 1$ ou $\varphi(1) = -1.$ Portanto, $\mathrm{Aut}(\mathbb{Z})$ tem dois elementos: a identidade e a aplicação $n \mapsto -n.$ Ele é isomorfo a $\mathbb{Z}/2\mathbb{Z}.$

## Teoremas do isomorfismo

Os teoremas do isomorfismo estabelecem relações entre homomorfismos, subestruturas e quocientes. O primeiro identifica uma imagem homomórfica com um quociente pelo núcleo. O segundo compara uma subestrutura com sua imagem sob uma aplicação quociente, e o terceiro substitui dois quocientes sucessivos por um único quociente.

O primeiro teorema do isomorfismo tem a mesma forma para grupos, anéis, módulos e espaços vetoriais. Se $\varphi : A \to B$ é um homomorfismo, então o quociente de $A$ pelo núcleo de $\varphi$ é isomorfo à imagem de $\varphi$:

$$A / \ker(\varphi) \cong \mathrm{im}(\varphi)$$

Para uma aplicação linear com domínio de dimensão finita, tomar dimensões nesse isomorfismo dá o teorema do posto e da nulidade.

O quociente depende do tipo de estrutura. Para grupos, $A / \ker(\varphi)$ é o grupo quociente por um subgrupo normal. Para anéis, é o anel quociente por um ideal. Para módulos, é o módulo quociente por um submódulo. Em cada caso o núcleo tem o tipo necessário para formar o quociente. A aplicação induzida é definida por $\overline{\varphi}([a]) = \varphi(a).$ Ela está bem definida porque dois elementos na mesma classe têm a mesma imagem sob $\varphi.$

> Para identificar um quociente com outra estrutura, pode-se construir um homomorfismo sobrejetivo sobre essa estrutura e calcular seu núcleo. Se o núcleo for a subestrutura que define o quociente, o primeiro teorema do isomorfismo dá o isomorfismo desejado.

- - -

O segundo teorema do isomorfismo compara um subgrupo com sua imagem sob uma aplicação quociente. Se $H \leq G$ e $N \trianglelefteq G,$ então $H \cap N \trianglelefteq H,$ o produto $HN$ é um subgrupo de $G,$ e a aplicação quociente $G \to G/N$ induz o isomorfismo:

$$H/(H \cap N) \cong HN/N$$

Para um anel, módulo ou espaço vetorial $A,$ sejam $M$ e $N$ ideais, submódulos ou subespaços, respectivamente. O isomorfismo é:

$$M/(M \cap N) \cong (M + N)/N$$

Em cada caso a aplicação quociente tem a interseção como núcleo, logo o primeiro teorema do isomorfismo dá o isomorfismo.

- - -

O terceiro teorema do isomorfismo descreve quocientes em etapas. Seja $X$ um grupo, anel, módulo ou espaço vetorial, e sejam $N \subseteq M$ subgrupos normais, ideais, submódulos ou subespaços de $X,$ respectivamente. Então $M/N$ é um subgrupo normal, ideal, submódulo ou subespaço de $X/N,$ respectivamente, e o teorema dá o isomorfismo:

$$(X/N)/(M/N) \cong X/M$$

A aplicação quociente $X/N \to X/M$ tem núcleo $M/N,$ logo o primeiro teorema do isomorfismo dá esse isomorfismo.

## O que o isomorfismo captura

Um isomorfismo preserva toda propriedade expressável na linguagem da estrutura algébrica dada. Dois grupos isomorfos podem ter apresentações diferentes, nomes diferentes para seus elementos ou notação diferente para suas operações, mas satisfazem as mesmas propriedades da teoria dos grupos. A mesma afirmação vale para anéis, corpos, módulos e espaços vetoriais.

Seja $\mathrm{Aff}(n, \mathbb{R})$ o grupo das aplicações afins $T_{A,\mathbf{b}}(\mathbf{x}) = A\mathbf{x} + \mathbf{b},$ em que $A \in \mathrm{GL}(n, \mathbb{R})$ e $\mathbf{b} \in \mathbb{R}^n.$ Defina uma aplicação de $\mathrm{Aff}(n, \mathbb{R})$ em $\mathrm{GL}(n+1, \mathbb{R})$ por:

$$
T_{A,\mathbf{b}} \longmapsto
\begin{pmatrix}
A & \mathbf{b} \\
0 & 1
\end{pmatrix}
$$

Essa aplicação é um isomorfismo sobre o subgrupo formado por essas matrizes em blocos. A equação $T_{A,\mathbf{b}} \circ T_{C,\mathbf{d}} = T_{AC, A\mathbf{d} + \mathbf{b}}$ concorda com a multiplicação de matrizes em blocos. A projeção $p(T_{A,\mathbf{b}}) = A$ é um homomorfismo sobrejetivo sobre $\mathrm{GL}(n, \mathbb{R}),$ e seu núcleo é o grupo das translações $T_{I,\mathbf{b}}.$ A aplicação $\mathbf{b} \mapsto T_{I,\mathbf{b}}$ é um isomorfismo do grupo aditivo $\mathbb{R}^n$ nesse núcleo.

O grupo aditivo $(\mathbb{Z}/2\mathbb{Z}, +),$ o grupo multiplicativo $(\{\ 1, -1 \ \}, \cdot)$ e o grupo de simetrias de um triângulo isósceles não equilátero são isomorfos. A aplicação de $\mathbb{Z}/2\mathbb{Z}$ em $\{\ 1, -1 \ \}$ definida por $0 \mapsto 1$ e $1 \mapsto -1$ é um desses isomorfismos. Qualquer teorema provado para um dos três grupos vale para os outros dois depois de renomear os elementos e as operações.

O logaritmo é um isomorfismo dos números reais positivos sob multiplicação nos números reais sob adição:

$$\log : (\mathbb{R}^{+}, \cdot) \to (\mathbb{R}, +)$$

A identidade $\log(xy) = \log(x) + \log(y)$ prova que a aplicação é um homomorfismo, e a função exponencial é sua inversa.

> Isomorfismo não é igualdade. Duas estruturas isomorfas podem ter conjuntos subjacentes diferentes, e um isomorfismo é uma função entre elas. Quando apenas propriedades algébricas estão em discussão, costuma-se falar em "o" grupo cíclico de ordem dois. Quando os conjuntos subjacentes ou as aplicações escolhidas importam, como em álgebra homológica e em argumentos baseados em propriedades universais, uma classe de isomorfismo e um representante escolhido são dados diferentes.
