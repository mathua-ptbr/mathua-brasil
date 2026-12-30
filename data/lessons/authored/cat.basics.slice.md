# Categorias fatia e cofatia

Uma categoria fatia reúne todos os morfismos que chegam a um objeto fixo, enquanto uma categoria cofatia reúne todos os morfismos que partem dele. Ambas as construções são categorias comuns cujos morfismos são triângulos comutativos. Elas codificam elementos generalizados, objetos pontuados e sobrecategorias, e suas contagens finitas são fáceis de calcular em categorias finas e em categorias com hom-conjuntos uniformes.

## Definição e notação

Seja $\mathcal{C}$ uma categoria e $c$ um objeto. A **categoria fatia** $\mathcal{C}/c$ tem como objetos os morfismos $f:x\to c$ de $\mathcal{C}$. Um morfismo em $\mathcal{C}/c$ de $f:x\to c$ para $g:y\to c$ é um morfismo $h:x\to y$ em $\mathcal{C}$ com $g\circ h=f$. A **categoria cofatia** $c/\mathcal{C}$ tem como objetos os morfismos $c\to x$; um morfismo de $c\to x$ para $c\to y$ é um morfismo $h:x\to y$ com $h\circ f=g$.

## Objetos de uma categoria fatia

Os objetos de $\mathcal{C}/c$ são os morfismos com contradomínio $c$. Se uma categoria finita tem $n$ objetos, $k$ endomorfismos em cada objeto e $m$ morfismos de cada outro objeto para um objeto fixo $c$, então os objetos de $\mathcal{C}/c$ são os $k$ endomorfismos de $c$ juntamente com os $(n-1)m$ morfismos dos outros objetos para $c$. O total é $k+(n-1)m$. Em uma categoria fina de uma cadeia com $n$ elementos, a fatia sobre o $j$-ésimo objeto tem exatamente $j$ objetos, correspondentes aos elementos da cadeia em $j$ ou abaixo de $j$.

## Categorias cofatia e setas invertidas

A categoria cofatia $c/\mathcal{C}$ é o oposto da categoria fatia na categoria oposta: $c/\mathcal{C}=(\mathcal{C}^{\mathrm{op}}/c)^{\mathrm{op}}$. Seus objetos são os morfismos que partem de $c$. Na categoria fina de uma cadeia com $n$ elementos, a cofatia sob o $i$-ésimo objeto é a categoria fina do intervalo superior de $i$ até $n$, que tem $n-i+1$ objetos.

## Morfismos de fatia em uma categoria finita

Em uma categoria fatia, os morfismos são triângulos comutativos sobre $c$. Se a categoria ambiente é fina, uma fatia $\mathcal{C}/c$ é ela própria fina: seus objetos são os morfismos $x\to c$ e há no máximo um morfismo entre dois desses objetos. Sobre o $j$-ésimo objeto de uma cadeia com $n$ elementos, a fatia é uma cadeia com $j$ objetos, logo tem $j(j+1)/2$ morfismos no total. De modo análogo, a cofatia sob o $i$-ésimo objeto é uma cadeia com $n-i+1$ objetos e $(n-i+1)(n-i+2)/2$ morfismos.

## Teorema e esboço de prova

**Proposição.** A categoria fatia $\mathcal{C}/c$ é uma categoria e sua identidade no objeto $f:x\to c$ é a identidade $1_x$ de $x$ em $\mathcal{C}$.

- Prova. Para $f:x\to c$, a condição do triângulo comutativo para $1_x$ é $f\circ 1_x=f$, que vale pela lei da identidade em $\mathcal{C}$. Se $h:f\to g$ e $k:g\to l$ são morfismos de fatia com representantes $h:x\to y$ e $k:y\to z$, então $g\circ h=f$ e $l\circ k=g$. A associatividade dá $l\circ(k\circ h)=(l\circ k)\circ h=g\circ h=f$, logo $k\circ h$ é um morfismo de fatia de $f$ para $l$. As leis de associatividade e de identidade são herdadas de $\mathcal{C}$.

## Exemplo resolvido

Na categoria em cadeia com $n=6$ objetos, a fatia sobre o 4º objeto é uma cadeia com 4 objetos e tem $4\cdot5/2=10$ morfismos. A cofatia sob o 2º objeto tem $6-2+1=5$ objetos e tem $5\cdot6/2=15$ morfismos. Para uma categoria finita geral com 5 objetos, 3 endomorfismos em cada objeto e 2 morfismos de cada outro objeto para um $c$ fixo, a fatia sobre $c$ tem $3+4\cdot2=11$ objetos.

## Contraexemplo e erro comum

A categoria fatia não é a subcategoria plena de $\mathcal{C}$ sobre os objetos que mapeiam para $c$. Por exemplo, na categoria dos conjuntos, a fatia $\mathbf{Set}/\{1,2\}$ tem como objetos todas as funções para um conjunto de dois elementos; duas funções diferentes com o mesmo domínio são objetos distintos, ainda que tenham o mesmo objeto de domínio. Existem funtores esquecidos, mas a fatia lembra o morfismo estrutural, não apenas o objeto ambiente.

### Erro comum

Os estudantes às vezes esquecem a condição de comutatividade e definem os morfismos de fatia como morfismos arbitrários entre os domínios dos morfismos estruturais. Se $f:x\to c$ e $g:y\to c$, um $h:x\to y$ arbitrário não é um morfismo em $\mathcal{C}/c$ a menos que $g\circ h=f$. Omitir essa condição do triângulo quebra a composição e a identidade.

## Conceitos relacionados

Esta aula se apoia em categorias e composição. Ela conduz à categoria dos elementos, aos pré-feixes, aos elementos universais e às categorias vírgula usadas para definir adjunções.
