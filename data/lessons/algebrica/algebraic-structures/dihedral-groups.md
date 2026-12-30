## Simetrias de um polígono regular

Um polígono regular tem lados congruentes e ângulos internos congruentes. Fixe um inteiro $n \geq 3$ e seja $P_n$ o $n$-gono regular cujos vértices estão sobre a circunferência unitária:

$$v_k = \left( \cos\frac{2\pi k}{n}, \ \sin\frac{2\pi k}{n} \right) \qquad k = 0, 1, \ldots, n - 1$$

Uma simetria de $P_n$ é uma isometria do plano que leva $P_n$ em si mesmo, onde uma isometria é uma bijeção que preserva distâncias. A composta de duas simetrias é uma simetria, a composição de aplicações é associativa, a aplicação identidade é uma simetria e a inversa de uma simetria é novamente uma simetria. As simetrias de $P_n$ formam, portanto, um grupo sob composição, o grupo diedral do $n$-gono, escrito $D_n.$

Toda simetria fixa o centro do polígono. Um vértice é um ponto de $P_n$ que não é interior a nenhum segmento contido em $P_n,$ e uma isometria preserva essa propriedade, de modo que uma simetria permuta os $n$ vértices. Toda isometria euclidiana é afim e, portanto, preserva médias aritméticas. O centro é a média aritmética dos vértices, logo uma simetria fixa a origem. Uma aplicação afim que fixa a origem é linear.

O grupo tem no máximo $2n$ elementos. Os vetores $v_0$ e $v_1$ são linearmente independentes, pois o ângulo entre eles satisfaz $0 < 2\pi/n < \pi$ para $n \geq 3,$ de modo que formam uma base do plano e uma aplicação linear fica determinada por suas imagens. Uma simetria preserva a distância entre vértices, logo a imagem do par adjacente $v_0, v_1$ é novamente um par adjacente. A imagem de $v_0$ tem $n$ valores possíveis e, uma vez fixada, a imagem de $v_1$ tem dois, um para cada vértice adjacente a ela.

Todas as $2n$ possibilidades ocorrem. Seja $r$ a rotação em torno da origem pelo ângulo $2\pi/n$ e seja $s$ a reflexão no eixo $x.$ A rotação $r^k$ envia $v_j$ em $v_{j+k},$ com os índices lidos módulo $n,$ e $s$ envia $v_j$ em $v_{-j},$ de modo que ambas as aplicações são simetrias. As $n$ rotações $e, r, \ldots, r^{n-1}$ são distintas, e também o são as $n$ aplicações $s, rs, \ldots, r^{n-1}s.$ As rotações preservam a orientação, enquanto as aplicações da segunda lista a invertem, logo as duas listas não têm elemento em comum:

$$D_n = \{\ e, r, \ldots, r^{n-1}, s, rs, \ldots, r^{n-1}s \ \} \qquad |D_n| = 2n$$

> A convenção de índice não é uniforme. Aqui $D_n$ é o grupo de simetrias do $n$-gono, um grupo de ordem $2n,$ de modo que o índice conta os lados do polígono, assim como o índice de $S_n$ conta os símbolos permutados. Vários textos escrevem $D_{2n}$ para o mesmo grupo, com o índice igual à ordem.

## Geradores e relações definidoras

Identifique o ponto $(x, y)$ com o número complexo $x + iy,$ e escreva $\zeta = e^{2\pi i/n}$ na forma exponencial para a raiz $n$-ésima primitiva da unidade. A multiplicação por $\zeta$ é a rotação por $2\pi/n,$ e a conjugação é a reflexão no eixo real:

$$r(z) = \zeta z \qquad s(z) = \overline{z}$$

Os vértices são as potências $\zeta^k,$ e cada gerador os permuta. Duas relações são imediatas. Como $\zeta^n = 1,$ temos $r^n = e,$ e conjugar duas vezes devolve $z,$ logo $s^2 = e.$ A terceira relação envolve ambos os geradores:

