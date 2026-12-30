# Espaço projetivo

O espaço projetivo compactifica o espaço afim acrescentando pontos no infinito, de modo que direções paralelas passam a ter interseções. Ele é construído a partir de retas que passam pela origem em um espaço vetorial e, portanto, carrega coordenadas homogêneas definidas a menos de reescalonamento simultâneo por um escalar não nulo. Essa construção por quociente torna os espaços projetivos alvos naturais para compactificar variedades algébricas e para contar soluções de sistemas homogêneos sobre corpos finitos.

## Definições e hipóteses

Seja $k$ um corpo e seja $V=k^{n+1}$ o espaço vetorial com base $e_0,\dots,e_n$. O espaço projetivo $n$-dimensional é o quociente
$$\mathbb{P}^n_k = (k^{n+1}\setminus\{0\})/k^\times,$$
onde $\lambda\cdot (x_0,\dots,x_n)=(\lambda x_0,\dots,\lambda x_n)$ para $\lambda\in k^\times$. Um ponto é escrito $[x_0:\dots:x_n]$ e é chamado de ponto projetivo ou reta em $k^{n+1}$.

**Definição.** O anel de coordenadas homogêneas de $\mathbb{P}^n_k$ é $S=k[x_0,\dots,x_n]$. Para um polinômio homogêneo $F$ de grau $d$, a condição $F(\lambda x)=\lambda^d F(x)=0$ é independente do representante $\lambda$, de modo que $F$ tem um conjunto de zeros bem definido em $\mathbb{P}^n_k$. A carta afim padrão $U_i$ é o subconjunto em que $x_i\neq0$, com coordenadas $t_j=x_j/x_i$ para $j\neq i$.

## Teorema e demonstração

**Teorema.** O espaço projetivo $n$-dimensional sobre $k$ é coberto pelas $n+1$ cartas afins $U_0,\dots,U_n$, cada uma isomorfa ao espaço afim $n$-dimensional $\mathbb{A}^n_k$ via
$$\varphi_i:U_i\to\mathbb{A}^n_k,\qquad [x_0:\dots:x_n]\mapsto \left(\frac{x_0}{x_i},\dots,\widehat{\frac{x_i}{x_i}},\dots,\frac{x_n}{x_i}\right).$$
Sobre o corpo finito $\mathbb{F}_q$, o número de pontos de $\mathbb{P}^n$ é
$$|\mathbb{P}^n(\mathbb{F}_q)|=\frac{q^{n+1}-1}{q-1}=1+q+\dots+q^n.$$
Pontos com várias coordenadas não nulas pertencem a diversas cartas, e as cartas se sobrepõem em abertos principais.

**Esboço da demonstração.** Dado um vetor não nulo $x$, ao menos uma coordenada $x_i$ é não nula pela definição do domínio do quociente, de modo que a carta $U_i$ contém $[x]$. Uma vez que $x_i$ é fixado em 1 por reescalonamento, as $n$ razões restantes determinam o ponto de forma única, o que fornece a bijeção $U_i\cong\mathbb{A}^n_k$. Para a contagem finita, os vetores não nulos em $\mathbb{F}_q^{n+1}$ são em número de $q^{n+1}-1$. Cada ponto projetivo tem uma órbita de reescalonamento de tamanho $q-1$, pois $\lambda\in\mathbb{F}_q^\times$ age livremente. Dividindo, obtém-se a fórmula enunciada. Essa dedução deixa claro por que o vetor nulo é excluído e por que a dimensão projetiva conta direções em vez de vetores.

## Exemplo resolvido e modos de falha

**Exemplo resolvido.** Sobre $\mathbb{F}_2$ temos $q=2$ e $n=2$, logo $\mathbb{P}^2(\mathbb{F}_2)$ tem $(2^3-1)/(2-1)=7$ pontos. Explicitamente, os sete pontos são $[1:0:0]$, $[0:1:0]$, $[0:0:1]$, $[1:1:0]$, $[1:0:1]$, $[0:1:1]$ e $[1:1:1]$. A carta $U_0$ tem coordenadas $(x_1/x_0,x_2/x_0)$ percorrendo $\mathbb{F}_2^2$ e contém os quatro pontos com primeira coordenada 1: $[1:0:0],[1:1:0],[1:0:1],[1:1:1]$.

**Contraexemplo.** Não se pode contar pontos projetivos contando todos os vetores em $k^{n+1}$. Sobre $\mathbb{F}_2$, o espaço vetorial $\mathbb{F}_2^2$ tem quatro vetores, mas $\mathbb{P}^1(\mathbb{F}_2)$ tem apenas três pontos. O vetor nulo não corresponde a nenhum ponto projetivo, enquanto os três vetores não nulos representam os três pontos distintos $[1:0],[0:1],[1:1]$, pois o único escalar não nulo é 1.

**Erro comum.** Um erro frequente é esquecer que as coordenadas homogêneas só estão definidas a menos de um escalar não nulo e tratar $[1:2:3]$ e $[2:4:6]$ como pontos diferentes. No plano projetivo sobre um corpo, esses são o mesmo ponto, pois multiplicar por 2 fornece o segundo representante. Sempre normalize uma coordenada não nula em 1 antes de comparar ou contar pontos.

## Conceitos relacionados

Esta aula se apoia em conjuntos algébricos afins e espaços topológicos. Ela dá suporte a cartas afins, subespaços projetivos, ideais homogêneos e representações de variedades projetivas por equações homogêneas.
