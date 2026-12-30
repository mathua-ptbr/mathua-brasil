# Coequalizadores

Um coequalizador é o dual de um equalizador: é o objeto universal obtido ao impor as equações $f=g$ sobre um par paralelo. Em conjuntos, é um quociente pela menor relação de equivalência que identifica $f(x)$ com $g(x)$ para todo $x$. Esta aula define coequalizadores, conta classes de quociente em exemplos finitos e mostra que os morfismos coequalizadores são epimorfismos.

## Definição e notação

Sejam $f,g:X\to Y$ morfismos paralelos em uma categoria $\mathcal{C}$. Um **coequalizador** de $f$ e $g$ é um objeto $Q$ junto com um morfismo $q:Y\to Q$ tal que $q\circ f=q\circ g$ e, para todo morfismo $k:Y\to Z$ com $k\circ f=k\circ g$, existe um único morfismo $v:Q\to Z$ com $v\circ q=k$.

## Coequalizadores como construções de quociente

Na categoria dos conjuntos, o coequalizador de $f,g:X\to Y$ é o quociente $Y/{\sim}$, em que $\sim$ é a menor relação de equivalência que contém todos os pares $(f(x),g(x))$ para $x\in X$. Por exemplo, seja $X$ um conjunto unitário e sejam $f(*)=0$ e $g(*)=d$ em $\mathbb{Z}/n\mathbb{Z}$. A relação de equivalência gerada identifica elementos que diferem por múltiplos de $d$, de modo que o quociente tem $\gcd(d,n)$ classes, as classes laterais do subgrupo gerado por $d$.

## Coequalizadores são epimorfismos

O morfismo coequalizador $q:Y\to Q$ é sempre um epimorfismo. Se $u\circ q=v\circ q$, então $u$ e $v$ são ambos morfismos que saem do coequalizador estendendo o mesmo cone, logo a unicidade dá $u=v$. Na categoria dos conjuntos, as aplicações coequalizadoras são sobrejetoras e o número de epimorfismos de um conjunto de $n$ elementos sobre um conjunto de $k$ elementos é contado por inclusão-exclusão.

## Componentes de grafos e coequalizadores

Sejam $f,g:\{0,\dots,k-1\}\to\{0,\dots,n-1\}$ dadas por $f(i)=i$ e $g(i)=i+1$ com $k<n$. O coequalizador identifica $i$ com $i+1$ para $i=0,\dots,k-1$, formando uma cadeia $0\sim1\sim\dots\sim k$ em uma única classe. Os $n-k-1$ elementos restantes permanecem isolados, de modo que o quociente tem $1+(n-k-1)=n-k$ classes. Em geral, o número de classes do coequalizador é o número de componentes conexas do grafo cujas arestas são os pares identificados.

## Teorema e esboço de prova

**Teorema.** Os coequalizadores são únicos a menos de isomorfismo único e um morfismo coequalizador é um epimorfismo.

- Prova. Sejam $(Q,q)$ e $(Q',q')$ coequalizadores de $f,g$. Como $q'\circ f=q'\circ g$, a propriedade universal de $Q$ dá um único $u:Q\to Q'$ com $u\circ q=q'$. De modo análogo, existe um único $v:Q'\to Q$ com $v\circ q'=q$. Então $(v\circ u)\circ q=v\circ q'=q=1_Q\circ q$ e $(u\circ v)\circ q'=u\circ q=q'=1_{Q'}\circ q'$. A unicidade das fatorações dá $v\circ u=1_Q$ e $u\circ v=1_{Q'}$. Para a afirmação sobre epimorfismo, se $a\circ q=b\circ q$ para $a,b:Q\to Z$, então tanto $a$ quanto $b$ estendem o cone $(a\circ q)$ a partir de $Y$, logo a unicidade na propriedade universal dá $a=b$.

## Exemplo resolvido

Em conjuntos, tome $n=6$ e a relação gerada por $0\sim2$. O subgrupo gerado por 2 em $\mathbb{Z}/6\mathbb{Z}$ tem índice $\gcd(2,6)=2$, de modo que o coequalizador tem 2 classes, os resíduos pares e ímpares. Para a relação de caminho com $n=8$ e $k=3$, identificamos $0\sim1\sim2\sim3$ em uma única classe e deixamos 4,5,6,7 isolados, obtendo $8-3=5$ classes.

## Contraexemplo e erro comum

Na categoria dos grupos, o coequalizador de dois homomorfismos é o quociente pelo fecho normal do subgrupo gerado por $\{f(x)g(x)^{-1}\}$, e não meramente a relação de quociente conjuntista. Esquecer de tomar o fecho normal produz um objeto que não é um grupo ou que não satisfaz a propriedade universal. Assim, a contagem de componentes no nível dos conjuntos deve ser adaptada à estrutura algébrica.

### Erro comum

Um erro comum é pensar que o coequalizador identifica apenas os pares $(f(x),g(x))$ e nada mais. A relação de equivalência necessária é a menor relação de equivalência que contém esses pares, de modo que ela se fecha sob transitividade e simetria. Por exemplo, identificar 0 com 2 e 2 com 4 também identifica 0 com 4.

## Conceitos relacionados

Esta aula se apoia em equalizadores e categorias opostas. Ela conduz a quocientes por relações de equivalência, conúcleos em categorias abelianas, pushouts e colimites em geral.