$$s(r(s(z))) = \overline{\zeta\overline{z}} = \overline{\zeta}z = \zeta^{-1}z$$

Portanto $srs = r^{-1},$ e como $s = s^{-1}$ isso pode ser escrito $sr = r^{-1}s.$ Mover uma rotação através de uma reflexão a inverte. O uso repetido da relação dá $sr^k = r^{-k}s$ para todo inteiro $k.$

A relação reduz todo produto à forma normal $r^a s^i$ com $0 \leq a < n$ e $i \in \{\ 0, 1 \ \}.$ Para dois elementos nessa forma:

$$(r^a s^i)(r^b s^j) = r^{a + (-1)^i b}s^{i+j}$$

O expoente de $r$ é lido módulo $n$ e o expoente de $s$ módulo 2. As $2n$ expressões $r^a s^i$ são duas a duas distintas e são precisamente os elementos de $D_n,$ de modo que essa regra calcula todo produto no grupo. Tomando $i = j = 0$ recupera-se a multiplicação no subgrupo das rotações, e tomando $i = j = 1$ mostra-se que o produto de duas reflexões é uma rotação.

Cada um dos $n$ elementos $r^ks$ tem ordem 2, pois:

$$(r^ks)(r^ks) = r^k(sr^k)s = r^kr^{-k}ss = e$$

Um grupo gerado por dois elementos sujeitos a $r^n = s^2 = e$ e $srs = r^{-1}$ tem no máximo $2n$ elementos, pela forma normal acima, e $D_n$ tem exatamente $2n.$ Essas relações são, portanto, uma apresentação:

$$D_n = \langle\ r, s \mid r^n = s^2 = e, \ srs = r^{-1}\ \rangle$$

Para $n = 6,$ o grafo de Cayley para o conjunto gerador $\{\ r, s \ \}$ tem um vértice para cada elemento de $D_6.$ Uma seta sólida de $g$ a $gr$ registra a multiplicação à direita por $r,$ enquanto uma aresta tracejada liga $g$ a $gs.$

![](/diagrams/algebrica/dihedral-groups-1.svg)

O ciclo externo contém as rotações $e, r, \ldots, r^5,$ enquanto o ciclo interno contém as reflexões $s, rs, \ldots, r^5s.$ As setas sólidas correm em sentidos opostos nos dois ciclos porque $(r^ks)r = r^{k-1}s.$ Cada aresta tracejada liga $r^k$ a $r^ks,$ e percorrê-la duas vezes retorna ao vértice inicial, pois $s^2 = e.$

- - -

Uma segunda apresentação usa duas reflexões. Ponha $t = rs,$ que é uma reflexão, e calcule $st = s(rs) = (sr)s = r^{-1}ss = r^{-1}.$ O subgrupo $\langle s, t \rangle$ contém $r^{-1},$ logo contém $r$ e todo o $D_n.$ Em termos desses geradores as relações ficam:

$$s^2 = t^2 = (st)^n = e$$

Assim $D_n$ é gerado por dois elementos de ordem 2 cujo produto tem ordem $n.$ Esta é a apresentação de Coxeter de posto 2, com duas reflexões como geradores. Geometricamente, os eixos de $s$ e $t$ se encontram no ângulo $\pi/n,$ e a composta de duas reflexões é a rotação pelo dobro do ângulo entre seus eixos.

## Realização matricial

As simetrias do polígono são aplicações lineares, logo cada uma tem uma matriz na base padrão. Com $\theta = 2\pi/n,$ os geradores correspondem a:

$$R = \begin{pmatrix} \cos\theta & -\sin\theta \\[6pt] \sin\theta & \cos\theta \end{pmatrix} \qquad J = \begin{pmatrix} 1 & 0 \\[6pt] 0 & -1 \end{pmatrix}$$

As fórmulas de adição para seno e cosseno mostram que $R^k$ é a rotação por $k\theta.$ Logo $R^n = I,$ enquanto $J^2 = I$ segue diretamente da matriz. Para a terceira relação, calcule o produto em duas etapas:

