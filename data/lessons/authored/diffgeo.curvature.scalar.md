# Curvatura escalar

A curvatura escalar é o único escalar obtido contraindo a curvatura de Ricci. Ela mede a curvatura seccional média e entra na ação de Einstein-Hilbert.

## Definição

A curvatura escalar de uma variedade riemanniana $(M,g)$ é o traço métrico do tensor de Ricci:
$$S=\operatorname{tr}_g\operatorname{Ric}=\sum_{i,j=1}^n g^{ij}\operatorname{Ric}(\partial_i,\partial_j).$$
Em uma base ortonormal $e_1,\dots,e_n$,
$$S=\sum_{i=1}^n\operatorname{Ric}(e_i,e_i)=\sum_{i\ne j}K(e_i,e_j).$$
Para uma superfície, $S=2K$. Para curvatura seccional constante $K$ em dimensão $n$, $S=n(n-1)K$. Em um produto $M^m\times N^n$ com curvaturas constantes $K_M,K_N$, a curvatura escalar se soma: $S=m(m-1)K_M+n(n-1)K_N$.

## Teorema e demonstração

**Teorema.** A curvatura escalar é invariante por isometria. Ela é a contração total do tensor de curvatura e satisfaz $S=2K$ em dimensão dois e $S=n(n-1)K$ para curvatura seccional constante $K$ em dimensão $n$. A curvatura escalar se soma em produtos riemannianos. A curvatura escalar em um ponto é a soma dos autovalores de Ricci em uma base ortonormal e pode ser negativa.

**Esboço da demonstração.** Tomar o traço de $\operatorname{Ric}$ em uma base ortonormal fornece a soma das entradas diagonais de Ricci. Cada entrada diagonal é a soma de $n-1$ curvaturas seccionais em planos que contêm aquele vetor da base; somando sobre todos os vetores da base, cada par não ordenado é contado duas vezes, o que dá $S=\sum_{i\ne j}K(e_i,e_j)$. Para curvatura constante $K$, cada um dos $n(n-1)$ pares ordenados contribui com $K$. Em dimensão dois há um par ordenado e um plano não ordenado, logo $S=K+K=2K$. Em um produto, o espaço tangente se decompõe ortogonalmente nos dois fatores; as curvaturas seccionais mistas se anulam e o tensor de curvatura é a soma direta dos tensores dos fatores, de modo que os traços se somam.

## Exemplo resolvido

Em $S^4$ de raio 1, $K=1$ em todo 2-plano, logo
$$S=4\cdot3\cdot1=12.$$
Para um produto $S^2\times S^3$ com curvaturas constantes 3 no fator $S^2$ e 1 no fator $S^3$, a curvatura escalar é
$$S=2\cdot1\cdot3+3\cdot2\cdot1=6+6=12.$$
Em uma superfície com curvaturas principais 2 e 3, $K=6$ e $S=2K=12$.

## Contraexemplo

Considere o produto $S^2\times H^2$, em que $S^2$ tem curvatura 3 e o fator hiperbólico tem curvatura $-1$. Sua curvatura escalar é $2\cdot1\cdot3+2\cdot1\cdot(-1)=6-2=4>0$, mas os planos hiperbólicos têm curvatura seccional $-1$. Portanto, curvatura escalar positiva não implica curvatura seccional positiva.

## Erros comuns

A curvatura escalar não determina o tensor de curvatura completo; em dimensão pelo menos três, a parte de Weyl sem traço pode ser não nula mesmo quando a curvatura escalar se anula. Além disso, curvatura escalar positiva não força curvatura seccional ou de Ricci positiva em todas as direções.

## Conceitos relacionados

Baseia-se na curvatura de Ricci e na curvatura seccional. Conduz às identidades de Bianchi, aos teoremas de comparação e aos funcionais variacionais de curvatura.
