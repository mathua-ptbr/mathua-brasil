# Cocones e colimites

Um cocone a partir de um diagrama é uma família de morfismos compatíveis de cada objeto do diagrama para um ápice. Um colimite é um cocone universal, o dual de um limite, e inclui coprodutos, coequalizadores e pushouts como casos especiais. Esta lição define cocones, conta-os para diagramas discretos e spans e explica como colimites em conjuntos são calculados como quocientes de uniões disjuntas.

## Definição e notação

Seja $D:I\to\mathcal{C}$ um diagrama. Um **cocone** a partir de $D$ com ápice $A$ é uma família de morfismos $\mu_i:D(i)\to A$ para objetos $i$ de $I$ tal que $\mu_j\circ D(u)=\mu_i$ para todo morfismo $u:i\to j$ em $I$. Um **colimite** é um cocone $(C,\iota_i)$ tal que todo cocone $(A,\mu_i)$ se fatora de modo único através dele: existe um único $h:C\to A$ com $h\circ\iota_i=\mu_i$ para todo $i$.

## Cocones a partir de um diagrama

Para uma categoria de índices discreta com $n$ objetos e um diagrama de $n$ conjuntos, cada um de cardinalidade $k$, um cocone para um ápice $A$ de tamanho $a$ é uma escolha independente de uma função $D(i)\to A$ para cada $i$. Há $a^k$ escolhas para cada objeto, então o número de cocones é $(a^k)^n=a^{kn}$. Para uma categoria de índices não discreta, as aplicações também devem satisfazer a compatibilidade ao longo dos morfismos do diagrama.

## Colimites de spans e pushouts

O colimite de um span $X\leftarrow Z\to Y$ em conjuntos é o pushout, obtido colando $X$ e $Y$ ao longo das imagens de $Z$. Se $Z\to X$ é uma sobrejeção com $|X|=x$, $|Z|=z$ e $Z\to Y$ é uma injeção com $|Y|=y$, o colimite tem $x+y-z$ elementos. Os $y$ elementos de $Y$ na imagem da injeção são identificados com as $x$ fibras da sobrejeção, enquanto os $y-z$ elementos restantes de $Y$ permanecem distintos.

## Colimites de diagramas discretos

O colimite de um diagrama discreto de $n$ conjuntos, cada um de cardinalidade $k$, é o seu coproduto, a união disjunta, que tem $nk$ elementos. As inclusões das parcelas formam o cocone universal e qualquer família de aplicações das parcelas para um ápice se estende de modo único a uma aplicação a partir da união disjunta.

## Teorema e esboço de prova

**Teorema.** Os colimites são únicos a menos de isomorfismo único e, na categoria dos conjuntos, um colimite pode ser calculado como um quociente da união disjunta dos valores do diagrama pela relação de equivalência gerada pela relação $x\sim D(u)(x)$ para todo morfismo $u$ e elemento $x$.

- Prova. Forme a união disjunta $\bigsqcup_{i}D(i)$ e imponha a relação de equivalência gerada pelos pares $(x,D(u)(x))$ para cada morfismo $u:i\to j$ e $x\in D(i)$. O quociente $Q$ recebe aplicações de cada $D(i)$ e elas são compatíveis com todos os $u$ por construção. Dado qualquer cocone compatível $\mu_i:D(i)\to A$, a aplicação da união disjunta desce ao quociente precisamente porque $\mu_j(D(u)(x))=\mu_i(x)$. A unicidade da aplicação que desce segue porque as inclusões cobrem $Q$. Isso prova a propriedade universal e, portanto, a construção. A unicidade dos colimites segue do argumento geral dos dois cocones.

## Exemplo resolvido

Em $\mathbf{Set}$, um cocone a partir de um diagrama discreto de 3 conjuntos, cada um de tamanho 2, para um ápice de tamanho 4 tem $(4^2)^3=4^6=4096$ escolhas. O colimite de um diagrama discreto de 5 conjuntos, cada um de tamanho 3, é um coproduto com $5\cdot3=15$ elementos. Para um span com $|X|=3$, $|Z|=5$, $|Y|=7$, em que $Z\to X$ é sobrejetora e $Z\to Y$ é injetora, o colimite tem $3+7-5=5$ elementos.

## Contraexemplo e erro comum

Os colimites em grupos não são calculados tomando apenas um quociente da união disjunta dos conjuntos subjacentes. O coproduto de dois grupos é o produto livre e o coequalizador de homomorfismos de grupos é um quociente pelo fecho normal. A fórmula de componentes no nível dos conjuntos para colimites se aplica a categorias cujo funtor esquecimento preserva os colimites relevantes, como conjuntos ou módulos.

### Erro comum

Um erro comum é confundir um cocone com um cone ao contar morfismos a partir de um diagrama. Um cone aponta para dentro do diagrama a partir de um ápice, enquanto um cocone aponta para fora do diagrama em direção a um ápice. Para um diagrama discreto de $n$ conjuntos de tamanho $k$, os cones a partir de um ápice unitário somam $k^n$, enquanto os cocones para um ápice de $a$ elementos somam $(a^k)^n=a^{kn}$. Tanto a direção dos morfismos quanto a posição do expoente importam.

## Conceitos relacionados

Esta lição se baseia em cones e limites categóricos. Ela leva a pushouts, colimites em categorias de pré-feixes, cocompletude e adjuntos à esquerda que preservam colimites.