$$
\begin{align}
JR &= \begin{pmatrix} \cos\theta & -\sin\theta \\[6pt] -\sin\theta & -\cos\theta \end{pmatrix} \\[6pt]
JRJ &= \begin{pmatrix} \cos\theta & \sin\theta \\[6pt] -\sin\theta & \cos\theta \end{pmatrix} \\[6pt]
    &= R^{-1}
\end{align}
$$

As matrizes $R^kJ^l$ com $0 \leq k \leq n-1$ e $0 \leq l \leq 1$ formam um grupo de ordem $2n$ que satisfaz as relações definidoras de $D_n.$ Logo esse grupo de matrizes é isomorfo a $D_n.$ Tanto $R$ quanto $J$ são ortogonais, de modo que é um subgrupo do grupo ortogonal $\mathrm{O}(2),$ o grupo das matrizes reais $2 \times 2$ $A$ com $A^{\mathrm{T}}A = I.$

O determinante separa os dois tipos de elemento. Uma rotação tem determinante 1 e uma reflexão tem determinante $-1,$ pois $\det R = \cos^2\theta + \sin^2\theta = 1$ e $\det J = -1.$ Restrito a $D_n,$ o determinante é um homomorfismo sobre o grupo multiplicativo $\{\ 1, -1 \ \},$ e seu núcleo é o conjunto das rotações:

$$\langle r \rangle = \{\ e, r, \ldots, r^{n-1} \ \} \cong \mathbb{Z}/n\mathbb{Z}$$

O subgrupo das rotações é cíclico de ordem $n$ e tem índice 2, logo é um subgrupo normal, e as reflexões formam sua única classe lateral não trivial. No grupo simétrico, o homomorfismo de sinal tem, de modo análogo, um núcleo de índice 2, o grupo alternado.

A matriz de uma reflexão tem traço 0 e determinante $-1,$ logo seu polinômio característico é $\lambda^2 - 1$ e seus autovalores são 1 e $-1.$ O autoespaço para 1 é o eixo da reflexão, e o autoespaço para $-1$ é a reta perpendicular a ele.

> Os dois subgrupos $\langle r \rangle$ e $\langle s \rangle$ se intersectam na identidade, suas ordens se multiplicam para dar $2n,$ e o primeiro é normal. O grupo é, portanto, um produto semidireto interno de $\langle r \rangle$ por $\langle s \rangle,$ escrito $D_n \cong \mathbb{Z}/n\mathbb{Z} \rtimes \mathbb{Z}/2\mathbb{Z},$ onde o elemento não identidade do segundo fator age sobre o primeiro por inversão.

## Os eixos das reflexões

Cada reflexão em $D_n$ tem uma reta de pontos fixos passando pelo centro, e a forma complexa da aplicação fornece o ângulo dessa reta. A reflexão na reta que passa pela origem e faz o ângulo $\varphi$ com o eixo $x$ é a aplicação $z \mapsto e^{2i\varphi}\overline{z}.$ Para verificar isso, note que $e^{i\varphi}$ é fixo, pois $e^{2i\varphi}\overline{e^{i\varphi}} = e^{i\varphi},$ enquanto a direção perpendicular $ie^{i\varphi}$ é enviada em sua oposta, pois $e^{2i\varphi}\overline{ie^{i\varphi}} = -ie^{i\varphi}.$ Uma aplicação que fixa uma direção e inverte a perpendicular é a reflexão na reta fixa.

Para a reflexão $r^ks,$ a fórmula complexa é $r^ks(z) = \zeta^k\overline{z} = e^{2\pi ik/n}\overline{z},$ logo seu eixo faz o ângulo:

$$\varphi_k = \frac{\pi k}{n} \qquad k = 0, 1, \ldots, n-1$$

