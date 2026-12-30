# Pullbacks

Um pullback é um limite de um cospan $X\to Z\leftarrow Y$; em conjuntos, é o produto fibrado que consiste em pares de pontos com a mesma imagem em $Z$. Pullbacks generalizam produtos e igualadores e codificam mudança de base e interseção. Esta lição define pullbacks, calcula suas cardinalidades em conjuntos e em categorias finas e estuda o pullback ao longo de uma inclusão.

## Definição e notação

Em uma categoria $\mathcal{C}$, um **pullback** dos morfismos $f:X\to Z$ e $g:Y\to Z$ é um objeto $P$ com morfismos $p_1:P\to X$ e $p_2:P\to Y$ satisfazendo $f\circ p_1=g\circ p_2$, universal entre tais quadrados comutativos: para todo $Q$ com $q_1:Q\to X$ e $q_2:Q\to Y$ satisfazendo $f\circ q_1=g\circ q_2$, existe um único $u:Q\to P$ com $p_1\circ u=q_1$ e $p_2\circ u=q_2$.

## Pullbacks como produtos fibrados

Em $\mathbf{Set}$, o pullback é $X\times_Z Y=\{(x,y):f(x)=g(y)\}$. Se $f$ e $g$ têm como contradomínio um conjunto com $c$ elementos e a fibra sobre cada ponto da base tem tamanho $p$ para $f$ e tamanho $q$ para $g$, então sobre cada um dos $c$ pontos da base há $p\cdot q$ pares, de modo que o pullback tem $cpq$ elementos.

## Pullbacks em categorias finas

Em uma categoria fina, o pullback de duas flechas em $Z$ é simplesmente o seu encontro (meet) quando ele existe, porque a propriedade universal pede o maior objeto que mapeia para ambos. Em uma cadeia com $n$ objetos, o pullback de dois objetos é o seu mínimo. O número de pares ordenados de objetos cujo mínimo é igual ao $c$-ésimo objeto é $(n-c+1)^2-(n-c)^2=2(n-c)+1$.

## Pullbacks ao longo de inclusões

Se $f:X\to Z$ é uma aplicação cuja fibra sobre cada ponto de um conjunto $Z$ com $m$ elementos tem tamanho $f_0$ e $Y\subseteq Z$ tem $y$ elementos, então o pullback de $f$ ao longo da inclusão $Y\hookrightarrow Z$ é a pré-imagem $f^{-1}(Y)\subseteq X$. Ela tem $y$ pontos da base, cada um contribuindo com uma fibra de tamanho $f_0$, de modo que sua cardinalidade é $f_0 y$.

## Teorema e esboço de prova

**Proposição.** Pullbacks são únicos a menos de isomorfismo único e o pullback de duas aplicações $f:X\to Z$ e $g:Y\to Z$ pode ser construído como o igualador de $f\circ\pi_1$ e $g\circ\pi_2$ sobre $X\times Y$ quando os produtos existem.

- Prova. Dado um produto $X\times Y$ com projeções $\pi_1,\pi_2$, defina duas aplicações $X\times Y\to Z$ por $f\circ\pi_1$ e $g\circ\pi_2$. Seu igualador $e:P\to X\times Y$ fornece as aplicações $p_1=\pi_1\circ e$ e $p_2=\pi_2\circ e$ satisfazendo $f\circ p_1=g\circ p_2$. Qualquer par $q_1:Q\to X$, $q_2:Q\to Y$ com $f\circ q_1=g\circ q_2$ fornece uma única aplicação $Q\to X\times Y$ com componentes $q_1,q_2$, e a condição diz que essa aplicação iguala $f\circ\pi_1$ e $g\circ\pi_2$, de modo que ela se fatora de maneira única por $P$. A unicidade dos pullbacks decorre da unicidade geral dos limites.

## Exemplo resolvido

Em $\mathbf{Set}$, seja $Z$ com 3 elementos e suponha que ambas as aplicações tenham fibras de tamanho 2 sobre cada ponto. O pullback tem $3\cdot2\cdot2=12$ elementos. Em uma cadeia com 10 objetos, o número de pares ordenados cujo pullback é o 3º objeto é $2(10-3)+1=15$. Se uma aplicação $f:X\to Z$ com $|Z|=6$ tem fibras de tamanho 3 e $Y\subseteq Z$ tem 4 elementos, o pullback de $f$ ao longo de $Y\hookrightarrow Z$ tem $3\cdot4=12$ elementos.

## Contraexemplo e erro comum

Pullbacks em geral não comutam com coprodutos nem com quocientes e, em categorias de espaços topológicos, o conjunto subjacente de um pullback não precisa carregar a topologia de subespaço da maneira ingênua. Além disso, um quadrado de pullback não precisa ser um quadrado de pushout; a noção dual de pushout cola em vez de intersectar.

### Erro comum

Um erro comum é supor que um pullback existe em toda categoria. A categoria dos conjuntos tem todos os pullbacks, mas outras categorias podem não tê-los ou podem ter pullbacks apenas para certas aplicações. Mesmo quando um pullback existe, seus elementos não podem ser lidos a partir dos conjuntos subjacentes a menos que a categoria seja concreta e o funtor esquecimento preserve pullbacks.

## Conceitos relacionados

Esta lição se apoia em produtos e igualadores. Ela conduz à mudança de base, aos produtos fibrados de esquemas, aos quadrados de pullback e ao lema de colagem para pullbacks.
