# Funtores aditivos e categorias abelianas

Categorias abelianas são categorias aditivas nas quais todo morfismo tem núcleo e conúcleo e todo monomorfismo e epimorfismo é normal. Espaços vetoriais sobre um corpo são a categoria abeliana prototípica. Funtores aditivos preservam somas diretas finitas e objetos zero, e a exatidão é medida por núcleos e conúcleos. Esta aula define funtores aditivos e categorias abelianas, calcula cardinalidades de biprodutos, núcleos e pullbacks sobre corpos finitos e prova o teorema do posto e da nulidade.

## Definição e notação

Uma **categoria aditiva** é uma categoria enriquecida sobre grupos abelianos na qual toda família finita de objetos tem um biproduto. Uma **categoria abeliana** é uma categoria aditiva na qual todo morfismo tem núcleo e conúcleo e todo monomorfismo é o núcleo de algum morfismo. Um **funtor aditivo** entre categorias aditivas preserva a adição nos conjuntos de homomorfismos e os biprodutos finitos. A categoria $\mathrm{Vect}_k$ dos espaços vetoriais sobre um corpo $k$ é abeliana.

## Funtores aditivos e biprodutos

Um funtor aditivo preserva biprodutos finitos, logo envia uma soma direta de objetos a uma soma direta de suas imagens. Sobre um corpo finito com $q$ elementos, um espaço vetorial de dimensão $k$ tem $q^k$ elementos e a soma direta de $n$ cópias de um espaço de dimensão $k$ tem dimensão $nk$. Sua cardinalidade é, portanto, $q^{nk}$.

## Núcleos e o teorema do posto e da nulidade

Na categoria dos espaços vetoriais sobre um corpo, o núcleo de uma aplicação linear $f:V\to W$ é o equalizador de $f$ e da aplicação nula, e o teorema do posto e da nulidade fornece $\dim\ker f=\dim V-\operatorname{rank} f$. Se $\dim V=n$ sobre um corpo finito com $q$ elementos e $\operatorname{rank} f=r$, então o núcleo tem dimensão $n-r$ e cardinalidade $q^{n-r}$. A dimensão do espaço de chegada não afeta o tamanho do núcleo uma vez conhecido o posto, desde que a aplicação exista.

## Pullbacks em espaços vetoriais

Em uma categoria abeliana, os pullbacks existem e são calculados por meio de núcleos. Seja $f:V\to W$ uma aplicação linear sobrejetora com $\dim V=v$ e $\dim W=w$, e seja $g:U\to W$ uma aplicação linear qualquer com $\dim U=u$. O pullback consiste nos pares $(v,u)$ com $f(v)=g(u)$. Para cada um dos $q^u$ elementos de $U$ há $|\ker f|=q^{v-w}$ escolhas de pré-imagem em $V$, de modo que o pullback tem cardinalidade $q^u\cdot q^{v-w}=q^{u+v-w}$.

## Teorema e esboço de prova

**Teorema (posto e nulidade para categorias abelianas em espaços vetoriais).** Para uma aplicação linear $f:V\to W$ sobre um corpo finito com $q$ elementos, $|\ker f|=q^{\dim V-\operatorname{rank} f}$ e a sequência $0\to\ker f\to V\to\operatorname{im}f\to0$ é uma sequência exata em uma categoria abeliana.

- Prova. O primeiro teorema do isomorfismo identifica $V/\ker f$ com a imagem de $f$, que tem dimensão $r=\operatorname{rank} f$. Logo $\dim V=\dim\ker f+r$, de modo que $\dim\ker f=n-r$. Um espaço vetorial de dimensão $m$ sobre um corpo com $q$ elementos tem $q^m$ elementos, pois um vetor é uma escolha de $m$ coordenadas em $\mathbb{F}_q$, portanto $|\ker f|=q^{n-r}$. O equalizador de $f$ e 0 é precisamente o núcleo, e o quociente pelo núcleo é o coequalizador de $f$ e 0, de modo que a sequência formada por um núcleo seguido da coimagem é exata no sentido das categorias abelianas.

## Exemplo resolvido

Sobre $\mathbb{F}_2$, seja $V$ de dimensão 5, $W$ de dimensão 4 e seja $f:V\to W$ com posto 3. Então $\dim\ker f=5-3=2$ e $|\ker f|=2^2=4$. A soma direta de 3 cópias de um espaço de dimensão 2 sobre $\mathbb{F}_3$ tem dimensão 6 e cardinalidade $3^6=729$. Para uma sobrejeção $f:V\to W$ com $\dim V=4$, $\dim W=2$ sobre $\mathbb{F}_2$ e $g:U\to W$ com $\dim U=3$, o pullback tem dimensão $3+4-2=5$ e cardinalidade $2^5=32$.

## Contraexemplo e erro comum

Nem toda categoria aditiva é abeliana. A categoria dos grupos abelianos sem torção é aditiva, mas não possui todos os conúcleos, e a categoria dos grupos abelianos livres finitamente gerados é aditiva, mas não possui núcleos. Sem núcleos e conúcleos não se podem formar sequências exatas, de modo que os axiomas abelianos não podem ser relaxados para a aditividade apenas.

### Erro comum

Um erro comum é supor que um funtor que preserva somas diretas é automaticamente exato. O funtor $X\mapsto X\oplus X$ em espaços vetoriais é exato, mas o funtor $X\mapsto X\otimes A$ é exato à direita e preserva somas diretas, embora em geral não preserve núcleos. Aditividade e preservação de biprodutos não implicam preservação de todos os limites nem exatidão.

## Conceitos relacionados

Esta aula se apoia em funtores, limites e adjunções. Ela conduz a sequências exatas, álgebra homológica, funtores derivados, Ext e Tor e o teorema de imersão de Freyd-Mitchell.