Uma reta fica determinada por seu ângulo módulo $\pi,$ e os $n$ valores $\varphi_k$ são distintos módulo $\pi,$ de modo que as $n$ reflexões têm $n$ eixos distintos. O vértice $v_j$ está na direção $2\pi j/n,$ e o ponto médio da aresta que liga $v_j$ a $v_{j+1}$ está na direção $\pi(2j+1)/n,$ a meio caminho entre os dois vértices. O raio de direção $\varphi_k = \pi k/n$ aponta para um vértice quando $k$ é par e para o ponto médio de uma aresta quando $k$ é ímpar. Cada eixo tem dois raios opostos, de direções $\varphi_k$ e $\varphi_{k+n},$ e a paridade de $n$ decide o que eles encontram:

+ Para $n$ ímpar, os inteiros $k$ e $k+n$ têm paridades opostas. Todo eixo encontra um vértice de um lado e o ponto médio da aresta oposta do outro, o que dá $n$ eixos de um único tipo.
+ Para $n$ par e $k$ par, ambos os raios apontam para vértices, e o eixo liga os vértices opostos $v_{k/2}$ e $v_{k/2 + n/2}.$
+ Para $n$ par e $k$ ímpar, ambos os raios apontam para pontos médios de arestas, e o eixo liga os pontos médios de duas arestas opostas.

Para $n$ par os eixos se dividem em duas famílias de $n/2$ cada, uma passando por pares de vértices opostos e outra por pares de pontos médios de arestas opostas, enquanto para $n$ ímpar eles formam uma única família. O triângulo equilátero tem três eixos desse único tipo, e o quadrado tem duas diagonais juntamente com dois eixos passando por arestas opostas. Essa distinção de paridade também determina as classes de conjugação das reflexões.

> Tratar o polígono como uma placa fina livre para se mover no espaço substitui cada reflexão por uma rotação. A rotação por $\pi$ em torno de um eixo contido no plano da placa envia $(x, y, z)$ na reflexão de $(x, y)$ nesse eixo com $z$ trocado por $-z,$ de modo que, na própria placa, ela age como a reflexão enquanto troca as duas faces. As simetrias rotacionais da placa consistem nas $n$ rotações em torno do eixo perpendicular e nessas $n$ meias-voltas em torno de eixos no plano. A restrição ao plano é um isomorfismo desse grupo sobre $D_n.$

## Ordens dos elementos e o centro

A rotação $r^k$ gera o mesmo subgrupo que $r^{\gcd(n,k)},$ logo tem ordem $n/\gcd(n,k),$ e gera todo o subgrupo das rotações exatamente quando $\gcd(n,k) = 1.$ Toda reflexão tem ordem 2. Os elementos de ordem 2 são as $n$ reflexões juntamente com a meia-volta $r^{n/2}$ quando $n$ é par, de modo que seu número é $n$ para $n$ ímpar e $n+1$ para $n$ par.

O centro contém no máximo um elemento além da identidade. Uma rotação $r^k$ comuta com $s$ somente se $r^k = sr^ks^{-1} = r^{-k},$ o que exige $r^{2k} = e,$ isto é, $n \mid 2k.$ Para $0 \leq k < n$ isso deixa $k = 0$ e, quando $n$ é par, $k = n/2.$ Uma reflexão $r^ks$ nunca é central para $n \geq 3,$ pois conjugá-la por $r$ dá:

$$r(r^ks)r^{-1} = r^{k+1}(sr^{-1}) = r^{k+1}rs = r^{k+2}s$$

e $r^{k+2}s \neq r^ks$ já que $r^2 \neq e$ para $n \geq 3.$ Portanto:

$$Z(D_n) = \begin{cases} \{\ e \ \} & n \ \text{ímpar} \\[6pt] \{\ e, r^{n/2} \ \} & n \ \text{par} \end{cases}$$

O centro é um subgrupo próprio em ambos os casos, logo $D_n$ é não abeliano para todo $n \geq 3.$ Para $n$ par a meia-volta central $r^{n/2}$ é a aplicação $z \mapsto -z,$ que envia todo ponto do polígono ao ponto antípoda.

