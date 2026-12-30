# Categorias concretas

Uma categoria concreta é equipada com um funtor fiel de esquecimento para a categoria dos conjuntos, de modo que cada objeto tem um conjunto subjacente e cada morfismo tem uma função subjacente. O funtor de esquecimento lembra o suficiente para distinguir morfismos, mas não precisa preservar a injetividade ou a sobrejetividade em ambas as direções. Esta lição estuda o funtor de esquecimento, os monomorfismos e os isomorfismos em categorias concretas.

## Definição e notação

Uma **categoria concreta** é um par $(\mathcal{C},U)$ em que $\mathcal{C}$ é uma categoria e $U:\mathcal{C}\to\mathbf{Set}$ é um funtor fiel. O conjunto $U(x)$ é o **conjunto subjacente** de um objeto $x$ e $U(f)$ é a **função subjacente** de um morfismo $f$. A fidelidade significa que, se $U(f)=U(g)$ para morfismos com o mesmo domínio e contradomínio, então $f=g$.

## Categorias concretas e o funtor de esquecimento

A categoria dos conjuntos com seu funtor identidade é a categoria concreta prototípica; a categoria dos grupos com seu funtor de esquecimento para os conjuntos é outra. Para conjuntos finitos, a função subjacente de um morfismo de um conjunto de $n$ elementos para um conjunto de $m$ elementos é simplesmente uma função, de modo que há $m^n$ morfismos. A fidelidade garante que dois morfismos distintos não podem ter a mesma função subjacente, então contar funções subjacentes é contar morfismos.

## Monomorfismos sob um funtor de esquecimento fiel

Em uma categoria concreta, um morfismo cuja função subjacente é injetiva é sempre um monomorfismo. Se $U(f)$ é injetiva e $f\circ g=f\circ h$, então $U(f)\circ U(g)=U(f)\circ U(h)$, de modo que a injetividade de $U(f)$ dá $U(g)=U(h)$ e a fidelidade de $U$ dá $g=h$. Na categoria concreta dos conjuntos finitos, todo monomorfismo tem função subjacente injetiva, então os monomorfismos de um conjunto de $a$ elementos para um conjunto de $b$ elementos são em número do fatorial decrescente $b(b-1)\cdots(b-a+1)$.

## Isomorfismos em categorias concretas

Um isomorfismo em uma categoria concreta tem uma função subjacente bijetiva, mas a recíproca pode falhar quando a bijeção não respeita a estrutura adicional. Na categoria concreta dos conjuntos finitos, a estrutura é trivial, então os isomorfismos são exatamente as bijeções. Um isomorfismo de um conjunto de $n$ elementos para um conjunto de $m$ elementos existe exatamente quando $n=m$ e, nesse caso, há $n!$ isomorfismos.

## Teorema e esboço de prova

**Proposição.** Seja $(\mathcal{C},U)$ uma categoria concreta. Se $f:x\to y$ é um morfismo cuja função subjacente $U(f)$ é injetiva, então $f$ é um monomorfismo de $\mathcal{C}$.

- Prova. Sejam $g,h:z\to x$ tais que $f\circ g=f\circ h$. Aplicando o funtor $U$, obtemos $U(f)\circ U(g)=U(f)\circ U(h)$. Como $U(f)$ é uma função injetiva, compor à esquerda por $U(f)$ cancela e resulta em $U(g)=U(h)$. A fidelidade de $U$ agora implica $g=h$. Logo, $f$ é cancelável à esquerda, que é a definição de monomorfismo.

## Exemplo resolvido

Na categoria concreta dos conjuntos finitos, considere morfismos de um conjunto de 3 elementos para um conjunto de 7 elementos. O número de monomorfismos é $7\cdot 6\cdot 5=210$, pois a primeira entrada tem 7 imagens possíveis, a segunda tem 6 e a terceira tem 5. O número de isomorfismos de um conjunto de 4 elementos para outro conjunto de 4 elementos é $4!=24$.

## Contraexemplo e erro comum

O funtor de esquecimento dos grupos para os conjuntos é fiel, mas um homomorfismo de grupos com função subjacente bijetiva é um isomorfismo apenas porque a função inversa respeita automaticamente a multiplicação: se $\varphi(ab)=\varphi(a)\varphi(b)$ e $\varphi$ é bijetiva, então $\varphi^{-1}(xy)=\varphi^{-1}(x)\varphi^{-1}(y)$. Para uma categoria de espaços topológicos, no entanto, uma bijeção contínua não precisa ter inversa contínua, então nem toda aplicação subjacente bijetiva é um isomorfismo.

### Erro comum

Um erro comum é supor que um funtor de esquecimento fiel reflete toda propriedade categórica no sentido mais forte possível. A fidelidade dá injetividade em cada hom-conjunto, então monomorfismos com função subjacente injetiva são monomorfismos, mas os monomorfismos na categoria concreta nem sempre precisam ter função subjacente injetiva; condições mais fortes, como a existência de um objeto livre, são necessárias para essa reflexão.

## Conceitos relacionados

Esta lição se baseia em subcategorias e na definição de grupo. Ela conduz às adjunções livre-esquecimento, aos funtores representáveis e ao mergulho de Yoneda, que transforma qualquer categoria em uma categoria concreta de pré-feixes.
