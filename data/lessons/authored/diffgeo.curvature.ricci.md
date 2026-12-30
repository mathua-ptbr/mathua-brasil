# Curvatura de Ricci

A curvatura de Ricci é o traço do endomorfismo de curvatura e é uma forma bilinear simétrica. Ela calcula a média das curvaturas seccionais sobre planos que contêm um vetor e aparece em comparações de volume e diâmetro.

## Definição

Em uma variedade riemanniana $(M,g)$ com tensor de curvatura $R$, a curvatura de Ricci é o tensor simétrico $(0,2)$
$$\operatorname{Ric}(X,Y)=\operatorname{tr}(Z\mapsto R(Z,X)Y).$$
Em um referencial ortonormal $e_1,\dots,e_n$ em $p$,
$$\operatorname{Ric}(e_i,e_j)=\sum_{k=1}^n\langle R(e_k,e_i)e_j,e_k\rangle.$$
Em coordenadas locais $R_{ij}=\sum_k R^k{}_{ikj}$ com a convenção de curvatura fixada na aula sobre tensores. Uma variedade é de Einstein se $\operatorname{Ric}=\lambda g$ para uma constante $\lambda$.

## Teorema e demonstração

**Teorema.** A curvatura de Ricci é um tensor simétrico $(0,2)$. Para um vetor unitário $v$,
$$\operatorname{Ric}(v,v)=\sum_{k=1}^{n-1}K(v,e_k)$$
onde $v,e_1,\dots,e_{n-1}$ é um referencial ortonormal. Em curvatura seccional constante $K$ em uma variedade de dimensão $n$,
$$\operatorname{Ric}=(n-1)K\,g.$$
Em dimensão dois, $\operatorname{Ric}=K g$. A segunda identidade de Bianchi contraída fornece $\operatorname{div}\operatorname{Ric}=\frac12 dS$.

**Esboço da demonstração.** A definição por traço é independente de coordenadas e linear em $X,Y$. A antissimetria de $R$ em seus dois primeiros argumentos e a identidade de Bianchi algébrica implicam $\operatorname{Ric}(X,Y)=\operatorname{Ric}(Y,X)$. Escolhendo uma base ortonormal com $v=e_1$, cada termo do traço é a curvatura seccional do plano $\operatorname{span}\{v,e_k\}$; somando sobre $k=2,\dots,n$ obtém-se a soma exibida. Para curvatura constante, substitua $R(X,Y)Z=K(\langle Y,Z\rangle X-\langle X,Z\rangle Y)$ no traço: apenas o índice que corresponde à contração sobrevive e fornece $(n-1)K$. Em dimensão dois há um único 2-plano, logo $\operatorname{Ric}=K g$. Contraindo a identidade de Bianchi diferencial e usando a simetria de pares, obtém-se a identidade do divergente.

## Exemplo resolvido

Em uma esfera redonda $S^4$ de raio 1, a curvatura seccional é $K=1$. Para um vetor tangente unitário $v$ e uma completação ortonormal $v,e_2,e_3,e_4$,
$$\operatorname{Ric}(v,v)=K(v,e_2)+K(v,e_3)+K(v,e_4)=3\cdot1=3.$$
De fato, $(n-1)K=(4-1)\cdot1=3$. Em uma esfera redonda de raio $R=2$ em dimensão 3, o valor de Ricci é $(3-1)/R^2=2/4=1/2$ em todo vetor unitário.

## Contraexemplo

A variedade produto $S^2\times\mathbb R$ tem curvatura de Ricci positiva nas direções da esfera e curvatura de Ricci nula na direção de $\mathbb R$. Assim, ela não é de Einstein, e conhecer apenas a curvatura escalar não determina $\operatorname{Ric}(v,v)$ para uma direção particular. Em dimensão $n\ge3$ existem métricas com curvatura de Ricci nula, mas curvatura seccional não nula, construídas a partir da curvatura de Weyl em dimensões superiores.

## Erros comuns

A curvatura de Ricci em um vetor unitário não é uma única curvatura seccional; é uma soma de $n-1$ curvaturas seccionais. Além disso, uma variedade de curvatura escalar positiva pode ter Ricci negativo ou curvatura seccional negativa em algumas direções, de modo que a positividade escalar não implica positividade de Ricci.

## Conceitos relacionados

Baseia-se no tensor de curvatura e na curvatura seccional. Conduz à curvatura escalar, às identidades de Bianchi, aos teoremas de comparação e à geometria de Einstein.