- - -

A apresentação faz sentido para $n = 1$ e $n = 2.$ Com $n = 1$ a rotação é trivial e $D_1 = \{\ e, s \ \} \cong \mathbb{Z}/2\mathbb{Z},$ o grupo de uma figura com um único eixo de simetria. Com $n = 2$ a relação $r^{-1} = r$ torna o grupo abeliano, e $D_2 = \{\ e, r, s, rs \ \}$ tem três elementos de ordem 2. É, portanto, o grupo de Klein, realizado pelas simetrias de um retângulo de lados desiguais: a identidade, a meia-volta em torno do centro e as reflexões nos dois eixos que passam pelos pontos médios de lados opostos. Esses dois casos degenerados são os únicos grupos diedrais abelianos.

## Subgrupos

Todo subgrupo de $D_n$ ou está contido no subgrupo das rotações ou contém uma reflexão. Se $H$ consiste em rotações, então é um subgrupo do grupo cíclico $\langle r \rangle$ de ordem $n.$ Os subgrupos de um grupo cíclico de ordem $n$ correspondem aos divisores de $n,$ logo $H = \langle r^d \rangle$ para exatamente um divisor $d$ de $n,$ e esse subgrupo tem ordem $n/d.$ O número de tais subgrupos é o número de divisores de $n,$ escrito $\tau(n).$

Suponha, em vez disso, que $H$ contenha uma reflexão. A interseção $H \cap \langle r \rangle$ é um subgrupo de $\langle r \rangle,$ logo igual a $\langle r^d \rangle$ para um divisor $d$ de $n.$ Se $r^is$ e $r^js$ pertencem ambos a $H,$ então seu produto $r^is r^js = r^{i-j}$ está em $H \cap \langle r \rangle,$ logo $i \equiv j \pmod{d}.$ Reciprocamente, multiplicar $r^is$ pelos elementos de $\langle r^d \rangle$ produz toda reflexão cujo expoente é congruente a $i$ módulo $d.$ Consequentemente:

$$H = \langle r^d \rangle \cup \langle r^d \rangle r^is = \langle\ r^d, r^is\ \rangle$$

Os geradores satisfazem as relações diedrais com $n/d$ no lugar de $n,$ logo $H$ tem ordem $2n/d$ e é isomorfo a $D_{n/d}.$ Para cada divisor $d$ o expoente $i$ percorre os $d$ resíduos módulo $d,$ de modo que a contagem para esse tipo é $\sigma(n),$ a soma dos divisores de $n.$ Juntamente com os subgrupos de rotações, $D_n$ tem $\tau(n) + \sigma(n)$ subgrupos.

Todo subgrupo de rotações $\langle r^d \rangle$ é normal, pois a conjugação por $r$ fixa cada um de seus elementos e a conjugação por $s$ os inverte. Para um subgrupo que contém reflexões, conjugar $r^is$ por $r$ dá $r^{i+2}s,$ que está em $\langle r^d, r^is \rangle$ somente quando $d$ divide 2. Assim, o próprio $D_n$ e, para $n$ par, os dois subgrupos $\langle r^2, s \rangle$ e $\langle r^2, rs \rangle$ de índice 2 são os únicos subgrupos normais que contêm uma reflexão. Para $n$ ímpar os subgrupos normais são exatamente os subgrupos de rotações e o grupo todo.

Ambos os tipos ocorrem no hexágono. Aqui $n = 6,$ com $\tau(6) = 4$ e $\sigma(6) = 12,$ logo $D_6$ tem 16 subgrupos. O subgrupo $\langle r^2, s \rangle$ tem ordem 6 e é isomorfo a $D_3,$ o grupo de simetrias do triângulo equilátero formado pelos vértices alternados do hexágono. O subgrupo $\langle r^3, s \rangle$ tem ordem 4 e é isomorfo a $D_2,$ o grupo de simetrias de um retângulo inscrito no hexágono. Para o quadrado a contagem é $\tau(4) + \sigma(4) = 3 + 7 = 10.$

