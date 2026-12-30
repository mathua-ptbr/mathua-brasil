# Monomorfismos e epimorfismos

Monomorfismos e epimorfismos são as versões categóricas das aplicações injetoras e sobrejetoras. Eles são definidos por cancelamento, e não pela inspeção de elementos, de modo que fazem sentido em qualquer categoria. Na categoria dos conjuntos, eles coincidem com as injeções e sobrejeções, e esse contexto concreto fornece contagens finitas para praticar.

## Definição e notação

Um morfismo $f:x\to y$ é um **monomorfismo** quando $f\circ g=f\circ h$ implica $g=h$ para todo par de morfismos $g,h:z\to x$. É um **epimorfismo** quando $g\circ f=h\circ f$ implica $g=h$ para todo par $g,h:y\to z$. Um morfismo que é ao mesmo tempo um monomorfismo e um epimorfismo é chamado de **bimorfismo**. Em uma categoria concreta, estes são, respectivamente, morfismos canceláveis à esquerda e canceláveis à direita.

## Monomorfismos e cancelamento à esquerda

Em $\mathbf{Set}$, uma função $f:X\to Y$ é um monomorfismo exatamente quando é injetora. Se $f(x_1)=f(x_2)$ para $x_1,x_2$ distintos, tome duas aplicações de um conjunto unitário em $X$ com valores $x_1$ e $x_2$; compor com $f$ dá a mesma aplicação, violando o cancelamento à esquerda. Reciprocamente, a injetividade dá o cancelamento à esquerda imediatamente. O número de monomorfismos de um conjunto de $a$ elementos para um conjunto de $b$ elementos é o fatorial decrescente $b(b-1)\cdots(b-a+1)$.

## Epimorfismos e cancelamento à direita

Em $\mathbf{Set}$, uma função é um epimorfismo exatamente quando é sobrejetora. Se $f$ omite um ponto $y\in Y$, duas aplicações $Y\to\{0,1\}$ que diferem apenas em $y$ têm compostas iguais com $f$, violando o cancelamento à direita. Reciprocamente, a sobrejetividade dá o cancelamento à direita. O número de epimorfismos de um conjunto de $n$ elementos sobre um conjunto de $k$ elementos é contado por inclusão-exclusão como $\sum_{i=0}^{k}(-1)^i\binom{k}{i}(k-i)^n$.

## Monomorfismos e epimorfismos em conjuntos finitos

Em $\mathbf{Set}$, os bimorfismos são exatamente as bijeções. Uma aplicação que é ao mesmo tempo injetora e sobrejetora é bijetora, e qualquer bijeção é ambas. Entre um conjunto de $n$ elementos e um conjunto de $m$ elementos, existe uma bijeção apenas quando $n=m$, e então há $n!$ bijeções. Em uma categoria geral, essa coincidência pode falhar: um monomorfismo não precisa ser um epimorfismo, e um bimorfismo não precisa ser um isomorfismo.

## Teorema e esboço de prova

**Proposição.** Todo monomorfismo cindido é um monomorfismo, e todo epimorfismo cindido é um epimorfismo.

- Prova. Suponha que $f:x\to y$ tenha uma inversa à esquerda $r:y\to x$ com $r\circ f=1_x$. Se $f\circ g=f\circ h$, componha à esquerda com $r$ para obter $r\circ f\circ g=r\circ f\circ h$, logo $g=h$. Assim, $f$ é um monomorfismo. O argumento dual mostra que um morfismo com uma inversa à direita é um epimorfismo.

## Exemplo resolvido

Em $\mathbf{Set}$, tome $a=3$ e $b=5$. O número de monomorfismos de um conjunto de 3 elementos para um conjunto de 5 elementos é $5\cdot 4\cdot 3=60$. O número de epimorfismos de um conjunto de 5 elementos sobre um conjunto de 3 elementos é contado por inclusão-exclusão: $3^5-3\cdot 2^5+3\cdot 1^5=243-96+3=150$.

## Contraexemplo e erro comum

A inclusão $\mathbb{Z}\hookrightarrow\mathbb{Q}$ na categoria dos anéis com homomorfismos de anéis unitários é um epimorfismo, mas não uma sobrejeção: qualquer homomorfismo de anéis a partir de $\mathbb{Q}$ é determinado por seus valores em $\mathbb{Z}^{-1}$, de modo que é cancelável à direita. Assim, em categorias fora de $\mathbf{Set}$, o epimorfismo não pode ser testado verificando a sobrejetividade nos conjuntos subjacentes.

### Erro comum

Um erro frequente é supor que todo monomorfismo cinde. A inclusão dos inteiros pares $2\mathbb{Z}\hookrightarrow\mathbb{Z}$ é injetora e, portanto, um monomorfismo em grupos abelianos, mas não tem retração: um homomorfismo de grupos $r:\mathbb{Z}\to2\mathbb{Z}$ com $r(2k)=2k$ para todo $k$ teria de satisfazer $r(1)\cdot2=2$, forçando $r(1)=1$, que não está na imagem $2\mathbb{Z}$.

## Conceitos relacionados

Esta aula se baseia em categorias e composição. Ela leva a isomorfismos e morfismos cindidos, igualadores e à dualidade entre monomorfismos e epimorfismos em categorias opostas.
