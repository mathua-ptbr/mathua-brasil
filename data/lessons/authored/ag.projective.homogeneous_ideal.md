# Ideais homogêneos e anéis de coordenadas graduados

As variedades projetivas são definidas por polinômios homogêneos porque multiplicar um ponto por um escalar não nulo multiplica um valor homogêneo por uma potência desse escalar. O anel de polinômios em coordenadas homogêneas carrega uma gradação por grau, e os ideais homogêneos são exatamente os ideais graduados compatíveis com a multiplicação por escalar. O quociente graduado é o anel de coordenadas homogêneo, e suas partes graduadas fornecem funções de Hilbert que medem o tamanho de uma variedade projetiva.

## Definições e hipóteses

Seja $S=k[x_0,\dots,x_n]=\bigoplus_{d\ge0}S_d$ o anel de polinômios graduado pelo grau total. Um ideal $I\subset S$ é homogêneo quando é gerado por elementos homogêneos, equivalentemente $I=\bigoplus_{d\ge0}(I\cap S_d)$.

**Definição.** Para um ideal homogêneo $I$, o conjunto de zeros projetivo é
$$V_h(I)=\{[x]\in\mathbb{P}^n_k:F(x)=0\text{ para todo }F\in I\text{ homogêneo}\}.$$
O anel de coordenadas homogêneo de $V_h(I)$ é $S/I$ quando $I$ é radical e saturado em relação ao ideal irrelevante $\mathfrak{m}=(x_0,\dots,x_n)$. A função de Hilbert de grau $d$ é $h(d)=\dim_k (S/I)_d$.

O ideal irrelevante $\mathfrak{m}=(x_0,\dots,x_n)$ não tem zero não nulo comum no espaço afim, de modo que $V_h(\mathfrak{m})=\emptyset$ embora $\mathfrak{m}\neq S$. A saturação remove componentes suportadas no conjunto projetivo vazio, eliminando elementos aniquilados por potências de $\mathfrak{m}$.

## Teorema e demonstração

**Teorema (Nullstellensatz homogêneo).** Seja $k$ algebricamente fechado e seja $I\subset k[x_0,\dots,x_n]$ um ideal homogêneo com $V_h(I)\neq\emptyset$. Se $F$ é um polinômio homogêneo de grau $d$ que se anula em $V_h(I)$, então $F^m\in I$ para algum $m\ge1$. Consequentemente, $I(V_h(I))$ é igual à saturação de $\sqrt{I}$ em relação a $(x_0,\dots,x_n)$.

**Esboço da demonstração.** O conjunto de zeros homogêneo $V_h(I)$ corresponde a um cone afim $C=V(I)\subset\mathbb{A}^{n+1}_k$ que é uma união de retas passando pela origem. Se $V_h(I)\neq\emptyset$, então $C$ contém um ponto não nulo e $F$ se anula em todo o $C$. O Nullstellensatz afim fornece $F\in\sqrt{I}$. Se $V_h(I)=\emptyset$, então $V(I)\subset\{0\}$ e o Nullstellensatz afim mostra que alguma potência de cada variável pertence a $I$, o que é exatamente a afirmação de que a saturação e o suporte irrelevante não contêm pontos projetivos. Tomar as componentes homogêneas de uma relação homogênea mantém todos os graus alinhados. Essa derivação reduz o pertencimento a ideais projetivos ao cone afim.

O quociente graduado $S/I$ é de dimensão finita em cada grau quando $I$ não tem componentes fora do suporte irrelevante, de modo que as funções de Hilbert estão bem definidas e são aditivas em sequências exatas curtas de módulos graduados.

## Exemplo resolvido e modos de falha

**Exemplo resolvido.** Em $S=k[x_0,x_1]$, tome o ideal homogêneo $I=(x_0)$. O conjunto de zeros projetivo é o único ponto $[0:1]$. O quociente $S/I\cong k[x_1]$ tem parte de grau $d$ gerada por $x_1^d$, de modo que $h(d)=1$ para todo $d\ge0$. O anel de coordenadas homogêneo de um ponto em $\mathbb{P}^1$ é, portanto, um anel de polinômios em uma variável, e não um anel de dimensão finita.

**Contraexemplo.** O ideal $\mathfrak{m}=(x_0,x_1)\subset k[x_0,x_1]$ é homogêneo e próprio, mas $V_h(\mathfrak{m})=\emptyset$ porque $x_0=x_1=0$ significa o vetor nulo, que é excluído do espaço projetivo. Assim, um ideal homogêneo que não é unitário pode ter conjunto de zeros projetivo vazio. O Nullstellensatz homogêneo, como enunciado, exige $V_h(I)\neq\emptyset$ ou deve usar a correção da saturação e do ideal irrelevante.

**Erro comum.** Um polinômio não homogêneo como $x_0-1$ não define um subconjunto do espaço projetivo porque $[1:1]$ satisfaz $x_0-1=0$ enquanto o representante equivalente $[2:2]$ não satisfaz. Deve-se primeiro reescrever uma equação afim em coordenadas homogêneas, por exemplo $x_0-x_1=0$, antes de perguntar por seu conjunto de zeros projetivo. De modo análogo, deve-se saturar os ideais gerados por equações homogeneizadas para evitar pontos projetivos espúrios.

## Conceitos relacionados

Esta aula se baseia em espaço projetivo e teoria de ideais. Ela dá suporte a variedades projetivas, homogeneização, dimensão via funções de Hilbert e cohomologia de feixes no espaço projetivo.
