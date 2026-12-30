# Fibrados vetoriais

Um fibrado vetorial associa um espaço vetorial a cada ponto de uma variedade, com dados de transição que variam suavemente. Ele generaliza os fibrados tangente e cotangente e sustenta seções, referenciais e classes características.

## Definição

Seja $M$ uma variedade diferenciável. Um fibrado vetorial real diferenciável de posto $r$ é uma variedade diferenciável $E$ com uma sobrejeção diferenciável $\pi:E\to M$ tal que cada fibra $E_p=\pi^{-1}(p)$ é um espaço vetorial real de dimensão $r$ e todo $p\in M$ possui uma vizinhança $U$ com um difeomorfismo $\Phi_U:\pi^{-1}(U)\to U\times\mathbb R^r$ que é linear nas fibras e compatível com a projeção. Nas interseções $U_\alpha\cap U_\beta$, as funções de transição $g_{\alpha\beta}:U_\alpha\cap U_\beta\to\mathrm{GL}(r,\mathbb R)$ satisfazem a identidade de cociclo
$$g_{\alpha\gamma}=g_{\alpha\beta}g_{\beta\gamma}$$
com a convenção de composição da esquerda para a direita. Fibrados vetoriais complexos usam $\mathbb C^r$ e $\mathrm{GL}(r,\mathbb C)$. O fibrado tangente $TM$, o fibrado cotangente $T^*M$ e o fibrado trivial $M\times\mathbb R^r$ são exemplos.

## Teorema e demonstração

**Teorema.** As funções de transição de um fibrado vetorial satisfazem a identidade de cociclo e determinam o fibrado a menos de isomorfismo. A dimensão do espaço total é $\dim M+r$; em coordenadas locais, um fibrado vetorial se parece com $U\times\mathbb R^r$. Um fibrado de posto $r$ sobre um aberto $U$ é trivial se, e somente se, admite $r$ seções diferenciáveis que são linearmente independentes em cada ponto. Um fibrado vetorial não precisa ser globalmente trivial mesmo quando a base é compacta e conexa.

**Esboço da demonstração.** A compatibilidade de duas trivializações em uma interseção tripla fornece $g_{\alpha\gamma}=g_{\alpha\beta}g_{\beta\gamma}$ ao aplicar as mudanças de coordenadas das fibras em sequência. Reciprocamente, funções de transição que satisfazem a condição de cociclo definem uma relação de equivalência sobre a união disjunta dos $U_\alpha\times\mathbb R^r$ cujo quociente é um fibrado vetorial diferenciável. A dimensão do espaço total é a dimensão da base mais a dimensão da fibra, pois as trivializações locais são difeomorfismos sobre abertos de produtos. Se $s_1,\dots,s_r$ são seções independentes em todos os pontos, elas fornecem uma base de cada fibra e definem um isomorfismo global de fibrados $M\times\mathbb R^r\to E$; se existe uma trivialização global, suas seções de coordenadas constantes formam um referencial desse tipo. O fibrado tangente de $S^2$ é não trivial porque um campo vetorial tangente que não se anula em nenhum ponto contradiria o teorema do ouriço, confirmando que a compacidade da base não força a trivialidade.

## Exemplo resolvido

O fibrado tangente $TS^2$ tem posto 2 sobre uma base de dimensão 2. A seção nula é uma cópia de $S^2$ e cada fibra acrescenta duas dimensões, logo $\dim TS^2=2+2=4$. Em um referencial tangente local, uma matriz de transição é uma matriz invertível $2\times2$ com 4 entradas. Para o fibrado trivial $S^1\times\mathbb R^1$, o posto é um e a dimensão total é $1+1=2$. O produto tensorial de um fibrado de posto 2 com um fibrado de posto 3 tem posto $2\cdot3=6$, pois cada fibra é o produto tensorial de espaços vetoriais.

## Contraexemplo

O fibrado de retas de Möbius sobre $S^1$ é um fibrado vetorial real diferenciável de posto um com função de transição $-1$ na interseção de duas cartas. Ele não é isomorfo ao fibrado trivial $S^1\times\mathbb R$ porque não possui seção diferenciável globalmente não nula: a faixa de Möbius correspondente não admite uma escolha contínua de vetor não nulo em cada reta. Assim, um fibrado de posto um sobre uma base conexa não precisa ser trivial.

## Erros comuns

Nem todo fibrado vetorial admite um referencial global; o fibrado de Möbius e $TS^2$ são contraexemplos clássicos. Além disso, o posto e a dimensão da base são distintos: a dimensão do espaço total é a soma, não apenas o posto. As funções de transição não são matrizes arbitrárias em cada ponto; elas devem satisfazer a condição de cociclo nas interseções triplas.

## Conceitos relacionados

Baseia-se em aplicações tangentes e no fibrado cotangente. Conduz a seções e referenciais locais, fibrados principais e classes características.
