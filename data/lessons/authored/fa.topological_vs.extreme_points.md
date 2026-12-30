# Pontos extremos e faces

Pontos extremos são os blocos de construção dos conjuntos convexos, e as faces são as peças de sustentação através deles. Em politopos e produtos, essas noções tornam-se combinatórias, e contar faces, arestas e vértices é uma forma concreta de testar se um ponto é extremo.

## Pontos extremos e faces de conjuntos convexos

Seja $K$ um subconjunto convexo de um espaço vetorial real. Um ponto $x\in K$ é extremo quando $x=ty+(1-t)z$ com $y,z\in K$ e $0<t<1$ implica $y=z=x$. Um subconjunto $F\subseteq K$ é uma **face** quando, para todos $y,z\in K$ e todo $0<t<1$, a condição $ty+(1-t)z\in F$ implica $y,z\in F$. Todo ponto extremo é uma face de dimensão zero, e o conjunto vazio e o próprio $K$ são faces por convenção. Uma face $F$ é **própria** quando $F\ne K$. Um hiperplano exposto $H=\{x:f(x)=\alpha\}$ com $f\le\alpha$ em $K$ define uma face $F=K\cap H$; em politopos de dimensão finita toda face é exposta, enquanto em espaços localmente convexos gerais as faces não precisam ser expostas. A condição que define uma face quantifica sobre todos os $y,z\in K$ e todos os pesos convexos interiores, de modo que verificar apenas uma direção é insuficiente.

## Faces de politopos e contagens de incidência

O cubo $n$-dimensional $[0,a]^n$ tem $2^n$ vértices e cada vértice tem $n$ arestas incidentes, logo seu número de arestas é $n2^{n-1}$. Para $n=3$ e $a=1$ isso dá $3\cdot4=12$ arestas; para $n=8$ e $a=4$ dá $8\cdot128=1024$. Uma face obtida fixando $k$ das $n$ coordenadas em valores de fronteira escolhidos deixa $n-k$ coordenadas livres, então sua dimensão é $n-k$; para $n=14$ e $k=7$ a face tem dimensão 7. Essas fórmulas decorrem da contagem de coordenadas: um vértice fixa todas as $n$ coordenadas, uma aresta deixa uma coordenada livre, e uma face $d$-dimensional fixa $n-d$ coordenadas. O comprimento do lado $a>0$ afeta grandezas métricas como o comprimento da aresta, não a combinatória das faces.

## Teorema

Se $K\subseteq V$ e $L\subseteq W$ são conjuntos convexos compactos, então $\operatorname{ext}(K\times L)=\operatorname{ext}(K)\times\operatorname{ext}(L)$.

## Produtos de conjuntos convexos e seus vértices

### Esboço da demonstração

**Esboço da demonstração:** se $(x,y)$ é escrito como combinação convexa não trivial de dois pontos em $K\times L$, então ambas as coordenadas são combinações convexas em $K$ e $L$. Se uma coordenada não é extrema, a coordenada correspondente de $(x,y)$ tem uma decomposição não trivial, e se ambas as coordenadas são extremas as duas combinações convexas devem ser constantes. Assim, os pontos extremos de um produto são exatamente os pares de pontos extremos.

## Exemplo resolvido

Para o produto da bola unitária $\ell^1$ em $\mathbb{R}^m$, que tem $2m$ pontos extremos, com o intervalo $[0,a]$, que tem 2 extremidades, o produto tem $4m$ pontos extremos. Para $m=12$ e $a=5$ isso dá 48 pontos extremos.

## Contraexemplo

No quadrado $K=[-1,1]^2$ o ponto $(1/2,0)$ está sobre a aresta inferior e na fronteira de $K$, mas não é extremo. Com efeito, $(1/2,0)=\tfrac12(0,0)+\tfrac12(1,0)$ é uma combinação convexa não trivial de dois pontos distintos de $K$. Isso refuta a afirmação de que todo ponto de fronteira de um conjunto convexo é extremo. Apenas os quatro cantos $(\pm1,\pm1)$ são extremos.

### Erro comum

Igualar pontos de fronteira a pontos extremos, ou definir uma face exigindo apenas que seus próprios pontos se decomponham dentro de $F$, em vez de exigir que todos os pontos de decomposição em $K$ estejam em $F$. O quantificador sobre $y,z\in K$ é essencial e exclui pontos médios de arestas e pontos interiores.

## Conceitos relacionados

Esta aula baseia-se em Krein-Milman e envoltórias convexas. Ela prepara os métodos simplex, a programação linear e a geometria de conjuntos convexos compactos em espaços localmente convexos.
