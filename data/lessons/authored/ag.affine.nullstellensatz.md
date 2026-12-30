# Teorema dos Zeros de Hilbert

O Nullstellensatz conecta a geometria com a álgebra comutativa sobre um corpo algebricamente fechado. Sua forma fraca afirma que um ideal com lugar geométrico de zeros comum vazio é o ideal unitário, e sua forma forte identifica o ideal de anulamento de um conjunto de zeros com o radical do ideal original. Ambas as afirmações falham quando o corpo não é algebricamente fechado, razão pela qual a hipótese de fechamento algébrico é declarada explicitamente em todas as versões.

## Definições e hipóteses

Seja $k$ um corpo algebricamente fechado e seja $R=k[x_1,\dots,x_n]$. Para um ideal $I\subset R$, lembre-se de que $V(I)=\{P\in k^n:f(P)=0\text{ para todo } f\in I\}$ e
$$I(V(I))=\{g\in R: g(P)=0 \text{ para todo } P\in V(I)\}.$$
O radical de $I$ é $\sqrt{I}=\{g\in R: g^m\in I\text{ para algum }m\ge1\}$.

**Definição.** Um ideal $\mathfrak{m}\subset R$ é maximal quando o quociente $R/\mathfrak{m}$ é um corpo. Para um ponto $P=(a_1,\dots,a_n)$, o ideal $\mathfrak{m}_P=(x_1-a_1,\dots,x_n-a_n)$ é maximal com corpo residual $k$. O Nullstellensatz afirma que esses são todos os ideais maximais quando $k$ é algebricamente fechado.

## Teorema e demonstração

**Teorema (Nullstellensatz fraco).** Sobre um corpo algebricamente fechado $k$, um ideal $I\subset k[x_1,\dots,x_n]$ satisfaz $V(I)=\emptyset$ se e somente se $1\in I$. Equivalentemente, todo ideal maximal de $k[x_1,\dots,x_n]$ tem a forma $(x_1-a_1,\dots,x_n-a_n)$ para algum $a_i\in k$.

**Teorema (Nullstellensatz forte).** Sobre um corpo algebricamente fechado $k$, todo ideal $I\subset k[x_1,\dots,x_n]$ satisfaz
$$I(V(I))=\sqrt{I}.$$

**Esboço da demonstração.** A inclusão $\sqrt{I}\subset I(V(I))$ é imediata: se $g^m\in I$, então $g^m(P)=0$ em todo $P\in V(I)$, e como $k$ é um corpo isso força $g(P)=0$. Para a inclusão reversa, seja $g\in I(V(I))$. Aplique o truque de Rabinowitsch no anel $k[x_1,\dots,x_n,t]$ com o ideal $J=I+(tg-1)$. Se um ponto $(P,s)$ satisfizesse $J$, então $P\in V(I)$ e $s g(P)=1$, contradizendo $g(P)=0$. Logo $V(J)=\emptyset$, de modo que o Nullstellensatz fraco fornece $1\in J$. Escrevendo
$$1=\sum_i h_i f_i + h(tg-1)$$
com $f_i\in I$ e eliminando os denominadores, obtém-se $g^m\in I$ para algum $m\ge1$. Essa derivação acopla a forma fraca à forma forte por meio da variável extra $t$.

## Exemplo resolvido e modos de falha

**Exemplo resolvido.** Em $k[x,y]$ com $k$ algebricamente fechado, tome $I=(x^2-y,y)$. Então $V(I)$ consiste nos pontos com $y=0$ e $x^2=0$, portanto apenas $(0,0)$. O ideal de anulamento desse ponto é $(x,y)$. O ideal $I$ não é radical porque $x\notin I$ enquanto $x^2=y\in I$. O Nullstellensatz forte prevê $\sqrt{I}=(x,y)$, o que coincide exatamente com $I(V(I))$. Uma verificação numérica sobre $\mathbb{F}_5$ não é válida aqui porque $\mathbb{F}_5$ não é algebricamente fechado, mas sobre $\mathbb{C}$ a conclusão é exata.

**Contraexemplo.** Sobre $\mathbb{R}$, o ideal $I=(x^2+1)\subset\mathbb{R}[x]$ tem $V(I)=\emptyset$ porque nenhum número real ao quadrado resulta em $-1$, mas $1\notin I$. Assim, o Nullstellensatz fraco falha sem o fechamento algébrico. De modo semelhante, o ideal $(x^2+1)$ é maximal em $\mathbb{R}[x]$, mas não tem a forma $(x-a)$ com $a\in\mathbb{R}$.

**Erro comum.** É tentador escrever $I(V(I))=I$ para todo ideal. A igualdade é falsa para ideais não radicais, como $(x^2)$ em $k[x]$, cujo conjunto de zeros é $\{0\}$ e cujo ideal de anulamento é $(x)$. Sempre substitua $I$ por seu radical antes de esperar a igualdade, e nunca omita a hipótese de fechamento algébrico.

## Conceitos relacionados

Esta aula se apoia nos anéis de coordenadas de variedades afins. Ela fundamenta a correspondência ideal-variedade, as variedades irredutíveis e a demonstração da função de Hilbert afim por meio de métodos de Groebner.
