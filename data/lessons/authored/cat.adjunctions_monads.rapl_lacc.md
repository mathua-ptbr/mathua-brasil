# Adjuntos à direita preservam limites

Adjuntos à direita preservam limites e adjuntos à esquerda preservam colimites. Esse teorema fundamental explica por que funtores esquecidos criam ou preservam limites e por que funtores livres preservam coprodutos. Esta lição enuncia e demonstra o teorema da preservação, aplica-o a produtos e coprodutos em conjuntos e calcula imagens de pullbacks sob adjuntos à direita e adjuntos à esquerda.

## Definição e notação

Seja $F:\mathcal{C}\to\mathcal{D}$ adjunto à esquerda de $G:\mathcal{D}\to\mathcal{C}$. Então $G$ preserva todos os limites que existem em $\mathcal{D}$ e $F$ preserva todos os colimites que existem em $\mathcal{C}$. Equivalentemente, os limites em $\mathcal{D}$ que existem são levados por $G$ a limites em $\mathcal{C}$, enquanto os colimites em $\mathcal{C}$ que existem são levados por $F$ a colimites em $\mathcal{D}$. Em particular, $G$ preserva produtos, pullbacks e objetos terminais, enquanto $F$ preserva coprodutos, pushouts e objetos iniciais.

## Adjuntos à direita preservam limites

Um adjunto à direita $R:\mathbf{Set}\to\mathbf{Set}$ que leva um conjunto de $k$ elementos a um conjunto de $m$ elementos preserva o produto $n$-ário de um conjunto de $k$ elementos. Esse produto tem $k^n$ elementos e sua imagem por $R$ é isomorfa ao produto $n$-ário de um conjunto de $m$ elementos, que tem $m^n$ elementos. O teorema da preservação garante o isomorfismo sem precisar conhecer a definição interna de $R$.

## Adjuntos à esquerda preservam colimites

Um adjunto à esquerda $L:\mathbf{Set}\to\mathbf{Set}$ que leva um conjunto de $k$ elementos a um conjunto de $m$ elementos preserva o coproduto $n$-ário de um conjunto de $k$ elementos. Esse coproduto tem $nk$ elementos e sua imagem é o coproduto de $n$ cópias de um conjunto de $m$ elementos, com $nm$ elementos. Assim, a preservação de coprodutos determina a cardinalidade da imagem a partir da imagem de uma única parcela.

## Preservação de pullbacks

O funtor exponencial $R(Y)=Y^2$ em conjuntos, que leva $Y$ ao conjunto das funções de um conjunto de dois elementos em $Y$, é adjunto à direita do funtor produto $X\mapsto X\times2$. Portanto $R$ preserva limites, incluindo pullbacks. Se um pullback $P$ tem fibras de tamanhos $p$ e $q$ sobre cada um de $c$ pontos da base, então $|P|=cpq$ e $|R(P)|=|P^2|=(cpq)^2$.

## Teorema e esboço de demonstração

**Teorema.** Se $F\dashv G$, então $G$ preserva todos os limites e $F$ preserva todos os colimites.

- Demonstração. Seja $D:I\to\mathcal{D}$ um diagrama com cone limite $(L,\lambda_i)$ e seja $G:\mathcal{D}\to\mathcal{C}$ adjunto à direita de $F$. Para mostrar que $(G(L),G(\lambda_i))$ é um limite de $G\circ D$, seja $(X,\mu_i)$ um cone qualquer sobre $G\circ D$ em $\mathcal{C}$. Pela adjunção, os morfismos $\mu_i$ correspondem a morfismos $\mu_i^{\flat}:F(X)\to D(i)$ em $\mathcal{D}$ que formam um cone sobre $D$. A propriedade de limite de $L$ fornece um único morfismo $h^{\flat}:F(X)\to L$ com $\lambda_i\circ h^{\flat}=\mu_i^{\flat}$ para todo $i$. Sob a adjunção, isso corresponde a um único $h:X\to G(L)$ com $G(\lambda_i)\circ h=\mu_i$, mostrando que $(G(L),G(\lambda_i))$ é limite. O enunciado para colimites é dual e usa a mesma bijeção da adjunção na direção oposta.

## Exemplo resolvido

Seja $R:\mathbf{Set}\to\mathbf{Set}$ um adjunto à direita que leva um conjunto de 2 elementos a um conjunto de 4 elementos. O produto de 3 cópias de um conjunto de 2 elementos tem $2^3=8$ elementos e sua imagem por $R$ é isomorfa ao produto de 3 cópias de um conjunto de 4 elementos, que tem $4^3=64$ elementos. Seja $L:\mathbf{Set}\to\mathbf{Set}$ um adjunto à esquerda que leva um conjunto de 3 elementos a um conjunto de 2 elementos; o coproduto de 4 cópias de um conjunto de 3 elementos tem 12 elementos e sua imagem tem $4\cdot2=8$ elementos. Para $R(Y)=Y^2$ aplicado a um pullback de cardinalidade $2\cdot3\cdot2=12$, a imagem tem $12^2=144$ elementos.

## Contraexemplo e erro comum

Um adjunto à esquerda não preserva, em geral, limites, e um adjunto à direita não preserva, em geral, colimites. O funtor grupo livre, dos conjuntos para os grupos, é um adjunto à esquerda e preserva coprodutos, mas não preserva produtos: o grupo livre sobre $A\times B$ não é o produto dos grupos livres sobre $A$ e $B$. Dualmente, o funtor esquecido dos grupos para os conjuntos é um adjunto à direita e preserva produtos, mas não preserva coprodutos, porque o conjunto subjacente de um produto livre é muito maior que a união disjunta dos conjuntos subjacentes.

### Erro comum

Um erro comum é afirmar que qualquer funtor que preserva produtos também preserva todos os limites. Apenas produtos não garantem igualadores ou pullbacks; um funtor pode preservar produtos finitos e ainda assim não preservar igualadores. O teorema do adjunto à direita é mais forte porque usa a adjunção completa entre hom-conjuntos, e não apenas a preservação de uma forma de limite.

## Conceitos relacionados

Esta lição se apoia em adjunções, limites e colimites. Ela conduz a funtores contínuos, morfismos geométricos, condições de exatidão em categorias abelianas e o teorema do funtor adjunto.
