# Mergulhos de Segre

O mergulho de Segre coloca um produto de dois espaços projetivos dentro de um único espaço projetivo multiplicando coordenadas homogêneas. Ele converte uma variedade produto em uma variedade projetiva cujo anel de coordenadas é o produto tensorial dos dois anéis de coordenadas graduados. A imagem é recortada por equações binomiais quadráticas que expressam que uma matriz de produtos tem posto um, de modo que a aplicação de Segre fornece tanto uma descrição geométrica quanto uma descrição em álgebra de coordenadas dos produtos.

## Definições e hipóteses

Seja $k$ um corpo e considere $\mathbb{P}^m_k\times\mathbb{P}^n_k$. Dê ao produto a topologia e a estrutura herdadas dos dois fatores projetivos. Defina a aplicação de Segre sobre representantes por
$$\sigma:\mathbb{P}^m_k\times\mathbb{P}^n_k\longrightarrow \mathbb{P}^{(m+1)(n+1)-1}_k,\qquad ([x_0:\dots:x_m],[y_0:\dots:y_n])\longmapsto [x_i y_j]_{0\le i\le m,\,0\le j\le n}.$$

**Definição.** Multiplicar todos os $x_i$ por $\lambda\in k^\times$ ou todos os $y_j$ por $\mu\in k^\times$ multiplica cada produto $x_i y_j$ por $\lambda\mu$, de modo que a classe projetiva não se altera. As coordenadas do contradomínio são indexadas pelos $(m+1)(n+1)$ produtos $z_{ij}=x_i y_j$. A imagem é a variedade de Segre $\Sigma_{m,n}$.

## Teorema e demonstração

**Teorema.** A aplicação de Segre $\sigma$ é um mergulho fechado de variedades. Sua imagem é o conjunto dos pontos projetivos cuja matriz $(z_{ij})$ tem posto no máximo um, equivalentemente é recortada por todos os menores $2\times2$ $z_{ij}z_{kl}-z_{il}z_{kj}=0$. A dimensão de $\Sigma_{m,n}$ é $m+n$, e seu grau em relação ao fibrado de retas de Segre é o coeficiente binomial $\binom{m+n}{m}$.

**Esboço da demonstração.** A injetividade decorre do fato de que uma matriz não nula de posto um $z_{ij}=x_iy_j$ determina o vetor projetivo $x$ a menos de escala a partir de qualquer linha ou coluna não nula e, em seguida, determina $y$. Reciprocamente, se uma matriz não nula $Z=(z_{ij})$ tem posto um, escolha uma entrada $z_{i_0j_0}\neq0$. Defina $x_i=z_{ij_0}$ e $y_j=z_{i_0j}/z_{i_0j_0}$; o anulamento de todos os menores $2\times2$ fornece $z_{ij}z_{i_0j_0}=z_{ij_0}z_{i_0j}$, logo $z_{ij}=x_i y_j$ e a matriz é recuperada. Os menores se anulam identicamente sobre os produtos e representam o morfismo inverso na carta aberta em que um produto escolhido não se anula. A dimensão é aditiva porque a aplicação de Segre é um mergulho do produto, cuja dimensão é $m+n$. Essa dedução identifica a imagem com as matrizes de posto um e mostra por que as equações são quádricas.

A condição de fechamento decorre do fato de que os menores definem um conjunto projetivo fechado e a inversão carta a carta fornece uma aplicação inversa regular, de modo que o produto é isomorfo à sua imagem.

## Exemplo resolvido e modos de falha

**Exemplo resolvido.** Para $m=n=1$ a aplicação de Segre envia $([x_0:x_1],[y_0:y_1])$ em $[x_0y_0:x_0y_1:x_1y_0:x_1y_1]\in\mathbb{P}^3_k$. Sua imagem satisfaz a única equação de menor $2\times2$
$$z_{00}z_{11}-z_{01}z_{10}=0,$$
uma superfície quádrica lisa em $\mathbb{P}^3_k$. Sobre $\mathbb{F}_2$ o produto $\mathbb{P}^1(\mathbb{F}_2)\times\mathbb{P}^1(\mathbb{F}_2)$ tem $3\cdot3=9$ pontos, e a quádrica tem 9 pontos, coincidindo com o mergulho.

**Contraexemplo.** A imagem de Segre não é todo o espaço projetivo do contradomínio. O ponto $[1:0:0:1]$ está fora da quádrica porque o determinante $2\times2$ é $1\cdot1-0=1\neq0$. Sua matriz tem posto dois e não pode ser escrita como produto de dois vetores de coordenadas. Portanto, o mergulho de Segre é uma subvariedade fechada própria do contradomínio, e não uma sobrejeção.

**Erro comum.** Um estudante pode pensar que o contradomínio do mergulho de Segre tem dimensão $(m+1)(n+1)-1$ e concluir que o produto tem essa mesma dimensão. O espaço projetivo ambiente tem essa dimensão, enquanto a imagem tem dimensão $m+n$. Para $\mathbb{P}^1\times\mathbb{P}^1$ o contradomínio é $\mathbb{P}^3$, de dimensão três, mas a quádrica de Segre tem dimensão dois.

## Conceitos relacionados

Esta aula se apoia em espaço projetivo, anéis de coordenadas homogêneas e produtos de variedades. Ela prepara para produtos tensoriais de anéis graduados, geometria multigraduada e as construções de Veronese e de quádricas.
