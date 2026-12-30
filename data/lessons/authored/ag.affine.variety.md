# Conjuntos algébricos afins

A geometria algébrica afim estuda subconjuntos do espaço afim recortados por equações polinomiais. Passar de um sistema de equações ao seu lugar geométrico de zeros comuns dá a variedade, enquanto voltar de um conjunto de pontos a todos os polinômios que se anulam sobre ele dá um ideal. A inversão de ordem entre conjuntos e ideais é o motor por trás de toda correspondência neste domínio, e a hipótese noetheriana sobre anéis de polinômios faz com que conjuntos de anulamento surjam de finitas equações.

## Definições e hipóteses

Seja $k$ um corpo e seja $\mathbb{A}^n_k = k^n$ o espaço afim $n$-dimensional com coordenadas $x_1,\dots,x_n$. Para um subconjunto $S \subset k[x_1,\dots,x_n]$, seu conjunto de zeros comuns é
$$V(S) = \{P \in k^n : f(P) = 0 \text{ para todo } f \in S\}.$$
Um subconjunto $X \subset k^n$ é um conjunto algébrico afim quando $X = V(S)$ para algum conjunto de polinômios $S$. Equivalentemente, pelo teorema da base de Hilbert, pode-se tomar $S$ finito e formar o ideal $I=(S)$ porque $V(S)=V(I)$.

**Definição.** Os conjuntos algébricos afins de $\mathbb{A}^n_k$ são os conjuntos $V(I)$ onde $I \subset k[x_1,\dots,x_n]$ é um ideal. Quando $k$ é algebricamente fechado, um conjunto algébrico afim não vazio é uma variedade afim se $I(X)=\{f : f(P)=0 \text{ para todo } P\in X\}$ é um ideal primo.

As identidades básicas decorrem diretamente da avaliação em pontos. Para ideais $I,J$ tem-se $V(IJ)=V(I\cap J)=V(I)\cup V(J)$ e $V(\sum_\alpha I_\alpha)=\bigcap_\alpha V(I_\alpha)$. Também $V(k[x])=V(1)=\emptyset$ e $V(0)=k^n$. Essas identidades já indicam que interseções arbitrárias e uniões finitas de conjuntos algébricos afins permanecem conjuntos algébricos afins.

## Teorema e demonstração

**Teorema.** Os conjuntos algébricos afins em $\mathbb{A}^n_k$ são exatamente os conjuntos fechados da topologia de Zariski: o conjunto vazio e $k^n$ são fechados, uniões finitas de conjuntos fechados são fechadas e interseções arbitrárias de conjuntos fechados são fechadas.

**Esboço da demonstração.** Os axiomas de fechamento decorrem imediatamente de $V(I)\cup V(J)=V(I\cap J)$ e $\bigcap_\alpha V(I_\alpha)=V(\sum_\alpha I_\alpha)$. Reciprocamente, todo conjunto fechado é, por definição, um conjunto da forma $V(I)$ para um ideal $I$. O teorema do ideal principal acrescenta o conteúdo de finitude: no anel de polinômios $k[x_1,\dots,x_n]$ todo ideal é finitamente gerado, logo todo conjunto algébrico afim é recortado por finitos polinômios. Essa dedução usa apenas as identidades de anéis e a condição de cadeia ascendente sobre ideais.

Para um ponto $P=(a_1,\dots,a_n)$ a aplicação de avaliação $\mathrm{ev}_P : k[x_1,\dots,x_n] \to k$, $f\mapsto f(P)$ é um homomorfismo de anéis com núcleo $\mathfrak{m}_P=(x_1-a_1,\dots,x_n-a_n)$. Portanto todo ponto é fechado porque $\{P\}=V(\mathfrak{m}_P)$. Sobre um corpo algebricamente fechado esses são todos os ideais maximais, fato usado mais adiante no Nullstellensatz.

## Exemplo resolvido e modos de falha

**Exemplo resolvido.** Tome $X=V(xy-1)\subset \mathbb{A}^2_{\mathbb{F}_5}$. No corpo finito com cinco elementos, um ponto satisfaz $xy=1$ exatamente quando $x\in\mathbb{F}_5^\times$ e $y=x^{-1}$. As quatro unidades 1,2,3,4 têm inversos 1,3,2,4 respectivamente, logo $X$ tem 4 pontos: $(1,1),(2,3),(3,2),(4,4)$. Seu ideal é $(xy-1)$ porque $xy-1$ é irredutível em $\mathbb{F}_5[x,y]$.

**Contraexemplo.** Uniões arbitrárias de conjuntos algébricos afins não precisam ser algébricas. Sobre $\mathbb{C}$ a união $\bigcup_{n\in\mathbb{Z}}\{(n,0)\}$ é um subconjunto próprio infinito de $\mathbb{A}^1$, logo não é fechada na topologia de Zariski cofinita, portanto não é um conjunto algébrico afim. Apenas uniões finitas preservam a algebraicidade.

**Erro comum.** Um equívoco frequente é que $V(I)=V(J)$ força $I=J$. Em $\mathbb{C}[x]$ os ideais $(x^2)$ e $(x)$ têm ambos conjunto de zeros $\{0\}$, mas são ideais diferentes. A igualdade $I(V(I))=\sqrt{I}$ exige tomar o radical, logo equações e ideais codificam uma variedade apenas após o fechamento radical.

## Conceitos relacionados

Esta aula se apoia em anéis de polinômios e espaços topológicos. Ela prepara a topologia de Zariski no espaço afim, os anéis de coordenadas de variedades afins, as hipersuperfícies afins e as variedades lineares e subespaços afins.
