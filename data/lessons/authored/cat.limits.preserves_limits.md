# Preservação de limites

Um funtor preserva limites quando leva cones limites em cones limites. Adjuntos à direita sempre preservam limites e muitos funtores familiares, como os funtores produto e hom, preservam limites em uma das variâncias. Esta aula define a preservação de limites, calcula imagens de produtos e pullbacks sob funtores que preservam limites e prova o enunciado geral de preservação para funtores representáveis.

## Definição e notação

Um funtor $F:\mathcal{C}\to\mathcal{D}$ **preserva limites** de uma forma $I$ se, sempre que $(L,\lambda_i)$ é um limite de um diagrama $D:I\to\mathcal{C}$, o cone imagem $(F(L),F(\lambda_i))$ é um limite de $F\circ D$ em $\mathcal{D}$. Ele **preserva todos os limites** se preserva limites de toda forma pequena. Dualmente, a preservação de colimites é definida por meio de cocones.

## Preservação de produtos

Se $F$ preserva produtos, então, para quaisquer objetos $A,B$, a aplicação canônica $F(A\times B)\to F(A)\times F(B)$ é um isomorfismo. Consequentemente, se $F$ leva um conjunto $A$ de $a$ elementos a um conjunto de $p$ elementos e um conjunto $B$ de $b$ elementos a um conjunto de $q$ elementos, então $F(A\times B)$ tem $pq$ elementos. As cardinalidades de $A$ e $B$ não aparecem diretamente na fórmula do produto, exceto por meio das imagens sob $F$.

## Preservação de potências

Se $F$ preserva produtos e leva um conjunto de $k$ elementos a um conjunto de $m$ elementos, então ele leva o produto $n$-upla de um conjunto de $k$ elementos ao produto $n$-upla de um conjunto de $m$ elementos. O produto $n$-upla de um conjunto de $k$ elementos tem $k^n$ elementos, enquanto sua imagem tem $m^n$ elementos. É por isso que um funtor que preserva produtos finitos satisfaz $F(A^n)\cong F(A)^n$.

## Preservação de pullbacks

O funtor $F(X)=X\times X$ em conjuntos é o funtor produto diagonal e preserva limites porque limites comutam com limites. Se um pullback $P$ de duas aplicações sobre uma base de $c$ elementos tem fibras de tamanhos $p$ e $q$ sobre cada ponto da base, então $|P|=cpq$ e $F(P)=P\times P$ tem $(cpq)^2$ elementos. Isso ilustra como um funtor que preserva limites transporta uma cardinalidade limite aplicando a mesma construção ao objeto limite.

## Teorema e esboço de prova

**Teorema.** Todo funtor hom representável $\operatorname{Hom}(c,-):\mathcal{C}\to\mathbf{Set}$ preserva limites e todo adjunto à direita preserva limites.

- Prova. Para o funtor hom, um cone limite $(L,\lambda_i)$ de $D$ dá um cone $\operatorname{Hom}(c,L)\to\operatorname{Hom}(c,D(i))$ por pós-composição. Um cone de um conjunto $X$ em $\operatorname{Hom}(c,D(i))$ é uma família de funções $X\to\operatorname{Hom}(c,D(i))$, equivalentemente uma família de morfismos $c\to D(i)$ indexada por $X$ e natural em $X$; a propriedade de limite de $L$ fornece um único morfismo $c\to L$ para cada ponto de $X$, que é uma única função $X\to\operatorname{Hom}(c,L)$. Logo o cone imagem é limite. Para um adjunto à direita $G$ com adjunto à esquerda $F$, a bijeção da adjunção $\operatorname{Hom}(F(-),-)\cong\operatorname{Hom}(-,G(-))$ converte cones em cones e mostra que $G$ leva cones limites em cones limites.

## Exemplo resolvido

Se um funtor que preserva limites $F$ leva um conjunto de 3 elementos a um conjunto de 5 elementos e um conjunto de 4 elementos a um conjunto de 2 elementos, então $F(A\times B)$ tem $5\cdot2=10$ elementos. Um funtor que preserva produtos e leva um conjunto de 2 elementos a um conjunto de 3 elementos leva o produto de 4 cópias de um conjunto de 2 elementos a um conjunto de $3^4=81$ elementos. Aplicando $F(X)=X\times X$ a um pullback de cardinalidade $2\cdot3\cdot4=24$ obtém-se um conjunto de cardinalidade $24^2=576$.

## Contraexemplo e erro comum

Um adjunto à esquerda não preserva limites em geral. O funtor grupo livre, dos conjuntos para os grupos, é um adjunto à esquerda e preserva coprodutos, levando uma união disjunta de conjuntos geradores a um produto livre, mas não preserva produtos: o grupo livre sobre um produto de dois conjuntos não é o produto dos grupos livres. De modo semelhante, o funtor esquecimento, dos grupos para os conjuntos, preserva limites, mas não todos os colimites.

### Erro comum

Um erro comum é supor que todo funtor preserva limites porque preserva identidades e composição. A preservação de limites é uma condição extra de exatidão. Por exemplo, o funtor $A\mapsto A\otimes\mathbb{Z}/2$ em grupos abelianos preserva somas diretas finitas, e somas diretas finitas são produtos finitos em grupos abelianos, mas não preserva igualadores: o núcleo da multiplicação por 2 em $\mathbb{Z}$ é 0, enquanto o núcleo da multiplicação por 2 em $\mathbb{Z}/2$ é $\mathbb{Z}/2$. Assim, preservar apenas produtos não implica preservar todos os limites.

## Conceitos relacionados

Esta aula se apoia em limites e adjunções. Ela conduz a adjuntos à direita que preservam limites, funtores exatos, condições de feixe e à preservação de limites pelo mergulho de Yoneda.
