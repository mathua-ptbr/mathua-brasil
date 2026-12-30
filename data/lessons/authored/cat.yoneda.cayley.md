# Imersão de Cayley via Yoneda

O teorema clássico de Cayley imerge todo grupo em um grupo simétrico por meio da translação à esquerda. Yoneda revela isso como um caso particular da imersão de Yoneda: um grupo visto como uma categoria com um único objeto imerge em pré-feixes, que são ações de grupo, e a ação regular fornece a representação de Cayley. Esta aula enuncia a imersão de Cayley, conta sua imagem e seus elementos não identidade e calcula o índice em um grupo simétrico.

## Definição e notação

**Teorema de Cayley.** Todo grupo $G$ imerge no grupo simétrico $\operatorname{Sym}(G)$ de todas as permutações de seu conjunto subjacente, enviando $g$ na translação à esquerda $L_g(h)=gh$.

## Imersão de Cayley por Yoneda

Considere um grupo $G$ como uma categoria com um único objeto. Sua imersão de Yoneda envia o único objeto ao pré-feixe representável, que é a ação regular à esquerda de $G$ sobre o conjunto subjacente de $G$. Para um grupo finito $G$ obtido como o produto direto de grupos cíclicos de ordens $a$ e $b$, o grupo tem $ab$ elementos, de modo que o subgrupo imagem de $\operatorname{Sym}(G)$ consiste em $ab$ permutações.

## Imagem e elementos não identidade

A aplicação $g\mapsto L_g$ é injetora porque $L_g(1)=g$, então o subgrupo imagem tem exatamente tantos elementos quanto $G$. No produto direto de grupos cíclicos de ordens $a$ e $b$, isso dá $ab$ elementos na imagem, dos quais $ab-1$ são permutações não identidade. A identidade corresponde ao elemento neutro de $G$, que age trivialmente sobre o conjunto subjacente.

## Classes laterais da imagem de Cayley

Como a imagem de Cayley é um subgrupo de $\operatorname{Sym}(G)$ de ordem $|G|$ e $|\operatorname{Sym}(G)|=|G|!$, o teorema de Lagrange dá o índice como $|G|!/|G|=(|G|-1)!$. Para um grupo de ordem $g$, o número de classes laterais à esquerda do subgrupo imagem de Cayley em $\operatorname{Sym}(G)$ é, portanto, $(g-1)!$.

## Teorema e esboço da demonstração

**Teorema (Cayley).** A aplicação $g\mapsto L_g$ é um homomorfismo de grupos injetor de $G$ em $\operatorname{Sym}(G)$.

- Demonstração. Para $g,h,k\in G$, $L_g(L_h(k))=g(hk)=(gh)k=L_{gh}(k)$ pela associatividade, logo $L_g\circ L_h=L_{gh}$. O elemento neutro age como a permutação identidade porque $1\cdot k=k$. O inverso de $L_g$ é $L_{g^{-1}}$, então cada $L_g$ é uma permutação. Se $L_g=L_h$, então avaliando em 1 obtemos $g=h$, logo o homomorfismo é injetor e sua imagem tem $|G|$ elementos.

## Exemplo resolvido

Seja $G$ o produto direto de grupos cíclicos de ordens 2 e 3, de modo que $|G|=6$. A imagem de Cayley em $\operatorname{Sym}(G)$ tem 6 permutações, das quais 5 são não identidade. O grupo simétrico tem ordem $6!=720$, então o subgrupo tem índice $720/6=120=(6-1)!$.

## Contraexemplo e erro comum

A imersão de Cayley usa translações à esquerda, não permutações arbitrárias. Nem toda permutação do conjunto subjacente de $G$ é uma translação à esquerda: para o grupo cíclico $C_3=\{0,1,2\}$, a transposição que troca 1 e 2 e fixa 0 não é nenhuma translação $x\mapsto x+g$. Assim, a imagem é um subgrupo próprio do grupo simétrico quando $|G|\ge3$.

### Erro comum

Um erro comum é contar a imagem da imersão de Cayley como a ordem do grupo simétrico em vez da ordem de $G$. A imersão é injetora, então a imagem tem exatamente $|G|$ elementos, enquanto $|\operatorname{Sym}(G)|=|G|!$. Confundir esses valores leva a contagens incorretas de classes laterais e de elementos não identidade.

## Conceitos relacionados

Esta aula se apoia na imersão de Yoneda e em ações de grupo. Ela conduz às ações de grupo como pré-feixes em categorias com um único objeto, ao lema de Yoneda para grupos e às representações de grupos sobre conjuntos.
