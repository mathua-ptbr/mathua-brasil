# Mônadas

Uma mônada é um endofuntor equipado com unidade e multiplicação que satisfazem as leis de associatividade e de unidade. As mônadas surgem de adjunções, modelam estruturas algébricas como espaços vetoriais ou efeitos colaterais em programação e organizam categorias de álgebras. Esta aula define mônadas, analisa as mônadas leitora e escritora em conjuntos finitos e conta os elementos de valores iterados de uma mônada.

## Definição e notação

Uma **mônada** sobre uma categoria $\mathcal{C}$ é uma tripla $(T,\eta,\mu)$ formada por um endofuntor $T:\mathcal{C}\to\mathcal{C}$, uma transformação natural $\eta:1_{\mathcal{C}}\Rightarrow T$ chamada de unidade e uma transformação natural $\mu:T^2\Rightarrow T$ chamada de multiplicação, satisfazendo $\mu\circ T\mu=\mu\circ\mu T$ e $\mu\circ\eta T=1_T=\mu\circ T\eta$.

## Mônadas e a mônada leitora

Para um conjunto fixo $A$, a **mônada leitora** leva um conjunto $X$ em $T(X)=X^A$, o conjunto das funções de $A$ em $X$. A unidade $\eta_X:X\to X^A$ leva $x$ na função constante $a\mapsto x$ e a multiplicação $\mu_X:(X^A)^A\to X^A$ leva $\Phi$ na função $a\mapsto\Phi(a)(a)$. Se $A$ tem $a$ elementos e $X$ tem $n$ elementos, então $T(X)$ tem $n^a$ elementos.

## Multiplicação da mônada e functor iterado

A multiplicação da mônada leitora atua sobre $T(T(X))=(X^A)^A$. Se $X$ tem $n$ elementos e $A$ tem $a$ elementos, então $T(X)$ tem $n^a$ elementos e $T(T(X))$ tem $(n^a)^a=n^{a^2}$ elementos. As leis da mônada dizem que calcular funções leitoras aninhadas na diagonal é associativo e que as funções constantes atuam como identidades para esse cálculo.

## Mônadas escritoras e monoides finitos

Para um monoide finito $M$ com $m$ elementos, a **mônada escritora** leva um conjunto $X$ em $T(X)=X\times M$, com a unidade $x\mapsto(x,1_M)$ e a multiplicação $(x,a,b)\mapsto(x,ab)$ usando a multiplicação do monoide. Se $X$ tem $n$ elementos, então $T(X)$ tem $nm$ elementos e $T(T(X))=T(X\times M)$ tem $n\cdot m^2$ elementos.

## Teorema e esboço de prova

**Proposição.** Toda adjunção $F\dashv G$ produz uma mônada $T=G\circ F$ com unidade $\eta:1\Rightarrow GF$ e multiplicação $\mu=G\varepsilon F:GFGF\Rightarrow GF$. As construções leitora e escritora satisfazem os axiomas de mônada diretamente.

- Prova. Para uma adjunção $F\dashv G$ com unidade $\eta$ e counidade $\varepsilon$, tome $T=G\circ F$ e $\mu=G\varepsilon F$. A identidade triangular $\varepsilon F\circ F\eta=1_F$ e sua dual implicam as leis de unidade da mônada $\mu\circ T\eta=1_T$ e $\mu\circ\eta T=1_T$ após aplicar $G$ e usar a naturalidade. A lei de associatividade $\mu\circ T\mu=\mu\circ\mu T$ segue da naturalidade de $\varepsilon$ e das equações da adjunção. Para a mônada leitora, a associatividade do cálculo na diagonal é imediata porque os dois aninhamentos de uma função de funções resultam no mesmo valor e as funções constantes satisfazem ambas as equações de unidade. Para a mônada escritora, as leis da mônada são exatamente as leis de identidade e de associatividade do monoide $M$.

## Exemplo resolvido

Tome $A$ com 2 elementos e $X$ com 3 elementos. Então $T(X)=X^A$ tem $3^2=9$ elementos e $T(T(X))$ tem $9^2=81=3^4$ elementos. Para a mônada escritora com um monoide $M$ de 5 elementos e um conjunto $X$ de 3 elementos, $T(X)$ tem 15 elementos e $T(T(X))$ tem $3\cdot25=75$ elementos.

## Contraexemplo e erro comum

Nem todo endofuntor é uma mônada. Por exemplo, o functor covariante das partes $\mathcal{P}$ sobre conjuntos é uma mônada com unidade dada pelo singleton e multiplicação dada pela união, mas o functor $X\mapsto X\times2$ não é uma mônada sobre conjuntos com a estrutura de produto óbvia porque não existe uma unidade natural $X\to X\times2$. Ter apenas um functor não fornece as transformações naturais necessárias que satisfazem as leis.

### Erro comum

Um erro comum é pensar que a multiplicação $\mu:T^2\Rightarrow T$ de uma mônada é o mesmo que uma multiplicação sobre conjuntos ou sobre um objeto monoide. Aqui $\mu$ é uma transformação natural que achata duas camadas do functor; para a mônada leitora, ela calcula uma função de funções na diagonal e, para a mônada escritora, ela multiplica os rótulos do monoide. Confundir $\mu$ com a própria multiplicação do monoide perde a distinção de naturalidade e de tamanho.

## Conceitos relacionados

Esta aula se apoia em funtores adjuntos e categorias de funtores. Ela conduz às categorias de Kleisli, às categorias de Eilenberg-Moore, às álgebras de mônadas e à teoria dos efeitos algébricos.
