# Funtores covariantes

Um funtor covariante transporta objetos e morfismos de uma categoria para outra, preservando identidades e composição. É a noção categórica de aplicação que preserva estrutura entre categorias e transforma diagramas na origem em diagramas no destino. Esta aula define funtores covariantes, conta-os em categorias discretas, categorias finas e categorias com um único objeto e prova a lei básica de composição.

## Definição e notação

Um **funtor covariante** $F:\mathcal{C}\to\mathcal{D}$ associa um objeto $F(x)$ de $\mathcal{D}$ a cada objeto $x$ de $\mathcal{C}$ e um morfismo $F(f):F(x)\to F(y)$ a cada morfismo $f:x\to y$ em $\mathcal{C}$. Ele satisfaz $F(1_x)=1_{F(x)}$ para todo objeto e $F(g\circ f)=F(g)\circ F(f)$ para todo par composável. Um funtor de uma categoria para si mesma é um **endofuntor**.

## Functorialidade e categorias discretas

Um funtor da categoria discreta sobre $n$ objetos não tem equações de composição a verificar além de preservar a identidade de cada objeto. Ele é, portanto, determinado por uma escolha arbitrária de um dos $m$ objetos em uma categoria discreta de destino para cada um dos $n$ objetos da origem, o que dá $m^n$ funtores. De modo mais geral, a functorialidade significa que todo diagrama comutativo na origem é levado a um diagrama comutativo no destino, pois os dois compostos de um diagrama são enviados aos dois compostos no destino.

## Funtores entre categorias finas

Quando a origem e o destino são categorias finas, um funtor existe exatamente quando a aplicação sobre os objetos preserva a ordem: $x\le y$ implica $F(x)\le F(y)$. A condição de envio de morfismos é automática, pois cada hom-conjunto não vazio é um singleton e a única flecha deve ser levada à única flecha. O número de aplicações que preservam a ordem de uma cadeia de $m$ elementos para uma cadeia de $n$ elementos é o coeficiente binomial $\binom{m+n-1}{m}$.

## Funtores entre categorias com um único objeto

Uma categoria com um único objeto é um monoide, e um funtor covariante entre categorias com um único objeto é um homomorfismo de monoides que preserva a identidade e a multiplicação. Para os grupos cíclicos $C_m$ e $C_n$ vistos como categorias com um único objeto, um homomorfismo é determinado pela imagem do gerador, que pode ser qualquer elemento de $C_n$ cuja ordem divida tanto $m$ quanto $n$. O número de tais elementos é $\gcd(m,n)$, logo há $\gcd(m,n)$ funtores covariantes $C_m\to C_n$.

## Teorema e esboço de prova

**Teorema.** Funtores covariantes preservam isomorfismos e comutam com a composição de funtores.

- Prova. Seja $F:\mathcal{C}\to\mathcal{D}$ um funtor e seja $f:x\to y$ com inverso $g:y\to x$. Então $F(g)\circ F(f)=F(g\circ f)=F(1_x)=1_{F(x)}$ e, de modo análogo, $F(f)\circ F(g)=1_{F(y)}$, logo $F(f)$ é um isomorfismo com inverso $F(g)$. Se $F:\mathcal{C}\to\mathcal{D}$ e $G:\mathcal{D}\to\mathcal{E}$ são funtores, então $(G\circ F)(1_x)=G(1_{F(x)})=1_{G(F(x))}$ e $(G\circ F)(g\circ f)=G(F(g)\circ F(f))=G(F(g))\circ G(F(f))$, logo $G\circ F$ é um funtor.

## Exemplo resolvido

Um funtor covariante da categoria discreta sobre 3 objetos para a categoria discreta sobre 4 objetos tem $4^3=64$ escolhas. O número de funtores covariantes de uma cadeia de 3 elementos para uma cadeia de 4 elementos é $\binom{3+4-1}{3}=\binom{6}{3}=20$. O número de funtores do grupo cíclico $C_6$ para o grupo cíclico $C_9$ vistos como categorias com um único objeto é $\gcd(6,9)=3$.

## Contraexemplo e erro comum

O funtor esquecimento de grupos para conjuntos é covariante, mas a construção do conjunto das partes $X\mapsto\mathcal{P}(X)$ não é covariante da maneira ingênua via imagem direta para todas as funções: a imagem direta preserva a identidade e as uniões, mas a imagem direta de uma composição é o composto das imagens diretas apenas em uma ordem, e a imagem inversa é a construção contravariante. Misturar imagem direta e imagem inversa quebra a functorialidade.

### Erro comum

Um erro comum é verificar apenas que $F$ envia morfismos a morfismos e esquecer a equação de composição $F(g\circ f)=F(g)\circ F(f)$. Por exemplo, enviar todo objeto de uma categoria a um objeto fixo e todo morfismo a um endomorfismo fixo não identidade desse objeto falha na functorialidade, pois as identidades devem ser levadas a identidades.

## Conceitos relacionados

Esta aula se apoia em categorias e composição. Ela conduz a funtores contravariantes, transformações naturais, categorias de funtores e equivalência de categorias.
