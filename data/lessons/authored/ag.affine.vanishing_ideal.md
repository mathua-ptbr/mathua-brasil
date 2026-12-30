# Ideais de anulamento e correspondência ideal-variedade

Os operadores V e I formam uma conexão de Galois entre subconjuntos do espaço afim e ideais do anel de polinômios. Sobre um corpo algebricamente fechado, a conexão se restringe a uma bijeção que inverte a ordem entre conjuntos algébricos afins e ideais radicais. Esse dicionário é o resultado estrutural central da geometria afim clássica e transforma perguntas sobre subvariedades e uniões em perguntas sobre ideais primos e radicais.

## Definições e hipóteses

Seja $R=k[x_1,\dots,x_n]$ sobre um corpo $k$. Para um subconjunto $A\subset k^n$, defina seu ideal de anulamento
$$I(A)=\{f\in R:f(P)=0\text{ para todo }P\in A\},$$
e para $J\subset R$ defina $V(J)=\{P\in k^n:f(P)=0\text{ para todo }f\in J\}$.

**Definição.** Os operadores $V$ e $I$ invertem a inclusão: $A\subset B$ implica $I(B)\subset I(A)$ e $J\subset K$ implica $V(K)\subset V(J)$. Além disso, para todo $A$ e todo ideal $J$ tem-se
$$A\subset V(I(A)),\qquad J\subset I(V(J)),$$
com igualdade $V(I(A))=V(A)$ quando $A$ é algébrico afim e $I(V(J))=\sqrt{J}$ quando $k$ é algebricamente fechado.

## Teorema e demonstração

**Teorema (Correspondência ideal-variedade).** Seja $k$ algebricamente fechado. As aplicações $V$ e $I$ fornecem bijeções mutuamente inversas que invertem a ordem
$$\{\text{conjuntos algébricos afins }X\subset k^n\}\longleftrightarrow\{\text{ideais radicais }J\subset k[x_1,\dots,x_n]\}.$$
Sob essa bijeção, conjuntos algébricos irredutíveis correspondem a ideais primos, pontos correspondem a ideais maximais e uniões finitas correspondem a interseções de ideais.

**Esboço da demonstração.** Comece com um ideal radical $J=\sqrt{J}$. O Nullstellensatz forte fornece $I(V(J))=\sqrt{J}=J$, logo $I\circ V$ é a identidade sobre ideais radicais. Para um conjunto algébrico afim $X=V(J)$ tem-se $V(I(X))=V(I(V(J)))=V(J)=X$, logo $V\circ I$ é a identidade sobre conjuntos algébricos. A inversão da ordem é imediata a partir das definições. Um ideal primo $\mathfrak{p}$ fornece um conjunto irredutível porque $V(\mathfrak{p})=V(\mathfrak{a})\cup V(\mathfrak{b})=V(\mathfrak{a}\cap\mathfrak{b})$ força $\mathfrak{p}\supset\mathfrak{a}\cap\mathfrak{b}$ e, portanto, $\mathfrak{p}$ contém $\mathfrak{a}$ ou $\mathfrak{b}$. Essa dedução explica por que a correspondência só é exata após tomar radicais.

Interseções de ideais correspondem a uniões finitas porque $V(J\cap K)=V(JK)=V(J)\cup V(K)$ sobre qualquer corpo.

## Exemplo resolvido e modos de falha

**Exemplo resolvido.** Tome dois pontos $X=\{1,2\}\subset\mathbb{A}^1_{\mathbb{C}}$. Um polinômio se anula em ambos os pontos exatamente quando é divisível por $(x-1)(x-2)=x^2-3x+2$, logo
$$I(X)=(x^2-3x+2).$$
Esse ideal é radical e seu conjunto de zeros é de fato $\{1,2\}$. Em $\mathbb{C}[x,y]$, a parábola $V(y-x^2)$ tem ideal de anulamento $(y-x^2)$ porque $y-x^2$ é irredutível e, portanto, primo. A correspondência envia o ponto $(0,0)$ ao ideal maximal $(x,y)$.

**Contraexemplo.** Sobre um corpo algebricamente fechado, os ideais $(x)$ e $(x^2)$ em $k[x]$ têm o mesmo conjunto de zeros $\{0\}$, mas são distintos e apenas $(x)$ é radical. Assim, a correspondência realmente precisa de ideais radicais e não é uma bijeção sobre todos os ideais. Sobre $\mathbb{R}$, o ideal $(x^2+1)$ é radical com conjunto de zeros vazio, mostrando que o fechamento algébrico é essencial mesmo para ideais radicais.

**Erro comum.** Os estudantes frequentemente invertem as operações de ideais e variedades. As identidades corretas são $V(I+J)=V(I)\cap V(J)$ e $V(I\cap J)=V(I)\cup V(J)$, esta última porque $IJ\subset I\cap J\subset I,J$ e $V(IJ)=V(I)\cup V(J)$. Substituir $I\cap J$ por $I+J$ ao traduzir somas de ideais em interseções geométricas produz erros de inclusão que podem ocultar componentes extras.

## Conceitos relacionados

Esta aula se apoia em anéis de coordenadas de variedades afins e conjuntos algébricos afins. Ela alimenta o Nullstellensatz, componentes irredutíveis e cálculos de anéis de coordenadas.
