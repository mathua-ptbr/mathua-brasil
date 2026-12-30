# Pushouts

Um pushout é o colimite de um span $Y\leftarrow Z\to X$; em conjuntos, ele cola dois conjuntos ao longo de um subconjunto comum ou ao longo das imagens de um conjunto compartilhado. Pushouts são duais dos pullbacks e estão na base de construções de amalgamação, colagem e quociente. Esta aula define pushouts, conta-os em conjuntos e em categorias finas e calcula pushouts envolvendo uma sobrejeção e uma injeção.

## Definição e notação

Em uma categoria $\mathcal{C}$, um **pushout** dos morfismos $f:Z\to X$ e $g:Z\to Y$ é um objeto $P$ com morfismos $i_X:X\to P$ e $i_Y:Y\to P$ satisfazendo $i_X\circ f=i_Y\circ g$, universal entre tais cocones: para todo $Q$ com mapas $j_X:X\to Q$ e $j_Y:Y\to Q$ satisfazendo $j_X\circ f=j_Y\circ g$, existe um único $v:P\to Q$ com $v\circ i_X=j_X$ e $v\circ i_Y=j_Y$.

## Pushouts como colagens

Em $\mathbf{Set}$, o pushout de um span é obtido a partir da união disjunta $X\sqcup Y$ identificando $f(z)$ com $g(z)$ para todo $z\in Z$ e tomando em seguida o quociente pela relação de equivalência gerada. Se $f$ e $g$ são inclusões de um conjunto de $a$ elementos e de um conjunto de $b$ elementos cujas imagens se sobrepõem em $c$ elementos, o pushout é a união com a sobreposição identificada, de cardinalidade $a+b-c$.

## Pushouts em categorias finas

Em uma categoria fina, o pushout de duas flechas que partem de $Z$ é o seu join quando ele existe, o menor objeto que recebe morfismos de ambos. Em uma cadeia com $n$ objetos, o join é o máximo e o número de pares ordenados de objetos cujo máximo é igual ao $c$-ésimo objeto é $c^2-(c-1)^2=2c-1$. Em um produto de cadeias de $a$ e $b$ elementos, o join é coordenada a coordenada e a contagem para o elemento máximo é $(2a-1)(2b-1)$.

## Pushouts de sobrejeções e injeções

Seja $f:Z\to X$ uma sobrejeção com $|Z|=z$ e $|X|=x$ e seja $g:Z\to Y$ uma injeção com $|Y|=y$. No pushout, todos os $z$ elementos de $g(Z)$ são identificados com suas imagens em $X$ e elementos distintos de $Z$ que têm a mesma imagem sob $f$ fazem com que suas imagens em $Y$ também sejam identificadas. Os elementos sobreviventes são os $x$ elementos de $X$ e os $y-z$ elementos de $Y$ fora de $g(Z)$, dando $x+y-z$ elementos.

## Teorema e esboço de prova

**Teorema.** Pushouts são únicos a menos de isomorfismo único e, quando produtos e coprodutos existem, um pushout pode ser construído como o coigualador dos dois compostos $Z\to X\to X\sqcup Y$ e $Z\to Y\to X\sqcup Y$.

- Prova. Sejam $i_X:X\to X\sqcup Y$ e $i_Y:Y\to X\sqcup Y$ as inclusões do coproduto. Forme os dois mapas $a=i_X\circ f$ e $b=i_Y\circ g$ de $Z$ para $X\sqcup Y$ e seja $q:X\sqcup Y\to Q$ o seu coigualador. Então $q\circ i_X\circ f=q\circ i_Y\circ g$, logo $q\circ i_X$ e $q\circ i_Y$ formam um cocone. Qualquer cocone $j_X,j_Y$ satisfazendo $j_X\circ f=j_Y\circ g$ determina, pela propriedade do coproduto, um único mapa $h:X\sqcup Y\to Q$ com $h\circ i_X=j_X$ e $h\circ i_Y=j_Y$; a condição de compatibilidade diz que $h\circ a=h\circ b$, então, pela universalidade do coigualador, $h$ se fatora de modo único por $Q$. Portanto $Q$ é um pushout. A unicidade decorre da unicidade dos colimites.

## Exemplo resolvido

Em $\mathbf{Set}$, sejam dois conjuntos de 5 elementos que se sobrepõem em 2 elementos. O pushout deles tem $5+5-2=8$ elementos. Em uma cadeia com 7 objetos, o número de pares ordenados cujo pushout é o 4º objeto é $2\cdot4-1=7$. Para uma sobrejeção $Z\to X$ com $|Z|=5$ e $|X|=2$ e uma injeção $Z\to Y$ com $|Y|=8$, o pushout tem $2+8-5=5$ elementos.

## Contraexemplo e erro comum

O pushout de dois monomorfismos em conjuntos não é simplesmente a sua união como conjuntos se os mapas não forem inclusões em um conjunto ambiente comum. É preciso primeiro tomar a união disjunta e depois identificar os pontos de acordo com o span. Ignorar a marcação pode colapsar pontos que deveriam permanecer distintos.

### Erro comum

Um erro comum é calcular o pushout de um span tomando a interseção das imagens, que é a intuição dual do pullback. Para o span com $Z=\{*\}$, $X=\{0\}$, $Y=\{1\}$, $f(*)=0$, $g(*)=1$, o pushout de conjuntos é um único ponto, não a interseção vazia. Pushouts identificam as duas imagens de cada elemento de $Z$.

## Conceitos relacionados

Esta aula se apoia em pullbacks e coprodutos. Ela leva a produtos livres amalgamados, espaços de adjunção, colagem de esquemas ao longo de subconjuntos abertos e cocompletude de categorias de pré-feixes.
