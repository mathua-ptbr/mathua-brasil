# Propriedades universais

Uma propriedade universal caracteriza um objeto por meio de uma bijeção de hom-conjuntos ou por uma fatoração única através de um morfismo universal. Produtos, coprodutos, igualadores e objetos terminais são todos exemplos. Esta lição enuncia a propriedade universal de produtos e coprodutos em conjuntos, conta seus elementos e explica como aplicações em um produto correspondem a tuplas de aplicações.

## Definição e notação

Dado um diagrama $D$, um **cone** com ápice $x$ é uma família de morfismos $f_i:x\to D_i$ compatível com cada flecha do diagrama. Um **limite** é um cone terminal: para todo cone $(g_i)$ com ápice $y$ existe um único morfismo $u:y\to x$ com $f_i\circ u=g_i$ para todo $i$. Um **colimite** é o cocone inicial dual. Em particular, um **produto** é o limite de um diagrama discreto e um **coproduto** é o seu colimite.

## Propriedade universal dos produtos

Em $\mathbf{Set}$ o produto de uma família de conjuntos $A_1,\dots,A_n$ é o seu produto cartesiano, com projeções para cada fator. Ele satisfaz a propriedade universal de que, para todo conjunto $X$ e aplicações $g_i:X\to A_i$, existe uma única aplicação $X\to\prod_i A_i$ cuja $i$-ésima componente é $g_i$. Se cada $A_i$ tem $k$ elementos, o produto tem $k^n$ elementos, pois um elemento é uma $n$-upla escolhendo um elemento de cada fator de forma independente.

## Propriedade universal dos coprodutos

Em $\mathbf{Set}$ o coproduto de conjuntos $A_1,\dots,A_n$ é a sua união disjunta, com inclusões canônicas. Para todo conjunto $Y$ e aplicações $h_i:A_i\to Y$, existe uma única aplicação $\coprod_i A_i\to Y$ que se restringe a $h_i$ em cada parcela. Se cada $A_i$ tem $k$ elementos, o coproduto tem $nk$ elementos. Esta é a propriedade universal dual à do produto.

## Cones e aplicações em produtos

Formar uma aplicação de um conjunto $X$ em um produto de $n$ conjuntos, cada um de tamanho $k$, é equivalente a fornecer $n$ aplicações de $X$ em um conjunto de $k$ elementos. Se $|X|=a$, o produto tem $k^n$ elementos e uma aplicação de $X$ nele escolhe um desses elementos em cada um dos $a$ pontos, logo há $(k^n)^a=k^{na}$ aplicações. A propriedade universal é o que transforma a construção de uma aplicação em uma tupla de aplicações coordenadas.

## Teorema e esboço de prova

**Teorema.** Em qualquer categoria, os produtos são únicos a menos de um isomorfismo único e um morfismo em um produto é determinado por suas componentes.

- Prova. Suponha que $(P,p_i)$ e $(Q,q_i)$ sejam ambos produtos do mesmo diagrama. Pela propriedade universal de $P$ aplicada ao cone $(Q,q_i)$, existe um único $u:Q\to P$ com $p_i\circ u=q_i$. Pela propriedade universal de $Q$ aplicada a $(P,p_i)$, existe um único $v:P\to Q$ com $q_i\circ v=p_i$. Então $p_i\circ(u\circ v)=q_i\circ v=p_i$, logo $u\circ v$ e $1_P$ são ambas fatorações do cone $(P,p_i)$ através de $P$; a unicidade dá $u\circ v=1_P$. De modo análogo, $v\circ u=1_Q$, logo $u$ e $v$ são isomorfismos inversos. Para a segunda afirmação, duas aplicações $f,g:X\to P$ com $p_i\circ f=p_i\circ g$ para todo $i$ são ambas fatorações do mesmo cone, portanto $f=g$.

## Exemplo resolvido

Em $\mathbf{Set}$ o produto de 3 conjuntos, cada um de tamanho 4, tem $4^3=64$ elementos. Um produto de 3 conjuntos, cada um de tamanho 4, tem $3\cdot4=12$ elementos como coproduto. O número de aplicações de um conjunto de 2 elementos no produto é $64^2=4^6=4096$, enquanto o número de aplicações do coproduto em um conjunto de 5 elementos é $5^{12}$.

## Contraexemplo e erro comum

Na categoria dos espaços vetoriais sobre um corpo, o produto e o coproduto de dois espaços de dimensão finita acabam sendo isomorfos como espaços vetoriais, sendo ambos a soma direta. Na categoria dos grupos, o coproduto é o produto livre, que é muito maior que o produto direto. Isso mostra que a propriedade universal deve ser verificada na categoria específica, em vez de ser presumida a partir dos conjuntos subjacentes.

### Erro comum

Um erro comum é confundir um produto com um coproduto ao trabalhar com conjuntos, contando $nk$ em vez de $k^n$. Em um produto, uma tupla seleciona um elemento em cada fator, dando $k^n$; em um coproduto, um elemento é colocado em uma parcela, dando $nk$. Lembrar qual propriedade universal envolve projeções e qual envolve inclusões evita a troca.

## Conceitos relacionados

Esta lição se baseia em isomorfismos e morfismos cindidos. Ela conduz a produtos categóricos, coprodutos, limites, colimites e às propriedades universais que definem funtores adjuntos.
