# Desigualdades de comprimento de palavra-código de Kraft e McMillan

A desigualdade de Kraft caracteriza quais comprimentos de palavra-código podem pertencer a um código de prefixo, e o teorema de McMillan estende a mesma desigualdade a todo código unicamente decodificável. Combinada com a desigualdade de Gibbs, ela fornece o limite inferior da entropia sobre o comprimento esperado da palavra-código.

## Desigualdade de Kraft para códigos de prefixo

Para um código livre de prefixo sobre um alfabeto $D$-ário com comprimentos de palavra-código $l_1,\dots,l_M$, a soma de Kraft satisfaz
$$K=\sum_{i=1}^M D^{-l_i}\le 1.$$
Reciprocamente, dados inteiros positivos $l_i$ com $K\le 1$, pode-se construir um código de prefixo $D$-ário com esses comprimentos ordenando os comprimentos e atribuindo a cada palavra-código a próxima folha disponível de uma árvore $D$-ária. A condição é, portanto, necessária e suficiente para a existência de um código de prefixo com os comprimentos prescritos. Códigos de prefixo completos são aqueles com $K=1$.

## Extensão de McMillan para códigos unicamente decodificáveis

A desigualdade de McMillan afirma que todo código $D$-ário unicamente decodificável também satisfaz $\sum_i D^{-l_i}\le 1$. Uma demonstração eleva a soma à $N$-ésima potência e observa que ela conta concatenações ponderadas de $N$ palavras-código pelo comprimento total. A decodificação única limita o número de concatenações distintas de comprimento total $m$ por $D^m$, e comparar o crescimento do maior comprimento para $N\to\infty$ força $K\le 1$. Assim, a condição de Kraft não depende da decodificação instantânea.

## Comprimento esperado e o limite inferior da entropia

Seja uma fonte com probabilidades $p_i$ e entropia $H_D(p)=-\sum_i p_i\log_D p_i$, e seja um código $D$-ário unicamente decodificável com comprimentos $l_i$. Defina a subprobabilidade $q_i=D^{-l_i}/K$, em que $K=\sum_i D^{-l_i}\le 1$. A desigualdade de Gibbs fornece
$$D(p\Vert q)=\sum_i p_i\log_D\frac{p_i}{q_i}\ge 0,$$
que se rearranja para $L=\sum_i p_i l_i\ge H_D(p)$, pois $\ln K\le 0$. A igualdade exige $l_i=-\log_D p_i$ e $K=1$, de modo que a igualdade exata requer probabilidades que sejam potências de $1/D$.

## Teorema

Um código de prefixo sobre um alfabeto $D$-ário com comprimentos de palavra-código $l_1,\dots,l_M$ existe se e somente se $\sum_i D^{-l_i}\le1$, e todo código $D$-ário unicamente decodificável satisfaz a mesma desigualdade (McMillan). Para códigos de prefixo, a fração de subárvore $D^{-l_i}$ de cada folha é disjunta dentro da raiz de massa um, de modo que a soma é no máximo um. Para a decodificação única, eleve $K=\sum_i D^{-l_i}$ à $N$-ésima potência, conte as concatenações de comprimento total $m$ limitadas por $D^m$ e faça $N\to\infty$ para forçar $K\le1$.

## Exemplo resolvido

Considere um código ternário com comprimentos de palavra-código 1, 2, 2. A soma de Kraft é
$$3^{-1}+3^{-2}+3^{-2}=\tfrac13+\tfrac19+\tfrac19=\tfrac59\le 1.$$
Multiplicando por $3^2=9$, obtém-se a soma inteira escalonada $3+1+1=5\le 9$, logo tal código de prefixo existe; um exemplo é $\{0,10,11\}$. Para a fonte binária com probabilidades $(1/2,1/4,1/4)$ e comprimentos de Huffman $(1,2,2)$, a soma de Kraft é $1/2+1/4+1/4=1$ e o comprimento esperado é $L=1\cdot 1/2+2\cdot 1/4+2\cdot 1/4=1,5$ bits. A entropia é $H=1,5$ bits, de modo que o limite inferior é atingido com igualdade porque toda probabilidade é uma potência de $1/2$.

## Contraexemplo

Os comprimentos binários $(1,1,3)$ dão soma de Kraft $1/2+1/2+1/8=9/8>1$, logo não existe código de prefixo com esses comprimentos. Tentar posicionar duas palavras-código de comprimento um já usa tanto 0 quanto 1, não deixando nenhuma cadeia de comprimento positivo livre para a terceira palavra-código. Isso refuta a ideia de que acrescentar palavras-código longas o suficiente pode compensar um excesso de palavras-código curtas.

### Erro comum

Um erro comum é acreditar que a igualdade de Kraft deve valer para todo código de prefixo, quando na verdade qualquer soma no máximo um é válida. Outro erro é aplicar o limite inferior do comprimento esperado a códigos não unicamente decodificáveis, que podem violar a desigualdade de McMillan e superar a entropia em algumas distribuições.

## Conceitos relacionados

Esta aula sucede os códigos livres de prefixo e prepara o teorema da codificação de fonte de Shannon, a otimalidade de Huffman e a codificação de Shannon-Fano-Elias.