## Classes de conjugação

O subgrupo das rotações é abeliano, logo conjugar uma rotação por outra rotação a deixa fixa, enquanto conjugá-la por uma reflexão a inverte:

$$(r^js)r^k(r^js)^{-1} = r^j(sr^ks)r^{-j} = r^jr^{-k}r^{-j} = r^{-k}$$

A classe de conjugação de $r^k$ é, portanto, $\{\ r^k, r^{-k} \ \},$ que tem dois elementos a menos que $r^k = r^{-k}.$ As exceções são $k = 0$ e, para $n$ par, $k = n/2,$ os dois elementos centrais.

Para as reflexões, a conjugação por $r$ aumenta o expoente em 2, como calculado acima, e a conjugação por $r^js$ troca o expoente $k$ por $2j - k$:

$$(r^js)(r^ks)(r^js)^{-1} = r^jsr^k(ss)r^{-j} = r^jsr^{k-j} = r^{2j-k}s$$

Quando $n$ é ímpar, 2 gera o grupo aditivo dos resíduos módulo $n,$ logo a conjugação repetida por $r$ alcança todo expoente e todas as $n$ reflexões são conjugadas. Quando $n$ é par, tanto $k+2$ quanto $2j-k$ têm a mesma paridade que $k,$ de modo que as reflexões se dividem em duas classes de $n/2$ elementos cada. Essas duas classes são as duas famílias geométricas encontradas antes, as reflexões em eixos que passam por vértices opostos e as reflexões em eixos que passam pelos pontos médios de arestas opostas. Nenhuma simetria do polígono leva uma família na outra.

O número de classes é $1 + (n-1)/2 + 1 = (n+3)/2$ para $n$ ímpar, onde os três termos contam a identidade, os pares de rotações inversas e as reflexões. Para $n$ par é $2 + (n/2 - 1) + 2 = n/2 + 3,$ onde os termos contam os dois elementos centrais, os pares de rotações inversas e as duas classes de reflexões. O triângulo tem 3 classes e o quadrado tem 5.

## Grupos diedrais dentro do grupo simétrico

Rotule os vértices de $P_n$ com $1, 2, \ldots, n$ em ordem cíclica. Cada simetria permuta os rótulos, e compor simetrias compõe as permutações correspondentes, de modo que a rotulagem dá um homomorfismo de $D_n$ em $S_n.$ A aplicação é injetora, pois uma simetria que fixa todo vértice fixa dois vetores linearmente independentes e é a aplicação linear identidade. A imagem é um subgrupo de $S_n$ de ordem $2n$ gerado pelo $n$-ciclo proveniente de $r$ e pela involução proveniente de $s$:

$$r \mapsto (1\ 2\ \cdots\ n) \qquad s \mapsto (2\ n)(3\ n-1) \cdots$$

A segunda permutação fixa o rótulo 1 e inverte a ordem cíclica dos demais, que é o efeito da reflexão no eixo que passa por $v_0.$

Para $n = 3$ a imagem tem ordem $6 = 3!,$ logo é todo o $S_3$ e $D_3 \cong S_3.$ Toda permutação de três vértices é realizada por uma simetria do triângulo equilátero, com os dois 3-ciclos como as rotações não triviais e as três transposições como as reflexões. Para $n = 4$ a imagem tem ordem 8 e índice 3 em $S_4,$ gerada por $(1\ 2\ 3\ 4)$ e $(2\ 4).$ Como 8 é a maior potência de 2 que divide 24, essa cópia de $D_4$ é um 2-subgrupo de Sylow de $S_4.$ Para $n \geq 4$ o fatorial satisfaz $2n < n!,$ logo a imersão é própria e a maioria das permutações dos vértices não preserva a adjacência.

