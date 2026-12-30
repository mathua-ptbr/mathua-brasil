# Representações adjunta e coadjunta

A representação adjunta descreve como um grupo de Lie age sobre sua álgebra de Lie por conjugação. Sua diferencial é a aplicação colchete, e a ação coadjunta dual governa as órbitas simpléticas na teoria de representações.

## Definição

Seja $G$ um grupo de Lie com álgebra de Lie $\mathfrak g$. Para $g\in G$, a ação adjunta é o automorfismo
$$\operatorname{Ad}_g:\mathfrak g\to\mathfrak g,\qquad X\mapsto\left.\frac d{dt}\right|_{t=0}g\exp(tX)g^{-1}.$$
A aplicação $\operatorname{Ad}:G\to\mathrm{GL}(\mathfrak g)$ é um homomorfismo de grupos de Lie, a representação adjunta. Sua diferencial na identidade é
$$\operatorname{ad}_X:\mathfrak g\to\mathfrak g,\qquad Y\mapsto[X,Y].$$
A representação coadjunta age sobre $\mathfrak g^*$ por
$$\langle\operatorname{Ad}^*_g\alpha,X\rangle=\langle\alpha,\operatorname{Ad}_{g^{-1}}X\rangle.$$
Para um grupo de matrizes, $\operatorname{Ad}_g(X)=gXg^{-1}$.

## Teorema e demonstração

**Teorema.** A aplicação adjunta $\operatorname{Ad}:G\to\mathrm{GL}(\mathfrak g)$ é um homomorfismo de grupos de Lie e satisfaz $\operatorname{Ad}_{\exp X}=e^{\operatorname{ad}_X}$. A aplicação linear $\operatorname{ad}$ é um homomorfismo de álgebras de Lie,
$$\operatorname{ad}_{[X,Y]}=[\operatorname{ad}_X,\operatorname{ad}_Y],$$
e seu núcleo é o centro de $\mathfrak g$: $\operatorname{ad}_X=0$ se e somente se $[X,Z]=0$ para todo $Z\in\mathfrak g$. Em uma álgebra de Lie de Heisenberg de dimensão $2k+1$, $\operatorname{ad}_X$ para um gerador $X$ não nulo da primeira direção tem posto um e núcleo de dimensão $2k$. Em uma álgebra de Lie de dimensão $n$, a matriz de $\operatorname{ad}_X$ tem $n^2$ entradas, e para $\mathrm{SU}(n)$ a representação adjunta tem dimensão $n^2-1$. As órbitas coadjuntas carregam uma forma simplética natural de Kirillov-Kostant-Souriau.

**Esboço da demonstração.** A conjugação é uma ação de grupo suave por automorfismos da álgebra de Lie; derivar $g\exp(tX)g^{-1}$ em $t=0$ fornece a fórmula e prova que $\operatorname{Ad}$ é um homomorfismo. Derivar $\operatorname{Ad}_{g}\operatorname{Ad}_{h}=\operatorname{Ad}_{gh}$ na identidade em $h=\exp(sY)$ e separar os termos lineares em $s$ fornece $\operatorname{Ad}_{\exp(sY)}X=X+s[Y,X]+\cdots$, de modo que a diferencial de $\operatorname{Ad}$ na identidade é $\operatorname{ad}$ com a convenção de sinal $Y\mapsto[X,Y]$ (o sinal depende da convenção à esquerda/direita; ambas dão representações isomorfas). A identidade $\operatorname{ad}_{[X,Y]}=[\operatorname{ad}_X,\operatorname{ad}_Y]$ é a identidade de Jacobi reorganizada. A afirmação sobre o núcleo é imediata da definição de centro. Na álgebra de Heisenberg, $\operatorname{ad}_X$ envia seu $Y$ emparelhado ao $Z$ central, anula $X$, todos os outros pares e $Z$, de modo que sua imagem é unidimensional e o teorema do posto e da nulidade fornece dimensão do núcleo $(2k+1)-1=2k$. Sobre $\mathfrak g^*$, a ação dual preserva o emparelhamento canônico, e a forma de Kirillov-Kostant-Souriau $\omega_\alpha(\operatorname{ad}_X^*\alpha,\operatorname{ad}_Y^*\alpha)=\langle\alpha,[X,Y]\rangle$ é fechada e não degenerada sobre a órbita.

## Exemplo resolvido

Em $\mathfrak{sl}(2,\mathbb R)$, tome o elemento diagonal $H=\operatorname{diag}(1,-1)$, $E=\begin{pmatrix}0&1\\0&0\end{pmatrix}$ e $F=\begin{pmatrix}0&0\\1&0\end{pmatrix}$. Então
$$[H,E]=2E,\qquad[H,F]=-2F,\qquad[H,H]=0.$$
Assim, $\operatorname{ad}_H$ tem autovalores $2,-2,0$ e é representado na base $(H,E,F)$ por uma matriz $3\times3$ com traço 0 e posto 2. De modo mais geral, uma matriz para $\operatorname{ad}_X$ em uma álgebra de Lie de dimensão 5 tem $5^2=25$ entradas. A representação adjunta de $\mathrm{SU}(3)$ age sobre $\mathfrak{su}(3)$ de dimensão $3^2-1=8$.

## Contraexemplo

Para um grupo de Lie abeliano como $T^n$, a representação adjunta é trivial: $\operatorname{Ad}_g=\mathrm{id}$ para todo $g$, ainda que a álgebra de Lie seja não nula. Assim, uma representação de um grupo de Lie pode ter um núcleo grande, a saber, o centro. Além disso, um homomorfismo de álgebras de Lie $\operatorname{ad}_X$ não é o mesmo objeto que o automorfismo de grupo $\operatorname{Ad}_g$; ele é a versão infinitesimal e pode ser nilpotente mesmo quando a ação do grupo é não trivial.

## Erros comuns

A representação adjunta nem sempre é fiel; seu núcleo para um grupo conexo é o centro. Além disso, $\operatorname{ad}_X$ e $\operatorname{Ad}_g$ vivem em níveis diferentes: um é uma aplicação linear sobre a álgebra de Lie, o outro é um homomorfismo de grupo em $\mathrm{GL}(\mathfrak g)$. O sinal no emparelhamento coadjunto depende da escolha das convenções de ação à esquerda/direita.

## Conceitos relacionados

Baseia-se em álgebras de Lie e teoria de representações. Conduz à forma de Killing, às decomposições em espaços de raízes e à redução simplética sobre órbitas coadjuntas.
