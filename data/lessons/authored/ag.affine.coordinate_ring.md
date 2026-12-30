# Anéis de coordenadas de variedades afins

O anel de coordenadas registra as funções polinomiais que uma variedade consegue enxergar. É uma álgebra reduzida e finitamente gerada sobre o corpo base, e transforma questões geométricas sobre pontos, subvariedades e aplicações em álgebra comutativa. Para uma hipersuperfície principal em duas variáveis, o quociente pode colapsar em um anel de polinômios familiar, o que torna o anel um modelo computacional útil da geometria.

## Definições e hipóteses

Seja $X\subset \mathbb{A}^n_k$ um conjunto algébrico afim com ideal de anulamento $I(X)\subset k[x_1,\dots,x_n]$. O anel de coordenadas de $X$ é
$$k[X]=k[x_1,\dots,x_n]/I(X).$$
Os elementos de $k[X]$ são restrições de funções polinomiais a $X$, e dois polinômios definem a mesma função regular precisamente quando sua diferença se anula em $X$. As imagens das funções coordenadas são denotadas por $\bar{x}_1,\dots,\bar{x}_n$.

**Definição.** Uma $k$-álgebra afim é uma $k$-álgebra finitamente gerada. Seu espectro maximal consiste nos ideais maximais e, quando $k$ é algebricamente fechado, os pontos fechados de $X$ correspondem bijetivamente aos ideais maximais de $k[X]$ via $P\mapsto\mathfrak{m}_P/I(X)$. O anel de coordenadas é reduzido porque $I(X)$ é uma interseção de ideais maximais e, portanto, radical.

## Teorema e demonstração

**Teorema.** Para um conjunto algébrico afim não vazio $X\subset\mathbb{A}^n_k$, o anel de coordenadas $k[X]$ é uma $k$-álgebra reduzida e finitamente gerada. Dois conjuntos algébricos afins são isomorfos como variedades afins precisamente quando seus anéis de coordenadas são isomorfos como $k$-álgebras, de forma contravariante.

**Esboço da demonstração.** A geração finita decorre do fato de que o quociente de $k[x_1,\dots,x_n]$ é gerado pelas imagens das $n$ funções coordenadas. A redução decorre de que $f\in I(X)$ exatamente quando $f(P)=0$ para todo $P\in X$, de modo que $f^m\in I(X)$ com $m\ge1$ força $f\in I(X)$. Uma aplicação polinomial $F:Y\to X$ induz $F^*:k[X]\to k[Y]$ por pré-composição $g\mapsto g\circ F$. Reciprocamente, todo homomorfismo de $k$-álgebras $k[X]\to k[Y]$ envia $\bar{x}_i$ a um elemento de $k[Y]$ representado por um polinômio nas coordenadas de $Y$, e essas imagens definem o morfismo. Essa derivação mostra por que as conexões de Galois entre pontos e ideais se tornam uma equivalência de categorias sobre objetos reduzidos.

Como consequência, uma apresentação $k[X]\cong k[y_1,\dots,y_s]/J$ descreve $X$ como uma subvariedade fechada do espaço afim de dimensão $s$.

## Exemplo resolvido e modos de falha

**Exemplo resolvido.** Considere $X=V(y-x^2)\subset\mathbb{A}^2_k$. O homomorfismo de substituição $k[x,y]\to k[x]$ que envia $x\mapsto x$ e $y\mapsto x^2$ tem núcleo $(y-x^2)$ e é sobrejetor. Portanto,
$$k[X]\cong k[x,y]/(y-x^2)\cong k[x].$$
O anel quociente é um anel de polinômios em uma variável e é um domínio, logo $X$ é irredutível. Um segundo exemplo é $A=k[x,y]/(x^2,y^3)$. Seus monômios padrão são $1,x,y,xy,y^2,xy^2$, de modo que $\dim_k A=2\cdot 3=6$ e $A$ é um espaço vetorial de dimensão seis sobre $k$.

**Contraexemplo.** O quociente $k[x,y]/(x^2)$ não é o anel de coordenadas de nenhuma variedade afim reduzida, porque a classe de $x$ é um elemento nilpotente não nulo. Seu conjunto de anulamento subjacente é $V(x)$, cujo anel de coordenadas verdadeiro é $k[x,y]/(x)$ e é reduzido. Quocientar por um ideal não radical preserva dados nilpotentes infinitesimais que um conjunto de pontos não consegue detectar.

**Erro comum.** Os estudantes frequentemente escrevem $V(f)$ e então usam $k[x]/I$ para qualquer ideal $I$ que tenha o mesmo conjunto de zeros que $f$, sem passar ao radical. O anel de coordenadas de $V(f)$ é sempre $k[x,y]/\sqrt{(f)}$, e um espessamento nilpotente pertence à teoria de esquemas, e não ao anel de coordenadas da variedade reduzida.

## Conceitos relacionados

Esta aula se apoia em conjuntos algébricos afins e na teoria de ideais em anéis de polinômios. Ela alimenta o Nullstellensatz, as aplicações polinomiais e morfismos e as bases de Groebner e formas normais.
