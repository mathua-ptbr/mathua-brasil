# Produtos categóricos

Um produto de uma família de objetos é o objeto universal equipado com projeções para cada fator, de modo que todo cone se fatora de maneira única através dele. Em conjuntos, é o produto cartesiano; em categorias finas, é o ínfimo; e em categorias de estruturas algébricas, costuma ser o produto subjacente com operações componente a componente. Esta lição define produtos, conta-os em conjuntos e em categorias finas e demonstra sua propriedade universal.

## Definição e notação

Seja $\{A_i\}_{i\in I}$ uma família de objetos em uma categoria $\mathcal{C}$. Um **produto** é um objeto $P$ junto com morfismos $\pi_i:P\to A_i$ tais que, para todo objeto $X$ e toda família de morfismos $g_i:X\to A_i$, existe um único morfismo $g:X\to P$ com $\pi_i\circ g=g_i$ para todo $i$. Os mapas $\pi_i$ são as **projeções**.

## Propriedade universal e produtos finitos

Na categoria dos conjuntos, o produto de $n$ conjuntos, cada um de cardinalidade $k$, é o produto cartesiano das $n$-uplas, tendo $k^n$ elementos. As projeções recuperam cada coordenada. A propriedade universal afirma que uma família de mapas de um conjunto $X$ nos fatores é a mesma coisa que um único mapa de $X$ no produto.

## Morfismos em um produto

Pela propriedade universal, um morfismo de um conjunto $X$ de cardinalidade $a$ em um produto de $n$ conjuntos, cada um de cardinalidade $k$, corresponde a uma $n$-upla de morfismos $X\to A_i$. Há $k^a$ mapas de $X$ para cada fator, logo o número de mapas no produto é $(k^a)^n=k^{an}$. Equivalentemente, o produto tem $k^n$ elementos e um mapa de $X$ escolhe um elemento para cada um dos $a$ pontos, dando também $(k^n)^a=k^{an}$.

## Produtos em categorias finas

Em uma categoria fina, existe no máximo um morfismo entre dois objetos quaisquer, de modo que o produto de dois objetos é simplesmente seu ínfimo (ou encontro). Em uma cadeia com $n$ objetos, o ínfimo é o mínimo, e o número de pares ordenados $(x,y)$ cujo mínimo é o $c$-ésimo objeto é $(n-c+1)^2-(n-c)^2=2(n-c)+1$. No produto de cadeias de $a$ e $b$ elementos, os ínfimos são coordenada a coordenada, então a contagem para o elemento mínimo é $(2a-1)(2b-1)$.

## Teorema e esboço de prova

**Teorema.** Produtos são únicos a menos de isomorfismo único, e um morfismo em um produto é determinado por suas projeções.

- Prova. Suponha que $(P,\pi_i)$ e $(P',\pi'_i)$ sejam ambos produtos. Aplicando a propriedade universal de $P$ ao cone $(P',\pi'_i)$, obtém-se um único $u:P'\to P$ com $\pi_i\circ u=\pi'_i$. Aplicando a propriedade de $P'$ a $(P,\pi_i)$, obtém-se um único $v:P\to P'$ com $\pi'_i\circ v=\pi_i$. Então $\pi_i\circ(u\circ v)=\pi'_i\circ v=\pi_i$, e a unicidade da fatoração de $(P,\pi_i)$ através de $P$ dá $u\circ v=1_P$. Simetricamente, $v\circ u=1_{P'}$, logo $u$ é um isomorfismo. Se $f,g:X\to P$ satisfazem $\pi_i\circ f=\pi_i\circ g$ para todo $i$, então $f$ e $g$ são duas fatorações do mesmo cone, logo $f=g$.

## Exemplo resolvido

Em $\mathbf{Set}$, um produto de 3 conjuntos, cada um de tamanho 4, tem $4^3=64$ elementos. O número de funções de um conjunto de 2 elementos nesse produto é $(4^3)^2=4^6=4096$. Em uma categoria fina, a partir do produto de uma cadeia de 3 elementos e uma cadeia de 4 elementos, o número de pares ordenados de objetos cujo produto categórico é o elemento mínimo é $(2\cdot3-1)(2\cdot4-1)=5\cdot7=35$.

## Contraexemplo e erro comum

O produto na categoria dos grupos é o produto direto com multiplicação componente a componente, não o produto livre. O produto livre tem a propriedade universal de um coproduto, não de um produto. Confundir os dois é uma fonte comum de erro, pois ambas as construções subjacentes se parecem com uplas ou palavras nos conjuntos subjacentes.

### Erro comum

Um erro comum é contar um produto de $n$ conjuntos de tamanho $k$ como $nk$ elementos, que é a cardinalidade do coproduto. Um produto é a escolha de um elemento de cada fator para um único elemento, dando $k^n$; um coproduto é a escolha de uma parcela e de um elemento nela, dando $nk$. Sempre relacione a fórmula à propriedade universal das projeções.

## Conceitos relacionados

Esta lição se apoia em propriedades universais e em objetos inicial e terminal. Ela conduz a coprodutos, pullbacks, limites de diagramas e preservação de limites por funtores.