> O teorema de Cayley imerge um grupo de ordem $m$ em $S_m,$ o que colocaria $D_n$ dentro de $S_{2n}.$ A ação sobre os vértices imerge $D_n$ em $S_n.$ Outros conjuntos geométricos fornecem mais homomorfismos. A ação sobre as $n$ arestas é novamente injetora, pois uma simetria que fixa toda aresta fixa todo ponto médio de aresta, enquanto para $n$ par a ação sobre as $n/2$ diagonais que passam pelo centro tem a meia-volta $r^{n/2}$ em seu núcleo. A página sobre homomorfismos desenvolve ambas as ações para o quadrado.

## O disco e os grupos finitos de simetria do plano

O disco fechado de raio 1 tem as mesmas duas famílias de simetrias, com uma rotação para cada ângulo. Toda rotação $r_t$ em torno do centro por um ângulo $t$ é uma simetria, e $r_tr_u = r_{t+u},$ logo as rotações formam um subgrupo isomorfo ao grupo aditivo dos números reais módulo $2\pi.$ Toda reflexão em uma reta que passa pelo centro também é uma simetria. Em notação complexa as duas famílias são $r_t(z) = e^{it}z$ e $z \mapsto e^{2i\varphi}\overline{z}.$ Para $s(z) = \overline{z},$ o cálculo direto dá $sr_ts = r_{-t}.$ O grupo de simetrias do disco é a união do subgrupo das rotações com sua classe lateral, que é o grupo ortogonal $\mathrm{O}(2),$ com o subgrupo das rotações $\mathrm{SO}(2)$ normal de índice 2.

Cada $D_n$ está dentro de $\mathrm{O}(2)$ como o subgrupo gerado por $r_{2\pi/n}$ e $s.$ Reciprocamente, todo subgrupo finito de $\mathrm{O}(2)$ é cíclico ou diedral. Seja $G$ um tal subgrupo e seja $G_0 = G \cap \mathrm{SO}(2)$ o seu subgrupo de rotações. Suponha primeiro que $G_0$ seja não trivial e seja $t$ o menor ângulo positivo que ocorre nele. Para qualquer ângulo $u$ de $G_0,$ a divisão com resto dá $u = qt + v$ com $0 \leq v < t,$ e $r_v = r_ur_t^{-q}$ pertence a $G_0,$ o que força $v = 0$ pela minimalidade de $t.$ Assim todo ângulo de $G_0$ é múltiplo de $t.$ Aplicando o mesmo argumento a $2\pi$ obtém-se $2\pi = mt$ para um inteiro positivo $m,$ logo $t = 2\pi/m$ e $G_0$ é cíclico de ordem $m.$ O caso trivial $G_0 = \{\ e \ \}$ é cíclico de ordem 1. Se $G$ não contém reflexão, então $G = G_0$ é cíclico. Caso contrário, as reflexões de $G$ formam uma única classe lateral de $G_0,$ que tem, portanto, índice 2, e $G$ é gerado por $r_{2\pi/m}$ juntamente com uma reflexão, logo é isomorfo a $D_m.$

Uma figura cujo grupo de simetrias é cíclico de ordem $n$ tem as $n$ rotações e nenhuma reflexão, como acontece com um cata-vento de $n$ pás idênticas todas curvadas no mesmo sentido. Sua imagem no espelho não pode ser levada a coincidir com ela por nenhuma rotação. Se as rotações de uma figura formam um grupo cíclico de ordem $n$ e a figura tem uma reflexão, compor essa reflexão com as rotações produz $n$ reflexões, e seu grupo de simetrias é $D_n.$

> O grupo de simetrias do disco contém todo $D_n,$ mas é não enumerável e não é ele próprio chamado de grupo diedral. O nome grupo diedral infinito, escrito $D_\infty,$ é reservado ao grupo apresentado por $s^2 = e$ e $srs = r^{-1}$ com $r$ de ordem infinita. Ele é realizado pelas isometrias da reta real que levam o conjunto dos inteiros em si mesmo, geradas pelas reflexões $x \mapsto -x$ e $x \mapsto 1-x,$ cuja composta é a translação $x \mapsto x+1.$
