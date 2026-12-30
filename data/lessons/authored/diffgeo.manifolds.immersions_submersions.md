# Imersões e submersões

Imersões e submersões são aplicações suaves de posto constante. O teorema do posto constante endireita uma imersão em uma inclusão e uma submersão em uma projeção.

## Definição

Uma aplicação suave $f:M^m\to N^n$ é uma imersão se $df_p$ é injetora para todo $p\in M$, o que força $m\le n$. É uma submersão se $df_p$ é sobrejetora para todo $p\in M$, o que força $m\ge n$. Um valor $c\in N$ é regular se todo $p\in f^{-1}(c)$ satisfaz a sobrejetividade de $df_p$. Um mergulho é uma imersão injetora que é um homeomorfismo sobre sua imagem com a topologia induzida.

## Teorema e demonstração

**Teorema.** Se $f$ tem posto constante $r$ próximo de $p$, existem cartas nas quais
$$f(x_1,\dots,x_m)=(x_1,\dots,x_r,0,\dots,0).$$
Portanto, uma imersão é localmente um mergulho e uma submersão é localmente uma projeção. Se $c$ é um valor regular de $f:M^m\to N^n$, então $f^{-1}(c)$ é uma subvariedade mergulhada de dimensão $m-n$ com espaço tangente $\ker df_p$.

**Esboço da demonstração.** Reorganize as coordenadas de modo que um menor $r\times r$ de $df_p$ seja invertível e aplique o teorema da função inversa para endireitar as primeiras $r$ funções coordenadas. As $m-r$ variáveis restantes são anuladas. Para um valor regular, translade $c$ para 0; as últimas $n$ coordenadas formam uma submersão sobre $\mathbb R^n$, de modo que suas fibras são fatias coordenadas de dimensão $m-n$. Curvas na fibra têm derivada nula nas direções normais, o que fornece o espaço tangente.

## Exemplo resolvido

Seja $F:\mathbb R^3\to\mathbb R$ dada por $F(x,y,z)=x^2+y^2+z^2$. Sua diferencial em $p=(x,y,z)$ é a linha $(2x,2y,2z)$, que é não nula sempre que $F(p)=1$. Assim, 1 é um valor regular e $S^2=F^{-1}(1)$ é uma subvariedade mergulhada de dimensão $3-1=2$. Em $p=(1,0,0)$ o espaço tangente é o plano $v_x=0$.

## Contraexemplo

A curva $\gamma(t)=(t^2,t^3)$ tem $\gamma'(0)=(0,0)$, logo não é uma imersão em $t=0$. A curva em forma de oito $\beta(t)=(\sin2t,\sin t)$ é uma imersão em todos os pontos, mas $\beta(0)=\beta(\pi)=(0,0)$, logo não é um mergulho. A imersão por si só não força a injetividade.

## Erros comuns

Uma imersão não precisa ser um mergulho, pois podem ocorrer autointerseções. Além disso, nem todo conjunto de nível é uma subvariedade: para $F(x,y)=x^2-y^2$ o valor 0 é crítico em $(0,0)$ e $F^{-1}(0)$ são duas retas que se cruzam.

## Conceitos relacionados

Baseia-se em aplicações tangentes e no teorema da função inversa, com a transversalidade como pré-requisito relacionado. Conduz a subvariedades mergulhadas e à segunda forma fundamental.
