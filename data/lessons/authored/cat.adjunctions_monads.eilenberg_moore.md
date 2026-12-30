# Categoria de Eilenberg-Moore

A categoria de Eilenberg-Moore de uma mônada consiste nas álgebras para essa mônada e seus homomorfismos. As álgebras livres são imagens de conjuntos sob a mônada, e a adjunção livre-esquecimento entre álgebras e a categoria base induz a mônada. Esta aula define as álgebras de Eilenberg-Moore, conta os conjuntos subjacentes das álgebras livres para as mônadas das partes e do leitor e conta os homomorfismos de álgebra entre álgebras livres.

## Definição e notação

Para uma mônada $(T,\eta,\mu)$ sobre uma categoria $\mathcal{C}$, uma **T-álgebra** é um objeto $X$ junto com um morfismo $a:T(X)\to X$ satisfazendo $a\circ\eta_X=1_X$ e $a\circ\mu_X=a\circ T(a)$. Um morfismo de álgebras de $(X,a)$ para $(Y,b)$ é um morfismo $f:X\to Y$ em $\mathcal{C}$ com $f\circ a=b\circ T(f)$. A **categoria de Eilenberg-Moore** $\mathcal{C}^T$ tem as T-álgebras como objetos e os morfismos de álgebra como morfismos.

## Álgebras livres de Eilenberg-Moore

Para qualquer objeto $X$, o par $(T(X),\mu_X)$ é a T-álgebra livre sobre $X$. Para a mônada das partes covariante sobre conjuntos, a álgebra livre sobre um conjunto de $n$ elementos é $(\mathcal{P}(X),\cup)$, cujo conjunto subjacente é o conjunto das partes de $X$ e, portanto, tem $2^n$ elementos. A unidade $\eta_X$ envia $x$ ao singleton $\{x\}$ e a estrutura de álgebra é a união de famílias de subconjuntos.

## A cardinalidade da álgebra da mônada do leitor

Para a mônada do leitor $T(X)=X^A$ com $|A|=a$, a álgebra livre sobre um conjunto $X$ de $n$ elementos é o conjunto $X^A$ das funções de $A$ em $X$, com a avaliação como estrutura de álgebra. Ela tem $n^a$ elementos. As leis de álgebra expressam que a avaliação na diagonal é associativa e que as funções constantes são unidades para a operação de avaliação.

## Homomorfismos de álgebra entre álgebras livres

Pela adjunção livre-esquecimento entre $\mathcal{C}^T$ e $\mathcal{C}$, os homomorfismos de álgebra da álgebra livre $T(X)$ para a álgebra livre $T(Y)$ estão em bijeção com os morfismos arbitrários $X\to U(T(Y))=T(Y)$ em $\mathcal{C}$. Para a mônada das partes, com $|X|=a$ e $|Y|=b$, tal morfismo é uma função $X\to\mathcal{P}(Y)$. Como $|\mathcal{P}(Y)|=2^b$, há $(2^b)^a=2^{ab}$ homomorfismos de álgebra de $F(X)$ para $F(Y)$.

## Teorema e esboço de prova

**Proposição.** As T-álgebras livres $(T(X),\mu_X)$ satisfazem as leis de álgebra e a adjunção livre-esquecimento entre $\mathcal{C}^T$ e $\mathcal{C}$ induz a mônada $T$. Além disso, $\operatorname{Hom}_{\mathcal{C}^T}(T(X),T(Y))\cong\operatorname{Hom}_{\mathcal{C}}(X,T(Y))$.

- Prova. A lei da unidade para $(T(X),\mu_X)$ é $\mu_X\circ\eta_{T(X)}=1_{T(X)}$, que é uma das leis da unidade da mônada. A lei da associatividade é $\mu_X\circ\mu_{T(X)}=\mu_X\circ T(\mu_X)$, que é a lei da associatividade da mônada. Assim, $(T(X),\mu_X)$ é uma álgebra. O funtor esquecimento $U:\mathcal{C}^T\to\mathcal{C}$ envia $(X,a)$ em $X$, e um funtor livre $F$ envia $X$ em $(T(X),\mu_X)$; $F\dashv U$ é testemunhada pela bijeção que envia um homomorfismo de álgebra $h:(T(X),\mu_X)\to(Y,b)$ em $h\circ\eta_X:X\to Y$, com inversa $g\mapsto b\circ T(g)$. Compor $U\circ F$ dá $T$, então a mônada induzida é a original. A fórmula do conjunto de homomorfismos para álgebras livres é a mesma bijeção da adjunção.

## Exemplo resolvido

Para a mônada das partes sobre um conjunto de $n=4$ elementos, a álgebra livre tem $2^4=16$ elementos. Para a mônada do leitor com $|A|=2$ e um conjunto de $n=3$ elementos, a álgebra livre tem $3^2=9$ elementos. Entre as álgebras livres sobre um conjunto de 2 elementos e um conjunto de 3 elementos para a mônada das partes, há $2^{2\cdot3}=2^6=64$ homomorfismos de álgebra.

## Contraexemplo e erro comum

Nem toda estrutura de T-álgebra sobre um conjunto é livre. Para a mônada das partes, uma estrutura de T-álgebra finita sobre um conjunto $X$ é essencialmente uma estrutura de sup-reticulado, e muitas dessas estruturas existem sobre um conjunto subjacente fixo; apenas a álgebra livre $(\mathcal{P}(X),\cup)$ é livre sobre o conjunto gerador $X$. Ser uma álgebra é mais fraco do que ser livre, e o funtor esquecimento de álgebras para conjuntos não é uma equivalência.

### Erro comum

Um erro comum é pensar que todo objeto da categoria base subjaz a uma única T-álgebra. Para a mônada das partes, pode haver múltiplas estruturas distintas de semirreticulado de união sobre o mesmo conjunto, de modo que a categoria de Eilenberg-Moore não é simplesmente uma categoria com os mesmos objetos que a base. A estrutura de álgebra $a:T(X)\to X$ é um dado extra que deve satisfazer as leis.

## Conceitos relacionados

Esta aula se apoia em mônadas e adjunções. Ela conduz ao funtor de comparação de Kleisli para Eilenberg-Moore, às adjunções monádicas, às teorias algébricas e à álgebra universal.
